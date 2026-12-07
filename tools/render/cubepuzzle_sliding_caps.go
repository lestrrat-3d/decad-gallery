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

type slidingTileView struct {
	pose         r3.Transform
	face, offset r3.Vec
}

type slidingCapView struct {
	name                string
	carrier, cap, tile  *decad.Body
	carrierPose         r3.Transform
	tiles               []slidingTileView
	front, back, spread solidlens.Vec
}

func renderSlidingEdge(ctx context.Context, out string) error {
	set, err := cubepuzzle.BuildSlidingEdge(ctx, cubepuzzle.NewDocument())
	if err != nil {
		return err
	}
	return renderSlidingCap(ctx, out, slidingCapView{
		name: "edge", carrier: set.Carrier, cap: set.Cap, tile: set.Tile, carrierPose: set.CarrierPose,
		tiles: []slidingTileView{
			{set.TilePoses[0], r3.NewVec(0, 0, -1), r3.NewVec(-8, 15, 15)},
			{set.TilePoses[1], r3.NewVec(0, -1, 0), r3.NewVec(-21, -18, 16)},
		},
		front: solidlens.Vec{X: 40, Y: -16, Z: 64}, back: solidlens.Vec{X: -40, Y: 16, Z: 64},
		spread: solidlens.Vec{X: 18, Y: -39, Z: 76},
	})
}

func renderSlidingCorner(ctx context.Context, out string) error {
	set, err := cubepuzzle.BuildSlidingCorner(ctx, cubepuzzle.NewDocument())
	if err != nil {
		return err
	}
	return renderSlidingCap(ctx, out, slidingCapView{
		name: "corner", carrier: set.Carrier, cap: set.Cap, tile: set.Tile, carrierPose: set.CarrierPose,
		tiles: []slidingTileView{
			{set.TilePoses[0], r3.NewVec(-1, 0, 0), r3.NewVec(-18, 0, 14)},
			{set.TilePoses[1], r3.NewVec(0, -1, 0), r3.NewVec(3, 18, 16)},
			{set.TilePoses[2], r3.NewVec(0, 0, -1), r3.NewVec(4, -18, 16)},
		},
		front: solidlens.Vec{X: 15, Y: -22, Z: 73}, back: solidlens.Vec{X: -22, Y: 30, Z: 62},
		spread: solidlens.Vec{X: 4, Y: -36, Z: 95},
	})
}

func renderSlidingCap(ctx context.Context, out string, view slidingCapView) error {
	stem := "sliding-" + view.name
	carrier, err := cubeMesh(ctx, stem+" carrier", view.carrier, .04)
	if err != nil {
		return err
	}
	cap, err := cubeMesh(ctx, stem+" cap", view.cap, .04)
	if err != nil {
		return err
	}
	tile, err := cubeMesh(ctx, stem+" tile", view.tile, .04)
	if err != nil {
		return err
	}
	carrierColor := solidlens.RGB(.25, .49, .70)
	placed := func(mesh *decad.Mesh, pose r3.Transform, color solidlens.Color) solidlens.Model {
		return cubeModel(renderkit.TransformedMesh{TriangleSource: mesh, Transform: pose}, color)
	}
	assembled := []solidlens.Model{
		placed(carrier, view.carrierPose, carrierColor),
		cubeModel(cap, cubePlastic),
	}
	capOffset := r3.NewVec(-28, 0, 0)
	pulledApart := []solidlens.Model{assembled[0], placed(cap, cubeMove(capOffset), cubePlastic)}
	for _, v := range view.tiles {
		color := cubeTileColor(v.face)
		assembled = append(assembled, placed(tile, v.pose, color))
		pose, err := v.pose.Then(cubeMove(capOffset.Add(v.offset)))
		if err != nil {
			return err
		}
		pulledApart = append(pulledApart, placed(tile, pose, color))
	}
	for _, shot := range []struct {
		file          string
		models        []solidlens.Model
		camera        solidlens.Vec
		width, height int
	}{
		{stem + ".png", assembled, view.front, 1600, 900},
		{stem + "-back.png", assembled, view.back, 1600, 900},
		{stem + "-exploded.png", pulledApart, view.spread, 1600, 900},
		{"parts/" + stem + "-carrier.png", []solidlens.Model{cubeModel(carrier, carrierColor)},
			solidlens.Vec{X: 40, Y: 55, Z: 35}, 480, 270},
		{"parts/" + stem + "-cap.png", []solidlens.Model{cubeModel(cap, cubePlastic)},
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
