package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a planar coordinate pair in sketch (placement frame) coordinates,
// in millimeters.
type point struct {
	x, y float64
}

// dimensions holds the derived gear radii and the backlash in millimeters,
// read back from the parameter table so that validation and construction use
// the same expressions.
type dimensions struct {
	pitch, base, root, tip, fillet, backlash float64
}

// derive evaluates the Parameter table for p on a scratch document and
// returns the derived dimensions. It returns a zero dimensions value when the
// table cannot be written or read; validate then rejects the zero radii.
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
// parameter table, keeping each value in base units (millimeters).
func readDimensions(doc *decad.Document) (dimensions, error) {
	pitch, err := doc.Param("pitch_radius")
	if err != nil {
		return dimensions{}, fmt.Errorf("read pitch_radius: %w", err)
	}
	base, err := doc.Param("base_radius")
	if err != nil {
		return dimensions{}, fmt.Errorf("read base_radius: %w", err)
	}
	root, err := doc.Param("root_radius")
	if err != nil {
		return dimensions{}, fmt.Errorf("read root_radius: %w", err)
	}
	tip, err := doc.Param("tip_radius")
	if err != nil {
		return dimensions{}, fmt.Errorf("read tip_radius: %w", err)
	}
	fillet, err := doc.Param("fillet_radius")
	if err != nil {
		return dimensions{}, fmt.Errorf("read fillet_radius: %w", err)
	}
	backlash, err := doc.Param("backlash")
	if err != nil {
		return dimensions{}, fmt.Errorf("read backlash: %w", err)
	}
	return dimensions{
		pitch:    pitch.Base(),
		base:     base.Base(),
		root:     root.Base(),
		tip:      tip.Base(),
		fillet:   fillet.Base(),
		backlash: backlash.Base(),
	}, nil
}

// filletRadius returns the root fillet radius in millimeters. A nonpositive
// value means the gear gets no root fillet.
func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) counter-clockwise by theta radians about the origin.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

// rootContact scales a flank's base point radially onto the root circle.
// Each coordinate is multiplied by the root radius before dividing by the
// base radius; a precomputed ratio differs by one bit, which the helical
// join rejects.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle in radians of tooth k about the gear axis,
// measured counter-clockwise from the frame's U axis.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// involutePoint evaluates the involute of the base circle at radius r. The
// roll angle is tan(acos(base/r)); the ratio is clamped to 1 so a radius equal
// to the base radius yields the start point (base, 0).
func involutePoint(base, r float64) point {
	t := math.Tan(math.Acos(math.Min(1, base/r)))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), base * (sin - t*cos)}
}

// mirroredInvolute evaluates the involute at radius r mirrored across the X
// axis (Y negated), which is the orientation the left flank is built from.
func mirroredInvolute(base, r float64) point {
	ip := involutePoint(base, r)
	return point{ip.x, -ip.y}
}

// flankRotation returns β, the angle that turns the mirrored involute so it
// crosses the pitch circle at π/(2·teeth) − δ, where δ = backlash/(2·pitch).
// A positive backlash thins the tooth; a negative one thickens it.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	delta := backlash / (2 * pitch)
	pp := mirroredInvolute(base, pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(pp.y, pp.x)
}

// flankHalfAngle returns h(r), the angle between the tooth axis and the left
// flank at radius r, using the same mirror and rotation as sampleFlanks.
func flankHalfAngle(pitch, base, teeth, backlash, r float64) float64 {
	m := mirroredInvolute(base, r)
	left := rotate(m.x, m.y, flankRotation(pitch, base, teeth, backlash))
	return math.Atan2(left.y, left.x)
}

// sampleFlanks samples one tooth's flanks and returns the left then the right
// array. Both arrays run from radius start to radius tip, linear in radius,
// with samples entries each; the last sample radius is set to tip exactly so
// the endpoint is preserved.
//
// Order matters: each involute sample is mirrored across X, turned by β to
// give the left flank, mirrored across X again to give the right flank, and
// only then are both flanks turned by angle. teeth is real-valued so callers
// may pass a virtual tooth count.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	last := samples - 1
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(last)
		if i == last {
			r = tip
		}
		m := mirroredInvolute(base, r)
		l := rotate(m.x, m.y, beta)
		left[i] = rotate(l.x, l.y, angle)
		right[i] = rotate(l.x, -l.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples one involute tooth with caller-supplied pitch, base
// and tip radii in millimeters, a real-valued effectiveTeeth (never rounded,
// so a bevel gear's virtual tooth count works), samples points per flank and a
// signed rotation angle in radians about the origin. It applies no backlash.
//
// It returns the left flank then the right flank. Each array holds samples
// [x, y] points running from the base circle to the tip circle, both
// endpoints included. Before rotation by angle the left flank crosses the
// pitch circle at +π/(2·effectiveTeeth) and the right flank at the mirror
// angle.
//
// It rejects nonfinite scalars, base <= 0, pitch <= base, tip <= pitch,
// effectiveTeeth <= 0 and samples < 3.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int, angle float64) ([][2]float64, [][2]float64, error) {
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
	return toPairs(left), toPairs(right), nil
}

// toPairs converts points to [x, y] pairs, keeping their order.
func toPairs(pts []point) [][2]float64 {
	out := make([][2]float64, len(pts))
	for i, pt := range pts {
		out[i] = [2]float64{pt.x, pt.y}
	}
	return out
}
