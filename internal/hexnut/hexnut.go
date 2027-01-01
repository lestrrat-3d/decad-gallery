// Package hexnut constructs an ISO 4032 style hex nut of any size: a hexagonal prism with an optional round bore
// and a 30 degree chamfer on each face that starts at the bearing circle.
package hexnut

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

const (
	// ChamferAngle is the angle of the corner chamfer from the face, in degrees.
	ChamferAngle = 30.0

	// chamferMargin is how far the chamfer tool's cylinder clears the hexagon's corners.
	chamferMargin = 0.2
	// chamferReach is how far the chamfer tool's triangle extends past the nut's face.
	chamferReach = 0.3
)

// Size holds the nut dimensions in millimeters.
type Size struct {
	// Thread is the nominal thread diameter d. It is the bore diameter; the thread is not modeled.
	Thread float64
	// AcrossFlats is the wrench size s.
	AcrossFlats float64
	// Thickness is the nut height m.
	Thickness float64
	// BearingDiameter is the diameter dw of the flat bearing circle on each face.
	BearingDiameter float64
}

// AcrossCorners returns the distance e between opposite corners of the hexagon.
func (s Size) AcrossCorners() float64 {
	return s.AcrossFlats / math.Cos(math.Pi/6)
}

// Validate rejects a size that cannot build a nut.
func (s Size) Validate() error {
	if !(s.Thread > 0) || !(s.AcrossFlats > 0) || !(s.Thickness > 0) || !(s.BearingDiameter > 0) {
		return fmt.Errorf("hexnut: size dimensions must be positive")
	}
	if s.Thread >= s.BearingDiameter {
		return fmt.Errorf("hexnut: thread diameter must be below the bearing diameter")
	}
	if s.BearingDiameter >= s.AcrossFlats {
		return fmt.Errorf("hexnut: bearing diameter must be below the across-flats size")
	}
	return nil
}

// Options selects the optional features.
type Options struct {
	// Bore cuts the round hole of diameter Size.Thread through the nut.
	Bore bool
	// ChamferLower and ChamferUpper chamfer the corners of the lower and upper face.
	ChamferLower, ChamferUpper bool
}

// Result exposes the finished nut and the sketches that built it, all in the local frame. The local frame has
// its origin at the center of the lower face and +Z running from the lower face to the upper one.
type Result struct {
	Body *decad.Body
	// Hexagon is the hexagonal outline, with the bore when it is on, that is extruded along the axis.
	Hexagon *sketch.Sketch
	// Chamfer holds the axial sections of the rings cut from the corners of the chamfered faces. It is nil when both
	// chamfers are off.
	Chamfer *sketch.Sketch
}

