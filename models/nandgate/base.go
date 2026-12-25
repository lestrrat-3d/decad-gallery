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
	laneA   = 13.05  // input A's lane; input B's is at -laneA
	outLane = -laneA // the output's lane as the parts are drawn, in line with input B

	pivotX  = 38.0 // the lever's post stands on the module's centre line, so the lever fits either way round
	ringZ   = 7.6  // the lever's seat
	floorZ  = 6.2  // the groove between the seat and the post
	ringIn  = 3.9
	ringOut = 4.5
	hubZ    = ringZ + gap // the lever's hub reaches down to its seat
	leverZ  = 10.95       // the lever's arms clear the band posts even when the lever tips
	leverT  = 3.0
	leverHi = leverZ + leverT // the lever's top, which the key holds down
	topRoot = 0.5             // post root
	outRoot = 0.5             // the seat's root on the plate
	lipR    = 0.2             // groove outer corner
	sunk    = 1.0             // how far a post reaches into its host
	plateT  = 4.0
	wallTop = 5.7
	stroke  = 9.4 // the output's travel, and an input's between its stops

	nextX = carriageHook + linkSpan - inputHook // from one module to the next, about 72.8
)

// The plate's extent in a module's own frame.
const (
	plateX0 = -10.0
	plateX2 = nextX + plateX0 - joinGap
	halfW   = 25.9
)

// Modules join with T-shaped tongues in the plate: one at each input lane drops into the socket at the end of the lane
// of the module before it. Its square shoulders hold the modules together, with joinGap of play, while the link pushes
// and pulls.
const (
	joinGap   = 0.25
	joinNeck  = 2.6 // half the tongue where it leaves the plate
	joinWide  = 4.2 // half its head
	joinDepth = 8.0
	joinHead  = 4.0 // the head's length
)

// Two sprung arms at the plate's end clip joined modules together. Each reaches into a pocket under the next module's
// plate, where a ridge on its side catches in a groove. The ridge slopes both ways, so a firm pull parts the modules.
const (
	clipIn, clipOut = 2.0, 4.0 // the arm's sides, from the centre line
	clipBack        = 1.2      // the room on its ridge's side
	clipRoot        = plateX2 - 13.3
	clipReach       = 5.0 // into the next plate
	clipTop         = -1.35
	clipRidge       = -2.6 // the ridge's height
	clipCatch       = 0.5  // how far the ridge reaches past the pocket's side, and so how far the arm springs
	clipEase        = 0.2  // the ridge's clearance in its groove
	clipEnd         = plateX2 + joinGap + clipReach
	pocketTop       = clipTop + gap
)

// round is the radius of a base's small corners.
const round = 0.6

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

// The return band's pin on the base, on either side of the centre line. The band runs over the outer front wall to the
// lever's free end.
const (
	bandX = -5.4  // 2 mm of wall stays between its slot and the plate's front
	bandY = 22.85 // midway across the outer front wall
)

// Base builds one module's base: the plate with its joints, and everything that stands on it. Both halves are alike,
// so the output can run on either lane.
func Base(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	tongue := func(y float64) []vertex {
		const end, shoulder = plateX0 - joinDepth, plateX0 - joinDepth + joinHead
		return []vertex{{plateX0, y + joinNeck, round}, {shoulder, y + joinNeck, round}, {shoulder, y + joinWide, round},
			{end, y + joinWide, 1}, {end, y - joinWide, 1}, {shoulder, y - joinWide, round}, {shoulder, y - joinNeck, round},
			{plateX0, y - joinNeck, round}}
	}
	const backR = clipBack/2 - 0.01 // the roots of the slits behind the clips
	body, err := prism(ctx, doc, -plateT, 0, slices.Concat([]vertex{
		{plateX0, -halfW, 0}, {plateX2, -halfW, 0},
		{plateX2, -clipOut - clipBack, 0}, {clipRoot, -clipOut - clipBack, backR}, {clipRoot, -clipOut, backR}, {clipEnd, -clipOut, 0},
		{clipEnd, -clipIn, 0}, {clipRoot, -clipIn, 1}, {clipRoot, clipIn, 1}, {clipEnd, clipIn, 0},
		{clipEnd, clipOut, 0}, {clipRoot, clipOut, backR}, {clipRoot, clipOut + clipBack, backR}, {plateX2, clipOut + clipBack, 0},
		{plateX2, halfW, 0}, {plateX0, halfW, 0},
	}, tongue(laneA), tongue(-laneA)))
	if err != nil {
		return nil, fmt.Errorf("plate: %w", err)
	}
	// The cuts that meet the most edges come first, while Decad still holds the plate exactly there.
	cuts := append([]maker{clipLowered(-clipOut, clipOut), clipPockets()}, sideBevels(plateX0, plateX2+1, 0, halfW)...)
	cuts = append(cuts, footTracks()...)
	cuts = append(cuts, joinSocket(laneA), joinSocket(-laneA))
	if body, err = apply(ctx, doc, body, cut, cuts); err != nil {
		return nil, err
	}
	if body, err = apply(ctx, doc, body, union, append([]maker{clipRidgeAt(clipOut, 1), clipRidgeAt(-clipOut, -1)}, raised()...)); err != nil {
		return nil, err
	}
	return apply(ctx, doc, body, cut, []maker{bandSlot(bandX, bandY, wallTop), bandSlot(bandX, -bandY, wallTop)})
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
		return prism(ctx, doc, -plateT-1, 1, []vertex{{end, y - wide, round}, {lip, y - wide, round}, {lip, y - neck - flare, 0}, {lip + flare, y - neck, 0},
			{plateX2 - flare, y - neck, 0}, {mouth, y - neck - flare - 1, 0}, {mouth, y + neck + flare + 1, 0},
			{plateX2 - flare, y + neck, 0}, {lip + flare, y + neck, 0}, {lip, y + neck + flare, 0}, {lip, y + wide, round}, {end, y + wide, round}})
	}}
}

