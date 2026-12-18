package mechanicalnand_test

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/mechanicalnand"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func bounds(t *testing.T, b *decad.Body) decad.Box {
	t.Helper()
	box, err := b.Bounds()
	require.NoError(t, err)
	return box
}

func section(t *testing.T, b *decad.Body, z float64) decad.SectionOutline {
	t.Helper()
	f, err := r3.NewFrame(r3.Vec{Z: z}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	require.NoError(t, err)
	s, err := b.SectionOutline(t.Context(), f, units.Millimeters(.01))
	require.NoError(t, err)
	return s
}

func checkGate(t *testing.T, m *mechanicalnand.Model, reverse bool, state int) {
	t.Helper()
	forward := func(b *decad.Body) float64 {
		box := bounds(t, b)
		if reverse {
			return 60 - box.Min.Y
		}
		return box.Max.Y
	}
	endA, endB := forward(m.A), forward(m.B)
	require.InDelta(t, 28-8*(state>>1), endA, 1e-6)
	require.InDelta(t, 28-8*(state&1), endB, 1e-6)
	require.InDelta(t, []float64{90, 90, 90, 82}[state], forward(m.Output), 1e-6)
	require.InDelta(t, .5, forward(m.Output)-61.5-max(endA, endB), 1e-6)
	outMesh, err := m.Output.Tessellate(t.Context(), units.Millimeters(.01), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
	for _, s := range []struct {
		slide, key *decad.Body
		w, l       float64
	}{
		{m.A, m.KeyA, 6.8, 22}, {m.B, m.KeyB, 6.8, 22}, {m.Output, m.KeyOut, 12.8, 38},
	} {
		slide, key := bounds(t, s.slide), bounds(t, s.key)
		require.InDelta(t, 6.5, key.Max.Z-key.Min.Z, 1e-6)
		require.InDelta(t, 6, slide.Max.Z-slide.Min.Z, 1e-6)
		require.Less(t, key.Min.Z, slide.Min.Z)
		require.Greater(t, key.Max.Z, slide.Max.Z)
		// A closed hole must surround the key at the top, middle and bottom, leaving
		// an unobstructed insertion path before the lid is clamped down.
		for _, z := range []float64{.65, 3.5, 6.35} {
			ss := section(t, s.slide, z)
			regions, err := ss.Regions(t.Context())
			require.NoError(t, err)
			require.Equal(t, 1, len(regions))
			found := false
			for _, loop := range regions[0].Holes {
				x0, x1, y0, y1 := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
				for _, v := range loop {
					x0 = min(x0, v.X)
					x1 = max(x1, v.X)
					y0 = min(y0, v.Y)
					y1 = max(y1, v.Y)
				}
				if x0 >= key.Min.X || x1 <= key.Max.X || y0 >= key.Min.Y || y1 <= key.Max.Y {
					continue
				}
				require.InDelta(t, s.w, x1-x0, 1e-6)
				require.InDelta(t, s.l, y1-y0, 1e-6)
				for _, v := range loop {
					require.Less(t, min(v.X-x0, x1-v.X, v.Y-y0, y1-v.Y), 1e-6)
				}
				found = true
			}
			require.True(t, found, "missing closed slot around key at z=%g", z)
			gap, err := ss.Clearance(section(t, s.key, z))
			require.NoError(t, err)
			require.False(t, gap.Overlaps)
			require.GreaterOrEqual(t, gap.Lower().Base(), .35)
		}
		if s.slide != m.Output && forward(s.slide) == max(endA, endB) {
			mesh, err := s.slide.Tessellate(t.Context(), units.Millimeters(.01), decad.WithVerification(decad.VerifyAll))
			require.NoError(t, err)
			y, dy := slide.Max.Y, -.5
			if reverse {
				y, dy = slide.Min.Y, .5
			}
			for _, x := range []float64{slide.Min.X + 2, slide.Max.X - 2} {
				pt := r3.Vec{X: x, Y: y, Z: 3}
				requireSurface(t, mesh, r3.Vec{}, pt)
				requireSurface(t, outMesh, r3.Vec{Y: dy}, pt)
			}
		}
	}
	// The rubber must stay in tension after the working contact gap closes.
	band := bounds(t, m.Band)
	require.Greater(t, band.Max.Y-band.Min.Y-.5, 11.)
	for _, b := range []*decad.Body{m.KeyOut, m.Output} {
		gap, err := section(t, m.Band, 3.5).Clearance(section(t, b, 3.5))
		require.NoError(t, err)
		require.False(t, gap.Overlaps)
		require.InDelta(t, .5, gap.Lower().Base(), .03)
	}
}

// checkStack follows each actual shank through the sectioned parts. The key is
// taller than the slide, so tightening a frame bolt cannot clamp a slider.
func checkStack(t *testing.T, doc *decad.Document, gates []*mechanicalnand.Model, link *decad.Body) {
	t.Helper()
	groups := map[string][]*decad.Body{}
	names := map[*decad.Body]string{}
	for _, g := range doc.Root().Children() {
		groups[g.Name()] = g.Bodies()
		for _, b := range g.Bodies() {
			names[b] = g.Name()
		}
	}
	type joint struct {
		top, spacer, base *decad.Body
		x, y              float64
	}
	var joints []joint
	for _, m := range gates {
		require.Equal(t, "Plates", names[m.Bed])
		require.Equal(t, "Plates", names[m.Lid])
		require.Equal(t, "Inputs", names[m.A])
		require.Equal(t, "Inputs", names[m.B])
		require.Equal(t, "Outputs", names[m.Output])
		require.Equal(t, "Returns", names[m.Band])
		for _, key := range []*decad.Body{m.KeyA, m.KeyB, m.KeyOut} {
			require.Equal(t, "Keys", names[key])
			b := bounds(t, key)
			joints = append(joints, joint{m.Lid, key, m.Bed, (b.Min.X + b.Max.X) / 2, (b.Min.Y + b.Max.Y) / 2})
		}
	}
	if link != nil {
		require.Equal(t, "Couplings", names[link])
		b := bounds(t, link)
		y := (b.Min.Y + b.Max.Y) / 2
		joints = append(joints, joint{link, nil, gates[0].Output, 0, y}, joint{link, nil, gates[1].B, 32, y})
	}
	for _, name := range []string{"Bolts", "Nuts"} {
		require.Equal(t, len(joints), len(groups[name]))
	}
	for _, j := range joints {
		find := func(name string) *decad.Body {
			for _, body := range groups[name] {
				b := bounds(t, body)
				if math.Abs((b.Min.X+b.Max.X)/2-j.x) < .01 && math.Abs((b.Min.Y+b.Max.Y)/2-j.y) < .01 {
					return body
				}
			}
			t.Fatalf("no %s at %g,%g", name, j.x, j.y)
			return nil
		}
		bolt, nut := find("Bolts"), find("Nuts")
		bb, nb := bounds(t, bolt), bounds(t, nut)
		top, base := bounds(t, j.top), bounds(t, j.base)
		require.InDelta(t, top.Max.Z, bb.Max.Z, .002)
		require.InDelta(t, base.Min.Z+.2, nb.Min.Z, .002)
		require.InDelta(t, base.Min.Z+1.8, nb.Max.Z, .002)
		// Closing the .5 stack allowance puts the tip inside the open pocket,
		// through the nut seated against the pocket floor.
		require.Greater(t, bb.Min.Z-.5, base.Min.Z)
		require.Less(t, bb.Min.Z-.5, base.Min.Z+.4)
		check := func(host, hardware *decad.Body, z, r float64) {
			h := section(t, host, z)
			part := section(t, hardware, z)
			cl, err := h.Clearance(part)
			require.NoError(t, err)
			require.False(t, cl.Overlaps, "overlap at (%g,%g,%g)", j.x, j.y, z)
			require.Greater(t, cl.Lower().Base(), .1)
			// Inspect the bore, not just separation between disjoint bodies.
			regions, err := h.Regions(t.Context())
			require.NoError(t, err)
			require.Equal(t, 1, len(regions))
			found := false
			for _, loop := range regions[0].Holes {
				near, far := math.Inf(1), 0.
				for _, p := range loop {
					d := math.Hypot(p.X-j.x, p.Y-j.y)
					near = min(near, d)
					far = max(far, d)
				}
				if math.Abs(far-r) < .025 && near > r*.85 {
					found = true
				}
			}
			require.True(t, found, "missing pocket r=%g at %g,%g,%g", r, j.x, j.y, z)
		}
		check(j.top, bolt, top.Max.Z-1, 2.2)
		check(j.top, bolt, top.Min.Z+1, 1.3)
		if j.spacer != nil {
			check(j.spacer, bolt, 3.5, 1.3)
		}
		check(j.base, bolt, base.Max.Z-1, 1.3)
		check(j.base, nut, base.Min.Z+1, 2.51)
	}
}

// checkCarriage moves the two captured ends and the link by the same translation.
// Use half-millimetre steps including the loaded endpoints and check the actual
// slot sections against fixed keys. Their straight walls make the longitudinal
// margins linear between samples.
func checkCarriage(t *testing.T, pair *mechanicalnand.Pair, y float64) {
	t.Helper()
	a, b := pair.First, pair.Second
	link := bounds(t, pair.Link)
	linkMesh, err := pair.Link.Tessellate(t.Context(), units.Millimeters(.01), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
	for _, joint := range []struct {
		slide, key *decad.Body
		x          float64
	}{
		{a.Output, a.KeyOut, 0}, {b.B, b.KeyB, 32},
	} {
		mesh, err := joint.slide.Tessellate(t.Context(), units.Millimeters(.01), decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err)
		// Check actual bearing surfaces on both sides of the bolt, after seating the bar.
		for _, dx := range []float64{-3, 3} {
			pt := r3.Vec{X: joint.x + dx, Y: y, Z: 6.5}
			requireSurface(t, mesh, r3.Vec{}, pt)
			requireSurface(t, linkMesh, r3.Vec{Z: -.5}, pt)
		}
		slide := section(t, joint.slide, 3.5)
		fixed := section(t, joint.key, 3.5)
		moved := slide
		moved.Loops = make([][]r3.Vec, len(slide.Loops))
		for i, l := range slide.Loops {
			moved.Loops[i] = make([]r3.Vec, len(l))
		}
		for k := range 17 {
			target := 75.5 + float64(k)/2
			dy := target - y
			for i, l := range slide.Loops {
				for j, pt := range l {
					moved.Loops[i][j] = pt.Add(r3.Vec{Y: dy})
				}
			}
			gap, err := moved.Clearance(fixed)
			require.NoError(t, err)
			require.False(t, gap.Overlaps)
			require.Greater(t, gap.Lower().Base(), .35)
			require.Greater(t, link.Min.Y+dy-bounds(t, a.Lid).Max.Y, 10.)
		}
	}
}
