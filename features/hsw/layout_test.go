package hsw_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/features/hsw"
	"github.com/stretchr/testify/require"
)

func TestKnobsSitOnTheWallGrid(t *testing.T) {
	for name, p := range cases() {
		p.Count = 0
		pts, err := hsw.Layout(p)
		require.NoError(t, err, name)
		for i := range pts {
			require.InDelta(t, hsw.Pitch, nearest(i, pts), 1e-9, "%s: knob %d", name, i)
			for j := range pts {
				// Every offset between two knobs is a whole number of grid steps.
				du, dv := pts[j].U-pts[i].U, pts[j].V-pts[i].V
				if p.Orientation == hsw.PointTop {
					du, dv = dv, du
				}
				column := du / (hsw.Pitch * math.Sqrt(3) / 2)
				require.InDelta(t, math.Round(column), column, 1e-9, name)
				row := dv/hsw.Pitch - math.Abs(math.Mod(math.Round(column), 2))/2
				require.InDelta(t, math.Round(row), row, 1e-9, name)
			}
		}
	}
}

func TestKnobsStayInsideTheOutline(t *testing.T) {
	p := cases()["L with hole"]
	pts, err := hsw.Layout(p)
	require.NoError(t, err)
	// A knob reaches 10.37 mm toward a face, and the margin adds 1 mm.
	const reach = 10.37 + 1
	for _, q := range pts {
		require.True(t, q.U >= reach-1e-6 && q.V >= reach-1e-6, "%v", q)
		require.True(t, q.U <= 90-reach && q.V <= 90-reach, "%v", q)
		require.False(t, q.U > 45-reach+1.5 && q.V > 40-reach+1.5, "knob %v is in the cut corner", q)
		require.False(t, q.U < 12+reach-1.5 && q.V < 12+reach-1.5 && q.U < 22 && q.V < 22, "knob %v covers the hole", q)
	}
}

func TestRectangleCounts(t *testing.T) {
	// A flat-top knob is 23.95 mm along U and 20.74 mm along V.
	for _, c := range []struct {
		width, height float64
		want          int
	}{{24, 20.75, 1}, {24, 44.4, 2}, {44.5, 32.6, 2}, {100, 80, 12}} {
		p := hsw.DefaultParams()
		p.Outline = hsw.Rect(c.width, c.height)
		pts, err := hsw.Layout(p)
		require.NoError(t, err, "%g x %g", c.width, c.height)
		require.Equal(t, c.want, len(pts), "%g x %g", c.width, c.height)
	}
}

func TestCountSpreadsKnobs(t *testing.T) {
	p := hsw.DefaultParams()
	all, err := hsw.Layout(p)
	require.NoError(t, err)
	p.Count = 2
	pts, err := hsw.Layout(p)
	require.NoError(t, err)
	require.Len(t, pts, 2)
	for _, q := range pts {
		require.Contains(t, all, q)
	}
	require.Greater(t, nearest(0, pts), 2*hsw.Pitch)
}

func TestRefusedParams(t *testing.T) {
	for name, change := range map[string]func(*hsw.Params){
		"too small":      func(p *hsw.Params) { p.Outline = hsw.Rect(23, 80) },
		"too many":       func(p *hsw.Params) { p.Count = 17 },
		"negative gap":   func(p *hsw.Params) { p.Gap = -1 },
		"unknown drop":   func(p *hsw.Params) { p.Drop = []int{13} },
		"unknown row":    func(p *hsw.Params) { p.DropRows = []int{0} },
		"unknown column": func(p *hsw.Params) { p.DropColumns = []int{5} },
		"all dropped":    func(p *hsw.Params) { p.DropColumns = []int{1, 2, 3, 4} },
		"negative count": func(p *hsw.Params) { p.Count = -1 },
		"margin":         func(p *hsw.Params) { p.Margin = -1 },
		"two corners":    func(p *hsw.Params) { p.Outline = p.Outline[:2] },
		"not finite":     func(p *hsw.Params) { p.Outline = hsw.Rect(math.NaN(), 80) },
		"too large":      func(p *hsw.Params) { p.Outline = hsw.Rect(2000, 80) },
		"orientation":    func(p *hsw.Params) { p.Orientation = 2 },
	} {
		p := hsw.DefaultParams()
		change(&p)
		_, err := hsw.Layout(p)
		require.Error(t, err, name)
	}
}

func TestConstrainedAreas(t *testing.T) {
	for _, c := range []struct {
		name          string
		outline       []hsw.Point
		knobs         int
		rows, columns int
	}{
		{"single row", hsw.Rect(190, 24), 5, 1, 5},
		{"single column", hsw.Rect(26, 120), 5, 5, 1},
		{"one knob", hsw.Rect(28, 26), 1, 1, 1},
	} {
		all, err := hsw.Positions(hsw.Params{Outline: c.outline})
		require.NoError(t, err, c.name)
		require.Len(t, all, c.knobs, c.name)
		for i, q := range all {
			require.Equal(t, i+1, q.Number, c.name)
			require.LessOrEqual(t, q.Row, c.rows, c.name)
			require.LessOrEqual(t, q.Column, c.columns, c.name)
		}
	}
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

func TestGapInALine(t *testing.T) {
	for _, outline := range [][]hsw.Point{hsw.Rect(190, 24), hsw.Rect(26, 120)} {
		for gap, want := range [][]int{{1, 2, 3, 4, 5}, {1, 3, 5}, {1, 4}, {1, 5}, {1}} {
			require.Equal(t, want, numbers(t, hsw.Params{Outline: outline, Gap: gap}), "gap %d", gap)
		}
	}
}

func TestGapInAnArea(t *testing.T) {
	p := hsw.Params{Outline: hsw.Rect(130, 100), Gap: 1}
	kept, err := hsw.Layout(p)
	require.NoError(t, err)
	require.NotEmpty(t, kept)
	for i := range kept {
		// No two knobs sit in neighbouring cells.
		require.Greater(t, nearest(i, kept), hsw.Pitch+1)
	}
}

func TestDrop(t *testing.T) {
	row := hsw.Params{Outline: hsw.Rect(190, 24), Drop: []int{2, 4}}
	require.Equal(t, []int{1, 3, 5}, numbers(t, row))
	column := hsw.Params{Outline: hsw.Rect(26, 120), DropRows: []int{1, 5}}
	require.Equal(t, []int{2, 3, 4}, numbers(t, column))
	row = hsw.Params{Outline: hsw.Rect(190, 24), DropColumns: []int{3}}
	require.Equal(t, []int{1, 2, 4, 5}, numbers(t, row))
}

func TestCountBeyondWhatIsLeftSaysSo(t *testing.T) {
	p := hsw.Params{Outline: hsw.Rect(190, 24), Gap: 1, Count: 4}
	_, err := hsw.Layout(p)
	require.ErrorContains(t, err, "only 3 knobs can be placed (5 positions fit, 2 are dropped or skipped)")
}
