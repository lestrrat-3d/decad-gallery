package cubepuzzle_test

// CI: isolated-tests

import (
	"testing"
)

// A1: each corner goes in from 40 mm out along its diagonal. The other seven corners, the stacks backed out 5.5 mm and
// the core with its keys and joint fasteners are in place; the edges go in after the corners, so they are absent.
func TestCubePuzzleAssemblyCorners(t *testing.T) {
	for _, c := range pathCases(false) {
		t.Run(c.name, func(t *testing.T) {
			a := buildAssemblyAt(t, c.params, pathChords)
			for i := range a.model.Corners {
				requireCornerPath(t, a, i)
			}
		})
	}
}

// A2: each edge goes in from 40 mm out along its bisector, with all corners, the other 11 edges, the backed-out stacks
// and the core in place.
func TestCubePuzzleAssemblyEdges(t *testing.T) {
	for _, c := range pathCases(true) {
		t.Run(c.name, func(t *testing.T) {
			a := buildAssemblyAt(t, c.params, pathChords)
			for i := range a.model.Edges {
				requireEdgePath(t, a, i)
			}
		})
	}
}

// A3: each stack (center, sleeve and bolt as one rigid set) is driven home from 5.5 mm backed out, with all 20 pieces
// and the other five stacks home.
func TestCubePuzzleAssemblyStacksHome(t *testing.T) {
	for _, c := range pathCases(false) {
		t.Run(c.name, func(t *testing.T) {
			a := buildAssemblyAt(t, c.params, pathChords)
			for i := range a.model.Stacks {
				requireStackPath(t, a, i, stackBackedOut, "driven home from backed out")
			}
		})
	}
}

// A4: the center goes in last, from outside. Each stack comes from 40 mm out to home with all 20 pieces and the other
// five stacks already home. This is also the single-face service path, so the 54 tiles are in place except the moving
// center's own, which service pries out first.
func TestCubePuzzleAssemblyStackLast(t *testing.T) {
	for _, c := range pathCases(true) {
		t.Run(c.name, func(t *testing.T) {
			a := buildAssemblyAt(t, c.params, fitChords)
			for i := range a.model.Stacks {
				requireStackPath(t, a, i, stackStart, "last, from outside")
			}
		})
	}
}
