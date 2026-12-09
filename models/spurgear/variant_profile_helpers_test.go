package spurgear_test

import (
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
