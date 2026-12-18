package mechanicalnand_test

// CI: isolated-tests

import (
	"fmt"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/mechanicalnand"
	"github.com/stretchr/testify/require"
)

func TestPair(t *testing.T) {
	for i := range 8 {
		t.Run(fmt.Sprintf("%03b", i), func(t *testing.T) {
			doc := decad.New()
			pair, err := mechanicalnand.BuildPair(t.Context(), doc, mechanicalnand.Params{A: i&4 != 0, B: i&2 != 0}, i&1 != 0)
			require.NoError(t, err)
			require.NoError(t, doc.VerifyContainers().Err())
			a, b := pair.First, pair.Second
			require.True(t, a.Lid == b.Lid)
			checkGate(t, a, false, i>>1)
			downstream := (i & 1) * 2
			y := 76.
			if i < 6 {
				downstream++
				y = 84
			}
			checkGate(t, b, true, downstream)
			link := bounds(t, pair.Link)
			require.InDelta(t, y, (link.Min.Y+link.Max.Y)/2, 1e-6)
			require.InDelta(t, y, bounds(t, a.Output).Max.Y-6, 1e-6)
			require.InDelta(t, y, bounds(t, b.B).Max.Y-6, 1e-6)
			// The entire 8 mm link sweep lies outside the lid and the independent input.
			require.Greater(t, link.Min.Y-bounds(t, a.Lid).Max.Y, 10.)
			require.Greater(t, bounds(t, b.A).Min.X-link.Max.X, 4.)
			// Once the first output seats, the entire carriage, including B, moves
			// half a millimetre. The opposite input cannot move independently.
			seated := bounds(t, a.Output).Max.Y - .5 - 6
			drivenEnd := 60 - (seated + 6 - 50)
			require.InDelta(t, []float64{28.5, 20.5}[downstream&1], drivenEnd, 1e-6)
			stop := max(drivenEnd, 60-bounds(t, b.A).Min.Y)
			require.Equal(t, downstream != 3, stop+61.5-60 > 25.5)
			checkCarriage(t, pair, y)
			checkStack(t, doc, []*mechanicalnand.Model{a, b}, pair.Link)
		})
	}
}
