package main

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/features/twistsnap"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
)

// The twist-snap demo: a 56 mm square female block below z = 0 with the socket opening upward, and a 56 mm square
// male flange above it with the plug hanging into the socket. The entry slots are at ±X; the locked lugs at ±Y.
var twistSnapCameras = map[string]solidlens.Camera{
	"hero":     {Position: solidlens.Vec{X: 70, Y: -55, Z: 45}, Target: solidlens.Vec{Z: -7}, Up: solidlens.Vec{Z: 1}, FOV: 30},
	"exploded": {Position: solidlens.Vec{X: 80, Y: -70, Z: 30}, Target: solidlens.Vec{Z: 5}, Up: solidlens.Vec{Z: 1}, FOV: 30},
	"female":   {Position: solidlens.Vec{X: 45, Y: -60, Z: 70}, Target: solidlens.Vec{Z: -10}, Up: solidlens.Vec{Z: 1}, FOV: 30},
	"male":     {Position: solidlens.Vec{X: 50, Y: -55, Z: -60}, Target: solidlens.Vec{Z: -2}, Up: solidlens.Vec{Z: 1}, FOV: 30},
	// The latch views look along -Y at the face cut at r = 15 across the locked lug at a = 90.
	"latch": {Position: solidlens.Vec{X: -12, Y: 70, Z: -2}, Target: solidlens.Vec{X: -3, Y: 15, Z: -14.5}, Up: solidlens.Vec{Z: 1}, FOV: 20},
}

// twistSnapLift is how far the exploded view raises the male block, in mm: the 14.6 mm plug clears the socket mouth
// with room to see the lugs.
const twistSnapLift = 32.0

var (
	twistSnapFemaleColour = solidlens.RGB(.32, .5, .72)
	twistSnapMaleColour   = solidlens.RGB(.86, .52, .22)
)

func twistSnapModel() renderkit.Model {
	presets := map[string]renderkit.Preset{}
	for _, v := range []readmeView{
		{"hero", "", 1600, 900}, {"exploded", "", 1600, 900}, {"female", "", 1600, 900}, {"male", "", 1600, 900},
		{"latch-45", "", 1600, 900}, {"latch-90", "", 1600, 900},
	} {
		presets[v.view] = renderkit.Preset{Width: v.width, Height: v.height, Scene: twistSnapViewScene(v.view)}
	}
	return renderkit.Model{
		Name:    "twistsnap",
		Dir:     "features/twistsnap",
		Presets: presets,
		Shots:   map[string]renderkit.ShotFunc{"readme": readmeShot(renderTwistSnapReadme)},
		Jobs:    []renderkit.Job{{Shot: "readme", Out: "images"}},
	}
}

func twistSnapViewScene(name string) func(context.Context) (solidlens.Scene, error) {
	return func(ctx context.Context) (solidlens.Scene, error) { return twistSnapView(ctx, name) }
}

// renderTwistSnapReadme writes the index image and every README view.
func renderTwistSnapReadme(ctx context.Context, outputDir string) error {
	return renderReadmeViews(ctx, outputDir, []readmeView{
		{"hero", "hero.png", 1600, 900}, {"hero", "index.png", 480, 270},
		{"exploded", "exploded.png", 1600, 900},
		{"female", "female.png", 1600, 900}, {"male", "male.png", 1600, 900},
		{"female", "parts/female.png", 480, 270}, {"male", "parts/male.png", 480, 270},
		{"latch-45", "latch-45.png", 1600, 900}, {"latch-90", "latch-90.png", 1600, 900},
	}, twistSnapView, renderkit.RenderPNG)
}

