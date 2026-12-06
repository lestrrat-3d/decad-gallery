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

func filletRadius(_ Params, d dimensions) float64 { return d.fillet }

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

func flankRotation(pitch, base, teeth, backlash float64) float64 {
	p := mirroredInvolute(base, pitch)
	return math.Pi/(2*teeth) - backlash/(2*pitch) - math.Atan2(p.y, p.x)
}

func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range left {
		radius := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			radius = tip
		}
		// Find the left flank first, then mirror it before applying the tooth rotation.
		p := mirroredInvolute(base, radius)
		l := rotate(p.x, p.y, beta)
		left[i] = rotate(l.x, l.y, angle)
		right[i] = rotate(l.x, -l.y, angle)
	}
	return left, right
}

// InvoluteFlanks returns the left and right flanks, respectively, with each
// sampled from base to tip. Radii are in millimeters and angle is in radians.
// The effective tooth count may be fractional. The flanks have zero backlash.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int, angle float64) ([][2]float64, [][2]float64, error) {
	for _, input := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch}, {"base", base}, {"tip", tip}, {"effective teeth", effectiveTeeth}, {"angle", angle},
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
		return nil, nil, fmt.Errorf("effective teeth %v must be positive", effectiveTeeth)
	case samples < 3:
		return nil, nil, fmt.Errorf("samples %d must be at least 3", samples)
	}
	left, right := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	return pointPairs(left), pointPairs(right), nil
}

func pointPairs(points []point) [][2]float64 {
	pairs := make([][2]float64, len(points))
	for i, p := range points {
		pairs[i] = [2]float64{p.x, p.y}
	}
	return pairs
}
