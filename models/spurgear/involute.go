package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a position in sketch coordinates, in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived radii, fillet radius and backlash in millimeters.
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

// filletRadius returns the derived root fillet radius in millimeters.
func filletRadius(p Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) counter-clockwise about the origin by theta radians.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sin(theta), math.Cos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

// rootContact scales a flank base point to the root circle. It multiplies before
// dividing because the helical join rejects a one-bit coordinate difference.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// mirroredInvolute returns the involute of the base circle at radius r, mirrored
// across the X axis.
func mirroredInvolute(base, r float64) point {
	t := math.Tan(math.Acos(base / r))
	x := base * (math.Cos(t) + t*math.Sin(t))
	y := base * (math.Sin(t) - t*math.Cos(t))
	return point{x, -y}
}

// flankRotation returns the rotation beta that puts the mirrored involute's
// pitch crossing at half the thinned tooth thickness.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	crossing := mirroredInvolute(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(crossing.y, crossing.x)
}

// sampleFlanks returns the left then right flank of the tooth at angle, each
// ordered from radius start to radius tip.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		mirrored := mirroredInvolute(base, r)
		local := rotate(mirrored.x, mirrored.y, beta)
		// The right flank is mirrored before the tooth rotation, so that both
		// flanks stay symmetric about the rotated tooth axis.
		left[i] = rotate(local.x, local.y, angle)
		right[i] = rotate(local.x, -local.y, angle)
	}
	return left, right
}

// finite reports whether value is neither NaN nor infinite.
func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

// InvoluteFlanks samples the two involute flanks of one tooth, without backlash.
// The pitch, base and tip radii are in millimeters, effectiveTeeth may be a
// noninteger virtual tooth count, and angle turns the tooth counter-clockwise in
// radians. It returns the left flank and then the right flank, each as samples
// [x, y] pairs ordered from the base circle to the tip circle.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, arg := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch}, {"base", base}, {"tip", tip},
		{"effective teeth", effectiveTeeth}, {"angle", angle},
	} {
		if !finite(arg.value) {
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
		return nil, nil, fmt.Errorf("effective teeth %v must be positive", effectiveTeeth)
	}
	if samples < 3 {
		return nil, nil, fmt.Errorf("samples %d must be at least 3", samples)
	}

	left, right := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	leftPairs := make([][2]float64, samples)
	rightPairs := make([][2]float64, samples)
	for i := range samples {
		leftPairs[i] = [2]float64{left[i].x, left[i].y}
		rightPairs[i] = [2]float64{right[i].x, right[i].y}
	}
	return leftPairs, rightPairs, nil
}
