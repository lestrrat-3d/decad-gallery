package nandgate

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/stretchr/testify/require"
)

// The return band's peg pulls on the shuttle, which keeps 2 mm of material round the peg's pocket at both faces and
// between its two pockets.
func TestShuttleHoldsTheReturnPeg(t *testing.T) {
	t.Parallel()
	doc := decad.New()
	shuttle, err := Shuttle(t.Context(), doc)
	require.NoError(t, err)
	const (
		pocket = pegFootR + 0.25
		wall   = 2.0
	)
	for _, c := range []struct {
		name          string
		in, out       float64
		bottom, above float64
	}{
		{"round the lower pocket", pocket + 0.02, pocket + wall - 0.02, 0.02, pegPocket},
		{"round the upper pocket", pocket + 0.02, pocket + wall - 0.02, shuttleH - pegPocket, shuttleH - 0.02},
		{"between the pockets", pegHoleR + 0.02, pocket, shuttleH/2 - wall/2 + 0.02, shuttleH/2 + wall/2 - 0.02},
	} {
		ring, err := disc(t.Context(), doc, biasPegX, -biasPegY, c.out, c.bottom, c.above)
		require.NoError(t, err)
		hole, err := disc(t.Context(), doc, biasPegX, -biasPegY, c.in, c.bottom-1, c.above+1)
		require.NoError(t, err)
		ring, err = cut(t.Context(), ring, hole)
		require.NoError(t, err)
		shared, err := doc.IntersectionVolume(t.Context(), ring, shuttle)
		require.NoError(t, err)
		full := math.Pi * (c.out*c.out - c.in*c.in) * (c.above - c.bottom)
		require.InEpsilon(t, full, shared.Value.Base(), 0.005, c.name)
	}
}
