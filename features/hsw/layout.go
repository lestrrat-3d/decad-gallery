package hsw

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// Point is a position in the plane the knobs stand on, in mm: U to the right and V up the wall.
type Point struct{ U, V float64 }

// Params say where knobs may go and how many to use.
type Params struct {
	// Outline is the region the knobs must stay inside, as the corners of a simple polygon in order. Rect makes one.
	Outline []Point
	// Holes are polygons inside the outline that knobs must stay out of.
	Holes [][]Point
	// Count is how many knobs to use, spread as far apart as they can be. Zero uses every knob that fits.
	Count int
	// Margin is the least distance between a knob and the outline or a hole.
	Margin float64
	// Orientation is how the wall's cells sit.
	Orientation Orientation
}

// Rect returns the outline of a width by height rectangle centred on the origin.
func Rect(width, height float64) []Point {
	w, h := width/2, height/2
	return []Point{{-w, -h}, {w, -h}, {w, h}, {-w, h}}
}

// DefaultParams returns every knob that fits a 100 by 90 mm rectangle.
func DefaultParams() Params { return Params{Outline: Rect(100, 90)} }

// Validate rejects an outline or hole with fewer than three corners, a corner that is not finite, a negative Count or
// Margin and an unknown Orientation.
func (p Params) Validate() error {
	if p.Orientation != FlatTop && p.Orientation != PointTop {
		return fmt.Errorf("hsw: unknown Orientation %d", int(p.Orientation))
	}
	if p.Count < 0 {
		return fmt.Errorf("hsw: Count must not be negative, got %d", p.Count)
	}
	if !(p.Margin >= 0) || math.IsInf(p.Margin, 0) {
		return fmt.Errorf("hsw: Margin must be zero or more, got %g", p.Margin)
	}
	for _, ring := range append([][]Point{p.Outline}, p.Holes...) {
		if len(ring) < 3 {
			return fmt.Errorf("hsw: an outline needs three or more corners, got %d", len(ring))
		}
		for _, q := range ring {
			if math.IsNaN(q.U+q.V) || math.IsInf(q.U+q.V, 0) {
				return fmt.Errorf("hsw: outline corners must be finite")
			}
		}
	}
	lo, hi := bounds(p.Outline)
	if hi.U-lo.U > maxSpan || hi.V-lo.V > maxSpan {
		return fmt.Errorf("hsw: outline must span %g mm or less each way", maxSpan)
	}
	return nil
}

// maxSpan bounds the outline's size, which bounds the search in Layout.
const maxSpan = 1000.0

// step is how finely Layout shifts the cell grid over the outline, in mm.
const step = 0.25

// Layout returns the centres of the knobs, ordered from the top row down and left to right. The centres lie on the
// wall's grid. The grid is shifted to fit as many knobs as possible inside the outline, and among equal shifts to
// centre them. It fails when no knob fits, or when fewer than Count fit.
func Layout(p Params) ([]Point, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	lo, hi := bounds(p.Outline)
	mid := Point{(lo.U + hi.U) / 2, (lo.V + hi.V) / 2}
	// The grid repeats every two columns (rows, when PointTop) one way and every Pitch the other way.
	column := Pitch * math.Sqrt(3) / 2
	periodU, periodV := 2*column, Pitch
	if p.Orientation == PointTop {
		periodU, periodV = Pitch, 2*column
	}
	// A knob's reach along U and V, which a shift that touches the outline's bounds uses.
	reachU, reachV := knobApothem*2/math.Sqrt(3), float64(knobApothem)
	if p.Orientation == PointTop {
		reachU, reachV = reachV, reachU
	}
	shifts := func(low, high, centre, period, reach float64) []float64 {
		out := []float64{centre, centre + period/2, centre + period/4, centre - period/4,
			low + reach + p.Margin, high - reach - p.Margin}
		for i := 0; float64(i)*step < period; i++ {
			out = append(out, centre+float64(i)*step)
		}
		return out
	}

	var best []Point
	bestOff := math.Inf(1)
	for _, u := range shifts(lo.U, hi.U, mid.U, periodU, reachU) {
		for _, v := range shifts(lo.V, hi.V, mid.V, periodV, reachV) {
			got := p.fitting(Point{u, v}, lo, hi)
			if len(got) < len(best) || len(got) == 0 {
				continue
			}
			var sum Point
			for _, q := range got {
				sum.U, sum.V = sum.U+q.U, sum.V+q.V
			}
			off := math.Hypot(sum.U/float64(len(got))-mid.U, sum.V/float64(len(got))-mid.V)
			if len(got) > len(best) || off < bestOff-1e-9 {
				best, bestOff = got, off
			}
		}
	}
	if len(best) == 0 {
		return nil, fmt.Errorf("hsw: no knob fits the outline; a knob is %.1f by %.1f mm", 2*reachU, 2*reachV)
	}
	if p.Count > len(best) {
		return nil, fmt.Errorf("hsw: Count is %d but only %d knobs fit", p.Count, len(best))
	}
	if p.Count > 0 {
		best = spread(best, p.Count, mid)
	}
	slices.SortFunc(best, func(a, b Point) int {
		if math.Abs(a.V-b.V) > 1e-6 {
			return cmp.Compare(b.V, a.V)
		}
		return cmp.Compare(a.U, b.U)
	})
	return best, nil
}

