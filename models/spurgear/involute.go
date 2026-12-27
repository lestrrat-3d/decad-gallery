package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a location in sketch coordinates, in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived radii, fillet radius and backlash, in millimeters.
type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

// readDimensions reads the derived lengths from the parameter table of doc.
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
		v, err := doc.Param(item.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read parameter %s: %w", item.name, err)
		}
		*item.dst = v.Base()
	}
	return d, nil
}

// derive evaluates the dimensions of p on a scratch document. It returns zero
// dimensions when the parameters cannot be written or read.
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

func filletRadius(_ Params, d dimensions) float64 { return d.fillet }

// rotate turns (x, y) by theta radians about the origin.
func rotate(x, y, theta float64) point {
	s, c := math.Sincos(theta)
	return point{x*c - y*s, x*s + y*c}
}

// rootContact scales a flank base point to the root circle. The product is
// taken before the quotient because consumers need the exact coordinates.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle is the angle of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// involute evaluates the involute of the base circle where it meets radius r.
func involute(base, r float64) point {
	t := math.Tan(math.Acos(math.Min(1, base/r)))
	s, c := math.Sincos(t)
	return point{base * (c + t*s), base * (s - t*c)}
}

// flankRotation is the angle that turns the mirrored involute into the left
// flank, including the backlash thinning.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	q := involute(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(-q.y, q.x)
}

// sampleFlanks returns the left and right flanks, each ordered from radius
// start to tip, turned by angle radians.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		q := involute(base, r)
		// Mirror first, then rotate; the right flank mirrors the rotated left.
		l := rotate(q.x, -q.y, beta)
		left[i] = rotate(l.x, l.y, angle)
		right[i] = rotate(l.x, -l.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the two flanks of one tooth without backlash. The
// radii are in millimeters and angle is in radians; effectiveTeeth may be
// fractional. It returns the left flank and then the right flank, each ordered
// from the base radius to the tip radius.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, item := range []struct {
		name  string
		value float64
	}{{"pitch", pitch}, {"base", base}, {"tip", tip}, {"effectiveTeeth", effectiveTeeth}, {"angle", angle}} {
		if !finite(item.value) {
			return nil, nil, fmt.Errorf("involute flanks: %s %v must be finite", item.name, item.value)
		}
	}
	if base <= 0 {
		return nil, nil, fmt.Errorf("involute flanks: base %v must be positive", base)
	}
	if pitch <= base {
		return nil, nil, fmt.Errorf("involute flanks: pitch %v must exceed base %v", pitch, base)
	}
	if tip <= pitch {
		return nil, nil, fmt.Errorf("involute flanks: tip %v must exceed pitch %v", tip, pitch)
	}
	if effectiveTeeth <= 0 {
		return nil, nil, fmt.Errorf("involute flanks: effectiveTeeth %v must be positive", effectiveTeeth)
	}
	if samples < 3 {
		return nil, nil, fmt.Errorf("involute flanks: samples %d must be at least 3", samples)
	}
	left, right := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	return pairs(left), pairs(right), nil
}

func pairs(points []point) [][2]float64 {
	out := make([][2]float64, len(points))
	for i, q := range points {
		out[i] = [2]float64{q.x, q.y}
	}
	return out
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
