package handcrankfan

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/spurgear"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch/param"
	"github.com/lestrrat-3d/units"
)

// Gear stage dimensions in mm. The crank shaft sits centerDist below the drive shaft, which carries the bevel gear. A
// pair of equal 20-tooth spur gears, side by side in the tray left of the bevel gear, joins them: the crank turns the
// drive shaft at the same speed and the other way round, and the bevel pair doubles it. Both shafts run in a post on
// the tray's left end and in the right wall, and each has a collar outside the post, so the shaft slides in from the
// left and the collar and the crank arm hold it. Fits.go names the clearance classes.
const (
	spurTeeth   = 20
	spurModule  = 2
	spurThick   = 6.0
	centerDist  = spurModule * spurTeeth // half the pitch diameter sum: the pitch circles touch, 40 apart
	crankHeight = axisHeight - centerDist

	spurBacklash      = 0.15 // each tooth is thinned this much at the pitch circle, so the pair keeps about 0.3 of play
	gearRootClearance = 0.5  // max(0.25*spurModule, 0.5): a tip clears its mate's root by this much
	gearRootMargin    = 0.02 // measurement margin: the root goes this much deeper and the tip this much lower

	postFace = boxLeftX + wallThick                 // the left post's inner face, X -10.2
	gearX    = postFace + 1                         // the spur gears' faces nearest the post
	collarX  = boxLeftX + bearingSetback - tightFit // the shafts' collars end here, tightFit clear of the post bearing's face
	collarT  = 4

	driveShaftEnd = crankWallX + 7.1 // the drive shaft ends in the crank-side wall's bearing, 0.05 short of its far face
)

// shaftWithCollar builds a round shaft of radius 4.0 along a from the collar at the left of the post to X end, with its
// three grooves from X grooveFrom to the end and a collar of radius 6 at its left end.
//
// The grooves are drawn in the section of the shaft's grooved length, not cut from a round shaft, and the plain length
// is extruded back from the same plane, so that Decad joins the two exactly.
func (b *builder) shaftWithCollar(a shaftAxis, grooveFrom, end float64) *decad.Body {
	// The shaft starts 1 inside the collar so the union has no shared face.
	plain := b.plainLength(a, grooveFrom, grooveFrom-(collarX-collarT+1))
	grooved := b.groovedLength(a, grooveFrom, end-grooveFrom)
	collar := b.cylinder(a.spokeFrame(collarX-collarT, 0), 6, collarT)
	return b.union(plain, grooved, collar)
}

// spurGear builds a 20-tooth spur gear on the plane at gearX whose normal is +X, centred on the axis at height z. The
// drive gear is turned half a tooth about its axis, so that its tooth meets the crank gear's gap on the line between
// the two axes.
func (b *builder) spurGear(z float64, turned bool) *decad.Body {
	if b.err != nil {
		return nil
	}
	f := frame(r3.Vec{X: gearX, Z: z}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	gp := spurgear.DefaultParams()
	gp.Module, gp.Teeth, gp.Thickness, gp.BoreDiameter, gp.Placement = spurModule, spurTeeth, spurThick, 0, &f
	gp.Backlash = spurBacklash
	body, err := spurgear.Variant{Define: spurRootClearance}.Build(b.ctx, b.doc, gp)
	b.fail("build spur gear", err)
	if turned {
		body = b.turn(body, r3.Vec{X: gearX, Z: z}, r3.Vec{X: 1}, math.Pi/spurTeeth)
	}
	// The spline bore is cut last, after the half-tooth turn, so that its teeth line up with the shaft's grooves.
	return b.splineCut(body, shaftAxis{r3.Vec{Z: z}, r3.Vec{X: 1}, r3.Vec{Y: 1}, r3.Vec{Z: 1}}, gearX-1, spurThick+2, pressFit)
}

// spurRootClearance deepens the root so a tip clears its mate's root by gearRootClearance plus the margin at center
// distance 40, and lowers the tip by the margin. Lengths go in through SetValue, because a literal length inside an
// expression fails.
func spurRootClearance(t *param.Table) error {
	if err := t.SetValue("gear_root_clearance", units.Millimeters(gearRootClearance)); err != nil {
		return fmt.Errorf("define gear root clearance: %w", err)
	}
	if err := t.SetValue("gear_root_margin", units.Millimeters(gearRootMargin)); err != nil {
		return fmt.Errorf("define gear root margin: %w", err)
	}
	if err := t.SetExpr("root_radius", "pitch_radius - module - gear_root_clearance - gear_root_margin", units.Millimeter); err != nil {
		return fmt.Errorf("define gear root radius: %w", err)
	}
	if err := t.SetExpr("tip_radius", "pitch_radius + module - gear_root_margin", units.Millimeter); err != nil {
		return fmt.Errorf("define gear tip radius: %w", err)
	}
	return nil
}
