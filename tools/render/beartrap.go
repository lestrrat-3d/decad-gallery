package main

import (
	"context"
	"slices"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/beartrap"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
)

// beartrapView picks a pose, a camera and which bodies a bear trap image shows.
type beartrapView struct {
	sprung   bool
	exploded bool
	camera   solidlens.Vec // camera offset from the target
	target   solidlens.Vec // the point the camera looks at; zero means the trap's middle
	parts    []int         // indexes into beartrapBodies, or nil for the whole trap
}

// The indexes of beartrapBodies' parts that the part images show.
const (
	btBase, btJaw, btLoop, btSpring, btHub, btJawPin, btLoopPin = 0, 1, 3, 5, 7, 8, 10
	btLever, btDisc, btDog, btArm, btBolts, btNuts              = 11, 12, 13, 14, 15, 20
)

func beartrapModel() renderkit.Model {
	wide := func(v beartrapView) renderkit.Preset {
		return renderkit.Preset{Width: 1600, Height: 900, Scene: beartrapScene(v)}
	}
	small := func(v beartrapView) renderkit.Preset {
		return renderkit.Preset{Width: 480, Height: 270, Scene: beartrapScene(v)}
	}
	front := solidlens.Vec{X: 180, Y: -180, Z: 220}
	side := solidlens.Vec{X: 260, Y: -60, Z: 90}
	return renderkit.Model{
		Name: "beartrap", Dir: "models/beartrap",
		Presets: map[string]renderkit.Preset{
			"hero":     wide(beartrapView{camera: front}),
			"index":    small(beartrapView{camera: front}),
			"sprung":   wide(beartrapView{sprung: true, camera: front}),
			"hinge":    wide(beartrapView{camera: solidlens.Vec{X: 300, Y: 170, Z: 110}}),
			"side":     wide(beartrapView{camera: solidlens.Vec{Y: -320, Z: 60}}),
			"exploded": wide(beartrapView{exploded: true, camera: solidlens.Vec{X: 260, Y: -330, Z: 330}}),
			"base":     small(beartrapView{camera: front, parts: []int{btBase}}),
			"jaw":      small(beartrapView{camera: front, parts: []int{btJaw}}),
			"loop":     small(beartrapView{camera: front, parts: []int{btLoop}}),
			"spring":   small(beartrapView{camera: solidlens.Vec{X: 120, Y: 200, Z: 120}, parts: []int{btSpring}}),
			"hub":      small(beartrapView{camera: front, parts: []int{btHub}}),
			"jaw-pin":  small(beartrapView{camera: front, parts: []int{btJawPin}}),
			"loop-pin": small(beartrapView{camera: front, parts: []int{btLoopPin}}),
			"lever":    small(beartrapView{camera: side, parts: []int{btLever}}),
			"disc":     small(beartrapView{camera: front, parts: []int{btDisc}}),
			"dog":      small(beartrapView{camera: side, parts: []int{btDog}}),
			"arm":      small(beartrapView{camera: side, parts: []int{btArm}}),
			"bolts":    small(beartrapView{camera: front, parts: []int{btBolts, btBolts + 1, btBolts + 2, btBolts + 3, btBolts + 4}}),
			"nuts":     small(beartrapView{camera: front, parts: []int{btNuts, btNuts + 1, btNuts + 2, btNuts + 3, btNuts + 4}}),
			"trigger":  wide(beartrapView{camera: solidlens.Vec{X: 160, Y: 120, Z: 90}, target: solidlens.Vec{Y: 50, Z: 30}}),
		},
		Jobs: []renderkit.Job{
			{Shot: "hero", Out: "images/hero.png"},
			{Shot: "index", Out: "images/index.png"},
			{Shot: "sprung", Out: "images/sprung.png"},
			{Shot: "hinge", Out: "images/hinge.png"},
			{Shot: "side", Out: "images/side.png"},
			{Shot: "exploded", Out: "images/exploded.png"},
			{Shot: "base", Out: "images/base.png"},
			{Shot: "jaw", Out: "images/jaw.png"},
			{Shot: "loop", Out: "images/loop.png"},
			{Shot: "spring", Out: "images/spring.png"},
			{Shot: "hub", Out: "images/hub.png"},
			{Shot: "jaw-pin", Out: "images/jaw-pin.png"},
			{Shot: "loop-pin", Out: "images/loop-pin.png"},
			{Shot: "lever", Out: "images/lever.png"},
			{Shot: "disc", Out: "images/disc.png"},
			{Shot: "dog", Out: "images/dog.png"},
			{Shot: "arm", Out: "images/arm.png"},
			{Shot: "bolts", Out: "images/bolts.png"},
			{Shot: "nuts", Out: "images/nuts.png"},
			{Shot: "trigger", Out: "images/trigger.png"},
		},
	}
}

