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

	file, err := os.Open(filepath.Join(dir, "sidebar.stl"))
	require.NoError(t, err)
	defer func() { require.NoError(t, file.Close()) }()
	mesh, err := solidlens.ReadSTL(file)
	require.NoError(t, err)
	require.NotEmpty(t, mesh.Triangles())
	for _, v := range mesh.Vertices() {
		require.GreaterOrEqual(t, v.Z, -0.001)
		require.LessOrEqual(t, v.Z, 3.201, "the runner prints on its wide face")
	}
}
