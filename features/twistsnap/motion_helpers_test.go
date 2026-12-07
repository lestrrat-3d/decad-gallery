package twistsnap_test

import (
	"testing"

	"github.com/lestrrat-3d/decad"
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

// surface is the body's verified mesh as a gap surface whose bound is the mesh's.
func surface(t *testing.T, body *decad.Body) *decad.MeshSurface {
	t.Helper()
	s, err := decad.NewMeshSurface(t.Context(), checkedMesh(t, body))
	require.NoError(t, err)
	return s
}

// poseOf turns about the joint axis by angle degrees, then lifts along it by lift millimetres.
func poseOf(t *testing.T, angle, lift float64) r3.Transform {
	t.Helper()
	turn, err := r3.Rotation(jointAxis, units.Degrees(angle))
	require.NoError(t, err)
	up, err := r3.Translation(jointAxis.Scale(lift))
	require.NoError(t, err)
	at, err := turn.Then(up)
	require.NoError(t, err)
	return at
}

// posed moves s from its own pose by one composed transform, so the bound charges one rounding step.
func posed(t *testing.T, s *decad.MeshSurface, angle, lift float64) *decad.MeshSurface {
	t.Helper()
	moved, err := s.Transformed(t.Context(), poseOf(t, angle, lift))
	require.NoError(t, err)
	return moved
}

func requireGap(t *testing.T, mover, fixed *decad.MeshSurface, minGap float64, pose string) {
	t.Helper()
	clear, err := mover.ProveFartherThan(t.Context(), fixed, units.Millimeters(minGap))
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
