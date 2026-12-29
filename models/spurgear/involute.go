// Package spurgear constructs straight involute gears in Decad.
package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

type point struct{ x, y float64 }

type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

func rotate(x, y, theta float64) point {
	c, s := math.Cos(theta), math.Sin(theta)
	return point{x*c - y*s, x*s + y*c}
}

func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

func toothAngle(p Params, k int) float64 { return 2 * math.Pi * float64(k) / float64(p.Teeth) }

func involute(radius, base float64) point {
	t := math.Tan(math.Acos(base / radius))
	return point{base * (math.Cos(t) + t*math.Sin(t)), base * (math.Sin(t) - t*math.Cos(t))}
}

func flankBeta(pitch, base, teeth, backlash float64) float64 {
	p := involute(pitch, base)
	return math.Pi/(2*teeth) - backlash/(2*pitch) - math.Atan2(-p.y, p.x)
}

func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	left, right := make([]point, samples), make([]point, samples)
	beta := flankBeta(pitch, base, teeth, backlash)
	for i := range left {
		radius := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			radius = tip
		}
		original := involute(radius, base)
		// Mirror the involute first, rotate it to the left flank, then mirror again for the right.
		l := rotate(original.x, -original.y, beta)
		left[i] = rotate(l.x, l.y, angle)
		right[i] = rotate(l.x, -l.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples left and right flanks from base to tip, inclusive.
// Lengths are in millimeters and angle is in radians. The tooth count may be fractional.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int, angle float64) ([][2]float64, [][2]float64, error) {
	for _, v := range []struct {
		name  string
		value float64
	}{{"pitch", pitch}, {"base", base}, {"tip", tip}, {"effectiveTeeth", effectiveTeeth}, {"angle", angle}} {
		if math.IsNaN(v.value) || math.IsInf(v.value, 0) {
			return nil, nil, fmt.Errorf("%s %v must be finite", v.name, v.value)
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
	left, right := make([][2]float64, samples), make([][2]float64, samples)
	for i := range l {
		left[i], right[i] = [2]float64{l[i].x, l[i].y}, [2]float64{r[i].x, r[i].y}
	}
	return left, right, nil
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

func filletRadius(_ Params, d dimensions) float64 { return d.fillet }

func placement(p Params) (r3.Frame, error) {
	if p.Placement != nil {
		return *p.Placement, nil
	}
	return r3.NewFrame(r3.NewVec(0, 0, 0), r3.NewVec(1, 0, 0), r3.NewVec(0, 1, 0))
}

func shifted(f r3.Frame, dist float64) (r3.Frame, error) {
	return r3.NewFrame(f.Origin().Add(f.N().Scale(dist)), f.U(), f.V())
}

func toWorld(f r3.Frame, xy point) r3.Vec {
	return f.Origin().Add(f.U().Scale(xy.x)).Add(f.V().Scale(xy.y))
}
