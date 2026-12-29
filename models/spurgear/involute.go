package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a sketch coordinate in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived gear radii and lengths in millimeters.
type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

// derive evaluates the parameter table of p on a scratch document. It returns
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

// readDimensions reads the derived lengths from the parameter table of doc.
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

// filletRadius returns the root fillet radius in millimeters.
func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) counterclockwise by theta radians about the origin.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

// rootContact scales a flank base point onto the root circle. It multiplies
// before dividing because later joins reject a one-bit coordinate difference.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle in radians of tooth k.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// mirroredInvolute returns the point of the involute of the base circle at
// radius r, mirrored across the X axis.
func mirroredInvolute(base, r float64) point {
	t := math.Tan(math.Acos(base / r))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), -(base * (sin - t*cos))}
}

// flankRotation returns the angle that puts the pitch crossing of the mirrored
// involute at pi/(2*teeth) minus the backlash thinning angle.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	crossing := mirroredInvolute(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(crossing.y, crossing.x)
}

// sampleFlanks samples one tooth's flanks linearly in radius from start to tip
// and turns the tooth by angle. It returns the left then the right flank.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		raw := mirroredInvolute(base, r)
		local := rotate(raw.x, raw.y, beta)
		// The right flank is the mirror image of the unturned left flank, so
		// the mirror must come before the turn by the tooth angle.
		left[i] = rotate(local.x, local.y, angle)
		right[i] = rotate(local.x, -local.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the two involute flanks of one tooth without backlash.
// The pitch, base and tip radii are in millimeters, effectiveTeeth may be a
// non-integer tooth count, and angle turns the tooth counterclockwise in
// radians. It returns the left flank and then the right flank, each as samples
// (x, y) pairs ordered from the base circle to the tip circle.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, arg := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch},
		{"base", base},
		{"tip", tip},
		{"effectiveTeeth", effectiveTeeth},
		{"angle", angle},
	} {
		if !finite(arg.value) {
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

// pairs converts points to coordinate pairs.
func pairs(points []point) [][2]float64 {
	out := make([][2]float64, len(points))
	for i, pt := range points {
		out[i] = [2]float64{pt.x, pt.y}
	}
	return out
}

// finite reports whether v is neither NaN nor infinite.
func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
