// Package render draws the images of the mechanical NAND gate from its Decad bodies.
package render

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/nandgate"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
)

// Model registers the images with the model renderer.
func Model() renderkit.Model {
	return renderkit.Model{
		Name: "nandgate",
		Dir:  "models/nandgate",
		Shots: map[string]renderkit.ShotFunc{
			"readme": func(ctx context.Context, opts renderkit.Options) error { return renderReadme(ctx, opts.Output) },
		},
		Jobs: []renderkit.Job{{Shot: "readme", Out: "images"}},
	}
}

// partColors gives each kind of part its color, and lists every kind.
var partColors = map[string]solidlens.Color{
	"base": solidlens.RGB(.74, .76, .80), "input": solidlens.RGB(.25, .55, .95), "bar": solidlens.RGB(.25, .70, .40),
	"carrier": solidlens.RGB(.95, .80, .20), "lever": solidlens.RGB(.90, .35, .20),
	"carriage": solidlens.RGB(.72, .42, .86), "link": solidlens.RGB(.15, .75, .75), "key": solidlens.RGB(.95, .95, .95),
	"foot pin": solidlens.RGB(.35, .37, .42), "band pin": solidlens.RGB(.62, .42, .28), "latch base": solidlens.RGB(.60, .66, .76),
	"latch slider": solidlens.RGB(.20, .42, .80), "crank": solidlens.RGB(.85, .20, .20), "finger": solidlens.RGB(.30, .62, .30),
	"button": solidlens.RGB(.98, .72, .35),
}

// meshes holds one mesh per kind of part.
type meshes map[string]*decad.Mesh

func newMeshes(ctx context.Context) (meshes, error) {
	out := meshes{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	var first error
	slots := make(chan struct{}, 4)
	for kind := range partColors {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			mesh, err := meshOf(ctx, kind)
			mu.Lock()
			defer mu.Unlock()
			if err != nil && first == nil {
				first = fmt.Errorf("%s: %w", kind, err)
			}
			out[kind] = mesh
		})
	}
	wg.Wait()
	return out, first
}

func meshOf(ctx context.Context, kind string) (*decad.Mesh, error) {
	body, err := nandgate.BuildPart(ctx, decad.New(), kind)
	if err != nil {
		return nil, err
	}
	chord := 0.05
	if kind == "key" || kind == "band pin" {
		chord = 0.01 // small round parts, seen close up
	}
	return body.Tessellate(ctx, units.Millimeters(chord), decad.WithVerification(decad.VerifyNone))
}

// models places the parts, each moved further by shift when it is set.
func (m meshes) models(places []nandgate.Placement, shift func(nandgate.Placement) r3.Vec) ([]solidlens.Model, error) {
	var out []solidlens.Model
	for _, p := range places {
		t := p.At
		if shift != nil {
			move, err := r3.Translation(shift(p))
			if err != nil {
				return nil, err
			}
			if t, err = t.Then(move); err != nil {
				return nil, err
			}
		}
		out = append(out, renderkit.PartModel(renderkit.TransformedMesh{TriangleSource: m[p.Source], Transform: t}, partColors[p.Source]))
	}
	return out, nil
}

// view is one image: its parts and the direction it is seen from.
type view struct {
	file          string
	models        []solidlens.Model
	from, up      r3.Vec
	width, height int
}

func (v view) scene() solidlens.Scene {
	low, high := bounds(v.models)
	target := low.Add(high).Scale(.5)
	aspect := float64(v.width) / float64(v.height)
	camera := solidlens.Camera{Position: target.Add(v.from.Scale(600 / v.from.Len())), Target: target, Up: v.up, FOV: 25}
	return renderkit.Scene(renderkit.FitCamera(camera, v.models, aspect, .04), v.models)
}

func bounds(models []solidlens.Model) (r3.Vec, r3.Vec) {
	low, high := models[0].Mesh.Vertices()[0], models[0].Mesh.Vertices()[0]
	for _, m := range models {
		for _, p := range m.Mesh.Vertices() {
			low = r3.Vec{X: min(low.X, p.X), Y: min(low.Y, p.Y), Z: min(low.Z, p.Z)}
			high = r3.Vec{X: max(high.X, p.X), Y: max(high.Y, p.Y), Z: max(high.Z, p.Z)}
		}
	}
	return low, high
}

// The directions the images are seen from.
var (
	fromFront = r3.Vec{X: -.55, Y: -1, Z: .95}
	fromBack  = r3.Vec{X: .7, Y: 1, Z: .8}
	fromTop   = r3.Vec{Z: 1}
	fromBelow = r3.Vec{X: -.3, Y: -.8, Z: -1}
	upZ       = r3.Vec{Z: 1}
	upY       = r3.Vec{Y: 1}
)

// kit is one module with a latch and a link at its input A: every kind of part.
func kit() []nandgate.Placement {
	out := nandgate.ModulePlacements(nandgate.Solve(nandgate.Released, nandgate.Released), nandgate.WithA)
	return append(append(out, nandgate.LatchPlacements(nandgate.Rest(false))...), nandgate.LatchLink())
}

