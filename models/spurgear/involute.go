package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

type point struct{ x, y float64 }
type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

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

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func rotate(x, y, theta float64) point {
	cosine, sine := math.Cos(theta), math.Sin(theta)
	return point{x*cosine - y*sine, x*sine + y*cosine}
}

func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

func mirroredInvolute(base, radius float64) point {
	t := math.Tan(math.Acos(base / radius))
	sine, cosine := math.Sin(t), math.Cos(t)
	return point{base * (cosine + t*sine), -base * (sine - t*cosine)}
}

func flankRotation(pitch, base, teeth, backlash float64) float64 {
	p := mirroredInvolute(base, pitch)
	return math.Pi/(2*teeth) - backlash/(2*pitch) - math.Atan2(p.y, p.x)
}

func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	left, right := make([]point, samples), make([]point, samples)
	beta := flankRotation(pitch, base, teeth, backlash)
	for i := range left {
		radius := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			radius = tip
		}
		sample := mirroredInvolute(base, radius)
		// Set the left pitch crossing, then mirror about the unrotated tooth axis.
		flank := rotate(sample.x, sample.y, beta)
		left[i] = rotate(flank.x, flank.y, angle)
		right[i] = rotate(flank.x, -flank.y, angle)
	}
	return left, right
}

// InvoluteFlanks returns the left and right flank samples, respectively, each in
// base-to-tip order. Radii are in millimeters and angle is in radians. The
// effective tooth count can be fractional. The samples have zero backlash.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int, angle float64) ([][2]float64, [][2]float64, error) {
	for _, input := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch},
		{"base", base},
		{"tip", tip},
		{"effective_teeth", effectiveTeeth},
		{"angle", angle},
	} {
		if !finite(input.value) {
			return nil, nil, fmt.Errorf("%s %v must be finite", input.name, input.value)
		}
	}
	switch {
	case base <= 0:
		return nil, nil, fmt.Errorf("base %v must be positive", base)
	case pitch <= base:
		return nil, nil, fmt.Errorf("pitch %v must exceed base %v", pitch, base)
	case tip <= pitch:
		return nil, nil, fmt.Errorf("tip %v must exceed pitch %v", tip, pitch)
	case effectiveTeeth <= 0:
		return nil, nil, fmt.Errorf("effective_teeth %v must be positive", effectiveTeeth)
	case samples < 3:
		return nil, nil, fmt.Errorf("samples %d must be at least 3", samples)
	}
	left, right := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	return coordinatePairs(left), coordinatePairs(right), nil
}

func coordinatePairs(points []point) [][2]float64 {
	pairs := make([][2]float64, len(points))
	for i, p := range points {
		pairs[i] = [2]float64{p.x, p.y}
	}
	return pairs
}
