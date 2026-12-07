package cubepuzzle_test

import (
	"context"
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// The assembly paths of D16 and D17 A1 to A4. Each is a translation sweep: one rigid set of parts moves along a line
// from a start pose to its home pose among parts that stay, and every sampled pose keeps the clearance
// 0.20 + step / 2. A point of the moving set is within step / 2 of a sampled pose along the line, so the continuous
// clearance is at least 0.20 (the argument of the continuous turn T2).
const (
	// pieceStart is how far out a corner or an edge starts (D17 A1, A2).
	pieceStart = 40.0
	// pieceStep is the sample spacing of the corner and edge sweeps: the required clearance is 0.30, under the least
	// proven corner and edge gap of 0.40.
	pieceStep = 0.2
	// stackBackedOut is how far a stack stands out when mounted (D16 step 4, 7).
	stackBackedOut = 5.5
	// stackStart is how far out a stack starts for the last-center path (D17 A4).
	stackStart = 40.0
	// stackStep is the sample spacing of the stack sweeps: the required clearance is 0.225, under the 0.235 proven
	// between the center's tube end and the core seat, the tightest fit (Tight class, D17 C1).
	stackStep = 0.05
	// pathClearance is the base clearance of a sweep before the step charge.
	pathClearance = 0.20
)

// pathChords are the fit chords with no tiles: the sweeps leave the tiles out (instructions.md "Assembly and
// disassembly", straight-line argument).
var pathChords = assemblyChords{corner: chordCorner, edge: chordEdge, fit: chordFit, hemisphere: chordHemisphere}

// shiftPart returns the part displaced by d: its vertices, box and its clearance surface moved by d. The result has no
// body, so it serves mesh queries only.
func shiftPart(t *testing.T, p assemblyPart, d r3.Vec) assemblyPart {
	t.Helper()
	vs := make([]r3.Vec, len(p.vertices))
	for i, v := range p.vertices {
		vs[i] = v.Add(d)
	}
	g, err := translated(context.Background(), p.mesh, d)
	require.NoError(t, err, p.name)
	out := p
	out.checkedPart = checkedPart{name: p.name, mesh: g, vertices: vs, triangles: p.triangles, bound: g.Bound().Base(),
		chord: p.chord, lo: p.lo.Add(d), hi: p.hi.Add(d)}
	return out
}

// translated returns the surface moved by d. The moved surface keeps the triangle order and box tree shape of the
// original and refits only its boxes.
func translated(ctx context.Context, s *decad.MeshSurface, d r3.Vec) (*decad.MeshSurface, error) {
	move, err := r3.Translation(d)
	if err != nil {
		return nil, err
	}
	return s.Transformed(ctx, move)
}

// pointSurface is a surface of one point, for the synthetic sweep and turn tests.
func pointSurface(t *testing.T, p r3.Vec) *decad.MeshSurface {
	t.Helper()
	mb, err := decad.NewMeshBody(t.Context(), []r3.Vec{p}, [][3]int{{0, 0, 0}})
	require.NoError(t, err)
	s, err := decad.NewMeshBodySurface(t.Context(), mb, units.Millimeters(0))
	require.NoError(t, err)
	return s
}

// shiftedBox is the part's box displaced by d, with no mesh: it serves boxesNear.
func shiftedBox(p assemblyPart, d r3.Vec) checkedPart {
	return checkedPart{lo: p.lo.Add(d), hi: p.hi.Add(d)}
}

// requireMeshWitness proves that some boundary point of a lies outside b by the meshes alone: a sampled vertex of a lies
// beyond b's expanded box, or farther from b's mesh than both bounds with an even ray-crossing count. It is the C3
// witness for displaced parts, which have no body of their own to query.
func requireMeshWitness(t *testing.T, a, b checkedPart) {
	t.Helper()
	margin := a.bound + b.bound + 1e-6
	stride := max(1, len(a.vertices)/8)
	for i := 0; i < len(a.vertices); i += stride {
		v := a.vertices[i]
		if v.X < b.lo.X-margin || v.Y < b.lo.Y-margin || v.Z < b.lo.Z-margin ||
			v.X > b.hi.X+margin || v.Y > b.hi.Y+margin || v.Z > b.hi.Z+margin {
			return
		}
		if r, err := b.mesh.DistanceToPoint(t.Context(), v); err == nil &&
			r.MeshDistance.Value.Base()-b.bound > a.bound+1e-6 && b.meshOutside(v) {
			return
		}
	}
	require.Failf(t, "no exterior witness", "%s outside %s: none of %d sampled vertices is proven outside", a.name, b.name,
		(len(a.vertices)+stride-1)/stride)
}

// pairRule says how a sweep treats a moving part and a staying part.
type pairRule int

const (
	// rulePlain keeps the base clearance plus the step charge.
	rulePlain pairRule = iota
	// ruleClamped is a pair designed to touch at home (the sleeve on the core seat). It is left out at home, which
	// the ClampedContacts check covers, and elsewhere it keeps the clearance of the offset from home, less one step.
	ruleClamped
	// ruleSkip leaves the pair out: the thread of a center bolt in its nut, which a screw reaches by a helix.
	ruleSkip
)

// sweep is one translation path: the moving parts at their home pose, the staying parts at their poses, and the line.
type sweep struct {
	name   string
	movers []assemblyPart
	stays  []assemblyPart
	dir    r3.Vec // unit vector pointing out, away from home
	start  float64
	step   float64
	rule   func(mover, stay assemblyPart) pairRule
}

// sweepFailure identifies a failing pair without retaining its shifted mesh.
type sweepFailure struct {
	mover, stay      int
	offset, required float64
}

type sweepPoseResult struct {
	checks, built, nFail int
	failures             []sweepFailure
	err                  error
	errContext           string
}

type sweepReduction struct {
	checks, built, nFail int
	failures             []string
	err                  error
	errContext           string
}

// checkSweepPoses shares immutable surfaces and writes each independent pose to its own result slot.
func checkSweepPoses(s sweep, n int, step, base float64, workers int) []sweepPoseResult {
	return checkSweepPosesWithHooks(s, n, step, base, workers, nil, nil)
}

// The hooks let the test force out-of-order completion without delaying normal workers.
func checkSweepPosesWithHooks(s sweep, n int, step, base float64, workers int, before, after func(int)) []sweepPoseResult {
	results := make([]sweepPoseResult, n+1)
	jobs := make(chan int)
	var wg sync.WaitGroup
	ctx := context.Background()
	for range max(1, min(workers, n+1)) {
		wg.Go(func() {
			for j := range jobs {
				offset := s.start * float64(j) / float64(n)
				d := s.dir.Scale(offset)
				var result sweepPoseResult
				for mi, m := range s.movers {
					box := shiftedBox(m, d)
					var near []int
					for fi, f := range s.stays {
						if s.rule(m, f) != ruleSkip && boxesNear(box, f.checkedPart) {
							near = append(near, fi)
						}
					}
					if len(near) == 0 {
						continue
					}
					shifted, err := translated(ctx, m.mesh, d)
					if err != nil {
						result.err = err
						result.errContext = m.name
						break
					}
					result.built++
					for _, fi := range near {
						f := s.stays[fi]
						required := base
						if s.rule(m, f) == ruleClamped {
							if j == 0 {
								continue
							}
							required = math.Min(base, math.Max(0, offset-step))
						}
						clear, err := shifted.ProveFartherThan(ctx, f.mesh, units.Millimeters(required))
						if err != nil {
							result.err = err
							result.errContext = fmt.Sprintf("%s: %s and %s at offset %.3f", s.name, m.name, f.name, offset)
							break
						}
						result.checks++
						if !clear {
							result.nFail++
							if len(result.failures) < 10 {
								result.failures = append(result.failures, sweepFailure{mi, fi, offset, required})
							}
						}
					}
					if result.err != nil {
						break
					}
				}
				if before != nil {
					before(j)
				}
				results[j] = result
				if after != nil {
					after(j)
				}
			}
		})
	}
	for j := 0; j <= n; j++ {
		jobs <- j
	}
	close(jobs)
	wg.Wait()
	return results
}

// reduceSweepResults computes details only for the first ten failures, in serial pose and pair order.
func reduceSweepResults(s sweep, results []sweepPoseResult) sweepReduction {
	var out sweepReduction
	for _, result := range results {
		if result.err != nil {
			out.err = result.err
			out.errContext = result.errContext
			return out
		}
		out.checks += result.checks
		out.built += result.built
		out.nFail += result.nFail
		for _, failure := range result.failures {
			if len(out.failures) == 10 {
				break
			}
			mover, stay := s.movers[failure.mover], s.stays[failure.stay]
			shifted, err := translated(context.Background(), mover.mesh, s.dir.Scale(failure.offset))
			if err != nil {
				out.err = err
				out.errContext = mover.name
				return out
			}
			lower := 0.0
			if d, err := shifted.Distance(context.Background(), stay.mesh); err == nil {
				lower = d.Lower().Base()
			}
			out.failures = append(out.failures, fmt.Sprintf("%s and %s at offset %.3f: need %.3f, proven %.6f", mover.name, stay.name, failure.offset, failure.required, lower))
		}
	}
	return out
}

// requireSweep checks the sweep at start/step + 1 poses from home (offset 0) to the start offset, and the exterior
// witnesses at the start pose. A pose where no moving part lies near a staying part is proven by the expanded boxes
// alone and builds no mesh.
func requireSweep(t *testing.T, s sweep) {
	t.Helper()
	began := time.Now()
	n := int(math.Round(s.start / s.step))
	require.InDelta(t, s.start, float64(n)*s.step, 1e-9, "%s: the start is a whole number of steps", s.name)
	step := s.start / float64(n)
	base := pathClearance + step/2

	// C3 at the start pose: each moving part and each staying part near it lie outside one another.
	for _, m := range s.movers {
		sm := shiftPart(t, m, s.dir.Scale(s.start))
		for _, f := range s.stays {
			if s.rule(m, f) == ruleSkip || !boxesNear(sm.checkedPart, f.checkedPart) {
				continue
			}
			requireMeshWitness(t, sm.checkedPart, f.checkedPart)
			requireMeshWitness(t, f.checkedPart, sm.checkedPart)
		}
	}

	reduced := reduceSweepResults(s, checkSweepPoses(s, n, step, base, cubeTestWorkers()))
	require.NoError(t, reduced.err, reduced.errContext)
	failures, nFail, checks, built := reduced.failures, reduced.nFail, reduced.checks, reduced.built

	require.Positive(t, checks, "%s: the sweep checks no pair", s.name)
	require.Zero(t, nFail, "%s: %d of %d checks fail; first %d: %s", s.name, nFail, checks, len(failures),
		strings.Join(failures, "; "))
	t.Logf("A %s: %d poses, %d displaced meshes, %d pair checks at clearance %.3f in %v", s.name, n+1, built, checks, base,
		time.Since(began).Round(time.Millisecond))
}

// coreAndFasteners returns the bodies of the core that stay: the K halves, keys and joint fasteners, or the spider.
func (a *assembly) coreAndFasteners() []assemblyPart {
	return a.ofKind(kindHalf, kindKey, kindJointBolt, kindJointNut, kindSpider)
}

// stackParts returns the center, sleeve and bolt of stack i, which move together, and its nut, which stays in the core.
func (a *assembly) stackParts(t *testing.T, i int) (rigid []assemblyPart, nut assemblyPart) {
	t.Helper()
	return []assemblyPart{a.find(t, kindCenter, i), a.find(t, kindSleeve, i), a.find(t, kindCenterBolt, i)},
		a.find(t, kindCenterNut, i)
}

// backedOut returns every stack's center, sleeve and bolt displaced outward by stackBackedOut, and the nuts at home. The
// stack named by except is left out (-1 keeps all).
func (a *assembly) backedOut(t *testing.T, except int) []assemblyPart {
	t.Helper()
	var out []assemblyPart
	for i, axis := range a.model.Dimensions.CenterAxes {
		rigid, nut := a.stackParts(t, i)
		if i == except {
			continue
		}
		for _, p := range rigid {
			out = append(out, shiftPart(t, p, axis.Scale(stackBackedOut)))
		}
		out = append(out, nut)
	}
	return out
}

// stackRule is the rule of a moving stack part against a staying part: the sleeve rests on its core seat, and the bolt
// thread runs in its own nut.
func stackRule(mover, stay assemblyPart) pairRule {
	switch {
	case mover.kind == kindSleeve && isCore(stay) && ownsAxis(stay, mover.index):
		return ruleClamped
	case mover.kind == kindCenterBolt && stay.kind == kindCenterNut && stay.index == mover.index:
		return ruleSkip
	default:
		return rulePlain
	}
}

// plainRule treats every pair alike.
func plainRule(_, _ assemblyPart) pairRule { return rulePlain }

// piecesHome returns the corners and edges at home that the stack sweeps keep.
func (a *assembly) piecesHome() []assemblyPart {
	return a.ofKind(kindCorner, kindEdge)
}

// otherPieces returns the pieces of the kinds except the one at index.
func (a *assembly) otherPieces(kind partKind, index int, kinds ...partKind) []assemblyPart {
	var out []assemblyPart
	for _, p := range a.ofKind(kinds...) {
		if p.kind == kind && p.index == index {
			continue
		}
		out = append(out, p)
	}
	return out
}

// requireCornerPath is A1 for corner i of the assembly.
func requireCornerPath(t *testing.T, a *assembly, i int) {
	t.Helper()
	dir := a.model.Dimensions.CornerSigns[i]
	dir = dir.Scale(1 / dir.Len()) // out along the corner's own diagonal: its sign vector names that direction
	stays := a.otherPieces(kindCorner, i, kindCorner)
	stays = append(stays, a.backedOut(t, -1)...)
	stays = append(stays, a.coreAndFasteners()...)
	requireSweep(t, sweep{name: fmt.Sprintf("corner %d out along its diagonal", i),
		movers: []assemblyPart{a.find(t, kindCorner, i)}, stays: stays, dir: dir, start: pieceStart, step: pieceStep, rule: plainRule})
}

// requireEdgePath is A2 for edge i of the assembly.
func requireEdgePath(t *testing.T, a *assembly, i int) {
	t.Helper()
	dir := a.model.Dimensions.EdgeDirs[i]
	dir = dir.Scale(1 / dir.Len())
	stays := a.otherPieces(kindEdge, i, kindCorner, kindEdge)
	stays = append(stays, a.backedOut(t, -1)...)
	stays = append(stays, a.coreAndFasteners()...)
	requireSweep(t, sweep{name: fmt.Sprintf("edge %d out along its bisector", i),
		movers: []assemblyPart{a.find(t, kindEdge, i)}, stays: stays, dir: dir, start: pieceStart, step: pieceStep, rule: plainRule})
}

// requireStackPath is A3 (start = backed out) and A4 (start = stackStart) for stack i of the assembly. The center,
// sleeve and bolt move as one rigid set along the center's axis, among the 20 pieces, the other five stacks and the
// core at home, and the tiles when the assembly has them (A4).
func requireStackPath(t *testing.T, a *assembly, i int, start float64, label string) {
	t.Helper()
	rigid, nut := a.stackParts(t, i)
	stays := append(a.piecesHome(), a.coreAndFasteners()...)
	stays = append(stays, nut)
	// The tiles in the assembly stay, except the center's own: service pries it out first to reach the bolt.
	for _, tile := range a.ofKind(kindTile) {
		if tile.ownerKind == kindCenter && tile.ownerIndex == i {
			continue
		}
		stays = append(stays, tile)
	}
	for j := range a.model.Dimensions.CenterAxes {
		if j == i {
			continue
		}
		others, otherNut := a.stackParts(t, j)
		stays = append(append(stays, others...), otherNut)
	}
	requireSweep(t, sweep{name: fmt.Sprintf("stack %d %s", i, label), movers: rigid, stays: stays,
		dir: a.model.Dimensions.CenterAxes[i], start: start, step: stackStep, rule: stackRule})
}

// requireAssemblyCorners is A1: each corner goes in from 40 mm out along its diagonal. The other seven corners, the
// stacks backed out 5.5 mm and the core with its keys and joint fasteners are in place; the edges go in after the
// corners, so they are absent.
func requireAssemblyCorners(t *testing.T, c paramCase) {
	t.Helper()
	a := buildAssemblyAt(t, c.params, pathChords)
	for i := range a.model.Corners {
		requireCornerPath(t, a, i)
	}
}

// requireAssemblyEdges is A2: each edge goes in from 40 mm out along its bisector, with all corners, the other 11 edges,
// the backed-out stacks and the core in place.
func requireAssemblyEdges(t *testing.T, c paramCase) {
	t.Helper()
	a := buildAssemblyAt(t, c.params, pathChords)
	for i := range a.model.Edges {
		requireEdgePath(t, a, i)
	}
}

// requireAssemblyStacksHome is A3: each stack (center, sleeve and bolt as one rigid set) is driven home from 5.5 mm
// backed out, with all 20 pieces and the other five stacks home.
func requireAssemblyStacksHome(t *testing.T, c paramCase) {
	t.Helper()
	a := buildAssemblyAt(t, c.params, pathChords)
	for i := range a.model.Stacks {
		requireStackPath(t, a, i, stackBackedOut, "driven home from backed out")
	}
}

// requireAssemblyStackLast is A4: the center goes in last, from outside. Each stack comes from 40 mm out to home with all
// 20 pieces and the other five stacks already home. This is also the single-face service path, so the 54 tiles are in
// place except the moving center's own, which service pries out first.
func requireAssemblyStackLast(t *testing.T, c paramCase) {
	t.Helper()
	a := buildAssemblyAt(t, c.params, fitChords)
	for i := range a.model.Stacks {
		requireStackPath(t, a, i, stackStart, "last, from outside")
	}
}
