package spurgear

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/sketch"
)

// toothDrawing holds the sketch points a drawn ordinary tooth leaves for the
// caller to join: the two root points and their coordinates.
type toothDrawing struct {
	rightRoot, leftRoot     *sketch.Point
	rightRootXY, leftRootXY point
}

// solveAndVerify solves s and requires it to be fully constrained. The stage
// names the sketch in any returned error.
func solveAndVerify(ctx context.Context, s *sketch.Sketch, stage string) error {
	if _, err := s.Solve(ctx); err != nil {
		return fmt.Errorf("%s: solve: %w", stage, err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return fmt.Errorf("%s: verify: %w", stage, err)
	}
	return nil
}

// singleProfile returns the only profile of s and requires it to be valid.
func singleProfile(s *sketch.Sketch, stage string) (*sketch.Profile, error) {
	profiles := s.Profiles()
	if len(profiles) != 1 {
		return nil, fmt.Errorf("%s: got %d profiles, expected 1", stage, len(profiles))
	}
	if !profiles[0].Valid {
		return nil, fmt.Errorf("%s: profile is not valid", stage)
	}
	return profiles[0], nil
}

// drawFlankPoints creates the dimensioned points of one flank. Every point
// takes both coordinate dimensions except the last (the tip) of a left flank,
// which takes one and leaves the radial relation to the tip arc.
func drawFlankPoints(s *sketch.Sketch, pts []point, leftFlank bool) []*sketch.Point {
	out := make([]*sketch.Point, len(pts))
	for i, q := range pts {
		if leftFlank && i == len(pts)-1 {
			out[i] = sketchcheck.DimensionArcEnd(s, q.x, q.y)
		} else {
			out[i] = sketchcheck.DimensionPoint(s, q.x, q.y)
		}
	}
	return out
}

// drawTooth draws the tooth's right radial line, right spline, tip arc, left
// spline and left radial line, and returns its root points. The root points are
// the base samples scaled out to the root circle. The root arcs are left to the
// caller. The index k names the tooth in errors.
func drawTooth(s *sketch.Sketch, d dimensions, left, right []point, k int) (*toothDrawing, error) {
	center := s.Origin()
	rightPts := drawFlankPoints(s, right, false)
	leftPts := drawFlankPoints(s, left, true)
	// The left root is created before the right root. It takes one dimension;
	// the root arc supplies its radius.
	leftRootXY := rootContact(left[0], d)
	rightRootXY := rootContact(right[0], d)
	leftRoot := sketchcheck.DimensionArcEnd(s, leftRootXY.x, leftRootXY.y)
	rightRoot := sketchcheck.DimensionPoint(s, rightRootXY.x, rightRootXY.y)

	s.CreateLine(rightRoot, rightPts[0])
	if _, err := s.CreateFitSpline(rightPts...); err != nil {
		return nil, fmt.Errorf("tooth %d right flank spline: %w", k, err)
	}
	last := len(rightPts) - 1
	s.CreateArc(center, rightPts[last], leftPts[last])
	// The left spline keeps its base-to-tip parameterization; the profile
	// walks it in reverse.
	if _, err := s.CreateFitSpline(leftPts...); err != nil {
		return nil, fmt.Errorf("tooth %d left flank spline: %w", k, err)
	}
	s.CreateLine(leftPts[0], leftRoot)
	return &toothDrawing{
		rightRoot: rightRoot, leftRoot: leftRoot,
		rightRootXY: rightRootXY, leftRootXY: leftRootXY,
	}, nil
}

// buildToothSection draws one ordinary tooth on plane, rotated by angle
// radians, and returns its solved, verified sketch and six-curve profile. It
// does not validate p; the caller must have done so.
func buildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, d dimensions, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: create sketch: %w", err)
	}
	// Sample one tooth at the supplied angle; no tooth-index rotation applies.
	left, right := sampleFlanks(d.pitch, d.base, d.base, d.tip, float64(p.Teeth), d.backlash, p.Samples, angle)
	t, err := drawTooth(s, d, left, right, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	// The bounded region uses this short arc in reverse, not the long arc.
	s.CreateArc(s.Origin(), t.rightRoot, t.leftRoot)
	if err := solveAndVerify(ctx, s, "tooth section"); err != nil {
		return nil, nil, err
	}
	profile, err := singleProfile(s, "tooth section")
	if err != nil {
		return nil, nil, err
	}
	if len(profile.Outer) != 6 {
		return nil, nil, fmt.Errorf("tooth section: got %d outer curves, expected 6", len(profile.Outer))
	}
	return s, profile, nil
}

// BuildToothSection draws one ordinary tooth on plane, rotated about the sketch
// origin by angle radians, and returns the solved, fully constrained sketch and
// its six-curve profile: right radial line, right spline, tip arc, left
// spline, left radial line and the short root arc. Dimensions are in millimeters.
// It applies no solid features, and it rejects a nonfinite angle and an
// embedded tooth (one whose base radius lies below its root radius).
func BuildToothSection(ctx context.Context, world *sketch.World, plane *sketch.Plane,
	p Params, angle float64) (*sketch.Sketch, *sketch.Profile, error) {
	if ctx == nil {
		return nil, nil, fmt.Errorf("tooth section: context is nil")
	}
	if world == nil {
		return nil, nil, fmt.Errorf("tooth section: world is nil")
	}
	if plane == nil {
		return nil, nil, fmt.Errorf("tooth section: plane is nil")
	}
	if err := validate(p); err != nil {
		return nil, nil, fmt.Errorf("tooth section: %w", err)
	}
	if math.IsNaN(angle) || math.IsInf(angle, 0) {
		return nil, nil, fmt.Errorf("tooth section: angle %v must be finite", angle)
	}
	d := derive(p)
	if d.base < d.root {
		return nil, nil, fmt.Errorf("tooth section: embedded flanks (base radius %v below root radius %v) are not supported",
			d.base, d.root)
	}
	return buildToothSection(ctx, world, plane, p, d, angle)
}
