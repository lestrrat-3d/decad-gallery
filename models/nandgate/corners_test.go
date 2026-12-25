package nandgate

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/stretchr/testify/require"
)

// Every part's sections have round inside corners and blunt tips, except the listed ones.
func TestCorners(t *testing.T) {
	t.Parallel()
	parts := printedParts()
	require.Len(t, parts, len(sources), "every part is read")
	for name, p := range parts {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			body, err := sources[name](t.Context(), decad.New())
			require.NoError(t, err)
			found, err := cornercheck.Check(t.Context(), body, p.axis, p.kept)
			require.NoError(t, err, cornercheck.Report(found, 8))
			require.Empty(t, found, cornercheck.Report(found, 8))
		})
	}
}
