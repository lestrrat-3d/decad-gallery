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

// dimensions holds the derived gear radii and backlash, all read from the
// document's parameter table. Lengths are millimeters.
type dimensions struct {
	pitch, base, root, tip, fillet, backlash float64
}

// defineParameters writes the spur parameter table of p into t. Every
// expression is a string literal so a generator can read the names.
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
	if err := t.SetExpr("fillet_radius", "0.9 * root_radius * (pi / teeth - 2 * involute_angle) / 2",
		units.Millimeter); err != nil {
		return fmt.Errorf("parameter fillet_radius: %w", err)
	}
	if err := t.SetExpr("bore_tool_length", "thickness + 2 * tool_margin", units.Millimeter); err != nil {
		return fmt.Errorf("parameter bore_tool_length: %w", err)
	}
	return nil
}

// readDimensions reads the derived radii and the backlash from doc's table.
func readDimensions(doc *decad.Document) (dimensions, error) {
	var d dimensions
	fields := []struct {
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
	for _, f := range fields {
		v, err := doc.Param(f.name)
		if err != nil {
			return dimensions{}, fmt.Errorf("read parameter %s: %w", f.name, err)
		}
		*f.dst = v.Base()
	}
	return d, nil
}

// derive computes the dimensions of p on a scratch document, so validation
// and construction read the same parameter expressions. It returns the zero
// dimensions when the table cannot be defined or read.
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

// rotate turns (x, y) by theta radians counterclockwise about the origin.
func rotate(x, y, theta float64) point {
	s, c := math.Sin(theta), math.Cos(theta)
	return point{x*c - y*s, x*s + y*c}
}

// rootContact scales a flank's base point onto the root circle. Each
// coordinate multiplies before it divides; the helical join rejects the
// one-bit difference of a precomputed ratio.
func rootContact(basePoint point, d dimensions) point {
	return point{basePoint.x * d.root / d.base, basePoint.y * d.root / d.base}
}

// toothAngle returns the rotation of tooth k in radians.
func toothAngle(p Params, k int) float64 {
	return 2 * math.Pi * float64(k) / float64(p.Teeth)
}

// mirroredInvolute returns the base-circle involute point at radius r,
// mirrored across X by negating Y. The involute is
// (base(cos t + t sin t), base(sin t - t cos t)) with t = tan(acos(base/r)).
func mirroredInvolute(base, r float64) point {
	t := math.Tan(math.Acos(base / r))
	x := base * (math.Cos(t) + t*math.Sin(t))
	y := base * (math.Sin(t) - t*math.Cos(t))
	return point{x, -y}
}

// flankTurn returns the rotation beta that places the mirrored involute's
// pitch crossing at pi/(2 teeth) - delta, where delta = backlash/(2 pitch)
// thins the tooth by backlash of arc at the pitch circle.
func flankTurn(pitch, base, teeth, backlash float64) float64 {
	pp := mirroredInvolute(base, pitch)
	delta := backlash / (2 * pitch)
	return math.Pi/(2*teeth) - delta - math.Atan2(pp.y, pp.x)
}

// flankHalfAngle returns the angle between the tooth axis and the left flank
// at radius r: the mirrored involute turned by beta, read with Atan2.
func flankHalfAngle(pitch, base, teeth, backlash, r float64) float64 {
	q := mirroredInvolute(base, r)
	beta := flankTurn(pitch, base, teeth, backlash)
	rq := rotate(q.x, q.y, beta)
	return math.Atan2(rq.y, rq.x)
}

// sampleFlanks samples one tooth's involute flanks and returns the left and
// right arrays, both ordered from start radius to tip radius. Radii run
// linearly from start to tip, the last assigned to tip directly so the
// endpoint is exact. Each mirrored sample is rotated by beta to make the left
// flank, the right flank mirrors the rotated sample across X, and then both
// are rotated by angle. backlash is j in millimeters of arc at the pitch
// circle; teeth may be real-valued.
func sampleFlanks(pitch, base, start, tip, teeth, backlash float64, samples int,
	angle float64) ([]point, []point) {
	beta := flankTurn(pitch, base, teeth, backlash)
	left := make([]point, samples)
	right := make([]point, samples)
	for i := range samples {
		r := start + (tip-start)*float64(i)/float64(samples-1)
		if i == samples-1 {
			r = tip
		}
		q := mirroredInvolute(base, r)
		l := rotate(q.x, q.y, beta)
		rt := point{l.x, -l.y}
		left[i] = rotate(l.x, l.y, angle)
		right[i] = rotate(rt.x, rt.y, angle)
	}
	return left, right
}

// InvoluteFlanks samples the left and right involute flanks of one tooth,
// turned by angle radians, for a gear with the given pitch, base and tip
// radii in millimeters and a real-valued effectiveTeeth count (never
// rounded). Both arrays run from the base radius to the tip radius, with
// samples points each, and the left array is returned first. No backlash is
// applied.
func InvoluteFlanks(pitch, base, tip, effectiveTeeth float64, samples int,
	angle float64) ([][2]float64, [][2]float64, error) {
	for _, v := range []struct {
		name  string
		value float64
	}{
		{"pitch", pitch}, {"base", base}, {"tip", tip},
		{"effective teeth", effectiveTeeth}, {"angle", angle},
	} {
		if math.IsNaN(v.value) || math.IsInf(v.value, 0) {
			return nil, nil, fmt.Errorf("involute flanks: %s %v must be finite", v.name, v.value)
		}
	}
	switch {
	case base <= 0:
		return nil, nil, fmt.Errorf("involute flanks: base radius %v must be positive", base)
	case pitch <= base:
		return nil, nil, fmt.Errorf("involute flanks: pitch radius %v must exceed base radius %v", pitch, base)
	case tip <= pitch:
		return nil, nil, fmt.Errorf("involute flanks: tip radius %v must exceed pitch radius %v", tip, pitch)
	case effectiveTeeth <= 0:
		return nil, nil, fmt.Errorf("involute flanks: effective teeth %v must be positive", effectiveTeeth)
	case samples < 3:
		return nil, nil, fmt.Errorf("involute flanks: samples %d must be at least 3", samples)
	}
	left, right := sampleFlanks(pitch, base, base, tip, effectiveTeeth, 0, samples, angle)
	outLeft := make([][2]float64, len(left))
	outRight := make([][2]float64, len(right))
	for i := range left {
		outLeft[i] = [2]float64{left[i].x, left[i].y}
		outRight[i] = [2]float64{right[i].x, right[i].y}
	}
	return outLeft, outRight, nil
}
