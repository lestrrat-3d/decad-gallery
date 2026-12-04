package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a planar coordinate pair in sketch (frame) coordinates, in
// millimeters.
type point struct {
	x, y float64
}

// dimensions holds the derived gear radii, root fillet radius and backlash in
// millimeters, read from the document parameter table.
type dimensions struct {
	pitch, base, root, tip, fillet, backlash float64
}

// derive evaluates the parameter table for p on a scratch document and returns
// the derived dimensions. It returns a zero dimensions value when the table
// cannot be defined or read, which the validator then rejects through its
// derived-radius limits.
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

// readDimensions reads the derived radii, fillet radius and backlash from the
// document parameter table, keeping each value in base units (millimeters).
func readDimensions(doc *decad.Document) (dimensions, error) {
	pitch, err := doc.Param("pitch_radius")
	if err != nil {
		return dimensions{}, fmt.Errorf("read parameter pitch_radius: %w", err)
	}
	base, err := doc.Param("base_radius")
	if err != nil {
		return dimensions{}, fmt.Errorf("read parameter base_radius: %w", err)
	}
	root, err := doc.Param("root_radius")
	if err != nil {
		return dimensions{}, fmt.Errorf("read parameter root_radius: %w", err)
	}
	tip, err := doc.Param("tip_radius")
	if err != nil {
		return dimensions{}, fmt.Errorf("read parameter tip_radius: %w", err)
	}
	fillet, err := doc.Param("fillet_radius")
	if err != nil {
		return dimensions{}, fmt.Errorf("read parameter fillet_radius: %w", err)
	}
	backlash, err := doc.Param("backlash")
	if err != nil {
		return dimensions{}, fmt.Errorf("read parameter backlash: %w", err)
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

// filletRadius returns the derived root fillet radius in millimeters. A
// nonpositive value means the gear gets no root fillet.
func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) by theta radians counterclockwise about the origin.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

// rootContact scales a flank base point onto the root circle. Each coordinate
// is multiplied before it is divided so that the result is bit-identical to
// the root point every profile builder computes.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle of tooth k about the gear axis, in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// mirroredInvolute evaluates the involute of the base circle at radius r and
// mirrors it across X, so it unwinds clockwise from (base, 0).
func mirroredInvolute(base, r float64) point {
	t := math.Tan(math.Acos(base / r))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), -base * (sin - t*cos)}
}

// flankRotation returns the angle beta that turns the mirrored involute into
// the left flank, so that the flank crosses the pitch circle at
// pi/(2*teeth) - backlash/(2*pitch).
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	pp := mirroredInvolute(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(pp.y, pp.x)
}

// flankHalfAngle returns the angle between the tooth axis and the left flank
// where the flank meets radius r, using the same rotation as sampleFlanks.
func flankHalfAngle(pitch, base, teeth, backlash, r float64) float64 {
	beta := flankRotation(pitch, base, teeth, backlash)
	m := mirroredInvolute(base, r)
	q := rotate(m.x, m.y, beta)
	return math.Atan2(q.y, q.x)
}

// sampleFlanks samples one tooth's involute flanks at radii running linearly
// from start to tip, both endpoints included, and returns the left then the
// right array. Both arrays run from start to tip.
//
// The order matters: the involute is mirrored across X first, then rotated by
// beta to form the left flank, and the right flank is the mirror of that left
// flank across X. Only then are both flanks turned by angle, each separately.
// teeth may be noninteger (a virtual tooth count) and is never rounded.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int,
	angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	last := samples - 1
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(last)
		if i == last {
			// Assign the tip directly so the endpoint lies on the tip circle.
			r = tip
		}
		m := mirroredInvolute(base, r)
		l := rotate(m.x, m.y, beta)
		rr := point{l.x, -l.y}
		left[i] = rotate(l.x, l.y, angle)
		right[i] = rotate(rr.x, rr.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples one tooth's involute flanks for a gear whose pitch,
// base and tip radii (millimeters) and effective tooth count are supplied by
// the caller. effectiveTeeth may be noninteger, as for a bevel gear's virtual
// tooth count, and is never rounded. No backlash is applied.
//
// Radii run linearly from base to tip in samples steps, both endpoints
// included. The flanks are then turned by angle radians about the origin.
// It returns the left flank then the right flank, each ordered base to tip.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, v := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch},
		{"base", base},
		{"tip", tip},
		{"effectiveTeeth", effectiveTeeth},
		{"angle", angle},
	} {
		if math.IsNaN(v.value) || math.IsInf(v.value, 0) {
			return nil, nil, fmt.Errorf("involute flanks: %s %g must be finite", v.name, v.value)
		}
	}
	if base <= 0 {
		return nil, nil, fmt.Errorf("involute flanks: base %g must be positive", base)
	}
	if pitch <= base {
		return nil, nil, fmt.Errorf("involute flanks: pitch %g must exceed base %g", pitch, base)
	}
	if tip <= pitch {
		return nil, nil, fmt.Errorf("involute flanks: tip %g must exceed pitch %g", tip, pitch)
	}
	if effectiveTeeth <= 0 {
		return nil, nil, fmt.Errorf("involute flanks: effectiveTeeth %g must be positive", effectiveTeeth)
	}
	if samples < 3 {
		return nil, nil, fmt.Errorf("involute flanks: samples %d must be at least 3", samples)
	}
	left, right := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	return pairs(left), pairs(right), nil
}

// pairs converts points to [2]float64 coordinate pairs in the same order.
func pairs(pts []point) [][2]float64 {
	out := make([][2]float64, len(pts))
	for i, q := range pts {
		out[i] = [2]float64{q.x, q.y}
	}
	return out
}
