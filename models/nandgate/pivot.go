package nandgate

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// A step is one straight line, or one arc about (cr, cz), of an r-z outline, starting at (r, z).
type step struct {
	r, z   float64
	arc    bool
	cr, cz float64
	cw     bool // the arc runs clockwise from this point
}

func line(r, z float64) step { return step{r: r, z: z} }

// run10 is where a root round of radius R, 10 degrees short of flat, meets its straight run-out: across and up.
func run10(R float64) (float64, float64) {
	return R * (1 - math.Sin(runAngle)), R * (1 - math.Cos(runAngle))
}

func footOf(R float64) float64 { return R * (1 - math.Tan(runAngle/2)) }

// section draws the closed outline in the plane through origin spanned by u and +Z.
func section(ctx context.Context, origin, u r3.Vec, steps []step) (*sketch.Sketch, *sketch.Profile, error) {
	frame, err := r3.NewFrame(origin, u, r3.Vec{Z: 1})
	if err != nil {
		return nil, nil, err
	}
	w := sketch.NewWorld()
	plane, err := w.CreatePlaneFromFrame(frame)
	if err != nil {
		return nil, nil, err
	}
	s, err := w.CreateSketch(plane)
	if err != nil {
		return nil, nil, err
	}
	pts := make([]*sketch.Point, len(steps))
	for i, p := range steps {
		// An arc's end is left free in one coordinate: the arc's radius fixes it.
		if prev := steps[(i+len(steps)-1)%len(steps)]; prev.arc {
			pts[i] = s.CreatePoint(p.r, p.z)
			if math.Abs(p.z-prev.cz) < 1e-9 {
				s.AddConstraint(sketch.NewVerticalDistance(s.Origin(), pts[i], p.z))
			} else {
				s.AddConstraint(sketch.NewHorizontalDistance(s.Origin(), pts[i], p.r))
			}
			continue
		}
		pts[i] = sketchcheck.DimensionPoint(s, p.r, p.z)
	}
	for i, p := range steps {
		a, b := pts[i], pts[(i+1)%len(pts)]
		switch {
		case !p.arc:
			s.CreateLine(a, b)
		case p.cw:
			s.CreateArc(sketchcheck.DimensionPoint(s, p.cr, p.cz), b, a)
		default:
			s.CreateArc(sketchcheck.DimensionPoint(s, p.cr, p.cz), a, b)
		}
	}
	if _, err := s.Solve(ctx); err != nil {
		return nil, nil, fmt.Errorf("solve: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, nil, fmt.Errorf("verify sketch: %w", err)
	}
	for _, p := range s.Profiles() {
		if p.Valid && len(p.Holes) == 0 {
			return s, p, nil
		}
	}
	return nil, nil, errors.New("no valid profile")
}

// turned spins an outline about the upright axis through (x, y).
func turned(ctx context.Context, doc *decad.Document, x, y float64, steps []step) (*decad.Body, error) {
	s, p, err := section(ctx, r3.Vec{X: x, Y: y}, r3.Vec{X: 1}, steps)
	if err != nil {
		return nil, err
	}
	axis := decad.SketchLine{Start: decad.Point2{}, End: decad.Point2{V: 1}}
	return decad.Revolve(doc, s, p, axis, decad.FullRevolution{}).Do(ctx)
}

// pivot is the grooved thrust seat with the post the lever turns on. The post's top is slotted for the retaining key.
func pivot(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	ox, oz := run10(outRoot)
	tx, tz := run10(topRoot)
	body, err := turned(ctx, doc, pivotX, pivotY, []step{
		line(0, wallTop-sunk),
		line(ringOut+footOf(outRoot), wallTop-sunk),
		line(ringOut+footOf(outRoot), wallTop),
		{r: ringOut + ox, z: wallTop + oz, arc: true, cr: ringOut + outRoot, cz: wallTop + outRoot, cw: true},
		line(ringOut, wallTop+outRoot),
		line(ringOut, ringZ),
		line(ringIn, ringZ),
		{r: ringIn, z: floorZ + lipR, arc: true, cr: ringIn - lipR, cz: floorZ + lipR, cw: true},
		line(ringIn-lipR, floorZ),
		line(pivotR+footOf(topRoot), floorZ),
		{r: pivotR + tx, z: floorZ + tz, arc: true, cr: pivotR + topRoot, cz: floorZ + topRoot, cw: true},
		line(pivotR, floorZ+topRoot),
		line(pivotR, leverHi+postOver),
		line(0, leverHi+postOver),
	})
	if err != nil {
		return nil, err
	}
	return keyed(ctx, doc, body, pivotX, pivotY, pivotR, leverHi)
}

// rail is an arc round the pivot under the long arm, from the lever at 0 degrees to the lever at sweep.
func rail(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	x, z := run10(railR)
	mid := sweep / 2 * math.Pi / 180
	s, p, err := section(ctx, r3.Vec{X: pivotX, Y: pivotY}, r3.Vec{X: -math.Sin(mid), Y: -math.Cos(mid)}, []step{
		line(railIn-footOf(railR), wallTop-sunk),
		line(railOut+footOf(railR), wallTop-sunk),
		line(railOut+footOf(railR), wallTop),
		{r: railOut + x, z: wallTop + z, arc: true, cr: railOut + railR, cz: wallTop + railR, cw: true},
		line(railOut, wallTop+railR),
		line(railOut, ringZ),
		line(railIn, ringZ),
		{r: railIn, z: wallTop + railR, arc: true, cr: railIn - railR, cz: wallTop + railR, cw: true},
		line(railIn-x, wallTop+z),
		line(railIn-footOf(railR), wallTop),
	})
	if err != nil {
		return nil, err
	}
	axis := decad.SketchLine{Start: decad.Point2{}, End: decad.Point2{V: 1}}
	return decad.Revolve(doc, s, p, axis, decad.SymmetricAngle{A: units.Degrees(sweep / 2)}).Do(ctx)
}
