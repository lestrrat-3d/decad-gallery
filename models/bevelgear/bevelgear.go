// Package bevelgear builds tapered involute bevel gears with Decad.
package bevelgear

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/placement"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch/param"
	"github.com/lestrrat-3d/units"
)

// joinMeshBound is the mesh bound in mm that the straight tooth join is refined to.
const joinMeshBound = 0.03

// filletedJoinMeshBound is the bound a straight member with filleted roots is refined to. decad's sector cap
// refinement is exhausted at 0.03 around the fillet's run-out wedge. A bore cut through the fan pinion's toe cone
// raises the join's bound by 1.118 (1/cos of the cone angle), so 0.04 keeps the bored pinion under the 0.05 mm of
// cornercheck.MaxMeshBound.
const filletedJoinMeshBound = 0.04

// Params describes one member of a bevel pair. Angles are radians and lengths are millimeters.
type Params struct {
	Module           float64
	Teeth            int
	MateTeeth        int
	ShaftAngle       float64
	FaceWidth        float64
	PressureAngle    float64
	Samples          int
	EnableBore       bool
	BoreDiameter     float64
	MateBoreDiameter float64
	SpiralAngle      float64
	SpiralHand       string
	CutterRadius     float64
	ToothSpacing     float64
	// Backlash is the circumferential tooth thinning in mm at the heel's pitch circle, measured on the back cone,
	// as spurgear.Params.Backlash is on its pitch circle. BuildPair thins both members by it, so the pair's play
	// is twice this at the heel and shrinks with the cone radius toward the toe. Zero keeps the full tooth.
	Backlash       float64
	ToeExtension   float64
	ToeRadius      float64
	MateToeRadius  float64
	BaseHeight     float64
	MateBaseHeight float64

	// Placement is the Target Plane and Center Point of the Fusion add-in. Its origin is the
	// centre of the driving gear's back face, which lies flat on the plane through the origin
	// spanned by U and V. The gear grows toward the normal U×V, so the pitch apex lies
	// ahead of the origin along the normal by the driving gear's heel station. The driving
	// shaft runs from the apex down to the origin, and the pinion shaft turns away from it
	// toward U by the shaft angle. Nil keeps the build frame: apex at the world origin, shafts
	// in the world XY plane and the driving shaft on +X.
	Placement *r3.Frame

	// rootFillet draws the root fillet on a radial-flank tooth. Only the straight member sets it: the spiral
	// member shares the point tooth, and the fillet does not clear its corners.
	rootFillet bool
}

// DefaultParams returns the values from instructions.md.
func DefaultParams() Params {
	return Params{
		Module:        1,
		Teeth:         31,
		MateTeeth:     31,
		ShaftAngle:    math.Pi / 2,
		PressureAngle: 20 * math.Pi / 180,
		Samples:       15,
		EnableBore:    true,
		SpiralHand:    "right",
	}
}

type dimensions struct {
	coneAngle float64
	coneDist  float64
	width     float64
	scale     float64
	toeZ      float64

	pitchRadius, matePitchRadius, mateConeAngle, dedendum            float64
	virtualPitch, virtualBase, virtualTip, virtualRoot, virtualTeeth float64
}

func finite(values ...float64) bool {
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return true
}

