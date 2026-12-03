package yosemune_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestHipShoulderTool(t *testing.T) {
	origin := r3.Vec{X: 13, Y: 18, Z: 125}
	underside, err := yosemune.HipFrame(origin)
	require.NoError(t, err)
	const depth = 25
	for _, outboard := range []float64{0, 125} {
		body, sk, err := yosemune.HipShoulderTool(t.Context(), decad.New(), underside, outboard, depth)
		require.NoError(t, err)
		requireVerifiedCutter(t, body, sk)
		onSeat, onRamp := 0, 0
		for _, edge := range body.Edges() {
			start, end := edge.Start().Position().Value, edge.End().Position().Value
			a, b := start.Sub(origin), end.Sub(origin)
			if math.Abs(a.Dot(underside.V())-depth) < 1e-7 && math.Abs(b.Dot(underside.V())-depth) < 1e-7 &&
				math.Abs(a.Sub(b).Dot(underside.N())) > 1e-7 {
				onSeat++
				require.InDelta(t, outboard+1, math.Abs(a.Sub(b).Dot(underside.N())), 1e-7)
				require.InDelta(t, 0, math.Max(a.Dot(underside.N()), b.Dot(underside.N())), 1e-7)
			}
			if math.Abs(a.Sub(b).Dot(underside.V())) > 1e-7 &&
				math.Abs(a.Sub(b).Dot(underside.N())) > 1e-7 {
				onRamp++
				require.InDelta(t, 0, end.Z-start.Z, 1e-7)
				require.InDelta(t, (depth+1)*2*math.Sqrt2, math.Abs(a.Sub(b).Dot(underside.N())), 1e-7)
			}
		}
		require.Equal(t, 2, onSeat)
		require.Equal(t, 2, onRamp)
	}
}

func TestCutHipBearing(t *testing.T) {
	doc, host := bearingHost(t)
	origin := r3.Vec{X: 12, Y: 9, Z: 110}
	seat, err := yosemune.HipFrame(origin)
	require.NoError(t, err)
	const gap = .25
	out, sk, err := yosemune.CutHipBearing(t.Context(), doc, host, seat, gap)
	require.NoError(t, err)
	requireVerifiedCutter(t, out, sk)
	requireBearingFace(t, out, seat.V(), origin)
	for _, sign := range []float64{-1, 1} {
		side := seat.U().Scale(sign)
		requireBearingFace(t, out, side.Scale(-1), origin.Add(side.Scale(45+gap)))
	}
}

func TestCutRafterBearing(t *testing.T) {
	for _, axis := range []struct {
		name   string
		risesX bool
		up     r3.Vec
		origin r3.Vec
	}{
		{"rises X", true, r3.Vec{X: -1, Z: 2}, r3.Vec{X: -60, Y: 18, Z: 140}},
		{"rises Y", false, r3.Vec{Y: -1, Z: 2}, r3.Vec{X: 18, Y: -60, Z: 140}},
	} {
		for _, plane := range []struct {
			name              string
			height, clearance float64
		}{{"seat", 0, .25}, {"roof line", 55, 0}} {
			t.Run(axis.name+" "+plane.name, func(t *testing.T) {
				doc, host := bearingHost(t)
				out, sk, err := yosemune.CutRafterBearing(t.Context(), doc, host, yosemune.RafterBearing{
					Station: 18, Drop: 20, HalfWidth: 22.75, Height: plane.height,
					Clearance: plane.clearance, RisesX: axis.risesX,
				})
				require.NoError(t, err)
				requireVerifiedCutter(t, out, sk)
				normal := axis.up.Scale(1 / math.Sqrt(5))
				requireBearingFace(t, out, normal, axis.origin.Add(normal.Scale(plane.height-plane.clearance)))
			})
		}
	}
}

func TestHipShoulderRefusesInvalidDimensions(t *testing.T) {
	underside, err := yosemune.HipFrame(r3.Vec{})
	require.NoError(t, err)
	for _, c := range []struct {
		outboard, depth float64
		want            string
	}{
		{-1, 3, "outboard"}, {math.NaN(), 3, "outboard"}, {math.Inf(1), 3, "outboard"},
		{50, -5, "depth"}, {50, 0, "depth"}, {50, math.NaN(), "depth"}, {50, math.Inf(1), "depth"},
	} {
		doc := decad.New()
		_, _, err := yosemune.HipShoulderTool(t.Context(), doc, underside, c.outboard, c.depth)
		require.ErrorContains(t, err, c.want)
		require.Zero(t, len(doc.Bodies()))
	}
}

func TestCutHipBearingRefusesInvalidGap(t *testing.T) {
	seat, err := yosemune.HipFrame(r3.Vec{Z: 110})
	require.NoError(t, err)
	doc, host := bearingHost(t)
	for _, gap := range []float64{-60, -1, 0, .19, math.NaN(), math.Inf(1)} {
		_, _, err := yosemune.CutHipBearing(t.Context(), doc, host, seat, gap)
		require.ErrorContains(t, err, "hip bearing gap")
		require.Equal(t, 1, len(doc.Bodies()))
	}
}

func TestCutRafterBearingRefusesInvalidDimensions(t *testing.T) {
	doc, host := bearingHost(t)
	for _, tc := range []struct {
		name, want string
		change     func(*yosemune.RafterBearing)
	}{
		{"station NaN", "station must be finite", func(r *yosemune.RafterBearing) { r.Station = math.NaN() }},
		{"station past X", "outside host span", func(r *yosemune.RafterBearing) { r.Station = 5000 }},
		{"station past Y", "outside host span", func(r *yosemune.RafterBearing) { r.Station, r.RisesX = -5000, true }},
		{"negative drop", "drop", func(r *yosemune.RafterBearing) { r.Drop = -50 }},
		{"infinite drop", "drop", func(r *yosemune.RafterBearing) { r.Drop = math.Inf(1) }},
		{"negative half-width", "half-width", func(r *yosemune.RafterBearing) { r.HalfWidth = -22 }},
		{"zero half-width", "half-width", func(r *yosemune.RafterBearing) { r.HalfWidth = 0 }},
		{"negative height", "height", func(r *yosemune.RafterBearing) { r.Height = -1 }},
		{"height NaN", "height", func(r *yosemune.RafterBearing) { r.Height = math.NaN() }},
		{"negative clearance", "clearance", func(r *yosemune.RafterBearing) { r.Clearance = -3 }},
		{"infinite clearance", "clearance", func(r *yosemune.RafterBearing) { r.Clearance = math.Inf(1) }},
		{"tight minimum", "seat clearance", func(r *yosemune.RafterBearing) { r.Clearance = .19 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := yosemune.RafterBearing{Drop: 20, HalfWidth: 22.75, Clearance: .25}
			tc.change(&r)
			_, _, err := yosemune.CutRafterBearing(t.Context(), doc, host, r)
			require.ErrorContains(t, err, tc.want)
			require.Equal(t, 1, len(doc.Bodies()))
		})
	}
}
