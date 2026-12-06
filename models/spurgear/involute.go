package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

type point struct{ x, y float64 }

type dimensions struct {
	pitch, base, root, tip, fillet, backlash float64
}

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

func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	for _, entry := range []struct {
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
		value, err := doc.Param(entry.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read %s: %w", entry.name, err)
		}
		*entry.dst = value.Base()
	}
	return d, nil
}

func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

func mirroredInvolute(base, radius float64) point {
	t := math.Tan(math.Acos(base / radius))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), -base * (sin - t*cos)}
}

func flankOffset(pitch, base, teeth, backlash float64) float64 {
	q := mirroredInvolute(base, pitch)
	return math.Pi/(2*teeth) - backlash/(2*pitch) - math.Atan2(q.y, q.x)
}

func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	left, right := make([]point, samples), make([]point, samples)
	beta := flankOffset(pitch, base, teeth, backlash)
	for i := range left {
		radius := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			radius = tip
		}
		q := mirroredInvolute(base, radius)
		// Form the local left flank, then reflect it before rotating both sides about the gear axis.
		l := rotate(q.x, q.y, beta)
		left[i] = rotate(l.x, l.y, angle)
		right[i] = rotate(l.x, -l.y, angle)
	}
	return left, right
}

func coordinatePairs(points []point) [][2]float64 {
	pairs := make([][2]float64, len(points))
	for i, q := range points {
		pairs[i] = [2]float64{q.x, q.y}
	}
	return pairs
}

// InvoluteFlanks samples the left and right flanks, respectively, from base to tip.
// Radii and coordinates are in millimeters, and angle is a signed rotation in radians.
// Effective tooth counts can be fractional. The samples use zero backlash.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int, angle float64) ([][2]float64, [][2]float64, error) {
	for _, input := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch},
		{"base", base},
		{"tip", tip},
		{"effectiveTeeth", effectiveTeeth},
		{"angle", angle},
	} {
		if !finite(input.value) {
			return nil, nil, fmt.Errorf("%s %v must be finite", input.name, input.value)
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
	return coordinatePairs(left), coordinatePairs(right), nil
}
