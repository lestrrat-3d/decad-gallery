package clamparm_test

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/decad-gallery/internal/m5fastener"
	"github.com/lestrrat-3d/decad-gallery/models/clamparm"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

const (
	asmPartTol     = 0.05 // chord tolerance of the printed parts' meshes (some bodies' held meshes bound 0.021)
	asmHardwareTol = 0.01 // chord tolerance of the hardware's meshes
	asmPlaneTol    = 0.01 // a vertex lies on a plane within this distance
	asmHexCorner   = 4.6188
	asmHexAngle    = 1.0 // degrees: a hexagon's corners lie on 60 degree steps from the reference direction
	asmKnobNutDep  = 9.0
	asmAdptNutDep  = 10.3
)

// asmSite is a bolt site moved into the case's world frame.
type asmSite struct {
	head, dir, corner r3.Vec
	length            float64
}

func (s asmSite) tip() float64 { return m5fastener.HeadPocketDepth + s.length }

func asmWorldSite(xf r3.Transform, s m5fastener.Site) asmSite {
	return asmSite{head: xf.Apply(s.Head), dir: xf.ApplyDir(s.Dir), corner: xf.ApplyDir(s.Corner), length: s.Length}
}

// asmAxis measures vertices against an axis: along is the distance along the axis from its origin and lateral the
// distance from the axis line. angle is the direction angle of the vertex round the axis from ref, in degrees.
type asmAxis struct{ origin, dir, ref r3.Vec }

func (a asmAxis) along(v r3.Vec) float64 { return v.Sub(a.origin).Dot(a.dir) }

func (a asmAxis) lateral(v r3.Vec) float64 {
	d := v.Sub(a.origin)
	return d.Sub(a.dir.Scale(d.Dot(a.dir))).Len()
}

func (a asmAxis) angle(v r3.Vec) float64 {
	d := v.Sub(a.origin)
	perp := d.Sub(a.dir.Scale(d.Dot(a.dir)))
	second := a.dir.Cross(a.ref)
	return math.Atan2(perp.Dot(second), perp.Dot(a.ref)) * 180 / math.Pi
}

// requireOnHexagon requires the vertex's angle to be a multiple of 60 degrees from the axis reference.
func requireOnHexagon(t *testing.T, a asmAxis, v r3.Vec, what string) {
	t.Helper()
	off := math.Mod(math.Abs(a.angle(v)), 60)
	off = math.Min(off, 60-off)
	require.Less(t, off, asmHexAngle, "%s corner is off the hexagon's corner directions at %v", what, v)
}

// asmPlaneVertices lists the mesh vertices on the plane along = at with lateral distance in [lo, hi].
func asmPlaneVertices(mesh *decad.Mesh, a asmAxis, at, lo, hi float64) []r3.Vec {
	var out []r3.Vec
	for _, v := range mesh.Vertices() {
		l := a.lateral(v)
		if math.Abs(a.along(v)-at) <= asmPlaneTol && l >= lo && l <= hi {
			out = append(out, v)
		}
	}
	return out
}

// boltPocketPart names the printed part whose pocket holds each bolt's head.
func boltPocketPart(m *clamparm.Model, i int) clamparm.Part {
	return [6]clamparm.Part{m.Clamp, m.Swivel, m.Links[0], m.Links[1], m.ScrewKnobs[1], m.ScrewKnobs[0]}[i]
}

// boltTerminalPart is the printed part past the bolt's tip along its direction.
func boltTerminalPart(m *clamparm.Model, i int) clamparm.Part {
	return [6]clamparm.Part{m.Knobs[0], m.Knobs[1], m.Knobs[2], m.Knobs[3], m.Adapter, m.Pad}[i]
}

// nutPocketPart is the printed part whose pocket holds each nut, and the pocket's depth from its floor.
func nutPocketPart(m *clamparm.Model, i int) (clamparm.Part, float64) {
	parts := [6]clamparm.Part{m.Knobs[0], m.Knobs[1], m.Knobs[2], m.Knobs[3], m.Clamp, m.Adapter}
	depths := [6]float64{asmKnobNutDep, asmKnobNutDep, asmKnobNutDep, asmKnobNutDep, m5fastener.NutCavityHeight,
		asmAdptNutDep}
	return parts[i], depths[i]
}

