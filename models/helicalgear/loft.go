package helicalgear

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/spurgear"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/sketch/param"
	"github.com/lestrrat-3d/units"
)

// DefineParameters writes the spur parameters of p and the helical ones into t: helix_angle, the distance
// helix_plane_offset from the lower cap to the twisted section (planeOffset is its expression over the spur
// names, "thickness" for a helical gear and "thickness / 2" for a herringbone half), and helical_fillet_radius,
// the spur fillet radius scaled by cos(helix_angle).
func DefineParameters(t *param.Table, p Params, planeOffset string) error {
	if err := spurgear.DefineParameters(t, p.Params); err != nil {
		return err
	}
	return defineHelical(t, p, planeOffset)
}

// defineVariant writes the spur parameters of p, then v.Define, then the helical ones into t.
func defineVariant(t *param.Table, p Params, planeOffset string, v spurgear.Variant) error {
	if err := spurgear.DefineParameters(t, p.Params); err != nil {
		return err
	}
	if v.Define != nil {
		if err := v.Define(t); err != nil {
			return fmt.Errorf("variant parameters: %w", err)
		}
	}
	return defineHelical(t, p, planeOffset)
}

// defineHelical writes the helical parameter entries into t, after the spur ones.
func defineHelical(t *param.Table, p Params, planeOffset string) error {
	if err := t.SetValue("helix_angle", units.Radians(p.HelixAngle)); err != nil {
		return fmt.Errorf("parameter helix_angle: %w", err)
	}
	if err := t.SetExpr("helix_plane_offset", planeOffset, units.Millimeter); err != nil {
		return fmt.Errorf("parameter helix_plane_offset: %w", err)
	}
	if err := t.SetExpr("helical_fillet_radius", "fillet_radius * cos(helix_angle)", units.Millimeter); err != nil {
		return fmt.Errorf("parameter helical_fillet_radius: %w", err)
	}
	return nil
}

// BuildFilletedLoft builds the toothed outline of the whole gear on the local frame (origin, +X, +Y, +Z), lofts
// it to the same outline turned by HelixAngle on the plane helix_plane_offset above, and rounds every root
// seam with helical_fillet_radius. The result runs from z=0 to z=helix_plane_offset and has neither a bore nor a
// chamfer. planeOffset is the expression of helix_plane_offset; it must define a positive distance.
// Params.Placement is ignored. ctx and doc must not be nil.
//
// The outline has one tooth profile per tooth, so there is no root disc, no tooth pattern and no union. The
// lower outline is drawn at twist 0 and the upper one with every flank turned by HelixAngle in sketch coordinates,
// not by turning its plane. Each root contact of the lower outline is joined by the loft to the same contact
// turned by HelixAngle; those 2N edges are the ones filleted.
func BuildFilletedLoft(ctx context.Context, doc *decad.Document, p Params, planeOffset string) (*decad.Body, error) {
	if ctx == nil || doc == nil {
		return nil, fmt.Errorf("context and document must not be nil")
	}
	if err := ValidateHelixAngle(p.HelixAngle); err != nil {
		return nil, err
	}
	return buildLoft(ctx, doc, p, planeOffset, spurgear.Variant{})
}

// BuildVariantLoft is BuildFilletedLoft for a gear whose radii the spur variant v changes, with a twist of either
// hand. v.Define runs after the spur parameters and before the helical ones, on the document's table and the sketch
// world's, so both outlines and helical_fillet_radius read its root_radius, tip_radius and fillet_radius; its
// other hooks are not used. HelixAngle is the signed whole twist across helix_plane_offset (positive turns
// counterclockwise going up +Z, a right-hand helix); see ValidateTwist. An embedded outline, one whose base circle
// lies inside its root circle, is accepted only when helical_fillet_radius is not positive, because it is then
// lofted without a fillet. ctx and doc must not be nil.
func BuildVariantLoft(ctx context.Context, doc *decad.Document, p Params, planeOffset string,
	v spurgear.Variant) (*decad.Body, error) {
	if ctx == nil || doc == nil {
		return nil, fmt.Errorf("context and document must not be nil")
	}
	if err := ValidateTwist(p.HelixAngle); err != nil {
		return nil, err
	}
	return buildLoft(ctx, doc, p, planeOffset, v)
}

