package main

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/yosemunecross"
	"github.com/lestrrat-3d/decad-gallery/models/yosemunet"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
)

type roofRenderPart struct {
	id     string
	body   *decad.Body
	color  solidlens.Color
	offset r3.Vec
}

func yosemuneTModel() renderkit.Model {
	return roofCornerModel("yosemunet", func(ctx context.Context) ([]roofRenderPart, error) {
		a, err := yosemunet.Build(ctx, decad.New(), yosemunet.DefaultParams())
		if err != nil {
			return nil, err
		}
		return []roofRenderPart{
			{"beam-a", a.BeamA, solidlens.RGB(.72, .44, .28), r3.Vec{Y: 355}},
			{"beam-b", a.BeamB, solidlens.RGB(.56, .32, .20), r3.Vec{}},
			{"wedge", a.Wedge, solidlens.RGB(.59, .40, .24), r3.Vec{X: 75, Y: -245}},
			{"hip", a.Hip, solidlens.RGB(.86, .60, .32), r3.Vec{Z: 275}},
			{"end-rafter", a.EndRafter, solidlens.RGB(.83, .66, .46), r3.Vec{X: -275, Z: 155}},
			{"side-rafter", a.SideRafter, solidlens.RGB(.74, .56, .37), r3.Vec{X: 105, Y: -195, Z: 105}},
		}, nil
	})
}

func yosemuneCrossModel() renderkit.Model {
	return roofCornerModel("yosemunecross", func(ctx context.Context) ([]roofRenderPart, error) {
		a, err := yosemunecross.Build(ctx, decad.New(), yosemunecross.DefaultParams())
		if err != nil {
			return nil, err
		}
		return []roofRenderPart{
			{"beam-a", a.BeamA, solidlens.RGB(.67, .41, .28), r3.Vec{}},
			{"side-beam", a.BeamB, solidlens.RGB(.56, .32, .20), r3.Vec{X: -135, Y: 400, Z: 140}},
			{"nose", a.Nose, solidlens.RGB(.72, .47, .31), r3.Vec{X: 70, Y: -415, Z: 145}},
			{"hip", a.Hip, solidlens.RGB(.86, .60, .32), r3.Vec{Z: 390}},
			{"beam-a-side-rafter", a.Rafters[0], solidlens.RGB(.76, .57, .37), r3.Vec{X: 355, Y: -265, Z: 185}},
			{"beam-b-side-rafter", a.Rafters[1], solidlens.RGB(.76, .55, .35), r3.Vec{X: -285, Y: 200, Z: 385}},
		}, nil
	})
}

func roofCornerModel(name string, build func(context.Context) ([]roofRenderPart, error)) renderkit.Model {
	presets := make(map[string]renderkit.Preset)
	for _, view := range []string{"hero", "side", "top", "exploded"} {
		presets[view] = renderkit.Preset{Width: 1600, Height: 900, Scene: func(ctx context.Context) (solidlens.Scene, error) {
			meshes, err := roofRenderMeshes(ctx, build)
			if err != nil {
				return solidlens.Scene{}, err
			}
			return roofCornerView(meshes, name, view)
		}}
	}
	return renderkit.Model{
		Name: name, Dir: "models/" + name, Presets: presets,
		Shots: map[string]renderkit.ShotFunc{"readme": readmeShot(func(ctx context.Context, outputDir string) error {
			parts, err := roofRenderMeshes(ctx, build)
			if err != nil {
				return err
			}
			views := []readmeView{
				{"hero", "hero.png", 1600, 900}, {"hero", "index.png", 480, 270},
				{"side", "side.png", 1600, 900}, {"top", "top.png", 1600, 900},
				{"exploded", "exploded.png", 1600, 900},
			}
			for _, part := range parts {
				views = append(views, readmeView{part.id, "parts/" + part.id + ".png", 480, 270})
			}
			return renderReadmeViews(ctx, outputDir, views, func(_ context.Context, view string) (solidlens.Scene, error) {
				return roofCornerView(parts, name, view)
			}, renderkit.RenderPNG)
		})},
		Jobs: []renderkit.Job{{Shot: "readme", Out: "images"}},
	}
}