// fitting returns the grid cells, with one cell centred on at, whose knob lies inside the outline.
func (p Params) fitting(at Point, lo, hi Point) []Point {
	column := Pitch * math.Sqrt(3) / 2
	// Index the grid by columns i and rows j; PointTop swaps the roles of U and V.
	a0, b0, aLo, aHi, bLo, bHi := at.U, at.V, lo.U, hi.U, lo.V, hi.V
	if p.Orientation == PointTop {
		a0, b0, aLo, aHi, bLo, bHi = at.V, at.U, lo.V, hi.V, lo.U, hi.U
	}
	var out []Point
	for i := int(math.Ceil((aLo - a0) / column)); a0+float64(i)*column <= aHi; i++ {
		offset := float64(i&1) * Pitch / 2
		for j := int(math.Ceil((bLo - b0 - offset) / Pitch)); b0+offset+float64(j)*Pitch <= bHi; j++ {
			q := Point{a0 + float64(i)*column, b0 + offset + float64(j)*Pitch}
			if p.Orientation == PointTop {
				q.U, q.V = q.V, q.U
			}
			if p.fits(q) {
				out = append(out, q)
			}
		}
	}
	return out
}

// fits reports whether a knob at c, grown by Margin, lies inside the outline and outside every hole. Touching counts
// as inside.
func (p Params) fits(c Point) bool {
	const slack = 1e-6
	radius := (knobApothem + p.Margin - slack) * 2 / math.Sqrt(3)
	var hex [6]Point
	for k := range hex {
		// Corners lie 30 degrees from the face normals.
		a := p.Orientation.turn() + math.Pi/6 + float64(k)*math.Pi/3
		hex[k] = Point{c.U + radius*math.Cos(a), c.V + radius*math.Sin(a)}
	}
	if !inside(c, p.Outline) {
		return false
	}
	for _, hole := range p.Holes {
		if inside(c, hole) {
			return false
		}
	}
	for _, ring := range append([][]Point{p.Outline}, p.Holes...) {
		for i, a := range ring {
			if segmentEntersConvex(a, ring[(i+1)%len(ring)], hex[:]) {
				return false
			}
		}
	}
	return true
}

// segmentEntersConvex reports whether segment ab passes through the interior of the counter-clockwise convex polygon.
func segmentEntersConvex(a, b Point, poly []Point) bool {
	t0, t1 := 0.0, 1.0
	du, dv := b.U-a.U, b.V-a.V
	for i, q := range poly {
		r := poly[(i+1)%len(poly)]
		nu, nv := q.V-r.V, r.U-q.U // inward normal
		start := nu*(a.U-q.U) + nv*(a.V-q.V)
		rate := nu*du + nv*dv
		if rate == 0 {
			if start <= 0 {
				return false
			}
			continue
		}
		t := -start / rate
		if rate > 0 {
			t0 = math.Max(t0, t)
		} else {
			t1 = math.Min(t1, t)
		}
	}
	return t1-t0 > 1e-9
}

// inside reports whether c lies inside the polygon, by counting the edges a ray from c crosses.
func inside(c Point, ring []Point) bool {
	in := false
	for i, a := range ring {
		b := ring[(i+1)%len(ring)]
		if (a.V > c.V) != (b.V > c.V) && c.U < a.U+(c.V-a.V)*(b.U-a.U)/(b.V-a.V) {
			in = !in
		}
	}
	return in
}

// spread picks n of the knobs far apart from each other, starting with the highest one nearest the middle for a single
// knob and the highest leftmost one otherwise, so the upper knobs that hold against tipping are used first.
func spread(all []Point, n int, mid Point) []Point {
	score := func(q Point) float64 {
		if n == 1 {
			return q.V*1e4 - math.Abs(q.U-mid.U)
		}
		return q.V*1e4 - q.U
	}
	first := 0
	for i, q := range all {
		if score(q) > score(all[first]) {
			first = i
		}
	}
	chosen := []Point{all[first]}
	for len(chosen) < n {
		next, far, high := -1, -1.0, math.Inf(-1)
		for i, q := range all {
			d := math.Inf(1)
			for _, c := range chosen {
				d = math.Min(d, math.Hypot(q.U-c.U, q.V-c.V))
			}
			if d > far+1e-6 || d > far-1e-6 && q.V > high {
				next, far, high = i, d, q.V
			}
		}
		chosen = append(chosen, all[next])
	}
	return chosen
}

func bounds(ring []Point) (Point, Point) {
	lo := Point{math.Inf(1), math.Inf(1)}
	hi := Point{math.Inf(-1), math.Inf(-1)}
	for _, q := range ring {
		lo = Point{math.Min(lo.U, q.U), math.Min(lo.V, q.V)}
		hi = Point{math.Max(hi.U, q.U), math.Max(hi.V, q.V)}
	}
	return lo, hi
}
