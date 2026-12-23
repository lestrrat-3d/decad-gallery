package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

// point is a sketch coordinate in millimeters.
type point struct{ x, y float64 }

// dimensions holds derived radii and backlash in millimeters.
type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

// derive computes the derived dimensions of p through a scratch parameter table. It returns zero dimensions when
// the table cannot be written or read.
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

// readDimensions reads the derived dimensions, in millimeters, from the document's parameter table.
func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	for _, item := range []struct {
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
		value, err := doc.Param(item.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read parameter %s: %w", item.name, err)
		}
		*item.dst = value.Base()
	}
	return d, nil
}

// filletRadius returns the root fillet radius in millimeters.
func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) counterclockwise by theta radians about the origin.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// involutePoint returns the point of the involute of the base circle at radius r.
func involutePoint(base, r float64) point {
	t := math.Tan(math.Acos(base / r))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), base * (sin - t*cos)}
}

// leftFlankPoint returns the left flank of the tooth on the X axis at radius r. The involute is mirrored across X
// first and then rotated, so that the flank crosses the pitch circle at pi/(2*teeth) minus the thinning angle.
func leftFlankPoint(pitch, base, r, teeth, backlash float64) point {
	atPitch := involutePoint(base, pitch)
	delta := backlash / (2 * pitch)
	beta := math.Pi/(2*teeth) - delta - math.Atan2(-atPitch.y, atPitch.x)
	sample := involutePoint(base, r)
	return rotate(sample.x, -sample.y, beta)
}

// sampleFlanks samples one tooth's left and right flanks, each ordered from radius start to radius tip, with the
// tooth centered at angle radians. Lengths and backlash are in millimeters.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int,
	angle float64) ([]point, []point) {
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		local := leftFlankPoint(pitch, base, r, teeth, backlash)
		// The right flank is the mirror of the rotated left flank; both then turn by the tooth angle.
		left[i] = rotate(local.x, local.y, angle)
		right[i] = rotate(local.x, -local.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the two flanks of one tooth without backlash. pitch, base and tip are radii in
// millimeters, effectiveTeeth is the real-valued tooth count, and angle is the tooth's rotation in radians.
// It returns the left and then the right flank, each with samples points ordered from the base circle to the tip.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, item := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch},
		{"base", base},
		{"tip", tip},
		{"effectiveTeeth", effectiveTeeth},
		{"angle", angle},
	} {
		if math.IsNaN(item.value) || math.IsInf(item.value, 0) {
			return nil, nil, fmt.Errorf("%s %v must be finite", item.name, item.value)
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
	leftOut := make([][2]float64, samples)
	rightOut := make([][2]float64, samples)
	for i := range samples {
		leftOut[i] = [2]float64{left[i].x, left[i].y}
		rightOut[i] = [2]float64{right[i].x, right[i].y}
	}
	return leftOut, rightOut, nil
}

// toWorld maps a sketch coordinate on the frame's reference plane to world space.
func toWorld(f r3.Frame, xy point) r3.Vec {
	return f.Origin().Add(f.U().Scale(xy.x)).Add(f.V().Scale(xy.y))
}
