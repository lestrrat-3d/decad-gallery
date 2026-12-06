package beartrap

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestSquareRootBase(t *testing.T) {
	body := BuildBase(t.Context(), decad.New())
	requireBodyBounds(t, body, r3.Vec{X: -32, Y: -100}, r3.Vec{X: 32, Y: 100, Z: 24})
	requireBoreFaces(t, body, 1.3, r3.Vec{Y: 1}, 8)
	var bottom, top int
	for _, face := range body.Faces() {
		p, ok := face.Surface().(decad.Plane)
		if !ok || math.Abs(math.Abs(p.Frame.N().Z)-math.Sqrt2/2) > 1e-6 {
			continue
		}
		if math.Abs(p.Frame.Origin().Z-.5) < 1e-6 {
			bottom++
		} else if math.Abs(p.Frame.Origin().Z-5.5) < 1e-6 {
			top++
		}
	}
	require.Equal(t, 4, bottom, "bottom chamfer faces")
	require.Equal(t, 4, top, "top chamfer faces")
	findings, err := cornercheck.Check(t.Context(), body, r3.Vec{Z: 1}, nil)
	require.NoError(t, err)
	require.Zero(t, len(findings), cornercheck.Report(findings, 10))
}
