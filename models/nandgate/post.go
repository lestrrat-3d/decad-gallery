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
)

const (
	postR, headR, root = 2.0, 3.0, 0.5
	footR              = postR + root
	flare, rim, tip    = 8.2, 9.2, 9.6 // world heights
	sink               = 1.0           // how far a post reaches into its host
)

// post is a flanged return-band post. It stands on its host at (x, y) in the host's own frame, its foot at height z0.
// base is the world height of the host's zero.
type post struct {
	name     string
	x, y, z0 float64
	base     float64
}

// The root is a round of radius rootR, tangent to the shaft, that stops runAngle short of lying flat on the host, then
// runs straight and tangent to the host's face at foot radius footR. The case is "Corners and roots" for the bevel gear.
const runAngle = 10 * math.Pi / 180

var (
	rootR = root / (1 - math.Tan(runAngle/2))        // 0.548, the largest that keeps footR
	runR  = postR + rootR - rootR*math.Sin(runAngle) // where the round meets the straight run-out
	runZ  = rootR * (1 - math.Cos(runAngle))         // above the foot
)

func (p post) heights() (float64, float64, float64) {
	return flare - p.base, rim - p.base, tip - p.base
}

// body revolves the post's outline, with its round and run-out at the foot.
func (p post) body(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	frame, err := r3.NewFrame(r3.Vec{Y: p.y}, r3.Vec{X: 1}, r3.Vec{Z: 1})
	if err != nil {
		return nil, err
	}
	w := sketch.NewWorld()
	plane, err := w.CreatePlaneFromFrame(frame)
	if err != nil {
		return nil, err
	}
	s, err := w.CreateSketch(plane)
	if err != nil {
		return nil, err
	}
	fl, ri, ti := p.heights()
	at := func(r, z float64) *sketch.Point { return sketchcheck.DimensionPoint(s, p.x+r, z) }
	low, out, foot := at(0, p.z0-sink), at(footR, p.z0-sink), at(footR, p.z0)
	centre, turn := at(postR+rootR, p.z0+rootR), at(runR, p.z0+runZ)
	neck := s.CreatePoint(p.x+postR, p.z0+rootR)
	s.AddConstraint(sketch.NewVerticalDistance(s.Origin(), neck, p.z0+rootR))
	under, edge, crown, top := at(postR, fl), at(headR, ri), at(headR, ti), at(0, ti)
	s.CreateLine(low, out)
	s.CreateLine(out, foot)
	s.CreateLine(foot, turn)
	s.CreateArc(centre, neck, turn)
	for _, l := range [][2]*sketch.Point{{neck, under}, {under, edge}, {edge, crown}, {crown, top}, {top, low}} {
		s.CreateLine(l[0], l[1])
	}
	if _, err := s.Solve(ctx); err != nil {
		return nil, fmt.Errorf("solve: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, s); err != nil {
		return nil, fmt.Errorf("verify sketch: %w", err)
	}
	var body *decad.Body
	for _, profile := range s.Profiles() {
		if !profile.Valid || len(profile.Holes) != 0 {
			continue
		}
		axis := decad.SketchLine{Start: decad.Point2{U: p.x, V: 0}, End: decad.Point2{U: p.x, V: 1}}
		if body, err = decad.Revolve(doc, s, profile, axis, decad.FullRevolution{}).Do(ctx); err != nil {
			return nil, fmt.Errorf("revolve: %w", err)
		}
		break
	}
	if body == nil {
		return nil, errors.New("no valid profile")
	}
	return body, nil
}
