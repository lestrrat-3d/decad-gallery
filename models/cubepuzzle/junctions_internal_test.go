package cubepuzzle

// CI: isolated-tests

import (
	"fmt"
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// J1: at the defaults the corner piece carries the J1 round. None of the six J1 edges is left (each checked), and the
// round has one torus on each column flat: axis along that face axis, centre CornerInner - r from the origin, major
// sqrt((Rout + r)^2 - (CornerInner - r)^2), minor r. At MAX J1 is one closed edge between Rout and the R6 corner
// sphere, which decad cannot round: it stays sharp and the piece has no J1 torus. The far corners of the J1 round
// box build rounded; outside the box (InnerRound 5.5; RadialClearance 0.60 with InnerRound 5.08) J1 stays the sharp
// six-edge loop.
func TestCubePuzzleJ1Round(t *testing.T) {
	r := CornerRootRound
	tori := func(b *decad.Body) []decad.Torus {
		var out []decad.Torus
		for _, f := range b.Faces() {
			if s, ok := f.Surface().(decad.Torus); ok && math.Abs(s.Minor.Base()-r) <= 1e-9 {
				out = append(out, s)
			}
		}
		return out
	}
	t.Run("DEF", func(t *testing.T) {
		p := DefaultParams()
		dm, err := p.Derive()
		require.NoError(t, err)
		loop := j1Loop(p, dm)
		require.Len(t, loop, 6)
		corner, _, err := cornerPiece(t.Context(), NewDocument(), p, dm)
		require.NoError(t, err)
		for i, w := range loop {
			require.Zero(t, countEdges(corner, w), "J1 edge %d is left unrounded", i)
		}
		found := tori(corner)
		require.Len(t, found, 3, "one J1 torus on each column flat")
		major := math.Sqrt((dm.Rout+r)*(dm.Rout+r) - (CornerInner-r)*(CornerInner-r))
		for _, axis := range []r3.Vec{dirX, dirY, dirZ} {
			var hits int
			for _, s := range found {
				if math.Abs(math.Abs(s.Axis.Dot(axis))-s.Axis.Len()) > 1e-9 {
					continue
				}
				hits++
				require.InDelta(t, major, s.Major.Base(), 1e-9, "J1 torus major about %v", axis)
				require.InDelta(t, 0, s.Center.Add(axis.Scale(CornerInner-r)).Len(), 1e-9, "J1 torus centre about %v", axis)
			}
			require.Equal(t, 1, hits, "J1 tori about %v", axis)
		}
	})
	// The far corners of the J1 round box build with J1 rounded (the defaults are its near corner).
	for _, c := range []struct{ rc, ri float64 }{
		{J1MaxRadialClearance, 5.0}, {0.45, J1MaxInnerRound}, {J1MaxRadialClearance, J1MaxInnerRound},
	} {
		t.Run(fmt.Sprintf("box corner RC %.2f IR %.2f", c.rc, c.ri), func(t *testing.T) {
			p := DefaultParams()
			p.RadialClearance, p.InnerRound = c.rc, c.ri
			dm, err := p.Derive()
			require.NoError(t, err)
			require.True(t, dm.J1Rounded, "J1Rounded inside the box")
			loop := j1Loop(p, dm)
			corner, _, err := cornerPiece(t.Context(), NewDocument(), p, dm)
			require.NoError(t, err)
			require.True(t, corner.IsSolid(), "corner piece is a solid")
			for i, w := range loop {
				require.Zero(t, countEdges(corner, w), "J1 edge %d is left unrounded", i)
			}
			require.Len(t, tori(corner), 3, "one J1 torus on each column flat")
		})
	}
	// Outside the box decad refuses the J1 round, so J1 stays the sharp six-edge loop and the piece builds: above
	// J1MaxInnerRound (InnerRound 5.5), and above J1MaxRadialClearance alone (RadialClearance 0.60
	// with InnerRound J1MaxInnerRound, where decad's window on face 7 leaves no margin).
	for _, c := range []struct{ rc, ri float64 }{{0.45, 5.5}, {0.60, J1MaxInnerRound}} {
		t.Run(fmt.Sprintf("outside RC %.2f IR %.2f", c.rc, c.ri), func(t *testing.T) {
			p := DefaultParams()
			p.RadialClearance, p.InnerRound = c.rc, c.ri
			dm, err := p.Derive()
			require.NoError(t, err)
			require.False(t, dm.J1Rounded, "J1Rounded outside the box")
			loop := j1Loop(p, dm)
			require.Len(t, loop, 6)
			corner, _, err := cornerPiece(t.Context(), NewDocument(), p, dm)
			require.NoError(t, err)
			_, err = heldEdges(corner, loop, "J1 loop")
			require.NoError(t, err, "all six J1 edges stay sharp")
			require.Empty(t, tori(corner), "no J1 torus")
		})
	}
	t.Run("MAX", func(t *testing.T) {
		p := Params{Core: CoreSphere, RadialClearance: 0.60, SideClearance: 0.60, FaceRound: 3.0, InnerRound: 6.0,
			CenterInnerRound: 6.0, CenterRadialGap: 0.40, CenterAxialGap: 0.40, TileBead: 0.20}
		dm, err := p.Derive()
		require.NoError(t, err)
		require.Nil(t, j1Loop(p, dm), "MAX's column cylinders lie outside Rout")
		corner, _, err := cornerPiece(t.Context(), NewDocument(), p, dm)
		require.NoError(t, err)
		require.Empty(t, tori(corner), "MAX's J1 stays sharp")
		centre, ri := r3.NewVec(-16, -16, -16), p.InnerRound
		var closed int
		for _, e := range corner.Edges() {
			s := e.Start().Position().Value
			if s == e.End().Position().Value && math.Abs(s.Len()-dm.Rout) <= junctionMatch &&
				math.Abs(s.Sub(centre).Len()-ri) <= junctionMatch {
				closed++
			}
		}
		require.Equal(t, 1, closed, "MAX's J1: one closed edge between Rout and the corner sphere")
	})
}
