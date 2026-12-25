// Package nandgate builds a mechanical NAND gate as a module, and modules joined by a snap link.
package nandgate

import (
	"context"
	"fmt"
	"math"
	"slices"

	"github.com/lestrrat-3d/decad"
)

const (
	gap     = 0.35
	laneA   = 13.6   // input A's lane; input B's is at -laneA
	outLane = -laneA // the output's lane as the parts are drawn, in line with input B

	pivotX  = 64.4 // the lever's post stands on the module's centre line, so the lever fits either way round
	ringZ   = 7.6  // the lever's seat
	floorZ  = 6.2  // the groove between the seat and the post
	ringIn  = 3.9
	ringOut = 4.5
	hubZ    = ringZ + gap // the lever's hub reaches down to its seat
	leverZ  = 10.95       // the lever's arms clear the band posts even when the lever tips
	leverT  = 3.0
	leverHi = leverZ + leverT               // the lever's top, which the key holds down
	topRoot = 0.5                           // post root
	outRoot = 0.5                           // the seat's root on the plate
	lipR    = 0.2                           // groove outer corner
	sunk    = 1.0                           // how far a post reaches into its host
	slotX   = -37.0                         // shuttle slot centre from the carriage lug's zero
	outX    = pivotX + gap - slotX - stroke // carriage lug x at travel 0
	plateT  = 4.0
	wallTop = 5.7
	stroke  = 9.4        // output travel, between the carriage's two stops
	postX   = outX + 7.4 // the carriage's stop post, in the groove under the carriage

	nextX = outX + linkSpan // from one module to the next
)

// The plate's extent in a module's own frame.
const (
	plateX0 = -10.0
	plateX2 = nextX + plateX0 - joinGap
	halfW   = 27.0
)

// Modules join with T-shaped tongues in the plate: one at each input lane drops into the socket at the end of the lane
// of the module before it. Its square shoulders hold the modules together, with joinGap of play, while the link pushes
// and pulls.
const (
	joinGap   = 0.25
	joinNeck  = 2.6 // half the tongue where it leaves the plate
	joinWide  = 4.4 // half its head
	joinDepth = 8.0
	joinHead  = 4.0 // the head's length
)

