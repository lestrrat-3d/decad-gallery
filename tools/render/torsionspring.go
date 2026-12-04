package main

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/torsionspring"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
)

var torsionSpringCameras = map[string]solidlens.Camera{
	"hero": {Position: solidlens.Vec{X: 83, Y: -10, Z: 31}, Target: solidlens.Vec{Z: 3}, Up: solidlens.Vec{Z: 1}, FOV: 35},
	"side": {Position: solidlens.Vec{X: -90, Y: 10, Z: 3}, Target: solidlens.Vec{Z: 3}, Up: solidlens.Vec{Z: 1}, FOV: 35},
	"top":  {Position: solidlens.Vec{Z: 100}, Target: solidlens.Vec{Z: 3}, Up: solidlens.Vec{X: 1}, FOV: 35},
}

func torsionSpringScene(name string) func(context.Context) (solidlens.Scene, error) {
	return func(ctx context.Context) (solidlens.Scene, error) {
		model, err := torsionSpringRenderModel(ctx)
		if err != nil {
			return solidlens.Scene{}, err
		}
		return torsionSpringView(name, model), nil
	}
}

func torsionSpringRenderModel(ctx context.Context) (solidlens.Model, error) {
	m, err := torsionspring.Build(ctx, decad.New(), torsionspring.DefaultParams())
	if err != nil {
		return solidlens.Model{}, fmt.Errorf("build torsion spring: %w", err)
	}
	mesh, err := m.Body.Tessellate(ctx, units.Millimeters(.02), decad.WithVerification(decad.VerifyAll))
	if err != nil {
		return solidlens.Model{}, fmt.Errorf("mesh torsion spring: %w", err)
	}
	return solidlens.Model{Mesh: mesh, Material: solidlens.Matte(solidlens.RGB(.68, .72, .76))}, nil
}

func torsionSpringView(name string, model solidlens.Model) solidlens.Scene {
	models := []solidlens.Model{model}
	camera := renderkit.FitCamera(torsionSpringCameras[name], models, 16.0/9, .09)
	return renderkit.Scene(camera, models)
}

func renderTorsionSpringReadme(ctx context.Context, outputDir string) error {
	model, err := torsionSpringRenderModel(ctx)
	if err != nil {
		return err
	}
	return renderReadmeViews(ctx, outputDir, []readmeView{
		{"hero", "hero.png", 1600, 900}, {"hero", "index.png", 480, 270},
		{"side", "side.png", 1600, 900}, {"top", "top.png", 1600, 900},
	}, func(_ context.Context, name string) (solidlens.Scene, error) {
		return torsionSpringView(name, model), nil
	}, renderkit.RenderPNG)
}
