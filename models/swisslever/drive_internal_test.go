package swisslever

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCrank(t *testing.T) {
	b := partBuilder(t)
	crank, err := b.buildCrank()
	require.NoError(t, err)
	require.True(t, crank.IsSolid())
	requireSketchesConstrained(t, b, 3)
	requireBoundsZ(t, crank, crankLow, crankHandleTop, crankThrow+crankEndRadius)

	// The keyed rear counterbore is open below z 36.30 inside its D outline; its floor is 1.0 thick.
	require.False(t, partInside(t, crank, -3.5, 0, 36.0), "keyed counterbore")
	require.True(t, partInside(t, crank, -3.9, 0, 36.0), "material round the counterbore")
	require.True(t, partInside(t, crank, -3.5, 0, 36.5), "the counterbore's floor")
	require.True(t, partInside(t, crank, 3.4, 0, 36.0), "beyond the counterbore's flat")
	require.GreaterOrEqual(t, crankHigh-(keyedCounterLow+keyedCounterLong), 1.0-1e-9)
	// The D socket goes through the floor.
	require.False(t, partInside(t, crank, -1.9, 0, 36.8), "socket arc")
	require.True(t, partInside(t, crank, -2.3, 0, 36.8), "floor round the socket")
	require.False(t, partInside(t, crank, 1.4, 0, 36.8), "socket flat")
	require.True(t, partInside(t, crank, 1.7, 0, 36.8), "floor past the socket flat")
	require.GreaterOrEqual(t, crankHubRadius-keyedCounterR, 1.6, "wall round the counterbore")

	// The arm reaches the handle along local +Y; its sides are tangent to the hub and end arcs.
	require.True(t, partInside(t, crank, 0, crankThrow+crankEndRadius-0.6, 35.8), "the arm's end")
	require.False(t, partInside(t, crank, 0, crankThrow+crankEndRadius+0.1, 35.8), "past the arm's end")
	beta := math.Asin((crankHubRadius - crankEndRadius) / crankThrow)
	mid := Polar(crankHubRadius, beta).Add(Polar(crankEndRadius, beta).Add(Pt{0, crankThrow})).Scale(0.5)
	side := mid.Sub(Polar(0.6, beta))
	require.True(t, partInside(t, crank, side.X, side.Y, 35.8), "inside the arm's side")
	require.False(t, partInside(t, crank, mid.X+0.1, mid.Y, 35.8), "outside the arm's side")

	// The handle: a 12 mm round post 20 mm tall on the arm's end, with a 1.5 mm root round.
	require.True(t, partInside(t, crank, handleRadius-0.1, crankThrow, crankHandleTop-0.5), "handle")
	require.False(t, partInside(t, crank, handleRadius+0.1, crankThrow, crankHandleTop-0.5), "past the handle")
	require.True(t, partInside(t, crank, handleRadius+0.5, crankThrow, crankHigh+0.2), "the handle's root round")
	require.GreaterOrEqual(t, handleRootRound, (crankHigh-crankLow)/2, "root round: half the arm's thickness")
	require.GreaterOrEqual(t, handleRadius, 2.0, "Thin pins: no straight cylinder under 2 mm radius")

	// The arm's faces are large, so their outline is chamfered; the handle's root stays inside the chamfer.
	o := partSection(t, crank, 35.8)
	require.Greater(t, o.PolygonArea().Base(), 400.0)
	require.GreaterOrEqual(t, crankEndRadius-0.5-(handleRadius+handleRootRound), 1.0, "flat between root and chamfer")
	require.False(t, partInside(t, crank, 0, -crankHubRadius+0.2, crankHigh-0.1), "front outline chamfered")
	require.False(t, partInside(t, crank, 0, -crankHubRadius+0.2, crankLow+0.1), "rear outline chamfered")
	require.True(t, partInside(t, crank, 0, -crankHubRadius+0.2, 35.8), "the arm between its chamfers")
	requireCorners(t, crank, crankDCorners(Pt{}))
}

func TestCrankCollar(t *testing.T) {
	b := partBuilder(t)
	ring, err := b.buildCrankCollar()
	require.NoError(t, err)
	require.True(t, ring.IsSolid())
	requireSketchesConstrained(t, b, 2)
	requireBoundsZ(t, ring, collarLow, collarLow+collarLong, collarRadius)
	require.GreaterOrEqual(t, collarLong, 3.0)
	// The collar fits the crank's keyed counterbore with 0.05 round: arc 3.75 - 3.7, flat 3.35 - 3.3.
	require.InDelta(t, 0.05, keyedCounterR-collarRadius, 1e-9)
	require.InDelta(t, 0.05, keyedCounterFlat-collarFlat, 1e-9)
	require.False(t, partInside(t, ring, -1.9, 0, 34.5), "bore arc")
	require.True(t, partInside(t, ring, -2.3, 0, 34.5), "wall")
	require.False(t, partInside(t, ring, 1.4, 0, 34.5), "bore flat")
	require.True(t, partInside(t, ring, 1.7, 0, 34.5), "chord wall")
	require.False(t, partInside(t, ring, 3.4, 0, 34.5), "beyond the chord")
	requireCorners(t, ring)
}

// TestCrankClearsEveryPose checks that the crank turns clear of every other body in every pose. Every body turns only
// about a vertical axis, so its height range is the same in every pose: the crank's lowest face stands 1.30 mm or more
// (Loose) above every body but the escape arbor and the crank collar it sits on. The crank is also turned through a
// whole turn in 10° steps and its mesh is proven 1.0 mm or more from the front plate and each bolt.
func TestCrankClearsEveryPose(t *testing.T) {
	l := localParts(t)
	g := &l.g
	low, _ := zRange(t, l.m.WindingCrank)
	require.InDelta(t, crankLow, low, 1e-3)
	for _, sl := range l.m.slots() {
		switch sl.name {
		case WindingCrankName, CrankCollarName, EscapeArborName:
			continue
		}
		_, high := zRange(t, *sl.dst)
		require.GreaterOrEqual(t, low-high, 1.30-1e-3, "%s reaches to z %.3f under the crank", sl.name, high)
	}
	near := []string{FrontPlateName}
	for i := 0; i < pillarCount; i++ {
		near = append(near, BoltName(i))
	}
	for a := 0; a < 360; a += 10 {
		crank := l.posedMesh(t, WindingCrankName, bodyPose{about: g.O, angle: float64(a) * deg, local: true})
		for _, n := range near {
			other := l.posedMesh(t, n, bodyPose{})
			gap, separated, err := crank.Exceeds(other, 1.0)
			require.NoError(t, err)
			require.True(t, separated, "crank at %d°: %s within 1.0 mm (gap lower bound %v)", a, n, gap)
		}
	}
}
