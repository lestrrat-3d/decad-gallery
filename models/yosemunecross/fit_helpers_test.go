package yosemunecross

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func requireLocation(t *testing.T, body *decad.Body, point r3.Vec, want decad.PointLocation) {
	t.Helper()
	got, err := body.LocatePoint(t.Context(), point, units.Millimeters(.005))
	require.NoError(t, err)
	require.Equal(t, want, got, "location of point %v", point)
}

func requireClear(t *testing.T, doc *decad.Document, bodies []*decad.Body) {
	t.Helper()
	meshes := make([]meshgap.Mesh, len(bodies))
	for i, body := range bodies {
		require.True(t, body.IsSolid(), "body %d", i)
		mesh, err := body.Tessellate(t.Context(), units.Millimeters(.01), decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err, "body %d", i)
		meshes[i], err = meshgap.New(mesh.Vertices(), mesh.Triangles(), mesh.Bound().Base())
		require.NoError(t, err, "body %d", i)
		for j := 0; j < i; j++ {
			clear, err := meshes[i].ExceedsClearance(meshes[j], yosemune.TightGap)
			require.NoError(t, err, "pair %d and %d", i, j)
			require.True(t, clear, "pair %d and %d must clear by at least %.2f mm", i, j, yosemune.TightGap)
		}
	}
	report, err := doc.Verify(t.Context())
	require.NoError(t, err)
	require.Zero(t, len(report.Interferences), "interfering body pairs")
}
