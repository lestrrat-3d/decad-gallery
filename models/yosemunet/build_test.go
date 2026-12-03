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
	other.CommonRafterDrop, other.SideRafterStation = 18, 185
	for _, fixture := range []struct {
		name string
		p    Params
	}{{"demonstrator", p}, {"deeper hip and higher roof bearing", other}} {
		t.Run(fixture.name, func(t *testing.T) {
			doc := decad.New()
			model, err := Build(t.Context(), doc, fixture.p)
			require.NoError(t, err)
			requireCornerFits(t, doc, model)
		})
	}
}

func TestRejectsHipStockThatStopsBeforeRafterHead(t *testing.T) {
	p := DefaultParams()
	p.HipInboard = 110
	_, err := Build(t.Context(), decad.New(), p)
	require.ErrorContains(t, err, "hip stock must cover the rafter head")
}

func TestHipSeatLayout(t *testing.T) {
	p := DefaultParams()
	seat := layoutSeat(p)
	require.InDelta(t, 2*p.CommonRafterDrop-60+45*math.Sqrt2/2, seat.seatOrigin.X, 1e-9)
	require.InDelta(t, 95-9-55*math.Sqrt(10)/3, seat.depth, 1e-9)
	require.InDelta(t, 3*seat.depth, seat.c, 1e-9)
	require.InDelta(t, 3*p.CommonRafterDrop, seat.d, 1e-9)
	require.InDelta(t, 90*3/(2*math.Sqrt2), seat.e-seat.d, 1e-9)
	require.InDelta(t, -60, seat.seatOrigin.Add(seat.across.Scale(45)).Sub(seat.along.Scale(seat.e)).Y, 1e-9)
	require.InDelta(t, -60, seat.seatOrigin.Sub(seat.across.Scale(45)).Sub(seat.along.Scale(seat.d)).Y, 1e-9)
}
