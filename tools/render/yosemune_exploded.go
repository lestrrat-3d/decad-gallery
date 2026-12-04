package main

import (
	"fmt"

	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
)

type roofExplosion struct {
	camera solidlens.Camera
	steps  []roofAssemblyStep
}

// The offset pulls the named timbers out of the assembled pose. A step can
// move a subassembly together. The guide starts at the joint in the seated pose.
type roofAssemblyStep struct {
	parts  []string
	offset r3.Vec
	joint  r3.Vec
}

var roofExplosions = map[string]map[string]roofExplosion{
	"yosemunet": {
		"exploded": {
			camera: roofExplosionCamera(-4700, -6200, 3450),
			steps: []roofAssemblyStep{
				{parts: []string{"beam-b"}},
				{[]string{"beam-a"}, r3.Vec{Y: 340}, r3.Vec{X: 22.5, Y: -60, Z: 80}},
				// The kerf center advances 9 mm in X for every 60 mm inward.
				{[]string{"wedge"}, r3.Vec{X: -22.5, Y: -150}, r3.Vec{Y: -40, Z: 80}},
				{[]string{"hip"}, r3.Vec{Z: 285}, r3.Vec{Z: 160}},
				{[]string{"end-rafter"}, r3.Vec{Z: 430}, r3.Vec{X: -120, Z: 177}},
				{[]string{"side-rafter"}, r3.Vec{Z: 685}, r3.Vec{X: 26, Y: -60, Z: 158}},
			},
		},
	},
	"yosemunecross": {
		"exploded": {
			camera: roofExplosionCamera(5600, -7800, 4700),
			steps: []roofAssemblyStep{
				{parts: []string{"beam-a"}},
				{[]string{"side-beam"}, r3.Vec{Z: 365}, r3.Vec{Y: 58, Z: 110}},
				{[]string{"nose"}, r3.Vec{Z: 245}, r3.Vec{Y: -58, Z: 110}},
				{[]string{"hip"}, r3.Vec{Z: 610}, r3.Vec{Z: 155}},
				{[]string{"beam-a-side-rafter"}, r3.Vec{Z: 1240}, r3.Vec{X: 175, Y: 105, Z: 233}},
				{[]string{"beam-b-side-rafter"}, r3.Vec{Z: 900}, r3.Vec{X: 95, Y: 165, Z: 227}},
			},
		},
		"exploded-rafters": {
			camera: roofExplosionCamera(-5400, -6300, 9000),
			steps: []roofAssemblyStep{
				{parts: []string{"beam-a", "side-beam", "nose", "hip"}},
				{[]string{"beam-a-side-rafter"}, r3.Vec{Z: 275}, r3.Vec{X: 175, Y: 105, Z: 233}},
				{[]string{"beam-b-side-rafter"}, r3.Vec{Z: 340}, r3.Vec{X: 95, Y: 165, Z: 227}},
			},
		},
	},
	"yosemunetwist": twistExplosions(),
}

func roofExplosionCamera(x, y, z float64) solidlens.Camera {
	return solidlens.Camera{Position: solidlens.Vec{X: x, Y: y, Z: z}, Up: solidlens.Vec{Z: 1}}
}

func (view roofExplosion) models(parts []roofRenderMesh) ([]solidlens.Model, error) {
	byID := make(map[string]solidlens.Model, len(parts))
	for _, part := range parts {
		byID[part.id] = part.model
	}
	var models []solidlens.Model
	for _, step := range view.steps {
		move, err := r3.Translation(step.offset)
		if err != nil {
			return nil, err
		}
		for _, id := range step.parts {
			model, ok := byID[id]
			if !ok {
				return nil, fmt.Errorf("exploded roof part %q missing or repeated", id)
			}
			delete(byID, id)
			model.Mesh = renderkit.TransformedMesh{TriangleSource: model.Mesh, Transform: move}
			models = append(models, model)
		}
	}
	return models, nil
}

func (view roofExplosion) guides() []solidlens.Line {
	var lines []solidlens.Line
	for _, step := range view.steps {
		if step.offset == (r3.Vec{}) {
			continue
		}
		lines = append(lines, solidlens.Line{
			Points: []solidlens.Vec{solidlens.Vec(step.joint), solidlens.Vec(step.joint.Add(step.offset))},
			Color:  solidlens.RGB(.36, .33, .29),
			Width:  1.65,
			Dash:   []float64{7, 6},
		})
	}
	return lines
}
