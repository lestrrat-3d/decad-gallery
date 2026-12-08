package torsionspring_test

// CI: isolated-tests

import (
	"context"
	"fmt"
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

func TestSpringWithNegativeLegAngles(t *testing.T) {
	for _, tc := range []struct {
		turns int
		angle float64
		left  bool
	}{{6, -63, true}, {6, -63, false}, {9, -179, false}, {1, -90, true}} {
		t.Run(fmt.Sprintf("turns_%d_angle_%g_left_%v", tc.turns, tc.angle, tc.left), func(t *testing.T) {
			checkSpring(t, torsionspring.Params{
				WireDiameter: 1.5, OuterDiameter: 19.5, BodyTurns: tc.turns,
				LowerLegLength: 23, UpperLegLength: 22, LegAngleDegrees: tc.angle, LeftHand: tc.left,
			})
		})
	}
}

func TestSpringAtMinimumDiameterRatio(t *testing.T) {
	checkSpring(t, torsionspring.Params{
		WireDiameter: 0.01, OuterDiameter: 0.04, BodyTurns: 2,
		LowerLegLength: 0.28, UpperLegLength: 0.31, LegAngleDegrees: 60,
	})
}

func TestSpringAtMaximumDiameterRatio(t *testing.T) {
	checkSpring(t, torsionspring.Params{
		WireDiameter: 0.5, OuterDiameter: 60, BodyTurns: 10,
		LowerLegLength: 120, UpperLegLength: 98, LegAngleDegrees: 90, LeftHand: true,
	})
}

func TestSpringAtMaximumWireAndOuterDiameters(t *testing.T) {
	checkSpring(t, torsionspring.Params{
		WireDiameter: 3, OuterDiameter: 100, BodyTurns: 10,
		LowerLegLength: 150, UpperLegLength: 120, LegAngleDegrees: 0,
	})
}

func TestThinCoilsWithLongLegs(t *testing.T) {
	for _, tc := range []struct {
		wire, outer float64
		turns       int
		angles      []float64
	}{
		{0.01, 1.2, 10, []float64{0, 180}},
		{0.01, 1.2, 6, []float64{0}},
		{0.01, 1.2, 7, []float64{0}},
		{0.01, 1.2, 8, []float64{0}},
		{0.05, 4, 10, []float64{90}},
		{0.05, 6, 10, []float64{30, 90, 120, 179}},
		{0.1, 8, 10, []float64{45, 135}},
		{0.1, 12, 10, []float64{45, 135}},
		{0.2, 16, 10, []float64{45, 135}},
		{0.2, 24, 10, []float64{45, 135}},
	} {
		for _, angle := range tc.angles {
			name := fmt.Sprintf("wire_%g_outer_%g_turns_%d_angle_%g", tc.wire, tc.outer, tc.turns, angle)
			t.Run(name, func(t *testing.T) {
				p := torsionspring.DefaultParams()
				p.WireDiameter, p.OuterDiameter = tc.wire, tc.outer
				p.BodyTurns, p.LegAngleDegrees = tc.turns, angle
				checkSpring(t, p)
			})
		}
	}
}

func TestThinCoilWithDifferentLegLengths(t *testing.T) {
	for _, length := range []float64{5, 100} {
		t.Run(fmt.Sprintf("legs_%g_mm", length), func(t *testing.T) {
			p := torsionspring.DefaultParams()
			p.WireDiameter, p.OuterDiameter = 0.01, 1.2
			p.BodyTurns, p.LegAngleDegrees = 10, 0
			p.LowerLegLength, p.UpperLegLength = length, length
			checkSpring(t, p)
		})
	}
}

func TestExactDecimalUpperRatioLimit(t *testing.T) {
	for _, tc := range []struct{ wire, outer float64 }{{0.011, 1.32}, {0.06, 7.2}, {0.57, 68.4}} {
		p := torsionspring.DefaultParams()
		p.WireDiameter, p.OuterDiameter = tc.wire, tc.outer
		require.NoError(t, p.Validate(), "wire %g, outer diameter %g", tc.wire, tc.outer)
	}
}

func TestInvalidSpringParameters(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*torsionspring.Params)
		want   string
	}{
		{"zero wire", func(p *torsionspring.Params) { p.WireDiameter = 0 }, "WireDiameter"},
		{"below minimum wire", func(p *torsionspring.Params) { p.WireDiameter = math.Nextafter(0.01, 0) }, "0.01"},
		{"above maximum wire", func(p *torsionspring.Params) { p.WireDiameter = math.Nextafter(3, 4) }, "WireDiameter"},
		{"NaN wire", func(p *torsionspring.Params) { p.WireDiameter = math.NaN() }, "WireDiameter"},
		{"infinite coil", func(p *torsionspring.Params) { p.OuterDiameter = math.Inf(1) }, "OuterDiameter"},
		{"below minimum ratio", func(p *torsionspring.Params) { p.OuterDiameter = math.Nextafter(4, 0) }, "ratio"},
		{"above maximum ratio", func(p *torsionspring.Params) {
			p.WireDiameter = 0.5
			p.OuterDiameter = math.Nextafter(math.Nextafter(60, 61), 61)
		}, "ratio"},
		{"above maximum outer diameter", func(p *torsionspring.Params) { p.OuterDiameter = math.Nextafter(100, 101) }, "100"},
		{"too few turns", func(p *torsionspring.Params) { p.BodyTurns = 0 }, "BodyTurns"},
		{"too many turns", func(p *torsionspring.Params) { p.BodyTurns = 11 }, "BodyTurns"},
		{"zero lower leg", func(p *torsionspring.Params) { p.LowerLegLength = 0 }, "LowerLegLength"},
		{"negative upper leg", func(p *torsionspring.Params) { p.UpperLegLength = -1 }, "UpperLegLength"},
		{"infinite lower leg", func(p *torsionspring.Params) { p.LowerLegLength = math.Inf(1) }, "LowerLegLength"},
		{"NaN angle", func(p *torsionspring.Params) { p.LegAngleDegrees = math.NaN() }, "LegAngleDegrees"},
		{"angle at -180", func(p *torsionspring.Params) { p.LegAngleDegrees = -180 }, "LegAngleDegrees"},
		{"too many total turns", func(p *torsionspring.Params) {
			p.BodyTurns, p.LegAngleDegrees = 10, -0.01
		}, "more than 10.5"},
		{"large angle", func(p *torsionspring.Params) { p.LegAngleDegrees = 181 }, "LegAngleDegrees"},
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

func TestBuildSpringRejectsMissingArguments(t *testing.T) {
	p := torsionspring.DefaultParams()
	doc := decad.New()
	var nilContext context.Context
	_, err := torsionspring.Build(nilContext, doc, p)
	require.ErrorContains(t, err, "context")
	require.Empty(t, doc.Bodies())
	_, err = torsionspring.Build(t.Context(), nil, p)
	require.ErrorContains(t, err, "document")
}

func TestCanceledSpringBuildLeavesDocumentEmpty(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	doc := decad.New()
	_, err := torsionspring.Build(ctx, doc, torsionspring.DefaultParams())
	require.ErrorIs(t, err, context.Canceled)
	require.Empty(t, doc.Bodies())
}

func TestSpringReportsDimensionsWhenSweepCannotBuild(t *testing.T) {
	p := torsionspring.DefaultParams()
	p.LowerLegLength = 1e300
	require.NoError(t, p.Validate())
	doc := decad.New()
	_, err := torsionspring.Build(t.Context(), doc, p)
	require.ErrorContains(t, err, "1e+300")
	require.ErrorContains(t, err, "OuterDiameter")
	require.ErrorContains(t, err, "WireDiameter")
	require.ErrorContains(t, err, "ratio=10")
	require.ErrorContains(t, err, "BodyTurns")
	require.ErrorContains(t, err, "LegAngleDegrees")
	require.Empty(t, doc.Bodies())
}
