package main

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/features/hsw"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
)

// The default HSW demo: a 100 x 90 mm plate in the XY plane, 3 mm below z = 0, its knobs standing along +Z, and
// the wall patch from z = 0 to 8 around them.
var hswCameras = map[string]solidlens.Camera{
	"hero":     {Position: solidlens.Vec{X: 110, Y: -190, Z: 190}, Up: solidlens.Vec{Y: 1}, FOV: 30},
	"top":      {Position: solidlens.Vec{Z: 300}, Up: solidlens.Vec{Y: 1}, FOV: 30},
	"side":     {Position: solidlens.Vec{X: 300, Z: 4}, Up: solidlens.Vec{Y: 1}, FOV: 20},
	"knob":     {Position: solidlens.Vec{X: 30, Y: -45, Z: 45}, Target: solidlens.Vec{Z: 4}, Up: solidlens.Vec{Z: 1}, FOV: 30},
	"seated":   {Position: solidlens.Vec{X: 110, Y: -190, Z: 190}, Up: solidlens.Vec{Y: 1}, FOV: 30},
	"exploded": {Position: solidlens.Vec{X: 320, Y: -70, Z: 75}, Up: solidlens.Vec{Y: 1}, FOV: 30},
}

// hswExamples are the constrained and thinned layouts the README shows, each seen from the front.
var hswExamples = map[string]hsw.Params{
	"single-row":    {Outline: hsw.Rect(190, 24)},
	"row-gap":       {Outline: hsw.Rect(190, 24), Gap: 1},
	"single-column": {Outline: hsw.Rect(26, 120)},
	"l-shape": {Outline: []hsw.Point{{U: 0, V: 0}, {U: 130, V: 0}, {U: 130, V: 26}, {U: 30, V: 26}, {U: 30, V: 110},
		{U: 0, V: 110}}},
	"one-knob": {Outline: hsw.Rect(28, 26)},
	"area-gap": {Outline: hsw.Rect(130, 100), Gap: 1},
	"dropped":  {Outline: hsw.Rect(100, 90), DropRows: []int{1}},
}

// hswExplode is how far the wall moves off the knobs in the exploded view, in mm.
const hswExplode = 40.0

// hswTolerance is the mesh tolerance of the HSW views. Decad holds a knob as a mesh within 0.04 mm, so a finer one is
// refused.
const hswTolerance = 0.05

func hswViewScene(name string) func(context.Context) (solidlens.Scene, error) {
	return func(ctx context.Context) (solidlens.Scene, error) { return hswView(ctx, name) }
}

// hswView builds one view of the default HSW demo. The part with the knobs is orange and the wall grey.
func hswView(ctx context.Context, name string) (solidlens.Scene, error) {
	params, example := hswExamples[name]
	camera, ok := hswCameras[name]
	if example {
		camera, ok = hswCameras["top"], true
	} else {
		params = hsw.DefaultParams()
	}
	if !ok {
		return solidlens.Scene{}, fmt.Errorf("unknown hsw view %q", name)
	}
	doc := decad.New()
	var bodies []*decad.Body
	if name == "knob" {
		f, err := r3.NewFrame(r3.Vec{}, r3.Vec{X: 1}, r3.Vec{Y: 1})
		if err != nil {
			return solidlens.Scene{}, fmt.Errorf("hsw %s view: %w", name, err)
		}
		p := hsw.DefaultParams()
		p.Count = 1
		knobs, err := hsw.Place(ctx, doc, p, f)
		if err != nil {
			return solidlens.Scene{}, fmt.Errorf("build hsw knob: %w", err)
		}
		// Bring the knob to the origin.
		move, err := r3.Translation(r3.Vec{X: -knobs.Centres[0].U, Y: -knobs.Centres[0].V})
		if err != nil {
			return solidlens.Scene{}, fmt.Errorf("hsw %s view: %w", name, err)
		}
		body, err := decad.Transform(knobs.Bodies[0], move).Do(ctx)
		if err != nil {
			return solidlens.Scene{}, fmt.Errorf("hsw %s view: move knob: %w", name, err)
		}
		bodies = []*decad.Body{body}
	} else {
		demo, err := hsw.BuildDemo(ctx, doc, params, hsw.DefaultThickness)
		if err != nil {
			return solidlens.Scene{}, fmt.Errorf("build hsw demo: %w", err)
		}
		bodies = []*decad.Body{demo.Plate}
		switch name {
		case "seated":
			bodies = append(bodies, demo.Wall)
		case "exploded":
			move, err := r3.Translation(r3.Vec{Z: hswExplode})
			if err != nil {
				return solidlens.Scene{}, fmt.Errorf("hsw %s view: %w", name, err)
			}
			wall, err := decad.Transform(demo.Wall, move).Do(ctx)
			if err != nil {
				return solidlens.Scene{}, fmt.Errorf("hsw %s view: move wall: %w", name, err)
			}
			bodies = append(bodies, wall)
		}
	}
	colours := []solidlens.Color{solidlens.RGB(.86, .52, .22), solidlens.RGB(.45, .5, .56)}
	var models []solidlens.Model
	for i, body := range bodies {
		mesh, err := body.Tessellate(ctx, units.Millimeters(hswTolerance), decad.WithVerification(decad.VerifyNone))
		if err != nil {
			return solidlens.Scene{}, fmt.Errorf("mesh hsw %s view: %w", name, err)
		}
		models = append(models, solidlens.Model{Mesh: mesh, Material: solidlens.Matte(colours[i]),
			Edges: solidlens.Edges{Enabled: true, Color: solidlens.RGB(.04, .06, .08), Width: 1.2}})
	}
	margin := .06
	return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, margin), models), nil
}

// renderHSWReadme writes the index image and every README view.
func renderHSWReadme(ctx context.Context, outputDir string) error {
	return renderReadmeViews(ctx, outputDir, []readmeView{
		{"hero", "hero.png", 1600, 900}, {"hero", "index.png", 480, 270},
		{"top", "top.png", 1600, 900}, {"side", "side.png", 1600, 900}, {"knob", "knob.png", 1600, 900},
		{"seated", "seated.png", 1600, 900}, {"exploded", "exploded.png", 1600, 900},
		{"single-row", "examples/single-row.png", 800, 450}, {"row-gap", "examples/row-gap.png", 800, 450},
		{"single-column", "examples/single-column.png", 800, 450}, {"l-shape", "examples/l-shape.png", 800, 450},
		{"one-knob", "examples/one-knob.png", 800, 450}, {"area-gap", "examples/area-gap.png", 800, 450},
		{"dropped", "examples/dropped.png", 800, 450},
	}, hswView, renderkit.RenderPNG)
}
