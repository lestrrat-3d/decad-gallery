package bevelgear_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/models/bevelgear"
	"github.com/lestrrat-3d/sketch"
	"github.com/stretchr/testify/require"
)

// TestRootFilletToothProfile draws every route of the straight member's tooth sketch and requires each fully
// constrained: the radial-flank tooth with a root fillet, the radial-flank tooth whose fillet does not fit, and the
// embedded-flank tooth.
func TestRootFilletToothProfile(t *testing.T) {
	embedded := bevelgear.DefaultParams()
	embedded.Teeth, embedded.MateTeeth = 60, 60
	unfitted := bevelgear.DefaultParams() // base circle 20.598 above the sketch root, but the fillet's foot is above it
	for _, tc := range []struct {
		name  string
		p     bevelgear.Params
		edges int
	}{
		{"radial_filleted", filletPinion(), 10},
		{"radial_fillet_does_not_fit", unfitted, 6},
		{"embedded_flank", embedded, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			world := sketch.NewWorld()
			s, profile, err := bevelgear.BuildFilletedToothProfileForTest(t.Context(), world, tc.p)
			require.NoError(t, err)
			requireFullyConstrained(t, s)
			require.True(t, profile.Valid)
			require.Empty(t, profile.Holes)
			require.Len(t, profile.Outer, tc.edges)
		})
	}
}

// TestRootFilletShape reads the solved fillet of the fan pinion's heel section. The back-cone origin is the apex of
// the virtual spur gear, whose blank root radius is R_d. Each side holds a radial flank line from T1 up to the base
// circle, a fillet arc of radius 0.38 m tangent to it at T1, a run-out line tangent to the arc at T3 that crosses the
// root cone's outline in the sketch plane at about 10 degrees, and the tooth's own root arc, which ends 0.024 mm
// inside that outline.
func TestRootFilletShape(t *testing.T) {
	p := filletPinion()
	band, err := p.ToothBand()
	require.NoError(t, err)
	require.InDelta(t, 0.76, band.RootFillet, 1e-12)
	gamma := math.Atan2(float64(p.Teeth), float64(p.MateTeeth))
	pitch := p.Module * float64(p.Teeth) / (2 * math.Cos(gamma))
	blankRoot := pitch - 1.25*p.Module
	base := pitch * math.Cos(p.PressureAngle)
	// outline is where the root cone cuts the sketch plane at the angle of (x, y) from the tooth's centre line, which
	// points along -X: the radius r whose point lies on the cone of half angle rootAngle about the shaft.
	coneDist := p.Module * math.Hypot(float64(p.Teeth), float64(p.MateTeeth)) / 2
	rootAngle := gamma - math.Atan(1.25*p.Module/coneDist)
	outline := func(x, y float64) float64 {
		c, sn := -x/math.Hypot(x, y), math.Abs(y)/math.Hypot(x, y)
		tan := math.Tan(rootAngle)
		return tan * coneDist / math.Cos(gamma) / (math.Hypot(c*math.Cos(gamma), sn) + tan*c*math.Sin(gamma))
	}
	require.InDelta(t, blankRoot, outline(-1, 0), 1e-9, "on the centre line the outline is the blank's root radius")

	world := sketch.NewWorld()
	s, profile, err := bevelgear.BuildFilletedToothProfileForTest(t.Context(), world, p)
	require.NoError(t, err)
	requireFullyConstrained(t, s)

	var fillets, others []*sketch.Arc
	var flanks, runouts []*sketch.Line
	for _, edge := range profile.Outer {
		switch e := edge.Entity.(type) {
		case *sketch.Arc:
			if math.Abs(e.R()-band.RootFillet) < 1e-6 {
				fillets = append(fillets, e)
				continue
			}
			others = append(others, e)
		case *sketch.Line:
			a, b := e.Start, e.End
			if math.Abs(a.X()*b.Y()-a.Y()*b.X()) < 1e-6 {
				flanks = append(flanks, e)
				continue
			}
			runouts = append(runouts, e)
		}
	}
	require.Len(t, fillets, 2)
	require.Len(t, flanks, 2)
	require.Len(t, runouts, 2)
	require.Len(t, others, 2, "the tip arc and the root arc")
	var rootArc *sketch.Arc
	for _, a := range others {
		if a.R() < pitch {
			rootArc = a
		}
	}
	require.NotNil(t, rootArc)

	for _, flank := range flanks {
		// T1 lies on the radial line through the origin, below the base circle, where the line ends.
		tip := math.Max(math.Hypot(flank.Start.X(), flank.Start.Y()), math.Hypot(flank.End.X(), flank.End.Y()))
		require.InDelta(t, base, tip, 1e-6)
	}
	for _, runout := range runouts {
		// The run-out leaves the arc tangentially at T3, which lies above the blank's root, and ends on the root arc.
		var arc *sketch.Arc
		var t3, d *sketch.Point
		for _, f := range fillets {
			for _, end := range []*sketch.Point{runout.Start, runout.End} {
				if math.Hypot(end.X()-f.Start.X(), end.Y()-f.Start.Y()) < 1e-9 ||
					math.Hypot(end.X()-f.End.X(), end.Y()-f.End.Y()) < 1e-9 {
					arc, t3 = f, end
				}
			}
		}
		require.NotNil(t, arc)
		d = runout.Start
		if d == t3 {
			d = runout.End
		}
		require.InDelta(t, rootArc.R(), math.Hypot(d.X(), d.Y()), 1e-9)
		require.InDelta(t, outline(d.X(), d.Y())-0.012*p.Module, rootArc.R(), 1e-6, "the root arc ends inside the outline")
		dx, dy := d.X()-t3.X(), d.Y()-t3.Y()
		length := math.Hypot(dx, dy)
		radial := (t3.X() - arc.Center.X()) / arc.R()
		radialY := (t3.Y() - arc.Center.Y()) / arc.R()
		require.InDelta(t, 0, (dx*radial+dy*radialY)/length, 1e-9, "run-out is tangent to the fillet arc at T3")
		require.Greater(t, math.Hypot(t3.X(), t3.Y()), outline(t3.X(), t3.Y()), "T3 lies above the root cone")
		// Bisect the run-out for the point on the outline, then measure the angle between the line and the outline.
		lo, hi := 0.0, length
		for range 60 {
			mid := (lo + hi) / 2
			x, y := t3.X()+mid*dx/length, t3.Y()+mid*dy/length
			if math.Hypot(x, y) > outline(x, y) {
				lo = mid
				continue
			}
			hi = mid
		}
		require.Less(t, lo, length-1e-9, "the run-out crosses the outline before it ends")
		x, y := t3.X()+lo*dx/length, t3.Y()+lo*dy/length
		r, phi := math.Hypot(x, y), math.Atan2(y, x)
		const step = 1e-5
		at := func(a float64) (float64, float64) {
			q := outline(math.Cos(a), math.Sin(a))
			return q * math.Cos(a), q * math.Sin(a)
		}
		x0, y0 := at(phi - step)
		x1, y1 := at(phi + step)
		cos := math.Abs((x1-x0)*dx+(y1-y0)*dy) / (math.Hypot(x1-x0, y1-y0) * length)
		require.InDelta(t, outline(x, y), r, 1e-9)
		require.InDelta(t, 10.0, math.Acos(cos)*180/math.Pi, 1.5, "crease at the root cone")
	}
}
