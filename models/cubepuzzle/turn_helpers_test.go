package cubepuzzle_test

import (
	"context"
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// turnLayer is one outer layer of the cube: the face axis it turns about and the index of its center (and so of its
// stack) in the order -Z, +Z, -X, +X, -Y, +Y.
type turnLayer struct {
	name        string
	axis        r3.Vec
	centerIndex int
}

// turnLayers are the three outer layers +X, +Y and +Z; one outer layer per axis suffices (instructions.md "Assembly and
// disassembly", turning argument).
var turnLayers = []turnLayer{
	{"+X", r3.Vec{X: 1}, 3},
	{"+Y", r3.Vec{Y: 1}, 5},
	{"+Z", r3.Vec{Z: 1}, 1},
}

// layerSplit is the turning set of a layer and what stays.
type layerSplit struct {
	turning    []assemblyPart // the nine pieces of the layer with their tiles
	stationary []assemblyPart // everything else except the layer's own stack
	ownStack   []assemblyPart // the layer's center sleeve, bolt and nut
}

// splitLayer sorts the parts into the layer's turning set, its own stack and the stationary rest.
func splitLayer(t *testing.T, a *assembly, l turnLayer) layerSplit {
	t.Helper()
	inLayer := func(d r3.Vec) bool { return d.Dot(l.axis) > 0.5 }
	pieceDir := func(kind partKind, i int) r3.Vec {
		switch kind {
		case kindCorner:
			return a.model.Corners[i].Dir
		case kindEdge:
			return a.model.Edges[i].Dir
		default:
			return a.model.Centers[i].Dir
		}
	}
	var s layerSplit
	pieces := 0
	for _, p := range a.parts {
		switch {
		case isPiece(p.kind) && inLayer(pieceDir(p.kind, p.index)):
			s.turning = append(s.turning, p)
			pieces++
		case p.kind == kindTile && inLayer(pieceDir(p.ownerKind, p.ownerIndex)):
			s.turning = append(s.turning, p)
		case (p.kind == kindSleeve || p.kind == kindCenterBolt || p.kind == kindCenterNut) && p.index == l.centerIndex:
			s.ownStack = append(s.ownStack, p)
		default:
			s.stationary = append(s.stationary, p)
		}
	}
	require.Equal(t, 9, pieces, "layer %s turns nine pieces", l.name)
	return s
}

// turned returns the part turned about the layer axis by the angle in radians, with a clearance surface refitted from the
// part's own (decad.MeshSurface.Transformed). The result carries the mesh, the box and the bound only. Its vertices, triangles and
// body are nil, so it serves clearance queries (boxesNear, the mesh) and nothing that reads the surface; the vertex
// helpers (turnSeparated, maxRadiusAbout, requireExteriorWitness) take the unturned part.
func turned(t *testing.T, p assemblyPart, axis r3.Vec, angle float64) assemblyPart {
	t.Helper()
	g, err := rotated(t.Context(), p.mesh, axis, angle)
	require.NoError(t, err, p.name)
	box := g.Bounds()
	out := p
	out.checkedPart = checkedPart{name: p.name, mesh: g, bound: g.Bound().Base(), chord: p.chord, lo: box.Min, hi: box.Max}
	return out
}

// rotated returns the surface turned about the axis through the origin by the angle in radians.
func rotated(ctx context.Context, s *decad.MeshSurface, axis r3.Vec, angle float64) (*decad.MeshSurface, error) {
	turn, err := r3.Rotation(axis, units.Radians(angle))
	if err != nil {
		return nil, err
	}
	return s.Transformed(ctx, turn)
}

// turnSeparated reports whether the mover stays farther than clearance from the fixed part at every angle of a turn
// about the axis through the origin. It uses two things a turn keeps: every point's distance to the origin and its
// position along the axis. If the distance ranges of the two boundaries, or their axial ranges, are apart by more than
// the clearance and both mesh bounds, no pair of boundary points comes closer at any angle. This proves the whole turn
// for the pair, which sampled angles cannot.
func turnSeparated(t *testing.T, mover, fixed checkedPart, axis r3.Vec, clearance float64) bool {
	t.Helper()
	require.NotEmpty(t, mover.vertices, "%s: turnSeparated needs the unturned part", mover.name)
	require.NotEmpty(t, fixed.vertices, "%s: turnSeparated needs the unturned part", fixed.name)
	margin := mover.bound + fixed.bound + 1e-6
	u := axis.Scale(1 / axis.Len())
	axialGap := func(a, b checkedPart) float64 {
		alo, ahi := axialRange(a, u)
		blo, bhi := axialRange(b, u)
		return max(alo-bhi, blo-ahi)
	}
	if axialGap(mover, fixed)-margin > clearance {
		return true
	}
	// A mesh point's distance to the origin is convex along each triangle, so the greatest distance of the boundary
	// is at a vertex; the least comes from the mesh distance query.
	near := func(p checkedPart) float64 {
		r, err := p.mesh.DistanceToPoint(t.Context(), r3.Vec{})
		require.NoError(t, err, p.name)
		return r.MeshDistance.Value.Base()
	}
	far := func(p checkedPart) float64 {
		r := 0.0
		for _, v := range p.vertices {
			r = max(r, v.Len())
		}
		return r
	}
	radialGap := max(near(mover)-far(fixed), near(fixed)-far(mover))
	return radialGap-margin > clearance
}

// maxRadiusAbout returns the part's greatest distance from the axis through the origin.
func maxRadiusAbout(p checkedPart, axis r3.Vec) float64 {
	r := 0.0
	for _, v := range p.vertices {
		r = max(r, v.Sub(axis.Scale(v.Dot(axis))).Len())
	}
	return r
}

// motionChords are the chords of the continuous turn T2 (design D17 "Mesh chords"): 0.02, corners 0.025, and no tiles.
var motionChords = assemblyChords{corner: chordCorner, edge: 0.02, fit: 0.02, hemisphere: chordHemisphere}

// ownStackChords are the fit chords without tiles: T3 turns the center against its stack and the core only.
var ownStackChords = assemblyChords{corner: chordCorner, edge: chordEdge, fit: chordFit, hemisphere: chordHemisphere}

// turnAngles are the sampled angles of T1 and T3 in degrees.
var turnAngles = []float64{15, 30, 45, 60, 75, 90}

func radians(degrees float64) float64 { return degrees * math.Pi / 180 }

// Turn requirements: the gallery Regular minimum for pieces, the Tight class for the turning center against its own
// stack and the core (T3), and the Loose class for the turning center's tile against the stack's head.
const (
	motionClearance = 0.30
	// turnIntervals is 512, not the design's 128. The midpoint clearance is 0.30 plus (R + bound) pi / (4 N) + 1e-6, and
	// a corner reaches R of about 39 to 40 from the turn axis. At N = 128 that is 0.30 + 0.24 = 0.54 or more, above the
	// 0.45 nominal gap of every adjacent pair (proven 0.416 or less), so the first interval would fail for any assembly
	// that meets the design's own gaps. At N = 512 the allowance is about 0.06.
	turnIntervals = 512
)

// isCore reports whether the part is a K hemisphere or the spider.
func isCore(p assemblyPart) bool { return p.kind == kindHalf || p.kind == kindSpider }

// turnRequired returns the clearance that a turning part must keep to another part, or zero when the pair is not
// checked in a turn.
func turnRequired(l turnLayer, mover, other assemblyPart) float64 {
	isCenter := mover.kind == kindCenter && mover.index == l.centerIndex
	centerTile := mover.kind == kindTile && mover.ownerKind == kindCenter && mover.ownerIndex == l.centerIndex
	switch {
	case isCenter && (isCore(other) || other.index == l.centerIndex && (other.kind == kindSleeve ||
		other.kind == kindCenterBolt || other.kind == kindCenterNut)):
		return tightRequired
	case centerTile && other.index == l.centerIndex && (other.kind == kindSleeve || other.kind == kindCenterBolt ||
		other.kind == kindCenterNut):
		return looseRequired
	default:
		return regularRequired
	}
}

// cubeTestWorkers defaults to two within the 3 GiB test limit. Larger runners may opt in to at most four.
func cubeTestWorkers() int {
	workers := 2
	if value, err := strconv.Atoi(os.Getenv("CUBEPUZZLE_TEST_WORKERS")); err == nil && value >= 1 && value <= 4 {
		workers = value
	}
	return min(runtime.GOMAXPROCS(0), workers)
}

// turnPairResult stores one pair's outcome until the caller reduces the results in the original order.
type turnPairResult struct {
	checked, clear bool
	err            error
}
type turnIntervalResult struct {
	err   error
	pairs []turnPairResult
}

// checkTurnIntervals runs independent midpoint checks with a bounded number of rotated surfaces live at once.
// The input meshes are immutable. Each worker writes to its own result index, and the caller reports failures.
func checkTurnIntervals(m checkedPart, fixed []assemblyPart, axis r3.Vec, clearance float64, workers int) []turnIntervalResult {
	return checkTurnIntervalsWithHooks(m, fixed, axis, clearance, workers, nil, nil)
}

// Hooks let the test hold one worker while another checks its own rotated surface.
func checkTurnIntervalsWithHooks(m checkedPart, fixed []assemblyPart, axis r3.Vec, clearance float64, workers int, before, after func(int)) []turnIntervalResult {
	results := make([]turnIntervalResult, turnIntervals)
	workers = max(1, min(workers, turnIntervals))
	jobs := make(chan int)
	var wg sync.WaitGroup
	ctx := context.Background()
	for range workers {
		wg.Go(func() {
			for i := range jobs {
				angle := (float64(i) + .5) * math.Pi / (2 * turnIntervals)
				posed, err := rotated(ctx, m.mesh, axis, angle)
				if err != nil {
					results[i].err = err
					continue
				}
				if before != nil {
					before(i)
				}
				box := posed.Bounds()
				moved := checkedPart{mesh: posed, lo: box.Min, hi: box.Max}
				pairs := make([]turnPairResult, len(fixed))
				for j, f := range fixed {
					if !boxesNear(moved, f.checkedPart) {
						continue
					}
					clear, err := posed.ProveFartherThan(ctx, f.mesh, units.Millimeters(clearance))
					pairs[j] = turnPairResult{checked: true, clear: clear, err: err}
				}
				results[i].pairs = pairs
				if after != nil {
					after(i)
				}
			}
		})
	}
	for i := range turnIntervals {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return results
}

// turnReduction keeps checks and failures in the serial interval-then-pair order.
type turnReduction struct {
	checks, nFail int
	failures      []string
	err           error
	errContext    string
}

func reduceTurnResults(mover string, fixed []assemblyPart, results []turnIntervalResult) turnReduction {
	var out turnReduction
	for i, result := range results {
		if result.err != nil {
			out.err = result.err
			out.errContext = mover
			return out
		}
		for j, pair := range result.pairs {
			if !pair.checked {
				continue
			}
			if pair.err != nil {
				out.err = pair.err
				out.errContext = fmt.Sprintf("%s and %s, interval %d", mover, fixed[j].name, i)
				return out
			}
			out.checks++
			if !pair.clear {
				out.nFail++
				if len(out.failures) < 10 {
					out.failures = append(out.failures, fmt.Sprintf("%s and %s, interval %d", mover, fixed[j].name, i))
				}
			}
		}
	}
	return out
}

// requireContinuousTurn is T2, the continuous turn, for one parameter case and one outer layer. The sweep of one layer
// takes about 60 s. It is a motion check, not a fit check: 512 midpoints over 90 degrees (turnIntervals), each at the clearance 0.30 + (R + bound) pi / (4 512) + 1e-6, where R is
// the part's greatest distance from the axis. A point at radius r moves at most r delta / 2 from the midpoint over an
// interval of delta radians, so charging that to each midpoint covers the whole interval. The meshes use the motion
// chords (0.02, corners 0.025). A pair whose distance to the origin or position along the axis already keeps it apart
// (turnSeparated) is proven for every angle at once and needs no midpoints. The turning blocks start with exterior
// witnesses against the parts they might hide inside. The assembly leaves the tiles out: each tile lies inside its
// piece's block box and 26.4 mm or more from the origin along the face normal (requireTileBounds), so the
// layer-plane gap between the layers covers it in every turn.
func requireContinuousTurn(t *testing.T, c paramCase, l turnLayer) {
	t.Helper()
	a := buildAssemblyAt(t, c.params, motionChords)
	start := time.Now()
	s := splitLayer(t, a, l)
	var movers, fixed []assemblyPart
	for _, p := range s.turning {
		if isPiece(p.kind) {
			movers = append(movers, p)
		}
	}
	for _, p := range s.stationary {
		if p.kind != kindTile {
			fixed = append(fixed, p)
		}
	}
	// The turning center spins on its own stack and the core, a surface of revolution against surfaces of
	// revolution (T3); the other movers still pass the own stack.
	fixedFor := func(mover assemblyPart) []assemblyPart {
		if mover.kind != kindCenter {
			return append(append([]assemblyPart{}, fixed...), s.ownStack...)
		}
		var out []assemblyPart
		for _, f := range fixed {
			if !isCore(f) {
				out = append(out, f)
			}
		}
		return out
	}

	// C3: an exterior witness of each mover outside each nearby fixed part, and the reverse.
	for _, m := range movers {
		for _, f := range fixedFor(m) {
			if boxesNear(m.checkedPart, f.checkedPart) {
				requireExteriorWitness(t, m.checkedPart, f.checkedPart)
				requireExteriorWitness(t, f.checkedPart, m.checkedPart)
			}
		}
	}

	var failures []string
	nFail, checks, separated, swept := 0, 0, 0, 0
	for _, m := range movers {
		var open []assemblyPart
		for _, f := range fixedFor(m) {
			if turnSeparated(t, m.checkedPart, f.checkedPart, l.axis, motionClearance) {
				separated++
				continue
			}
			open = append(open, f)
		}
		swept += len(open)
		if len(open) == 0 {
			continue
		}
		radius := maxRadiusAbout(m.checkedPart, l.axis)
		displacement := (radius+m.bound)*math.Pi/(4*turnIntervals) + 1e-6
		results := checkTurnIntervals(m.checkedPart, open, l.axis, motionClearance+displacement, cubeTestWorkers())
		reduced := reduceTurnResults(m.name, open, results)
		require.NoError(t, reduced.err, reduced.errContext)
		checks += reduced.checks
		nFail += reduced.nFail
		if len(failures) < 10 {
			failures = append(failures, reduced.failures[:min(len(reduced.failures), 10-len(failures))]...)
		}
	}
	require.Positive(t, swept, "layer %s sweeps no pair", l.name)
	require.Zero(t, nFail, "layer %s: %d of %d checks fail; first %d: %s", l.name, nFail, checks, len(failures),
		strings.Join(failures, "; "))
	t.Logf("T2 %s layer %s: %d pairs proven for every angle, %d swept with %d interval checks in %v", c.name,
		l.name, separated, swept, checks, time.Since(start))
}

// requireTurnSampled is T1: sampled turns. For each outer layer the nine pieces with their tiles turn about the layer
// axis; at 15 to 90 degrees every turning part keeps its fit clearance to every stationary part, including the layer's
// own stack.
func requireTurnSampled(t *testing.T, c paramCase) {
	t.Helper()
	a := buildAssembly(t, c.params)
	for _, l := range turnLayers {
		t.Run(l.name, func(t *testing.T) {
			start := time.Now()
			s := splitLayer(t, a, l)
			others := append(append([]assemblyPart{}, s.stationary...), s.ownStack...)
			var failures []string
			nFail, pairs := 0, 0
			for _, deg := range turnAngles {
				for _, tp := range s.turning {
					m := turned(t, tp, l.axis, radians(deg))
					for _, other := range others {
						if !boxesNear(m.checkedPart, other.checkedPart) {
							continue
						}
						required := turnRequired(l, tp, other)
						clear, err := m.mesh.ProveFartherThan(t.Context(), other.mesh, units.Millimeters(required))
						require.NoError(t, err, "%s and %s", tp.name, other.name)
						pairs++
						if clear {
							continue
						}
						nFail++
						if len(failures) < 10 {
							// The proven lower bound is for the message only; the verdict is the clearance query's.
							d, err := m.mesh.Distance(t.Context(), other.mesh)
							require.NoError(t, err, "%s and %s", tp.name, other.name)
							lower := d.Lower().Base()
							failures = append(failures, fmt.Sprintf("%s turned %g and %s: need %.2f, proven %.6f",
								tp.name, deg, other.name, required, lower))
						}
					}
				}
			}
			require.Positive(t, pairs, "layer %s", l.name)
			require.Zero(t, nFail, "layer %s: %d of %d pairs fail; first %d: %s", l.name, nFail, pairs, len(failures),
				strings.Join(failures, "; "))
			t.Logf("T1 %s layer %s: %d pairs checked in %v", c.name, l.name, pairs, time.Since(start))
		})
	}
}

// requireTurnContinuous returns the T2 check of one outer layer, which the case's checks list as TurnContinuousX, Y or Z
// (requireContinuousTurn states it).
func requireTurnContinuous(layer int) func(*testing.T, paramCase) {
	return func(t *testing.T, c paramCase) {
		t.Helper()
		requireContinuousTurn(t, c, turnLayers[layer])
	}
}

// requireTurnOwnStack is T3: the turning center against its own sleeve, bolt, nut and the core, at 0, 15, ..., 90
// degrees, 0.20 or more (Tight). Both sides are surfaces of revolution about the axis within 2 mm of each other
// (instructions.md "Assembly and disassembly"), so the clearance is the same at every angle; the samples confirm it.
func requireTurnOwnStack(t *testing.T, c paramCase) {
	t.Helper()
	a := buildAssemblyAt(t, c.params, ownStackChords)
	for _, l := range turnLayers {
		t.Run(l.name, func(t *testing.T) {
			start := time.Now()
			center := a.find(t, kindCenter, l.centerIndex)
			var partners []assemblyPart
			partners = append(partners, a.find(t, kindSleeve, l.centerIndex), a.find(t, kindCenterBolt, l.centerIndex),
				a.find(t, kindCenterNut, l.centerIndex))
			partners = append(partners, a.coreParts()...)
			for _, deg := range append([]float64{0}, turnAngles...) {
				m := turned(t, center, l.axis, radians(deg))
				for _, p := range partners {
					ok, err := proveApart(t.Context(), m.mesh, p.mesh, tightRequired)
					require.NoError(t, err)
					if !ok {
						require.Failf(t, "own stack too close", "layer %s center turned %g and %s: need %.2f, proven %s",
							l.name, deg, p.name, tightRequired, failedGap(t.Context(), m.mesh, p.mesh))
					}
				}
			}
			t.Logf("T3 %s layer %s in %v", c.name, l.name, time.Since(start))
		})
	}
}
