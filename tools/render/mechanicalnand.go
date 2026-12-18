package main

import (
	"context"
	"fmt"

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

type nandPart struct {
	name   string
	model  solidlens.Model
	centre r3.Vec
	offset r3.Vec
}

func nandParts(ctx context.Context, paired, low bool) ([]nandPart, error) {
	doc := decad.New()
	var gates []*mechanicalnand.Model
	var link *decad.Body
	if paired {
		p, err := mechanicalnand.BuildPair(ctx, doc, mechanicalnand.Params{A: true, B: low}, true)
		if err != nil {
			return nil, err
		}
		gates = []*mechanicalnand.Model{p.First, p.Second}
		link = p.Link
	} else {
		m, err := mechanicalnand.Build(ctx, doc, mechanicalnand.Params{})
		if err != nil {
			return nil, err
		}
		gates = []*mechanicalnand.Model{m}
	}
	type layout struct {
		name string
		x, y float64
	}
	positions := map[*decad.Body]layout{link: {"link", 225, -45}}
	for i, g := range gates {
		y := 40. - float64(i)*80
		positions[g.Bed] = layout{"bed", 0, y}
		positions[g.Lid] = layout{"lid", 225, 10}
		positions[g.A] = layout{"input", 63, y}
		positions[g.B] = layout{"input", 81, y}
		positions[g.Output] = layout{"output", 38, y}
		if paired && i == 0 {
			positions[g.Output] = layout{"drive", 38, y}
		}
		if paired && i == 1 {
			positions[g.B] = layout{"driven", 81, y}
		}
		positions[g.KeyA] = layout{"key", 98, y}
		positions[g.KeyB] = layout{"key", 110, y}
		positions[g.KeyOut] = layout{"wide", 125, y}
		positions[g.Band] = layout{"band", 141, y}
	}
	colors := map[string]solidlens.Color{
		"Plates": solidlens.RGB(.25, .38, .52), "Inputs": solidlens.RGB(.94, .39, .09),
		"Outputs": solidlens.RGB(.01, .61, .51), "Returns": solidlens.RGB(.86, .08, .15),
		"Keys": solidlens.RGB(.98, .71, .11), "Couplings": solidlens.RGB(.36, .23, .69),
		"Bolts": solidlens.RGB(.35, .41, .45), "Nuts": solidlens.RGB(.4, .46, .51),
	}
	var parts []nandPart
	for _, group := range doc.Root().Children() {
		for i, b := range group.Bodies() {
			bounds, err := b.Bounds()
			if err != nil {
				return nil, err
			}
			loc := positions[b]
			if group.Name() == "Bolts" || group.Name() == "Nuts" {
				loc = layout{"nut", 175, 65 - float64(i)*18}
				if group.Name() == "Bolts" {
					loc.name = "long"
					if bounds.Max.Z-bounds.Min.Z < 15 {
						loc.name = "short"
					}
					loc.x = 158
				}
			}
			if loc.name == "" {
				return nil, fmt.Errorf("missing NAND part in %s", group.Name())
			}
			mesh, err := b.Tessellate(ctx, units.Millimeters(.02), decad.WithVerification(decad.VerifyAll))
			if err != nil {
				return nil, fmt.Errorf("mesh %s: %w", loc.name, err)
			}
			centre := bounds.Min.Add(bounds.Max).Scale(.5)
			model := solidlens.Model{Mesh: mesh, Material: solidlens.Matte(colors[group.Name()]),
				Edges: solidlens.Edges{Enabled: true, Color: solidlens.RGB(.06, .09, .14), Width: 1}}
			parts = append(parts, nandPart{name: loc.name, model: model, centre: centre, offset: r3.Vec{X: loc.x, Y: loc.y}.Sub(centre)})
		}
	}
	return parts, nil
}

func renderNAND(ctx context.Context, dir string) error {
	high, err := nandParts(ctx, true, false)
	if err != nil {
		return err
	}
	low, err := nandParts(ctx, true, true)
	if err != nil {
		return err
	}
	single, err := nandParts(ctx, false, false)
	if err != nil {
		return err
	}
	views := []readmeView{
		{"hero", "hero.png", 1600, 900}, {"hero", "index.png", 480, 270},
		{"low", "low.png", 960, 540}, {"front", "front.png", 960, 540},
		{"exploded", "exploded.png", 1600, 900}, {"pair", "pair.png", 1600, 900}, {"single", "single.png", 480, 270},
	}
	for _, name := range []string{"bed", "lid", "input", "output", "drive", "driven", "key", "wide", "link", "band", "long", "short", "nut"} {
		views = append(views, readmeView{name, name + ".png", 480, 270})
	}
	return renderReadmeViews(ctx, dir, views, func(_ context.Context, shot string) (solidlens.Scene, error) {
		chosen := high
		camera := solidlens.Camera{Position: solidlens.Vec{X: 190, Y: -260, Z: 340}, Up: solidlens.Vec{Y: 1}}
		switch shot {
		case "low":
			chosen = low
			camera.Position = solidlens.Vec{Z: 700}
		case "front":
			camera.Position = solidlens.Vec{Z: 700}
		case "pair":
			camera.Position = solidlens.Vec{X: -240, Y: -180, Z: 155}
		case "exploded":
			camera.Position = solidlens.Vec{Y: -400, Z: 1250}
		case "single", "output":
			chosen = single
		}
		var models []solidlens.Model
		for _, part := range chosen {
			model := part.model
			switch shot {
			case "front", "low":
				if part.name == "lid" || part.name == "long" {
					continue
				}
			case "hero", "pair":
			case "exploded":
				model.Mesh = rotatedMesh{TriangleSource: model.Mesh, move: moveBy(part.offset)}
			default:
				if shot == "single" {
					shot = "lid"
				}
				if part.name != shot || len(models) > 0 {
					continue
				}
				model.Mesh = rotatedMesh{TriangleSource: model.Mesh, move: moveBy(part.centre.Scale(-1))}
			}
			models = append(models, model)
		}
		if len(models) == 0 {
			return solidlens.Scene{}, fmt.Errorf("no model for %s", shot)
		}
		return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, .06), models), nil
	}, renderkit.RenderPNG)
}
