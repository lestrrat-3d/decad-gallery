package bevelgear_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/models/bevelgear"
	"github.com/lestrrat-3d/sketch"
	"github.com/stretchr/testify/require"
)

func TestBacklashThinsTheTooth(t *testing.T) {
	require.Zero(t, bevelgear.DefaultParams().Backlash)
	for _, tc := range []struct {
		name        string
		teeth, mate int
	}{
		{"root below base", 14, 28},
		{"root meets line", 31, 31},
		{"root above base", 60, 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := bevelgear.DefaultParams()
			p.Module, p.Teeth, p.MateTeeth = 2, tc.teeth, tc.mate
			pitch := p.Module * float64(p.Teeth) / (2 * math.Cos(math.Atan2(float64(p.Teeth), float64(p.MateTeeth))))
			full := pitchHalfAngles(t, p, pitch)
			p.Backlash = 0.2
			thin := pitchHalfAngles(t, p, pitch)
			for i := range full {
				require.InDelta(t, p.Backlash/(2*pitch), full[i]-thin[i], 1e-6, "flank %d", i)
			}
		})
	}
}

func TestBacklashOutOfRange(t *testing.T) {
	for _, backlash := range []float64{-0.1, 0.6, math.NaN()} {
		p := bevelgear.DefaultParams()
		p.Backlash = backlash
		_, _, err := bevelgear.BuildBackConeToothProfile(t.Context(), sketch.NewWorld(), p)
		require.Error(t, err, "backlash %v", backlash)
	}
}
