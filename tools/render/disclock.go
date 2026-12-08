package main

import (
	"context"
	"fmt"
	"math"
	"path/filepath"
	"strings"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/disclock"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
)

func discLockModel() renderkit.Model {
	return renderkit.Model{
		Name: "disclock",
		Dir:  "models/disclock",
		Shots: map[string]renderkit.ShotFunc{
			"readme": readmeShot(renderDiscLock),
			"print": func(ctx context.Context, opts renderkit.Options) error {
				return renderDiscLockPrint(ctx, opts.Output)
			},
		},
		Jobs: []renderkit.Job{{Shot: "readme", Out: "images"}},
	}
}

// discLockScene holds a built kit and its tessellated parts.
type discLockScene struct {
	kit    *disclock.Kit
	meshes map[*decad.Body]*decad.Mesh
}

func newDiscLockScene(ctx context.Context, p disclock.Params) (*discLockScene, error) {
	kit, err := disclock.Build(ctx, disclock.NewDocument(), p)
	if err != nil {
		return nil, err
	}
	s := &discLockScene{kit: kit, meshes: map[*decad.Body]*decad.Mesh{}}
	for _, part := range kit.Parts {
		mesh, err := part.Body.Tessellate(ctx, units.Millimeters(0.035), decad.WithVerification(decad.VerifyAll))
		if err != nil {
			return nil, fmt.Errorf("tessellate %s: %w", part.Name, err)
		}
		s.meshes[part.Body] = mesh
	}
	return s, nil
}

// models places every part in pose p, moved further by shift, and clipped by clip when it is set.
func (s *discLockScene) models(p disclock.Pose, shift func(disclock.Part) r3.Vec, skip func(disclock.Part) bool,
	clip *solidlens.ClipPlane) ([]solidlens.Model, error) {
	var models []solidlens.Model
	for _, part := range s.kit.Parts {
		if skip != nil && skip(part) {
			continue
		}
		// The section only turns parts about the lock axis, so the plane normal to it removes the same parts.
		if clip != nil && renderkit.ClipRemovesAll(s.meshes[part.Body], *clip) {
			continue
		}
		t, err := s.kit.Transform(part, p)
		if err != nil {
			return nil, err
		}
		if shift != nil {
			move, err := r3.Translation(shift(part))
			if err != nil {
				return nil, err
			}
			if t, err = t.Then(move); err != nil {
				return nil, err
			}
		}
		color := discLockColor(part.Name)
		m := renderkit.PartModel(renderkit.TransformedMesh{TriangleSource: s.meshes[part.Body], Transform: t}, color)
		if clip != nil {
			m = capped(m, color, *clip)
		}
		models = append(models, m)
	}
	return models, nil
}

