package cubepuzzle_test

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// checkedPart is a body with its verified mesh, ready for clearance queries.
type checkedPart struct {
	name      string
	body      *decad.Body
	mesh      *decad.MeshSurface
	vertices  []r3.Vec
	triangles [][3]int
	bound     float64
	chord     float64
	lo, hi    r3.Vec // mesh bounding box
}

// checkMesh tessellates the body at the chord with every verification and builds its clearance mesh.
func checkMesh(t *testing.T, ctx context.Context, name string, body *decad.Body, chord float64) checkedPart {
	t.Helper()
	require.True(t, body.IsSolid(), "%s is not solid", name)
	require.NoError(t, heldcheck.Run(ctx, body))
	m, err := body.Tessellate(ctx, units.Millimeters(chord), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err, "%s mesh", name)
	require.True(t, m.BoundaryVerified(), "%s boundary is not verified", name)
	v, f, bound := m.Vertices(), m.Triangles(), m.Bound().Base()
	g, err := decad.NewMeshSurface(ctx, m)
	require.NoError(t, err, "%s gap mesh", name)
	lo, hi := v[0], v[0]
	for _, p := range v {
		lo = r3.Vec{X: min(lo.X, p.X), Y: min(lo.Y, p.Y), Z: min(lo.Z, p.Z)}
		hi = r3.Vec{X: max(hi.X, p.X), Y: max(hi.Y, p.Y), Z: max(hi.Z, p.Z)}
	}
	return checkedPart{name: name, body: body, mesh: g, vertices: v, triangles: f, bound: bound, chord: chord, lo: lo, hi: hi}
}

// requireExteriorWitness proves that some point on a's true boundary lies outside b. The verified mesh puts such a
// point within a.bound of each held vertex, so a held vertex proves it in any of three ways, tried on a sample of up to
// eight vertices: it lies beyond b's bound-expanded box; or a ball of radius a.bound round it lies outside b by Decad's
// distance query (an interior or boundary point has distance zero, so a positive distance excludes both); or its mesh
// distance to b exceeds both bounds and an even ray-crossing count puts it outside b's verified closed mesh. The last
// route covers a part that floats in a cavity of b, where Decad leaves membership undecided.
func requireExteriorWitness(t *testing.T, a, b checkedPart) {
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
		require.NoError(t, heldcheck.Run(t.Context(), b.body))
		d, err := b.body.DistanceToPoint(t.Context(), v, units.Millimeters(b.chord))
		if err == nil && d.Value.Base()-d.Bound.Base() > a.bound+1e-6 {
			return
		}
	}
	require.Failf(t, "no exterior witness", "%s outside %s: none of %d sampled vertices is proven outside", a.name, b.name,
		(len(a.vertices)+stride-1)/stride)
}

// meshOutside reports whether the point lies outside the closed mesh by ray parity. Three rays in fixed, generic
// directions must agree, so a ray that grazes an edge or vertex cannot decide alone. The caller keeps the point farther
// from the mesh than the mesh bound, so the verified mesh and the true solid agree on its side.
func (p checkedPart) meshOutside(q r3.Vec) bool {
	dirs := []r3.Vec{{X: 0.5773, Y: 0.3137, Z: 0.7541}, {X: -0.2711, Y: 0.8219, Z: 0.5017}, {X: 0.1013, Y: -0.4421, Z: 0.8909}}
	for _, d := range dirs {
		crossings := 0
		for _, tri := range p.triangles {
			if rayHitsTriangle(q, d, p.vertices[tri[0]], p.vertices[tri[1]], p.vertices[tri[2]]) {
				crossings++
			}
		}
		if crossings%2 != 0 {
			return false
		}
	}
	return true
}

// rayHitsTriangle is the Moller-Trumbore test for the ray from o along d, counting hits ahead of the origin.
func rayHitsTriangle(o, d, a, b, c r3.Vec) bool {
	e1, e2 := b.Sub(a), c.Sub(a)
	pv := d.Cross(e2)
	det := e1.Dot(pv)
	if math.Abs(det) < 1e-14 {
		return false
	}
	inv := 1 / det
	tv := o.Sub(a)
	u := tv.Dot(pv) * inv
	if u < 0 || u > 1 {
		return false
	}
	qv := tv.Cross(e1)
	v := d.Dot(qv) * inv
	if v < 0 || u+v > 1 {
		return false
	}
	return e2.Dot(qv)*inv > 1e-12
}

