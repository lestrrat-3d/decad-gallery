package main

// CI: isolated-tests

import (
	"context"
	"maps"
	"slices"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestYosemuneExplodedInsertion(t *testing.T) {
	for _, model := range []struct {
		name  string
		build func(context.Context) ([]roofRenderPart, error)
	}{
		{"yosemunet", buildYosemuneT},
		{"yosemunecross", buildYosemuneCross},
		{"yosemunetwist", buildYosemuneTwist},
	} {
		t.Run(model.name, func(t *testing.T) {
			parts, err := model.build(t.Context())
			require.NoError(t, err)
			meshes := make(map[string]*decad.Mesh, len(parts))
			seated := make(map[string]meshgap.Mesh, len(parts))
			for _, part := range parts {
				mesh, err := part.body.Tessellate(t.Context(), units.Millimeters(.01), decad.WithVerification(decad.VerifyAll))
				require.NoError(t, err, "%s", part.id)
				meshes[part.id] = mesh
				seated[part.id], err = meshgap.New(mesh.Vertices(), mesh.Triangles(), mesh.Bound().Base())
				require.NoError(t, err, "%s", part.id)
			}
			views := roofExplosions[model.name]
			for _, view := range slices.Sorted(maps.Keys(views)) {
				t.Run(view, func(t *testing.T) {
					var installed []string
					for _, step := range views[view].steps {
						for _, id := range step.parts {
							require.Contains(t, meshes, id)
							require.NotContains(t, installed, id)
							for _, earlier := range installed {
								require.NoError(t, roofInsertionClear(meshes[id], seated[earlier], step.offset, 0, 1),
									"move %s past %s", id, earlier)
							}
						}
						installed = append(installed, step.parts...)
					}
					if view == "exploded" {
						require.Len(t, installed, len(parts), "overview must include every timber")
					}
				})
			}
		})
	}
}