func derive(p Params) (dimensions, error) {
	if !finite(p.Module, p.ShaftAngle, p.FaceWidth, p.PressureAngle,
		p.BoreDiameter, p.SpiralAngle, p.CutterRadius, p.ToothSpacing, p.Backlash,
		p.ToeExtension, p.ToeRadius, p.MateToeRadius, p.BaseHeight, p.MateBaseHeight) {
		return dimensions{}, fmt.Errorf("gear parameters must be finite")
	}
	if p.Module <= 0 || p.Teeth < 3 || p.MateTeeth < 3 || p.Samples < 3 {
		return dimensions{}, fmt.Errorf("module must be positive; teeth, mate teeth, and samples must be at least 3")
	}
	if p.PressureAngle <= 0 || p.PressureAngle >= math.Pi/2 {
		return dimensions{}, fmt.Errorf("pressure angle must lie between 0 and pi/2 radians")
	}
	if p.ShaftAngle < math.Pi/6 || p.ShaftAngle > 5*math.Pi/6 {
		return dimensions{}, fmt.Errorf("shaft angle must lie between 30 and 150 degrees")
	}
	lesser, greater := math.Min(float64(p.Teeth), float64(p.MateTeeth)),
		math.Max(float64(p.Teeth), float64(p.MateTeeth))
	if p.ShaftAngle >= math.Acos(-lesser/greater) {
		return dimensions{}, fmt.Errorf("shaft angle reaches the pitch-cone limit")
	}
	if p.FaceWidth < 0 || p.BoreDiameter < 0 || p.CutterRadius < 0 ||
		p.ToothSpacing < 0 || p.ToeRadius < 0 || p.MateToeRadius < 0 ||
		p.BaseHeight < 0 || p.MateBaseHeight < 0 {
		return dimensions{}, fmt.Errorf("length inputs cannot be negative")
	}
	if p.Backlash < 0 || p.Backlash > p.Module/2 {
		return dimensions{}, fmt.Errorf("backlash must lie in [0, module/2] mm")
	}
	if p.SpiralAngle < 0 || p.SpiralAngle >= math.Pi/3 {
		return dimensions{}, fmt.Errorf("spiral angle must lie in [0, 60) degrees")
	}
	if p.ToeExtension < 0 || p.ToeExtension > 100 {
		return dimensions{}, fmt.Errorf("toe extension must lie in [0, 100] percent")
	}
	if p.SpiralAngle > 0 && p.SpiralHand != "right" && p.SpiralHand != "left" {
		return dimensions{}, fmt.Errorf("spiral hand must be right or left")
	}
	t := param.New()
	if err := defineParameters(t, p, p.FaceWidth == 0); err != nil {
		return dimensions{}, fmt.Errorf("define parameters: %w", err)
	}
	read := func(name string) (float64, error) {
		v, err := t.GetValue(name)
		if err != nil {
			return 0, fmt.Errorf("read parameter %s: %w", name, err)
		}
		return v.Base(), nil
	}
	gamma, err := read("cone_angle")
	if err != nil {
		return dimensions{}, err
	}
	otherGamma, err := read("mate_cone_angle")
	if err != nil {
		return dimensions{}, err
	}
	if float64(p.Teeth) < 5.27*math.Cos(gamma) || float64(p.MateTeeth) < 5.27*math.Cos(otherGamma) {
		return dimensions{}, fmt.Errorf("tooth count is below the pitch-cone minimum")
	}
	coneDist, err := read("cone_distance")
	if err != nil {
		return dimensions{}, err
	}
	maxWidth, err := read("max_face_width")
	if err != nil {
		return dimensions{}, err
	}
	if !finite(coneDist, maxWidth) || maxWidth <= 0 {
		return dimensions{}, fmt.Errorf("pitch cone has no positive face width")
	}
	if p.FaceWidth > maxWidth {
		return dimensions{}, fmt.Errorf("face width %.6g exceeds maximum %.6g mm", p.FaceWidth, maxWidth)
	}
	width, err := read("face_width")
	if err != nil {
		return dimensions{}, err
	}
	scale, err := read("toe_scale")
	if err != nil {
		return dimensions{}, err
	}
	toeZ, err := read("toe_height")
	if err != nil {
		return dimensions{}, err
	}
	if !finite(scale, toeZ) || scale <= 0 {
		return dimensions{}, fmt.Errorf("toe section collapses at the pitch apex")
	}
	d := dimensions{coneAngle: gamma, coneDist: coneDist, width: width, scale: scale, toeZ: toeZ}
	for _, e := range []struct {
		name string
		dst  *float64
	}{
		{"pitch_radius", &d.pitchRadius}, {"mate_pitch_radius", &d.matePitchRadius},
		{"mate_cone_angle", &d.mateConeAngle}, {"dedendum", &d.dedendum},
		{"virtual_pitch_radius", &d.virtualPitch}, {"virtual_base_radius", &d.virtualBase},
		{"virtual_tip_radius", &d.virtualTip}, {"virtual_root_radius", &d.virtualRoot},
		{"virtual_teeth", &d.virtualTeeth},
	} {
		if *e.dst, err = read(e.name); err != nil {
			return dimensions{}, err
		}
	}
	return d, nil
}