// proveApart reports whether a and b are proven farther apart than required. It is the pass/fail verdict: the
// threshold proof stops at the first triangle pair within the limit and never reads the whole distance.
func proveApart(ctx context.Context, a, b *decad.MeshSurface, required float64) (bool, error) {
	return a.ProveFartherThan(ctx, b, units.Millimeters(required))
}

// failedGap returns the proven lower bound of the distance between a and b, for a failure message only. It reads
// the full Distance, so callers use it after proveApart has failed.
func failedGap(ctx context.Context, a, b *decad.MeshSurface) string {
	d, err := a.Distance(ctx, b)
	if err != nil {
		return fmt.Sprintf("unread (%v)", err)
	}
	return fmt.Sprintf("%.6f", d.Lower().Base())
}

// boxesNear reports whether the mesh boxes of a and b, each grown by 1 mm, overlap.
func boxesNear(a, b checkedPart) bool {
	const grow = 1.0
	return a.lo.X-grow <= b.hi.X && b.lo.X-grow <= a.hi.X &&
		a.lo.Y-grow <= b.hi.Y && b.lo.Y-grow <= a.hi.Y &&
		a.lo.Z-grow <= b.hi.Z && b.lo.Z-grow <= a.hi.Z
}

// partKind classifies a body of the assembled cube for the fit table of instructions.md "Part fits".
type partKind int

const (
	kindCorner partKind = iota
	kindEdge
	kindCenter
	kindTile
	kindSleeve
	kindHalf
	kindSpider
	kindKey
	kindCenterBolt
	kindCenterNut
	kindJointBolt
	kindJointNut
)

// assemblyPart is a checked body with its identity: index is its position within its kind (the piece order, the
// stack order, the half order upper then lower), and owner is, for a tile, the kind and index of the piece it sits in.
type assemblyPart struct {
	checkedPart
	kind       partKind
	index      int // position within the kind; for a tile, its position in the whole list
	ownerKind  partKind
	ownerIndex int
}

// assembly is the whole built cube with every body checked.
type assembly struct {
	core  cubepuzzle.CoreKind
	model *cubepuzzle.Model
	parts []assemblyPart
}

// assemblyChords are the mesh chords of an assembly's bodies by body class. A zero tile chord leaves the tiles out of
// the assembly: a check that never uses them does not pay to mesh them.
type assemblyChords struct {
	corner, edge, fit, hemisphere, tile float64
}

// fitChords are the chords of the fit checks (instructions.md "Part fits").
var fitChords = assemblyChords{corner: chordCorner, edge: chordEdge, fit: chordFit, hemisphere: chordHemisphere, tile: chordTile}

// buildAssembly builds the cube for the parameters and checks every body at its fit chord.
func buildAssembly(t *testing.T, p cubepuzzle.Params) *assembly {
	t.Helper()
	return buildAssemblyAt(t, p, fitChords)
}

// buildAssemblyUncached checks every body of the built cube at the chords.
func buildAssemblyUncached(t *testing.T, m *cubepuzzle.Model, p cubepuzzle.Params, ch assemblyChords) *assembly {
	t.Helper()
	a := &assembly{core: p.Core, model: m}
	add := func(kind partKind, index int, name string, body *decad.Body, chord float64) {
		part := assemblyPart{kind: kind, index: index, ownerIndex: -1}
		part.checkedPart = checkMesh(t, t.Context(), name, body, chord)
		a.parts = append(a.parts, part)
	}
	addTiles := func(kind partKind, label string, pieces []cubepuzzle.Piece) {
		if ch.tile == 0 {
			return
		}
		for i, pc := range pieces {
			for j, tile := range pc.Tiles {
				part := assemblyPart{kind: kindTile, index: len(a.parts), ownerKind: kind, ownerIndex: i}
				part.checkedPart = checkMesh(t, t.Context(), fmt.Sprintf("%s %d tile %d", label, i, j), tile, ch.tile)
				a.parts = append(a.parts, part)
			}
		}
	}
	for i, pc := range m.Corners {
		add(kindCorner, i, fmt.Sprintf("corner %d", i), pc.Body, ch.corner)
	}
	for i, pc := range m.Edges {
		add(kindEdge, i, fmt.Sprintf("edge %d", i), pc.Body, ch.edge)
	}
	for i, pc := range m.Centers {
		add(kindCenter, i, fmt.Sprintf("center %d", i), pc.Body, ch.fit)
	}
	addTiles(kindCorner, "corner", m.Corners[:])
	addTiles(kindEdge, "edge", m.Edges[:])
	addTiles(kindCenter, "center", m.Centers[:])
	for i, st := range m.Stacks {
		add(kindSleeve, i, fmt.Sprintf("sleeve %d", i), st.Sleeve, ch.fit)
		add(kindCenterBolt, i, fmt.Sprintf("bolt %d", i), st.Bolt.Body, ch.fit)
		add(kindCenterNut, i, fmt.Sprintf("nut %d", i), st.Nut.Body, ch.fit)
	}
	if p.Core == cubepuzzle.CoreSpider {
		add(kindSpider, 0, "spider", m.Spider, ch.fit)
		return a
	}
	for i := range m.CoreHalves {
		add(kindHalf, i, fmt.Sprintf("half %d", i), m.CoreHalves[i], ch.hemisphere)
		add(kindKey, i, fmt.Sprintf("key %d", i), m.Keys[i], ch.fit)
		add(kindJointBolt, i, fmt.Sprintf("joint bolt %d", i), m.JointBolts[i].Body, ch.fit)
		add(kindJointNut, i, fmt.Sprintf("joint nut %d", i), m.JointNuts[i].Body, ch.fit)
	}
	return a
}