// lifts is how far each kind of part is raised in the exploded view, in assembly order from below.
var lifts = map[string]float64{
	"foot pin": -30, "band pin": 34, "base": 0, "latch base": 0, "input": 22, "carriage": 22, "latch slider": 22,
	"carrier": 40, "bar": 62, "lever": 76, "crank": 42, "finger": 42, "key": 96, "link": 96, "button": 62,
}

// explode raises a part, and moves the latch away from the module along the signal.
func explode(p nandgate.Placement) r3.Vec {
	out := r3.Vec{Z: lifts[p.Source]}
	switch p.Source {
	case "latch base", "latch slider", "crank", "finger", "button":
		out.X = -22
	case "link":
		out.X = -11
	case "carriage":
		out.X = 14
	}
	if strings.HasPrefix(p.Name, "latch slider pin") || strings.HasPrefix(p.Name, "latch band pin") {
		out.X = -22
	}
	return out
}

func renderReadme(ctx context.Context, dir string) error {
	m, err := newMeshes(ctx)
	if err != nil {
		return err
	}
	views, err := m.readmeViews()
	if err != nil {
		return err
	}
	for _, v := range views {
		if err := renderkit.RenderPNG(ctx, filepath.Join(dir, v.file+".png"), v.scene(), v.width, v.height); err != nil {
			return fmt.Errorf("%s: %w", v.file, err)
		}
	}
	bands, err := m.bandViews(ctx)
	if err != nil {
		return err
	}
	for _, v := range bands {
		if err := v.write(ctx, dir); err != nil {
			return fmt.Errorf("%s: %w", v.file, err)
		}
	}
	return nil
}

func (m meshes) readmeViews() ([]view, error) {
	var views []view
	add := func(file string, places []nandgate.Placement, shift func(nandgate.Placement) r3.Vec, from, up r3.Vec, w, h int) error {
		models, err := m.models(places, shift)
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		views = append(views, view{file, models, from, up, w, h})
		return nil
	}
	whole := nandgate.LatchedPlacements(nandgate.SolveLatched([4]bool{true, true, true, false}))
	open := nandgate.Solve(nandgate.Released, nandgate.Released)
	both := nandgate.Solve(nandgate.Pressed, nandgate.Pressed)
	for _, v := range []struct {
		file     string
		places   []nandgate.Placement
		shift    func(nandgate.Placement) r3.Vec
		from, up r3.Vec
		w, h     int
	}{
		{"hero", whole, nil, fromFront, upZ, 1600, 900},
		{"index", whole, nil, fromFront, upZ, 480, 270},
		{"back", whole, nil, fromBack, upZ, 1600, 900},
		{"top", whole, nil, fromTop, upY, 1600, 500},
		{"exploded", kit(), explode, r3.Vec{X: -.35, Y: -1, Z: .42}, upZ, 1600, 1100},
		{"module-out", nandgate.ModulePlacements(open, nandgate.WithA), nil, fromFront, upZ, 1200, 675},
		{"module-in", nandgate.ModulePlacements(both, nandgate.WithA), nil, fromFront, upZ, 1200, 675},
		{"module-below", nandgate.ModulePlacements(open, nandgate.WithA), nil, fromBelow, upZ, 1200, 675},
		{"output-a", nandgate.ModulePlacements(open, nandgate.WithA), nil, fromTop, upY, 1200, 450},
		{"output-b", nandgate.ModulePlacements(open, nandgate.WithB), nil, fromTop, upY, 1200, 450},
	} {
		if err := add(v.file, v.places, v.shift, v.from, v.up, v.w, v.h); err != nil {
			return nil, err
		}
	}
	cycle := nandgate.LatchCycle()
	for _, l := range []struct {
		file string
		at   nandgate.Latch
	}{
		{"latch-out", nandgate.Rest(false)}, {"latch-pressed", cycle[0][len(cycle[0])-1]}, {"latch-held", nandgate.Rest(true)},
	} {
		if err := add(l.file, nandgate.LatchPlacements(l.at), nil, fromTop, upY, 1200, 330); err != nil {
			return nil, err
		}
		cutButton(views[len(views)-1].models, nandgate.LatchPlacements(l.at))
	}
	places := map[string]nandgate.Placement{}
	for _, p := range kit() {
		places[p.Source] = p
	}
	for kind, p := range places {
		// The button is seen from below, where its slots are.
		from := r3.Vec{X: -.55, Y: -1, Z: 1}
		if kind == "button" {
			from.Z = -1
		}
		if err := add("parts/"+strings.ReplaceAll(kind, " ", "-"), []nandgate.Placement{p}, nil, from, upZ, 480, 270); err != nil {
			return nil, err
		}
	}
	return views, nil
}

// cutButton cuts the button's top away, so that its slots and the parts in and under them are seen.
func cutButton(models []solidlens.Model, places []nandgate.Placement) {
	for i, p := range places {
		if p.Source != "button" {
			continue
		}
		c := partColors["button"]
		models[i].Clip = &solidlens.ClipPlane{Origin: r3.Vec{Z: nandgate.ButtonCut}, Normal: r3.Vec{Z: 1},
			Cap: &solidlens.Material{Color: solidlens.RGB(c.R+(1-c.R)*.35, c.G+(1-c.G)*.35, c.B+(1-c.B)*.35), Unlit: true}}
	}
}
