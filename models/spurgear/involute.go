package spurgear

import (
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a sketch coordinate in millimeters, in the placement frame.
type point struct{ x, y float64 }

// dimensions holds the derived lengths of a gear, all in millimeters.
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

// filletRadius returns the root fillet radius in millimeters.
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

// toothAngle returns the angle of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// involute evaluates the unrotated involute of the base circle at radius r.
func involute(base, r float64) point {
	t := math.Tan(math.Acos(base / r))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), base * (sin - t*cos)}
}

// flankRotation is the angle that turns a mirrored involute sample onto the
// left flank: it puts the pitch crossing at pi/(2 teeth) less the thinning angle.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	q := involute(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(-q.y, q.x)
}

// leftFlankPoint mirrors the involute across X first and rotates second.
func leftFlankPoint(base, r, beta float64) point {
	q := involute(base, r)
	return rotate(q.x, -q.y, beta)
}

// sampleFlanks returns the left and right flanks, each ordered from radius
// start to radius tip, turned by angle radians.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		l := leftFlankPoint(base, r, beta)
		// The right flank mirrors the local left flank before the tooth rotation.
		left[i] = rotate(l.x, l.y, angle)
		right[i] = rotate(l.x, -l.y, angle)
	}
	return left, right
}