// asmWorldSites lists the six bolt sites in model order, in the case's world frame.
func asmWorldSites(t testing.TB, c asmCase, d clamparm.Dimensions) [6]asmSite {
	t.Helper()
	xf := asmWorld(t, c.params)
	return [6]asmSite{
		asmWorldSite(xf, d.PanSite), asmWorldSite(xf, d.JointSites[0]), asmWorldSite(xf, d.JointSites[1]),
		asmWorldSite(xf, d.JointSites[2]), asmWorldSite(xf, d.StudSite), asmWorldSite(xf, d.ScrewSite),
	}
}

// asmWorldNutFrames lists the six nut frames in model order, in the case's world frame.
func asmWorldNutFrames(t testing.TB, c asmCase, d clamparm.Dimensions) [6]asmAxis {
	t.Helper()
	xf := asmWorld(t, c.params)
	frames := [6]r3.Frame{d.KnobNutFrames[0], d.KnobNutFrames[1], d.KnobNutFrames[2], d.KnobNutFrames[3],
		d.JawNutFrame, d.AdapterNutFrame}
	var out [6]asmAxis
	for i, f := range frames {
		out[i] = asmAxis{origin: xf.Apply(f.Origin()), dir: xf.ApplyDir(f.N()), ref: xf.ApplyDir(f.U())}
	}
	return out
}

// requireOnHexagonIfCorner checks the direction of a head vertex that lies on the corner circle.
func requireOnHexagonIfCorner(t *testing.T, a asmAxis, v r3.Vec, what string) {
	t.Helper()
	if a.lateral(v) > asmHexCorner-0.02 {
		requireOnHexagon(t, a, v, what)
	}
}

// asmHardwareAxes returns each hardware body's own axis, in the order of the case's n bodies, for the section proofs.
// The hardware starts at first: the bolts, then the nuts.
func asmHardwareAxes(t *testing.T, c asmCase, m *clamparm.Model, n, first int) []asmAxis {
	t.Helper()
	axes := make([]asmAxis, n)
	sites := asmWorldSites(t, c, m.Dimensions)
	for i, site := range sites {
		axes[first+i] = asmAxis{origin: site.head, dir: site.dir, ref: site.corner}
	}
	for i, f := range asmWorldNutFrames(t, c, m.Dimensions) {
		axes[first+len(sites)+i] = f
	}
	return axes
}

// asmPair is a hardware body against a body it touches or passes.
type asmPair struct{ a, b string }

// asmRefusal is a pair in a case.
type asmRefusal struct{ caseName, hardware, other string }

// asmMeshOnly lists the pairs decad's Intersect refuses in both operand orders, each with its reason. It is empty: a
// pair that only touches gets 0 +/- a bound, which asmContactVerdict decides (requireDisjointPair).
var asmMeshOnly = map[asmRefusal]string{}

// asmBodies lists a model's printed parts, bolts and nuts in one order, with their names and the index of the first
// hardware body.
func asmBodies(m *clamparm.Model) ([]string, []*decad.Body, int) {
	names, parts := asmPrinted(m)
	var bodies []*decad.Body
	for _, p := range parts {
		bodies = append(bodies, p.Body)
	}
	firstHardware := len(names)
	boltNames, bolts := asmBolts(m)
	nutNames, nuts := asmNuts(m)
	names = append(append(names, boltNames...), nutNames...)
	return names, append(append(bodies, bolts...), nuts...), firstHardware
}

func asmBoxesMeet(a, b decad.Box, tol float64) bool {
	return a.Min.X <= b.Max.X+tol && b.Min.X <= a.Max.X+tol &&
		a.Min.Y <= b.Max.Y+tol && b.Min.Y <= a.Max.Y+tol &&
		a.Min.Z <= b.Max.Z+tol && b.Min.Z <= a.Max.Z+tol
}

