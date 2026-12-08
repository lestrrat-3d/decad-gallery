package main

// CI: isolated-tests

import (
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/lestrrat-3d/solidlens"
	"github.com/stretchr/testify/require"
)

// TestDiscLockPrintShotExports writes the lock's print files: 12 printed parts and the shackle's cradle, each a
// closed mesh standing on the bed, and the shackle in its cradle.
func TestDiscLockPrintShotExports(t *testing.T) {
	dir := t.TempDir()
	err := runCLI(t.Context(), []string{
		"-model", "disclock", "-shot", "print", "-out", dir,
	}, io.Discard)
	require.NoError(t, err)
	files, err := filepath.Glob(filepath.Join(dir, "*.stl"))
	require.NoError(t, err)
	require.Len(t, files, 13)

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
		lowest := math.Inf(1)
		for _, v := range verts {
			lowest = math.Min(lowest, v.Z)
		}
		// The shackle lies in its cradle, 0.6 of cradle floor and a 0.2 gap above the bed.
		bed := 0.0
		if filepath.Base(path) == "shackle.stl" {
			bed = 0.8
		}
		require.InDelta(t, bed, lowest, 0.01, "%s stands on the bed", path)
	}
}