// clipSlit is a cut through the plate beside a clip arm, from one y to another.
func clipSlit(y0, y1 float64) maker {
	return maker{"clip slit", func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
		r := math.Min((y1-y0)/2-0.01, 1)
		return prism(ctx, doc, -plateT-1, 1, []vertex{{clipRoot, y0, r}, {clipEnd + 1, y0, 0}, {clipEnd + 1, y1, 0}, {clipRoot, y1, r}})
	}}
}

// clipBackSlit is the slit on the side of an arm its ridge is on, which lies at y and faces side.
func clipBackSlit(y, side float64) maker {
	return clipSlit(math.Min(y, y+side*clipBack), math.Max(y, y+side*clipBack))
}

// clipLowered takes the top off the arms between two values of y, so that they pass under the next plate.
func clipLowered(y0, y1 float64) maker {
	return maker{"clip top", func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
		return prism(ctx, doc, clipTop, 2, box(plateX2, y0-1, clipEnd+2, y1+1))
	}}
}

// clipRidgeAt is the ridge on the side of a clip arm that lies at y and faces side.
func clipRidgeAt(y, side float64) maker {
	return maker{"clip ridge", func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
		const out, in, length = joinGap + clipCatch, 0.5, 3.0
		tool, err := sidePrism(ctx, doc, facing(side, []vertex{{-in, clipRidge - out - in, 0}, {out, clipRidge, 0},
			{-in, clipRidge + out + in, 0}}), length)
		if err != nil {
			return nil, err
		}
		return quarterTurn(ctx, tool, clipEnd-0.75-length/2, y)
	}}
}

const (
	pocketDeep  = clipReach + 0.5
	pocketReach = clipCatch + clipEase*math.Sqrt2 // the groove's depth past the pocket's side
)

// pocketSide is a pocket's outline from its floor to its roof on the side of a clip's ridge, which lies at y.
func pocketSide(y float64) []vertex {
	return []vertex{{y + joinGap, -plateT - 1, 0}, {y + joinGap, clipRidge - pocketReach, 0}, {y + joinGap + pocketReach, clipRidge, 0},
		{y + joinGap, clipRidge + pocketReach, 0}, {y + joinGap, pocketTop, 0}}
}

