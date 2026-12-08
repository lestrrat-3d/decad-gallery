package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a position in sketch coordinates, in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived gear dimensions in millimeters: the pitch,
// base, root and tip radii, the root fillet radius, and the backlash.
type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

// derive evaluates the parameter table of p on a scratch document. It returns
// zero dimensions when the table cannot be defined or read.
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

// readDimensions reads the derived dimensions from the document parameter
// table, in base units (millimeters).
func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	entries := []struct {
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
	for _, entry := range entries {
		value, err := doc.Param(entry.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read parameter %s: %w", entry.name, err)
		}
		*entry.dst = value.Base()
	}
	return d, nil
}

// filletRadius returns the derived root fillet radius in millimeters.
func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) counter-clockwise about the origin by theta radians.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

// toothAngle returns the angle in radians of tooth k, measured from tooth zero.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// rootContact scales a flank base point onto the root circle. Each coordinate
// is multiplied before it is divided; helical joins depend on the exact bits.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// mirroredInvolute returns the involute of the base circle at radius r,
// mirrored across the X axis.
func mirroredInvolute(base, r float64) point {
	t := math.Tan(math.Acos(base / r))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), -(base * (sin - t*cos))}
}

// flankRotation returns the angle that places the mirrored involute so that it
// crosses the pitch circle at half the thinned tooth thickness.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	atPitch := mirroredInvolute(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(atPitch.y, atPitch.x)
}

// sampleFlanks samples one tooth's left and right flanks, in that order, at
// radii running linearly from start to tip, then turns both by angle. teeth may
// be noninteger and backlash thins the tooth at the pitch circle.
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
		// The right flank is the mirror of the left one across the tooth
		// axis, so the mirror must happen before the tooth is turned.
		local := rotate(mirrored.x, mirrored.y, beta)
		left[i] = rotate(local.x, local.y, angle)
		right[i] = rotate(local.x, -local.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the two involute flanks of one tooth for gears that
// are not built by this package. pitch, base and tip are radii in millimeters,
// effectiveTeeth is the real-valued tooth count (never rounded), samples is the
// number of points per flank, and angle turns the tooth in radians. No backlash
// is applied. It returns the left flank then the right flank, each ordered from
// the base circle to the tip, as (x, y) pairs.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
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
	for _, scalar := range scalars {
		if math.IsNaN(scalar.value) || math.IsInf(scalar.value, 0) {
			return nil, nil, fmt.Errorf("%s %v must be finite", scalar.name, scalar.value)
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

// pairs converts points to (x, y) arrays, keeping their order.
func pairs(points []point) [][2]float64 {
	out := make([][2]float64, len(points))
	for i, p := range points {
		out[i] = [2]float64{p.x, p.y}
	}
	return out
}