// Build adds one nut to doc. A nil placement selects the local frame. ctx and doc must not be nil.
func Build(ctx context.Context, doc *decad.Document, s Size, o Options, placement *r3.Frame) (*Result, error) {
	if ctx == nil {
		return nil, fmt.Errorf("hexnut: context must not be nil")
	}
	if doc == nil {
		return nil, fmt.Errorf("hexnut: document must not be nil")
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	if placement != nil && !placement.IsValid() {
		return nil, fmt.Errorf("hexnut: placement must be a valid frame")
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("hexnut: before creating hexagon: %w", err)
	}

	r := &Result{}
	world := sketch.NewWorld()
	body, err := extrudeHexagon(ctx, doc, world, s, o, r)
	if err != nil {
		return nil, err
	}
	if o.ChamferLower || o.ChamferUpper {
		if body, err = cutChamfers(ctx, world, s, o, r, body); err != nil {
			return nil, err
		}
	}
	if placement != nil {
		transform, err := r3.FromFrame(*placement)
		if err != nil {
			return nil, fmt.Errorf("hexnut: create placement transform: %w", err)
		}
		if body, err = decad.Transform(body, transform).Do(ctx); err != nil {
			return nil, fmt.Errorf("hexnut: place nut body: %w", err)
		}
	}
	if !body.IsSolid() {
		return nil, fmt.Errorf("hexnut: verify nut body: body is not solid")
	}
	r.Body = body
	return r, nil
}

// extrudeHexagon extrudes the regular hexagon of AcrossFlats, with its round bore when on, along +Z by Thickness.
func extrudeHexagon(ctx context.Context, doc *decad.Document, world *sketch.World, size Size, o Options,
	r *Result) (*decad.Body, error) {
	s, err := world.CreateSketch(world.XY())
	if err != nil {
		return nil, fmt.Errorf("hexnut: create hexagon sketch: %w", err)
	}
	r.Hexagon = s
	hex, err := s.CreatePolygon(0, 0, 6, size.AcrossFlats/math.Sqrt(3))
	if err != nil {
		return nil, fmt.Errorf("hexnut: create hexagon: %w", err)
	}
	s.AddConstraint(
		sketch.NewCoincident(hex.Center, s.Origin()),
		// With the first corner on +X, a flat is parallel to X.
		sketch.NewHorizontal(hex.Sides[1]),
		// The center sits half the across-flats size from a flat; regularity makes the other flats follow.
		sketch.NewDistancePointLine(hex.Center, hex.Sides[1], size.AcrossFlats/2),
	)
	holes := 0
	if o.Bore {
		bore := s.CreateCircle(s.Origin(), size.Thread/2)
		s.AddConstraint(sketch.NewDiameter(bore, size.Thread))
		holes = 1
	}
	if err := solveFully(ctx, s); err != nil {
		return nil, fmt.Errorf("hexnut: hexagon sketch: %w", err)
	}
	var profile *sketch.Profile
	for _, candidate := range s.Profiles() {
		if !candidate.Valid || len(candidate.Holes) != holes {
			continue
		}
		if profile != nil {
			return nil, fmt.Errorf("hexnut: select hexagon profile: multiple valid profiles with %d holes", holes)
		}
		profile = candidate
	}
	if profile == nil {
		return nil, fmt.Errorf("hexnut: select hexagon profile: no valid profile with %d holes", holes)
	}
	prism, err := decad.Extrude(doc, s, profile, decad.Distance{D: units.Millimeters(size.Thickness), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("hexnut: extrude hexagon: %w", err)
	}
	return prism, nil
}

// cutChamfers cuts the 30 degree chamfers of the chosen faces in one cut. Each face's ring is a triangle revolved about
// the axis, all drawn in one sketch on the XZ plane with U as radius and V as height. On a thin nut the two cones meet
// inside the triangles or close beyond them, so one outline holds both rings there.
func cutChamfers(ctx context.Context, world *sketch.World, size Size, o Options, r *Result, body *decad.Body) (
	*decad.Body, error) {
	s, err := world.CreateSketch(world.XZ())
	if err != nil {
		return nil, fmt.Errorf("hexnut: create chamfer sketch: %w", err)
	}
	count := 1
	outerR := size.AcrossCorners()/2 + chamferMargin
	meetingR := size.BearingDiameter/2 + size.Thickness/2/chamferSlope()
	switch {
	case o.ChamferLower && o.ChamferUpper && meetingR < outerR+chamferMargin:
		drawJoinedChamfers(s, size, max(outerR, meetingR+chamferMargin))
	case o.ChamferLower && o.ChamferUpper:
		drawChamfer(s, size, outerR, 1, 0)
		drawChamfer(s, size, outerR, -1, size.Thickness)
		count = 2
	case o.ChamferLower:
		// The ring points up into the nut from the lower face.
		drawChamfer(s, size, outerR, 1, 0)
	default:
		drawChamfer(s, size, outerR, -1, size.Thickness)
	}
	if err := solveFully(ctx, s); err != nil {
		return nil, fmt.Errorf("hexnut: chamfer sketch: %w", err)
	}
	profiles := s.Profiles()
	if len(profiles) != count {
		return nil, fmt.Errorf("hexnut: select chamfer profiles: got %d, want %d", len(profiles), count)
	}
	for _, p := range profiles {
		if !p.Valid {
			return nil, fmt.Errorf("hexnut: select chamfer profiles: a region is not valid")
		}
	}
	r.Chamfer = s
	axis := decad.SketchLine{Start: decad.Point2{U: 0, V: 0}, End: decad.Point2{U: 0, V: 1}}
	if body, err = decad.CutRevolve(body, s, profiles, axis, decad.FullRevolution{}).Do(ctx); err != nil {
		return nil, fmt.Errorf("hexnut: cut chamfers: %w", err)
	}
	return body, nil
}

// chamferSlope is how far the chamfer cone rises from the face for each mm outward.
func chamferSlope() float64 { return math.Tan(ChamferAngle * math.Pi / 180) }

// drawBase draws the side of one ring that lies beyond its face, from the cone out to outerR, and holds both its ends.
// The ring reaches past the face so that no side lies in the nut's face, and outerR clears the hexagon's corners.
func drawBase(s *sketch.Sketch, size Size, outerR, sign, face float64) *sketch.Line {
	origin := s.Origin()
	startR, startZ := size.BearingDiameter/2-chamferReach/chamferSlope(), face-sign*chamferReach
	start, foot := s.CreatePoint(startR, startZ), s.CreatePoint(outerR, startZ)
	base := s.CreateLine(start, foot)
	s.AddConstraint(
		sketch.NewHorizontalDistance(origin, foot, outerR),
		sketch.NewVerticalDistance(origin, foot, startZ),
		sketch.NewHorizontal(base),
		// The cone passes through the bearing circle on the face.
		sketch.NewHorizontalDistance(origin, start, startR),
	)
	return base
}

// drawChamfer draws the section of one face's ring, a triangle. sign points into the nut from the face, and face is the
// face's height. The slanted side lies on the chamfer cone, which meets the face at the bearing circle.
func drawChamfer(s *sketch.Sketch, size Size, outerR, sign, face float64) {
	base := drawBase(s, size, outerR, sign, face)
	corner := s.CreatePoint(outerR, face+sign*(outerR-size.BearingDiameter/2)*chamferSlope())
	cone := s.CreateLine(base.Start, corner)
	side := s.CreateLine(base.End, corner)
	s.AddConstraint(sketch.NewVertical(side), sketch.NewAngle(base, cone, sign*ChamferAngle))
}

// drawJoinedChamfers draws both rings as one outline, whose slanted sides end where the two cones meet.
func drawJoinedChamfers(s *sketch.Sketch, size Size, outerR float64) {
	lower, upper := drawBase(s, size, outerR, 1, 0), drawBase(s, size, outerR, -1, size.Thickness)
	meeting := s.CreatePoint(size.BearingDiameter/2+size.Thickness/2/chamferSlope(), size.Thickness/2)
	s.CreateLine(lower.End, upper.End)
	s.AddConstraint(
		sketch.NewAngle(lower, s.CreateLine(lower.Start, meeting), ChamferAngle),
		sketch.NewAngle(upper, s.CreateLine(upper.Start, meeting), -ChamferAngle),
	)
}

// solveFully solves s and requires it fully constrained.
func solveFully(ctx context.Context, s *sketch.Sketch) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("solve: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	return nil
}
