package main

// CI: isolated-tests

import (
	"slices"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// TestCubePuzzlePresets checks what needs no build: the preset sizes, the job, the images the README shows and that
// the exploded moves keep each axis stack's parts apart along the axis.
func TestCubePuzzlePresets(t *testing.T) {
	m := cubepuzzleModel()
	require.Equal(t, "cubepuzzle", m.Name)
	require.Equal(t, "models/cubepuzzle", m.Dir)
	require.Len(t, m.Jobs, 1)
	require.Equal(t, "readme", m.Jobs[0].Shot)
	for _, view := range []string{"hero", "front", "top", "bottom", "turn", "section", "exploded", "exploded-back", "print", "spider"} {
		p, ok := m.Presets[view]
		require.True(t, ok, "preset %s", view)
		require.Equal(t, [2]int{1600, 900}, [2]int{p.Width, p.Height}, "size of %s", view)
	}

	var files []string
	for _, s := range cubeShots {
		files = append(files, s.file)
		_, err := cubeCamera(s.view)
		require.NoError(t, err, "shot %s", s.file)
		if s.file == "index.png" {
			require.Equal(t, [2]int{480, 270}, [2]int{s.width, s.height})
			continue
		}
		require.Equal(t, [2]int{1600, 900}, [2]int{s.width, s.height}, "size of %s", s.file)
	}
	for _, f := range []string{"hero.png", "index.png", "assembled-front.png", "assembled-top.png", "assembled-bottom.png",
		"turn.png", "section.png", "exploded.png", "exploded-back.png", "print.png"} {
		require.Contains(t, files, f)
	}
	var parts []string
	for _, s := range cubePartShots {
		parts = append(parts, s.file)
	}
	// The spider's part image comes from the S cube, so it is not in this list.
	require.ElementsMatch(t, []string{"corner", "edge", "center", "tile", "sleeve", "upper-hemisphere",
		"lower-hemisphere", "key", "m2x18", "m2x25", "m2-nut"}, parts)

	// The part images of the README table name the 12 distinct bodies.
	require.Len(t, parts, 11)
	require.False(t, slices.Contains(parts, "spider"))
}

// TestCubePuzzleExplodedStacks checks that, along each center axis, the exploded stack keeps the nut, sleeve, center,
// tile and bolt apart, beyond the K core and its split halves.
func TestCubePuzzleExplodedStacks(t *testing.T) {
	dm, err := cubepuzzle.DefaultParams().Derive()
	require.NoError(t, err)
	type span struct {
		name   string
		lo, hi float64 // along the axis in the assembled cube
		push   float64
	}
	spans := []span{
		{"nut", 11.2, 12.8, cubePushes.nut},
		{"sleeve", cubepuzzle.Seat, cubepuzzle.SleeveTop, cubePushes.sleeve},
		{"center", dm.CenterTubeEnd, cubepuzzle.HalfSize, cubePushes.center},
		{"tile", dm.TileUnderside, cubepuzzle.HalfSize, cubePushes.tile},
		{"bolt", cubepuzzle.SleeveTop - 2 - cubepuzzle.CenterBoltLength, cubepuzzle.SleeveTop, cubePushes.bolt},
	}
	core := dm.RK + cubePushes.half
	for i, a := range spans {
		require.Greater(t, a.lo+a.push, core, "%s clears the core", a.name)
		for _, b := range spans[i+1:] {
			apart := a.hi+a.push < b.lo+b.push || b.hi+b.push < a.lo+a.push
			require.True(t, apart, "%s and %s overlap along the axis in the exploded view", a.name, b.name)
		}
	}
}

// TestCubePuzzleTileColors checks the colour scheme: one colour for each face, and a tile's face found from its bounds.
func TestCubePuzzleTileColors(t *testing.T) {
	normals := []r3.Vec{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}}
	seen := map[[3]float64]bool{}
	for _, n := range normals {
		c := cubeTileColor(n)
		seen[[3]float64{c.R, c.G, c.B}] = true
		// A tile 11.3 x 11.3 x 2 on that face.
		center := n.Scale(27.5)
		half := r3.Vec{X: 5.65, Y: 5.65, Z: 5.65}
		low, high := center.Sub(half), center.Add(half)
		switch {
		case n.X != 0:
			low.X, high.X = center.X-1, center.X+1
		case n.Y != 0:
			low.Y, high.Y = center.Y-1, center.Y+1
		default:
			low.Z, high.Z = center.Z-1, center.Z+1
		}
		require.Equal(t, n, tileNormal(low, high))
	}
	require.Len(t, seen, 6)
}

// TestCubePuzzleExplodedClear builds the default cube and checks that the exploded keys, joint bolts and joint nuts stand
// apart from every other part's exploded bounding box: they sit on the core's axes among pieces, so any of them could
// run through a center or an edge.
func TestCubePuzzleExplodedClear(t *testing.T) {
	c, err := buildCubeMeshes(t.Context(), cubepuzzle.DefaultParams())
	require.NoError(t, err)
	type box struct{ lo, hi r3.Vec }
	boxes := make([]box, len(c.parts))
	for i, p := range c.parts {
		lo, hi := meshBoundsOf(p.mesh)
		d := p.dir.Scale(p.push)
		boxes[i] = box{lo.Add(d), hi.Add(d)}
	}
	checked := 0
	for i, p := range c.parts {
		if p.role != "key" && p.role != "jointbolt" && p.role != "jointnut" {
			continue
		}
		checked++
		for j, q := range c.parts {
			if i == j {
				continue
			}
			a, b := boxes[i], boxes[j]
			apart := a.hi.X < b.lo.X || b.hi.X < a.lo.X || a.hi.Y < b.lo.Y || b.hi.Y < a.lo.Y ||
				a.hi.Z < b.lo.Z || b.hi.Z < a.lo.Z
			require.True(t, apart, "%s and %s overlap in the exploded view", p.name, q.name)
		}
	}
	require.Equal(t, 6, checked)
}
