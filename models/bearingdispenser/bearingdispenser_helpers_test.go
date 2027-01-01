package bearingdispenser_test

import (
	"errors"
	"github.com/lestrrat-3d/decad-gallery/features/hsw"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"math"
	"slices"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/decad-gallery/models/bearingdispenser"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

var sizes = []struct {
	name    string
	bearing bearingdispenser.Bearing
}{{"605", bearingdispenser.Bearing605}, {"608", bearingdispenser.Bearing608}}

func build(t *testing.T, bearing bearingdispenser.Bearing) (*decad.Document, *bearingdispenser.Model) {
	t.Helper()
	doc := bearingdispenser.NewDocument()
	m, err := bearingdispenser.Build(t.Context(), doc, bearingdispenser.Params{Bearing: bearing})
	require.NoError(t, err)
	return doc, m
}

// allSketches returns every sketch the model was built from: its own, then those of its bolts and nuts.
func allSketches(m *bearingdispenser.Model) []*sketch.Sketch {
	out := slices.Clone(m.Sketches)
	for _, bolt := range m.Bolts {
		out = append(out, bolt.Sketches()...)
	}
	for _, nut := range m.Nuts {
		out = append(out, nut.Sketches()...)
	}
	return out
}

func surface(t *testing.T, body *decad.Body) *decad.MeshSurface {
	t.Helper()
	require.NoError(t, heldcheck.Run(t.Context(), body))
	mesh, err := body.Tessellate(t.Context(), units.Millimeters(0.01), decad.WithVerification(decad.VerifyAll))
	// A faceted body meshes no finer than its own bound.
	if errors.Is(err, decad.ErrUnsupported) {
		mesh, err = body.Tessellate(t.Context(), units.Millimeters(0.1), decad.WithVerification(decad.VerifyAll))
	}
	require.NoError(t, err)
	s, err := decad.NewMeshSurface(t.Context(), mesh)
	require.NoError(t, err)
	return s
}

// gap returns the distance between the two surfaces' meshes.
func gap(t *testing.T, a, b *decad.MeshSurface) float64 {
	t.Helper()
	d, err := a.Distance(t.Context(), b)
	require.NoError(t, err)
	return d.MeshDistance.Value.Base()
}

// pulled returns the lever's surface turned by angle degrees about its pivot; side is +1 for the left lever and -1
// for the right one.
func pulled(t *testing.T, lever *decad.MeshSurface, d bearingdispenser.Dimensions, side, angle float64) *decad.MeshSurface {
	t.Helper()
	x := bearingdispenser.PivotX
	if side < 0 {
		x = bearingdispenser.Pitch - x
	}
	turn, err := r3.RotationAround(r3.Vec{X: x, Y: d.PivotY}, r3.Vec{Z: 1}, units.Radians(side*angle*math.Pi/180))
	require.NoError(t, err)
	out, err := lever.Transformed(t.Context(), turn)
	require.NoError(t, err)
	return out
}

// ring returns the surface of one bearing with its axis upright, centred on (x, y) with its lower face at z.
func ring(t *testing.T, b bearingdispenser.Bearing, x, y, z float64) *decad.MeshSurface {
	t.Helper()
	doc := bearingdispenser.NewDocument()
	body, err := bearingdispenser.BearingBody(t.Context(), doc, b)
	require.NoError(t, err)
	move, err := r3.Translation(r3.Vec{X: x, Y: y, Z: z})
	require.NoError(t, err)
	out, err := surface(t, body).Transformed(t.Context(), move)
	require.NoError(t, err)
	return out
}

// knobSlotEnds exempts the full round at each end of the slot behind a knob's snap strips, which the HSW feature owns
// and exempts in its own corner check.
func knobSlotEnds(t *testing.T, m *bearingdispenser.Model) []cornercheck.Exempt {
	t.Helper()
	box, err := m.Adapter.Bounds()
	require.NoError(t, err)
	const side, out, floor, radius = 3.6, 8.65, 5.0, 0.45
	face, mid := box.Max.Y-hsw.KnobLength, (box.Min.Z+box.Max.Z)/2
	return []cornercheck.Exempt{{Reason: "full round at the end of the slot behind a snap strip", Near: func(p r3.Vec) bool {
		if p.Y-face < floor {
			return false
		}
		u, v := bearingdispenser.Mid-p.X, p.Z-mid
		for _, c := range m.Knobs {
			for i := range 6 {
				sin, cos := math.Sincos(float64(i) * math.Pi / 3)
				for _, x := range []float64{-side, side} {
					if math.Hypot(u-c.U-(x*cos-out*sin), v-c.V-(x*sin+out*cos)) <= radius {
						return true
					}
				}
			}
		}
		return false
	}}}
}
