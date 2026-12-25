package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

// point is a position in sketch coordinates, in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived lengths of a gear, in millimeters.
type dimensions struct{ pitch, base, root, tip, fillet, backlash float64 }

// derive evaluates the parameter table of p on a scratch document, so that
// validation and construction read the same expressions. It returns zero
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

// readDimensions reads the derived lengths from the document's parameter table.
func readDimensions(doc *decad.Document) (dimensions, error) {
	pitch, err := doc.Param("pitch_radius")
	if err != nil {
		return dimensions{}, fmt.Errorf("read pitch_radius: %w", err)
	}
	base, err := doc.Param("base_radius")
	if err != nil {
		return dimensions{}, fmt.Errorf("read base_radius: %w", err)
	}
	root, err := doc.Param("root_radius")
	if err != nil {
		return dimensions{}, fmt.Errorf("read root_radius: %w", err)
	}
	tip, err := doc.Param("tip_radius")
	if err != nil {
		return dimensions{}, fmt.Errorf("read tip_radius: %w", err)
	}
	fillet, err := doc.Param("fillet_radius")
	if err != nil {
		return dimensions{}, fmt.Errorf("read fillet_radius: %w", err)
	}
	backlash, err := doc.Param("backlash")
	if err != nil {
		return dimensions{}, fmt.Errorf("read backlash: %w", err)
	}
	return dimensions{
		pitch:    pitch.Base(),
		base:     base.Base(),
		root:     root.Base(),
		tip:      tip.Base(),
		fillet:   fillet.Base(),
		backlash: backlash.Base(),
	}, nil
}

// filletRadius returns the root fillet radius in millimeters. A nonpositive
// radius means the gear has no root fillet.
func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) counterclockwise about the sketch origin by theta radians.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

// rootContact scales a flank's base point to the root circle. It multiplies
// before dividing: a precomputed ratio can differ in the last bit, and the
// helical join rejects that difference.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle of tooth k about the gear axis, in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// mirroredInvolute returns the point at the given radius of the involute that
// starts on the X axis at the base circle, mirrored across X.
func mirroredInvolute(base, radius float64) point {
	t := math.Tan(math.Acos(base / radius))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), -(base * (sin - t*cos))}
}

// flankRotation returns the angle that turns a mirrored involute into the left
// flank of a tooth centered on X, so that it crosses the pitch circle at
// pi/(2*teeth) less the backlash angle.
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	crossing := mirroredInvolute(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(crossing.y, crossing.x)
}

// sampleFlanks samples both flanks of one tooth at radii spaced evenly from
// start to tip. It returns the left flank and then the right flank, each
// ordered from start to tip.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		radius := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			// The interpolation can miss the tip by rounding.
			radius = tip
		}
		// Form the pair about the X axis first, then turn each flank by the
		// same tooth angle. Mirroring after that turn would mirror the tooth
		// across the wrong axis.
		mirrored := mirroredInvolute(base, radius)
		local := rotate(mirrored.x, mirrored.y, beta)
		left[i] = rotate(local.x, local.y, angle)
		right[i] = rotate(local.x, -local.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the two involute flanks of one tooth centered at angle.
//
// The pitch, base and tip radii are in millimeters and angle is in radians,
// positive counterclockwise. effectiveTeeth is the tooth count that sets the
// tooth width. It may be fractional, as for the virtual gear of a bevel gear,
// and is never rounded. The flanks have no backlash.
//
// It returns the left flank and then the right flank. The left flank is the
// counterclockwise side of the tooth. Each flank holds samples [x, y] pairs in
// millimeters, ordered from the base circle to the tip circle with both ends
// included, at evenly spaced radii.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, input := range []struct {
		name  string
		value float64
	}{
		{"pitch radius", pitch},
		{"base radius", base},
		{"tip radius", tip},
		{"effective teeth", effectiveTeeth},
		{"angle", angle},
	} {
		if !isFinite(input.value) {
			return nil, nil, fmt.Errorf("involute flanks: %s %v must be finite", input.name, input.value)
		}
	}
	if base <= 0 {
		return nil, nil, fmt.Errorf("involute flanks: base radius %v must be positive", base)
	}
	if pitch <= base {
		return nil, nil, fmt.Errorf("involute flanks: pitch radius %v must exceed base radius %v", pitch, base)
	}
	if tip <= pitch {
		return nil, nil, fmt.Errorf("involute flanks: tip radius %v must exceed pitch radius %v", tip, pitch)
	}
	if effectiveTeeth <= 0 {
		return nil, nil, fmt.Errorf("involute flanks: effective teeth %v must be positive", effectiveTeeth)
	}
	if samples < 3 {
		return nil, nil, fmt.Errorf("involute flanks: samples %d must be at least 3", samples)
	}
	left, right := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	return coordinatePairs(left), coordinatePairs(right), nil
}

// coordinatePairs copies points into the exported coordinate form, in order.
func coordinatePairs(points []point) [][2]float64 {
	pairs := make([][2]float64, len(points))
	for i, pt := range points {
		pairs[i] = [2]float64{pt.x, pt.y}
	}
	return pairs
}

// isFinite reports whether v is neither NaN nor infinite.
func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