// find returns the part of the kind and index.
func (a *assembly) find(t *testing.T, kind partKind, index int) assemblyPart {
	t.Helper()
	for _, p := range a.parts {
		if p.kind == kind && p.index == index {
			return p
		}
	}
	require.Failf(t, "part not found", "kind %d index %d", kind, index)
	return assemblyPart{}
}

// ofKind returns every part of the kind in index order.
func (a *assembly) ofKind(kinds ...partKind) []assemblyPart {
	var out []assemblyPart
	for _, p := range a.parts {
		if slices.Contains(kinds, p.kind) {
			out = append(out, p)
		}
	}
	return out
}

// coreParts returns the K hemispheres (upper, lower) or the spider.
func (a *assembly) coreParts() []assemblyPart {
	return a.ofKind(kindHalf, kindSpider)
}

// isPiece reports whether the kind is a corner, edge or center block.
func isPiece(k partKind) bool { return k == kindCorner || k == kindEdge || k == kindCenter }

// ownsAxis reports whether the core part touches the seat of the stack on axis `index` (order -Z, +Z, -X, +X, -Y, +Y).
// The spider and the K halves of the seam axes touch every stack; the +Z half (upper, index 0) holds the +Z stack and
// the lower half (index 1) the -Z stack.
func ownsAxis(core assemblyPart, stack int) bool {
	if core.kind == kindSpider || stack >= 2 {
		return true
	}
	return (stack == 0 && core.index == 1) || (stack == 1 && core.index == 0)
}

// fit is the requirement for one pair: the fit class, the proven lower bound it needs, and whether the pair is a
// clamped contact that C1 excludes.
type fit struct {
	class    string
	required float64
	clamped  bool
}

const (
	regularRequired  = 0.35
	tightRequired    = 0.20
	pressRequired    = 0.02
	locationRequired = 0.02
	looseRequired    = 0.50
	hostRequired     = 1e-6 // a fastener in its host: any positive clearance
)

