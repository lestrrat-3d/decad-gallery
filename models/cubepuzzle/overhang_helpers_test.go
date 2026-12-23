package cubepuzzle_test

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// downwardLimit is the print-axis component of a downward normal below which a triangle counts as an overhang: a face
// leaning 45.5 degrees or more past vertical. A 45 degree chamfer reads -0.7071, above it.
var downwardLimit = -math.Sin(45.5 * math.Pi / 180)

// bedEdgeHeight is the height above the bed within which a downward face is the bed face itself or the round or chamfer
// of the part's own first layers. The R3 round on the bed face leans past 45.5 degrees for its first 0.86 mm; those
// layers are the part's foot, not an overhang over air.
const bedEdgeHeight = 1.0

// facet is one triangle of a verified mesh with its outward unit normal and area.
type facet struct {
	c    r3.Vec // centroid
	n    r3.Vec // outward unit normal
	area float64
}

// facetsOf tessellates the body at the chord with every verification and returns its triangles with outward normals.
// The mesh winding is checked against the sign of its volume, so a part with the opposite winding still reads right.
func facetsOf(t *testing.T, name string, b *decad.Body, chord float64) []facet {
	t.Helper()
	require.NoError(t, heldcheck.Run(t.Context(), b))
	m, err := b.Tessellate(t.Context(), units.Millimeters(chord), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err, "%s mesh at chord %g", name, chord)
	require.True(t, m.BoundaryVerified(), "%s boundary is not verified", name)
	vs := m.Vertices()
	out := make([]facet, 0, len(m.Triangles()))
	volume := 0.0
	for _, tri := range m.Triangles() {
		a, bb, c := vs[tri[0]], vs[tri[1]], vs[tri[2]]
		cr := bb.Sub(a).Cross(c.Sub(a))
		area := cr.Len() / 2
		volume += a.Dot(bb.Cross(c)) / 6
		if area < 1e-12 {
			continue
		}
		out = append(out, facet{c: a.Add(bb).Add(c).Scale(1.0 / 3), n: cr.Scale(1 / (2 * area)), area: area})
	}
	require.NotZero(t, volume, name)
	if volume < 0 {
		for i := range out {
			out[i].n = out[i].n.Scale(-1)
		}
	}
	return out
}

// zone is a region of a part where downward faces are allowed.
type zone struct {
	name string
	in   func(f facet) bool
}

// overhangPart is a printed body with its print direction, bed and zones.
type overhangPart struct {
	name  string
	body  *decad.Body
	chord float64
	up    r3.Vec // print direction
	bed   float64
	// forbidden names the forbidden zone a facet lies in, or "". A downward facet there fails.
	forbidden func(f facet) string
	allowed   []zone
	// bridge marks a part whose downward faces may also be bridges: roofs over a void that is bridgeSpan or less across
	// in its narrowest horizontal direction at that height.
	bridge bool
}

// bridgeSpan is the widest roof, in mm, that prints as a bridge without support.
const bridgeSpan = 6.0

// overhangReport is what one part's check measured: the downward area per allowed zone.
type overhangReport struct {
	zoneArea  map[string]float64
	downward  float64
	forbidden map[string]float64
	loose     []facet
}

// readOverhang classifies every downward facet of the part.
func readOverhang(t *testing.T, p overhangPart) overhangReport {
	t.Helper()
	r := overhangReport{zoneArea: map[string]float64{}, forbidden: map[string]float64{}}
	var bridges *bridgeReader
	for _, f := range facetsOf(t, p.name, p.body, p.chord) {
		if f.n.Dot(p.up) >= downwardLimit {
			continue
		}
		r.downward += f.area
		if p.forbidden != nil {
			if name := p.forbidden(f); name != "" {
				r.forbidden[name] += f.area
				continue
			}
		}
		claimed := false
		if f.c.Dot(p.up)-p.bed <= bedEdgeHeight {
			r.zoneArea["bed face and its edge rounds"] += f.area
			claimed = true
		}
		for _, z := range p.allowed {
			if !claimed && z.in(f) {
				r.zoneArea[z.name] += f.area
				claimed = true
			}
		}
		if !claimed && p.bridge {
			if bridges == nil {
				bridges = newBridgeReader(t, p)
			}
			if bridges.span(t, f) <= bridgeSpan {
				r.zoneArea["bridge"] += f.area
				claimed = true
			}
		}
		if !claimed {
			r.loose = append(r.loose, f)
		}
	}
	return r
}

