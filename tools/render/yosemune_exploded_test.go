package main

// CI: isolated-tests

import (
	"context"
	"maps"
	"slices"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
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
			var rendered []roofRenderMesh
			for _, part := range parts {
				mesh, err := part.body.Tessellate(t.Context(), units.Millimeters(.01), decad.WithVerification(decad.VerifyAll))
				require.NoError(t, err, "%s", part.id)
				meshes[part.id] = mesh
				seated[part.id], err = meshgap.New(mesh.Vertices(), mesh.Triangles(), mesh.Bound().Base())
				require.NoError(t, err, "%s", part.id)
				rendered = append(rendered, roofRenderMesh{part.id, solidlens.Model{Mesh: mesh}})
			}
			views := roofExplosions[model.name]
			for _, view := range slices.Sorted(maps.Keys(views)) {
				t.Run(view, func(t *testing.T) {
					layout := views[view]
					var installed []string
					for _, step := range layout.steps {
						for _, id := range step.parts {
							mesh, exists := meshes[id]
							require.True(t, exists, "missing mesh for %q", id)
							require.NotContains(t, installed, id)
							require.NoError(t, checkRoofWithdrawal(model.name, id, step), "%s", id)
							for _, earlier := range installed {
								require.NoError(t, roofInsertionClear(mesh, seated[earlier], step.offset, 0, 1),
									"move %s past %s", id, earlier)
							}
						}
						installed = append(installed, step.parts...)
					}
					for _, step := range layout.subassemblyMoves {
						for _, id := range step.parts {
							require.NoError(t, checkRoofWithdrawal(model.name, id, step), "%s", id)
							for _, group := range layout.steps {
								if !slices.Contains(group.parts, id) {
									continue
								}
								for _, other := range group.parts {
									if !slices.Contains(step.parts, other) {
										require.NoError(t, roofInsertionClear(meshes[id], seated[other], step.offset, 0, 1),
											"move %s relative to %s", id, other)
									}
								}
							}
						}
					}
					if view == "exploded" {
						require.Len(t, installed, len(parts), "overview must include every timber")
					}
					scene, err := roofCornerView(rendered, model.name, view)
					require.NoError(t, err)
					requireRoofGuideSeats(t, layout, scene, seated)
					if model.name == "yosemunetwist" {
						requireVisibleMiddleMortise(t, view, scene, seated["hip"])
					}
				})
			}
		})
	}
}

func TestYosemuneRejectsClearWrongRafterDirection(t *testing.T) {
	parts, err := buildYosemuneT(t.Context())
	require.NoError(t, err)
	meshes := make(map[string]*decad.Mesh, len(parts))
	for _, part := range parts {
		meshes[part.id], err = part.body.Tessellate(t.Context(), units.Millimeters(.01), decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err)
	}
	wrong := roofAssemblyStep{[]string{"end-rafter"}, r3.Vec{X: -240}}
	for _, part := range []string{"beam-b", "beam-a", "wedge", "hip"} {
		seat := meshes[part]
		fixed, err := meshgap.New(seat.Vertices(), seat.Triangles(), seat.Bound().Base())
		require.NoError(t, err)
		require.NoError(t, roofInsertionClear(meshes["end-rafter"], fixed, wrong.offset, 0, 1), "%s", part)
	}
	require.ErrorContains(t, checkRoofWithdrawal("yosemunet", "end-rafter", wrong), "wrong withdrawal direction")

	fixed := meshes["beam-b"]
	beam, err := meshgap.New(fixed.Vertices(), fixed.Triangles(), fixed.Bound().Base())
	require.NoError(t, err)
	require.ErrorContains(t, roofInsertionClear(meshes["beam-a"], beam, r3.Vec{Z: 240}, 0, 1), "could not certify clearance")
}

func TestYosemuneRejectsMisplacedGuideEnds(t *testing.T) {
	parts, err := buildYosemuneT(t.Context())
	require.NoError(t, err)
	meshes := make(map[string]meshgap.Mesh, len(parts))
	for _, part := range parts {
		mesh, err := part.body.Tessellate(t.Context(), units.Millimeters(.01), decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err)
		meshes[part.id], err = meshgap.New(mesh.Vertices(), mesh.Triangles(), mesh.Bound().Base())
		require.NoError(t, err)
	}
	guide := roofExplosions["yosemunet"]["exploded"].joints[0]
	require.NoError(t, checkRoofGuideJoint(guide, meshes))
	// The replacement point is on beam B but outside the stepped socket.
	wrongSeat := guide
	wrongSeat.seatPoint = r3.Vec{X: 210, Y: 20, Z: 160}
	require.ErrorContains(t, checkRoofGuideJoint(wrongSeat, meshes), "do not meet at the joint")
	// This point is on beam A's side wall instead of the sliding tenon.
	wrongPart := guide
	wrongPart.partPoint = r3.Vec{X: -60, Y: 200, Z: 100}
	require.ErrorContains(t, checkRoofGuideJoint(wrongPart, meshes), "do not meet at the joint")
	wrongPart.partPoint.Z += 400
	require.ErrorContains(t, checkRoofGuideJoint(wrongPart, meshes), "off the moving timber")
}