func renderDiscLock(ctx context.Context, out string) error {
	right, err := newDiscLockScene(ctx, disclock.DefaultParams())
	if err != nil {
		return err
	}
	home := right.kit.PoseAt(0, false)
	assembled, err := right.models(home, nil, nil, nil)
	if err != nil {
		return err
	}
	exploded, err := right.models(home, discLockExplode, nil, nil)
	if err != nil {
		return err
	}
	opened, err := right.models(right.kit.PoseAt(200, true), nil, nil, nil)
	if err != nil {
		return err
	}
	inside, err := right.models(home, nil, func(p disclock.Part) bool {
		return p.Name == "Front housing half" || strings.HasPrefix(p.Name, "Bolt")
	}, nil)
	if err != nil {
		return err
	}
	for _, view := range []struct {
		name          string
		models        []solidlens.Model
		direction, up r3.Vec
		width, height int
	}{
		{"hero", assembled, r3.Vec{X: 140, Y: -160, Z: 90}, r3.Vec{Z: 1}, 1600, 900},
		{"index", assembled, r3.Vec{X: 140, Y: -160, Z: 90}, r3.Vec{Z: 1}, 480, 270},
		{"back", assembled, r3.Vec{X: -140, Y: 160, Z: 60}, r3.Vec{Z: 1}, 1600, 900},
		{"inside", inside, r3.Vec{X: 60, Y: 220, Z: 40}, r3.Vec{Z: 1}, 1600, 900},
		{"open", opened, r3.Vec{X: 140, Y: -160, Z: 90}, r3.Vec{Z: 1}, 1600, 900},
		{"exploded", exploded, r3.Vec{X: 400, Y: 90, Z: 60}, r3.Vec{Y: 1}, 1600, 900},
	} {
		scene := discLockFrame(view.models, view.direction, view.up)
		if err := renderkit.RenderPNG(ctx, filepath.Join(out, view.name+".png"), scene, view.width, view.height); err != nil {
			return err
		}
	}

	if err := renderDiscLockParts(ctx, right, filepath.Join(out, "parts")); err != nil {
		return err
	}
	if err := renderPrintBed(ctx, right, out); err != nil {
		return err
	}

	// Sections through the middle disc, seen from the key side.
	plane := solidlens.ClipPlane{Origin: solidlens.Vec{Z: 16.45}, Normal: solidlens.Vec{Z: -1}}
	noShackle := func(p disclock.Part) bool { return p.Name == "Shackle" }
	open, err := right.models(right.kit.PoseAt(disclockOpenSection, false), nil, noShackle, &plane)
	if err != nil {
		return err
	}
	wrongParams := disclock.DefaultParams()
	wrongParams.KeyCuts[1] = 75
	wrong, err := newDiscLockScene(ctx, wrongParams)
	if err != nil {
		return err
	}
	held, err := wrong.models(wrong.kit.PoseAt(disclockOpenSection, false), nil, noShackle, &plane)
	if err != nil {
		return err
	}
	for name, models := range map[string][]solidlens.Model{"section-open": open, "section-held": held} {
		camera := solidlens.Camera{
			Position: r3.Vec{Z: -200}, Target: r3.Vec{Z: 16.45}, Up: r3.Vec{Y: 1}, FOV: 20,
		}
		scene := renderkit.Scene(camera, models)
		if err := renderkit.RenderPNG(ctx, filepath.Join(out, name+".png"), scene, 1200, 1000); err != nil {
			return err
		}
	}
	return nil
}

// disclockOpenSection is the key turn shown in the open section: 20 degrees of carrier turn.
const disclockOpenSection = 115

func discLockExplode(p disclock.Part) r3.Vec {
	switch {
	case p.Name == "Front housing half":
		return r3.Vec{Y: 80}
	case p.Name == "Back housing half":
		return r3.Vec{Y: -80}
	case strings.HasPrefix(p.Name, "Bolt"):
		return r3.Vec{Y: 130}
	case strings.HasPrefix(p.Name, "Nut"):
		return r3.Vec{Y: -120}
	case p.Name == "Key":
		return r3.Vec{Z: -50}
	case p.Name == "Disc 1":
		return r3.Vec{Z: 25}
	case p.Name == "Separator 1":
		return r3.Vec{Z: 42}
	case p.Name == "Disc 2":
		return r3.Vec{Z: 59}
	case p.Name == "Separator 2":
		return r3.Vec{Z: 76}
	case p.Name == "Disc 3":
		return r3.Vec{Z: 93}
	case p.Name == "Rear cap":
		return r3.Vec{Z: 115}
	case p.Name == "Sidebar":
		return r3.Vec{Y: 40}
	case p.Name == "Shackle":
		return r3.Vec{Z: 140}
	}
	return r3.Vec{}
}

func discLockFrame(models []solidlens.Model, direction, up r3.Vec) solidlens.Scene {
	target := r3.Vec{}
	count := 0
	for _, model := range models {
		for _, vertex := range model.Mesh.Vertices() {
			target = target.Add(vertex)
			count++
		}
	}
	target = target.Scale(1 / float64(count))
	camera := solidlens.Camera{Position: target.Add(direction), Target: target, Up: up, FOV: 35}
	return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9.0, 0.06), models)
}

