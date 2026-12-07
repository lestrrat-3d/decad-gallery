package twistsnap_test

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

var jointAxis = r3.Vec{Z: 1}

func checkedMesh(t *testing.T, body *decad.Body) *decad.Mesh {
	t.Helper()
	mesh, err := body.Tessellate(t.Context(), units.Millimeters(.02), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
	return mesh
}

func gapMesh(t *testing.T, mesh *decad.Mesh, lift float64) meshgap.Mesh {
	t.Helper()
	vertices := mesh.Vertices()
	for i := range vertices {
		vertices[i].Z += lift
	}
	m, err := meshgap.New(vertices, mesh.Triangles(), mesh.Bound().Base())
	require.NoError(t, err)
	return m
}

func turnMesh(
	t *testing.T, mesh meshgap.Mesh, buffer *meshgap.RotationBuffer, angle float64,
) meshgap.Mesh {
	t.Helper()
	turned, err := mesh.RotatedUsing(jointAxis, angle*math.Pi/180, buffer)
	require.NoError(t, err)
	return turned
}

func requireGap(t *testing.T, mover, receiver meshgap.Mesh, minGap float64, pose string) {
	t.Helper()
	clear, err := mover.ExceedsClearance(receiver, minGap)
	require.NoError(t, err, "%s", pose)
	require.True(t, clear, "%s needs a proven gap above %g mm", pose, minGap)
}

// unionInputs reads the actual geometry before and after adding a moving or fixed feature.
func unionInputs(t *testing.T, history *decad.OperationHistory, output *decad.Body) (*decad.Body, *decad.Body) {
	t.Helper()
	operation, err := history.Producer(output)
	require.NoError(t, err)
	require.Equal(t, decad.OperationUnion, operation.Kind())
	inputs := operation.Inputs()
	require.Equal(t, 2, len(inputs))
	return inputs[0].Body, inputs[1].Body
}
