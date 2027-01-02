package nandgate

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/units"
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
			// The lever's end cut leaves its long pin's wall within 0.007 mm, and a section may read it as it is.
			doc := decad.New(decad.WithChainTolerance(units.Millimeters(0.01)))
			body, err := sources[name](t.Context(), doc)
			require.NoError(t, err)
			found, err := cornercheck.Check(t.Context(), body, p.axis, p.kept)
			require.NoError(t, err, cornercheck.Report(found, 8))
			require.Empty(t, found, cornercheck.Report(found, 8))
		})
	}
}
