// Package spurgear builds cylindrical gears with straight involute teeth as
// Decad solids. Lengths are in millimeters and angles are in radians.
package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a position in sketch coordinates, in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived radii and backlash of a gear, in millimeters.
type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

// derive computes the dimensions of p on a scratch parameter table. It returns
// zero dimensions when the table cannot be written or read.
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

// rotate turns (x,y) counterclockwise about the origin by theta radians.
func rotate(x, y, theta float64) point {
	s, c := math.Sincos(theta)
	return point{x*c - y*s, x*s + y*c}
}

func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle of tooth k about the gear axis.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// involute evaluates the involute of the base circle at radius r.
func involute(base, r float64) point {
	t := math.Tan(math.Acos(base / r))
	s, c := math.Sincos(t)
	return point{base * (c + t*s), base * (s - t*c)}
}

// flankRotation returns the angle that turns the mirrored involute into the
// left flank of a tooth centered on the X axis. Backlash is an arc length at
// the pitch circle, split between the two flanks.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	at := involute(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(-at.y, at.x)
}

// sampleFlanks returns the left and right flanks of one tooth at the given
// angle, each sampled linearly in radius from start to tip.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		raw := involute(base, r)
		// The involute is mirrored across X before it is turned by beta. The
		// right flank mirrors that turned point, and both are then turned by
		// the tooth angle.
		local := rotate(raw.x, -raw.y, beta)
		left[i] = rotate(local.x, local.y, angle)
		right[i] = rotate(local.x, -local.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the two flanks of one involute tooth without
// backlash. The pitch, base and tip radii are in millimeters, effectiveTeeth
// may be fractional, and angle turns the tooth about the origin in radians.
// It returns the left (counterclockwise side) and right flank, in that order,
// each running from the base radius to the tip radius as (x,y) pairs.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, arg := range []struct {
		name  string
		value float64
	}{{"pitch", pitch}, {"base", base}, {"tip", tip}, {"effectiveTeeth", effectiveTeeth}, {"angle", angle}} {
		if math.IsNaN(arg.value) || math.IsInf(arg.value, 0) {
			return nil, nil, fmt.Errorf("%s %v must be finite", arg.name, arg.value)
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

// pairs converts points to coordinate pairs, keeping their order.
func pairs(points []point) [][2]float64 {
	out := make([][2]float64, len(points))
	for i, p := range points {
		out[i] = [2]float64{p.x, p.y}
	}
	return out
}
