package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a position in sketch coordinates, in millimeters.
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

// rotate turns (x, y) counter-clockwise by theta radians about the origin.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sin(theta), math.Cos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

// rootContact scales a flank base point to the root circle. The multiplication
// precedes the division so the coordinates keep the same rounding everywhere.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the rotation of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// involutePoint returns the point of the involute of the base circle at radius.
func involutePoint(base, radius float64) point {
	t := math.Tan(math.Acos(base / radius))
	return point{
		base * (math.Cos(t) + t*math.Sin(t)),
		base * (math.Sin(t) - t*math.Cos(t)),
	}
}

// flankRotation returns the angle that turns the mirrored involute into the
// left flank, so that it crosses the pitch circle at half the thinned tooth.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	atPitch := involutePoint(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(-atPitch.y, atPitch.x)
}

// leftFlankPoint returns the left flank of the tooth on the X axis at radius.
// The involute is mirrored across X first and rotated second.
func leftFlankPoint(base, radius, beta float64) point {
	sample := involutePoint(base, radius)
	return rotate(sample.x, -sample.y, beta)
}

// sampleFlanks returns the left and right flanks, in that order, of a tooth
// centered at angle. Both run from radius start to radius tip.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		radius := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			radius = tip
		}
		local := leftFlankPoint(base, radius, beta)
		left[i] = rotate(local.x, local.y, angle)
		right[i] = rotate(local.x, -local.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the two involute flanks of one tooth without backlash.
// The pitch, base and tip arguments are radii in millimeters, effectiveTeeth is
// the possibly fractional tooth count, and angle is the signed tooth axis angle
// in radians, measured from the X axis. It returns the left flank and then the
// right flank, each holding samples points ordered from the base circle to the
// tip circle.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, arg := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch},
		{"base", base},
		{"tip", tip},
		{"effectiveTeeth", effectiveTeeth},
		{"angle", angle},
	} {
		if math.IsNaN(arg.value) || math.IsInf(arg.value, 0) {
			return nil, nil, fmt.Errorf("%s %v must be finite", arg.name, arg.value)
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
	pairs := func(points []point) [][2]float64 {
		out := make([][2]float64, len(points))
		for i, pt := range points {
			out[i] = [2]float64{pt.x, pt.y}
		}
		return out
	}
	return pairs(left), pairs(right), nil
}