// asmPairProof is one IntersectionVolume answer for a pair of bodies in one operand order. Cases that build the same
// pair (a pose moves only the parts past its joint) share it: decad.Document.PairDigest is equal exactly when
// Intersect, and so IntersectionVolume, gives the same answer, so a pair is evaluated once per distinct digest.
type asmPairProof struct {
	once sync.Once
	vol  decad.Measurement
	err  error
}

var asmPairProofs sync.Map // decad.Digest -> *asmPairProof

// asmIntersect returns the error IntersectionVolume gives for a and b in that order. The pair is evaluated once per
// PairDigest across all cases, and every later pair with the same digest reads the stored error.
func asmIntersect(t *testing.T, doc *decad.Document, a, b *decad.Body) (decad.Measurement, error) {
	t.Helper()
	digest, err := doc.PairDigest(t.Context(), a, b)
	require.NoError(t, err)
	v, _ := asmPairProofs.LoadOrStore(digest, &asmPairProof{})
	proof := v.(*asmPairProof)
	proof.once.Do(func() {
		proof.vol, proof.err = doc.IntersectionVolume(t.Context(), a, b)
	})
	return proof.vol, proof.err
}

// asmGapShift returns the displacement bound of the gap shift that decad applied to an operand before it proved the
// pair empty, or 0 when none applied. A shifted empty result proves the bodies disjoint only after one moved by that
// much (decad's gap tolerance, 0.01 mm by default).
func asmGapShift(be *decad.BooleanError) float64 {
	for _, d := range be.OperationDiagnostics() {
		if d.Code == decad.OpDiagGapShiftApplied && d.Change != nil {
			mm, err := d.Change.DisplacementBound.In(units.Millimeter)
			if err != nil {
				return math.Inf(1)
			}
			return mm
		}
	}
	return 0
}

// requireDisjointPair requires a, a hardware body, and b to share no volume. It asks decad's IntersectionVolume with
// the hardware first, then with the printed part first, and expects BooleanEmpty from one of them, which proves the
// bodies disjoint. An empty result after a gap shift counts only when the shift is within asmPlaneTol, the distance at
// which the test treats a vertex as on a plane: a bolt head resting on its pocket floor is such a contact. decad also
// answers a volume of 0 with a bound where the bodies touch and it cannot prove them apart; asmContactVerdict then
// decides the pair. A pair in asmMeshOnly (meshOnly) is the other exception: decad refuses it in both orders, so the
// interim proof asmMeshOverlap, whose axis is the hardware's own, decides it. The function returns false for a pair
// that a section proof decided. A pair not in asmMeshOnly that decad refuses fails.
func requireDisjointPair(t *testing.T, doc *decad.Document, an, bn string, a, b *decad.Body, axis asmAxis,
	meshOnly bool) bool {
	t.Helper()
	var refusal error
	var contact *decad.Measurement
	for _, operands := range [][2]*decad.Body{{a, b}, {b, a}} {
		v, err := asmIntersect(t, doc, operands[0], operands[1])
		if err == nil {
			require.LessOrEqual(t, math.Abs(v.Value.Base()), asmZeroVolume, "%s and %s share volume", an, bn)
			contact = &v
			continue
		}
		var be *decad.BooleanError
		if errors.As(err, &be) && be.Code == decad.BooleanEmpty {
			require.LessOrEqual(t, asmGapShift(be), asmPlaneTol, "%s and %s: the empty result needed a gap shift", an, bn)
			return true
		}
		refusal = err
	}
	if contact != nil {
		require.Empty(t, asmContactVerdict(t, an, bn, a, b, axis, *contact))
		t.Logf("%s and %s: decad answers 0 +/- %g mm3; the section proof finds no overlap", an, bn, contact.Bound.Base())
		return false
	}
	require.True(t, meshOnly, "%s and %s: decad refused the pair in both orders and it is not in asmMeshOnly: %v", an, bn,
		refusal)
	require.Empty(t, asmMeshOverlap(t, an, bn, a, b, axis), "%s and %s share volume", an, bn)
	return false
}