// clipPockets is the cut under the plate's front edge that takes the clips of the modules before it: two in
// the middle for a module in line, and one at each side of the plate for a module half a gate to that side. The tool is a
// comb whose back lies below the plate, so that one cut makes all three.
func clipPockets() maker {
	return maker{"clip pockets", func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
		// The arms spring clear of the rib in the middle and of the wall at the plate's side, which carry the roof.
		const rib, outerWall = clipIn - clipCatch - 0.4, 2*laneA - clipIn + clipCatch + 0.15
		middle := pocketSide(clipOut)
		side := facing(-1, pocketSide(clipOut-2*laneA)) // from the roof down
		half := slices.Concat([]vertex{{outerWall, -plateT - 2, 0}, {outerWall, pocketTop, 0}}, side, middle,
			[]vertex{{rib, pocketTop, 0}, {rib, -plateT - 1, 0}})
		tool, err := sidePrism(ctx, doc, slices.Concat(half, facing(-1, half)), pocketDeep+1)
		if err != nil {
			return nil, err
		}
		return quarterTurn(ctx, tool, plateX0+(pocketDeep-1)/2, 0)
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

// The walls that guide the sliders and stop them.
const (
	slide       = 5 + gap // from a lane's middle to its guide walls
	lugSide     = 6.5     // half the input's stop lug
	lugRoom     = lugSide + gap
	frontRoom   = 2.6 + gap        // beside the input's narrow front
	channel     = 4 + gap + 0.01   // beside the carrier
	inStopX     = 4 + stroke + gap // the end of the input lugs' recess
	inBackX     = -7.8             // and its start, clear of an input its driver has pulled past its rest
	frontEnd    = 16.2             // the front walls' end. The carrier's wings stop on them when nothing holds the carrier
	wallInset   = 0.1              // the outer walls stand this far inside the plate's edge
	carrierBack = frontEnd + gap   // the carrier's rearmost place

	railHalf, railTop = 1.5, 2.4 // the rail in the carrier's groove
	railX0            = frontEnd + 0.3
	railX1            = pivotX - 5.6 // short of the lever's seat

	curbIn  = laneA + armEdge + gap // the low wall that keeps the output slider straight
	curbTop = 2.5                   // the lever's pins pass over it
)

// raised lists the features that stand on the plate.
func raised() []maker {
	const (
		inner    = laneA - slide
		innerLug = laneA - lugRoom
		back0    = 45.0 // the back walls begin, clear of the carrier and the lever's key
		back1    = plateX2 - 0.3
	)
	wall := func(name string, top float64, o []vertex) maker {
		return maker{name, func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
			body, err := prism(ctx, doc, -1, top, o)
			if err != nil {
				return nil, err
			}
			return chamfered(ctx, body, top)
		}}
	}
	out := []maker{
		wall("rail", railTop, []vertex{{railX0, -railHalf, round}, {railX1, -railHalf, round}, {railX1, railHalf, round}, {railX0, railHalf, round}}),
		wall("back wall", wallTop, []vertex{{back0, -inner, 1}, {back1, -inner, round}, {back1, -5.4, round}, {back0 + 2.5, -5.4, 1},
			{back0 + 2.5, 5.4, 1}, {back1, 5.4, round}, {back1, inner, round}, {back0, inner, 1}}),
		{"pivot", pivot},
	}
	for _, side := range []float64{1, -1} {
		out = append(out,
			wall("inner front wall", wallTop, flipY(side, []vertex{{plateX0, channel, 0}, {frontEnd, channel, round}, {frontEnd, laneA - frontRoom, round},
				{inStopX, laneA - frontRoom, round}, {inStopX, innerLug, round}, {inBackX, innerLug, round}, {inBackX, inner, round}, {plateX0, inner, 0}})),
			wall("front guide", wallTop, flipY(side, []vertex{{inStopX, laneA + frontRoom, round}, {24.3, laneA + frontRoom, round},
				{24.3, laneA + frontRoom + 2, round}, {inStopX, laneA + frontRoom + 2, round}})),
			maker{"outer walls", outerWalls(side)})
	}
	return out
}

// outerWalls builds the walls along one side of the plate as one piece: beside the input, beside the output with the
// carriage's stop, and the low curb between them. Drawn together, their inside corners are round.
func outerWalls(side float64) func(context.Context, *decad.Document) (*decad.Body, error) {
	const (
		outer    = laneA + slide
		outerLug = laneA + lugRoom
		edge     = halfW - wallInset
		end      = plateX2 - 0.5
		curb0    = 14.0 // the curb begins, clear of the carriage's arm
		cornerR  = 0.6
	)
	return func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
		body, err := prism(ctx, doc, -1, wallTop, flipY(side, []vertex{{plateX0, outer, 0}, {inBackX, outer, round}, {inBackX, outerLug, round},
			{curb0, outerLug, round}, {curb0, curbIn, cornerR}, {carriageStop, curbIn, cornerR}, {carriageStop, outer, round}, {end, outer, 0},
			{end, edge, 0}, {plateX0, edge, 0}}))
		if err != nil {
			return nil, err
		}
		// The tall ends start 0.4 back from the curb's, so that this cut meets no face of the outline.
		low, err := prism(ctx, doc, curbTop, wallTop+1, flipY(side, box(curb0-0.4, outer-1, carriageStop+0.4, edge+1)))
		if err != nil {
			return nil, err
		}
		return cut(ctx, body, low)
	}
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
