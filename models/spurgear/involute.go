package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a sketch-plane coordinate pair in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived radii, root fillet radius and backlash, all in millimeters.
type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

// derive evaluates the parameter table of p on a scratch document. It returns a
// zero dimensions value when the table cannot be written or read.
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

// readDimensions reads the derived dimensions from the parameter table of doc.
func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	for _, entry := range []struct {
		name   string
		target *float64
	}{
		{name: "pitch_radius", target: &d.pitch},
		{name: "base_radius", target: &d.base},
		{name: "root_radius", target: &d.root},
		{name: "tip_radius", target: &d.tip},
		{name: "fillet_radius", target: &d.fillet},
		{name: "backlash", target: &d.backlash},
	} {
		value, err := doc.Param(entry.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read parameter %s: %w", entry.name, err)
		}
		*entry.target = value.Base()
	}
	return d, nil
}

// rotate turns (x, y) by theta radians counter-clockwise about the origin.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x: x*cos - y*sin, y: x*sin + y*cos}
}

// rootContact scales a flank base point onto the root circle. It multiplies
// before dividing: the helical join rejects the one-bit difference otherwise.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle in radians of tooth k about the gear axis.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// involutePoint returns the point at radius r on the involute of the base circle.
func involutePoint(base, r float64) point {
	t := math.Tan(math.Acos(base / r))
	sin, cos := math.Sincos(t)
	return point{x: base * (cos + t*sin), y: base * (sin - t*cos)}
}

// leftFlankPoint returns the left flank point at radius r of the tooth centered on +X.
func leftFlankPoint(pitch, base, r, teeth, backlash float64) point {
	atPitch := involutePoint(base, pitch)
	// The involute is mirrored across X first, then turned so that the mirrored
	// flank crosses the pitch circle at half the thinned tooth thickness.
	delta := backlash / (2 * pitch)
	beta := math.Pi/(2*teeth) - delta - math.Atan2(-atPitch.y, atPitch.x)
	sample := involutePoint(base, r)
	return rotate(sample.x, -sample.y, beta)
}

// sampleFlanks returns the left and right flanks of the tooth at angle, each with
// samples points running from radius start to radius tip.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip // keep the endpoint free of interpolation rounding
		}
		local := leftFlankPoint(pitch, base, r, teeth, backlash)
		// The right flank is the X mirror of the local left flank, taken before
		// the tooth rotation so that both sides turn the same way.
		left[i] = rotate(local.x, local.y, angle)
		right[i] = rotate(local.x, -local.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the two involute flanks of one tooth without backlash.
//
// pitch, base and tip are radii in millimeters. effectiveTeeth is the tooth
// count used for the angular tooth thickness and need not be an integer. angle
// is the signed angle in radians of the tooth axis measured from +X. The first
// result is the left flank (the counter-clockwise side of the tooth axis) and
// the second is the right flank. Both hold samples [x, y] pairs in millimeters,
// ordered from the base circle to the tip circle, at evenly spaced radii.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, argument := range []struct {
		name  string
		value float64
	}{
		{name: "pitch", value: pitch},
		{name: "base", value: base},
		{name: "tip", value: tip},
		{name: "effectiveTeeth", value: effectiveTeeth},
		{name: "angle", value: angle},
	} {
		if !finite(argument.value) {
			return nil, nil, fmt.Errorf("%s %v must be finite", argument.name, argument.value)
		}
	}
	if base <= 0 {
		return nil, nil, fmt.Errorf("base %v must be greater than 0", base)
	}
	if pitch <= base {
		return nil, nil, fmt.Errorf("pitch %v must exceed base %v", pitch, base)
	}
	if tip <= pitch {
		return nil, nil, fmt.Errorf("tip %v must exceed pitch %v", tip, pitch)
	}
	if effectiveTeeth <= 0 {
		return nil, nil, fmt.Errorf("effectiveTeeth %v must be greater than 0", effectiveTeeth)
	}
	if samples < 3 {
		return nil, nil, fmt.Errorf("samples %d must be at least 3", samples)
	}
	left, right := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	return pairs(left), pairs(right), nil
}

// pairs converts points to [x, y] pairs, keeping their order.
func pairs(points []point) [][2]float64 {
	out := make([][2]float64, len(points))
	for i, p := range points {
		out[i] = [2]float64{p.x, p.y}
	}
	return out
}

// finite reports whether v is neither NaN nor infinite.
func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
