package cubepuzzle

import (
	"math"
	"sync"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// Reference volumes of the three raw blocks at the default rounds (Decad loop-network recipe).
const (
	refCornerBlockVolume = 5769.8229
	refEdgeBlockVolume   = 5825.8269
	refCenterBlockVolume = 5722.8650
)

// pinnedVolumes are regression pins: the volumes of the final canonical bodies at the defaults, as measured in the
// build and structure test run and recorded in instructions.md "Representative cases". They are not independent
// references.
var pinnedVolumes = map[string]float64{
	// The J1 round adds 6.08 mm^3: a concave round of radius r adds r^2 (cot(a/2) - (pi - a)/2) per mm of edge, where a
	// is the angle between the faces on the empty side. The J1 loop is 24.54 mm long with a = 45.3 to 59.0 degrees,
	// which gives 5.97 mm^3.
	"corner": 5603.3423,
	// The J2 round adds 2.70 mm^3: two arcs of 16.06 mm on x = +-w of the sphere Ru, with the faces at 78.8 degrees on
	// the empty side (the normals are 101.2 degrees apart, cos = -w/Ru), give 2.68 mm^3 by the corner pin's formula.
	// The J3 round adds 6.26 mm^3: two plane-sphere arcs of 8.56 mm (radius 20.8864 over |x| <= 4.25 on y, z = -9.75 of
	// Rout), with the faces at 65.0 degrees on the empty side (cos = LayerInner / Rout), give 6.20 mm^3 by the corner
	// pin's formula; the two short cylinder-sphere pieces on each neck add the rest.
	"edge":       4724.4839,
	"center":     1690.9513,
	"upper half": 16075.7681,
	"lower half": 16078.4288,
	"key":        67.7430,
	"spider":     15039.3388,
}

// meshBound tessellates b at the chord with every verification and returns the mesh bound.
func meshBound(t *testing.T, name string, b *decad.Body, chord float64) float64 {
	t.Helper()
	require.True(t, b.IsSolid(), "%s is not solid", name)
	require.NoError(t, heldcheck.Run(t.Context(), b))
	m, err := b.Tessellate(t.Context(), units.Millimeters(chord), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err, "%s mesh at chord %g", name, chord)
	require.True(t, m.BoundaryVerified(), "%s boundary is not verified", name)
	require.True(t, m.VolumeVerified(), "%s volume is not verified", name)
	return m.Bound().Base()
}

// volumeOf returns the volume of a solid body.
func volumeOf(t *testing.T, name string, b *decad.Body) float64 {
	t.Helper()
	v, err := b.Volume()
	require.NoError(t, err, name)
	return v.Value.Base()
}

// hemisphereBlankVolume is the closed-form volume of a K hemisphere blank (instructions.md "Core K"): the quarter
// disc of radius rk revolved about the pole axis, less the revolved sliver that the 0.5 seam rim chamfer removes. The
// chamfer joins (rk - 0.5, 0) to the point on the arc at arc length 0.5 from the equator.
func hemisphereBlankVolume(rk float64) float64 {
	phi := 0.5 / rk
	zP, rP := rk*math.Sin(phi), rk*math.Cos(phi)
	a := rk - 0.5
	b := (rP - a) / zP
	cap := 2.0 / 3.0 * math.Pi * rk * rk * rk
	// Removed: the revolve of rho between the chamfer line a + b z and the sphere, for z from 0 to zP.
	sphere := rk*rk*zP - zP*zP*zP/3
	top := a + b*zP
	line := (top*top*top - a*a*a) / (3 * b)
	return cap - math.Pi*(sphere-line)
}

// sleeveVolume is the closed-form volume of the center sleeve at trim 0 (instructions.md "Center sleeve"): the
// journal cylinder less the bore and the head pocket, the flange annulus, and the R0.5 round between journal and
// flange (the square of side 0.5 less a quarter disc, revolved by Pappus).
func sleeveVolume() float64 {
	cyl := math.Pi * (2.2*2.2*(25.8-15) - 1.3*1.3*(23.8-15) - 2.2*2.2*(25.8-23.8))
	flange := math.Pi * (3.2*3.2 - 2.2*2.2) * (25.8 - 22.6)
	const r, cx = 0.5, 2.7
	square := r * r * (cx - r/2)
	quarter := math.Pi*r*r/4*cx - r*r*r/3
	return cyl + flange + 2*math.Pi*(square-quarter)
}

// plainTileVolume is the closed-form volume of the tile without a bead: the rounded square of half width 5.65 and
// corner radius 2.4, 2.0 thick, less the 0.3 chamfer of its visible-face loop. A convex loop of perimeter P with a
// right triangle of legs 0.3 whose centroid lies 0.1 inside the wall removes 0.045 (P - 2 pi 0.1).
func plainTileVolume() float64 {
	const half, radius, thickness, chamfer = 5.65, 2.4, 2.0, 0.3
	area := 4*half*half - (4-math.Pi)*radius*radius
	perimeter := 8*(half-radius) + 2*math.Pi*radius
	triangle := chamfer * chamfer / 2
	return area*thickness - triangle*(perimeter-2*math.Pi*chamfer/3)
}

// retention holds the canonical bodies that the retention witnesses (R1 to R6) locate points in. Each body is built on
// first use and kept for later tests of the same process: the witnesses only read them.
type retention struct {
	p   Params
	dm  Dimensions
	doc *decad.Document

	corner, edge, edgeW, center, sleeve, lower, ballRin *decad.Body
}

var (
	retentionMu    sync.Mutex
	retentionCache = map[Params]*retention{}
)

// retentionFor returns the shared fixture for the parameters.
func retentionFor(t *testing.T, p Params) *retention {
	t.Helper()
	retentionMu.Lock()
	defer retentionMu.Unlock()
	if f, ok := retentionCache[p]; ok {
		return f
	}
	dm, err := p.Derive()
	require.NoError(t, err)
	f := &retention{p: p, dm: dm, doc: NewDocument()}
	retentionCache[p] = f
	return f
}

// Corner builds the canonical corner on first use.
func (f *retention) Corner(t *testing.T) *decad.Body {
	t.Helper()
	if f.corner == nil {
		b, _, err := cornerPiece(t.Context(), f.doc, f.p, f.dm)
		require.NoError(t, err, "corner piece")
		f.corner = b
	}
	return f.corner
}

// Edge builds the canonical edge along X at y, z < 0 on first use.
func (f *retention) Edge(t *testing.T) *decad.Body {
	t.Helper()
	if f.edge == nil {
		b, _, err := edgePiece(t.Context(), f.doc, f.p, f.dm)
		require.NoError(t, err, "edge piece")
		f.edge = b
	}
	return f.edge
}

// EdgeW returns the edge (-,0,-): the canonical edge turned by the placement rotation of that edge.
func (f *retention) EdgeW(t *testing.T) *decad.Body {
	t.Helper()
	if f.edgeW == nil {
		b, err := copyRotated(t.Context(), f.Edge(t), edgeRotations[4])
		require.NoError(t, err, "edge (-,0,-)")
		f.edgeW = b
	}
	return f.edgeW
}

// Center builds the canonical -Z center on first use.
func (f *retention) Center(t *testing.T) *decad.Body {
	t.Helper()
	if f.center == nil {
		b, _, err := centerPiece(t.Context(), f.doc, f.p, f.dm)
		require.NoError(t, err, "center piece")
		f.center = b
	}
	return f.center
}

// Sleeve builds the sleeve of the -Z stack on first use.
func (f *retention) Sleeve(t *testing.T) *decad.Body {
	t.Helper()
	if f.sleeve == nil {
		b, _, err := sleeveBody(t.Context(), f.doc, f.dm.CenterAxes[0], 0)
		require.NoError(t, err, "sleeve")
		f.sleeve = b
	}
	return f.sleeve
}

// Lower builds the lower K hemisphere on first use.
func (f *retention) Lower(t *testing.T) *decad.Body {
	t.Helper()
	require.Equal(t, CoreSphere, f.p.Core)
	if f.lower == nil {
		b, _, err := hemisphere(t.Context(), f.doc, f.dm, false)
		require.NoError(t, err, "lower hemisphere")
		f.lower = b
	}
	return f.lower
}

// cornerBallRin returns the Rin ball operand of the canonical corner, from pieceOperands, built on first use.
func (f *retention) cornerBallRin(t *testing.T) *decad.Body {
	t.Helper()
	if f.ballRin == nil {
		ops, err := pieceOperands(t.Context(), f.doc, f.p, f.dm, "corner")
		require.NoError(t, err, "corner operands")
		f.ballRin = ops["BallRin"]
	}
	return f.ballRin
}

// retentionCases are the cases of the outward witnesses. The pieces and stacks do not depend on the core, so both cases
// build the same pieces; they differ in the parameters' core field, which the K-only checks use.
func retentionCases() []Params {
	spider := DefaultParams()
	spider.Core = CoreSpider
	return []Params{DefaultParams(), spider}
}

func caseName(p Params) string {
	if p.Core == CoreSpider {
		return "SPIDER"
	}
	return "DEF"
}

// gapMesh tessellates the body at the chord with every verification and returns its clearance surface displaced by
// shift.
func gapMesh(t *testing.T, name string, b *decad.Body, chord float64, shift r3.Vec) *decad.MeshSurface {
	t.Helper()
	require.True(t, b.IsSolid(), "%s is not solid", name)
	require.NoError(t, heldcheck.Run(t.Context(), b))
	m, err := b.Tessellate(t.Context(), units.Millimeters(chord), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err, "%s mesh at chord %g", name, chord)
	require.True(t, m.BoundaryVerified(), "%s boundary is not verified", name)
	g, err := decad.NewMeshSurface(t.Context(), m)
	require.NoError(t, err, "%s gap mesh", name)
	move, err := r3.Translation(shift)
	require.NoError(t, err, "%s shift", name)
	moved, err := g.Transformed(t.Context(), move)
	require.NoError(t, err, "%s shifted gap mesh", name)
	return moved
}

// countEdges counts the edges of b whose endpoints lie within junctionMatch of w's ends, in either order.
func countEdges(b *decad.Body, w edgeEnds) int {
	n := 0
	for _, e := range b.Edges() {
		a, c := e.Start().Position().Value, e.End().Position().Value
		if (near3(a, w.a) && near3(c, w.b)) || (near3(a, w.b) && near3(c, w.a)) {
			n++
		}
	}
	return n
}
