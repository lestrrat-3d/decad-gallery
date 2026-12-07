package bevelgear_test

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// regionSurface returns the triangles of mesh that keep(centroid) accepts, as a surface that carries the mesh's
// displacement bound.
func regionSurface(t *testing.T, mesh *decad.Mesh, keep func(c r3.Vec) bool) *decad.MeshSurface {
	t.Helper()
	vertices := mesh.Vertices()
	var faces [][3]int
	for _, f := range mesh.Triangles() {
		c := vertices[f[0]].Add(vertices[f[1]]).Add(vertices[f[2]]).Scale(1.0 / 3)
		if keep(c) {
			faces = append(faces, f)
		}
	}
	require.NotEmpty(t, faces)
	body, err := decad.NewMeshBody(t.Context(), vertices, faces)
	require.NoError(t, err)
	surface, err := decad.NewMeshBodySurface(t.Context(), body, mesh.Bound())
	require.NoError(t, err)
	return surface
}

// turn returns surface turned by angle (radians) about the axis through the origin along axis.
func turn(t *testing.T, surface *decad.MeshSurface, axis r3.Vec, angle float64) *decad.MeshSurface {
	t.Helper()
	rotation, err := r3.Rotation(axis, units.Radians(angle))
	require.NoError(t, err)
	turned, err := surface.Transformed(t.Context(), rotation)
	require.NoError(t, err)
	return turned
}
