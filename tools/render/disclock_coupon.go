package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/disclockcoupon"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
)

func discLockCouponModel() renderkit.Model {
	shots := discLockPrintShots()
	shots["readme"] = readmeShot(renderDiscLockCoupon)
	return renderkit.Model{
		Name:  "disclockcoupon",
		Dir:   "models/disclockcoupon",
		Shots: shots,
		Jobs:  []renderkit.Job{{Shot: "readme", Out: "images"}},
	}
}

func renderDiscLockCoupon(ctx context.Context, out string) error {
	p := disclockcoupon.DefaultParams()
	p.Discs = 3
	kit, err := disclockcoupon.Build(ctx, disclockcoupon.NewDocument(), p)
	if err != nil {
		return err
	}

	var assembled, exploded []solidlens.Model
	for i, part := range kit.Parts {
		mesh, err := part.Body.Tessellate(ctx, units.Millimeters(0.035), decad.WithVerification(decad.VerifyAll))
		if err != nil {
			return fmt.Errorf("tessellate %s: %w", part.Name, err)
		}
		color := couponPartColor(part.Name)
		if part.Name != kit.WrongDial.Name {
			assembled = append(assembled, renderkit.PartModel(mesh, color))
		}
		shift := r3.Vec{Z: 20 * float64(i)}
		switch part.Name {
		case kit.Sidebar.Name:
			shift = r3.Vec{X: 57, Z: 40}
		case kit.Pilot.Name:
			shift = r3.Vec{X: -53, Z: 55}
		case kit.DrivePin.Name:
			shift = r3.Vec{X: -43, Z: 59}
		case kit.WrongDial.Name:
			shift.Z -= 20
		}
		move, err := r3.Translation(shift)
		if err != nil {
			return err
		}
		exploded = append(exploded, renderkit.PartModel(renderkit.TransformedMesh{TriangleSource: mesh, Transform: move}, color))
		if part.Name == "Guide 2" || part.Name == "Guide 3" || part.Name == "Separator 2" {
			continue
		}
		name := strings.ReplaceAll(strings.ToLower(part.Name), " ", "-")
		angle := r3.Vec{X: 110, Y: -115, Z: 110}
		if part.Name == kit.Sidebar.Name || strings.HasPrefix(part.Name, "Steel") {
			angle = r3.Vec{X: 55, Y: -160, Z: 42}
		}
		scene := couponScene([]solidlens.Model{renderkit.PartModel(mesh, color)}, angle)
		if err := renderkit.RenderPNG(ctx, filepath.Join(out, "parts", name+".png"), scene, 480, 270); err != nil {
			return err
		}
	}
	for _, view := range []struct {
		name          string
		models        []solidlens.Model
		direction     r3.Vec
		width, height int
	}{
		{"hero", assembled, r3.Vec{X: 140, Y: -115, Z: 100}, 1600, 900},
		{"index", assembled, r3.Vec{X: 140, Y: -115, Z: 100}, 480, 270},
		{"back", assembled, r3.Vec{X: -140, Y: 115, Z: 100}, 1600, 900},
		{"exploded", exploded, r3.Vec{X: 115, Y: -330, Z: 100}, 1600, 900},
	} {
		scene := couponScene(view.models, view.direction)
		if err := renderkit.RenderPNG(ctx, filepath.Join(out, view.name+".png"), scene, view.width, view.height); err != nil {
			return err
		}
	}
	return nil
}

func couponScene(models []solidlens.Model, direction r3.Vec) solidlens.Scene {
	target := r3.Vec{}
	for _, model := range models {
		vertices := model.Mesh.Vertices()
		for _, vertex := range vertices {
			target = target.Add(vertex.Scale(1 / float64(len(models)*len(vertices))))
		}
	}
	camera := solidlens.Camera{
		Position: target.Add(direction), Target: target, Up: r3.Vec{Z: 1}, FOV: 35,
	}
	return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9.0, 0.08), models)
}

func couponPartColor(name string) solidlens.Color {
	switch {
	case strings.HasPrefix(name, "Disc"):
		return solidlens.RGB(0.23, 0.67, 0.59)
	case name == "Sidebar":
		return solidlens.RGB(0.94, 0.49, 0.17)
	case strings.HasSuffix(name, "dial"):
		return solidlens.RGB(0.18, 0.45, 0.78)
	case strings.HasPrefix(name, "Steel"):
		return solidlens.RGB(0.69, 0.72, 0.76)
	default:
		return solidlens.RGB(0.48, 0.52, 0.61)
	}
}
