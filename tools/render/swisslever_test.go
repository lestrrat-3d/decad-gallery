package main

// CI: isolated-tests

import (
	"math"
	"strings"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/swisslever"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// TestSwissPresets checks the presets that need no build: the sizes of the images, the exploded layers and the parts
// table cover the movement's bodies exactly.
func TestSwissPresets(t *testing.T) {
	for name, size := range map[string][2]int{
		"hero": {1600, 900}, "index": {480, 270},
		"assembled-front": {1200, 675}, "assembled-angle": {1200, 675},
		"assembled-side": {1200, 675}, "assembled-back": {1000, 1000},
		"closeup": {1200, 675}, "exploded": {1600, 900},
	} {
		p, ok := swissleverModel().Presets[name]
		require.True(t, ok, "preset %s", name)
		require.Equal(t, size, [2]int{p.Width, p.Height}, "size of %s", name)
	}
	require.GreaterOrEqual(t, swissExplodedWidth, 1600)
	require.GreaterOrEqual(t, swissExplodedHeight, 900)

	names := map[string]struct{}{}
	for _, n := range swissBodyNames() {
		names[n] = struct{}{}
	}
	layered := map[string]struct{}{}
	for _, layer := range swissExplodedLayers {
		for _, n := range layer {
			_, known := names[n]
			require.True(t, known, "exploded layer names the unknown body %q", n)
			_, dup := layered[n]
			require.False(t, dup, "%q is in two exploded layers", n)
			layered[n] = struct{}{}
		}
	}
	require.Len(t, layered, len(names), "every body is in an exploded layer")

	shown := map[string]struct{}{}
	for _, part := range swissParts {
		p, ok := swissleverModel().Presets["part-"+part.shot]
		require.True(t, ok, "preset for part %s", part.shot)
		require.Equal(t, [2]int{480, 270}, [2]int{p.Width, p.Height})
		for _, n := range part.bodies {
			_, known := names[n]
			require.True(t, known, "part %s names the unknown body %q", part.shot, n)
			shown[n] = struct{}{}
		}
	}
	// Identical bodies share one image: six bearings, four bolts, four nuts, and the Balance Staff with the Pallet Arbor.
	for n := range names {
		if _, ok := shown[n]; ok {
			continue
		}
		twin := strings.HasSuffix(n, "Bearing") || strings.HasPrefix(n, "Bolt ") || strings.HasPrefix(n, "Nut ") ||
			n == swisslever.BalanceStaffName
		require.True(t, twin, "%q has no part image", n)
	}
}

// TestSwissExploded checks the exploded view of the real movement: every body has an offset, the layers lie in slabs
// that keep the gap, no two bodies overlap or touch, and the exploded parts fill at least 80% of the image.
func TestSwissExploded(t *testing.T) {
	b := swissBuildOK(t)
	offsets, err := b.swissExplodedOffsets()
	require.NoError(t, err)

	var names []string
	var meshes []*decad.MeshSurface
	for _, nb := range b.named {
		offset, ok := offsets[nb.Name]
		require.True(t, ok, "%s has an exploded offset", nb.Name)
		require.Zero(t, offset.X)
		require.Zero(t, offset.Y)
		mesh := b.meshes[nb.Name]
		surface, err := decad.NewMeshSurface(t.Context(), mesh)
		require.NoError(t, err)
		move, err := r3.Translation(offset)
		require.NoError(t, err)
		moved, err := surface.Transformed(t.Context(), move)
		require.NoError(t, err)
		names = append(names, nb.Name)
		meshes = append(meshes, moved)
	}
	for i := range names {
		for j := i + 1; j < len(names); j++ {
			separated, err := meshes[i].ProveFartherThan(t.Context(), meshes[j], units.Millimeters(0))
			require.NoError(t, err)
			gap := 0.0
			if !separated {
				d, err := meshes[i].Distance(t.Context(), meshes[j])
				require.NoError(t, err)
				gap = d.Lower().Base()
			}
			require.True(t, separated, "%s and %s overlap or touch in the exploded view (gap %v)", names[i], names[j], gap)
		}
	}

	// Each layer starts swissExplodedGap in front of the one behind it.
	var front float64
	for i, layer := range swissExplodedLayers {
		low, high := math.Inf(1), math.Inf(-1)
		for _, n := range layer {
			l, h := meshBounds(b.meshes[n])
			low, high = math.Min(low, l.Z+offsets[n].Z), math.Max(high, h.Z+offsets[n].Z)
		}
		if i > 0 {
			require.InDelta(t, swissExplodedGap, low-front, 1e-6, "gap before layer %d", i)
		}
		front = high
	}

	scene, err := b.explodedScene()
	require.NoError(t, err)
	spanX, spanY := projectedSpan(scene.Camera, float64(swissExplodedWidth)/swissExplodedHeight, scene.Models)
	require.GreaterOrEqual(t, math.Max(spanX, spanY), 0.8, "exploded parts fill %.2f of the width and %.2f of the height",
		spanX, spanY)
}

// TestSwissMovers checks that the animation's movers leave every body within the build backoff of where the movement
// was built, at the default state, and turn the balance group by exactly the balance angle at the swing's ends.
func TestSwissMovers(t *testing.T) {
	p := swisslever.DefaultParams()
	g, err := swisslever.Layout(p)
	require.NoError(t, err)
	built, err := g.StateAt(p.Phase)
	require.NoError(t, err)
	b := &swissBuild{movement: &swisslever.Movement{State: built}, geometry: g}
	movers, err := b.swissMovers()
	require.NoError(t, err)
	require.Len(t, movers, 13)
	end, err := g.StateAt(0.5)
	require.NoError(t, err)
	for _, m := range movers {
		require.InDelta(t, 0, m.angle(built), 3*swisslever.BuildBackoff, "%s at the built state", m.name)
		if m.name == swisslever.BalanceWheelName {
			require.InDelta(t, end.BalanceAngle-built.BalanceAngle, m.angle(end), 1e-12)
		}
	}
}

// TestSwissMotionDrive checks the drive the animation draws: the crank and its collar turn with the escape wheel in
// every frame, the wheel and the crank only ever turn clockwise and come back to their first pose after one whole turn,
// so the loop has no jump, the hairspring flexes with its hub on the balance and its eye on the stud, and the crank, its
// collar and the hairspring are not among the bodies the animation leaves out.
func TestSwissMotionDrive(t *testing.T) {
	p := swisslever.DefaultParams()
	g, err := swisslever.Layout(p)
	require.NoError(t, err)
	built, err := g.StateAt(p.Phase)
	require.NoError(t, err)
	b := &swissBuild{movement: &swisslever.Movement{State: built}, geometry: g}
	movers, err := b.swissMovers()
	require.NoError(t, err)
	byName := map[string]swissMover{}
	for _, m := range movers {
		byName[m.name] = m
	}
	wheel := byName[swisslever.EscapeWheelName]
	last := math.Inf(-1)
	for frame := range swissMotionFrames {
		now, err := swissMotionState(g, frame)
		require.NoError(t, err)
		for _, name := range []string{swisslever.WindingCrankName, swisslever.CrankCollarName} {
			m, ok := byName[name]
			require.True(t, ok, "%s turns in the animation", name)
			require.Equal(t, wheel.about, m.about, "%s turns about the escape arbor", name)
			require.Equal(t, wheel.angle(now), m.angle(now), "frame %d: %s turns with the wheel", frame, name)
		}
		// A tooth's unlock lets the wheel recoil by under half a degree; it never runs back further.
		require.Greater(t, now.WheelAngle, last-0.5*math.Pi/180, "frame %d: the wheel runs back", frame)
		last = math.Max(last, now.WheelAngle)
	}
	first, err := swissMotionState(g, 0)
	require.NoError(t, err)
	again, err := swissMotionState(g, swissMotionFrames)
	require.NoError(t, err)
	require.InDelta(t, first.WheelAngle+2*math.Pi, again.WheelAngle, 1e-9, "one loop turns the crank once")
	require.InDelta(t, first.BalanceAngle, again.BalanceAngle, 1e-9)
	require.InDelta(t, first.LeverAngle, again.LeverAngle, 1e-9)
	for _, name := range swissMotionHidden {
		require.NotContains(t, []string{swisslever.WindingCrankName, swisslever.CrankCollarName, swisslever.HairspringName},
			name, "the animation leaves out %s", name)
	}

	// A hub vertex turns with the balance, an eye vertex stays, and both keep their height.
	dm := g.Spring
	local := func(x, y float64) r3.Vec {
		q := swisslever.Pt{X: x, Y: y}.Rot(g.GammaS).Add(g.B)
		return r3.NewVec(q.X, q.Y, 20)
	}
	hub, eye := local(dm.HubRadius-0.5, 0.3), local(dm.EyeCenterX+dm.EyeRadius-0.3, dm.EyeCenterY)
	src, err := solidlens.NewMesh([]r3.Vec{hub, eye, local(0, dm.HubRadius-0.5)}, [][3]int{{0, 1, 2}})
	require.NoError(t, err)
	end, err := g.StateAt(0.5)
	require.NoError(t, err)
	got := flexedMesh{TriangleSource: src, geometry: &g, theta: end.BalanceAngle}.Vertices()
	turned := swisslever.Pt{X: hub.X, Y: hub.Y}.Sub(g.B).Rot(end.BalanceAngle).Add(g.B)
	require.InDelta(t, turned.X, got[0].X, 1e-9)
	require.InDelta(t, turned.Y, got[0].Y, 1e-9)
	require.Equal(t, eye, got[1], "the eye stays on the stud")
	for i := range got {
		require.Equal(t, 20.0, got[i].Z)
	}
}
