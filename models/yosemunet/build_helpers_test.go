package yosemunet

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func requireCornerFits(t *testing.T, doc *decad.Document, model *Assembly) {
	t.Helper()
	ctx := t.Context()
	require.NoError(t, doc.VerifyContainers().Err())
	require.NotEmpty(t, model.Sketches)
	for _, sk := range model.Sketches {
		require.NoError(t, sketchcheck.VerifyFullyConstrained(ctx, sk))
	}
	parts := []struct {
		name, container string
		body            *decad.Body
	}{
		{"beam A", "Eaves Beams", model.BeamA},
		{"beam B", "Eaves Beams", model.BeamB},
		{"hip", "Hip Rafter", model.Hip},
		{"end jack rafter", "Jack Rafters", model.EndRafter},
		{"side jack rafter", "Jack Rafters", model.SideRafter},
	}
	meshes := make([]meshgap.Mesh, len(parts))
	for i, part := range parts {
		require.True(t, part.body.IsSolid(), "%s", part.name)
		container, err := doc.ContainerOf(part.body)
		require.NoError(t, err)
		require.Equal(t, part.container, container.Name())
		mesh, err := part.body.Tessellate(ctx, units.Millimeters(.01), decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err, "%s", part.name)
		meshes[i], err = meshgap.New(mesh.Vertices(), mesh.Triangles(), mesh.Bound().Base())
		require.NoError(t, err, "%s", part.name)
	}
	for i, part := range parts {
		for j := 0; j < i; j++ {
			clear, err := meshes[i].ExceedsClearance(meshes[j], tightGap)
			require.NoError(t, err, "%s and %s", part.name, parts[j].name)
			require.True(t, clear, "%s and %s must clear by at least %.2f mm", part.name, parts[j].name, tightGap)
		}
	}
	report, err := doc.Verify(ctx)
	require.NoError(t, err)
	require.Zero(t, len(report.Interferences), "interfering body pairs")
}