// fitOf returns the fit class of the pair per instructions.md "Part fits". The part kinds are ordered so that the
// smaller kind comes first in each rule; the pair is swapped into that order.
func fitOf(a, b assemblyPart) fit {
	if a.kind > b.kind {
		a, b = b, a
	}
	core := func(p assemblyPart) bool { return p.kind == kindHalf || p.kind == kindSpider }
	switch {
	case a.kind == kindEdge && b.kind == kindCenter:
		return fit{class: "exception: center root round to edge tongue tip", required: regularRequired}
	case a.kind == kindCorner && b.kind == kindEdge:
		// Corner to edge pairs keep the Regular requirement. Their least gap is the edge's J2 round facing the corner's
		// foot edge, 0.420 nominal at the default clearances, the exception "Part fits" lists in instructions.md.
		return fit{class: "corner to edge (least: J2 round to foot edge exception)", required: regularRequired}
	case isPiece(a.kind) && isPiece(b.kind):
		return fit{class: "piece to piece", required: regularRequired}
	case a.kind == kindCenter && b.kind == kindSleeve && a.index == b.index:
		// The whole pair is proven to the Tight bound (bore to journal, shoulder to flange). Its Regular part
		// (counterbore to flange) is proven to 0.35 on clipped meshes in the "AssembledClearance" check.
		return fit{class: "center to its sleeve (bore, journal, shoulder, flange)", required: tightRequired}
	case a.kind == kindCenter && core(b):
		// Tight for the tube end against the seat; the tube against the K bore (Regular) is proven to 0.35 on clipped
		// meshes in the "AssembledClearance" check.
		return fit{class: "center tube to core (bore, seat)", required: tightRequired}
	case isPiece(a.kind) && core(b):
		return fit{class: "piece to core", required: regularRequired}
	case isPiece(a.kind) && b.kind == kindTile && b.ownerKind == a.kind && b.ownerIndex == a.index:
		return fit{class: "tile to its pocket", required: pressRequired}
	case isPiece(a.kind) && b.kind == kindTile:
		return fit{class: "tile to a neighbouring piece", required: regularRequired}
	case a.kind == kindTile && a.ownerKind == kindCenter &&
		(b.kind == kindSleeve || b.kind == kindCenterBolt || b.kind == kindCenterNut) && a.ownerIndex == b.index:
		return fit{class: "head top to tile underside", required: looseRequired}
	case a.kind == kindSleeve && core(b) && ownsAxis(b, a.index):
		return fit{class: "sleeve inner end on the core seat", clamped: true}
	case a.kind == kindSleeve && b.kind == kindCenterBolt && a.index == b.index:
		return fit{class: "bolt head on the sleeve head-pocket floor", clamped: true}
	case a.kind == kindHalf && b.kind == kindHalf:
		return fit{class: "seam", clamped: true}
	case core(a) && b.kind == kindKey:
		return fit{class: "key to key pocket", required: locationRequired}
	case core(a) && (b.kind == kindCenterBolt || b.kind == kindCenterNut):
		return fit{class: "fastener in its host", required: hostRequired}
	case a.kind == kindCenterBolt && b.kind == kindCenterNut && a.index == b.index:
		return fit{class: "bolt thread in its nut", clamped: true}
	case a.kind == kindHalf && a.index == 0 && b.kind == kindJointBolt:
		return fit{class: "joint bolt head on the head-pocket floor", clamped: true}
	case a.kind == kindHalf && (b.kind == kindJointBolt || b.kind == kindJointNut):
		return fit{class: "fastener in its host", required: hostRequired}
	case a.kind == kindJointBolt && b.kind == kindJointNut && a.index == b.index:
		return fit{class: "bolt thread in its nut", clamped: true}
	default:
		return fit{class: "other pairs (regular)", required: regularRequired}
	}
}

// axialFrame returns the plane frame perpendicular to the unit axis at distance a from the origin.
func axialFrame(t *testing.T, axis r3.Vec, a float64) r3.Frame {
	t.Helper()
	ref := r3.Vec{X: 1}
	if math.Abs(axis.X) > 0.9 {
		ref = r3.Vec{Y: 1}
	}
	u := ref.Sub(axis.Scale(ref.Dot(axis)))
	u = u.Scale(1 / u.Len())
	f, err := r3.NewFrame(axis.Scale(a), u, axis.Cross(u))
	require.NoError(t, err)
	return f
}

// sectionOf cuts the body by the plane at the finest chord the body allows.
func sectionOf(t *testing.T, body *decad.Body, f r3.Frame) decad.SectionOutline {
	t.Helper()
	var o decad.SectionOutline
	var err error
	require.NoError(t, heldcheck.Run(t.Context(), body))
	for _, tol := range []float64{0.005, 0.02, 0.05} {
		if o, err = body.SectionOutline(t.Context(), f, units.Millimeters(tol)); err == nil {
			return o
		}
	}
	require.NoError(t, err)
	return o
}

// requireNoSectionOverlap requires that the sections of a and b by the plane do not overlap. With mustReach, both bodies must
// reach the plane, so a wrong axis or height cannot pass by cutting nothing.
func requireNoSectionOverlap(t *testing.T, name string, a, b *decad.Body, f r3.Frame, mustReach bool) {
	t.Helper()
	sa, sb := sectionOf(t, a, f), sectionOf(t, b, f)
	if len(sa.Loops) == 0 || len(sb.Loops) == 0 {
		// A body that the plane misses cannot overlap. A caller that expects both bodies at the plane says so.
		require.False(t, mustReach, "%s: the plane misses a body", name)
		return
	}
	cl, err := sa.Clearance(sb)
	require.NoError(t, err, name)
	require.False(t, cl.Overlaps, "%s: sections overlap", name)
}

