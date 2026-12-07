package main

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/features/twistsnap"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
)

var twistSnapViews = map[string]solidlens.Vec{
	"hero":     {X: -62, Y: -42, Z: 38},
	"entry":    {X: -50, Y: -58, Z: 56},
	"rear":     {X: 48, Y: 64, Z: 30},
	"exploded": {X: -64, Y: -70, Z: 35},
	"receiver": {X: -50, Y: -48, Z: 72},
	"rotor":    {X: -52, Y: -44, Z: -55},
}

func twistSnapModel() renderkit.Model {
	presets := make(map[string]renderkit.Preset, len(twistSnapViews))
	for name := range twistSnapViews {
		width, height := 1600, 900
		if name == "receiver" || name == "rotor" {
			width, height = 480, 270
		}
		presets[name] = renderkit.Preset{Width: width, Height: height, Scene: func(ctx context.Context) (solidlens.Scene, error) {
			scene, err := buildTwistSnapScene(ctx)
			if err != nil {
				return solidlens.Scene{}, err
			}
			return scene(ctx, name)
		}}
	}
	return renderkit.Model{
		Name:    "twistsnap",
		Dir:     "features/twistsnap",
		Presets: presets,
		Shots:   map[string]renderkit.ShotFunc{"readme": readmeShot(renderTwistSnapReadme)},
		Jobs:    []renderkit.Job{{Shot: "readme", Out: "images"}},
	}
}

func renderTwistSnapReadme(ctx context.Context, outputDir string) error {
	scene, err := buildTwistSnapScene(ctx)
	if err != nil {
		return err
	}
	return renderReadmeViews(ctx, outputDir, []readmeView{
		{"hero", "hero.png", 1600, 900}, {"hero", "index.png", 480, 270},
		{"entry", "entry.png", 1600, 900}, {"rear", "rear.png", 1600, 900},
		{"exploded", "exploded.png", 1600, 900},
		{"receiver", "parts/receiver.png", 480, 270}, {"rotor", "parts/rotor.png", 480, 270},
	}, scene, renderkit.RenderPNG)
}

func buildTwistSnapScene(ctx context.Context) (func(context.Context, string) (solidlens.Scene, error), error) {
	demo, err := twistsnap.BuildDemo(ctx, decad.New(), twistsnap.DefaultParams())
	if err != nil {
		return nil, fmt.Errorf("build twist-snap demo: %w", err)
	}
	receiverMesh, err := demo.Receiver.Tessellate(ctx, units.Millimeters(0.02), decad.WithVerification(decad.VerifyNone))
	if err != nil {
		return nil, fmt.Errorf("mesh twist-snap receiver: %w", err)
	}
	rotorMesh, err := demo.Rotor.Tessellate(ctx, units.Millimeters(0.02), decad.WithVerification(decad.VerifyNone))
	if err != nil {
		return nil, fmt.Errorf("mesh twist-snap rotor: %w", err)
	}
	entry, err := r3.RotationAround(demo.Frame.Origin(), demo.Frame.N(), units.Degrees(-twistsnap.LockAngle))
	if err != nil {
		return nil, err
	}
	return func(_ context.Context, view string) (solidlens.Scene, error) {
		position, ok := twistSnapViews[view]
		if !ok {
			return solidlens.Scene{}, fmt.Errorf("unknown twist-snap view %q", view)
		}
		receiver := renderkit.PartModel(receiverMesh, solidlens.RGB(.27, .49, .69))
		rotor := renderkit.PartModel(rotorMesh, solidlens.RGB(.93, .48, .16))
		margin := 0.09
		models := []solidlens.Model{receiver, rotor}
		switch view {
		case "entry":
			models[1].Mesh = renderkit.TransformedMesh{TriangleSource: rotorMesh, Transform: entry}
		case "exploded":
			drop, err := r3.Translation(demo.Frame.N().Scale(-16))
			if err != nil {
				return solidlens.Scene{}, err
			}
			lift, err := r3.Translation(demo.Frame.N().Scale(16))
			if err != nil {
				return solidlens.Scene{}, err
			}
			out, err := entry.Then(lift)
			if err != nil {
				return solidlens.Scene{}, err
			}
			models[0].Mesh = renderkit.TransformedMesh{TriangleSource: receiverMesh, Transform: drop}
			models[1].Mesh = renderkit.TransformedMesh{TriangleSource: rotorMesh, Transform: out}
			margin = 0.04
		case "receiver":
			models = models[:1]
		case "rotor":
			models = models[1:]
		}
		camera := solidlens.Camera{Position: position, Up: solidlens.Vec{Z: 1}, FOV: 30}
		return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, margin), models), nil
	}, nil
}
