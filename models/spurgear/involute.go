package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a position in sketch coordinates, in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived radii, the root fillet radius and the backlash, all in millimeters.
type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

// derive evaluates the parameter table of p on a scratch document. It returns zero dimensions when the table
// cannot be written or read.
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

// rotate turns (x, y) by theta radians counter-clockwise about the origin.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

// rootContact scales a flank's base point to the root circle. It multiplies before dividing because the helical
// join rejects a one-bit coordinate difference.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// involute returns the point of the involute of the base circle at radius r.
func involute(base, r float64) point {
	t := math.Tan(math.Acos(base / r))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), base * (sin - t*cos)}
}

// flankRotation returns the angle that turns the mirrored involute into the left flank of tooth zero, so that it
// crosses the pitch circle at half the thinned tooth thickness.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	cross := involute(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(-cross.y, cross.x)
}

// sampleFlanks returns the left and right flanks of one tooth turned by angle, each ordered from radius start to
// radius tip. The involute is mirrored across X, turned by the flank rotation to give the left flank, mirrored
// again to give the right flank, and only then are both turned by angle.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		raw := involute(base, r)
		flank := rotate(raw.x, -raw.y, beta)
		left[i] = rotate(flank.x, flank.y, angle)
		right[i] = rotate(flank.x, -flank.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the left and right involute flanks of one tooth, without backlash, and returns them in
// that order. Each slice runs from the base radius to the tip radius and holds samples points in millimeters.
// pitch, base and tip are radii in millimeters, effectiveTeeth is the possibly noninteger tooth count, and angle
// turns both flanks, in radians.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, arg := range []struct {
		name  string
		value float64
	}{
		{"pitch radius", pitch},
		{"base radius", base},
		{"tip radius", tip},
		{"effective teeth", effectiveTeeth},
		{"angle", angle},
	} {
		if math.IsNaN(arg.value) || math.IsInf(arg.value, 0) {
			return nil, nil, fmt.Errorf("involute flanks: %s %v must be finite", arg.name, arg.value)
		}
	}
	if base <= 0 {
		return nil, nil, fmt.Errorf("involute flanks: base radius %v must be positive", base)
	}
	if pitch <= base {
		return nil, nil, fmt.Errorf("involute flanks: pitch radius %v must exceed base radius %v", pitch, base)
	}
	if tip <= pitch {
		return nil, nil, fmt.Errorf("involute flanks: tip radius %v must exceed pitch radius %v", tip, pitch)
	}
	if effectiveTeeth <= 0 {
		return nil, nil, fmt.Errorf("involute flanks: effective teeth %v must be positive", effectiveTeeth)
	}
	if samples < 3 {
		return nil, nil, fmt.Errorf("involute flanks: samples %d must be at least 3", samples)
	}
	left, right := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	return pairs(left), pairs(right), nil
}

// pairs converts points to coordinate pairs, keeping their order.
func pairs(points []point) [][2]float64 {
	out := make([][2]float64, len(points))
	for i, pt := range points {
		out[i] = [2]float64{pt.x, pt.y}
	}
	return out
}
