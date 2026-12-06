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
	s, c := math.Sincos(theta)
	return point{x*c - y*s, x*s + y*c}
}

func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

func mirroredInvolute(base, radius float64) point {
	t := math.Tan(math.Acos(base / radius))
	s, c := math.Sincos(t)
	return point{base * (c + t*s), -base * (s - t*c)}
}

func flankRotation(pitch, base, teeth, backlash float64) float64 {
	atPitch := mirroredInvolute(base, pitch)
	return math.Pi/(2*teeth) - backlash/(2*pitch) - math.Atan2(atPitch.y, atPitch.x)
}

func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	left, right := make([]point, samples), make([]point, samples)
	beta := flankRotation(pitch, base, teeth, backlash)
	for i := range samples {
		radius := tip
		if i < samples-1 {
			radius = start + (tip-start)*float64(i)/float64(samples-1)
		}
		mirrored := mirroredInvolute(base, radius)
		flank := rotate(mirrored.x, mirrored.y, beta)
		// Reflect about the tooth axis before rotating both flanks about the gear axis.
		left[i] = rotate(flank.x, flank.y, angle)
		right[i] = rotate(flank.x, -flank.y, angle)
	}
	return left, right
}

// InvoluteFlanks returns the left and right flanks, respectively, both sampled
// from base to tip. Radii and coordinates are in millimeters. The signed angle
// in radians rotates the tooth about the origin. The samples use zero backlash.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int, angle float64) ([][2]float64, [][2]float64, error) {
	for _, scalar := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch}, {"base", base}, {"tip", tip}, {"effectiveTeeth", effectiveTeeth}, {"angle", angle},
	} {
		if !finite(scalar.value) {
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
	return coordinates(left), coordinates(right), nil
}

func coordinates(points []point) [][2]float64 {
	result := make([][2]float64, len(points))
	for i, p := range points {
		result[i] = [2]float64{p.x, p.y}
	}
	return result
}
