package beartrap

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestReferenceJawBarrel(t *testing.T) {
	ctx := t.Context()
	body, err := referenceJawBarrel(ctx, decad.New())
	require.NoError(t, err)
	requireBodyBounds(t, body, r3.Vec{X: -68, Y: -16, Z: -8}, r3.Vec{X: -60, Z: 15})
	require.NoError(t, heldcheck.Run(ctx, body))
	mesh, err := body.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
	require.NotNil(t, mesh)
	for _, section := range []struct{ x, inner, outer float64 }{
		{-67.5, 5.5, 7.5}, {-64, 5, 8}, {-60.5, 5.5, 7.5},
	} {
		frame, err := r3.NewFrame(r3.Vec{X: section.x, Y: -8}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
		require.NoError(t, err)
		require.NoError(t, heldcheck.Run(ctx, body))
		outline, err := body.SectionOutline(ctx, frame, units.Millimeters(.05))
		require.NoError(t, err)
		lo, hi := math.Inf(1), math.Inf(-1)
		nearest := math.Inf(1)
		for _, loop := range outline.Loops {
			for _, p := range loop {
				r := math.Hypot(p.Y+8, p.Z)
				lo = math.Min(lo, r)
				if p.Z < -0.1 {
					hi = math.Max(hi, r)
				}
				nearest = math.Min(nearest, math.Hypot(p.Y-(-11-2.5*math.Sqrt2), p.Z-(15-2.5*math.Sqrt2)))
			}
		}
		require.InDelta(t, section.inner, lo, .05, "inner radius at x=%g", section.x)
		require.InDelta(t, section.outer, hi, .05, "outer radius at x=%g", section.x)
		if section.x == -64 {
			require.LessOrEqual(t, nearest, .05, "R5 transition to 45 degree line")
		}
	}
}
