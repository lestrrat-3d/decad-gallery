package disclock_test

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad-gallery/models/disclock"
	"github.com/stretchr/testify/require"
)

// TestEveryKeyBuilds builds the key for each of the 27 code combinations. The key is the only part the code changes,
// and its build verifies every sketch it draws as fully constrained, so this covers every parameter branch.
func TestEveryKeyBuilds(t *testing.T) {
	codes := []float64{75, 100, 125}
	for _, a := range codes {
		for _, b := range codes {
			for _, c := range codes {
				p := disclock.Params{KeyCuts: [3]float64{a, b, c}}
				key, err := disclock.BuildKey(t.Context(), disclock.NewDocument(), p)
				require.NoError(t, err, "%v", p.KeyCuts)
				require.NotNil(t, key, "%v", p.KeyCuts)
			}
		}
	}
}
