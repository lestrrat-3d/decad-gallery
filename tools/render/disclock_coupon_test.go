package main

// CI: isolated-tests

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/lestrrat-3d/solidlens"
	"github.com/stretchr/testify/require"
)

func TestDiscLockPrintShotExportsRunner(t *testing.T) {
	dir := t.TempDir()
	err := runCLI(t.Context(), []string{
		"-model", "disclockcoupon", "-shot", "print-radial-0.40", "-out", dir,
	}, io.Discard)
	require.NoError(t, err)
	files, err := filepath.Glob(filepath.Join(dir, "*.stl"))
	require.NoError(t, err)
	require.Len(t, files, 9)

	for _, path := range files {
		file, err := os.Open(path)
		require.NoError(t, err)
		mesh, err := solidlens.ReadSTL(file)
		require.NoError(t, file.Close())
		require.NoError(t, err)
		require.NotEmpty(t, mesh.Triangles(), "%s", path)
		verts := mesh.Vertices()
		uses := map[[2]solidlens.Vec]int{}
		for _, face := range mesh.Triangles() {
			a, b, c := verts[face[0]], verts[face[1]], verts[face[2]]
			require.NotZero(t, b.Sub(a).Cross(c.Sub(a)).Len(), "zero-area STL facet in %s", path)
			uses[[2]solidlens.Vec{a, b}]++
			uses[[2]solidlens.Vec{b, c}]++
			uses[[2]solidlens.Vec{c, a}]++
		}
		for e, n := range uses {
			require.Equal(t, 1, n, "repeated directed STL edge in %s", path)
			require.Equal(t, 1, uses[[2]solidlens.Vec{e[1], e[0]}], "open STL edge in %s", path)
		}
		if filepath.Base(path) == "sidebar.stl" {
			for _, v := range verts {
				require.GreaterOrEqual(t, v.Z, -0.001)
				require.LessOrEqual(t, v.Z, 3.201, "the runner prints on its wide face")
			}
		}
	}
}
