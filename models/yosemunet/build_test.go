package yosemunet

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/stretchr/testify/require"
)

func TestAssembledCorner(t *testing.T) {
	p := DefaultParams()
	other := p
	other.HipDepth, other.HipBackingDrop = 98, 10
	other.HipInboard = 370
	other.CommonRafterDrop, other.SideRafterStation, other.FitClearance = 18, 185, .5
	for _, fixture := range []struct {
		name string
		p    Params
	}{{"demonstrator", p}, {"deeper hip and higher roof bearing", other}} {
		t.Run(fixture.name, func(t *testing.T) {
			doc := decad.New()
			model, err := Build(t.Context(), doc, fixture.p)
			require.NoError(t, err)
			requireCornerFits(t, doc, model, fixture.p.FitClearance)
			requireAssemblyCuts(t, model, fixture.p)
		})
	}
}

func TestFitClearanceRange(t *testing.T) {
	for _, fit := range []struct {
		name string
		gap  float64
	}{{"tight minimum", .2}, {"regular", .35}} {
		t.Run(fit.name, func(t *testing.T) {
			p := DefaultParams()
			p.FitClearance = fit.gap
			doc := decad.New()
			model, err := Build(t.Context(), doc, p)
			require.NoError(t, err)
			requireCornerFits(t, doc, model, fit.gap)
			requireAssemblyCuts(t, model, p)
		})
	}
}

func TestRejectsHipThatHitsTenon(t *testing.T) {
	for _, depth := range []float64{105, 110} {
		p := DefaultParams()
		p.HipDepth = depth
		doc := decad.New()
		_, err := Build(t.Context(), doc, p)
		require.ErrorContains(t, err, "hip stock is too deep to clear the protruding tenon")
		require.Zero(t, len(doc.Bodies()))
	}
}

func TestRejectsHipStockThatStopsBeforeRafterHead(t *testing.T) {
	p := DefaultParams()
	p.SideRafterStation = 185
	p.HipInboard = 110
	_, err := Build(t.Context(), decad.New(), p)
	require.ErrorContains(t, err, "hip stock must cover the rafter head")
}

func TestHipSeatLayout(t *testing.T) {
	p := DefaultParams()
	seat := layoutSeat(p)
	require.InDelta(t, 2*p.CommonRafterDrop-60+45*math.Sqrt2/2, seat.seatOrigin.X, 1e-9)
	require.InDelta(t, p.HipDepth-p.HipBackingDrop-55*math.Sqrt(10)/3, seat.depth, 1e-9)
	require.InDelta(t, 3*seat.depth, seat.c, 1e-9)
	require.InDelta(t, 3*p.CommonRafterDrop, seat.d, 1e-9)
	require.InDelta(t, 90*3/(2*math.Sqrt2), seat.e-seat.d, 1e-9)
	require.InDelta(t, -60, seat.seatOrigin.Add(seat.across.Scale(45)).Sub(seat.along.Scale(seat.e)).Y, 1e-9)
	require.InDelta(t, -60, seat.seatOrigin.Sub(seat.across.Scale(45)).Sub(seat.along.Scale(seat.d)).Y, 1e-9)
}

func TestRejectsBeamAEndingInsideTheCrossing(t *testing.T) {
	p := DefaultParams()
	p.BeamALength = p.BeamHousingInset
	doc := decad.New()
	_, err := Build(t.Context(), doc, p)
	require.ErrorContains(t, err, "beam A stock must extend past beam B's inner face")
	require.Empty(t, doc.Bodies())
}

func TestRejectsZeroWedgeInputs(t *testing.T) {
	for _, lengths := range [][2]float64{{0, 0}, {0, 20}, {60, 0}} {
		p := DefaultParams()
		p.WedgeLength, p.WedgeInsertion = lengths[0], lengths[1]
		doc := decad.New()
		_, err := Build(t.Context(), doc, p)
		require.ErrorContains(t, err, "inputs must be positive and finite")
		require.Empty(t, doc.Bodies())
	}
}
