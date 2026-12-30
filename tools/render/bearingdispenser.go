package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/bearingdispenser"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
)

var (
	dispenserBodyColor    = solidlens.RGB(.22, .40, .65)
	dispenserFloorColor   = solidlens.RGB(.45, .60, .80)
	dispenserLeverColor   = solidlens.RGB(.86, .46, .14)
	dispenserAdapterColor = solidlens.RGB(.55, .57, .60)
	dispenserBearingColor = solidlens.RGB(.82, .84, .87)
)

func dispenserPartColor(name string) solidlens.Color {
	switch {
	case name == "floor":
		return dispenserFloorColor
	case name == "wall-adapter":
		return dispenserAdapterColor
	case strings.HasSuffix(name, "-lever"):
		return dispenserLeverColor
	case strings.HasSuffix(name, "-bolt"), strings.HasSuffix(name, "-nut"):
		return crankBoltColor
	}
	return dispenserBodyColor
}

// dispenserShots names every README image, its view and its size.
var dispenserShots = []struct {
	view, file    string
	width, height int
}{
	{"hero", "hero.png", 1600, 900}, {"hero", "index.png", 480, 270},
	{"section", "section.png", 1600, 900}, {"side", "side.png", 1600, 900},
	{"back", "back.png", 1600, 900}, {"exploded", "exploded.png", 1600, 900},
	{"part-body", "parts/body.png", 480, 270}, {"part-floor", "parts/floor.png", 480, 270},
	{"part-left-lever", "parts/lever.png", 480, 270}, {"part-wall-adapter", "parts/wall-adapter.png", 480, 270},
	{"part-left-bolt", "parts/bolt.png", 480, 270}, {"part-left-nut", "parts/nut.png", 480, 270},
}

// dispenserMeshes is the default dispenser's meshes: its parts by name and one bearing.
type dispenserMeshes struct {
	names   []string
	mesh    map[string]*decad.Mesh
	bearing *decad.Mesh
	p       bearingdispenser.Params
}

func buildDispenserMeshes(ctx context.Context) (dispenserMeshes, error) {
	p := bearingdispenser.DefaultParams()
	doc := bearingdispenser.NewDocument()
	m, err := bearingdispenser.Build(ctx, doc, p)
	if err != nil {
		return dispenserMeshes{}, fmt.Errorf("build bearing dispenser: %w", err)
	}
	out := dispenserMeshes{mesh: map[string]*decad.Mesh{}, p: p}
	// A faceted body, such as the floor with its round collars, meshes no finer than its own bound, so it takes the
	// coarser tolerance.
	mesh := func(body *decad.Body, tol float64) (*decad.Mesh, error) {
		out, err := body.Tessellate(ctx, units.Millimeters(tol), decad.WithVerification(decad.VerifyNone))
		if errors.Is(err, decad.ErrUnsupported) {
			return body.Tessellate(ctx, units.Millimeters(.1), decad.WithVerification(decad.VerifyNone))
		}
		return out, err
	}
	for _, part := range bearingdispenser.Bodies(m) {
		if out.mesh[part.Name], err = mesh(part.Body, .02); err != nil {
			return dispenserMeshes{}, fmt.Errorf("mesh bearing dispenser %s: %w", part.Name, err)
		}
		out.names = append(out.names, part.Name)
	}
	ring, err := bearingdispenser.BearingBody(ctx, bearingdispenser.NewDocument(), p.Bearing)
	if err != nil {
		return dispenserMeshes{}, err
	}
	if out.bearing, err = mesh(ring, .02); err != nil {
		return dispenserMeshes{}, fmt.Errorf("mesh bearing: %w", err)
	}
	return out, nil
}

func dispenserModel(mesh solidlens.TriangleSource, color solidlens.Color) solidlens.Model {
	return solidlens.Model{Mesh: mesh, Material: solidlens.Matte(color),
		Edges: solidlens.Edges{Enabled: true, Color: solidlens.RGB(.04, .06, .08), Width: 1.2}}
}

// parts returns the parts that keep reports, each moved by its entry of pull.
func (m dispenserMeshes) parts(pull map[string]r3.Vec, keep func(string) bool) []solidlens.Model {
	var out []solidlens.Model
	for _, name := range m.names {
		if keep(name) {
			out = append(out, dispenserModel(rotatedMesh{TriangleSource: m.mesh[name], move: moveBy(pull[name])},
				dispenserPartColor(name)))
		}
	}
	return out
}

