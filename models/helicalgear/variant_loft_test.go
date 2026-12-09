package helicalgear_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/helicalgear"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/stretchr/testify/require"
)

func TestValidateTwist(t *testing.T) {
	for _, degrees := range []float64{1, 14.5, 45, -1, -14.5, -45} {
		require.NoError(t, helicalgear.ValidateTwist(degrees*math.Pi/180), "%v°", degrees)
	}
	for _, degrees := range []float64{0, 0.9, -0.9, 45.1, -45.1} {
		require.Error(t, helicalgear.ValidateTwist(degrees*math.Pi/180), "%v°", degrees)
	}
	require.ErrorContains(t, helicalgear.ValidateTwist(math.NaN()), "finite")
}

// A negative twist lofts a left-hand gear: each root seam runs from a lower root contact to that contact turned
// clockwise. The variant drops the fillet so the seams stay edges of the body.
func TestVariantLoftLeftHand(t *testing.T) {
	p := gearParams(8, 2, -14.5)
	v := exprVariant(map[string]string{"root_radius": "pitch_radius - module * 1.5", "fillet_radius": "0"})
	doc := decad.New()
	gear, err := helicalgear.BuildVariantLoft(t.Context(), doc, p, "thickness", v)
	require.NoError(t, err)
	require.True(t, gear.IsSolid())

	contacts := func(twist float64) [][2]float64 {
		world := sketch.NewWorld()
		_, _, roots, err := v.BuildTwistedProfile(t.Context(), world, world.XY(), p.Params, twist)
		require.NoError(t, err)
		return roots
	}
	lower := contacts(0)
	for _, tc := range []struct {
		twist float64
		want  int
	}{{p.HelixAngle, 2 * p.Teeth}, {-p.HelixAngle, 0}} {
		upper := contacts(tc.twist)
		var seams *decad.EdgeQuery
		for i := range lower {
			start := r3.NewVec(lower[i][0], lower[i][1], 0)
			end := r3.NewVec(upper[i][0], upper[i][1], p.Thickness)
			if seams == nil {
				seams = decad.Edges(decad.EndpointAt(start), decad.EndpointAt(end))
				continue
			}
			seams.Or(decad.EndpointAt(start), decad.EndpointAt(end))
		}
		edges, err := seams.SelectEdges(gear)
		if tc.want == 0 {
			require.ErrorContains(t, err, "matched nothing", "seams to the contacts turned by %v", tc.twist)
			continue
		}
		require.NoError(t, err)
		require.Len(t, edges, tc.want, "seams to the contacts turned by %v", tc.twist)
	}
}

// The variant's root radius moves the filleted seams, and a left-hand gear gets all 2N root fillets.
func TestVariantLoftFilletsLeftHand(t *testing.T) {
	p := gearParams(13, 8, -18.9)
	v := exprVariant(map[string]string{"root_radius": "pitch_radius - module * 1.52"})
	gear, err := helicalgear.BuildVariantLoft(t.Context(), decad.New(), p, "thickness", v)
	require.NoError(t, err)
	require.True(t, gear.IsSolid())
	require.Equal(t, 2*p.Teeth, filletRoles(gear))
	box, err := gear.Bounds()
	require.NoError(t, err)
	require.InDelta(t, 0, box.Min.Z, box.Bound.Base()+1e-8)
	require.InDelta(t, p.Thickness, box.Max.Z, box.Bound.Base()+1e-8)
}

// An embedded ring tool outline lofts without a fillet. Turned by -4.32° its loop starts at another curve, and
// turned by ±6.92° one root arc crosses the root circle's seam, so the loft pairs the loops with an offset and a split.
func TestVariantLoftEmbeddedRingTool(t *testing.T) {
	for _, tc := range []struct {
		thickness, degrees float64
	}{{10, -4.32}, {16, -6.92}, {16, 6.92}} {
		p := gearParams(71, tc.thickness, tc.degrees)
		tool, err := helicalgear.BuildVariantLoft(t.Context(), decad.New(), p, "thickness", ringToolVariant())
		require.NoError(t, err, "%v° over %v mm", tc.degrees, tc.thickness)
		require.True(t, tool.IsSolid())
		require.Zero(t, filletRoles(tool))
		box, err := tool.Bounds()
		require.NoError(t, err)
		require.InDelta(t, tc.thickness, box.Max.Z-box.Min.Z, box.Bound.Base()+1e-8)
		volume, err := tool.Volume()
		require.NoError(t, err)
		require.Positive(t, volume.Value.Base())
	}
}

// A twist that turns a tooth's root contact to within 1e-3 mm of the root circle's seam is refused; a little further
// it builds. The seam lies past the contact (inside the root arc) for a positive gap and before it for a negative one.
func TestVariantLoftEmbeddedSeamBesideContact(t *testing.T) {
	p := gearParams(71, 10, 0)
	world := sketch.NewWorld()
	_, _, roots, err := ringToolVariant().BuildTwistedProfile(t.Context(), world, world.XY(), p.Params, 0)
	require.NoError(t, err)
	left := roots[3]
	for _, tc := range []struct {
		gap  float64
		fail bool
	}{{5e-7, true}, {-5e-7, true}, {5e-5, true}, {2e-3, false}} {
		// Turn the contact onto the seam, then gap further along the root circle.
		twist := -math.Atan2(left[1], left[0]) - tc.gap/math.Hypot(left[0], left[1])
		twist = math.Remainder(twist, 2*math.Pi)
		require.True(t, math.Abs(twist) >= math.Pi/180 && math.Abs(twist) <= math.Pi/4, "twist %v", twist)
		p.HelixAngle = twist
		tool, err := helicalgear.BuildVariantLoft(t.Context(), decad.New(), p, "thickness", ringToolVariant())
		if tc.fail {
			require.ErrorContains(t, err, "from a root contact", "gap %v", tc.gap)
			continue
		}
		require.NoError(t, err, "gap %v", tc.gap)
		require.True(t, tool.IsSolid())
	}
}

func TestVariantLoftRejectsFilletedEmbedded(t *testing.T) {
	p := gearParams(71, 10, -5)
	v := exprVariant(map[string]string{"root_radius": "pitch_radius - module"})
	doc := decad.New()
	_, err := helicalgear.BuildVariantLoft(t.Context(), doc, p, "thickness", v)
	require.ErrorContains(t, err, "embedded flanks are not supported")
	require.Empty(t, doc.Bodies())
}

func TestVariantLoftRejectsTwistOutsideRange(t *testing.T) {
	for _, degrees := range []float64{0, -0.5, 50} {
		doc := decad.New()
		_, err := helicalgear.BuildVariantLoft(t.Context(), doc, gearParams(13, 8, degrees), "thickness", ringToolVariant())
		require.Error(t, err, "%v°", degrees)
		require.Empty(t, doc.Bodies())
	}
}
