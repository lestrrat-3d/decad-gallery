package spurgear

import (
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a planar point in frame coordinates, in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived gear radii, the fillet radius and the backlash, in millimeters.
type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

// readDimensions reads the derived dimensions from the document's parameter table.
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
		v, err := doc.Param(item.name)
		if err != nil {
			return dimensions{}, stageError("read parameter "+item.name, err)
		}
		*item.dst = v.Base()
	}
	return d, nil
}

// derive evaluates the derived dimensions on a scratch document. It returns zero dimensions on failure.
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

// filletRadius returns the derived root fillet radius in millimeters.
func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) counter-clockwise by theta radians.
func rotate(x, y, theta float64) point {
	c, s := math.Cos(theta), math.Sin(theta)
	return point{x*c - y*s, x*s + y*c}
}

func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// involutePoint returns the involute of the base circle where it meets radius r.
func involutePoint(base, r float64) point {
	t := math.Tan(math.Acos(base / r))
	return point{base * (math.Cos(t) + t*math.Sin(t)), base * (math.Sin(t) - t*math.Cos(t))}
}

// flankRotation returns the angle that turns a mirrored involute into the left flank.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	p := involutePoint(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(-p.y, p.x)
}

// sampleFlanks returns the left and right flanks, each ordered from radius start to radius tip,
// turned by angle radians. Each flank is mirrored and rotated before the tooth angle is applied.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		in := involutePoint(base, r)
		l := rotate(in.x, -in.y, beta)
		left[i] = rotate(l.x, l.y, angle)
		right[i] = rotate(l.x, -l.y, angle)
	}
	return left, right
}
