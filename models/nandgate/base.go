// Package nandgate builds a mechanical NAND gate as a module, and modules joined by a snap link.
package nandgate

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
)

const (
	gap     = 0.35
	laneA   = 24.0  // input A's lane
	outLane = -46.0 // the output lug's lane

	pivotX  = 42.4 // the lever pivot
	pivotY  = -10.0
	leverZ  = ringZ + gap
	leverT  = 3.0
	floorZ  = 8.4  // groove floor
	ringZ   = 10.0 // thrust ring and rail top
	ringIn  = 4.35
	ringOut = 5.17
	topRoot = 0.6             // post root
	outRoot = 0.5             // shoulder root on the wall top
	lipR    = 0.5             // groove outer corner
	leverHi = leverZ + leverT // the lever's top, which the key holds down
	sunk    = 1.0             // how far the pivot and rail reach into the wall
	railIn  = 23.5
	railOut = 25.5
	railR   = 1.0
	sweep   = 19.3                       // degrees
	slotX   = -14.7                      // shuttle slot centre from the carriage lug's zero
	outX    = pivotX + gap - slotX - 9.4 // carriage lug x at travel 0
	plateT  = 4.0
	wallTop = 5.7
	stroke  = 9.4        // output travel, between the carriage's two stops
	postX   = outX + 7.4 // the carriage's stop post, in the groove under the carriage
)

// The next module stands where its input A takes this one's output: these offsets from this one.
const (
	nextX = outX + linkSpan
	nextY = outLane - laneA
)

// The plate's extent in a gate's own frame. A strip under the output lane runs on to plateX2, where the next module
// joins, and carries the band posts.
const (
	plateX0, plateX1 = -10.0, 72.0
	plateX2          = nextX + plateX0 - joinGap
	plateY0, plateY1 = -60.0, 35.0
	stripY           = -35.5
)

// Modules join with a dovetail in the plate: a tongue at each input lane drops into the socket at the end of the output
// lane of the module before it. It holds the two lanes in line while the link pushes and pulls.
const (
	joinGap   = 0.25
	joinNeck  = 3.0 // half the tongue where it leaves the plate
	joinWide  = 4.4 // half the tongue at its end
	joinDepth = 8.0
)

// maker builds one tool body in the first gate's place.
type maker struct {
	name string
	make func(context.Context, *decad.Document) (*decad.Body, error)
}

// boolean joins a tool to the body or cuts it away.
type boolean func(ctx context.Context, body, tool *decad.Body) (*decad.Body, error)

func union(ctx context.Context, body, tool *decad.Body) (*decad.Body, error) {
	return decad.Union(body, tool).Do(ctx)
}

func cut(ctx context.Context, body, tool *decad.Body) (*decad.Body, error) {
	return decad.Cut(body, tool).Do(ctx)
}

// apply builds each tool in turn and applies it to the body.
func apply(ctx context.Context, doc *decad.Document, body *decad.Body, op boolean, makers []maker) (*decad.Body, error) {
	for _, m := range makers {
		tool, err := m.make(ctx, doc)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", m.name, err)
		}
		if body, err = op(ctx, body, tool); err != nil {
			return nil, fmt.Errorf("%s: %w", m.name, err)
		}
	}
	return body, nil
}

// Every module has two bias band posts on its band wall. A gate that drives another gate stretches its band to the far
// post, the last gate to the near one. The foot circles stay 0.0047 inside the wall's face.
const (
	p4Y               = -38.14
	bandFar, bandNear = 106.0, 81.0
)

// Base builds one module's base: the plate with its joints, and everything that stands on it.
func Base(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	body, err := prism(ctx, doc, -plateT, 0, []vertex{
		{plateX0, plateY0, 0}, {plateX2, plateY0, 0}, {plateX2, stripY, 0}, {plateX1, stripY, 0}, {plateX1, plateY1, 0},
		{plateX0, plateY1, 0},
		{plateX0, laneA + joinNeck, 0}, {plateX0 - joinDepth, laneA + joinWide, 0},
		{plateX0 - joinDepth, laneA - joinWide, 0}, {plateX0, laneA - joinNeck, 0},
		{plateX0, -laneA + joinNeck, 0}, {plateX0 - joinDepth, -laneA + joinWide, 0},
		{plateX0 - joinDepth, -laneA - joinWide, 0}, {plateX0, -laneA - joinNeck, 0},
	})
	if err != nil {
		return nil, fmt.Errorf("plate: %w", err)
	}
	makers := append(raised(), bandWall(bandFar),
		maker{"far band post", post{"P4", bandFar, p4Y, wallTop, 0}.body},
		maker{"near band post", post{"P5", bandNear, p4Y, wallTop, 0}.body})
	if body, err = apply(ctx, doc, body, union, makers); err != nil {
		return nil, err
	}
	return apply(ctx, doc, body, cut, append(footTracks(), joinSocket()))
}

