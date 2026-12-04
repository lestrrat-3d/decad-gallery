// Package spurgear builds constrained involute spur gears.
package spurgear

import (
	"fmt"
	"math"
)

type point struct{ x, y float64 }

type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

func rotate(x, y, theta float64) point {
	c, s := math.Cos(theta), math.Sin(theta)
	return point{x*c - y*s, x*s + y*c}
}

func toothAngle(p Params, k int) float64 { return 2 * math.Pi * float64(k) / float64(p.Teeth) }

func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

func involute(base, radius float64) point {
	t := math.Tan(math.Acos(base / radius))
	return point{base * (math.Cos(t) + t*math.Sin(t)), base * (math.Sin(t) - t*math.Cos(t))}
}

func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	left, right := make([]point, samples), make([]point, samples)
	delta := backlash / (2 * pitch)
	pi := involute(base, pitch)
	pi.y = -pi.y
	beta := math.Pi/(2*teeth) - delta - math.Atan2(pi.y, pi.x)
	for i := 0; i < samples; i++ {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		v := involute(base, r)
		v.y = -v.y
		// Rotate the mirrored involute into the left flank, mirror that result for the right,
		// then rotate both by the tooth angle. Reversing these operations changes backlash.
		l := rotate(v.x, v.y, beta)
		q := point{l.x, -l.y}
		l, q = rotate(l.x, l.y, angle), rotate(q.x, q.y, angle)
		left[i], right[i] = l, q
	}
	return left, right
}

// InvoluteFlanks returns left and right arrays from base to tip at angle radians.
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
		name, v := input.name, input.value
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, nil, fmt.Errorf("%s %v must be finite", name, v)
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
	l, r := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	outL, outR := make([][2]float64, samples), make([][2]float64, samples)
	for i := range l {
		outL[i], outR[i] = [2]float64{l[i].x, l[i].y}, [2]float64{r[i].x, r[i].y}
	}
	return outL, outR, nil
}
