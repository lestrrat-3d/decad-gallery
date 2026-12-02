package cubepuzzle

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// J1: at the defaults the corner piece carries the J1 round. None of the six J1 edges is left (each checked), and the
// round has one torus on each column flat: axis along that face axis, centre CornerInner - r from the origin, major
// sqrt((Rout + r)^2 - (CornerInner - r)^2), minor r. At MAX J1 is one closed edge between Rout and the R6 corner
// sphere, which decad cannot round: it stays sharp and the piece has no J1 torus. Above J1MaxInnerRound (InnerRound
// 5.5) decad refuses the round: J1 stays the sharp six-edge loop.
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
			var left int
			for _, e := range corner.Edges() {
				a, b := e.Start().Position().Value, e.End().Position().Value
				if (near3(a, w.a) && near3(b, w.b)) || (near3(a, w.b) && near3(b, w.a)) {
					left++
				}
			}
			require.Zero(t, left, "J1 edge %d is left unrounded", i)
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
	t.Run("InnerRound 5.5", func(t *testing.T) {
		// Above J1MaxInnerRound decad refuses the J1 round, so J1 stays the sharp six-edge loop and the piece builds.
		p := DefaultParams()
		p.InnerRound = 5.5
		dm, err := p.Derive()
		require.NoError(t, err)
		require.False(t, dm.J1Rounded, "J1Rounded above J1MaxInnerRound")
		loop := j1Loop(p, dm)
		require.Len(t, loop, 6)
		corner, _, err := cornerPiece(t.Context(), NewDocument(), p, dm)
		require.NoError(t, err)
		_, err = heldEdges(corner, loop, "J1 loop")
		require.NoError(t, err, "all six J1 edges stay sharp")
		require.Empty(t, tori(corner), "no J1 torus")
	})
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

// J2: every case builds its edge piece with the J2 round on both slab faces at LobeRound. Neither J2 arc is left, and
// each slab face has one torus about X: centre (+-(w + r), 0, 0), major sqrt((Ru - r)^2 - (w + r)^2), minor r. DEF,
// MIN and SIDE take LobeRootRound (0.5); MAX takes LobeRootRoundWide (0.55), because its 0.5 round ends 0.0015 mm past
// the arm corner W and decad refuses it.
func TestCubePuzzleJ2Round(t *testing.T) {
	maxCase := Params{Core: CoreSphere, RadialClearance: 0.60, SideClearance: 0.60, FaceRound: 3.0, InnerRound: 6.0,
		CenterInnerRound: 6.0, CenterRadialGap: 0.40, CenterAxialGap: 0.40, TileBead: 0.20}
	side := DefaultParams()
	side.SideClearance = 0.60
	// tie: a 0.5 round ends 0.0512 mm past W, just over lobeTieMargin, so it takes LobeRootRound.
	tie := side
	tie.RadialClearance = 0.556
	for _, tc := range []struct {
		name string
		p    Params
		r    float64
	}{
		{"DEF", DefaultParams(), LobeRootRound},
		{"MIN", Params{Core: CoreSphere, RadialClearance: 0.45, SideClearance: 0.45, FaceRound: 2.5, InnerRound: 5.0,
			CenterInnerRound: 3.5, CenterRadialGap: 0.25, CenterAxialGap: 0.25}, LobeRootRound},
		{"SIDE", side, LobeRootRound},
		{"near the tie margin", tie, LobeRootRound},
		{"MAX", maxCase, LobeRootRoundWide},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dm, err := tc.p.Derive()
			require.NoError(t, err)
			require.InDelta(t, tc.r, dm.LobeRound, 1e-12, "LobeRound")
			edge, _, err := edgePiece(t.Context(), NewDocument(), tc.p, dm)
			require.NoError(t, err)
			require.True(t, edge.IsSolid(), "edge piece is a solid")
			_, err = heldEdges(edge, j2Ends(tc.p, dm), "J2 arc")
			require.Error(t, err, "a J2 arc is left unrounded")
			for _, e := range edge.Edges() {
				a, b := e.Start().Position().Value, e.End().Position().Value
				onArc := func(q r3.Vec) bool {
					return math.Abs(math.Abs(q.X)-dm.TongueHalfWidth) <= junctionMatch &&
						math.Abs(q.Len()-Ru) <= junctionMatch
				}
				require.False(t, onArc(a) && onArc(b) && a.Sub(b).Len() > junctionMatch,
					"an edge on a slab face and Ru is left: %v to %v", a, b)
			}
			r, w := dm.LobeRound, dm.TongueHalfWidth
			major := math.Sqrt((Ru-r)*(Ru-r) - (w+r)*(w+r))
			sides := map[float64]int{}
			for _, f := range edge.Faces() {
				s, ok := f.Surface().(decad.Torus)
				if !ok || math.Abs(s.Minor.Base()-r) > 1e-9 {
					continue
				}
				require.InDelta(t, 1, math.Abs(s.Axis.Dot(dirX))/s.Axis.Len(), 1e-9, "J2 torus axis")
				require.InDelta(t, major, s.Major.Base(), 1e-9, "J2 torus major")
				require.InDelta(t, 0, math.Hypot(s.Center.Y, s.Center.Z), 1e-9, "J2 torus centre off X")
				require.InDelta(t, w+r, math.Abs(s.Center.X), 1e-9, "J2 torus centre along X")
				sides[math.Copysign(1, s.Center.X)]++
			}
			require.Equal(t, map[float64]int{-1: 1, 1: 1}, sides, "one J2 torus on each slab face")
		})
	}
	// MAX at LobeRootRound: the round would end 0.0015 mm past W, under lobeTieMargin, and decad refuses it. If decad
	// ever admits it, the 0.55 choice for MAX can be revisited.
	t.Run("MAX at 0.5 refuses", func(t *testing.T) {
		dm, err := maxCase.Derive()
		require.NoError(t, err)
		require.Less(t, lobeSetback(maxCase, dm, LobeRootRound), lobeTieMargin)
		dm.LobeRound = LobeRootRound
		_, _, err = edgePiece(t.Context(), NewDocument(), maxCase, dm)
		require.ErrorContains(t, err, "edge J2 round")
	})
}

// lobeSetback matches the closed form of steps.md "Derive" at the documented cases: DEF 0.175, SIDE 0.171, MAX 0.0015
// for 0.5 and 0.0707 for 0.55.
func TestCubePuzzleLobeSetback(t *testing.T) {
	side := DefaultParams()
	side.SideClearance = 0.60
	maxCase := Params{Core: CoreSphere, RadialClearance: 0.60, SideClearance: 0.60, FaceRound: 3.0, InnerRound: 6.0,
		CenterInnerRound: 6.0, CenterRadialGap: 0.40, CenterAxialGap: 0.40, TileBead: 0.20}
	for _, tc := range []struct {
		name string
		p    Params
		r    float64
		want float64
	}{
		{"DEF", DefaultParams(), LobeRootRound, 0.174999},
		{"SIDE", side, LobeRootRound, 0.170982},
		{"MAX at 0.5", maxCase, LobeRootRound, 0.001486},
		{"MAX at 0.55", maxCase, LobeRootRoundWide, 0.070689},
	} {
		dm, err := tc.p.Derive()
		require.NoError(t, err, tc.name)
		require.InDelta(t, tc.want, lobeSetback(tc.p, dm, tc.r), 1e-5, tc.name)
	}
}