// twistSnapView builds one view of the twist-snap demo. The female block is blue and the male orange.
//
//   - hero: both blocks locked, cut in half by the plane x = 0 through the axis and the locked lugs, keeping x < 0.
//   - exploded: the male block at the entry pose, raised along the axis.
//   - female, male: one block alone.
//   - latch-45, latch-90: the default and the permanent preset, both blocks locked, cut down to a small block around
//     the click at the lug at a = 90 and cut at r = 15, so the face shows the bump and the hollow.
func twistSnapView(ctx context.Context, name string) (solidlens.Scene, error) {
	p, cameraName := twistsnap.DefaultParams(), name
	switch name {
	case "latch-45":
		cameraName = "latch"
	case "latch-90":
		p, cameraName = twistsnap.PermanentParams(), "latch"
	}
	camera, ok := twistSnapCameras[cameraName]
	if !ok {
		return solidlens.Scene{}, fmt.Errorf("unknown twist-snap view %q", name)
	}
	doc := twistsnap.NewDocument()
	demo, err := twistsnap.BuildDemo(ctx, doc, p)
	if err != nil {
		return solidlens.Scene{}, fmt.Errorf("build twist-snap demo: %w", err)
	}
	female, male := demo.Female, demo.Male
	switch cameraName {
	case "hero":
		if female, err = twistSnapKeep(ctx, doc, female, twistSnapHalfBox); err != nil {
			return solidlens.Scene{}, err
		}
		if male, err = twistSnapKeep(ctx, doc, male, twistSnapHalfBox); err != nil {
			return solidlens.Scene{}, err
		}
	case "latch":
		if female, err = twistSnapKeep(ctx, doc, female, twistSnapLatchBox); err != nil {
			return solidlens.Scene{}, err
		}
		if male, err = twistSnapKeep(ctx, doc, male, twistSnapLatchBox); err != nil {
			return solidlens.Scene{}, err
		}
	}
	var maleMove r3.Transform
	if cameraName == "exploded" {
		entry, err := twistsnap.EntryTransform(demo.Frame)
		if err != nil {
			return solidlens.Scene{}, err
		}
		lift, err := r3.Translation(r3.Vec{Z: twistSnapLift})
		if err != nil {
			return solidlens.Scene{}, err
		}
		if maleMove, err = entry.Then(lift); err != nil {
			return solidlens.Scene{}, err
		}
	}
	var models []solidlens.Model
	if cameraName != "male" {
		mesh, err := twistSnapMesh(ctx, female)
		if err != nil {
			return solidlens.Scene{}, err
		}
		models = append(models, renderkit.PartModel(mesh, twistSnapFemaleColour))
	}
	if cameraName != "female" {
		mesh, err := twistSnapMesh(ctx, male)
		if err != nil {
			return solidlens.Scene{}, err
		}
		var src solidlens.TriangleSource = mesh
		if cameraName == "exploded" {
			src = renderkit.TransformedMesh{TriangleSource: mesh, Transform: maleMove}
		}
		models = append(models, renderkit.PartModel(src, twistSnapMaleColour))
	}
	margin := .08
	if cameraName == "exploded" {
		margin = .04
	}
	return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, margin), models), nil
}

// twistSnapMesh tessellates body just above its held facet bound, and at 0.01 mm at the finest.
func twistSnapMesh(ctx context.Context, body *decad.Body) (*decad.Mesh, error) {
	worst := 0.0
	for _, v := range body.Vertices() {
		worst = math.Max(worst, v.Position().Bound.Base())
	}
	mesh, err := body.Tessellate(ctx, units.Millimeters(math.Max(.01, worst*1.06)), decad.WithVerification(decad.VerifyNone))
	if err != nil {
		return nil, fmt.Errorf("mesh twist-snap block: %w", err)
	}
	return mesh, nil
}

// twistSnapBox is a prism: an outline in the frame's plane, extruded along its normal.
type twistSnapBox struct {
	origin, u, v r3.Vec
	length       float64
	outline      [][2]float64
}

// twistSnapHalfBox covers x < 0, so intersecting with it keeps that half and opens the cut face x = 0 to the camera.
var twistSnapHalfBox = twistSnapBox{
	origin: r3.Vec{Z: -30}, u: r3.Vec{X: 1}, v: r3.Vec{Y: 1}, length: 50,
	outline: [][2]float64{{-40, -40}, {0, -40}, {0, 40}, {-40, 40}},
}

// twistSnapLatchBox is a block around the click at the lug at a = 90: from r = 9.5 to the cut at r = 15, from t = -6.5
// to 8.5 (t = -x there), and from z = -18.5 to -10.5.
var twistSnapLatchBox = twistSnapBox{
	origin: r3.Vec{Z: -18.5}, u: r3.Vec{Y: 1}, v: r3.Vec{X: -1}, length: 8,
	outline: [][2]float64{{9.5, -6.5}, {15, -6.5}, {15, 8.5}, {9.5, 8.5}},
}

// twistSnapKeep intersects body with the box and returns the part inside it. The demo's body is consumed.
func twistSnapKeep(ctx context.Context, doc *decad.Document, body *decad.Body, box twistSnapBox) (*decad.Body, error) {
	frame, err := r3.NewFrame(box.origin, box.u, box.v)
	if err != nil {
		return nil, err
	}
	w := sketch.NewWorld()
	plane, err := w.CreatePlaneFromFrame(frame)
	if err != nil {
		return nil, err
	}
	sk, err := w.CreateSketch(plane)
	if err != nil {
		return nil, err
	}
	pts := make([]*sketch.Point, len(box.outline))
	for i, p := range box.outline {
		pts[i] = sk.CreatePoint(p[0], p[1])
	}
	for i := range pts {
		sk.CreateLine(pts[i], pts[(i+1)%len(pts)])
	}
	if _, err := sk.Solve(ctx); err != nil {
		return nil, fmt.Errorf("twist-snap view box: %w", err)
	}
	profiles := sk.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("twist-snap view box: %d profiles", len(profiles))
	}
	tool, err := decad.Extrude(doc, sk, profiles[0], decad.Distance{D: units.Millimeters(box.length), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("twist-snap view box: %w", err)
	}
	container, err := doc.ContainerOf(body)
	if err != nil {
		return nil, err
	}
	if err := container.AddBody(tool); err != nil {
		return nil, err
	}
	kept, err := decad.Intersect(body, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("twist-snap view cut: %w", err)
	}
	return kept, nil
}
