package nandgate

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// The output slider keeps 1.9 mm of wall or more beside the window that takes the link's hook, and beside the cut the
// hook's face runs back in, in 50 sections over its height.
func TestHookWindowHasThickWalls(t *testing.T) {
	body, err := OutputCarriage(t.Context(), decad.New())
	require.NoError(t, err)
	mesh, err := body.Tessellate(t.Context(), units.Millimeters(0.01), decad.WithVerification(decad.VerifyNone))
	require.NoError(t, err)
	for i := range 50 {
		z := 0.05 + 0.1*float64(i)
		least, where := thinnestBeside(mesh, z)
		t.Logf("height %.2f: %.2f at (%.2f, %.2f)", z, least, where.X, where.Y)
		require.False(t, math.IsInf(least, 1), "height %.2f: no window or no outer side in the section", z)
		require.Greater(t, least, 1.9, "height %.2f", z)
	}
}
