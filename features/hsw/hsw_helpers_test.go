package hsw_test

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/features/hsw"
	"github.com/stretchr/testify/require"
)

// cases covers both orientations, a chosen count, a margin and an outline with a corner cut out and a hole.
func cases() map[string]hsw.Params {
	pointed := hsw.DefaultParams()
	pointed.Orientation = hsw.PointTop
	two := hsw.DefaultParams()
	two.Count = 2
	ell := hsw.Params{
		Outline: []hsw.Point{{U: 0, V: 0}, {U: 90, V: 0}, {U: 90, V: 40}, {U: 45, V: 40}, {U: 45, V: 90}, {U: 0, V: 90}},
		Holes:   [][]hsw.Point{{{U: 2, V: 2}, {U: 12, V: 2}, {U: 12, V: 12}, {U: 2, V: 12}}},
		Margin:  1,
	}
	return map[string]hsw.Params{"default": hsw.DefaultParams(), "point top": pointed, "two": two, "L with hole": ell}
}

func build(t *testing.T, p hsw.Params) (*decad.Document, *hsw.Demo) {
	t.Helper()
	doc := decad.New()
	d, err := hsw.BuildDemo(t.Context(), doc, p, hsw.DefaultThickness)
	require.NoError(t, err)
	return doc, d
}

// nearest returns the distance from a to the closest other point.
func nearest(a int, pts []hsw.Point) float64 {
	best := math.Inf(1)
	for i, q := range pts {
		if i != a {
			best = math.Min(best, math.Hypot(q.U-pts[a].U, q.V-pts[a].V))
		}
	}
	return best
}

// numbers returns the position numbers of the knobs Layout keeps.
func numbers(t *testing.T, p hsw.Params) []int {
	t.Helper()
	all, err := hsw.Positions(p)
	require.NoError(t, err)
	kept, err := hsw.Layout(p)
	require.NoError(t, err)
	var out []int
	for _, q := range all {
		for _, k := range kept {
			if k == q.At {
				out = append(out, q.Number)
			}
		}
	}
	return out
}
