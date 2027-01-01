package bevelgear_test

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/models/bevelgear"
	"github.com/lestrrat-3d/sketch"
	"github.com/stretchr/testify/require"
)

// pitchHalfAngles draws p's back-cone tooth, checks that its sketch is fully constrained, and returns the angle of
// each flank from the tooth's centre line, which lies at pi, where the flank crosses the radius pitch.
func pitchHalfAngles(t *testing.T, p bevelgear.Params, pitch float64) []float64 {
	t.Helper()
	s, profile, err := bevelgear.BuildBackConeToothProfile(t.Context(), sketch.NewWorld(), p)
	require.NoError(t, err)
	requireFullyConstrained(t, s)
	var angles []float64
	for _, edge := range profile.Outer {
		flank, ok := edge.Entity.(*sketch.FitSpline)
		if !ok {
			continue
		}
		radius := func(at float64) float64 {
			x, y := flank.Eval(at)
			return math.Hypot(x, y)
		}
		lo, hi := edge.TStart, edge.TEnd
		if radius(lo) > radius(hi) {
			lo, hi = hi, lo
		}
		require.Less(t, radius(lo), pitch)
		require.Greater(t, radius(hi), pitch)
		for range 60 {
			mid := (lo + hi) / 2
			if radius(mid) < pitch {
				lo = mid
				continue
			}
			hi = mid
		}
		x, y := flank.Eval(lo)
		angles = append(angles, math.Abs(math.Remainder(math.Atan2(y, x)-math.Pi, 2*math.Pi)))
	}
	require.Len(t, angles, 2)
	return angles
}
