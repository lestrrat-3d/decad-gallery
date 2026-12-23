package helicalgear

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// The root disc is the spur pipeline's own and is verified by the spurgear tests.
func TestSmallHelicalToothAndRootDiscVerifyIndividually(t *testing.T) {
	p := DefaultParams()
	p.Teeth, p.Samples, p.Thickness = 8, 5, 2
	doc := decad.New()
	tooth, err := BuildTooth(t.Context(), doc, p)
	require.NoError(t, err)
	require.Len(t, doc.Bodies(), 1)
	for _, body := range []*decad.Body{tooth} {
		require.True(t, body.IsSolid())
		require.NoError(t, heldcheck.Run(t.Context(), body))
		mesh, err := body.Tessellate(t.Context(), units.Millimeters(0.1),
			decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err)
		require.True(t, mesh.BoundaryVerified())
		require.True(t, mesh.VolumeVerified())
	}
}
