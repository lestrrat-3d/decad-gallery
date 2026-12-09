package helicalgear_test

import (
	"math"

	"github.com/lestrrat-3d/decad-gallery/models/helicalgear"
	"github.com/lestrrat-3d/decad-gallery/models/spurgear"
	"github.com/lestrrat-3d/sketch/param"
	"github.com/lestrrat-3d/units"
)

// exprVariant returns the spur variant that overwrites each named length parameter with its expression.
func exprVariant(exprs map[string]string) spurgear.Variant {
	return spurgear.Variant{Define: func(t *param.Table) error {
		for name, expr := range exprs {
			if err := t.SetExpr(name, expr, units.Millimeter); err != nil {
				return err
			}
		}
		return nil
	}}
}

// ringToolVariant has the radii of an internal ring gear's tooth-space tool: its root circle is the ring's tip
// circle, inside the base circle for many teeth, and it has no root fillet.
func ringToolVariant() spurgear.Variant {
	return exprVariant(map[string]string{
		"root_radius": "pitch_radius - module", "tip_radius": "pitch_radius + module * 1.5", "fillet_radius": "0",
	})
}

func gearParams(teeth int, thickness, twistDegrees float64) helicalgear.Params {
	return helicalgear.Params{
		Params: spurgear.Params{Module: 1, Teeth: teeth, PressureAngle: 20 * math.Pi / 180, Thickness: thickness,
			Samples: 5, Backlash: 0.15},
		HelixAngle: twistDegrees * math.Pi / 180,
	}
}
