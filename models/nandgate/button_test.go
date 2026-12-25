package nandgate

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// The walls beside the button's two slots, which the finger and the crank bear on, are 2 mm or more.
func TestButtonSlotWalls(t *testing.T) {
	t.Parallel()
	body, err := Button(t.Context(), decad.New())
	require.NoError(t, err)
	mesh, err := body.Tessellate(t.Context(), units.Millimeters(0.015), decad.WithVerification(decad.VerifyNone))
	require.NoError(t, err)
	widest := 0.0
	for _, v := range mesh.Vertices() { // the slots' floors reach every part of their walls
		if math.Abs(v.Z-(buttonZ+slotDeep)) < 1e-6 && v.X > buttonX0+1 && v.X < buttonX1-1 && math.Abs(v.Y) < buttonHalf-0.01 {
			widest = math.Max(widest, math.Abs(v.Y))
		}
	}
	require.Greater(t, widest, 8.0, "the slots' walls are found")
	require.LessOrEqual(t, widest, buttonHalf-2.0)
}
