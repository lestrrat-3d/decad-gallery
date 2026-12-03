package swisslever

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestHairspringFlexEnds checks the ends of the flexed hairspring: the hub turns with the balance by the whole balance
// angle, and the eye, its tail and the stud do not move.
func TestHairspringFlexEnds(t *testing.T) {
	g, err := Layout(DefaultParams())
	require.NoError(t, err)
	dm := g.Spring
	half := dm.SpokeWidth / 4
	for _, theta := range []float64{-270 * deg, -90 * deg, 30 * deg, 180 * deg, 270 * deg} {
		for i := range 12 {
			a := 2 * math.Pi * float64(i) / 12
			hub := springLocal(&g, Polar(dm.HubRadius-0.5, a))
			want := g.B.Add(hub.Sub(g.B).Rot(theta))
			got := g.HairspringFlex(hub, theta)
			require.InDelta(t, 0, got.Sub(want).Len(), 1e-9, "hub point %d at θ %.0f°", i, theta/deg)

			eye := springLocal(&g, Pt{dm.EyeCenterX, dm.EyeCenterY}.Add(Polar(dm.EyeRadius-0.3, a)))
			require.InDelta(t, 0, g.HairspringFlex(eye, theta).Sub(eye).Len(), 1e-12, "eye point %d at θ %.0f°", i,
				theta/deg)
		}
		for _, y := range []float64{-0.2, dm.EyeCenterY / 2, dm.EyeCenterY} {
			for _, x := range []float64{dm.EyeCenterX - half, dm.EyeCenterX + half} {
				tail := springLocal(&g, Pt{x, y})
				require.InDelta(t, 0, g.HairspringFlex(tail, theta).Sub(tail).Len(), 1e-12, "tail (%v, %v)", x, y)
			}
		}
		require.Equal(t, g.Stud, g.HairspringFlex(g.Stud, theta), "stud at θ %.0f°", theta/deg)
	}
}

// TestHairspringFlexAlongCoil checks the turn along the coil against strip lengths summed from a midline built from
// the spring's dimensions: each section turns by θ(1 - s/L), the turn falls steadily from the hub to the eye, and a
// point across the strip turns with the midline point beside it.
func TestHairspringFlexAlongCoil(t *testing.T) {
	g, err := Layout(DefaultParams())
	require.NoError(t, err)
	dm := g.Spring
	strip := dm.SpokeWidth / 2
	pts, phis := springMidline(&g, 400)
	// 150° keeps every turn inside (-180°, 180°], where flexTurn reads it without ambiguity.
	const theta = 150 * deg
	s := 0.0
	last := math.Inf(1)
	for i, p := range pts {
		if i > 0 {
			s += p.Sub(pts[i-1]).Len()
		}
		turn := flexTurn(&g, p, theta)
		require.InDelta(t, theta*(1-s/dm.ActiveLength), turn, 2e-4, "midline sample %d at s %.2f", i, s)
		require.LessOrEqual(t, turn, last+1e-12, "midline sample %d turns more than the one before it", i)
		last = turn
		// The points 0.4 of the strip's width inward and outward of the midline turn with it.
		radial := p.Sub(g.B)
		if int(math.Floor(phis[i]/math.Pi))%2 == 0 {
			radial = p.Sub(springLocal(&g, Pt{dm.CenterOffset, 0}))
		}
		u := radial.Scale(1 / radial.Len())
		for _, k := range []float64{-0.4, 0.4} {
			across := p.Add(u.Scale(k * strip))
			require.InDelta(t, turn, flexTurn(&g, across, theta), 2e-4, "sample %d, %v of the strip across", i, k)
		}
	}
	require.InDelta(t, dm.ActiveLength, s, 0.01, "sampled midline length")
	require.InDelta(t, theta, flexTurn(&g, pts[0], theta), 1e-12, "the coil's inner end turns with the hub")
	require.InDelta(t, 0, flexTurn(&g, pts[len(pts)-1], theta), 1e-12, "the coil's outer end stays with the tail")
}

// TestHairspringFlexKeepsCoilsApart checks that the flexed drawing never lays one turn over another: at the largest
// amplitude, wound or let down, the midlines of two turns stay more than the strip's thickness apart.
func TestHairspringFlexKeepsCoilsApart(t *testing.T) {
	g, err := Layout(DefaultParams())
	require.NoError(t, err)
	strip := g.Spring.SpokeWidth / 2
	pts, phis := springMidline(&g, 200)
	for _, c := range []struct {
		theta, gap float64
	}{{-270 * deg, 0.2}, {-180 * deg, 0.5}, {180 * deg, 1.1}, {270 * deg, 1.1}} {
		moved := make([]Pt, len(pts))
		for i, p := range pts {
			moved[i] = g.HairspringFlex(p, c.theta)
		}
		least := math.Inf(1)
		for i := range moved {
			for j := i + 1; j < len(moved); j++ {
				if phis[j]-phis[i] >= 1.5*math.Pi {
					least = math.Min(least, moved[i].Sub(moved[j]).Len())
				}
			}
		}
		require.Greater(t, least-strip, c.gap, "least gap between turns at θ %.0f°", c.theta/deg)
	}
}