// joinSocket is the cut at the end of the output lane that takes the next module's tongue.
func joinSocket() maker {
	return maker{"join socket", func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
		// The sides stand joinGap off the tongue's, measured square to them; the mouth runs on past the plate.
		slope := (joinWide - joinNeck) / joinDepth
		off := joinGap * math.Hypot(1, slope)
		half := func(x float64) float64 { return joinNeck + slope*(plateX2+joinGap-x) + off }
		x0, x1 := plateX2-joinDepth, plateX2+1
		return prism(ctx, doc, -plateT-1, 1, []vertex{{x0, outLane - half(x0), 0}, {x1, outLane - half(x1), 0},
			{x1, outLane + half(x1), 0}, {x0, outLane + half(x0), 0}})
	}}
}

// bandWall is the guide wall below the output lane. It runs on to 4 past the band post at x. Beyond the plate's first
// gate it narrows to the post's width, which keeps it on the plate there.
func bandWall(x float64) maker {
	const (
		x0       = plateX0
		in0, in1 = -4.5, 13.2
		r0, r1   = 20.0, outX + 4 + stroke + gap
		ledgeY   = stripY
	)
	end := x + 4
	o := []vertex{{x0, -40.64, 0}, {r0, -40.64, 0}, {r0, -37.64, 0}, {r1, -37.64, 0}, {r1, -40.64, 1}, {end, -40.64, 0},
		{end, ledgeY, 0}, {plateX1, ledgeY, 0}, {plateX1, -29.35, 0}, {in1, -29.35, 1}, {in1, -32.36, 0},
		{in0, -32.36, 0}, {in0, -29.35, 1}, {x0, -29.35, 0}}
	return maker{"band wall", func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
		return prism(ctx, doc, -1, wallTop, o)
	}}
}

// raised lists the features that stand on the plate.
func raised() []maker {
	const (
		x0, x1   = plateX0, plateX1
		in0, in1 = -4.5, 13.2                    // input lug recess
		r0, r1   = 20.0, outX + 4 + stroke + gap // the recess ends clear of the lug: the post alone stops it
	)
	var out []maker
	for i, o := range [][]vertex{
		{{x0, 29.35, 0}, {in0, 29.35, 1}, {in0, 32.36, 0}, {in1, 32.36, 0}, {in1, 29.35, 1}, {x1, 29.35, 0},
			{x1, 35, 0}, {x0, 35, 0}},
		{{x0, 4.36, 0}, {x1, 4.36, 0}, {x1, 18.65, 0}, {in1, 18.65, 1}, {in1, 15.65, 0}, {in0, 15.65, 0},
			{in0, 18.65, 1}, {x0, 18.65, 0}},
		{{x0, -18.65, 0}, {in0, -18.65, 1}, {in0, -15.65, 0}, {in1, -15.65, 0}, {in1, -18.65, 1}, {x1, -18.65, 0},
			{x1, -4.36, 0}, {x0, -4.36, 0}},
		{{x0, -60, 0}, {x1, -60, 0}, {x1, -51.37, 0}, {r1 + 0.02, -51.37, 1}, {r1 + 0.02, -54.87, 0}, {r0, -54.87, 0},
			{r0, -51.37, 0}, {x0, -51.37, 0}},
	} {
		out = append(out, maker{fmt.Sprintf("wall %d", i+1),
			func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
				return prism(ctx, doc, -1, wallTop, o)
			}})
	}
	return append(out,
		maker{"stop post", func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
			return prism(ctx, doc, -1, 2, rounded(postX-1, outLane-1.5, postX+1, outLane+1.5))
		}},
		maker{"pivot", pivot}, maker{"rail", rail})
}
