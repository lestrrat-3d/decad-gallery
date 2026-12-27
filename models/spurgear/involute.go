package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a position in sketch coordinates, in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived lengths of a gear, in millimeters.
type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

// derive evaluates the parameter table of p on a scratch document. It returns
// the zero value when the table cannot be written or read.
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
	for _, item := range []struct {
		name string
		dst  *float64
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
		*item.dst = value.Base()
	}
	return d, nil
}

// filletRadius returns the derived root fillet radius in millimeters.
func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) counter-clockwise by theta radians about the origin.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

// rootContact scales a flank's base point to the root circle. It multiplies
// before dividing: the helical join rejects a one-bit coordinate difference.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// mirroredInvolute returns the point of the involute of the base circle at
// radius r, mirrored across X.
func mirroredInvolute(base, r float64) point {
	t := math.Tan(math.Acos(base / r))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), -(base * (sin - t*cos))}
}

// flankRotation returns the angle that turns the mirrored involute into the
// left flank of the tooth centered on X.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	at := mirroredInvolute(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(at.y, at.x)
}

// sampleFlanks returns the left and right flank samples, each running from the
// radius start to the radius tip, turned by angle.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		m := mirroredInvolute(base, r)
		// The right flank mirrors the rotated left flank before the tooth angle is applied.
		local := rotate(m.x, m.y, beta)
		left[i] = rotate(local.x, local.y, angle)
		right[i] = rotate(local.x, -local.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the two flanks of a tooth centered at angle (radians)
// and returns the left then the right flank, each ordered from the base circle
// to the tip circle. pitch, base and tip are radii in millimeters.
// effectiveTeeth may be fractional. No backlash is applied.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, item := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch},
		{"base", base},
		{"tip", tip},
		{"effective teeth", effectiveTeeth},
		{"angle", angle},
	} {
		if !finite(item.value) {
			return nil, nil, fmt.Errorf("%s %v must be finite", item.name, item.value)
		}
	}
	if base <= 0 {
		return nil, nil, fmt.Errorf("base radius %v must be positive", base)
	}
	if pitch <= base {
		return nil, nil, fmt.Errorf("pitch radius %v must exceed base radius %v", pitch, base)
	}
	if tip <= pitch {
		return nil, nil, fmt.Errorf("tip radius %v must exceed pitch radius %v", tip, pitch)
	}
	if effectiveTeeth <= 0 {
		return nil, nil, fmt.Errorf("effective teeth %v must be positive", effectiveTeeth)
	}
	if samples < 3 {
		return nil, nil, fmt.Errorf("samples %d must be at least 3", samples)
	}
	left, right := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	return pairs(left), pairs(right), nil
}

func pairs(points []point) [][2]float64 {
	out := make([][2]float64, len(points))
	for i, p := range points {
		out[i] = [2]float64{p.x, p.y}
	}
	return out
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
