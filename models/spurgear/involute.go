package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/sketch/param"
	"github.com/lestrrat-3d/units"
)

// point is a plane-local coordinate pair in millimeters.
type point struct{ x, y float64 }

// dimensions holds the derived gear radii and the backlash, all in
// millimeters, as read from the parameter table.
type dimensions struct {
	pitch, base, root, tip, fillet, backlash float64
}

// defineParameters writes the spur gear parameter table of p into t: the
// inputs first, then the derived radii as expressions over them. Every
// definition is a string literal so the names and expressions can be read
// straight from the source.
func defineParameters(t *param.Table, p Params) error {
	if err := t.SetValue("module", units.Millimeters(p.Module)); err != nil {
		return fmt.Errorf("parameter module: %w", err)
	}
	if err := t.SetNumber("teeth", float64(p.Teeth)); err != nil {
		return fmt.Errorf("parameter teeth: %w", err)
	}
	if err := t.SetValue("pressure_angle", units.Radians(p.PressureAngle)); err != nil {
		return fmt.Errorf("parameter pressure_angle: %w", err)
	}
	if err := t.SetValue("thickness", units.Millimeters(p.Thickness)); err != nil {
		return fmt.Errorf("parameter thickness: %w", err)
	}
	if err := t.SetNumber("samples", float64(p.Samples)); err != nil {
		return fmt.Errorf("parameter samples: %w", err)
	}
	if err := t.SetValue("bore_diameter", units.Millimeters(p.BoreDiameter)); err != nil {
		return fmt.Errorf("parameter bore_diameter: %w", err)
	}
	if err := t.SetValue("cap_chamfer", units.Millimeters(p.CapChamfer)); err != nil {
		return fmt.Errorf("parameter cap_chamfer: %w", err)
	}
	if err := t.SetValue("backlash", units.Millimeters(p.Backlash)); err != nil {
		return fmt.Errorf("parameter backlash: %w", err)
	}
	if err := t.SetExpr("tool_margin", "1", units.Millimeter); err != nil {
		return fmt.Errorf("parameter tool_margin: %w", err)
	}
	if err := t.SetExpr("pitch_radius", "module * teeth / 2", units.Millimeter); err != nil {
		return fmt.Errorf("parameter pitch_radius: %w", err)
	}
	if err := t.SetExpr("base_radius", "pitch_radius * cos(pressure_angle)", units.Millimeter); err != nil {
		return fmt.Errorf("parameter base_radius: %w", err)
	}
	if err := t.SetExpr("root_radius", "(module * teeth - 2.5 * module) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("parameter root_radius: %w", err)
	}
	if err := t.SetExpr("tip_radius", "(module * teeth + 2 * module) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("parameter tip_radius: %w", err)
	}
	if err := t.SetExpr("involute_angle", "tan(pressure_angle) - deg(pressure_angle) * pi / 180", units.One); err != nil {
		return fmt.Errorf("parameter involute_angle: %w", err)
	}
	if err := t.SetExpr("fillet_radius", "0.9 * root_radius * (pi / teeth - 2 * involute_angle) / 2", units.Millimeter); err != nil {
		return fmt.Errorf("parameter fillet_radius: %w", err)
	}
	if err := t.SetExpr("bore_tool_length", "thickness + 2 * tool_margin", units.Millimeter); err != nil {
		return fmt.Errorf("parameter bore_tool_length: %w", err)
	}
	return nil
}

// readDimensions reads the derived radii and the backlash from the document's
// parameter table. Each value is kept in millimeters.
func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	targets := []struct {
		name string
		dst  *float64
	}{
		{"pitch_radius", &d.pitch},
		{"base_radius", &d.base},
		{"root_radius", &d.root},
		{"tip_radius", &d.tip},
		{"fillet_radius", &d.fillet},
		{"backlash", &d.backlash},
	}
	for _, target := range targets {
		v, err := doc.Param(target.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read parameter %s: %w", target.name, err)
		}
		*target.dst = v.Base()
	}
	return d, nil
}

// derive computes the derived dimensions of p on a scratch document so that
// validation and construction read the same parameter expressions. It returns
// a zero dimensions when the table cannot be defined or read.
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

// filletRadius returns the derived root fillet radius of d in millimeters.
func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) counter-clockwise about the origin by theta radians.
func rotate(x, y, theta float64) point {
	sin, cos := math.Sincos(theta)
	return point{x*cos - y*sin, x*sin + y*cos}
}

// rootContact scales a flank's base point out to the root circle. Each
// coordinate is multiplied by the root radius before dividing by the base
// radius; precomputing the ratio would differ by one bit and the helical join
// rejects that.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the counter-clockwise angle of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// mirroredInvolute evaluates the original involute of the base circle at
// radius r and mirrors it across X, so its Y coordinate is non-positive.
func mirroredInvolute(base, r float64) point {
	ratio := base / r
	if ratio > 1 {
		ratio = 1
	}
	t := math.Tan(math.Acos(ratio))
	sin, cos := math.Sincos(t)
	return point{base * (cos + t*sin), -base * (sin - t*cos)}
}

// flankBeta returns the rotation that carries the mirrored involute to the
// left flank: the pitch crossing lands at pi/(2*teeth) minus the backlash
// thinning angle delta = backlash/(2*pitch).
func flankBeta(pitch, base, teeth, backlash float64) float64 {
	m := mirroredInvolute(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(m.y, m.x)
}

// flankAngle returns the angle between the tooth axis and the left flank at
// radius r, using the same rotation as sampleFlanks.
func flankAngle(pitch, base, teeth, backlash, r float64) float64 {
	m := mirroredInvolute(base, r)
	l := rotate(m.x, m.y, flankBeta(pitch, base, teeth, backlash))
	return math.Atan2(l.y, l.x)
}

// sampleFlanks samples one tooth's two involute flanks and returns the left
// array then the right array, both running from radius start to radius tip
// inclusive. The mirrored involute is rotated by beta to make the left flank,
// that rotated sample is mirrored across X to make the right flank, and only
// then are both turned by angle. The last sample radius is assigned directly
// from tip so the endpoint is exact.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int,
	angle float64) ([]point, []point) {
	beta := flankBeta(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := 0; i < samples; i++ {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		m := mirroredInvolute(base, r)
		l := rotate(m.x, m.y, beta)
		left[i] = rotate(l.x, l.y, angle)
		right[i] = rotate(l.x, -l.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the two involute flanks of one tooth for a gear with
// the given pitch, base and tip radii (millimeters) and a possibly fractional
// effectiveTeeth count, turned counter-clockwise by angle radians. No backlash
// is applied. It returns the left array then the right array as [x, y]
// millimeter pairs; both run from the base circle to the tip circle, include
// both endpoints and hold samples entries. The right flank is the left flank
// mirrored across X before the rotation.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	scalars := []struct {
		name  string
		value float64
	}{
		{"pitch", pitch},
		{"base", base},
		{"tip", tip},
		{"effectiveTeeth", effectiveTeeth},
		{"angle", angle},
	}
	for _, s := range scalars {
		if math.IsNaN(s.value) || math.IsInf(s.value, 0) {
			return nil, nil, fmt.Errorf("%s %v must be finite", s.name, s.value)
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
	for i := range left {
		leftOut[i] = [2]float64{left[i].x, left[i].y}
		rightOut[i] = [2]float64{right[i].x, right[i].y}
	}
	return leftOut, rightOut, nil
}
