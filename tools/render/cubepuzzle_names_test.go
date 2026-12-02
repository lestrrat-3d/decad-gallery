package main

// CI: isolated-tests

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
)

// TestCubeNamesMatchReadme checks that every diagram numbers its names 1 to N, points at least one callout at each
// name and no callout at an unknown number, and that the README's table under the diagram has the same rows.
func TestCubeNamesMatchReadme(t *testing.T) {
	p := cubepuzzle.DefaultParams()
	dm, err := p.Derive()
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile("../../models/cubepuzzle/README.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(readme)
	for _, d := range cubeNamesDiagrams(p, dm) {
		t.Run(d.file, func(t *testing.T) {
			pointed := map[int]bool{}
			for _, panel := range d.panels {
				for _, c := range panel.callouts {
					pointed[c.n] = true
				}
			}
			known := map[int]bool{}
			for i, name := range d.names {
				if name.n != i+1 {
					t.Errorf("name %q has number %d, want %d", name.name, name.n, i+1)
				}
				known[name.n] = true
				if !pointed[name.n] {
					t.Errorf("no callout points at %d (%s)", name.n, name.name)
				}
			}
			for n := range pointed {
				if !known[n] {
					t.Errorf("callout %d has no name", n)
				}
			}
			link := "(images/names/" + d.file + ")"
			start := strings.Index(text, link)
			if start < 0 {
				t.Fatalf("README does not show images/names/%s", d.file)
			}
			table := text[start:]
			if end := strings.Index(table[len(link):], "](images/"); end >= 0 {
				table = table[:len(link)+end]
			}
			for _, name := range d.names {
				row := fmt.Sprintf("\n| %d | %s |", name.n, name.name)
				proposed := fmt.Sprintf("\n| %d | %s (proposed) |", name.n, name.name)
				if !strings.Contains(table, row) && !strings.Contains(table, proposed) {
					t.Errorf("README table under %s has no row %q", d.file, strings.TrimSpace(row))
				}
			}
		})
	}
}

// TestSectionLoopsUnitCube cuts a unit cube at z = 0.5 and checks the cut face: one loop on the plane that holds the
// cube's middle and not a point beside the cube. Each side face is two triangles, so the cut also crosses its diagonal
// and the loop has eight points.
func TestSectionLoopsUnitCube(t *testing.T) {
	vertices := []r3.Vec{
		{}, {X: 1}, {X: 1, Y: 1}, {Y: 1},
		{Z: 1}, {X: 1, Z: 1}, {X: 1, Y: 1, Z: 1}, {Y: 1, Z: 1},
	}
	// Counter-clockwise seen from outside.
	triangles := [][3]int{
		{0, 2, 1}, {0, 3, 2}, {4, 5, 6}, {4, 6, 7},
		{0, 1, 5}, {0, 5, 4}, {1, 2, 6}, {1, 6, 5},
		{2, 3, 7}, {2, 7, 6}, {3, 0, 4}, {3, 4, 7},
	}
	mesh, err := solidlens.NewMesh(vertices, triangles)
	if err != nil {
		t.Fatal(err)
	}
	plane := solidlens.ClipPlane{Origin: r3.Vec{Z: .5}, Normal: r3.Vec{Z: 1}}
	loops := sectionLoops(mesh, plane)
	if len(loops) != 1 {
		t.Fatalf("got %d loops, want 1", len(loops))
	}
	if len(loops[0]) != 8 {
		t.Fatalf("got a loop of %d points, want 8", len(loops[0]))
	}
	for _, v := range loops[0] {
		if v.Z != .5 {
			t.Errorf("loop point %v is off the plane", v)
		}
	}
	if !insideLoops(r3.Vec{X: .5, Y: .5, Z: .5}, plane.Normal, loops) {
		t.Error("the cube's middle is outside the cut face")
	}
	if insideLoops(r3.Vec{X: 2, Y: .5, Z: .5}, plane.Normal, loops) {
		t.Error("a point beside the cube is inside the cut face")
	}
}

// TestRayTriangleSharedEdge checks that a line through the edge two triangles share meets both, and that a line
// past a triangle meets neither.
func TestRayTriangleSharedEdge(t *testing.T) {
	a, b, c, d := r3.Vec{}, r3.Vec{X: 1}, r3.Vec{X: 1, Y: 1}, r3.Vec{Y: 1}
	eye, dir := r3.Vec{X: .5, Y: .5, Z: 2}, r3.Vec{Z: -2}
	for _, tri := range [][3]r3.Vec{{a, b, c}, {a, c, d}} {
		s, ok := rayTriangle(eye, dir, tri[0], tri[1], tri[2])
		if !ok || s != 1 {
			t.Errorf("triangle %v: got s %g, hit %v; want s 1, hit", tri, s, ok)
		}
	}
	if _, ok := rayTriangle(r3.Vec{X: 2, Y: .5, Z: 2}, dir, a, b, c); ok {
		t.Error("a line past the triangle meets it")
	}
}
