package beartrap

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestRoundedJaw(t *testing.T) {
	body := BuildJaw(t.Context(), decad.New())
	requireBodyBounds(t, body, r3.Vec{X: -6, Y: -86}, r3.Vec{X: 86, Y: 87.5, Z: 12.0727})
	requireBoreFaces(t, body, 1.35, r3.Vec{Y: 1}, 2)
	findings, err := cornercheck.Check(t.Context(), body, r3.Vec{Z: 1}, nil)
	require.NoError(t, err)
	require.Equal(t, 1, len(findings), cornercheck.Report(findings, 10))
	f := findings[0]
	require.Equal(t, cornercheck.Tip, f.Kind)
	require.InDelta(t, -1.35, f.At.X, .05)
	require.InDelta(t, 87.5, f.At.Y, .05)
	require.InDelta(t, 3.5, f.Height, 1e-6)
	require.InDelta(t, 144.3, f.Turn, .2)
}
