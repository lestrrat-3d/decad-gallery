package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a sketch coordinate in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived radii and lengths of a gear, in millimeters.
type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

// readDimensions reads the derived dimensions from the document's parameter table.
func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	fields := []struct {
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
	for _, field := range fields {
		v, err := doc.Param(field.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read parameter %s: %w", field.name, err)
		}
		*field.dst = v.Base()
	}
	return d, nil
}

// derive evaluates the dimensions on a scratch document. It returns zero dimensions on failure.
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

func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) counterclockwise about the origin by theta radians.
func rotate(x, y, theta float64) point {
	s, c := math.Sincos(theta)
	return point{x*c - y*s, x*s + y*c}
}

func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle is the angle of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// involute is the point of the base circle's involute at radius r.
func involute(base, r float64) point {
	t := math.Tan(math.Acos(base / r))
	s, c := math.Sincos(t)
	return point{base * (c + t*s), base * (s - t*c)}
}

// flankRotation is the angle that puts the mirrored involute's pitch crossing at
// half the thinned tooth thickness.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	at := involute(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(-at.y, at.x)
}

// leftFlankPoint is the point of the unturned left flank at radius r.
func leftFlankPoint(base, r, beta float64) point {
	at := involute(base, r)
	// The involute is mirrored across X before it is rotated into place.
	return rotate(at.x, -at.y, beta)
}

// sampleFlanks returns the left then right flank samples, each ordered from radius start to tip.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		local := leftFlankPoint(base, r, beta)
		// Mirror before turning by the tooth angle, then turn both flanks alike.
		left[i] = rotate(local.x, local.y, angle)
		right[i] = rotate(local.x, -local.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples both flanks of one tooth without backlash. The radii pitch, base and tip
// are in millimeters, angle is in radians, and effectiveTeeth may be fractional. It returns the left
// flank and then the right flank, each as samples points ordered from the base circle to the tip.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, arg := range []struct {
		name  string
		value float64
	}{{"pitch", pitch}, {"base", base}, {"tip", tip}, {"effective teeth", effectiveTeeth}, {"angle", angle}} {
		if !finite(arg.value) {
			return nil, nil, fmt.Errorf("%s %v must be finite", arg.name, arg.value)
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
	for i, at := range points {
		out[i] = [2]float64{at.x, at.y}
	}
	return out
}

func finite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}
