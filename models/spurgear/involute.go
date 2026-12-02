package spurgear

import (
	"fmt"
	"math"
)

// point is a planar coordinate pair in sketch (frame) coordinates.
type point struct {
	x, y float64
}

// dimensions holds the derived lengths of one gear, read from its parameter table.
type dimensions struct {
	pitch, base, root, tip, fillet, backlash float64
}

// rotate turns (x, y) by theta about the origin.
func rotate(x, y, theta float64) point {
	c, s := math.Cos(theta), math.Sin(theta)
	return point{x*c - y*s, x*s + y*c}
}

// rootContact scales a flank's base point onto the root circle.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angular position of tooth k.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// involutePoint evaluates the original involute of the base circle at radius r.
func involutePoint(base, r float64) point {
	ratio := base / r
	if ratio > 1 {
		ratio = 1
	}
	t := math.Tan(math.Acos(ratio))
	return point{
		base * (math.Cos(t) + t*math.Sin(t)),
		base * (math.Sin(t) - t*math.Cos(t)),
	}
}

// flankBeta returns the rotation that carries the mirrored involute onto the
// left flank. It is evaluated once, at the pitch radius.
func flankBeta(pitch, base, teeth, backlash float64) float64 {
	ip := involutePoint(base, pitch)
	px, py := ip.x, -ip.y
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(py, px)
}

// leftFlankAt returns the unrotated tooth's left flank point at radius r for
// the given flank rotation beta.
func leftFlankAt(base, r, beta float64) point {
	ip := involutePoint(base, r)
	return rotate(ip.x, -ip.y, beta)
}

// sampleFlanks samples both flanks of one tooth from radius start to tip,
// base-to-tip, and turns them by angle. It returns left then right.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int,
	angle float64) ([]point, []point) {
	beta := flankBeta(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := 0; i < samples; i++ {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		l := leftFlankAt(base, r, beta)
		rt := point{l.x, -l.y}
		left[i] = rotate(l.x, l.y, angle)
		right[i] = rotate(rt.x, rt.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples one tooth's left and right base-to-tip flanks with a
// real-valued effective tooth count and no backlash, turned by angle.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, v := range []struct {
		name  string
		value float64
	}{{"pitch", pitch}, {"base", base}, {"tip", tip}, {"effectiveTeeth", effectiveTeeth}, {"angle", angle}} {
		if math.IsNaN(v.value) || math.IsInf(v.value, 0) {
			return nil, nil, fmt.Errorf("spurgear: %s must be finite", v.name)
		}
	}
	switch {
	case base <= 0:
		return nil, nil, fmt.Errorf("spurgear: base radius must be positive")
	case pitch <= base:
		return nil, nil, fmt.Errorf("spurgear: pitch radius must exceed base radius")
	case tip <= pitch:
		return nil, nil, fmt.Errorf("spurgear: tip radius must exceed pitch radius")
	case effectiveTeeth <= 0:
		return nil, nil, fmt.Errorf("spurgear: effective teeth must be positive")
	case samples < 3:
		return nil, nil, fmt.Errorf("spurgear: samples must be at least 3")
	}
	left, right := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	l := make([][2]float64, len(left))
	r := make([][2]float64, len(right))
	for i := range left {
		l[i] = [2]float64{left[i].x, left[i].y}
		r[i] = [2]float64{right[i].x, right[i].y}
	}
	return l, r, nil
}

// closingRadius returns the radius of the arc that closes an embedded tooth.
// It computes the flank rotation once, at the pitch radius, and reuses it for
// every half-angle h(r).
func closingRadius(d dimensions, teeth int) (float64, error) {
	beta := flankBeta(d.pitch, d.base, float64(teeth), d.backlash)
	limit := math.Pi / float64(teeth)
	h := func(r float64) float64 {
		q := leftFlankAt(d.base, r, beta)
		return math.Atan2(q.y, q.x)
	}
	if h(d.base) < limit {
		return d.base, nil
	}
	if h(d.root) >= limit {
		return 0, fmt.Errorf("spurgear: adjacent teeth meet at the root circle; no closing radius exists")
	}
	lo, hi := d.base, d.root
	for i := 0; i < 200; i++ {
		mid := (lo + hi) / 2
		if h(mid) >= limit {
			lo = mid
		} else {
			hi = mid
		}
	}
	rq := (lo + hi) / 2
	return (rq + d.root) / 2, nil
}