// axialRange returns the least and greatest coordinate of the mesh along the unit axis.
func axialRange(p checkedPart, axis r3.Vec) (float64, float64) {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, v := range p.vertices {
		d := v.Dot(axis)
		lo, hi = min(lo, d), max(hi, d)
	}
	return lo, hi
}

// boxAxial returns the least and greatest coordinate of the box along the unit axis.
func boxAxial(b decad.Box, axis r3.Vec) (float64, float64) {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, x := range []float64{b.Min.X, b.Max.X} {
		for _, y := range []float64{b.Min.Y, b.Max.Y} {
			for _, z := range []float64{b.Min.Z, b.Max.Z} {
				d := r3.Vec{X: x, Y: y, Z: z}.Dot(axis)
				lo, hi = min(lo, d), max(hi, d)
			}
		}
	}
	return lo, hi
}

// lateralExtent returns the greatest distance of the box's corners from the line through center along the unit axis,
// measured along each of the two coordinate axes perpendicular to it (a box corner lies farther out than the part
// inside the box). The axis must be a coordinate axis.
func lateralExtent(b decad.Box, center, axis r3.Vec) float64 {
	worst := 0.0
	for _, x := range []float64{b.Min.X, b.Max.X} {
		for _, y := range []float64{b.Min.Y, b.Max.Y} {
			for _, z := range []float64{b.Min.Z, b.Max.Z} {
				d := r3.Vec{X: x, Y: y, Z: z}.Sub(center)
				d = d.Sub(axis.Scale(d.Dot(axis)))
				worst = max(worst, math.Abs(d.X), math.Abs(d.Y), math.Abs(d.Z))
			}
		}
	}
	return worst
}

// loopGap returns the least distance between the polylines of two closed loops, from each loop's vertices to the
// other's segments.
func loopGap(a, b []r3.Vec) float64 {
	best := math.Inf(1)
	for _, pair := range [2][2][]r3.Vec{{a, b}, {b, a}} {
		for _, p := range pair[0] {
			for i := range pair[1] {
				q0, q1 := pair[1][i], pair[1][(i+1)%len(pair[1])]
				seg := q1.Sub(q0)
				t := 0.0
				if n := seg.Dot(seg); n > 0 {
					t = math.Max(0, math.Min(1, p.Sub(q0).Dot(seg)/n))
				}
				best = min(best, p.Sub(q0.Add(seg.Scale(t))).Len())
			}
		}
	}
	return best
}

// requireMaterialGap cuts the body by each plane and requires every pair of distinct section loops (a pocket and
// another pocket, or a pocket and the outer boundary) to stay at least minGap apart, less both loops' proven distance
// to the true surface. It returns the least gap seen with the plane where it occurs. A pair of loops that the
// plane merges is one loop; minLoops makes such a merge fail.
func requireMaterialGap(t *testing.T, name string, body *decad.Body, planes []r3.Frame, minLoops int, minGap float64) float64 {
	t.Helper()
	least := math.Inf(1)
	failed := 0
	for _, f := range planes {
		o := sectionOf(t, body, f)
		// A pocket that breaks through merges its loop into its neighbour's, so the loop count must not fall.
		require.GreaterOrEqual(t, len(o.Loops), minLoops, "%s: section at %v has too few loops (a pocket broke through?)", name,
			f.Origin())
		slack := 2*o.OffSurface.Base() + 1e-9
		for i := range o.Loops {
			for j := i + 1; j < len(o.Loops); j++ {
				gap := loopGap(o.Loops[i], o.Loops[j])
				least = min(least, gap)
				if gap < minGap-slack {
					failed++
					if failed <= 10 {
						t.Errorf("%s: loops %d and %d of the section at %v keep %.4f of material, need %.2f", name, i, j,
							f.Origin(), gap, minGap)
					}
				}
			}
		}
	}
	require.Zero(t, failed, "%s: %d loop pairs keep too little material", name, failed)
	return least
}

