// Command disclock-coupons exports the printed parts of a disc lock coupon to individual STL files.
package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/disclockcoupon"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

func main() {
	p := disclockcoupon.DefaultParams()
	flag.IntVar(&p.Discs, "discs", p.Discs, "Number of discs (1 or 3)")
	flag.Float64Var(&p.RadialFit, "radial", p.RadialFit, "Disc clearance per side in mm")
	flag.Float64Var(&p.AxialFit, "axial", p.AxialFit, "Disc face clearance in mm")
	flag.Float64Var(&p.SidebarFit, "sidebar", p.SidebarFit, "Sidebar clearance per side in mm")
	flag.Float64Var(&p.GateLead, "lead", p.GateLead, "Gate mouth lead-in in mm (0.4 or 0.6)")
	out := flag.String("out", "", "Output directory")
	part := flag.String("part", "", "Export only the named part, for example Guide 1")
	flag.Parse()
	if err := run(context.Background(), p, *out, *part); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, p disclockcoupon.Params, out, only string) error {
	if out == "" {
		return fmt.Errorf("use -out to name an output directory")
	}
	kit, err := disclockcoupon.Build(ctx, disclockcoupon.NewDocument(), p)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	written := 0
	for _, part := range kit.Parts {
		if part.Name == kit.Pilot.Name || part.Name == kit.DrivePin.Name || (only != "" && only != part.Name) {
			continue
		}
		if err := writePart(ctx, out, part, part.Name == kit.Sidebar.Name); err != nil {
			return fmt.Errorf("%s: %w", part.Name, err)
		}
		written++
	}
	if written == 0 {
		return fmt.Errorf("no printed part named %q", only)
	}
	return nil
}

func writePart(ctx context.Context, dir string, part disclockcoupon.Part, bar bool) error {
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
	err = writeSTL(tmp, mesh, placement, part.Name)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}

func writeSTL(w io.Writer, mesh *decad.Mesh, placement r3.Transform, name string) error {
	triangles := mesh.Triangles()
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
	vertices := mesh.Vertices()
	for _, indices := range triangles {
		a := placement.Apply(vertices[indices[0]])
		b := placement.Apply(vertices[indices[1]])
		c := placement.Apply(vertices[indices[2]])
		normal, ok := b.Sub(a).Cross(c.Sub(a)).Normalize()
		if !ok {
			return fmt.Errorf("mesh has a degenerate triangle")
		}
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