// Two sprung arms at the plate's end clip joined modules together. Each reaches into a pocket under the next module's
// plate, where a ridge on its side catches in a groove. The ridge slopes both ways, so a firm pull parts the modules.
const (
	clipIn, clipOut = 4.6, 6.6 // the arm's sides, from the centre line
	clipSlit        = 2.2      // the room the arm springs into
	clipBack        = 1.2      // the room on its ridge's side
	clipRoot        = 143.0
	clipReach       = 5.0 // into the next plate
	clipTop         = -1.35
	clipRidge       = -2.6 // the ridge's height
	clipCatch       = 0.5  // how far the ridge reaches past the pocket's side, and so how far the arm springs
	clipEase        = 0.2  // the ridge's clearance in its groove
	clipEnd         = plateX2 + joinGap + clipReach
	pocketTop       = clipTop + gap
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

// The bias band's post on the base, on either side of the centre line. The band runs outside the link.
const (
	bandX = 139.65
	bandY = 22.0
)

// Base builds one module's base: the plate with its joints, and everything that stands on it. Both halves are alike,
// so the output can run on either lane.
func Base(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	tongue := func(y float64) []vertex {
		const end, shoulder = plateX0 - joinDepth, plateX0 - joinDepth + joinHead
		return []vertex{{plateX0, y + joinNeck, 0.5}, {shoulder, y + joinNeck, 0.5}, {shoulder, y + joinWide, 0.5},
			{end, y + joinWide, 1}, {end, y - joinWide, 1}, {shoulder, y - joinWide, 0.5}, {shoulder, y - joinNeck, 0.5},
			{plateX0, y - joinNeck, 0.5}}
	}
	body, err := prism(ctx, doc, -plateT, 0, slices.Concat([]vertex{
		{plateX0, -halfW, 0}, {plateX2, -halfW, 0},
		{plateX2, -clipOut, 0}, {clipEnd, -clipOut, 0}, {clipEnd, -clipIn, 0}, {plateX2, -clipIn, 0},
		{plateX2, clipIn, 0}, {clipEnd, clipIn, 0}, {clipEnd, clipOut, 0}, {plateX2, clipOut, 0},
		{plateX2, halfW, 0}, {plateX0, halfW, 0},
	}, tongue(laneA), tongue(-laneA)))
	if err != nil {
		return nil, fmt.Errorf("plate: %w", err)
	}
	if body, err = apply(ctx, doc, body, union, raised()); err != nil {
		return nil, err
	}
	cuts := footTracks()
	for _, side := range []float64{1, -1} {
		cuts = append(cuts, joinSocket(side*laneA), clipSlits(side),
			clipPocket(side*clipOut, side), clipPocket(side*(2*laneA-clipOut), -side))
	}
	if body, err = apply(ctx, doc, body, cut, cuts); err != nil {
		return nil, err
	}
	return apply(ctx, doc, body, union, []maker{clipRidgeAt(1), clipRidgeAt(-1)})
}

// joinSocket is the cut at the end of the lane at y that takes the next module's tongue.
func joinSocket(y float64) maker {
	return maker{"join socket", func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
		// Every face stands joinGap off the tongue's. The lips' corners are cut at 45 degrees, clear of the
		// rounds on the tongue.
		const (
			end, mouth = plateX2 - joinDepth, plateX2 + 1
			lip        = plateX2 - joinDepth + joinHead + 2*joinGap
			neck, wide = joinNeck + joinGap, joinWide + joinGap
			flare      = 0.4
		)
		return prism(ctx, doc, -plateT-1, 1, []vertex{{end, y - wide, 0.5}, {lip, y - wide, 0}, {lip, y - neck - flare, 0}, {lip + flare, y - neck, 0},
			{plateX2 - flare, y - neck, 0}, {mouth, y - neck - flare - 1, 0}, {mouth, y + neck + flare + 1, 0},
			{plateX2 - flare, y + neck, 0}, {lip + flare, y + neck, 0}, {lip, y + neck + flare, 0}, {lip, y + wide, 0}, {end, y + wide, 0.5}})
	}}
}

// clipSlits frees one clip arm from the plate and lowers its end.
func clipSlits(side float64) maker {
	return maker{"clip slits", func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
		between := func(a, b, r float64) []vertex {
			y0, y1 := math.Min(side*a, side*b), math.Max(side*a, side*b)
			return []vertex{{clipRoot, y0, r}, {plateX2 + 1, y0, 0}, {plateX2 + 1, y1, 0}, {clipRoot, y1, r}}
		}
		tool, err := prism(ctx, doc, -plateT-1, 1, between(clipIn-clipSlit, clipIn, 1))
		if err != nil {
			return nil, err
		}
		back, err := prism(ctx, doc, -plateT-1, 1, between(clipOut, clipOut+clipBack, 0.5))
		if err != nil {
			return nil, err
		}
		if tool, err = union(ctx, tool, back); err != nil {
			return nil, err
		}
		y0, y1 := math.Min(side*(clipIn-1), side*(clipOut+1)), math.Max(side*(clipIn-1), side*(clipOut+1))
		top, err := prism(ctx, doc, clipTop, 2, box(plateX2, y0, clipEnd+1, y1))
		if err != nil {
			return nil, err
		}
		return union(ctx, tool, top)
	}}
}

// clipRidgeAt is the ridge on one clip arm's outer side.
func clipRidgeAt(side float64) maker {
	return maker{"clip ridge", func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
		const out, in, length = joinGap + clipCatch, 0.5, 3.0
		tool, err := sidePrism(ctx, doc, facing(side, []vertex{{-in, clipRidge - out - in, 0}, {out, clipRidge, 0},
			{-in, clipRidge + out + in, 0}}), length)
		if err != nil {
			return nil, err
		}
		return quarterTurn(ctx, tool, clipEnd-0.75-length/2, side*clipOut)
	}}
}

