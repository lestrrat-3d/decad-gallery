package beartrap

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestCompleteJaw(t *testing.T) {
	body := BuildJaw(t.Context(), decad.New())
	requireBodyBounds(t, body, r3.Vec{X: -68, Y: -16, Z: -8}, r3.Vec{X: 68, Y: 68, Z: 25})
	requireBoreFaces(t, body, 5, r3.Vec{X: 1}, 4)
	findings, err := cornercheck.Check(t.Context(), body, r3.Vec{Z: 1}, nil)
	require.NoError(t, err)
	require.Equal(t, 4, len(findings), cornercheck.Report(findings, 8))
	seen := [4]bool{}
	positions := [4]float64{-67, -61, 61, 67}
	for _, finding := range findings {
		match := -1
		for i, x := range positions {
			if finding.At.Sub(r3.Vec{X: x, Z: 10}).Len() < .05 {
				match = i
			}
		}
		require.NotEqual(t, -1, match, "unexpected corner: %s", cornercheck.Report([]cornercheck.Finding{finding}, 1))
		require.False(t, seen[match], "duplicate corner at X=%g", positions[match])
		seen[match] = true
		require.Equal(t, cornercheck.Inside, finding.Kind)
		require.InDelta(t, 135, finding.Turn, .1)
		require.InDelta(t, 10, finding.Height, .05)
	}
	volume, err := body.Volume()
	require.NoError(t, err)
	require.InDelta(t, 32225.0573, volume.Value.Base(), 2, "volume of ring, two barrels and 22 teeth")
	for _, section := range []struct{ angle, low, high float64 }{
		{85.5, -5, 25}, {78.3, 5, 15},
	} {
		a := section.angle * math.Pi / 180
		frame, err := r3.NewFrame(r3.Vec{}, r3.Vec{X: math.Cos(a), Y: math.Sin(a)}, r3.Vec{Z: 1})
		require.NoError(t, err)
		outline, err := body.SectionOutline(t.Context(), frame, units.Millimeters(.05))
		require.NoError(t, err)
		low, high := math.Inf(1), math.Inf(-1)
		for _, loop := range outline.Loops {
			for _, p := range loop {
				low, high = math.Min(low, p.Z), math.Max(high, p.Z)
			}
		}
		require.InDelta(t, section.low, low, .05, "section at %g degrees", section.angle)
		require.InDelta(t, section.high, high, .05, "section at %g degrees", section.angle)
	}
}
