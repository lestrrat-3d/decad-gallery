package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

// point is a sketch coordinate in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived radii, root fillet radius and backlash in millimeters.
type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

// readDimensions reads the derived dimensions from the document's parameter table.
func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	for _, entry := range []struct {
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
		value, err := doc.Param(entry.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read parameter %s: %w", entry.name, err)
		}
		*entry.dst = value.Base()
	}
	return d, nil
}

// derive evaluates the parameter table of p on a scratch document. It returns zero
// dimensions when the table cannot be written or read.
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

// filletRadius returns the root fillet radius in millimeters.
func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) by theta radians about the origin.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

// rootContact scales a flank base point onto the root circle.
func rootContact(basePoint point, d dimensions) point {
	// Multiply before dividing: the helical join rejects the one-bit coordinate difference.
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// involutePoint returns the point at radius r of the involute of the base circle.
func involutePoint(base, r float64) point {
	t := math.Tan(math.Acos(base / r))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), base * (sin - t*cos)}
}

// flankRotation returns beta, the angle that turns a mirrored involute into the
// left flank of tooth zero with the backlash taken off at the pitch circle.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	cross := involutePoint(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(-cross.y, cross.x)
}

// sampleFlanks samples the left and right flanks of one tooth from radius start to
// radius tip, both ordered from start to tip and turned by angle radians.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int,
	angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		sample := involutePoint(base, r)
		// Mirror across X first, then rotate by beta; the right flank mirrors that result.
		flank := rotate(sample.x, -sample.y, beta)
		left[i] = rotate(flank.x, flank.y, angle)
		right[i] = rotate(flank.x, -flank.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the two flanks of one tooth without backlash. The radii
// pitch, base and tip are in millimeters, effectiveTeeth may be fractional, and
// angle is in radians. The first result is the left flank and the second the right
// flank, each ordered from the base circle to the tip circle.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, arg := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch}, {"base", base}, {"tip", tip},
		{"effectiveTeeth", effectiveTeeth}, {"angle", angle},
	} {
		if math.IsNaN(arg.value) || math.IsInf(arg.value, 0) {
			return nil, nil, fmt.Errorf("%s %v must be finite", arg.name, arg.value)
		}
	}
	if base <= 0 {
		return nil, nil, fmt.Errorf("base %v must be greater than 0", base)
	}
	if pitch <= base {
		return nil, nil, fmt.Errorf("pitch %v must be greater than base %v", pitch, base)
	}
	if tip <= pitch {
		return nil, nil, fmt.Errorf("tip %v must be greater than pitch %v", tip, pitch)
	}
	if effectiveTeeth <= 0 {
		return nil, nil, fmt.Errorf("effectiveTeeth %v must be greater than 0", effectiveTeeth)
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

// toWorld maps a sketch coordinate on the frame's reference plane into the world.
func toWorld(f r3.Frame, xy point) r3.Vec {
	return f.Origin().Add(f.U().Scale(xy.x)).Add(f.V().Scale(xy.y))
}