// clipPocket is a cut under the plate's front edge that takes a clip whose ridge side lies at y and faces side.
func clipPocket(y, side float64) maker {
	return maker{"clip pocket", func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
		const (
			near  = joinGap // the pocket's side, from the arm's
			far   = -(clipOut - clipIn + clipCatch + 0.5)
			reach = clipCatch + clipEase*math.Sqrt2 // the groove's depth past that side
			deep  = clipReach + 0.5
		)
		tool, err := sidePrism(ctx, doc, facing(side, []vertex{{far, -plateT - 1, 0}, {near, -plateT - 1, 0},
			{near, clipRidge - reach, 0}, {near + reach, clipRidge, 0}, {near, clipRidge + reach, 0},
			{near, pocketTop, 0}, {far, pocketTop, 0}}), deep+1)
		if err != nil {
			return nil, err
		}
		return quarterTurn(ctx, tool, plateX0+(deep-1)/2, y)
	}}
}

// facing mirrors an outline across its first axis when side is -1.
func facing(side float64, o []vertex) []vertex {
	if side > 0 {
		return o
	}
	o = slices.Clone(o)
	for i := range o {
		o[i].x = -o[i].x
	}
	slices.Reverse(o)
	return o
}

// raised lists the features that stand on the plate.
func raised() []maker {
	const (
		slide    = 5.35        // from a lane's middle to its guide walls
		lug      = 8.36        // and to the walls beside a stop lug
		in0, in1 = -4.5, 13.2  // the input lugs' recess
		in2      = 45.4        // the front walls' end, clear of the carrier's fork and the shuttle
		out0     = outX - 14.6 // the outer walls begin again, clear of the shuttle's arm
		out1     = outX + 4 + stroke + gap
		out2     = 142.0
		neck     = 4.36 // beside the carrier
		inner    = laneA - slide
		innerLug = laneA - lug
		outer    = laneA + slide
		outerLug = laneA + lug
	)
	wall := func(name string, o []vertex) maker {
		return maker{name, func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
			return prism(ctx, doc, -1, wallTop, o)
		}}
	}
	out := []maker{
		// Between the inputs, with the carrier's channel open to the back.
		wall("front wall", []vertex{{plateX0, -inner, 0}, {in0, -inner, 1}, {in0, -innerLug, 0}, {in1, -innerLug, 0},
			{in1, -inner, 1}, {in2, -inner, 0}, {in2, -neck, 0}, {16, -neck, 0.5}, {16, neck, 0.5}, {in2, neck, 0},
			{in2, inner, 0}, {in1, inner, 1}, {in1, innerLug, 0}, {in0, innerLug, 0}, {in0, inner, 1}, {plateX0, inner, 0}}),
		// Between the output lanes.
		wall("back wall", []vertex{{71, -innerLug, 0}, {out1, -innerLug, 0.5}, {out1, -inner, 0}, {out2, -inner, 0},
			{out2, inner, 0}, {out1, inner, 0}, {out1, innerLug, 0.5}, {71, innerLug, 0}}),
		{"pivot", pivot},
	}
	for _, side := range []float64{1, -1} {
		out = append(out,
			wall("outer front wall", flipY(side, []vertex{{plateX0, outer, 0}, {in0, outer, 1}, {in0, outerLug, 0},
				{in1, outerLug, 0}, {in1, outer, 1}, {in2, outer, 0}, {in2, halfW, 0}, {plateX0, halfW, 0}})),
			wall("outer back wall", flipY(side, []vertex{{out0, outerLug, 0}, {out1, outerLug, 0}, {out1, outer, 1},
				{out2 + 5, outer, 0}, {out2 + 5, halfW, 0}, {out0, halfW, 0}})),
			maker{"stop post", func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
				return prism(ctx, doc, -1, 2, rounded(postX-1, side*laneA-1.5, postX+1, side*laneA+1.5))
			}},
			maker{"band post", post{"P4", bandX, side * bandY, wallTop, 0}.body})
	}
	return out
}

// flipY mirrors an outline across the module's centre line when side is -1.
func flipY(side float64, o []vertex) []vertex {
	if side > 0 {
		return o
	}
	o = slices.Clone(o)
	for i := range o {
		o[i].y = -o[i].y
	}
	slices.Reverse(o)
	return o
}