type roofRenderMesh struct {
	id     string
	model  solidlens.Model
	offset r3.Vec
}

func roofRenderMeshes(ctx context.Context, build func(context.Context) ([]roofRenderPart, error)) ([]roofRenderMesh, error) {
	parts, err := build(ctx)
	if err != nil {
		return nil, err
	}
	meshes := make([]roofRenderMesh, 0, len(parts))
	for _, part := range parts {
		mesh, err := part.body.Tessellate(ctx, units.Millimeters(.02), decad.WithVerification(decad.VerifyNone))
		if err != nil {
			return nil, fmt.Errorf("mesh %s: %w", part.id, err)
		}
		meshes = append(meshes, roofRenderMesh{part.id, renderkit.PartModel(mesh, part.color), part.offset})
	}
	return meshes, nil
}

func roofCornerView(parts []roofRenderMesh, name, view string) (solidlens.Scene, error) {
	camera := solidlens.Camera{
		Position: solidlens.Vec{X: -420, Y: -960, Z: 860}, Target: solidlens.Vec{Z: 110},
		Up: solidlens.Vec{Z: 1},
	}
	margin := .075
	switch view {
	case "hero":
		if name == "yosemunecross" {
			camera.Position = solidlens.Vec{X: -900, Y: -380, Z: 700}
		}
		if name == "yosemunetwist" {
			camera.Position = solidlens.Vec{X: -1900, Y: -1470, Z: 1600}
		}
	case "side":
		camera.Position = solidlens.Vec{X: 610, Y: -590, Z: 400}
		if name == "yosemunetwist" {
			camera.Position = solidlens.Vec{X: 1500, Y: 950, Z: 1200}
		}
	case "top":
		camera.Position = solidlens.Vec{Z: 1150}
		camera.Up = solidlens.Vec{Y: 1}
		if name == "yosemunetwist" {
			camera.Position.Z = 2700
		}
	case "exploded":
		camera.Position = solidlens.Vec{X: -550, Y: -940, Z: 585}
		camera.Target.Z = 220
		margin = .045
		if name == "yosemunetwist" {
			camera.Position = solidlens.Vec{X: -600, Y: -980, Z: 8500}
			camera.Up = solidlens.Vec{Y: 1}
			camera.Target.Z = 70
		}
	}
	var models []solidlens.Model
	for _, part := range parts {
		model := part.model
		switch view {
		case "hero", "side", "top":
		case "exploded":
			move, err := r3.Translation(part.offset)
			if err != nil {
				return solidlens.Scene{}, err
			}
			model.Mesh = renderkit.TransformedMesh{TriangleSource: model.Mesh, Transform: move}
		default:
			if view != part.id {
				continue
			}
			if view == "beam-b" {
				camera.Position = solidlens.Vec{X: -285, Y: -1000, Z: 570}
			}
			if view == "hip" {
				camera.Position = solidlens.Vec{X: -475, Y: 495, Z: -335}
			}
			if view == "nose" {
				camera.Position = solidlens.Vec{X: -510, Y: 650, Z: 510}
			}
		}
		models = append(models, model)
	}
	if len(models) == 0 {
		return solidlens.Scene{}, fmt.Errorf("unknown roof corner view %q", view)
	}
	scene := renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, margin), models)
	scene.Background = solidlens.RGB(.96, .94, .89)
	scene.DirectionalLights = []solidlens.DirectionalLight{
		{Direction: solidlens.Vec{X: .35, Y: .6, Z: -1}, Color: solidlens.RGB(1, .98, .91), Intensity: 1.1},
		{Direction: solidlens.Vec{X: -.75, Y: -.25, Z: -.2}, Color: solidlens.RGB(.75, .84, 1), Intensity: .45},
	}
	if view == "hip" {
		scene.DirectionalLights = append(scene.DirectionalLights, solidlens.DirectionalLight{
			Direction: solidlens.Vec{X: .5, Y: -.4, Z: 1}, Color: solidlens.RGB(1, .98, .91), Intensity: .85,
		})
	}
	return scene, nil
}
