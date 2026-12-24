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

func TestReferenceJawRing(t *testing.T) {
	ctx := t.Context()
	body, err := referenceJawRing(ctx, decad.New())
	require.NoError(t, err)
	requireBodyBounds(t, body, r3.Vec{X: -68, Z: 5}, r3.Vec{X: 68, Y: 68, Z: 15})
	require.NoError(t, heldcheck.Run(ctx, body))
	mesh, err := body.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
	require.NotNil(t, mesh)
	angle := 11.7 * math.Pi / 180
	radial := r3.Vec{X: math.Cos(angle), Y: math.Sin(angle)}
	frame, err := r3.NewFrame(r3.Vec{}, radial, r3.Vec{Z: 1})
	require.NoError(t, err)
	require.NoError(t, heldcheck.Run(ctx, body))
	section, err := body.SectionOutline(ctx, frame, units.Millimeters(.05))
	require.NoError(t, err)
	lo, hi, lowZ, highZ := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, loop := range section.Loops {
		for _, p := range loop {
			r := p.Dot(radial)
			if r > 0 {
				lo, hi = math.Min(lo, r), math.Max(hi, r)
				lowZ, highZ = math.Min(lowZ, p.Z), math.Max(highZ, p.Z)
			}
		}
	}
	// Reference 3MF gap at 11.7 degrees; its mesh error is unspecified.
	require.InDelta(t, 59.9844, lo, .05)
	require.InDelta(t, 67.9930, hi, .05)
	require.InDelta(t, 5, lowZ, .001)
	require.InDelta(t, 15, highZ, .001)
}
