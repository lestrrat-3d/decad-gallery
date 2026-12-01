package cubepuzzle

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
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
	"corner":     5597.2595,
	"edge":       4716.5721,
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
	line := (math.Pow(a+b*zP, 3) - a*a*a) / (3 * b)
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
