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
		{"pair", "pair.png", 1600, 900}, {"link", "link.png", 480, 270},
		{"cap", "cap.png", 480, 270}, {"pad", "pad.png", 480, 270}, {"head", "head.png", 480, 270}, {"band", "band.png", 480, 270},
		{"bed", "bed.png", 480, 270}, {"guide", "guide.png", 480, 270},
		{"divider", "divider.png", 480, 270}, {"input", "input.png", 480, 270}, {"output", "output.png", 480, 270},
	}, nandView, renderkit.RenderPNG)
}

func nandView(ctx context.Context, shot string) (solidlens.Scene, error) {
	p := mechanicalnand.Params{A: shot == "hero" || shot == "low", B: shot == "low"}
	pair, err := mechanicalnand.BuildPair(ctx, decad.New(), p, true)
	if err != nil {
		return solidlens.Scene{}, err
	}
	frame := solidlens.RGB(.15, .25, .36)
	input := solidlens.RGB(.94, .39, .09)
	pad := solidlens.RGB(.98, .72, .12)
	type piece struct {
		name   string
		body   *decad.Body
		color  solidlens.Color
		offset float64
	}
	var parts []piece
	for _, m := range []*mechanicalnand.Model{pair.First, pair.Second} {
		parts = append(parts, []piece{
			{"bed", m.Bed, solidlens.RGB(.57, .68, .75), -60},
			{"guide", m.Left, frame, -30}, {"", m.Right, frame, -45},
			{"divider", m.Divider, frame, -24},
			{"input", m.A, input, -10}, {"", m.B, input, -8},
			{"output", m.Output, solidlens.RGB(.01, .61, .51), 13},
			{"cap", m.CapLeft, frame, 40}, {"", m.CapRight, frame, 29},
			{"pad", m.PadA, pad, 52}, {"", m.PadB, pad, 49},
			{"", m.Anchor, pad, 48}, {"head", m.PadOut, pad, 50},
			{"band", m.Band, solidlens.RGB(.8, .1, .23), 60},
		}...)
		if shot != "pair" {
			break
		}
	}
	if shot == "pair" || shot == "link" || shot == "exploded" {
		parts = append(parts, piece{"link", pair.Link, solidlens.RGB(.35, .24, .68), 70})
	}
	camera := solidlens.Camera{Position: solidlens.Vec{X: 90, Y: -120, Z: 145}, Up: solidlens.Vec{Y: 1}}
	switch shot {
	case "front", "low", "exploded", "pair":
		camera.Position = solidlens.Vec{Y: -30, Z: 300}
	}
	var models []solidlens.Model
	for _, part := range parts {
		if shot != "pair" && shot != "hero" && shot != "front" && shot != "low" && shot != "exploded" && shot != part.name {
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
