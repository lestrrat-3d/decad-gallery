package torsionspring_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/torsionspring"
	"github.com/stretchr/testify/require"
)

func TestDefaultSpring(t *testing.T) {
	p := torsionspring.DefaultParams()
	require.Equal(t, torsionspring.Params{
		WireDiameter: 1, OuterDiameter: 10, BodyTurns: 6,
		LowerLegLength: 28, UpperLegLength: 28, LegAngleDegrees: 150, LeftHand: true,
	}, p)
	require.InDelta(t, 1.001, checkSpring(t, p), 1e-12)
}

func TestSpringWithFewerTurnsAndLeftHandWinding(t *testing.T) {
	checkSpring(t, torsionspring.Params{
		WireDiameter: 0.8, OuterDiameter: 7, BodyTurns: 1,
		LowerLegLength: 14, UpperLegLength: 19, LegAngleDegrees: 180, LeftHand: true,
	})
}

func TestSpringWithMaximumTurnsAndParallelLegs(t *testing.T) {
	checkSpring(t, torsionspring.Params{
		WireDiameter: 1.3, OuterDiameter: 14, BodyTurns: 10,
		LowerLegLength: 36, UpperLegLength: 32, LegAngleDegrees: 0,
	})
}

func TestSpringWithRightAngleLegs(t *testing.T) {
	checkSpring(t, torsionspring.Params{
		WireDiameter: 1.1, OuterDiameter: 9.5, BodyTurns: 4,
		LowerLegLength: 17, UpperLegLength: 24, LegAngleDegrees: 90, LeftHand: true,
	})
}

func TestInvalidSpringParameters(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*torsionspring.Params)
		want   string
	}{
		{"zero wire", func(p *torsionspring.Params) { p.WireDiameter = 0 }, "wire diameter must be positive"},
		{"NaN wire", func(p *torsionspring.Params) { p.WireDiameter = math.NaN() }, "wire diameter must be finite"},
		{"infinite coil", func(p *torsionspring.Params) { p.OuterDiameter = math.Inf(1) }, "outer diameter must be finite"},
		{"no bore", func(p *torsionspring.Params) { p.OuterDiameter = 2 * p.WireDiameter }, "exceed twice"},
		{"too few turns", func(p *torsionspring.Params) { p.BodyTurns = 0 }, "body turns must be between 1 and 10"},
		{"too many turns", func(p *torsionspring.Params) { p.BodyTurns = 11 }, "body turns must be between 1 and 10"},
		{"zero lower leg", func(p *torsionspring.Params) { p.LowerLegLength = 0 }, "lower leg length must be positive"},
		{"negative upper leg", func(p *torsionspring.Params) { p.UpperLegLength = -1 }, "upper leg length must be positive"},
		{"negative angle", func(p *torsionspring.Params) { p.LegAngleDegrees = -1 }, "between 0 and 180"},
		{"large angle", func(p *torsionspring.Params) { p.LegAngleDegrees = 181 }, "between 0 and 180"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := torsionspring.DefaultParams()
			tc.change(&p)
			require.ErrorContains(t, p.Validate(), tc.want)
			doc := decad.New()
			m, err := torsionspring.Build(t.Context(), doc, p)
			require.ErrorContains(t, err, tc.want)
			require.Nil(t, m)
			require.Len(t, doc.Bodies(), 0)
		})
	}
}
