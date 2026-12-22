package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a planar position in millimeters, in sketch coordinates.
type point struct{ x, y float64 }

// dimensions holds the derived lengths of a gear, all in millimeters.
type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

// derive evaluates the parameter table of p on a scratch document. It returns
// zero dimensions when the table cannot be written or read.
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

// filletRadius returns the root fillet radius in millimeters.
func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) counter-clockwise about the origin by theta radians.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

// rootContact scales a flank base point onto the root circle. It multiplies
// before dividing because the helical join rejects a one-bit difference.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// mirroredInvolute evaluates the involute of the base circle at radius r and
// mirrors it across X.
func mirroredInvolute(base, r float64) point {
	t := math.Tan(math.Acos(math.Min(1, base/r)))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), -(base * (sin - t*cos))}
}

// leftFlankPoint returns the left flank of tooth zero at radius r. The mirrored
// involute is turned so that it crosses the pitch circle at half the thinned
// tooth thickness.
func leftFlankPoint(pitch, base, r, teeth, backlash float64) point {
	atPitch := mirroredInvolute(base, pitch)
	delta := backlash / (2 * pitch)
	beta := math.Pi/(2*teeth) - delta - math.Atan2(atPitch.y, atPitch.x)
	sample := mirroredInvolute(base, r)
	return rotate(sample.x, sample.y, beta)
}

// sampleFlanks returns the left and right flanks of one tooth, each running from
// radius start to radius tip, turned by angle radians.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int,
	angle float64,
) ([]point, []point) {
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		local := leftFlankPoint(pitch, base, r, teeth, backlash)
		// The right flank mirrors the local left flank; only then are both
		// turned, so that each tooth stays symmetric about its own axis.
		left[i] = rotate(local.x, local.y, angle)
		right[i] = rotate(local.x, -local.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the two flanks of one full-thickness involute tooth and
// returns the left flank and then the right flank. Both run from the base circle
// to the tip circle and hold samples points as {x, y} pairs in millimeters.
// pitch, base and tip are radii in millimeters. effectiveTeeth is the possibly
// fractional tooth count that sets the tooth's angular width, and angle turns
// both flanks counter-clockwise, in radians. No backlash is applied.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64,
) ([][2]float64, [][2]float64, error) {
	for _, arg := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch},
		{"base", base},
		{"tip", tip},
		{"effective teeth", effectiveTeeth},
		{"angle", angle},
	} {
		if !finite(arg.value) {
			return nil, nil, fmt.Errorf("involute flanks: %s %v must be finite", arg.name, arg.value)
		}
	}
	switch {
	case base <= 0:
		return nil, nil, fmt.Errorf("involute flanks: base radius %v must be positive", base)
	case pitch <= base:
		return nil, nil, fmt.Errorf("involute flanks: pitch radius %v must exceed base radius %v", pitch, base)
	case tip <= pitch:
		return nil, nil, fmt.Errorf("involute flanks: tip radius %v must exceed pitch radius %v", tip, pitch)
	case effectiveTeeth <= 0:
		return nil, nil, fmt.Errorf("involute flanks: effective teeth %v must be positive", effectiveTeeth)
	case samples < 3:
		return nil, nil, fmt.Errorf("involute flanks: samples %d must be at least 3", samples)
	}
	left, right := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	return pairs(left), pairs(right), nil
}

// pairs converts points to {x, y} pairs, keeping their order.
func pairs(points []point) [][2]float64 {
	out := make([][2]float64, len(points))
	for i, pt := range points {
		out[i] = [2]float64{pt.x, pt.y}
	}
	return out
}

// finite reports whether x is neither NaN nor infinite.
func finite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}
