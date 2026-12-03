package disclockcoupon

import (
	"context"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// guidedBar makes the bar and its horizontal runner as one profile. The long
// runner is trapped below the cover to limit pitch under load at the grip.
func guidedBar(ctx context.Context, doc *decad.Document, top float64) (*decad.Body, error) {
	frame, err := r3.NewFrame(r3.Vec{Y: barWidth / 2}, r3.Vec{X: 1}, r3.Vec{Z: 1})
	if err != nil {
		return nil, err
	}
	world := sketch.NewWorld()
	plane, err := world.CreatePlaneFromFrame(frame)
	if err != nil {
		return nil, err
	}
	s, err := world.CreateSketch(plane)
	if err != nil {
		return nil, err
	}
	const round = 0.5
	right := barStart + barLength
	shelf := runnerZ + runnerHeight
	a := s.CreatePoint(runnerStart, runnerZ)
	b := s.CreatePoint(runnerEnd, runnerZ)
	c := s.CreatePoint(runnerEnd, shelf)
	d := s.CreatePoint(right+round, shelf)
	e := s.CreatePoint(right, shelf+round)
	f := s.CreatePoint(right, top)
	g := s.CreatePoint(barStart, top)
	h := s.CreatePoint(barStart, shelf+round)
	i := s.CreatePoint(barStart-round, shelf)
	j := s.CreatePoint(runnerStart, shelf)
	bottom := s.CreateLine(a, b)
	heel := s.CreateLine(b, c)
	outerFoot := s.CreateLine(c, d)
	outerRoot := s.CreateArc(s.CreatePoint(right+round, shelf+round), e, d)
	back := s.CreateLine(e, f)
	grip := s.CreateLine(f, g)
	front := s.CreateLine(g, h)
	innerRoot := s.CreateArc(s.CreatePoint(barStart-round, shelf+round), i, h)
	innerFoot := s.CreateLine(i, j)
	nose := s.CreateLine(j, a)
	o := s.Origin()
	s.AddConstraint(
		sketch.NewHorizontal(bottom), sketch.NewVertical(heel), sketch.NewHorizontal(outerFoot), sketch.NewVertical(back),
		sketch.NewHorizontal(grip), sketch.NewVertical(front),
		sketch.NewHorizontal(innerFoot), sketch.NewVertical(nose),
		sketch.NewDistancePointLine(o, bottom, runnerZ), sketch.NewDistancePointLine(o, heel, runnerEnd),
		sketch.NewDistancePointLine(o, outerFoot, shelf), sketch.NewDistancePointLine(o, back, right),
		sketch.NewDistancePointLine(o, grip, top), sketch.NewDistancePointLine(o, front, barStart),
		sketch.NewDistancePointLine(o, innerFoot, shelf), sketch.NewDistancePointLine(o, nose, runnerStart),
		sketch.NewRadius(innerRoot, round), sketch.NewTangent(front, innerRoot), sketch.NewTangent(innerFoot, innerRoot),
		sketch.NewRadius(outerRoot, round), sketch.NewTangent(back, outerRoot), sketch.NewTangent(outerFoot, outerRoot),
	)
	return extrude(ctx, doc, s, 0, barWidth)
}