// buildLoft builds the loft of BuildFilletedLoft with the spur variant v; the caller has checked the twist.
func buildLoft(ctx context.Context, doc *decad.Document, p Params, planeOffset string,
	v spurgear.Variant) (*decad.Body, error) {
	local := p
	local.Placement = nil
	world := sketch.NewWorld()
	for name, t := range map[string]*param.Table{"document": doc.Params(), "sketch": world.Params()} {
		if err := defineVariant(t, local, planeOffset, v); err != nil {
			return nil, fmt.Errorf("define %s parameters: %w", name, err)
		}
	}
	radii := make(map[string]float64, 3)
	for _, name := range []string{"base_radius", "root_radius", "helical_fillet_radius"} {
		value, err := doc.Param(name)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		radii[name] = value.Base()
	}
	// The fillet rounds the ordinary profile, whose roots are the ends of radial lines.
	if radii["base_radius"] < radii["root_radius"] && radii["helical_fillet_radius"] > 0 {
		return nil, fmt.Errorf("the base circle %v lies inside the root circle %v (embedded flanks are not supported)",
			radii["base_radius"], radii["root_radius"])
	}
	offset, err := doc.Param("helix_plane_offset")
	if err != nil {
		return nil, fmt.Errorf("read helix plane offset: %w", err)
	}
	helix, err := doc.Param("helix_angle")
	if err != nil {
		return nil, fmt.Errorf("read helix angle: %w", err)
	}
	height := offset.Base()
	frame, err := r3.NewFrame(r3.NewVec(0, 0, height), r3.NewVec(1, 0, 0), r3.NewVec(0, 1, 0))
	if err != nil {
		return nil, fmt.Errorf("upper section frame: %w", err)
	}
	upper, err := world.CreatePlaneFromFrame(frame)
	if err != nil {
		return nil, fmt.Errorf("upper section plane: %w", err)
	}
	lowerSketch, lowerProfile, lowerRoots, err := v.BuildTwistedProfile(ctx, world, world.XY(), local.Params, 0)
	if err != nil {
		return nil, fmt.Errorf("lower outline: %w", err)
	}
	if radii["base_radius"] < radii["root_radius"] {
		if err := checkSeamClearance(lowerRoots, helix.Base()); err != nil {
			return nil, err
		}
	}
	upperSketch, upperProfile, upperRoots, err := v.BuildTwistedProfile(ctx, world, upper, local.Params, helix.Base())
	if err != nil {
		return nil, fmt.Errorf("twisted outline: %w", err)
	}
	if len(lowerRoots) != len(upperRoots) {
		return nil, fmt.Errorf("outlines have %d and %d root contacts", len(lowerRoots), len(upperRoots))
	}
	pair, err := pairOutlines(lowerProfile, upperProfile, helix.Base())
	if err != nil {
		return nil, fmt.Errorf("pair outlines: %w", err)
	}
	cmd := decad.Loft(doc, lowerSketch, lowerProfile, upperSketch, upperProfile)
	if len(pair.lower) > 0 || len(pair.upper) > 0 {
		cmd = cmd.Splits(pair.lower, pair.upper)
	}
	if pair.offset != 0 {
		cmd = cmd.Alignment(pair.offset)
	}
	loft, err := cmd.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("loft helical outline: %w", err)
	}
	radius, err := doc.Param("helical_fillet_radius")
	if err != nil {
		return nil, fmt.Errorf("read helical fillet radius: %w", err)
	}
	if radius.Base() <= 0 {
		return loft, nil
	}
	var seams *decad.EdgeQuery
	for i := range lowerRoots {
		start := r3.NewVec(lowerRoots[i][0], lowerRoots[i][1], 0)
		end := r3.NewVec(upperRoots[i][0], upperRoots[i][1], height)
		if seams == nil {
			seams = decad.Edges(decad.EndpointAt(start), decad.EndpointAt(end))
			continue
		}
		seams.Or(decad.EndpointAt(start), decad.EndpointAt(end))
	}
	rounded, err := decad.Fillet(loft, seams.Exactly(len(lowerRoots)), radius).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("fillet helical root seams: %w", err)
	}
	return rounded, nil
}