// beartrapBodies lists the trap's bodies in a fixed order, each with its colour and its offset in the exploded view.
func beartrapBodies(t *beartrap.Trap) ([]*decad.Body, []solidlens.Color, []r3.Vec) {
	base, jaw, loop := solidlens.RGB(.55, .58, .62), solidlens.RGB(.25, .46, .75), solidlens.RGB(.85, .5, .2)
	steel, hub := solidlens.RGB(.75, .75, .78), solidlens.RGB(.3, .65, .4)
	pan, dog, arm, hardware := solidlens.RGB(.9, .78, .3), solidlens.RGB(.75, .3, .3), solidlens.RGB(.4, .42, .46),
		solidlens.RGB(.3, .3, .33)
	bodies := []*decad.Body{t.Base, t.Jaws[0], t.Jaws[1], t.Loop, t.Springs[0], t.Springs[1], t.Hubs[0], t.Hubs[1],
		t.JawPins[0], t.JawPins[1], t.LoopPin, t.Lever, t.Disc, t.Dog, t.Arm}
	colors := []solidlens.Color{base, jaw, jaw, loop, steel, steel, hub, hub, steel, steel, steel, pan, pan, dog, arm}
	shifts := []r3.Vec{{}, {Y: -60, Z: 70}, {Y: 60, Z: 70}, {Z: 40}, {X: 50, Y: -40, Z: 40}, {X: 50, Y: 40, Z: 40},
		{X: 50, Y: -20, Z: 40}, {X: 50, Y: 20, Z: 40}, {X: -80, Z: 120}, {X: 80, Z: 120}, {X: 50, Z: 90},
		{Z: 60}, {Z: 100}, {Y: 70, Z: 50}, {Y: 70}}
	// Bolts and nuts: the pan pivot, the dog pivot, the disc bolt, then the two foot bolts. Each moves with its part
	// and then out along its own line.
	boltShifts := []r3.Vec{{X: 30}, {X: 30, Y: 70}, {Z: 125}, {Y: 70, Z: -25}, {Y: 70, Z: -25}}
	nutShifts := []r3.Vec{{X: -30}, {X: -30, Y: 70}, {Z: 45}, {Z: 20}, {Z: 20}}
	bodies = append(append(bodies, t.Bolts...), t.Nuts...)
	for range 10 {
		colors = append(colors, hardware)
	}
	shifts = append(append(shifts, boltShifts...), nutShifts...)
	return bodies, colors, shifts
}

func beartrapScene(v beartrapView) func(context.Context) (solidlens.Scene, error) {
	return func(ctx context.Context) (solidlens.Scene, error) {
		th := beartrap.SetAngle()
		if v.sprung {
			th = beartrap.ClosedAngle()
		}
		bodies, colors, shifts := beartrapBodies(beartrap.BuildTrap(ctx, decad.New(), th))
		indexes := []int{}
		for i := range bodies {
			if v.parts == nil || slices.Contains(v.parts, i) {
				indexes = append(indexes, i)
			}
		}
		var models []solidlens.Model
		for _, i := range indexes {
			mesh, err := bodies[i].Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
			if err != nil {
				return solidlens.Scene{}, err
			}
			var view solidlens.TriangleSource = mesh
			if v.exploded {
				shift, err := r3.Translation(shifts[i])
				if err != nil {
					return solidlens.Scene{}, err
				}
				view = renderkit.TransformedMesh{TriangleSource: mesh, Transform: shift}
			}
			models = append(models, solidlens.Model{Mesh: view, Material: solidlens.Matte(colors[i])})
		}
		target := solidlens.Vec{Z: 32}
		if v.target != (solidlens.Vec{}) {
			target = v.target
		}
		camera := solidlens.Camera{
			Position: solidlens.Vec{X: target.X + v.camera.X, Y: target.Y + v.camera.Y, Z: target.Z + v.camera.Z},
			Target:   target, Up: solidlens.Vec{Z: 1}, FOV: 35,
		}
		return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, .09), models), nil
	}
}
