package main

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
)

type roofExplosion struct {
	camera solidlens.Camera
	steps  []roofAssemblyStep
	joints []roofJointGuide
	// These motions are relative to the parent group already placed by steps.
	subassemblyMoves []roofAssemblyStep
}

// The offset pulls the named timbers out of the assembled pose. A step can
// move a subassembly together.
type roofAssemblyStep struct {
	parts  []string
	offset r3.Vec
}

// Both endpoints name mating surfaces on the assembled demonstrator.
type roofJointGuide struct {
	part, seat           string
	seatPoint, partPoint r3.Vec
}

var roofExplosions = map[string]map[string]roofExplosion{
	"yosemunet":     tRoofExplosions(),
	"yosemunecross": crossRoofExplosions(),
	"yosemunetwist": twistExplosions(),
}

func tRoofExplosions() map[string]roofExplosion {
	// The kerf center advances 9 mm in X for every 60 mm inward.
	wedge := roofAssemblyStep{[]string{"wedge"}, r3.Vec{X: -22.5, Y: -150}}
	rafters := []roofJointGuide{
		{"end-rafter", "beam-b", r3.Vec{X: -157, Y: 6, Z: 91.22}, r3.Vec{X: -157.11, Y: 6, Z: 91.44}},
		{"side-rafter", "beam-b", r3.Vec{X: 18, Y: -49, Z: 145.22}, r3.Vec{X: 18, Y: -49.11, Z: 145.44}},
	}
	return map[string]roofExplosion{
		"exploded": {
			camera: roofExplosionCamera(-8400, 4800, 5700),
			steps: []roofAssemblyStep{
				{parts: []string{"beam-b"}},
				{[]string{"beam-a"}, r3.Vec{Y: 340}},
				wedge,
				{[]string{"hip"}, r3.Vec{Z: 320}},
				{[]string{"end-rafter"}, r3.Vec{Z: 585}},
				{[]string{"side-rafter"}, r3.Vec{Z: 720}},
			},
			joints: []roofJointGuide{
				{"beam-a", "beam-b", r3.Vec{X: 22.5, Y: 45, Z: 95.25}, r3.Vec{X: 22.5, Y: 45, Z: 95}},
				{"hip", "beam-b", r3.Vec{X: -13, Y: 8, Z: 152.84}, r3.Vec{X: -13.06, Y: 7.94, Z: 153.09}},
			},
		},
		"exploded-lock": {
			camera: roofExplosionCamera(-5200, -8900, 2400),
			steps:  []roofAssemblyStep{{parts: []string{"beam-a", "beam-b"}}, wedge},
			joints: []roofJointGuide{
				{"wedge", "beam-a", r3.Vec{X: -8.02, Y: -69.75, Z: 79}, r3.Vec{X: -7.47, Y: -69.87, Z: 79}},
			},
		},
		"exploded-rafters": {
			camera: roofExplosionCamera(-5400, -6500, 7900),
			steps: []roofAssemblyStep{
				{parts: []string{"beam-b", "beam-a", "wedge", "hip"}},
				{[]string{"end-rafter"}, r3.Vec{Z: 280}},
				{[]string{"side-rafter"}, r3.Vec{Z: 380}},
			},
			joints: rafters,
		},
	}
}

