package handcrankfan_test

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/bevelgear"
	"github.com/lestrrat-3d/decad-gallery/models/handcrankfan"
	"github.com/stretchr/testify/require"
)

func TestHandCrankFanBevelGap(t *testing.T) {
	doc := handcrankfan.NewDocument()
	pair, err := bevelgear.BuildPair(t.Context(), doc, handcrankfan.BevelParams())
	require.NoError(t, err)
	report, err := doc.Verify(t.Context(), decad.WithClearances())
	require.NoError(t, err)
	// The assertions compare counts and pointers only: a failure must not dump the bodies' graphs.
	require.Zero(t, len(report.Interferences), "interference count")
	require.Equal(t, 1, len(report.Clearances), "Verify proves a gap between the two gears")
	gap := report.Clearances[0]
	matched := gap.A == pair.Driving && gap.B == pair.Pinion || gap.A == pair.Pinion && gap.B == pair.Driving
	require.True(t, matched, "the gap is between the driving gear and the pinion")
	require.GreaterOrEqual(t, gap.Gap.Value.Base()-gap.Gap.Bound.Base(), 0.05)
}
