package cubepuzzle_test

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestSlidingEdge(t *testing.T) {
	ctx := t.Context()
	doc := cubepuzzle.NewDocument()
	edge, err := cubepuzzle.BuildSlidingEdge(ctx, doc)
	require.NoError(t, err)
	// The print bounds and volumes come from the accepted revision 5 STL exports.
	requireSlidingPrintParts(t, doc, []slidingPrintPart{
		{"Edge Carriers", edge.Carrier, 1803.536079146,
			r3.NewVec(-12.373466591, -7.812360078, 0), r3.NewVec(12.372838176, 3.170000229, 18.5)},
		{"Edge Caps", edge.Cap, 2856.306227369,
			r3.NewVec(-9.25, -12.015417117, 0), r3.NewVec(9.25, 12.015226098, 13.562060478)},
		{"Tiles", edge.Tile, 244.757115140, r3.NewVec(-5.77, -5.77, 0), r3.NewVec(5.77, 5.77, 2)},
	})
}

func TestSlidingCorner(t *testing.T) {
	doc := cubepuzzle.NewDocument()
	corner, err := cubepuzzle.BuildSlidingCorner(t.Context(), doc)
	require.NoError(t, err)
	// The print bounds and volumes come from the accepted revision 1 STL exports.
	requireSlidingPrintParts(t, doc, []slidingPrintPart{
		{"Corner Carriers", corner.Carrier, 1909.013730865,
			r3.NewVec(-26.691278992, 5, 0), r3.NewVec(-5, 26.691496297, 21.691496297)},
		{"Corner Caps", corner.Cap, 3628.494859924,
			r3.NewVec(-12.727813315, -11.838834765, 0), r3.NewVec(13.206168008, 11.838834765, 18.317236175)},
		{"Tiles", corner.Tile, 244.757115140, r3.NewVec(-5.77, -5.77, 0), r3.NewVec(5.77, 5.77, 2)},
	})
}