// clipAtPlane returns the part cut exactly at the plane of axial coordinate a along the unit axis, keeping the side
// at or above a (keepAbove) or at or below it. A triangle that crosses the plane is cut there and re-triangulated, so a
// long wall triangle keeps the stretch of it that lies inside the region. The clearance mesh keeps the part's bound.
func clipAtPlane(t *testing.T, p checkedPart, axis r3.Vec, a float64, keepAbove bool) checkedPart {
	t.Helper()
	vs := slices.Clone(p.vertices)
	side := func(v r3.Vec) float64 {
		if keepAbove {
			return v.Dot(axis) - a
		}
		return a - v.Dot(axis)
	}
	cut := map[[2]int]int{}
	crossing := func(i, j int) int {
		key := [2]int{min(i, j), max(i, j)}
		if k, ok := cut[key]; ok {
			return k
		}
		pi, pj := p.vertices[key[0]], p.vertices[key[1]]
		si, sj := side(pi), side(pj)
		v := pi.Add(pj.Sub(pi).Scale(si / (si - sj)))
		vs = append(vs, v)
		cut[key] = len(vs) - 1
		return len(vs) - 1
	}
	var kept [][3]int
	for _, tri := range p.triangles {
		var poly []int
		for k := range 3 {
			i, j := tri[k], tri[(k+1)%3]
			in, jn := side(p.vertices[i]) >= 0, side(p.vertices[j]) >= 0
			if in {
				poly = append(poly, i)
			}
			if in != jn {
				poly = append(poly, crossing(i, j))
			}
		}
		// Drop repeated points (a vertex exactly on the plane) and fan-triangulate what remains.
		var clean []int
		for _, k := range poly {
			if len(clean) == 0 || vs[clean[len(clean)-1]].Sub(vs[k]).Len() > 1e-12 {
				clean = append(clean, k)
			}
		}
		for len(clean) > 1 && vs[clean[0]].Sub(vs[clean[len(clean)-1]]).Len() <= 1e-12 {
			clean = clean[:len(clean)-1]
		}
		for k := 1; k+1 < len(clean); k++ {
			u, v := vs[clean[k]].Sub(vs[clean[0]]), vs[clean[k+1]].Sub(vs[clean[0]])
			if u.Cross(v).Len() > 1e-12 {
				kept = append(kept, [3]int{clean[0], clean[k], clean[k+1]})
			}
		}
	}
	require.NotEmpty(t, kept, "%s: the clip keeps no triangle", p.name)
	mb, err := decad.NewMeshBody(t.Context(), vs, kept)
	require.NoError(t, err, p.name)
	g, err := decad.NewMeshBodySurface(t.Context(), mb, units.Millimeters(p.bound))
	require.NoError(t, err, p.name)
	out := p
	out.mesh, out.vertices, out.triangles = g, vs, kept
	return out
}

// requireWallKept requires that the clipped part still holds a vertex of the wall it stands for: a vertex at the
// given distance from the line through center along the unit axis (within tol) and at an axial coordinate in
// [aLo, aHi]. A clip that dropped the wall would pass any clearance check, so each clipped check asserts this first.
func requireWallKept(t *testing.T, what string, p checkedPart, center, axis r3.Vec, radius, tol, aLo, aHi float64) {
	t.Helper()
	for _, v := range p.vertices {
		d := v.Sub(center)
		a := d.Dot(axis)
		if a < aLo || a > aHi {
			continue
		}
		if math.Abs(d.Sub(axis.Scale(a)).Len()-radius) <= tol {
			return
		}
	}
	require.Failf(t, "wall not kept", "%s: %s holds no vertex at radius %g between %g and %g", what, p.name, radius, aLo, aHi)
}

