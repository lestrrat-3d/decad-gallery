package plaquestand_test

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// gapMesh prepares body's verified tessellation for boundary clearance checks.
func gapMesh(t *testing.T, body *decad.Body, tol float64) *decad.MeshSurface {
	t.Helper()
	require.NoError(t, heldcheck.Run(t.Context(), body))
	mesh, err := body.Tessellate(t.Context(), units.Millimeters(tol), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
	surface, err := decad.NewMeshSurface(t.Context(), mesh)
	require.NoError(t, err)
	return surface
}
