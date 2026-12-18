package main

import (
	"context"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/mechanicalnand"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
)

func mechanicalNANDModel() renderkit.Model {
	return renderkit.Model{
		Name: "mechanicalnand", Dir: "models/mechanicalnand",
		Shots: map[string]renderkit.ShotFunc{"readme": readmeShot(renderNAND)},
		Jobs:  []renderkit.Job{{Shot: "readme", Out: "images"}},
	}
}

func renderNAND(ctx context.Context, dir string) error {
	return renderReadmeViews(ctx, dir, []readmeView{
		{"hero", "hero.png", 1600, 900}, {"hero", "index.png", 480, 270},
		{"low", "low.png", 960, 540}, {"front", "front.png", 960, 540},
		{"exploded", "exploded.png", 1600, 900},
		{"bed", "bed.png", 480, 270}, {"guide", "guide.png", 480, 270},
		{"divider", "divider.png", 480, 270}, {"input", "input.png", 480, 270}, {"output", "output.png", 480, 270},
	}, nandView, renderkit.RenderPNG)
}

func nandView(ctx context.Context, shot string) (solidlens.Scene, error) {
	p := mechanicalnand.Params{A: shot == "hero" || shot == "low", B: shot == "low"}
	m, err := mechanicalnand.Build(ctx, decad.New(), p)
	if err != nil {
		return solidlens.Scene{}, err
	}
	frame := solidlens.RGB(.15, .25, .36)
	input := solidlens.RGB(.94, .39, .09)
	parts := []struct {
		name   string
		body   *decad.Body
		color  solidlens.Color
		offset float64
	}{
		{"bed", m.Bed, solidlens.RGB(.57, .68, .75), -37},
		{"guide", m.Left, frame, -9},
		{"", m.Right, frame, -21},
		{"divider", m.Divider, frame, -4},
		{"input", m.A, input, 8},
		{"", m.B, input, 10},
		{"output", m.Output, solidlens.RGB(.01, .61, .51), 31},
	}
	camera := solidlens.Camera{Position: solidlens.Vec{X: 90, Y: -120, Z: 145}, Up: solidlens.Vec{Y: 1}}
	switch shot {
	case "front", "low", "exploded":
		camera.Position = solidlens.Vec{Y: -30, Z: 300}
	}
	var models []solidlens.Model
	for _, part := range parts {
		if shot != "hero" && shot != "front" && shot != "low" && shot != "exploded" && shot != part.name {
			continue
		}
		mesh, err := part.body.Tessellate(ctx, units.Millimeters(.02), decad.WithVerification(decad.VerifyAll))
		if err != nil {
			return solidlens.Scene{}, err
		}
		model := solidlens.Model{Mesh: mesh, Material: solidlens.Matte(part.color),
			Edges: solidlens.Edges{Enabled: true, Color: solidlens.RGB(.07, .12, .16), Width: 1}}
		if shot == "exploded" {
			model.Mesh = rotatedMesh{TriangleSource: mesh, move: moveBy(r3.Vec{X: part.offset})}
		}
		models = append(models, model)
	}
	return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, .06), models), nil
}