// requireAssembledClearance is the body of C1 and C3 for one parameter case: every pair of bodies whose boxes, grown by
// 1 mm, overlap meets the required proven lower bound of its fit class, except the clamped contacts; the Regular
// sub-fits of the center fits are proven on clipped meshes; and each body of a checked pair has a boundary point outside
// the other.
func requireAssembledClearance(t *testing.T, c paramCase) {
	t.Helper()
	a := buildAssembly(t, c.params)
	var failures []string
	nFail := 0
	pairs := map[string]int{}
	type pair struct{ i, j int }
	var checked []pair
	for i := range a.parts {
		for j := i + 1; j < len(a.parts); j++ {
			pa, pb := a.parts[i], a.parts[j]
			if !boxesNear(pa.checkedPart, pb.checkedPart) {
				continue
			}
			f := fitOf(pa, pb)
			if f.clamped {
				pairs[f.class+" (clamped, see the ClampedContacts check)"]++
				continue
			}
			pairs[f.class]++
			ok, err := proveApart(t.Context(), pa.mesh, pb.mesh, f.required)
			require.NoError(t, err, "%s and %s", pa.name, pb.name)
			if !ok {
				nFail++
				if len(failures) < 10 {
					failures = append(failures, fmt.Sprintf("%s and %s (%s): need %.3f, proven lower bound %s",
						pa.name, pb.name, f.class, f.required, failedGap(t.Context(), pa.mesh, pb.mesh)))
				}
				continue
			}
			checked = append(checked, pair{i, j})
		}
	}
	for _, class := range sortedKeys(pairs) {
		t.Logf("C1 %s: %d pairs", class, pairs[class])
	}
	require.Zero(t, nFail, "%d pairs fail; first %d: %s", nFail, len(failures), strings.Join(failures, "; "))

	// The center fits of the table mix Regular and Tight sub-fits that one pair minimum cannot separate. The pair
	// above is proven to the Tight bound; the Regular sub-fits are proven to 0.35 on clipped meshes: the
	// counterbore wall against the sleeve flange (center triangles above the shoulder), and the tube against the K
	// bore wall (core triangles above the bore floor round, a >= Seat + 0.6; the K core only).
	dm := a.model.Dimensions
	for i, axis := range dm.CenterAxes {
		center, sleeve := a.find(t, kindCenter, i), a.find(t, kindSleeve, i)
		wall := clipAtPlane(t, center.checkedPart, axis, dm.CenterShoulder+0.05, true)
		// The counterbore wall (radius 3.65) must reach both ends of the kept stretch.
		requireWallKept(t, "counterbore wall", wall, r3.Vec{}, axis, cubepuzzle.CounterboreRadius, 0.01,
			dm.CenterShoulder+0.05, dm.CenterShoulder+0.06)
		requireWallKept(t, "counterbore wall", wall, r3.Vec{}, axis, cubepuzzle.CounterboreRadius, 0.01,
			dm.PocketFloor-1, dm.PocketFloor+1)
		ok, err := proveApart(t.Context(), wall.mesh, sleeve.mesh, regularRequired)
		require.NoError(t, err)
		if !ok {
			require.Failf(t, "counterbore wall too close", "center %d counterbore wall and sleeve flange: need %.2f, proven %s",
				i, regularRequired, failedGap(t.Context(), wall.mesh, sleeve.mesh))
		}
		t.Logf("C1 %s center %d counterbore wall to flange: proven above %.2f", c.name, i, regularRequired)
		if c.params.Core == cubepuzzle.CoreSpider {
			continue
		}
		for _, core := range a.coreParts() {
			if !ownsAxis(core, i) {
				continue
			}
			bore := clipAtPlane(t, core.checkedPart, axis, cubepuzzle.Seat+0.6, true)
			requireWallKept(t, "K bore wall", bore, r3.Vec{}, axis, cubepuzzle.KBoreRadius, 0.01, cubepuzzle.Seat+0.6,
				cubepuzzle.Seat+0.61)
			requireWallKept(t, "K bore wall", bore, r3.Vec{}, axis, cubepuzzle.KBoreRadius, 0.01, dm.RK-3, dm.RK+1)
			ok, err := proveApart(t.Context(), center.mesh, bore.mesh, regularRequired)
			require.NoError(t, err)
			if !ok {
				require.Failf(t, "tube too close", "center %d tube and %s bore wall: need %.2f, proven %s", i, core.name,
					regularRequired, failedGap(t.Context(), center.mesh, bore.mesh))
			}
			t.Logf("C1 %s center %d tube to %s bore wall: proven above %.2f", c.name, i, core.name, regularRequired)
		}
	}

	// C3: an exterior witness of each body outside the other, so the separated surfaces cannot hide a body
	// that sits inside another.
	for _, p := range checked {
		requireExteriorWitness(t, a.parts[p.i].checkedPart, a.parts[p.j].checkedPart)
		requireExteriorWitness(t, a.parts[p.j].checkedPart, a.parts[p.i].checkedPart)
	}
	t.Logf("C3 %s: %d pairs with exterior witnesses both ways", c.name, len(checked))
}