func discLockColor(name string) solidlens.Color {
	switch {
	case strings.HasPrefix(name, "Disc"):
		return solidlens.RGB(0.23, 0.67, 0.59)
	case name == "Sidebar":
		return solidlens.RGB(0.94, 0.49, 0.17)
	case name == "Key":
		return solidlens.RGB(0.85, 0.68, 0.25)
	case name == "Carrier" || name == "Rear cap":
		return solidlens.RGB(0.18, 0.45, 0.78)
	case strings.HasPrefix(name, "Separator"):
		return solidlens.RGB(0.80, 0.80, 0.84)
	case name == "Shackle" || strings.HasPrefix(name, "Bolt") || strings.HasPrefix(name, "Nut"):
		return solidlens.RGB(0.69, 0.72, 0.76)
	default:
		return solidlens.RGB(0.48, 0.52, 0.61)
	}
}

// discLockPartImages names the image of each distinct part. The second separator is a copy of the first, and the
// bolts and nuts are copies of the first of each.
var discLockPartImages = map[string]string{
	"Back housing half": "back-housing-half", "Front housing half": "front-housing-half", "Carrier": "carrier",
	"Disc 1": "disc-1", "Disc 2": "disc-2", "Disc 3": "disc-3", "Separator 1": "separator", "Rear cap": "rear-cap",
	"Sidebar": "sidebar", "Key": "key", "Shackle": "shackle", "Bolt 1": "bolt", "Nut 1": "nut",
}

// renderDiscLockParts renders each distinct part alone, as it sits in the lock, seen from the key side.
func renderDiscLockParts(ctx context.Context, s *discLockScene, dir string) error {
	for _, part := range s.kit.Parts {
		name, ok := discLockPartImages[part.Name]
		if !ok {
			continue
		}
		model := renderkit.PartModel(s.meshes[part.Body], discLockColor(part.Name))
		scene := discLockFrame([]solidlens.Model{model}, r3.Vec{X: 120, Y: -140, Z: -110}, r3.Vec{Z: 1})
		if err := renderkit.RenderPNG(ctx, filepath.Join(dir, name+".png"), scene, 800, 450); err != nil {
			return fmt.Errorf("%s: %w", part.Name, err)
		}
	}
	return nil
}

// renderPrintBed renders every printed part of s set on the bed in its print orientation, laid out in rows, to
// <dir>/print-bed.png, and the shackle alone on its flat, seen along its legs, to <dir>/shackle-print.png.
func renderPrintBed(ctx context.Context, s *discLockScene, dir string) error {
	const bedWidth, gap = 240.0, 10.0
	var models []solidlens.Model
	var x, y, row float64
	for _, part := range s.kit.Parts {
		if part.PrintUp == (r3.Vec{}) {
			continue
		}
		placement, err := printPlacement(part.Body, part.PrintUp)
		if err != nil {
			return fmt.Errorf("%s: %w", part.Name, err)
		}
		size, err := printSize(part.Body, placement)
		if err != nil {
			return fmt.Errorf("%s: %w", part.Name, err)
		}
		if x > 0 && x+size.X > bedWidth {
			x, y, row = 0, y+row+gap, 0
		}
		move, err := r3.Translation(r3.Vec{X: x, Y: y})
		if err != nil {
			return err
		}
		t, err := placement.Then(move)
		if err != nil {
			return err
		}
		models = append(models, renderkit.PartModel(renderkit.TransformedMesh{TriangleSource: s.meshes[part.Body],
			Transform: t}, discLockColor(part.Name)))
		x, row = x+size.X+gap, math.Max(row, size.Y)
		if part.Name == s.kit.Shackle.Name {
			shackle := []solidlens.Model{renderkit.PartModel(renderkit.TransformedMesh{
				TriangleSource: s.meshes[part.Body], Transform: placement}, discLockColor(part.Name))}
			scene := discLockFrame(shackle, r3.Vec{X: 50, Y: 200, Z: 35}, r3.Vec{Z: 1})
			if err := renderkit.RenderPNG(ctx, filepath.Join(dir, "shackle-print.png"), scene, 1600, 900); err != nil {
				return err
			}
		}
	}
	scene := discLockFrame(models, r3.Vec{X: 60, Y: -260, Z: 300}, r3.Vec{Z: 1})
	return renderkit.RenderPNG(ctx, filepath.Join(dir, "print-bed.png"), scene, 1600, 900)
}
