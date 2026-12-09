package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/disclock"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// renderDiscLockPrint writes one binary STL per printed part of the lock, each turned so its print direction points
// up (+Z) and set on the bed at Z = 0.
func renderDiscLockPrint(ctx context.Context, out string) error {
	kit, err := disclock.Build(ctx, disclock.NewDocument(), disclock.DefaultParams())
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	for _, part := range kit.Parts {
		if part.PrintUp == (r3.Vec{}) {
			continue
		}
		placement, err := printPlacement(part.Body, part.PrintUp)
		if err != nil {
			return fmt.Errorf("%s: %w", part.Name, err)
		}
		if err := writePrintPart(ctx, out, part, placement); err != nil {
			return fmt.Errorf("%s: %w", part.Name, err)
		}
	}
	return nil
}

// printSize returns the size of body's bounding box once placement turns it.
func printSize(body *decad.Body, placement r3.Transform) (r3.Vec, error) {
	box, err := body.Bounds()
	if err != nil {
		return r3.Vec{}, err
	}
	hi := r3.Vec{X: math.Inf(-1), Y: math.Inf(-1), Z: math.Inf(-1)}
	for _, x := range []float64{box.Min.X, box.Max.X} {
		for _, y := range []float64{box.Min.Y, box.Max.Y} {
			for _, z := range []float64{box.Min.Z, box.Max.Z} {
				p := placement.Apply(r3.Vec{X: x, Y: y, Z: z})
				hi = r3.Vec{X: math.Max(hi.X, p.X), Y: math.Max(hi.Y, p.Y), Z: math.Max(hi.Z, p.Z)}
			}
		}
	}
	return hi, nil
}

// printPlacement turns body so up points along +Z and moves its bounds to start at the origin.
func printPlacement(body *decad.Body, up r3.Vec) (r3.Transform, error) {
	orient := r3.Identity()
	var err error
	switch up {
	case r3.Vec{Z: 1}:
	case r3.Vec{Y: 1}:
		orient, err = r3.Rotation(r3.Vec{X: 1}, units.Degrees(90))
	case r3.Vec{Y: -1}:
		orient, err = r3.Rotation(r3.Vec{X: 1}, units.Degrees(-90))
	case r3.Vec{X: 1}:
		orient, err = r3.Rotation(r3.Vec{Y: 1}, units.Degrees(-90))
	default:
		return r3.Transform{}, fmt.Errorf("no print turn for %v", up)
	}
	if err != nil {
		return r3.Transform{}, err
	}
	box, err := body.Bounds()
	if err != nil {
		return r3.Transform{}, err
	}
	lo := r3.Vec{X: math.Inf(1), Y: math.Inf(1), Z: math.Inf(1)}
	for _, x := range []float64{box.Min.X, box.Max.X} {
		for _, y := range []float64{box.Min.Y, box.Max.Y} {
			for _, z := range []float64{box.Min.Z, box.Max.Z} {
				p := orient.Apply(r3.Vec{X: x, Y: y, Z: z})
				lo = r3.Vec{X: math.Min(lo.X, p.X), Y: math.Min(lo.Y, p.Y), Z: math.Min(lo.Z, p.Z)}
			}
		}
	}
	move, err := r3.Translation(lo.Scale(-1))
	if err != nil {
		return r3.Transform{}, err
	}
	return orient.Then(move)
}

// printTolerance is the chord tolerance in mm of the exported print meshes: the tolerance the model's print check
// reads. The housing halves hold faceted meshes whose bound is about 0.0205 mm, so a finer tolerance is refused.
const printTolerance = 0.03

// writePrintPart writes part's mesh, moved by placement, to <dir>/<part name>.stl.
func writePrintPart(ctx context.Context, dir string, part disclock.Part, placement r3.Transform) error {
	mesh, err := part.Body.Tessellate(ctx, units.Millimeters(printTolerance), decad.WithVerification(decad.VerifyAll))
	if err != nil {
		return err
	}
	path := filepath.Join(dir, strings.ReplaceAll(strings.ToLower(part.Name), " ", "-")+".stl")
	tmp, err := os.CreateTemp(dir, ".disclock-*.stl")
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
	vertices, triangles, err := stlTriangles(mesh, placement)
	if err != nil {
		return err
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

// stlTriangles places mesh, rounds its vertices to STL's float32 precision and returns a closed mesh again. Rounding
// can merge two vertices, which collapses a triangle that is dropped, or lay a thin sliver flat; a flat triangle is
// dropped and the triangle across its long edge is split at its middle vertex, so every edge keeps its partner.
func stlTriangles(mesh *decad.Mesh, placement r3.Transform) ([]r3.Vec, [][3]int, error) {
	var vertices []r3.Vec
	index := map[r3.Vec]int{}
	canon := make([]int, len(mesh.Vertices()))
	for i, vertex := range mesh.Vertices() {
		p := placement.Apply(vertex)
		p = r3.Vec{X: float64(float32(p.X)), Y: float64(float32(p.Y)), Z: float64(float32(p.Z))}
		k, ok := index[p]
		if !ok {
			k = len(vertices)
			index[p] = k
			vertices = append(vertices, p)
		}
		canon[i] = k
	}
	var triangles [][3]int
	for _, t := range mesh.Triangles() {
		a, b, c := canon[t[0]], canon[t[1]], canon[t[2]]
		if a != b && b != c && c != a {
			triangles = append(triangles, [3]int{a, b, c})
		}
	}
	flat := func(t [3]int) bool {
		a, b, c := vertices[t[0]], vertices[t[1]], vertices[t[2]]
		return b.Sub(a).Cross(c.Sub(a)) == (r3.Vec{})
	}
	for pass := 0; ; pass++ {
		// A run of slivers along one line unwinds by one triangle a pass.
		if pass > 10000 {
			return nil, nil, errors.New("flat STL triangles do not resolve")
		}
		edges := make(map[[2]int]int, 3*len(triangles))
		for i, t := range triangles {
			for k := range 3 {
				edges[[2]int{t[k], t[(k+1)%3]}] = i
			}
		}
		dead := make([]bool, len(triangles))
		var added [][3]int
		changed := false
		for i, t := range triangles {
			if dead[i] || !flat(t) {
				continue
			}
			// The long edge runs from p to q; m lies between them.
			k := 0
			for j := 1; j < 3; j++ {
				if vertices[t[(j+1)%3]].Sub(vertices[t[j]]).Len() > vertices[t[(k+1)%3]].Sub(vertices[t[k]]).Len() {
					k = j
				}
			}
			p, q, m := t[k], t[(k+1)%3], t[(k+2)%3]
			n, ok := edges[[2]int{q, p}]
			if !ok || dead[n] {
				continue
			}
			x := triangles[n][0] + triangles[n][1] + triangles[n][2] - p - q
			dead[i], dead[n] = true, true
			added = append(added, [3]int{q, m, x}, [3]int{m, p, x})
			changed = true
		}
		if !changed {
			for _, t := range triangles {
				if flat(t) {
					return nil, nil, errors.New("a flat STL triangle has no neighbour to split")
				}
			}
			return vertices, triangles, nil
		}
		kept := added
		for i, t := range triangles {
			if !dead[i] {
				kept = append(kept, t)
			}
		}
		triangles = kept
	}
}
