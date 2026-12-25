package nandgate

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/stretchr/testify/require"
)

// Every assembly files each of its bodies in the container of its kind.
func TestAssemblies(t *testing.T) {
	t.Parallel()
	require.Len(t, Placements(SolveTree(pressed(0))), 47)
	require.Len(t, LatchedPlacements(SolveLatched([4]bool{})), 79)

	for _, out := range []Lane{WithA, WithB} {
		doc := decad.New()
		parts, err := AssembleModule(t.Context(), doc, Solve(Released, Released), out)
		require.NoError(t, err)
		require.Len(t, parts, 15)
		filed := map[string]int{}
		for _, c := range doc.Root().Children() {
			filed[c.Name()] = len(c.Bodies())
		}
		require.Equal(t, map[string]int{BaseContainerName: 1, InputsContainerName: 2, BarsContainerName: 1,
			CarriersContainerName: 1, LeversContainerName: 1, OutputsContainerName: 1, KeysContainerName: 2,
			FootPinsContainerName: 4, BandPinsContainerName: 2}, filed)
	}
}
