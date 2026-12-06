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
			"hero":  {Width: 1600, Height: 900, Scene: beartrapJawScene},
			"index": {Width: 480, Height: 270, Scene: beartrapJawScene},
		},
		Jobs: []renderkit.Job{
			{Shot: "hero", Out: "images/hero.png"},
			{Shot: "index", Out: "images/index.png"},
		},
	}
}

func beartrapJawScene(ctx context.Context) (solidlens.Scene, error) {
	jaw := beartrap.BuildJaw(ctx, decad.New())
	mesh, err := jaw.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
	if err != nil {
		return solidlens.Scene{}, err
	}
	models := []solidlens.Model{{Mesh: mesh, Material: solidlens.Matte(solidlens.RGB(.25, .46, .75))}}
	camera := solidlens.Camera{
		Position: solidlens.Vec{X: 220, Y: -180, Z: 220}, Target: solidlens.Vec{X: 40, Z: 3},
		Up: solidlens.Vec{Z: 1}, FOV: 35,
	}
	return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, .09), models), nil
}