// asmZeroVolume is the largest volume, in mm3, read as 0: decad's sum for a pair that only touches can leave rounding
// of 1e-13 mm3. A 0.01 mm collision over a seat of a few mm2 is nine orders larger. The limit passes no pair by itself:
// each pair read as 0 still has to pass the section proof of asmContactVerdict, and
// TestClampArmFastenersContactVerdict shows that proof failing a nut sunk 0.01 mm.
const asmZeroVolume = 1e-9

// asmContactDepth is the depth at which asmContactVerdict reports an overlap: half of the smallest collision it has to
// catch, 0.01 mm. Seats are flat, so the meshes add no chord error there.
const asmContactDepth = 0.005

// asmContactVerdict decides a pair for which decad answered v, a volume with a bound, and no proof of disjointness.
// It returns "" only when the volume is 0 (within asmZeroVolume), a section plane cuts both bodies, and no test of the section proof finds
// one body deeper than asmContactDepth inside the other. Anything else returns the reason, so no pair passes undecided.
func asmContactVerdict(t *testing.T, an, bn string, a, b *decad.Body, axis asmAxis, v decad.Measurement) string {
	t.Helper()
	if math.Abs(v.Value.Base()) > asmZeroVolume {
		return fmt.Sprintf("%s and %s share %g mm3", an, bn, v.Value.Base())
	}
	why, cuts := asmMeshProof(t, an, bn, a, b, axis, asmContactDepth)
	if why == "" && cuts == 0 {
		return fmt.Sprintf("%s and %s: undecided, no section plane cuts both", an, bn)
	}
	return why
}

