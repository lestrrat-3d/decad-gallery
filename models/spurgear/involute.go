package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a sketch coordinate in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived lengths of one gear in millimeters.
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

// readDimensions reads the derived lengths from the parameter table of doc.
func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	for _, item := range []struct {
		name string
		out  *float64
	}{
		{"pitch_radius", &d.pitch},
		{"base_radius", &d.base},
		{"root_radius", &d.root},
		{"tip_radius", &d.tip},
		{"fillet_radius", &d.fillet},
		{"backlash", &d.backlash},
	} {
		value, err := doc.Param(item.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read parameter %s: %w", item.name, err)
		}
		*item.out = value.Base()
	}
	return d, nil
}

// filletRadius returns the derived root fillet radius in millimeters.
func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) about the origin by theta radians.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// mirroredInvolute returns the involute of the base circle at radius r,
// mirrored across the X axis.
func mirroredInvolute(base, r float64) point {
	// The minimum absorbs a rounding excess at r == base.
	t := math.Tan(math.Acos(math.Min(1, base/r)))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), -(base * (sin - t*cos))}
}

// flankRotation returns the angle that turns the mirrored involute into the
// left flank of tooth zero. The backlash thins the tooth at the pitch circle.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	crossing := mirroredInvolute(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(crossing.y, crossing.x)
}

// sampleFlanks returns the left and right flanks, each ordered from radius
// start to radius tip, of a tooth turned by angle radians.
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
		// The right flank mirrors the local left flank first. The tooth angle
		// is applied afterward to each flank separately.
		left[i] = rotate(local.x, local.y, angle)
		right[i] = rotate(local.x, -local.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the two involute flanks of one tooth without backlash.
// Lengths are in millimeters, angle is in radians, and effectiveTeeth is used
// without rounding. It returns the left and then the right flank as [x, y]
// pairs, each ordered from the base circle to the tip circle, with the tooth
// axis turned by angle from +X.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, item := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch},
		{"base", base},
		{"tip", tip},
		{"effectiveTeeth", effectiveTeeth},
		{"angle", angle},
	} {
		if math.IsNaN(item.value) || math.IsInf(item.value, 0) {
			return nil, nil, fmt.Errorf("%s %v must be finite", item.name, item.value)
		}
	}
	if base <= 0 {
		return nil, nil, fmt.Errorf("base %v must be greater than 0", base)
	}
	if pitch <= base {
		return nil, nil, fmt.Errorf("pitch %v must be greater than base %v", pitch, base)
	}
	if tip <= pitch {
		return nil, nil, fmt.Errorf("tip %v must be greater than pitch %v", tip, pitch)
	}
	if effectiveTeeth <= 0 {
		return nil, nil, fmt.Errorf("effectiveTeeth %v must be greater than 0", effectiveTeeth)
	}
	if samples < 3 {
		return nil, nil, fmt.Errorf("samples %d must be at least 3", samples)
	}

	left, right := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	pairs := func(points []point) [][2]float64 {
		out := make([][2]float64, len(points))
		for i, p := range points {
			out[i] = [2]float64{p.x, p.y}
		}
		return out
	}
	return pairs(left), pairs(right), nil
}