// describeLoose summarises unclaimed downward facets by where they lie, largest first, for a failure message.
func describeLoose(p overhangPart, fs []facet) string {
	type key struct{ rho, h, nz float64 }
	area := map[key]float64{}
	for _, f := range fs {
		k := key{math.Round(f.c.Len()*2) / 2, math.Round((f.c.Dot(p.up)-p.bed)*2) / 2, math.Round(f.n.Dot(p.up)*10) / 10}
		area[k] += f.area
	}
	keys := make([]key, 0, len(area))
	for k := range area {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return area[keys[i]] > area[keys[j]] })
	var b strings.Builder
	fmt.Fprintf(&b, "%d unclaimed downward facets in %d places:", len(fs), len(keys))
	for i, k := range keys {
		if i == 10 {
			fmt.Fprintf(&b, " ... %d more", len(keys)-10)
			break
		}
		fmt.Fprintf(&b, " [radius %.1f, %.1f above bed, normal.up %.1f: %.3f mm2]", k.rho, k.h, k.nz, area[k])
	}
	return b.String()
}

// pocketCenters are the tile pocket centres and face normals of a piece in the canonical pose (D7).
type pocketAt struct {
	center r3.Vec // on the face
	normal r3.Vec // outward
}

func cornerPockets() []pocketAt {
	c := -(cubepuzzle.HalfSize + cubepuzzle.CornerInner) / 2
	h := -cubepuzzle.HalfSize
	return []pocketAt{
		{r3.Vec{X: h, Y: c, Z: c}, r3.Vec{X: -1}},
		{r3.Vec{X: c, Y: h, Z: c}, r3.Vec{Y: -1}},
		{r3.Vec{X: c, Y: c, Z: h}, r3.Vec{Z: -1}},
	}
}

func edgePockets() []pocketAt {
	c := -(cubepuzzle.HalfSize + cubepuzzle.LayerInner) / 2
	h := -cubepuzzle.HalfSize
	return []pocketAt{{r3.Vec{Y: c, Z: h}, r3.Vec{Z: -1}}, {r3.Vec{Y: h, Z: c}, r3.Vec{Y: -1}}}
}

func centerPockets() []pocketAt {
	return []pocketAt{{r3.Vec{Z: -cubepuzzle.HalfSize}, r3.Vec{Z: -1}}}
}

// pocketReach is how far from its centre a pocket's void reaches sideways: the pocket's half width plus the groove, which
// grows the bead by 0.05 and reaches at most 0.2 + 0.05 past the tile's outline.
const pocketReach = cubepuzzle.PocketHalf + 0.35

// inPocket reports whether the facet lies in a tile pocket (its footprint grown by 0.1, from just under the floor to
// just outside the face).
func inPocket(f facet, pockets []pocketAt) bool {
	for _, pk := range pockets {
		d := f.c.Sub(pk.center)
		depth := -d.Dot(pk.normal) // into the part from the face
		lat := d.Sub(pk.normal.Scale(d.Dot(pk.normal)))
		if depth >= -0.1 && depth <= cubepuzzle.PocketDepth+0.1 &&
			math.Abs(lat.X) <= pocketReach && math.Abs(lat.Y) <= pocketReach && math.Abs(lat.Z) <= pocketReach {
			return true
		}
	}
	return false
}

// onSphere reports whether the facet lies on the sphere of radius r about the origin: its centroid within tol of the
// sphere and its normal along the radius. A flat face that only passes through the sphere, such as a roof cut by a
// bore, is not on it.
func onSphere(f facet, r, tol float64) bool {
	return math.Abs(f.c.Len()-r) <= tol && math.Abs(f.n.Dot(f.c.Scale(1/f.c.Len()))) >= 0.98
}

