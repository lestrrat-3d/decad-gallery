package mechanicalnand_test

// CI: isolated-tests

import (
	"fmt"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/mechanicalnand"
	"github.com/stretchr/testify/require"
)

func TestGate(t *testing.T) {
	for i := range 4 {
		t.Run(fmt.Sprintf("%02b", i), func(t *testing.T) {
			doc := decad.New()
			m, err := mechanicalnand.Build(t.Context(), doc, mechanicalnand.Params{A: i&2 != 0, B: i&1 != 0})
			require.NoError(t, err)
			require.NoError(t, doc.VerifyContainers().Err())
			checkGate(t, m, false, i)
			checkStack(t, doc, []*mechanicalnand.Model{m}, nil)
		})
	}
}
