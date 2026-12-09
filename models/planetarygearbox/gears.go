package planetarygearbox

import (
	"context"
	"errors"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/ballbearing"
	"github.com/lestrrat-3d/decad-gallery/models/helicalgear"
	"github.com/lestrrat-3d/decad-gallery/models/spurgear"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch/param"
	"github.com/lestrrat-3d/units"
)

func externalGearWithRootClearance(module, rootMargin float64) spurgear.Variant {
	return spurgear.Variant{Define: func(t *param.Table) error {
		if err := t.SetValue("gear_root_clearance", units.Millimeters(gearRootClearance(module))); err != nil {
			return fmt.Errorf("define gear root clearance: %w", err)
		}
		if err := t.SetValue("gear_root_margin", units.Millimeters(rootMargin)); err != nil {
			return fmt.Errorf("define gear root margin: %w", err)
		}
		if err := t.SetValue("gear_tip_measurement_margin", units.Millimeters(gearRootMeasurementMargin)); err != nil {
			return fmt.Errorf("define gear tip measurement margin: %w", err)
		}
		if err := t.SetExpr("root_radius", "pitch_radius - module - gear_root_clearance - gear_root_margin", units.Millimeter); err != nil {
			return fmt.Errorf("define gear root radius: %w", err)
		}
		if err := t.SetExpr("tip_radius", "pitch_radius + module - gear_tip_measurement_margin", units.Millimeter); err != nil {
			return fmt.Errorf("define gear tip radius: %w", err)
		}
		return nil
	}}
}

// buildGear builds a gear of the spur variant v from sp about the local origin, from z=0 to sp.Thickness: the spur
// pipeline for a zero twist, otherwise helicalgear's loft turned by twist over the thickness, with sp's bore cut by
// helicalgear.Finish.
func (r *run) buildGear(ctx context.Context, v spurgear.Variant, sp spurgear.Params, twist float64) (*decad.Body, error) {
	if twist == 0 {
		return v.Build(ctx, r.doc, sp)
	}
	hp := helicalgear.Params{Params: sp, HelixAngle: twist}
	gear, err := helicalgear.BuildVariantLoft(ctx, r.doc, hp, "thickness", v)
	if err != nil {
		return nil, err
	}
	return helicalgear.Finish(ctx, r.doc, gear, hp)
}

// buildSunGear builds the sun gear about the local origin, from z=0 to the gear thickness, with its round bore but
// without the D bore that boreSun cuts.
func (r *run) buildSunGear(ctx context.Context) (*decad.Body, error) {
	p := r.p
	// A D-shaped bore is cut after the gear is built; a round one is the spur gear's own bore.
	bore := r.d.shaftBore
	if p.FlatDepth > 0 {
		bore = 0
	}
	sun, err := r.buildGear(ctx, externalGearWithRootClearance(p.Module, 0), spurgear.Params{
		Module: p.Module, Teeth: p.SunTeeth, PressureAngle: p.PressureAngle,
		Thickness: p.GearThickness, Samples: p.Samples, BoreDiameter: bore, Backlash: p.Backlash,
	}, helixTwist(p, p.SunTeeth, p.GearThickness, 1))
	if err != nil {
		return nil, fmt.Errorf("sun gear: %w", err)
	}
	return sun, nil
}

// boreSun cuts the sun's D bore into sun, a sun built by buildSunGear, with its flat turned by angle about the axis.
// With FlatDepth zero the round bore is already cut and sun is returned as it is.
func (r *run) boreSun(ctx context.Context, sun *decad.Body, angle float64) (*decad.Body, error) {
	if r.p.FlatDepth == 0 {
		return sun, nil
	}
	// The bore keeps a tooth for the shaft's flat.
	tool, err := r.extrudeFlatTool(ctx, "sun bore tool", -1, r.p.GearThickness+2)
	if err != nil {
		return nil, err
	}
	if angle != 0 {
		turn, err := r3.Rotation(r3.NewVec(0, 0, 1), units.Radians(angle))
		if err != nil {
			return nil, fmt.Errorf("sun bore turn: %w", err)
		}
		if tool, err = decad.Transform(tool, turn).Do(ctx); err != nil {
			return nil, fmt.Errorf("turn sun bore tool: %w", err)
		}
	}
	bored, err := decad.Cut(sun, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("sun gear: cut D-shaped bore: %w", err)
	}
	return bored, nil
}