// overhangParts returns the printed bodies of a built model with the zones that apply to each.
func overhangParts(m *cubepuzzle.Model, p cubepuzzle.Params) []overhangPart {
	dm := m.Dimensions
	up := r3.Vec{Z: 1}
	sphereTol := 0.06
	pieceForbidden := func(f facet) string {
		switch {
		case onSphere(f, cubepuzzle.Rin, sphereTol):
			return "Rin face"
		case onSphere(f, cubepuzzle.Ru, sphereTol):
			return "Ru face"
		}
		return ""
	}
	supported := zone{"Rout face (supported)", func(f facet) bool { return onSphere(f, dm.Rout, sphereTol) }}
	pocketZone := func(pk []pocketAt) zone {
		return zone{"tile pocket", func(f facet) bool { return inPocket(f, pk) }}
	}
	cornerAllowed := []zone{supported, pocketZone(cornerPockets())}
	if dm.J1Rounded {
		// The J1 round joins the foot's downward Rout face to the column, between Rout and Rout + CornerRootRound
		// from the origin, and is supported with that face (instructions.md "Printing and bed").
		cornerAllowed = append(cornerAllowed, zone{"J1 round (supported with the Rout face)", func(f facet) bool {
			l := f.c.Len()
			return l >= dm.Rout-sphereTol && l <= dm.Rout+cubepuzzle.CornerRootRound+sphereTol &&
				math.Max(f.c.X, math.Max(f.c.Y, f.c.Z)) <= -9
		}})
	}
	// The J3 round joins the arm's downward Rout face to the neck face, between Rout and Rout + ArmRootRound from the
	// origin. It reaches from the neck plane y or z = -LayerInner to where it meets Rout, -(LayerInner - ArmRootRound)
	// Rout / (Rout + ArmRootRound) (1.083 from the plane at the defaults). It is supported with that face
	// (instructions.md "Printing and bed").
	reach := cubepuzzle.LayerInner - (cubepuzzle.LayerInner-cubepuzzle.ArmRootRound)*dm.Rout/(dm.Rout+cubepuzzle.ArmRootRound)
	edgeAllowed := []zone{supported, pocketZone(edgePockets()), {"J3 round (supported with the Rout face)", func(f facet) bool {
		l := f.c.Len()
		neck := math.Abs(f.c.Y+cubepuzzle.LayerInner) <= reach+sphereTol ||
			math.Abs(f.c.Z+cubepuzzle.LayerInner) <= reach+sphereTol
		return l >= dm.Rout-sphereTol && l <= dm.Rout+cubepuzzle.ArmRootRound+sphereTol && neck &&
			math.Abs(f.c.X) <= dm.TongueHalfWidth+sphereTol
	}}}
	parts := []overhangPart{
		{name: "corner", body: m.Corners[0].Body, chord: chordCorner, up: up, bed: -cubepuzzle.HalfSize,
			forbidden: pieceForbidden, allowed: cornerAllowed},
		{name: "edge", body: m.Edges[0].Body, chord: chordEdge, up: up, bed: -cubepuzzle.HalfSize,
			forbidden: pieceForbidden, allowed: edgeAllowed},
		{name: "center", body: m.Centers[0].Body, chord: chordFit, up: up, bed: -cubepuzzle.HalfSize,
			forbidden: pieceForbidden, allowed: []zone{pocketZone(centerPockets()), {"shoulder ring", func(f facet) bool {
				r := math.Hypot(f.c.X, f.c.Y)
				return math.Abs(f.c.Z+dm.CenterShoulder) <= 0.05 && r >= dm.CenterBoreTop-0.05 && r <= cubepuzzle.CounterboreRadius+0.05
			}}}},
		{name: "tile", body: tileOn2(m), chord: chordFit, up: up, bed: -cubepuzzle.HalfSize},
		{name: "sleeve", body: m.Stacks[0].Sleeve, chord: chordFit, up: up, bed: -cubepuzzle.SleeveTop,
			forbidden: func(f facet) string {
				if math.Abs(math.Hypot(f.c.X, f.c.Y)-cubepuzzle.SleeveJournalRadius) <= 0.05 {
					return "journal"
				}
				if math.Abs(f.c.Z+cubepuzzle.SleeveFlangeStart) <= 0.05 {
					return "flange underside"
				}
				return ""
			},
			allowed: []zone{{"head-pocket floor", func(f facet) bool {
				return math.Abs(f.c.Z+(cubepuzzle.SleeveTop-2.0)) <= 0.05 && math.Hypot(f.c.X, f.c.Y) <= cubepuzzle.SleeveJournalRadius
			}}}},
	}
	if p.Core == cubepuzzle.CoreSpider {
		return append(parts, overhangPart{name: "spider", body: m.Spider, chord: chordFit, up: up, bed: -15, bridge: true})
	}
	dome := func(f facet) string {
		if onSphere(f, dm.RK, 0.06) {
			return "K dome"
		}
		return ""
	}
	return append(parts,
		overhangPart{name: "K upper half", body: m.CoreHalves[0], chord: chordHemisphere, up: up, bed: 0, forbidden: dome, bridge: true, allowed: []zone{boreBand(), teardropTop()}},
		overhangPart{name: "K lower half", body: m.CoreHalves[1], chord: chordHemisphere, up: up.Scale(-1), bed: 0,
			forbidden: dome, bridge: true, allowed: []zone{boreBand(), teardropTop()}},
		overhangPart{name: "key", body: m.Keys[0], chord: chordFit, up: up, bed: keyBed(m)},
	)
}

