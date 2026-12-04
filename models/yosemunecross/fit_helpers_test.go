package yosemunecross

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func requireEndBevel(t *testing.T, beam *decad.Body, risesX bool, drop float64) {
	t.Helper()
	normal := r3.Vec{Y: -1 / math.Sqrt(5), Z: 2 / math.Sqrt(5)}
	if risesX {
		normal.X, normal.Y = normal.Y, normal.X
	}
	height := 160 - drop - 60 + 55*math.Sqrt(5)/2
	for _, face := range beam.Faces() {
		plane, ok := face.Surface().(decad.Plane)
		if !ok {
			continue
		}
		got, err := face.NormalAt(plane.Frame.Origin())
		require.NoError(t, err)
		if got.Value.Sub(normal).Len() > 1e-7 {
			continue
		}
		var corners [2]bool
		for _, edge := range face.Edges() {
			for _, v := range []r3.Vec{edge.Start().Position().Value, edge.End().Position().Value} {
				if risesX {
					v.X, v.Y = v.Y, v.X
				}
				if math.Abs(v.Y+180) < 1e-7 && math.Abs(v.Z-height) < 1e-7 {
					corners[0] = corners[0] || math.Abs(v.X+60) < 1e-7
					corners[1] = corners[1] || math.Abs(v.X-60) < 1e-7
				}
			}
		}
		if corners[0] && corners[1] {
			return
		}
	}
	t.Fatal("missing pitched bevel across both corners of the eaves end")
}

func requireLocation(t *testing.T, body *decad.Body, point r3.Vec, want decad.PointLocation) {
	t.Helper()
	got, err := body.LocatePoint(t.Context(), point, units.Millimeters(.005))
	require.NoError(t, err)
	require.Equal(t, want, got, "location of point %v", point)
}

func requireClear(t *testing.T, doc *decad.Document, bodies []*decad.Body, gap float64) {
	t.Helper()
	// Beam A's tessellation certificate is about 2.73 nm. Include the mesh check's 1 nm margin.
	const meshTolerance = 5e-6
	meshes := make([]meshgap.Mesh, len(bodies))
	for i, body := range bodies {
		require.True(t, body.IsSolid(), "body %d", i)
		mesh, err := body.Tessellate(t.Context(), units.Millimeters(.01), decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err, "body %d", i)
		meshes[i], err = meshgap.New(mesh.Vertices(), mesh.Triangles(), mesh.Bound().Base())
		require.NoError(t, err, "body %d", i)
		for j := 0; j < i; j++ {
			clear, err := meshes[i].ExceedsClearance(meshes[j], gap-meshTolerance)
			require.NoError(t, err, "pair %d and %d", i, j)
			require.True(t, clear, "pair %d and %d must clear by at least %.2f mm", i, j, gap)
		}
	}
	report, err := doc.Verify(t.Context())
	require.NoError(t, err)
	require.Zero(t, len(report.Interferences), "interfering body pairs")
}