// Build adds one member of a bevel pair in its local shaft frame, then moves it to
// Params.Placement. ctx and doc must not be nil.
//
// The member is built at the world origin and moved afterwards, because the tooth
// Unions fail on bodies built at an offset.
//
// A spiral member is built by a serial join of overshooting teeth that decad trims once
// with a region bounded by the end planes and cap cones. Decad refuses those serial joins
// unless doc was made with a chain tolerance:
//
//	doc := decad.New(decad.WithChainTolerance(units.Millimeters(0.1)))
//
// A 14.5° pressure angle with a 20° spiral angle builds a solid whose mesh VerifyAll cannot
// verify at 0.1 mm, because the flanks cross the end cones at a very shallow angle. When
// decad refuses a boolean, the build retries with the next tooth overshoot and the other
// join order (see spiralOvershoots), so a spiral member can take several builds of about
// a minute each.
func Build(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil || doc == nil {
		return nil, fmt.Errorf("context and document must not be nil")
	}
	plan, err := prepareBuild(p)
	if err != nil {
		return nil, err
	}
	if err := recordParameters(doc, p); err != nil {
		return nil, err
	}
	member, err := buildMember(ctx, doc, nil, localShaft, nil, p, plan, false)
	if err != nil {
		return nil, err
	}
	apex, err := apexFrame(p)
	if err != nil {
		return nil, err
	}
	return placement.Place(ctx, member, apex)
}

// apexFrame turns Params.Placement into the frame that carries the build frame onto the world: the
// build apex lands on the target plane's normal at the driving heel station, the build X axis (the
// driving shaft) lands on the negated normal, and the build Y axis lands on U. Nil gives nil.
func apexFrame(p Params) (*r3.Frame, error) {
	if p.Placement == nil {
		return nil, nil
	}
	d, err := derive(p)
	if err != nil {
		return nil, err
	}
	heel, err := heelStation(p, d)
	if err != nil {
		return nil, err
	}
	n := p.Placement.N()
	apex := p.Placement.Origin().Add(n.Scale(heel))
	f, err := r3.NewFrame(apex, n.Scale(-1), p.Placement.U())
	if err != nil {
		return nil, fmt.Errorf("placement frame: %w", err)
	}
	return &f, nil
}

type memberBuildPlan struct {
	geometry     Params
	boreDiameter float64
	spiral       bool
}

func prepareBuild(p Params) (memberBuildPlan, error) {
	if p.Placement != nil && !p.Placement.IsValid() {
		return memberBuildPlan{}, fmt.Errorf("placement frame is not valid")
	}
	validationParams := p
	validationParams.BoreDiameter = 0
	if _, err := derive(validationParams); err != nil {
		return memberBuildPlan{}, err
	}
	geometryParams := validationParams
	geometryParams.SpiralAngle = 0
	spiral := p.SpiralAngle > 0
	if spiral {
		if err := validateSpiralBuild(p); err != nil {
			return memberBuildPlan{}, err
		}
	}
	boreDiameter := 0.0
	if p.EnableBore {
		var err error
		boreDiameter, err = ResolveBoreDiameter(p)
		if err != nil {
			return memberBuildPlan{}, err
		}
	}
	return memberBuildPlan{geometry: geometryParams, boreDiameter: boreDiameter, spiral: spiral}, nil
}

// buildMember builds one member. A straight member draws its sketches in c, a nil c meaning the document's root
// container, and its bodies land there. Its shaft is that of f, and a non-nil blank replaces the blank it would
// revolve itself; the blank must lie in c and revolve about that shaft. A spiral member builds in the root
// container about +X, and f and blank must be localShaft and nil.
func buildMember(ctx context.Context, doc *decad.Document, c *decad.Container, f shaftFrame, blank *decad.Body,
	p Params, plan memberBuildPlan, pinion bool) (*decad.Body, error) {
	var joined *decad.Body
	var err error
	if plan.spiral {
		joined, err = buildSpiralMember(ctx, doc, p, plan.geometry, pinion)
	} else {
		joined, err = buildStraightMember(ctx, doc, c, f, blank, p, plan.geometry)
	}
	if err != nil {
		return nil, err
	}
	if plan.boreDiameter == 0 {
		return joined, nil
	}
	joined, err = cutBore(ctx, doc, joined, f, plan.boreDiameter)
	if err != nil {
		return nil, fmt.Errorf("cut joined gear bore: %w", err)
	}
	return joined, nil
}

