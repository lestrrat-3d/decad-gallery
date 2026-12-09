package spurgear

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/sketch/param"
	"github.com/lestrrat-3d/units"
)

// point is a planar coordinate in millimeters, in the gear frame's U/V axes.
type point struct{ x, y float64 }

// dimensions holds the derived radii and the backlash read back from the
// document's parameter table. All values are in millimeters.
type dimensions struct {
	// pitch, base, root and tip are the pitch, base, root and tip radii.
	pitch, base, root, tip float64
	// fillet is the root fillet radius; it may be nonpositive.
	fillet float64
	// backlash is the circumferential tooth thinning at the pitch circle.
	backlash float64
}

// defineParameters writes the gear's input and derived parameters into t.
// Every name and expression is a string literal so a reader of the source
// sees the whole table. Lengths are in millimeters and angles in radians.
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

// readDimensions reads the derived radii and the backlash from doc's table.
func readDimensions(doc *decad.Document) (dimensions, error) {
	read := func(name string) (float64, error) {
		v, err := doc.Param(name)
		if err != nil {
			return 0, fmt.Errorf("read parameter %s: %w", name, err)
		}
		return v.Base(), nil
	}
	var d dimensions
	var err error
	if d.pitch, err = read("pitch_radius"); err != nil {
		return dimensions{}, err
	}
	if d.base, err = read("base_radius"); err != nil {
		return dimensions{}, err
	}
	if d.root, err = read("root_radius"); err != nil {
		return dimensions{}, err
	}
	if d.tip, err = read("tip_radius"); err != nil {
		return dimensions{}, err
	}
	if d.fillet, err = read("fillet_radius"); err != nil {
		return dimensions{}, err
	}
	if d.backlash, err = read("backlash"); err != nil {
		return dimensions{}, err
	}
	return d, nil
}

// derive computes the derived dimensions of p on a scratch document, so that
// validation and construction read the same parameter expressions. It returns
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

// filletRadius returns the root fillet radius, in millimeters, of d.
func filletRadius(_ Params, d dimensions) float64 {
	return d.fillet
}

// rotate turns (x, y) counter-clockwise about the origin by theta radians.
func rotate(x, y, theta float64) point {
	c, s := math.Cos(theta), math.Sin(theta)
	return point{x*c - y*s, x*s + y*c}
}

// rootContact scales a base-circle sample out to the root circle. It
// multiplies before dividing; the helical join rejects the one-bit difference
// that x*(root/base) would introduce.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the angle of tooth k, in radians: 2*pi*k/Teeth.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// mirroredInvolute returns the base-circle involute point at radius r,
// mirrored across the X axis (its Y coordinate negated).
func mirroredInvolute(base, r float64) point {
	ratio := base / r
	if ratio > 1 {
		ratio = 1
	}
	t := math.Tan(math.Acos(ratio))
	x := base * (math.Cos(t) + t*math.Sin(t))
	y := base * (math.Sin(t) - t*math.Cos(t))
	return point{x, -y}
}

// flankRotation returns the rotation beta that places the mirrored involute
// so that it crosses the pitch circle at pi/(2*teeth) - backlash/(2*pitch).
func flankRotation(pitch, base, teeth, backlash float64) float64 {
	delta := backlash / (2 * pitch)
	pp := mirroredInvolute(base, pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(pp.y, pp.x)
}

// sampleFlanks samples one tooth's two flanks from radius start to radius tip,
// base to tip, and returns the left flank first and the right flank second.
// The involute is mirrored across X first, then rotated by the flank rotation
// to make the left flank; the right flank mirrors the left across X. Both are
// then rotated by angle (radians). The last sample radius is assigned from tip
// so the endpoint is preserved exactly. teeth may be fractional.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int, angle float64) ([]point, []point) {
	beta := flankRotation(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := 0; i < samples; i++ {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		m := mirroredInvolute(base, r)
		l := rotate(m.x, m.y, beta)
		rt := point{l.x, -l.y}
		left[i] = rotate(l.x, l.y, angle)
		right[i] = rotate(rt.x, rt.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the two flanks of one tooth with caller-supplied
// radii, in millimeters, and returns the left then the right flank. Each
// array runs from the base circle to the tip circle. effectiveTeeth is the
// real-valued tooth count that sets the tooth width and is never rounded;
// samples is the number of fit points per flank; angle is a signed rotation
// in radians applied to the whole tooth. No backlash is applied. It rejects
// nonfinite inputs, base <= 0, pitch <= base, tip <= pitch,
// effectiveTeeth <= 0 and samples < 3.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, f := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch}, {"base", base}, {"tip", tip},
		{"effectiveTeeth", effectiveTeeth}, {"angle", angle},
	} {
		if math.IsNaN(f.value) || math.IsInf(f.value, 0) {
			return nil, nil, fmt.Errorf("%s %v must be finite", f.name, f.value)
		}
	}
	if base <= 0 {
		return nil, nil, fmt.Errorf("base radius %v must be positive", base)
	}
	if pitch <= base {
		return nil, nil, fmt.Errorf("pitch radius %v must exceed base radius %v", pitch, base)
	}
	if tip <= pitch {
		return nil, nil, fmt.Errorf("tip radius %v must exceed pitch radius %v", tip, pitch)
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

// pairs converts points to [2]float64 coordinate pairs in the same order.
func pairs(in []point) [][2]float64 {
	out := make([][2]float64, len(in))
	for i, pt := range in {
		out[i] = [2]float64{pt.x, pt.y}
	}
	return out
}