// helicalSuns places one sun per stage of a helical gearbox of more than one stage, from gear (a sun built by
// buildSunGear) and moves (stage k's pose, turned by turn(k)). The ring's helix runs on through every stage, so stage
// k meshes where stage 0 would with its sun turned by turn(k) and the carrier held. Each sun's D bore is cut turned
// back by turn(k), so its flat still meets the shaft's flat, and every sun after the first gets the countersink.
func (r *run) helicalSuns(ctx context.Context, gear *decad.Body, moves []r3.Transform,
	turn func(int) float64) ([]*decad.Body, error) {
	suns := make([]*decad.Body, 0, len(moves))
	for k, move := range moves {
		sun := gear
		var err error
		if k < len(moves)-1 {
			if sun, err = decad.Copy(gear).Do(ctx); err != nil {
				return nil, fmt.Errorf("copy sun: %w", err)
			}
		}
		if sun, err = r.boreSun(ctx, sun, -turn(k)); err != nil {
			return nil, err
		}
		if k > 0 {
			if sun, err = r.countersinkSun(ctx, sun); err != nil {
				return nil, err
			}
		}
		if sun, err = decad.Transform(sun, move).Do(ctx); err != nil {
			return nil, fmt.Errorf("place sun %d: %w", k+1, err)
		}
		suns = append(suns, sun)
	}
	return suns, nil
}

// countersinkSun cuts the countersink that a sun fed by a link shaft has in its rear bore, from sun (a copy of the sun
// built by buildSun) and returns the result. The link shaft's cone (see buildLinkShaft) starts StageGap below the sun's
// rear face, at the carrier plate's upper face, at the shaft collar's radius and runs up along the rod at 30° to the
// axis. The countersink is the cone moved out by fitClearance measured normal to it, which is fitClearance/cos 30°
// along the radius, so the sun keeps the 0.25 mm gap it had to the shaft's old square step. It runs up to the bore,
// where the D bore's tooth begins. Printed with its axis vertical the cone reads 30° in every section.
func (r *run) countersinkSun(ctx context.Context, sun *decad.Body) (*decad.Body, error) {
	collar, bore := r.d.collar/2, r.d.shaftBore/2
	out := 2 * fitClearance / coneRun
	// The cone's radius at height z above the sun's rear face.
	radiusAt := func(z float64) float64 { return collar + out - (z+r.p.StageGap)/coneRun }
	top := -r.p.StageGap + coneRun*(collar+out-bore)
	tool, err := r.revolveMeridian(ctx, "sun countersink", []vertex{
		{0, -1, ""}, {radiusAt(-1), -1, ""}, {bore, top, "shaft_bore_diameter / 2"}, {0, top, ""},
	})
	if err != nil {
		return nil, err
	}
	cut, err := decad.Cut(sun, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("sun gear: cut countersink: %w", err)
	}
	if !cut.IsSolid() {
		return nil, errors.New("sun gear: countersunk result is not a solid")
	}
	return cut, nil
}

// buildPlanet builds a planet gear about the local origin, from z=0 to the gear thickness. It has a
// pocket for its bearing open on the upper face, deep as the bearing is wide, and a lip below the pocket
// whose bore is smaller than the bearing so the bearing cannot fall out.
func (r *run) buildPlanet(ctx context.Context) (*decad.Body, error) {
	p, d := r.p, r.d
	planet, err := r.buildGear(ctx, externalGearWithRootClearance(p.Module, gearRootMeasurementMargin), spurgear.Params{
		Module: p.Module, Teeth: p.PlanetTeeth, PressureAngle: p.PressureAngle,
		Thickness: p.GearThickness, Samples: p.Samples, BoreDiameter: d.planetLip, Backlash: p.Backlash,
	}, helixTwist(p, p.PlanetTeeth, p.GearThickness, -1))
	if err != nil {
		return nil, fmt.Errorf("planet gear: %w", err)
	}
	// The pocket tool starts at the top of the lip and reaches one millimeter past the upper face.
	tool, err := r.extrudeDisc(ctx, disc{
		what: "planet bearing pocket", z: p.GearThickness - planetBearing(p).Width,
		length: planetBearing(p).Width + 1, diameter: d.planetPocket, expr: "planet_pocket_diameter",
	})
	if err != nil {
		return nil, err
	}
	pocketed, err := decad.Cut(planet, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("planet gear: cut bearing pocket: %w", err)
	}
	if !pocketed.IsSolid() {
		return nil, errors.New("planet gear: result is not a solid")
	}
	return r.chamferSeat(ctx, pocketed, "planet bearing pocket", p.GearThickness, d.planetPocket)
}

