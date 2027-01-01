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
	require.Empty(t, report.Interferences)
	require.Len(t, report.Clearances, 1, "Verify proves a gap between the two gears")
	gap := report.Clearances[0]
	require.ElementsMatch(t, []*decad.Body{pair.Driving, pair.Pinion}, []*decad.Body{gap.A, gap.B})
	require.GreaterOrEqual(t, gap.Gap.Value.Base()-gap.Gap.Bound.Base(), 0.05)
}
