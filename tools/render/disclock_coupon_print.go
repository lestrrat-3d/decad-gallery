package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/disclockcoupon"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

func discLockPrintShots() map[string]renderkit.ShotFunc {
	shots := make(map[string]renderkit.ShotFunc)
	for _, choice := range []struct {
		shot  string
		apply func(*disclockcoupon.Params)
	}{
		{"print", nil},
		{"print-three", func(p *disclockcoupon.Params) { p.Discs = 3 }},
		{"print-radial-0.40", func(p *disclockcoupon.Params) { p.RadialFit = 0.40 }},
		{"print-radial-0.50", func(p *disclockcoupon.Params) { p.RadialFit = 0.50 }},
		{"print-radial-0.70", func(p *disclockcoupon.Params) { p.RadialFit = 0.70 }},
		{"print-axial-0.40", func(p *disclockcoupon.Params) { p.AxialFit = 0.40 }},
		{"print-axial-0.60", func(p *disclockcoupon.Params) { p.AxialFit = 0.60 }},
		{"print-sidebar-0.45", func(p *disclockcoupon.Params) { p.SidebarFit = 0.45 }},
		{"print-sidebar-0.75", func(p *disclockcoupon.Params) { p.SidebarFit = 0.75 }},
		{"print-lead-0.40", func(p *disclockcoupon.Params) { p.GateLead = 0.40 }},
	} {
		p := disclockcoupon.DefaultParams()
		if choice.apply != nil {
			choice.apply(&p)
		}
		shots[choice.shot] = func(ctx context.Context, opts renderkit.Options) error {
			return renderDiscLockCouponPrint(ctx, p, opts.Output)
		}
	}
	return shots
}

func renderDiscLockCouponPrint(ctx context.Context, p disclockcoupon.Params, out string) error {
	kit, err := disclockcoupon.Build(ctx, disclockcoupon.NewDocument(), p)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	for _, part := range kit.Parts {
		if part.Name == kit.Pilot.Name || part.Name == kit.DrivePin.Name {
			continue
		}
		if err := writeCouponPart(ctx, out, part, part.Name == kit.Sidebar.Name); err != nil {
			return fmt.Errorf("%s: %w", part.Name, err)
		}
	}
	return nil
}

func writeCouponPart(ctx context.Context, dir string, part disclockcoupon.Part, bar bool) error {
	box, err := part.Body.Bounds()
	if err != nil {
		return err
	}
	orient := r3.Identity()
	offset := box.Min.Scale(-1)
	if bar {
		orient, err = r3.Rotation(r3.Vec{X: 1}, units.Degrees(90))
		if err != nil {
			return err
		}
		offset = r3.Vec{X: -box.Min.X, Y: box.Max.Z, Z: -box.Min.Y}
	}
	move, err := r3.Translation(offset)
	if err != nil {
		return err
	}
	placement, err := orient.Then(move)
	if err != nil {
		return err
	}
	mesh, err := part.Body.Tessellate(ctx, units.Millimeters(0.02), decad.WithVerification(decad.VerifyAll))
	if err != nil {
		return err
	}
	path := filepath.Join(dir, strings.ReplaceAll(strings.ToLower(part.Name), " ", "-")+".stl")
	tmp, err := os.CreateTemp(dir, ".coupon-*.stl")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	err = writeCouponSTL(tmp, mesh, placement, part.Name)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}

func writeCouponSTL(w io.Writer, mesh *decad.Mesh, placement r3.Transform, name string) error {
	vertices := mesh.Vertices()
	for i, vertex := range vertices {
		p := placement.Apply(vertex)
		vertices[i] = r3.Vec{X: float64(float32(p.X)), Y: float64(float32(p.Y)), Z: float64(float32(p.Z))}
	}
	triangles := make([][3]int, 0, len(mesh.Triangles()))
	for _, triangle := range mesh.Triangles() {
		a, b, c := vertices[triangle[0]], vertices[triangle[1]], vertices[triangle[2]]
		// A tessellation sliver can vanish when its coordinates are rounded to STL precision.
		if b.Sub(a).Cross(c.Sub(a)) != (r3.Vec{}) {
			triangles = append(triangles, triangle)
		}
	}
	if uint64(len(triangles)) > math.MaxUint32 {
		return fmt.Errorf("mesh exceeds binary STL triangle limit")
	}
	out := bufio.NewWriter(w)
	var header [80]byte
	copy(header[:], name)
	if _, err := out.Write(header[:]); err != nil {
		return err
	}
	if err := binary.Write(out, binary.LittleEndian, uint32(len(triangles))); err != nil {
		return err
	}
	for _, indices := range triangles {
		a, b, c := vertices[indices[0]], vertices[indices[1]], vertices[indices[2]]
		normal := b.Sub(a).Cross(c.Sub(a))
		normal = normal.Scale(1 / normal.Len())
		var facet [50]byte
		for i, p := range []r3.Vec{normal, a, b, c} {
			binary.LittleEndian.PutUint32(facet[i*12:], math.Float32bits(float32(p.X)))
			binary.LittleEndian.PutUint32(facet[i*12+4:], math.Float32bits(float32(p.Y)))
			binary.LittleEndian.PutUint32(facet[i*12+8:], math.Float32bits(float32(p.Z)))
		}
		if _, err := out.Write(facet[:]); err != nil {
			return err
		}
	}
	return out.Flush()
}
