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

// beartrapView picks a pose, a camera and which bodies a bear trap image shows.
type beartrapView struct {
	sprung   bool
	exploded bool
	camera   solidlens.Vec // camera offset from the target
	part     int           // index into beartrapBodies, or -1 for the whole trap
}

func beartrapModel() renderkit.Model {
	wide := func(v beartrapView) renderkit.Preset {
		return renderkit.Preset{Width: 1600, Height: 900, Scene: beartrapScene(v)}
	}
	small := func(v beartrapView) renderkit.Preset {
		return renderkit.Preset{Width: 480, Height: 270, Scene: beartrapScene(v)}
	}
	front := solidlens.Vec{X: 180, Y: -180, Z: 220}
	return renderkit.Model{
		Name: "beartrap", Dir: "models/beartrap",
		Presets: map[string]renderkit.Preset{
			"hero":     wide(beartrapView{camera: front, part: -1}),
			"index":    small(beartrapView{camera: front, part: -1}),
			"sprung":   wide(beartrapView{sprung: true, camera: front, part: -1}),
			"hinge":    wide(beartrapView{camera: solidlens.Vec{X: 300, Y: 170, Z: 110}, part: -1}),
			"side":     wide(beartrapView{camera: solidlens.Vec{Y: -320, Z: 60}, part: -1}),
			"exploded": wide(beartrapView{exploded: true, camera: solidlens.Vec{X: 260, Y: -330, Z: 330}, part: -1}),
			"base":     small(beartrapView{camera: front, part: 0}),
			"jaw":      small(beartrapView{camera: front, part: 1}),
			"loop":     small(beartrapView{camera: front, part: 3}),
			"spring":   small(beartrapView{camera: solidlens.Vec{X: -120, Y: -200, Z: 120}, part: 4}),
			"jaw-pin":  small(beartrapView{camera: front, part: 5}),
			"loop-pin": small(beartrapView{camera: front, part: 7}),
			"jaw-key":  small(beartrapView{camera: front, part: 9}),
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
			{Shot: "jaw-pin", Out: "images/jaw-pin.png"},
			{Shot: "loop-pin", Out: "images/loop-pin.png"},
			{Shot: "jaw-key", Out: "images/jaw-key.png"},
		},
	}
}

// beartrapBodies lists the trap's bodies in a fixed order, each with its colour and its offset in the exploded view.
func beartrapBodies(t *beartrap.Trap) ([]*decad.Body, []solidlens.Color, []r3.Vec) {
	base, jaw, loop := solidlens.RGB(.55, .58, .62), solidlens.RGB(.25, .46, .75), solidlens.RGB(.85, .5, .2)
	steel, pin, key := solidlens.RGB(.75, .75, .78), solidlens.RGB(.35, .62, .38), solidlens.RGB(.8, .7, .25)
	bodies := []*decad.Body{t.Base, t.Jaws[0], t.Jaws[1], t.Loop, t.Spring, t.JawPins[0], t.JawPins[1], t.LoopPin,
		t.JawKeys[0], t.JawKeys[1]}
	colors := []solidlens.Color{base, jaw, jaw, loop, steel, pin, pin, pin, key, key}
	shifts := []r3.Vec{{}, {Y: -60, Z: 70}, {Y: 60, Z: 70}, {Z: 40}, {X: 10, Y: -45, Z: 20}, {X: -80, Z: 120},
		{X: 80, Z: 120}, {X: 50, Y: -40, Z: 90}, {X: -110, Z: 100}, {X: 110, Z: 100}}
	return bodies, colors, shifts
}

func beartrapScene(v beartrapView) func(context.Context) (solidlens.Scene, error) {
	return func(ctx context.Context) (solidlens.Scene, error) {
		th := beartrap.SetAngle()
		if v.sprung {
			th = beartrap.ClosedAngle()
		}
		bodies, colors, shifts := beartrapBodies(beartrap.BuildTrap(ctx, beartrap.NewDocument(), th))
		indexes := []int{}
		for i := range bodies {
			if v.part < 0 || i == v.part {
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
		camera := solidlens.Camera{
			Position: solidlens.Vec{X: target.X + v.camera.X, Y: target.Y + v.camera.Y, Z: target.Z + v.camera.Z},
			Target:   target, Up: solidlens.Vec{Z: 1}, FOV: 35,
		}
		return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, .09), models), nil
	}
}