// bearings returns both lanes' full stacks of bearings.
func (m dispenserMeshes) bearings() []solidlens.Model {
	var out []solidlens.Model
	for _, x := range []float64{0, bearingdispenser.Pitch} {
		for i := range m.p.Dimensions().PerLane {
			move := moveBy(r3.Vec{X: x, Z: float64(i) * m.p.Bearing.Width})
			out = append(out, dispenserModel(rotatedMesh{TriangleSource: m.bearing, move: move}, dispenserBearingColor))
		}
	}
	return out
}

func (m dispenserMeshes) view(name string) (solidlens.Scene, error) {
	mid := bearingdispenser.Mid
	camera := solidlens.Camera{Target: solidlens.Vec{X: mid, Y: 8, Z: 45}, Up: solidlens.Vec{Z: 1}, FOV: 30}
	at := func(x, y, z float64) { camera.Position = solidlens.Vec{X: mid + x, Y: y, Z: z} }
	all := func(string) bool { return true }
	bare := func(n string) bool { return n != "wall-adapter" }
	var models []solidlens.Model
	switch name {
	case "hero":
		at(-190, -300, 200)
		models = append(m.parts(nil, bare), m.bearings()...)
	case "side":
		at(-420, 8, 55)
		models = append(m.parts(nil, all), m.bearings()...)
	case "back":
		at(190, 320, 200)
		models = m.parts(nil, all)
	case "section":
		// Every body and bearing is cut by the left lane's middle plane, seen from -X.
		at(-420, -90, 110)
		models = append(m.parts(nil, bare), m.bearings()...)
		for i := range models {
			c := models[i].Material.Color
			models[i].Clip = &solidlens.ClipPlane{Normal: solidlens.Vec{X: -1},
				Cap: &solidlens.Material{Color: solidlens.RGB(c.R+(1-c.R)*.35, c.G+(1-c.G)*.35, c.B+(1-c.B)*.35), Unlit: true}}
		}
		frame := []solidlens.Model{{Mesh: boxCorners{{X: -1, Y: -14, Z: -5}, {X: 1, Y: 33, Z: 101}}}}
		return renderkit.Scene(renderkit.FitCamera(camera, frame, 16.0/9, .06), models), nil
	case "exploded":
		at(-260, -330, 170)
		models = m.parts(map[string]r3.Vec{
			"body": {Z: 30}, "floor": {Z: -25}, "left-lever": {X: -35, Y: -25}, "right-lever": {X: 35, Y: -25},
			"wall-adapter": {X: -55, Y: 55, Z: 30}, "left-bolt": {Z: -55}, "right-bolt": {Z: -55},
			"left-nut": {Y: -55, Z: 30}, "right-nut": {Y: -55, Z: 30},
		}, all)
	default:
		part := strings.TrimPrefix(name, "part-")
		if _, ok := m.mesh[part]; !ok {
			return solidlens.Scene{}, fmt.Errorf("unknown bearing dispenser view %q", name)
		}
		low, high := meshBounds(m.mesh[part])
		center, span := low.Add(high).Scale(.5), high.Sub(low).Len()
		camera.Target = solidlens.Vec(center)
		camera.Position = solidlens.Vec(center.Add(r3.Vec{X: -.8 * span, Y: -.9 * span, Z: .9 * span}))
		models = m.parts(nil, func(n string) bool { return n == part })
	}
	return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, .08), models), nil
}

func dispenserViewScene(name string) func(context.Context) (solidlens.Scene, error) {
	return func(ctx context.Context) (solidlens.Scene, error) {
		m, err := buildDispenserMeshes(ctx)
		if err != nil {
			return solidlens.Scene{}, err
		}
		return m.view(name)
	}
}

// renderDispenserReadme builds the default dispenser once and writes every README image.
func renderDispenserReadme(ctx context.Context, outputDir string) error {
	m, err := buildDispenserMeshes(ctx)
	if err != nil {
		return err
	}
	for _, shot := range dispenserShots {
		scene, err := m.view(shot.view)
		if err != nil {
			return err
		}
		if err := renderkit.RenderPNG(ctx, filepath.Join(outputDir, shot.file), scene, shot.width, shot.height); err != nil {
			return err
		}
	}
	return nil
}

func bearingDispenserModel() renderkit.Model {
	presets := map[string]renderkit.Preset{}
	for _, shot := range dispenserShots {
		presets[shot.view] = renderkit.Preset{Width: 1600, Height: 900, Scene: dispenserViewScene(shot.view)}
	}
	return renderkit.Model{
		Name:    "bearingdispenser",
		Dir:     "models/bearingdispenser",
		Presets: presets,
		Shots:   map[string]renderkit.ShotFunc{"readme": readmeShot(renderDispenserReadme)},
		Jobs:    []renderkit.Job{{Shot: "readme", Out: "images"}},
	}
}
