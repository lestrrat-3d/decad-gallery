package main

import (
	"context"
	"path/filepath"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
)

func renderSlidingEdge(ctx context.Context, out string) error {
	set, err := cubepuzzle.BuildSlidingEdge(ctx, cubepuzzle.NewDocument())
	if err != nil {
		return err
	}
	carrier, err := cubeMesh(ctx, "sliding edge carrier", set.Carrier, .04)
	if err != nil {
		return err
	}
	cap, err := cubeMesh(ctx, "sliding edge cap", set.Cap, .04)
	if err != nil {
		return err
	}
	tile, err := cubeMesh(ctx, "sliding edge tile", set.Tile, .04)
	if err != nil {
		return err
	}
	carrierColor := solidlens.RGB(.25, .49, .70)
	tileColors := [2]solidlens.Color{cubeTileColor(r3.NewVec(0, 0, -1)), cubeTileColor(r3.NewVec(0, -1, 0))}
	placed := func(mesh *decad.Mesh, pose r3.Transform, color solidlens.Color) solidlens.Model {
		return cubeModel(renderkit.TransformedMesh{TriangleSource: mesh, Transform: pose}, color)
	}
	assembled := []solidlens.Model{
		placed(carrier, set.CarrierPose, carrierColor),
		cubeModel(cap, cubePlastic),
		placed(tile, set.TilePoses[0], tileColors[0]),
		placed(tile, set.TilePoses[1], tileColors[1]),
	}
	capOffset := r3.NewVec(-28, 0, 0)
	pocketOffsets := [2]r3.Vec{r3.NewVec(-8, 15, 15), r3.NewVec(-21, -18, 16)}
	pulledApart := []solidlens.Model{assembled[0], placed(cap, cubeMove(capOffset), cubePlastic)}
	for i, offset := range pocketOffsets {
		pose, err := set.TilePoses[i].Then(cubeMove(capOffset.Add(offset)))
		if err != nil {
			return err
		}
		pulledApart = append(pulledApart, placed(tile, pose, tileColors[i]))
	}
	for _, shot := range []struct {
		file          string
		models        []solidlens.Model
		camera        solidlens.Vec
		width, height int
	}{
		{"sliding-edge.png", assembled, solidlens.Vec{X: 40, Y: -16, Z: 64}, 1600, 900},
		{"sliding-edge-back.png", assembled, solidlens.Vec{X: -40, Y: 16, Z: 64}, 1600, 900},
		{"sliding-edge-exploded.png", pulledApart, solidlens.Vec{X: 18, Y: -39, Z: 76}, 1600, 900},
		{"parts/sliding-edge-carrier.png", []solidlens.Model{cubeModel(carrier, carrierColor)},
			solidlens.Vec{X: 40, Y: 55, Z: 35}, 480, 270},
		{"parts/sliding-edge-cap.png", []solidlens.Model{cubeModel(cap, cubePlastic)},
			solidlens.Vec{X: 50, Y: -35, Z: -70}, 480, 270},
	} {
		camera := solidlens.Camera{Position: shot.camera, Up: solidlens.Vec{Z: 1}, FOV: 32}
		camera = renderkit.FitCamera(camera, shot.models, float64(shot.width)/float64(shot.height), .07)
		if err := renderkit.RenderPNG(ctx, filepath.Join(out, shot.file), renderkit.Scene(camera, shot.models),
			shot.width, shot.height); err != nil {
			return err
		}
	}
	return nil
}
