// Package spurgear builds constrained involute spur-gear profiles and solids.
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

func rotate(x, y, theta float64) point {
	c, s := math.Cos(theta), math.Sin(theta)
	return point{x*c - y*s, x*s + y*c}
}

func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

func toothAngle(p Params, k int) float64 { return 2 * math.Pi * float64(k) / float64(p.Teeth) }

func derive(p Params) dimensions {
	doc := decad.New()
	if defineParameters(doc.Params(), p) != nil {
		return dimensions{}
	}
	d, err := readDimensions(doc)
	if err != nil {
		return dimensions{}
	}
	return d
}

func filletRadius(_ Params, d dimensions) float64 { return d.fillet }

func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	left, right := make([]point, samples), make([]point, samples)
	delta := backlash / (2 * pitch)
	px, py := involute(base, pitch)
	py = -py
	beta := math.Pi/(2*teeth) - delta - math.Atan2(py, px)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		x, y := involute(base, r)
		y = -y
		l := rotate(x, y, beta)
		rp := rotate(l.x, -l.y, 0)
		left[i] = rotate(l.x, l.y, angle)
		right[i] = rotate(rp.x, rp.y, angle)
	}
	return left, right
}

func involute(base, radius float64) (float64, float64) {
	t := math.Tan(math.Acos(base / radius))
	return base * (math.Cos(t) + t*math.Sin(t)), base * (math.Sin(t) - t*math.Cos(t))
}

// InvoluteFlanks samples the left and right involute flanks from base to tip.
// Inputs use millimeters, except effectiveTeeth and samples; angle is radians.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int, angle float64) ([][2]float64, [][2]float64, error) {
	vals := []struct {
		name  string
		value float64
	}{{"pitch", pitch}, {"base", base}, {"tip", tip}, {"effectiveTeeth", effectiveTeeth}, {"angle", angle}}
	for _, v := range vals {
		if math.IsNaN(v.value) || math.IsInf(v.value, 0) {
			return nil, nil, fmt.Errorf("%s %v must be finite", v.name, v.value)
		}
	}
	if base <= 0 {
		return nil, nil, fmt.Errorf("base %v must be > 0", base)
	}
	if pitch <= base {
		return nil, nil, fmt.Errorf("pitch %v must be > base %v", pitch, base)
	}
	if tip <= pitch {
		return nil, nil, fmt.Errorf("tip %v must be > pitch %v", tip, pitch)
	}
	if effectiveTeeth <= 0 {
		return nil, nil, fmt.Errorf("effectiveTeeth %v must be > 0", effectiveTeeth)
	}
	if samples < 3 {
		return nil, nil, fmt.Errorf("samples %d must be >= 3", samples)
	}
	l, r := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	la, ra := make([][2]float64, len(l)), make([][2]float64, len(r))
	for i := range l {
		la[i] = [2]float64{l[i].x, l[i].y}
		ra[i] = [2]float64{r[i].x, r[i].y}
	}
	return la, ra, nil
}