// buildBearing builds the catalog bearing b about the local origin, from z=0 to its width. what names the bearing in
// errors.
func (r *run) buildBearing(ctx context.Context, what string, b ballbearing.Spec) (*decad.Body, error) {
	model, err := ballbearing.Build(ctx, r.doc, b.Params())
	if err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	return model.Body, nil
}

// ringTool is the spur pipeline with the ring's radii: the external gear whose teeth are the
// ring's tooth spaces. Its root circle is the ring's tip circle and its tip circle is the ring's
// root circle. It has no root fillet.
func ringTool(module, sag float64) spurgear.Variant {
	return spurgear.Variant{Define: func(t *param.Table) error {
		if err := t.SetValue("gear_root_clearance", units.Millimeters(gearRootClearance(module))); err != nil {
			return fmt.Errorf("define gear root clearance: %w", err)
		}
		if err := t.SetValue("ring_loft_sag", units.Millimeters(sag)); err != nil {
			return fmt.Errorf("define ring loft sag: %w", err)
		}
		for _, e := range []struct{ name, expr string }{
			{"root_radius", "pitch_radius - module"},
			{"tip_radius", "pitch_radius + module + gear_root_clearance + ring_loft_sag"},
			{"fillet_radius", "0"},
		} {
			if err := t.SetExpr(e.name, e.expr, units.Millimeter); err != nil {
				return fmt.Errorf("define parameter %s: %w", e.name, err)
			}
		}
		return nil
	}}
}

// ringMargin is how far the tooth-space tool extends past each end of the ring blank.
const ringMargin = 1

// buildRing builds the housing: an outer cylinder with the tooth spaces cut through it. It is
// built about the local origin from z=-StageGap to the ring length, with its tooth-space tool
// turned to the planets' phase.
func (r *run) buildRing(ctx context.Context) (*decad.Body, error) {
	p, d := r.p, r.d
	length := d.ringLength + 2*ringMargin
	tool, err := r.buildGear(ctx, ringTool(p.Module, d.ringSag), spurgear.Params{
		Module: p.Module, Teeth: p.RingTeeth, PressureAngle: p.PressureAngle,
		Thickness: length, Samples: p.Samples,
		// A negative backlash thickens the tool's teeth, which widens the ring's tooth spaces.
		Backlash: -p.Backlash,
	}, helixTwist(p, p.RingTeeth, length, -1))
	if err != nil {
		return nil, fmt.Errorf("ring tooth spaces: %w", err)
	}
	// A helical tool has turned by the time it reaches the first stage's lower face, StageGap and ringMargin above its
	// base; the tool is turned back by that much so the ring there has the spur ring's phase.
	if angle := RingToothAngle(p) - helixTwist(p, p.RingTeeth, ringMargin+p.StageGap, -1); angle != 0 {
		turn, err := r3.Rotation(r3.NewVec(0, 0, 1), units.Radians(angle))
		if err != nil {
			return nil, fmt.Errorf("ring tooth phase: %w", err)
		}
		if tool, err = decad.Transform(tool, turn).Do(ctx); err != nil {
			return nil, fmt.Errorf("turn ring tooth spaces: %w", err)
		}
	}
	blank, err := r.extrudeRingBlank(ctx)
	if err != nil {
		return nil, err
	}
	if blank, err = r.cutRingPockets(ctx, blank); err != nil {
		return nil, err
	}
	ring, err := decad.Cut(blank, tool).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("cut ring tooth spaces: %w", err)
	}
	if !ring.IsSolid() {
		return nil, fmt.Errorf("ring is not a solid")
	}
	if ring, err = r.finishFacesEdges(ctx, ring, "ring", []float64{ringMargin, ringMargin + d.ringLength},
		outerLoop); err != nil {
		return nil, err
	}
	return ring, nil
}

// ringShift is the move from the ring's construction height to its place: the blank is built
// ringMargin above the origin and belongs StageGap below it.
func (r *run) ringShift() float64 { return -ringMargin - r.p.StageGap }
