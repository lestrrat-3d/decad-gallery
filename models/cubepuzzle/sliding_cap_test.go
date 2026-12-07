package cubepuzzle_test

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestSlidingEdge(t *testing.T) {
	ctx := t.Context()
	doc := cubepuzzle.NewDocument()
	edge, err := cubepuzzle.BuildSlidingEdge(ctx, doc)
	require.NoError(t, err)
	require.NoError(t, doc.VerifyContainers().Err())
	require.Len(t, doc.Root().Children(), 3)

	// The print bounds and volumes come from the accepted revision 5 STL exports.
	for _, part := range []struct {
		name   string
		body   *decad.Body
		volume float64
		lo, hi r3.Vec
	}{
		{"Edge Carriers", edge.Carrier, 1803.536079146,
			r3.NewVec(-12.373466591, -7.812360078, 0), r3.NewVec(12.372838176, 3.170000229, 18.5)},
		{"Edge Caps", edge.Cap, 2856.306227369,
			r3.NewVec(-9.25, -12.015417117, 0), r3.NewVec(9.25, 12.015226098, 13.562060478)},
		{"Tiles", edge.Tile, 244.757115140, r3.NewVec(-5.77, -5.77, 0), r3.NewVec(5.77, 5.77, 2)},
	} {
		t.Run(part.name, func(t *testing.T) {
			container, err := doc.Root().ChildNamed(part.name)
			require.NoError(t, err)
			bodies := container.Bodies()
			require.Len(t, bodies, 1)
			require.True(t, bodies[0] == part.body, "container holds the wrong body")

			require.True(t, part.body.IsSolid())
			require.Len(t, part.body.Shells(), 1)
			mesh, err := part.body.Tessellate(ctx, units.Millimeters(.04), decad.WithVerification(decad.VerifyAll))
			require.NoError(t, err)
			require.True(t, mesh.BoundaryVerified())
			printMesh, err := decad.NewMeshBody(ctx, mesh.Vertices(), mesh.Triangles())
			require.NoError(t, err)
			volume, err := printMesh.Volume()
			require.NoError(t, err)
			require.InDelta(t, part.volume, volume.Value.Mag(), .001, "print volume")
			bounds := printMesh.Bounds()
			require.Less(t, bounds.Min.Sub(part.lo).Len(), .00001, "min print bounds")
			require.Less(t, bounds.Max.Sub(part.hi).Len(), .00001, "max print bounds")
		})
	}
}