// asmSectionOutline cuts the body with the plane at the finest chord tolerance that the mesh section accepts.
func asmSectionOutline(t *testing.T, body *decad.Body, f r3.Frame) decad.SectionOutline {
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

// asmMeshOverlap is the interim proof of disjointness for a hardware body a and a body b where decad's Intersect
// refuses the pair (steps.md section 13). It returns a description of the first overlap it finds, or "". It runs
// three tests, each of which alone would miss some overlap: asmVertexOverlap, asmNormalOverlap at seven stations
// along the axis and asmAxialOverlap.
func asmMeshOverlap(t *testing.T, an, bn string, a, b *decad.Body, axis asmAxis) string {
	t.Helper()
	why, _ := asmMeshProof(t, an, bn, a, b, axis, asmDeepInside)
	return why
}

// asmMeshProof is asmMeshOverlap with the depth that counts as an overlap. It also returns how many section planes cut
// both bodies, counted up to the first overlap.
func asmMeshProof(t *testing.T, an, bn string, a, b *decad.Body, axis asmAxis, depth float64) (string, int) {
	t.Helper()
	if why := asmVertexDeeper(t, an, bn, a, b, depth); why != "" {
		return why, 0
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, v := range asmTessellate(t, a, asmHardwareTol).Vertices() {
		lo, hi = math.Min(lo, axis.along(v)), math.Max(hi, axis.along(v))
	}
	var stations []float64
	for i := range 7 {
		stations = append(stations, lo+0.3+(hi-lo-0.6)*float64(i)/6)
	}
	why, normal := asmNormalSections(t, an, bn, a, b, axis, stations, depth)
	if why != "" {
		return why, normal
	}
	why, axial := asmAxialSections(t, an, bn, a, b, axis, depth)
	return why, normal + axial
}

// asmDeepInside is the depth below which a vertex that a ray says is inside counts as on the surface: a bolt's head
// rests on its pocket floor, so its underside vertices lie on the part's surface, where a ray's parity is unreliable.
const asmDeepInside = 0.01

// asmVertexOverlap reports a vertex of a's mesh deeper than asmDeepInside inside b's mesh, or a vertex of b's mesh
// inside a's (a hole offset into a shank puts hole-wall vertices inside the shank). decad's LocatePoint answers
// Undecided for points well inside a bolt, so the test casts a ray against the mesh itself (asmInsideMesh).
func asmVertexOverlap(t *testing.T, an, bn string, a, b *decad.Body) string {
	t.Helper()
	return asmVertexDeeper(t, an, bn, a, b, asmDeepInside)
}

// asmVertexDeeper is asmVertexOverlap with the depth that counts as an overlap.
func asmVertexDeeper(t *testing.T, an, bn string, a, b *decad.Body, depth float64) string {
	t.Helper()
	ma, mb := asmTessellate(t, a, asmHardwareTol), asmTessellate(t, b, asmPartTol)
	ba, err := a.Bounds()
	require.NoError(t, err)
	bb, err := b.Bounds()
	require.NoError(t, err)
	inside := func(of *decad.Mesh, v r3.Vec, surface **decad.MeshSurface) bool {
		if !asmInsideMesh(of, v) {
			return false
		}
		if *surface == nil {
			var err error
			*surface, err = decad.NewMeshSurface(t.Context(), of)
			require.NoError(t, err)
		}
		reading, err := (*surface).DistanceToPoint(t.Context(), v)
		require.NoError(t, err)
		return reading.MeshDistance.Value.Base() > depth
	}
	var mbSurface, maSurface *decad.MeshSurface
	for _, v := range ma.Vertices() {
		if asmBoxesMeet(decad.Box{Min: v, Max: v}, bb, asmPlaneTol) && inside(mb, v, &mbSurface) {
			return fmt.Sprintf("%s vertex %v is inside %s", an, v, bn)
		}
	}
	for _, v := range mb.Vertices() {
		if asmBoxesMeet(decad.Box{Min: v, Max: v}, ba, asmPlaneTol) && inside(ma, v, &maSurface) {
			return fmt.Sprintf("%s vertex %v is inside %s", bn, v, an)
		}
	}
	return ""
}

// asmInsideMesh reports whether the point is inside the closed mesh: a ray from it, along a direction that avoids the
// mesh's edges, crosses an odd number of triangles.
func asmInsideMesh(mesh *decad.Mesh, p r3.Vec) bool {
	dir := r3.NewVec(0.5773, 0.3137, 0.7541)
	vs := mesh.Vertices()
	crossings := 0
	for _, tri := range mesh.Triangles() {
		v0, v1, v2 := vs[tri[0]], vs[tri[1]], vs[tri[2]]
		e1, e2 := v1.Sub(v0), v2.Sub(v0)
		h := dir.Cross(e2)
		det := e1.Dot(h)
		if math.Abs(det) < 1e-12 {
			continue
		}
		s := p.Sub(v0)
		u := s.Dot(h) / det
		if u < 0 || u > 1 {
			continue
		}
		q := s.Cross(e1)
		v := dir.Dot(q) / det
		if v < 0 || u+v > 1 {
			continue
		}
		if e2.Dot(q)/det > 1e-9 {
			crossings++
		}
	}
	return crossings%2 == 1
}

// asmSectionsOverlap reports whether the outlines of a and b in the plane f overlap: whether a vertex of one outline
// lies deeper than asmDeepInside inside the other (by parity over its loops, with holes). It does not use
// SectionClearance.Overlaps: where the plane meets a face's rim, as it does at a bolt's pocket floor or a hole's edge
// on a rotated part, the section holds zero-width spikes that make that flag true for outlines 0.3 mm apart.
func asmSectionsOverlap(t *testing.T, a, b *decad.Body, f r3.Frame, depth float64) (overlap, cut bool) {
	t.Helper()
	oa, ob := asmSectionOutline(t, a, f), asmSectionOutline(t, b, f)
	if len(oa.Loops) == 0 || len(ob.Loops) == 0 {
		return false, false
	}
	flat := func(o decad.SectionOutline) [][][2]float64 {
		out := make([][][2]float64, len(o.Loops))
		for i, l := range o.Loops {
			for _, p := range l {
				d := p.Sub(f.Origin())
				out[i] = append(out[i], [2]float64{d.Dot(f.U()), d.Dot(f.V())})
			}
		}
		return out
	}
	la, lb := flat(oa), flat(ob)
	deepIn := func(points, loops [][][2]float64) bool {
		for _, l := range points {
			for _, p := range l {
				if asmInsideLoops(p, loops) && asmLoopsDistance(p, loops) > depth {
					return true
				}
			}
		}
		return false
	}
	return deepIn(la, lb) || deepIn(lb, la), true
}

// asmInsideLoops reports whether p is inside the region the closed loops bound: a ray along +x crosses an odd number
// of their segments.
func asmInsideLoops(p [2]float64, loops [][][2]float64) bool {
	in := false
	for _, l := range loops {
		for i, q := range l {
			r := l[(i+1)%len(l)]
			if (q[1] > p[1]) != (r[1] > p[1]) && p[0] < q[0]+(p[1]-q[1])/(r[1]-q[1])*(r[0]-q[0]) {
				in = !in
			}
		}
	}
	return in
}

// asmLoopsDistance is the distance from p to the nearest segment of the loops.
func asmLoopsDistance(p [2]float64, loops [][][2]float64) float64 {
	best := math.Inf(1)
	for _, l := range loops {
		for i, q := range l {
			r := l[(i+1)%len(l)]
			dx, dy := r[0]-q[0], r[1]-q[1]
			u := 0.0
			if n := dx*dx + dy*dy; n > 0 {
				u = math.Max(0, math.Min(1, ((p[0]-q[0])*dx+(p[1]-q[1])*dy)/n))
			}
			best = math.Min(best, math.Hypot(p[0]-q[0]-u*dx, p[1]-q[1]-u*dy))
		}
	}
	return best
}

// asmNormalOverlap cuts a and b by planes normal to the axis at the given distances along it and reports an overlap
// of the two sections (a shank's circle against its hole's circle, a hexagon against its pocket).
func asmNormalOverlap(t *testing.T, an, bn string, a, b *decad.Body, axis asmAxis, stations []float64) string {
	t.Helper()
	why, _ := asmNormalSections(t, an, bn, a, b, axis, stations, asmDeepInside)
	return why
}

// asmNormalSections is asmNormalOverlap with the depth that counts, returning also how many planes cut both bodies.
func asmNormalSections(t *testing.T, an, bn string, a, b *decad.Body, axis asmAxis, stations []float64,
	depth float64) (string, int) {
	t.Helper()
	side := axis.dir.Cross(axis.ref)
	cuts := 0
	for _, at := range stations {
		f, err := r3.NewFrame(axis.origin.Add(axis.dir.Scale(at)), axis.ref, side)
		require.NoError(t, err)
		overlap, cut := asmSectionsOverlap(t, a, b, f, depth)
		if cut {
			cuts++
		}
		if overlap {
			return fmt.Sprintf("%s and %s overlap in the section normal to the axis at %.2f", an, bn, at), cuts
		}
	}
	return "", cuts
}

// asmAxialOverlap cuts a and b by planes through the axis at 0, 45, 90 and 135 degrees round it and reports an overlap
// of the two sections (the shank's strip against the hole's wall, as in crankhandle's section checks).
func asmAxialOverlap(t *testing.T, an, bn string, a, b *decad.Body, axis asmAxis) string {
	t.Helper()
	why, _ := asmAxialSections(t, an, bn, a, b, axis, asmDeepInside)
	return why
}

// asmAxialSections is asmAxialOverlap with the depth that counts, returning also how many planes cut both bodies.
func asmAxialSections(t *testing.T, an, bn string, a, b *decad.Body, axis asmAxis, depth float64) (string, int) {
	t.Helper()
	side := axis.dir.Cross(axis.ref)
	cuts := 0
	for _, deg := range []float64{0, 45, 90, 135} {
		rad := deg * math.Pi / 180
		radial := axis.ref.Scale(math.Cos(rad)).Add(side.Scale(math.Sin(rad)))
		f, err := r3.NewFrame(axis.origin, axis.dir, radial)
		require.NoError(t, err)
		overlap, cut := asmSectionsOverlap(t, a, b, f, depth)
		if cut {
			cuts++
		}
		if overlap {
			return fmt.Sprintf("%s and %s overlap in the section through the axis at %g degrees", an, bn, deg), cuts
		}
	}
	return "", cuts
}
