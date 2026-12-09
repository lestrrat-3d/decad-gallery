package helicalgear

import (
	"fmt"
	"math"
	"slices"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/sketch"
)

// breakTolerance is how close, in millimeters, two outline breaks must be to count as the same break.
const breakTolerance = 1e-6

// pairing is how decad.Loft pairs the outer loops of the lower and the upper outline: the splits of each loop and
// the segment of the split upper loop that pairs with segment zero of the split lower loop.
type pairing struct {
	lower, upper []decad.LoftSplit
	offset       int
}

// pairOutlines matches the outer loop of lower to that of upper, which is the same outline turned by twist about
// the sketch origin. An embedded outline is the union of its teeth with a root circle, so its loop may start at a
// different curve once turned, and a root arc that the turn carries over the circle's seam is split there in one
// loop and not in the other. Each break (segment start) of one loop that the other lacks must lie on a root circle
// piece of the other loop, which is split at that angle; the offset then pairs the turned start of the lower loop's
// first segment. An ordinary outline is drawn tooth by tooth and pairs with no split and offset zero.
func pairOutlines(lower, upper *sketch.Profile, twist float64) (pairing, error) {
	lowerStarts, upperStarts := loopStarts(lower.Outer, 0), loopStarts(upper.Outer, -twist)
	lowerSplits, err := missingBreaks(lower.Outer, lowerStarts, upperStarts, 0)
	if err != nil {
		return pairing{}, fmt.Errorf("lower outline: %w", err)
	}
	upperSplits, err := missingBreaks(upper.Outer, upperStarts, lowerStarts, -twist)
	if err != nil {
		return pairing{}, fmt.Errorf("upper outline: %w", err)
	}
	lowerAll := splitStarts(lower.Outer, lowerStarts, lowerSplits, 0)
	upperAll := splitStarts(upper.Outer, upperStarts, upperSplits, -twist)
	if len(lowerAll) != len(upperAll) {
		return pairing{}, fmt.Errorf("outlines have %d and %d segments after splitting", len(lowerAll), len(upperAll))
	}
	offset := slices.IndexFunc(upperAll, func(q [2]float64) bool { return near(q, lowerAll[0]) })
	if offset < 0 {
		return pairing{}, fmt.Errorf("no upper segment starts at the turned start of the lower outline")
	}
	for i := range lowerAll {
		if !near(lowerAll[i], upperAll[(i+offset)%len(upperAll)]) {
			return pairing{}, fmt.Errorf("lower segment %d does not pair with an upper segment", i)
		}
	}
	return pairing{lower: lowerSplits, upper: upperSplits, offset: offset}, nil
}

// loopStarts returns the start of each edge of loop turned by turn about the origin.
func loopStarts(loop []sketch.BoundaryEdge, turn float64) [][2]float64 {
	out := make([][2]float64, len(loop))
	for i, e := range loop {
		out[i] = rotate(e.Polyline[0], turn)
	}
	return out
}

// missingBreaks returns the splits of loop (whose edge starts, turned by turn, are own) at every break of other that
// own lacks. Each such break must lie inside a root circle piece of loop.
func missingBreaks(loop []sketch.BoundaryEdge, own, other [][2]float64, turn float64) ([]decad.LoftSplit, error) {
	at := map[int][]float64{}
	for _, q := range other {
		if slices.ContainsFunc(own, func(o [2]float64) bool { return near(o, q) }) {
			continue
		}
		i, f, ok := circlePiece(loop, q, turn)
		if !ok {
			return nil, fmt.Errorf("break at (%v, %v) lies on no root circle piece", q[0], q[1])
		}
		at[i] = append(at[i], f)
	}
	var out []decad.LoftSplit
	for i, fs := range at {
		slices.Sort(fs)
		out = append(out, decad.LoftSplit{Loop: 0, Segment: i, At: fs})
	}
	slices.SortFunc(out, func(a, b decad.LoftSplit) int { return a.Segment - b.Segment })
	return out, nil
}

// circlePiece finds the root circle piece of loop that holds q (in the turned frame) strictly inside it and returns
// its index and the fraction of its parameter range at q. A circle's normalized parameter is proportional to its
// angle, and the outer loop walks it counterclockwise.
func circlePiece(loop []sketch.BoundaryEdge, q [2]float64, turn float64) (int, float64, bool) {
	for i, e := range loop {
		if _, ok := e.Entity.(*sketch.Circle); !ok || e.Reversed {
			continue
		}
		start := rotate(e.Polyline[0], turn)
		end := rotate(e.Polyline[len(e.Polyline)-1], turn)
		r := math.Hypot(start[0], start[1])
		if math.Abs(math.Hypot(q[0], q[1])-r) > breakTolerance {
			continue
		}
		span := ccw(start, end)
		into := ccw(start, q)
		if into <= 0 || into >= span {
			continue
		}
		return i, into / span, true
	}
	return 0, 0, false
}

// splitStarts returns the edge starts of loop after splits, in walk order, turned by turn.
func splitStarts(loop []sketch.BoundaryEdge, starts [][2]float64, splits []decad.LoftSplit, turn float64) [][2]float64 {
	out := make([][2]float64, 0, len(starts))
	for i, s := range starts {
		out = append(out, s)
		for _, sp := range splits {
			if sp.Segment != i {
				continue
			}
			start := rotate(loop[i].Polyline[0], turn)
			end := rotate(loop[i].Polyline[len(loop[i].Polyline)-1], turn)
			span := ccw(start, end)
			for _, f := range sp.At {
				out = append(out, rotate(start, f*span))
			}
		}
	}
	return out
}

// ccw returns the counterclockwise angle from a to b about the origin, in [0, 2π).
func ccw(a, b [2]float64) float64 {
	d := math.Atan2(b[1], b[0]) - math.Atan2(a[1], a[0])
	if d < 0 {
		d += 2 * math.Pi
	}
	return d
}

// rotate turns q counterclockwise about the origin by angle radians.
func rotate(q [2]float64, angle float64) [2]float64 {
	c, s := math.Cos(angle), math.Sin(angle)
	return [2]float64{q[0]*c - q[1]*s, q[0]*s + q[1]*c}
}

func near(a, b [2]float64) bool { return math.Hypot(a[0]-b[0], a[1]-b[1]) <= breakTolerance }