func keyBed(m *cubepuzzle.Model) float64 {
	box, err := m.Keys[0].Bounds()
	if err != nil {
		return 0
	}
	return box.Min.Z
}

func tileOn2(m *cubepuzzle.Model) *decad.Body {
	for _, tile := range m.Corners[0].Tiles {
		box, err := tile.Bounds()
		if err == nil && box.Max.Z-box.Min.Z < 3 {
			return tile
		}
	}
	return m.Corners[0].Tiles[len(m.Corners[0].Tiles)-1]
}

// planarGroup is the faces of a body on one plane with their total area.
type planarGroup struct {
	normal r3.Vec
	offset float64
	area   float64
}

// bigPlanarGroups groups the triangles of the part's verified mesh by plane (normal and offset to 1e-3) and returns the
// groups of 400 mm2 or more. The mesh is read, not Face.Area: the area of a face of a mesh Boolean result can be that of
// its whole surface patch, which reaches past the body.
func bigPlanarGroups(t *testing.T, p overhangPart) []planarGroup {
	t.Helper()
	type key struct{ nx, ny, nz, d float64 }
	round := func(v float64) float64 { return math.Round(v*1e3)/1e3 + 0 }
	groups := map[key]*planarGroup{}
	for _, f := range facetsOf(t, p.name, p.body, p.chord) {
		k := key{round(f.n.X), round(f.n.Y), round(f.n.Z), round(f.c.Dot(f.n))}
		g := groups[k]
		if g == nil {
			g = &planarGroup{normal: f.n, offset: k.d}
			groups[k] = g
		}
		g.area += f.area
	}
	var out []planarGroup
	for _, g := range groups {
		if g.area >= 400 {
			out = append(out, *g)
		}
	}
	return out
}

// bound is the part's mesh bound at its chord.
func (p overhangPart) bound(t *testing.T) float64 {
	t.Helper()
	require.NoError(t, heldcheck.Run(t.Context(), p.body))
	m, err := p.body.Tessellate(t.Context(), units.Millimeters(p.chord), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err, p.name)
	return m.Bound().Base()
}

// seamRimRadius returns the greatest distance from the axis of the mesh vertices that lie on the seam plane z = 0.
func seamRimRadius(t *testing.T, p overhangPart) float64 {
	t.Helper()
	require.NoError(t, heldcheck.Run(t.Context(), p.body))
	m, err := p.body.Tessellate(t.Context(), units.Millimeters(p.chord), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err, p.name)
	rim := 0.0
	for _, v := range m.Vertices() {
		if math.Abs(v.Z) <= 1e-9 {
			rim = math.Max(rim, math.Hypot(v.X, v.Y))
		}
	}
	require.Positive(t, rim, p.name)
	return rim
}

// bridgeReader measures how wide the void under a downward face is, from sections of the part at the face's height.
type bridgeReader struct {
	p     overhangPart
	loops map[int][][]r3.Vec
}

func newBridgeReader(t *testing.T, p overhangPart) *bridgeReader {
	t.Helper()
	return &bridgeReader{p: p, loops: map[int][][]r3.Vec{}}
}

// bridgeDirs are the horizontal directions the chord is measured along: four lines, eight rays.
var bridgeDirs = func() [][2]float64 {
	var out [][2]float64
	for k := range 4 {
		a := float64(k) * math.Pi / 4
		out = append(out, [2]float64{math.Cos(a), math.Sin(a)})
	}
	return out
}()