func buildStraightMember(ctx context.Context, doc *decad.Document, c *decad.Container, f shaftFrame,
	blank *decad.Body, p, geometryParams Params) (*decad.Body, error) {
	var err error
	if blank == nil {
		blank, err = revolveBlankIn(ctx, doc, c, f, geometryParams)
		if err != nil {
			return nil, fmt.Errorf("build reference blank: %w", err)
		}
	}
	// The root fillet is drawn where it fits and where decad is known to certify the tooth join (see
	// rootFilletMinVirtualTeeth). A member whose filleted join decad refuses anyway, as at some shaft angles, keeps
	// the sharp root it had before the fillet, after the bodies of the refused attempt leave the document.
	geometryParams.rootFillet = true
	_, filleted := rootFilletFor(geometryParams)
	before := map[*decad.Body]struct{}{}
	for _, b := range doc.Bodies() {
		before[b] = struct{}{}
	}
	joined, err := joinStraightTeeth(ctx, doc, c, f, blank, p, geometryParams, filleted)
	if err != nil && filleted && (errors.Is(err, decad.ErrUnsupported) || errors.Is(err, decad.ErrDegenerate)) {
		for _, b := range doc.Bodies() {
			if _, ok := before[b]; ok {
				continue
			}
			if err := decad.Remove(b).Do(ctx); err != nil {
				return nil, fmt.Errorf("remove the refused filleted tooth: %w", err)
			}
		}
		geometryParams.rootFillet = false
		joined, err = joinStraightTeeth(ctx, doc, c, f, blank, p, geometryParams, false)
	}
	if err != nil {
		return nil, err
	}
	return joined, nil
}

// joinStraightTeeth lofts one tooth, trims it, patterns it and joins it to blank. filleted tells that geometryParams
// carry a root fillet, which decides the mesh bound that the join is refined to.
func joinStraightTeeth(ctx context.Context, doc *decad.Document, c *decad.Container, f shaftFrame,
	blank *decad.Body, p, geometryParams Params, filleted bool) (*decad.Body, error) {
	tooth, err := buildPointToothIn(ctx, doc, c, f, geometryParams)
	if err != nil {
		return nil, fmt.Errorf("loft point tooth: %w", err)
	}
	toeCone, err := buildToeConeIn(ctx, doc, c, f, geometryParams)
	if err != nil {
		return nil, fmt.Errorf("build toe cone: %w", err)
	}
	toeKeeper, err := decad.Cut(tooth, toeCone).MatchingFaces().Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("trim tooth at toe: %w", err)
	}
	heelCone, err := buildHeelConeIn(ctx, doc, c, f, geometryParams)
	if err != nil {
		return nil, fmt.Errorf("build heel cone: %w", err)
	}
	trimmedTooth, err := decad.Intersect(toeKeeper, heelCone).MatchingFaces().Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("trim tooth at heel: %w", err)
	}

	copies, err := decad.PatternCopies(trimmedTooth, decad.CircularPattern{
		Center: r3.Vec{}, Axis: f.axis(), Count: p.Teeth,
	}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("pattern teeth: %w", err)
	}
	pattern := append([]*decad.Body{trimmedTooth}, copies...)
	// The sector join holds a 0.1 mm mesh bound at its cone caps. The corner check reads sections of the
	// finished gear and needs a bound of 0.05 mm or less after the bore cut, which loosens the join's bound
	// a little, so the join is built at the finer bound.
	bound := joinMeshBound
	if filleted {
		bound = filletedJoinMeshBound
	}
	operands := append([]*decad.Body{blank}, pattern...)
	joined, err := decad.Union(operands...).RefineTo(units.Millimeters(bound)).Do(ctx)
	switch {
	case err == nil:
		return joined, nil
	case errors.Is(err, decad.ErrUnsupported):
		// UnionRefined refuses a join it cannot build in one step at this bound, and commits nothing.
		// Its error says to call Union, then Refine; do that.
	default:
		return nil, fmt.Errorf("join straight tooth pattern: %w", err)
	}
	joined, err = decad.Union(append([]*decad.Body{blank}, pattern...)...).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("join straight tooth pattern: %w", err)
	}
	refined, err := decad.Refine(joined, units.Millimeters(bound)).Do(ctx)
	switch {
	case err == nil:
		joined = refined
	case errors.Is(err, decad.ErrUnsupported):
		// A gear with large sectors, such as module 4 with 4 to 32 teeth, needs more caps triangles than decad
		// refines, even at 0.08 mm. Keep the unrefined join: the corner check does not read such gears.
	default:
		return nil, fmt.Errorf("refine straight tooth join: %w", err)
	}
	return joined, nil
}
