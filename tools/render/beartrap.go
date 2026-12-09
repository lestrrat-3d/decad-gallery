package main

import (
	"context"
	"sync"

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
	parts    []int         // indexes into beartrapBodies, or nil for the whole trap
}

// beartrapCache builds each pose of the trap once and tessellates each of its bodies once, the first time a shot
// asks for it, so the shots of one model value share them: -all renders 19 images from two builds. A shot reads the
// same bodies and meshes it would build itself, so every image is unchanged.
type beartrapCache struct {
	mu    sync.Mutex
	poses [2]*beartrapPose // set, then sprung
}

// beartrapPose is one built pose: the bodies, colours and exploded shifts beartrapBodies gives, and each body's
// mesh once a shot has asked for it.
type beartrapPose struct {
	bodies []*decad.Body
	colors []solidlens.Color
	shifts []r3.Vec
	meshes []*decad.Mesh
}

// pose returns the trap set or sprung, building it on first use. The caller holds c.mu.
func (c *beartrapCache) pose(ctx context.Context, sprung bool) *beartrapPose {
	i, th := 0, beartrap.SetAngle()
	if sprung {
		i, th = 1, beartrap.ClosedAngle()
	}
	if c.poses[i] == nil {
		bodies, colors, shifts := beartrapBodies(beartrap.BuildTrap(ctx, beartrap.NewDocument(), th))
		c.poses[i] = &beartrapPose{bodies: bodies, colors: colors, shifts: shifts, meshes: make([]*decad.Mesh, len(bodies))}
	}
	return c.poses[i]
}