// span returns the narrowest chord, over bridgeDirs, of the void through a point just under the face, in the section at
// that height; +Inf where every direction leaves the section or the point lies in material.
func (b *bridgeReader) span(t *testing.T, f facet) float64 {
	t.Helper()
	// A point 0.03 into the void, below the face (the face's outward normal points into the void).
	q := f.c.Add(f.n.Scale(0.03))
	h := q.Dot(b.p.up)
	key := int(math.Round(h / 0.05))
	loops, ok := b.loops[key]
	if !ok {
		o, err := cornercheck.Outline(t.Context(), b.p.body, b.p.up, float64(key)*0.05)
		require.NoError(t, err, "%s section at %.2f", b.p.name, float64(key)*0.05)
		loops = o.Loops
		b.loops[key] = loops
	}
	// At the open end of a roof, where the walls stop (a slot or a bore leaving through the body's surface), the face
	// reaches the outside and no chord closes round a point right at it. The chord is also measured up to 0.8 mm in,
	// toward the axis, and the least is taken; a point that falls in material does not count.
	best := math.Inf(1)
	inward := r3.Vec{X: -q.X, Y: -q.Y}
	if n := inward.Len(); n > 0 {
		inward = inward.Scale(1 / n)
	}
	for _, shift := range []float64{0, 0.1, 0.2, 0.4, 0.8} {
		x, y := q.X+inward.X*shift, q.Y+inward.Y*shift
		if !inVoid(loops, x, y) {
			continue
		}
		for _, d := range bridgeDirs {
			fwd, okF := rayToLoops(loops, x, y, d[0], d[1])
			back, okB := rayToLoops(loops, x, y, -d[0], -d[1])
			if okF && okB {
				best = math.Min(best, fwd+back)
			}
		}
	}
	return best
}

// inVoid reports whether (x, y) lies outside every loop of the section: an even number of crossings of a ray to +X.
func inVoid(loops [][]r3.Vec, x, y float64) bool {
	crossings := 0
	for _, l := range loops {
		for i := range l {
			a, c := l[i], l[(i+1)%len(l)]
			if (a.Y > y) == (c.Y > y) {
				continue
			}
			if a.X+(y-a.Y)/(c.Y-a.Y)*(c.X-a.X) > x {
				crossings++
			}
		}
	}
	return crossings%2 == 0
}

// rayToLoops returns the distance from (x, y) along (dx, dy) to the nearest loop segment, and whether there is one.
func rayToLoops(loops [][]r3.Vec, x, y, dx, dy float64) (float64, bool) {
	best, found := math.Inf(1), false
	for _, l := range loops {
		for i := range l {
			a, c := l[i], l[(i+1)%len(l)]
			ex, ey := c.X-a.X, c.Y-a.Y
			den := dx*ey - dy*ex
			if math.Abs(den) < 1e-12 {
				continue
			}
			ax, ay := a.X-x, a.Y-y
			tRay := (ax*ey - ay*ex) / den
			u := (ax*dy - ay*dx) / den
			if tRay > 1e-9 && u >= 0 && u <= 1 && tRay < best {
				best, found = tRay, true
			}
		}
	}
	return best, found
}

// boreBand is the ceiling band of the +-X and +-Y bores of the core: the cylinder's top and the top of its floor round,
// a = 15.0 to 15.8 along the bore, before the teardrop roof prism starts (the band is up to 6.9 across at the lowest
// downward face, a little over a bridge).
func boreBand() zone {
	return zone{"bore ceiling band", func(f facet) bool {
		for _, ax := range kAxes {
			r, a := axialOf(f.c, ax)
			if a >= 14.95 && a <= 15.85 && r <= cubepuzzle.KBoreRadius+0.05 {
				return true
			}
		}
		return false
	}}
}

// teardropTop is the flat top of the roof prism of the +-X and +-Y bores, 2 wide at height 6.425 above the seam, from the
// start of the prism (a = 15.8) out through the dome.
func teardropTop() zone {
	return zone{"teardrop top", func(f facet) bool {
		if math.Abs(math.Abs(f.c.Z)-6.425) > 0.02 {
			return false
		}
		for _, ax := range kAxes {
			_, a := axialOf(f.c, ax)
			across := f.c.Sub(ax.Scale(a))
			across.Z = 0
			if a >= 15.75 && a <= cubepuzzle.Ru && across.Len() <= 1.05 {
				return true
			}
		}
		return false
	}}
}
