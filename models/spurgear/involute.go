package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a location in sketch coordinates, in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived radii and lengths of a gear, in millimeters.
type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

// derive evaluates the parameter table of p on a scratch document. It returns
// the zero dimensions when the table cannot be written or read.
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

// filletRadius returns the root fillet radius of the derived dimensions.
func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) counter-clockwise by theta radians about the origin.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle of tooth k about the gear axis, in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// involutePoint returns the point of the involute of the base circle at radius r.
func involutePoint(base, r float64) point {
	t := math.Tan(math.Acos(math.Min(1, base/r)))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), base * (sin - t*cos)}
}

// flankRotation returns the angle that turns the mirrored involute into the
// left flank of tooth zero, including the backlash thinning.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	p := involutePoint(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(-p.y, p.x)
}

// sampleFlanks samples one tooth's flanks from radius start to radius tip and
// returns the left then the right flank, each running from start to tip.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		inv := involutePoint(base, r)
		// Mirror across X first, then rotate; the right flank mirrors the
		// rotated left flank, and only then is the tooth turned into place.
		l := rotate(inv.x, -inv.y, beta)
		left[i] = rotate(l.x, l.y, angle)
		right[i] = rotate(l.x, -l.y, angle)
	}
	return left, right
}

// halfAngle returns the angle between the tooth axis and the left flank where
// the flank meets radius r, in radians.
func halfAngle(p Params, d dimensions, r float64) float64 {
	beta := flankRotation(d.pitch, d.base, float64(p.Teeth), d.backlash)
	inv := involutePoint(d.base, r)
	q := rotate(inv.x, -inv.y, beta)
	return math.Atan2(q.y, q.x)
}

// closingRadius chooses the radius that closes an embedded tooth section.
func closingRadius(p Params, d dimensions) (float64, error) {
	limit := math.Pi / float64(p.Teeth)
	if halfAngle(p, d, d.base) < limit {
		return d.base, nil
	}
	if h := halfAngle(p, d, d.root); h >= limit {
		return 0, fmt.Errorf("adjacent teeth overlap at the root circle: radius %v, half-angle %v, limit %v", d.root, h, limit)
	}
	lo, hi := d.base, d.root
	for range 200 {
		mid := (lo + hi) / 2
		if halfAngle(p, d, mid) > limit {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (hi + d.root) / 2, nil
}

// InvoluteFlanks samples the two flanks of a tooth without backlash. pitch,
// base and tip are radii in millimeters, effectiveTeeth is the possibly
// noninteger tooth count, samples is the number of points per flank and angle
// is the signed rotation of the tooth in radians. It returns the left then the
// right flank as (x, y) pairs in millimeters, each ordered from base to tip.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, in := range []struct {
		name  string
		value float64
	}{{"pitch", pitch}, {"base", base}, {"tip", tip}, {"effectiveTeeth", effectiveTeeth}, {"angle", angle}} {
		if math.IsNaN(in.value) || math.IsInf(in.value, 0) {
			return nil, nil, fmt.Errorf("%s %v must be finite", in.name, in.value)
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
	return pairs(left), pairs(right), nil
}

func pairs(points []point) [][2]float64 {
	out := make([][2]float64, len(points))
	for i, p := range points {
		out[i] = [2]float64{p.x, p.y}
	}
	return out
}
