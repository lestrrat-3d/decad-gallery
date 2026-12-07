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
			"hero":    {Width: 1600, Height: 900, Scene: beartrapScene(false, false, -1)},
			"index":   {Width: 480, Height: 270, Scene: beartrapScene(false, false, -1)},
			"set":     {Width: 1600, Height: 900, Scene: beartrapScene(true, false, -1)},
			"jaw-top": {Width: 1600, Height: 900, Scene: beartrapScene(false, true, -1)},
			"base":    {Width: 480, Height: 270, Scene: beartrapScene(false, false, 0)},
			"jaw":     {Width: 480, Height: 270, Scene: beartrapScene(false, false, 1)},
			"pin":     {Width: 480, Height: 270, Scene: beartrapScene(false, false, 3)},
			"collar":  {Width: 480, Height: 270, Scene: beartrapScene(false, false, 5)},
			"spring":  {Width: 480, Height: 270, Scene: beartrapScene(false, false, 9)},
			"anchor":  {Width: 480, Height: 270, Scene: beartrapScene(false, false, 10)},
			"bolt":    {Width: 480, Height: 270, Scene: beartrapScene(false, false, 11)},
			"nut":     {Width: 480, Height: 270, Scene: beartrapScene(false, false, 12)},
		},
		Jobs: []renderkit.Job{
			{Shot: "hero", Out: "images/hero.png"},
			{Shot: "index", Out: "images/index.png"},
			{Shot: "set", Out: "images/set.png"},
			{Shot: "jaw-top", Out: "images/jaw-top.png"},
			{Shot: "base", Out: "images/base.png"},
			{Shot: "jaw", Out: "images/jaw.png"},
			{Shot: "pin", Out: "images/pin.png"},
			{Shot: "collar", Out: "images/collar.png"},
			{Shot: "spring", Out: "images/spring.png"},
			{Shot: "anchor", Out: "images/anchor.png"},
			{Shot: "bolt", Out: "images/bolt.png"},
			{Shot: "nut", Out: "images/nut.png"},
		},
	}
}

func beartrapScene(set, alternate bool, part int) func(context.Context) (solidlens.Scene, error) {
	return func(ctx context.Context) (solidlens.Scene, error) {
		fixture := beartrap.BuildFixture(ctx, decad.New(), set)
		bodies := []*decad.Body{fixture.Base, fixture.Jaws[0], fixture.Jaws[1], fixture.Pins[0], fixture.Pins[1]}
		bodies = append(bodies, fixture.Collars[:]...)
		bodies = append(bodies, fixture.Spring, fixture.Anchor, fixture.Bolt, fixture.Nut)
		if part >= 0 {
			bodies = bodies[part : part+1]
		}
		target := solidlens.Vec{Z: 32}
		var models []solidlens.Model
		for i, body := range bodies {
			mesh, err := body.Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
			if err != nil {
				return solidlens.Scene{}, err
			}
			var view solidlens.TriangleSource = mesh
			if alternate && i > 0 {
				shifts := []r3.Vec{{}, {Y: -30, Z: 35}, {Y: 30, Z: 70}, {X: -35, Y: -20, Z: 10},
					{X: 35, Y: -20, Z: 10}, {X: -65, Y: -35, Z: 10}, {X: -25, Y: 35, Z: 10},
					{X: 25, Y: 35, Z: 10}, {X: 65, Y: -35, Z: 10}, {X: 40, Y: -50, Z: 20}, {X: 0, Y: 60, Z: 70},
					{X: 0, Y: 80, Z: 70}, {X: 0, Y: 5, Z: 70}}
				shift, err := r3.Translation(shifts[i])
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
			camera.Position = solidlens.Vec{X: 280, Y: -350, Z: 400}
		}
		return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, .09), models), nil
	}
}