func crossRoofExplosions() map[string]roofExplosion {
	rafters := []roofJointGuide{
		{"beam-a-side-rafter", "hip", r3.Vec{X: 177, Y: 117, Z: 228.22}, r3.Vec{X: 177, Y: 116.89, Z: 228.44}},
		{"beam-b-side-rafter", "hip", r3.Vec{X: 114, Y: 177, Z: 226.72}, r3.Vec{X: 113.89, Y: 177, Z: 226.94}},
	}
	return map[string]roofExplosion{
		"exploded": {
			camera: roofExplosionCamera(9200, -1900, 7800),
			steps: []roofAssemblyStep{
				{parts: []string{"beam-a"}},
				{[]string{"side-beam"}, r3.Vec{Z: 530}},
				{[]string{"nose"}, r3.Vec{Z: 410}},
				{[]string{"hip"}, r3.Vec{Z: 820}},
				{[]string{"beam-a-side-rafter"}, r3.Vec{Z: 1350}},
				{[]string{"beam-b-side-rafter"}, r3.Vec{Z: 1040}},
			},
			joints: []roofJointGuide{
				{"side-beam", "beam-a", r3.Vec{X: 18.7, Y: 32, Z: 160}, r3.Vec{X: 18.34, Y: 31.91, Z: 160}},
				{"nose", "beam-a", r3.Vec{X: 20, Y: -45, Z: 144}, r3.Vec{X: 20, Y: -45.25, Z: 144}},
				{"hip", "beam-a", r3.Vec{Z: 154.09}, r3.Vec{X: -.063, Y: -.063, Z: 154.34}},
			},
		},
		"exploded-rafters": {
			camera: roofExplosionCamera(-5400, -6300, 9000),
			steps: []roofAssemblyStep{
				{parts: []string{"beam-a", "side-beam", "nose", "hip"}},
				{[]string{"beam-a-side-rafter"}, r3.Vec{Z: 275}},
				{[]string{"beam-b-side-rafter"}, r3.Vec{Z: 390}},
			},
			joints: rafters,
		},
	}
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
	offsets := view.offsets()
	for _, step := range view.steps {
		for _, id := range step.parts {
			move, err := r3.Translation(offsets[id])
			if err != nil {
				return nil, err
			}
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

func (view roofExplosion) guides(scene solidlens.Scene) []solidlens.Line {
	offsets := view.offsets()
	var triangles [][3]r3.Vec
	for _, model := range scene.Models {
		vertices := model.Mesh.Vertices()
		for _, t := range model.Mesh.Triangles() {
			triangles = append(triangles, [3]r3.Vec{vertices[t[0]], vertices[t[1]], vertices[t[2]]})
		}
	}
	var lines []solidlens.Line
	for _, joint := range view.joints {
		from := joint.seatPoint.Add(offsets[joint.seat])
		to := joint.partPoint.Add(offsets[joint.part])
		lines = append(lines, visibleRoofGuide(from, to, r3.Vec(scene.Camera.Position), triangles)...)
	}
	return lines
}

func visibleRoofGuide(from, to, eye r3.Vec, triangles [][3]r3.Vec) []solidlens.Line {
	// SolidLens draws lines over the scene. Break a guide where a timber passes
	// in front so the line cannot appear to enter an unrelated part.
	span := to.Sub(from)
	steps := max(1, int(math.Ceil(span.Len()/3)))
	at := func(i int) r3.Vec { return from.Add(span.Scale(float64(i) / float64(steps))) }
	var lines []solidlens.Line
	first := -1
	for i := range steps + 2 {
		if i <= steps && roofGuidePointVisible(eye, at(i), triangles) {
			if first < 0 {
				first = i
			}
			continue
		}
		if first >= 0 && i-1 > first {
			lines = append(lines, solidlens.Line{
				Points: []solidlens.Vec{at(first), at(i - 1)},
				Color:  solidlens.RGB(.30, .27, .23),
				Width:  2.0,
				Dash:   []float64{7, 6},
			})
		}
		first = -1
	}
	return lines
}

func roofGuidePointVisible(eye, point r3.Vec, triangles [][3]r3.Vec) bool {
	dir := point.Sub(eye)
	// Treat points within 0.5 mm of the visible face as on that face.
	limit := 1 - .5/dir.Len()
	for _, t := range triangles {
		if s, ok := rayTriangle(eye, dir, t[0], t[1], t[2]); ok && s > 0 && s < limit {
			return false
		}
	}
	return true
}

func (view roofExplosion) offsets() map[string]r3.Vec {
	offsets := make(map[string]r3.Vec)
	for _, step := range view.steps {
		for _, part := range step.parts {
			offsets[part] = step.offset
		}
	}
	for _, step := range view.subassemblyMoves {
		for _, part := range step.parts {
			offsets[part] = offsets[part].Add(step.offset)
		}
	}
	return offsets
}
