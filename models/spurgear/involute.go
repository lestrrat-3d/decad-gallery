package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a plane-local sketch coordinate in millimeters.
type point struct {
	x, y float64
}

// dimensions holds the derived radii and lengths of one gear, in millimeters,
// as read back from the parameter table.
type dimensions struct {
	pitch, base, root, tip, fillet, backlash float64
}

// derive evaluates the parameter table of p on a scratch document and returns
// its derived dimensions. It returns zero dimensions when the table cannot be
// defined or read, which every derived-radius check then rejects.
func derive(p Params) dimensions {
	doc := decad.New()
	if err := defineParameters(doc.Params(), p); err != nil {
		return dimensions{}
	}
	d, err := readDimensions(doc)
	if err != nil {
		return dimensions{}
	}
	return d
}

// readDimensions reads the derived radii and the backlash from the document's
// parameter table, keeping each value's base magnitude in millimeters.
func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	fields := []struct {
		name string
		dst  *float64
	}{
		{"pitch_radius", &d.pitch},
		{"base_radius", &d.base},
		{"root_radius", &d.root},
		{"tip_radius", &d.tip},
		{"fillet_radius", &d.fillet},
		{"backlash", &d.backlash},
	}
	for _, f := range fields {
		v, err := doc.Param(f.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read %s: %w", f.name, err)
		}
		*f.dst = v.Base()
	}
	return d, nil
}

// rotate turns (x, y) by theta radians counter-clockwise about the origin.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

// rootContact scales a flank's base point onto the root circle. Each
// coordinate multiplies before it divides: the join compares these corners
// with the root-disc fragments bit for bit, and a precomputed ratio differs
// by one bit.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angular position of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// involutePoint evaluates the involute of the base circle at radius r, before
// any mirror or rotation. It starts at (base, 0) and winds counter-clockwise.
func involutePoint(base, r float64) point {
	t := math.Tan(math.Acos(base / r))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), base * (sin - t*cos)}
}

// flankRotation returns the angle β that turns the mirrored involute onto the
// left flank: its pitch crossing lands at π/(2·teeth) − δ, where δ =
// backlash/(2·pitch) thins the tooth by the backlash arc at the pitch circle.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	ip := involutePoint(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(-ip.y, ip.x)
}

// leftFlankPoint returns the unrotated tooth's left flank point at radius r:
// the involute mirrored across X, then turned by beta.
func leftFlankPoint(base, r, beta float64) point {
	ip := involutePoint(base, r)
	return rotate(ip.x, -ip.y, beta)
}

// sampleFlanks samples one tooth's flanks at samples radii running linearly
// from start to tip, both included, and returns the left then the right
// array, each ordered from start to tip. The involute is mirrored across X
// first and then turned by β to make the left flank; the right flank mirrors
// the left one across X. Only then are both flanks turned by angle, so the
// tooth stays symmetric about its own axis. teeth is real-valued so virtual
// tooth counts pass unrounded.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int,
	angle float64,
) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	last := samples - 1
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(last)
		if i == last {
			// Assign the tip exactly so the last sample sits on the tip circle.
			r = tip
		}
		l := leftFlankPoint(base, r, beta)
		left[i] = rotate(l.x, l.y, angle)
		right[i] = rotate(l.x, -l.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples one involute tooth without backlash and returns its
// left then right flank as plane-local [x, y] pairs in millimeters, each
// ordered from base (index 0) to tip (index samples-1).
//
// pitch, base and tip are the pitch, base and tip radii in millimeters.
// effectiveTeeth is the tooth count that sets the tooth's angular width; it
// may be non-integer (a bevel gear's virtual tooth count) and is never
// rounded. angle turns the whole tooth counter-clockwise, in radians, about
// the origin. It rejects nonfinite inputs, base <= 0, pitch <= base,
// tip <= pitch, effectiveTeeth <= 0 and samples < 3.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64,
) ([][2]float64, [][2]float64, error) {
	scalars := []struct {
		name  string
		value float64
	}{
		{"pitch", pitch},
		{"base", base},
		{"tip", tip},
		{"effectiveTeeth", effectiveTeeth},
		{"angle", angle},
	}
	for _, s := range scalars {
		if math.IsNaN(s.value) || math.IsInf(s.value, 0) {
			return nil, nil, fmt.Errorf("%s %v must be finite", s.name, s.value)
		}
	}
	if base <= 0 {
		return nil, nil, fmt.Errorf("base %v must be positive", base)
	}
	if pitch <= base {
		return nil, nil, fmt.Errorf("pitch %v must exceed base %v", pitch, base)
	}
	if tip <= pitch {
		return nil, nil, fmt.Errorf("tip %v must exceed pitch %v", tip, pitch)
	}
	if effectiveTeeth <= 0 {
		return nil, nil, fmt.Errorf("effectiveTeeth %v must be positive", effectiveTeeth)
	}
	if samples < 3 {
		return nil, nil, fmt.Errorf("samples %d must be at least 3", samples)
	}
	left, right := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	return pairs(left), pairs(right), nil
}

// pairs converts points into [x, y] pairs in the same order.
func pairs(pts []point) [][2]float64 {
	out := make([][2]float64, len(pts))
	for i, q := range pts {
		out[i] = [2]float64{q.x, q.y}
	}
	return out
}
