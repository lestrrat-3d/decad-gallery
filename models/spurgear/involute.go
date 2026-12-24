package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a planar position in sketch coordinates, in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived gear lengths in millimeters.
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

// readDimensions reads the derived lengths from the document's parameter table.
func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	for _, entry := range []struct {
		name   string
		target *float64
	}{
		{"pitch_radius", &d.pitch},
		{"base_radius", &d.base},
		{"root_radius", &d.root},
		{"tip_radius", &d.tip},
		{"fillet_radius", &d.fillet},
		{"backlash", &d.backlash},
	} {
		value, err := doc.Param(entry.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read parameter %s: %w", entry.name, err)
		}
		*entry.target = value.Base()
	}
	return d, nil
}

// filletRadius returns the root fillet radius in millimeters.
func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) counterclockwise about the origin by theta radians.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

// rootContact scales a flank's base point to the root circle. Each coordinate
// multiplies before it divides, because the helical join rejects the one-bit
// difference a precomputed ratio leaves.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the center angle of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// involute returns the point at radius on the involute of the base circle.
func involute(base, radius float64) point {
	t := math.Tan(math.Acos(base / radius))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), base * (sin - t*cos)}
}

// flankRotation returns the angle that puts the mirrored involute's pitch
// crossing at pi/(2*teeth) less the backlash thinning angle.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	crossing := involute(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(-crossing.y, crossing.x)
}

// flankHalfAngle returns the angle between the tooth axis and the left flank
// at radius.
func flankHalfAngle(p Params, d dimensions, radius float64) float64 {
	sample := involute(d.base, radius)
	left := rotate(sample.x, -sample.y, flankRotation(d.pitch, d.base, float64(p.Teeth), d.backlash))
	return math.Atan2(left.y, left.x)
}

// sampleFlanks samples one tooth's left and right flanks, in that order, from
// radius start to radius tip and turns both by angle.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		radius := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			// The interpolation can round away from the tip circle.
			radius = tip
		}
		sample := involute(base, radius)
		// Mirror first, then rotate by beta: this is the left flank of a tooth
		// centered on +X. The right flank is its mirror image, taken before
		// the tooth angle turns either side.
		local := rotate(sample.x, -sample.y, beta)
		left[i] = rotate(local.x, local.y, angle)
		right[i] = rotate(local.x, -local.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the left and right flanks of one involute tooth, in
// that order. Each array runs from the base circle to the tip circle and holds
// samples points as {x, y} in millimeters.
//
// The pitch, base and tip radii are in millimeters. The effectiveTeeth count
// may be fractional and is never rounded. The signed angle, in radians, turns
// the tooth counterclockwise from +X. The flanks carry no backlash.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64,
) ([][2]float64, [][2]float64, error) {
	for _, input := range []struct {
		name  string
		value float64
	}{
		{"pitch radius", pitch},
		{"base radius", base},
		{"tip radius", tip},
		{"effective teeth", effectiveTeeth},
		{"angle", angle},
	} {
		if !finite(input.value) {
			return nil, nil, fmt.Errorf("involute flanks: %s %v must be finite", input.name, input.value)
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

// pairs converts points to exported coordinate pairs in the same order.
func pairs(points []point) [][2]float64 {
	result := make([][2]float64, len(points))
	for i, pt := range points {
		result[i] = [2]float64{pt.x, pt.y}
	}
	return result
}

// finite reports whether value is neither NaN nor infinite.
func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
