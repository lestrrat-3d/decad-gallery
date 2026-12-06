package beartrap

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestCup(t *testing.T) {
	body := BuildCup(t.Context(), decad.New())
	requireBodyBounds(t, body, r3.Vec{X: -8.8, Y: 86.5, Z: -8.8}, r3.Vec{X: 8.8, Y: 95, Z: 8.8})
	requireBoreFaces(t, body, 1.35, r3.Vec{Y: 1}, 1)
	findings, err := cornercheck.Check(t.Context(), body, r3.Vec{Y: 1}, nil)
	require.NoError(t, err)
	require.Zero(t, len(findings), cornercheck.Report(findings, 10))
}
