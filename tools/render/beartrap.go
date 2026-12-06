package main

import (
	"context"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/beartrap"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
)

func beartrapModel() renderkit.Model {
	return renderkit.Model{
		Name: "beartrap", Dir: "models/beartrap",
		Presets: map[string]renderkit.Preset{
			"hero":     {Width: 1600, Height: 900, Scene: beartrapScene("jaw", false)},
			"index":    {Width: 480, Height: 270, Scene: beartrapScene("jaw", false)},
			"jaw-top":  {Width: 1600, Height: 900, Scene: beartrapScene("jaw", true)},
			"base":     {Width: 1600, Height: 900, Scene: beartrapScene("base", false)},
			"base-top": {Width: 1600, Height: 900, Scene: beartrapScene("base", true)},
			"cup":      {Width: 1600, Height: 900, Scene: beartrapScene("cup", false)},
			"cup-side": {Width: 1600, Height: 900, Scene: beartrapScene("cup", true)},
		},
		Jobs: []renderkit.Job{
			{Shot: "hero", Out: "images/hero.png"},
			{Shot: "index", Out: "images/index.png"},
			{Shot: "jaw-top", Out: "images/jaw-top.png"},
			{Shot: "base", Out: "images/base.png"},
			{Shot: "base-top", Out: "images/base-top.png"},
			{Shot: "cup", Out: "images/cup.png"},
			{Shot: "cup-side", Out: "images/cup-side.png"},
		},
	}
}

func beartrapScene(part string, alternate bool) func(context.Context) (solidlens.Scene, error) {
	return func(ctx context.Context) (solidlens.Scene, error) {
		doc := decad.New()
		var body *decad.Body
		target := solidlens.Vec{}
		switch part {
		case "jaw":
			body = beartrap.BuildJaw(ctx, doc)
			target.X = 40
			target.Z = 3
		case "base":
			body = beartrap.BuildBase(ctx, doc)
			target.Z = 8
		case "cup":
			body = beartrap.BuildCup(ctx, doc)
			target.Y = 90
		}
		mesh, err := body.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
		if err != nil {
			return solidlens.Scene{}, err
		}
		models := []solidlens.Model{{Mesh: mesh, Material: solidlens.Matte(solidlens.RGB(.25, .46, .75))}}
		camera := solidlens.Camera{
			Position: solidlens.Vec{X: target.X + 180, Y: target.Y - 180, Z: target.Z + 220}, Target: target,
			Up: solidlens.Vec{Z: 1}, FOV: 35,
		}
		if alternate {
			camera.Position = solidlens.Vec{X: target.X, Y: target.Y, Z: target.Z + 300}
			camera.Up = solidlens.Vec{Y: 1}
			if part == "cup" {
				camera.Position = solidlens.Vec{X: target.X, Y: target.Y - 100, Z: target.Z}
				camera.Up = solidlens.Vec{Z: 1}
			}
		}
		return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, .09), models), nil
	}
}