// mesh returns body i's mesh, tessellating it on first use.
func (p *beartrapPose) mesh(ctx context.Context, i int) (*decad.Mesh, error) {
	if p.meshes[i] == nil {
		mesh, err := p.bodies[i].Tessellate(ctx, units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
		if err != nil {
			return nil, err
		}
		p.meshes[i] = mesh
	}
	return p.meshes[i], nil
}

func beartrapModel() renderkit.Model {
	cache := &beartrapCache{}
	wide := func(v beartrapView) renderkit.Preset {
		return renderkit.Preset{Width: 1600, Height: 900, Scene: beartrapScene(cache, v)}
	}
	small := func(v beartrapView) renderkit.Preset {
		return renderkit.Preset{Width: 480, Height: 270, Scene: beartrapScene(cache, v)}
	}
	front := solidlens.Vec{X: 180, Y: -180, Z: 220}
	return renderkit.Model{
		Name: "beartrap", Dir: "models/beartrap",
		Presets: map[string]renderkit.Preset{
			"hero":      wide(beartrapView{camera: front}),
			"index":     small(beartrapView{camera: front}),
			"sprung":    wide(beartrapView{sprung: true, camera: front}),
			"hinge":     wide(beartrapView{camera: solidlens.Vec{X: 300, Y: 170, Z: 110}}),
			"side":      wide(beartrapView{camera: solidlens.Vec{Y: -320, Z: 60}}),
			"exploded":  wide(beartrapView{exploded: true, camera: solidlens.Vec{X: 260, Y: -330, Z: 330}}),
			"base":      small(beartrapView{camera: front, parts: []int{0}}),
			"jaw":       small(beartrapView{camera: front, parts: []int{1}}),
			"loop":      small(beartrapView{camera: front, parts: []int{3}}),
			"spring":    small(beartrapView{camera: solidlens.Vec{X: -120, Y: -200, Z: 120}, parts: []int{4}}),
			"jaw-pin":   small(beartrapView{camera: front, parts: []int{5}}),
			"loop-pin":  small(beartrapView{camera: front, parts: []int{7}}),
			"pan":       small(beartrapView{camera: solidlens.Vec{X: 160, Y: -160, Z: -120}, parts: []int{8}}),
			"pan-axle":  small(beartrapView{camera: front, parts: []int{9}}),
			"arm":       small(beartrapView{camera: solidlens.Vec{X: -180, Y: -180, Z: 120}, parts: []int{10}}),
			"dog":       small(beartrapView{camera: front, parts: []int{11}}),
			"collars":   small(beartrapView{camera: front, parts: []int{15, 16}}),
			"trigger":   wide(beartrapView{camera: solidlens.Vec{X: -200, Y: -120, Z: 110}, parts: []int{8, 9, 10, 11, 15, 16}}),
			"underside": wide(beartrapView{camera: solidlens.Vec{X: 120, Y: -200, Z: -260}}),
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
			{Shot: "pan", Out: "images/pan.png"},
			{Shot: "pan-axle", Out: "images/pan-axle.png"},
			{Shot: "arm", Out: "images/arm.png"},
			{Shot: "dog", Out: "images/dog.png"},
			{Shot: "collars", Out: "images/collars.png"},
			{Shot: "trigger", Out: "images/trigger.png"},
			{Shot: "underside", Out: "images/underside.png"},
		},
	}
}

// beartrapBodies lists the trap's bodies in a fixed order, each with its colour and its offset in the exploded view.
func beartrapBodies(t *beartrap.Trap) ([]*decad.Body, []solidlens.Color, []r3.Vec) {
	base, jaw, loop := solidlens.RGB(.55, .58, .62), solidlens.RGB(.25, .46, .75), solidlens.RGB(.85, .5, .2)
	steel, pin := solidlens.RGB(.75, .75, .78), solidlens.RGB(.35, .62, .38)
	pan, arm, dog := solidlens.RGB(.85, .72, .3), solidlens.RGB(.45, .4, .6), solidlens.RGB(.75, .25, .25)
	bodies := []*decad.Body{t.Base, t.Jaws[0], t.Jaws[1], t.Loops[0], t.Springs[0], t.JawPins[0], t.JawPins[1],
		t.LoopPins[0], t.Pan, t.PanAxle, t.Arm, t.Dog, t.Loops[1], t.Springs[1], t.LoopPins[1], t.Collars[0], t.Collars[1]}
	collar := solidlens.RGB(.3, .55, .6)
	colors := []solidlens.Color{base, jaw, jaw, loop, steel, pin, pin, pin, pan, pin, arm, dog, loop, steel, pin, collar,
		collar}
	shifts := []r3.Vec{{}, {Y: -60, Z: 70}, {Y: 60, Z: 70}, {Z: 40}, {X: 10, Y: -45, Z: 20}, {X: -80, Z: 120},
		{X: 80, Z: 120}, {X: 50, Y: -40, Z: 90}, {Z: 130}, {X: -40, Y: 30, Z: 60}, {Z: -45}, {Y: 50, Z: 95}, {Z: 40},
		{X: -40, Y: 45, Z: 40}, {X: -50, Y: 40, Z: 90}, {X: -55, Y: 30, Z: 60}, {X: -15, Y: 30, Z: 60}}
	return bodies, colors, shifts
}

func beartrapScene(cache *beartrapCache, v beartrapView) func(context.Context) (solidlens.Scene, error) {
	return func(ctx context.Context) (solidlens.Scene, error) {
		cache.mu.Lock()
		defer cache.mu.Unlock()
		pose := cache.pose(ctx, v.sprung)
		indexes := v.parts
		if indexes == nil {
			for i := range pose.bodies {
				indexes = append(indexes, i)
			}
		}
		var models []solidlens.Model
		for _, i := range indexes {
			mesh, err := pose.mesh(ctx, i)
			if err != nil {
				return solidlens.Scene{}, err
			}
			var view solidlens.TriangleSource = mesh
			if v.exploded {
				shift, err := r3.Translation(pose.shifts[i])
				if err != nil {
					return solidlens.Scene{}, err
				}
				view = renderkit.TransformedMesh{TriangleSource: mesh, Transform: shift}
			}
			models = append(models, solidlens.Model{Mesh: view, Material: solidlens.Matte(pose.colors[i])})
		}
		target := solidlens.Vec{Z: 32}
		camera := solidlens.Camera{
			Position: solidlens.Vec{X: target.X + v.camera.X, Y: target.Y + v.camera.Y, Z: target.Z + v.camera.Z},
			Target:   target, Up: solidlens.Vec{Z: 1}, FOV: 35,
		}
		return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, .09), models), nil
	}
}
