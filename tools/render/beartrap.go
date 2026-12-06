package main

import (
	"context"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/beartrap"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
)

func beartrapModel() renderkit.Model {
	return renderkit.Model{
		Name: "beartrap", Dir: "models/beartrap",
		Presets: map[string]renderkit.Preset{
			"hero":    {Width: 1600, Height: 900, Scene: beartrapScene(false)},
			"index":   {Width: 480, Height: 270, Scene: beartrapScene(false)},
			"jaw-top": {Width: 1600, Height: 900, Scene: beartrapScene(true)},
		},
		Jobs: []renderkit.Job{
			{Shot: "hero", Out: "images/hero.png"},
			{Shot: "index", Out: "images/index.png"},
			{Shot: "jaw-top", Out: "images/jaw-top.png"},
		},
	}
}

func beartrapScene(alternate bool) func(context.Context) (solidlens.Scene, error) {
	return func(ctx context.Context) (solidlens.Scene, error) {
		bodies := beartrap.BuildPair(ctx, decad.New())
		target := solidlens.Vec{Y: 25, Z: 4}
		var models []solidlens.Model
		for i, body := range bodies {
			mesh, err := body.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
			if err != nil {
				return solidlens.Scene{}, err
			}
			var view solidlens.TriangleSource = mesh
			if alternate && i == 1 {
				shift, err := r3.Translation(r3.Vec{X: 150})
				if err != nil {
					return solidlens.Scene{}, err
				}
				view = renderkit.TransformedMesh{TriangleSource: mesh, Transform: shift}
			}
			models = append(models, solidlens.Model{Mesh: view, Material: solidlens.Matte(solidlens.RGB(.25, .46, .75))})
		}
		camera := solidlens.Camera{
			Position: solidlens.Vec{X: target.X + 180, Y: target.Y - 180, Z: target.Z + 220}, Target: target,
			Up: solidlens.Vec{Z: 1}, FOV: 35,
		}
		if alternate {
			camera.Position = solidlens.Vec{X: target.X, Y: target.Y, Z: target.Z + 300}
			camera.Up = solidlens.Vec{Y: 1}

		}
		return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, .09), models), nil
	}
}
