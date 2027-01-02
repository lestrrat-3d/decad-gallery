// Package nandgate builds a mechanical NAND gate as a module, and modules joined by a snap link.
package nandgate

import (
	"context"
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
	const backR = clipBack / 2 // the slits behind the clips end in a half circle
	body, err := shape{name: "plate", from: -plateT, outlines: allRounded(slices.Concat([]vertex{
		{plateX0, -halfW, 0}, {plateX2, -halfW, 0},
		{plateX2, -clipOut - clipBack, 0}, {clipRoot, -clipOut - clipBack, backR}, {clipRoot, -clipOut, backR}, {clipEnd, -clipOut, 0},
		{clipEnd, -clipIn, 0}, {clipRoot, -clipIn, 1}, {clipRoot, clipIn, 1}, {clipEnd, clipIn, 0},
		{clipEnd, clipOut, 0}, {clipRoot, clipOut, backR}, {clipRoot, clipOut + clipBack, backR}, {plateX2, clipOut + clipBack, 0},
		{plateX2, halfW, 0}, {plateX0, halfW, 0},
	}, tongue(laneA), tongue(-laneA)))}.body(ctx, doc)
	if err != nil {
		return nil, err
	}
	// The cuts that meet the most edges come first, while Decad still holds the plate exactly there.
	features := []feature{clipsLowered(box(plateX2, -clipOut-1, clipEnd+2, clipOut+1)).cut, clipPockets().cut, sideBevels(plateX0, plateX2+1, 0, halfW).cut}
	for _, t := range footTrackEnds() {
		features = append(features, footTrack(t.from, t.to, t.lanes...).cut)
	}
	features = append(features, joinSockets(laneA, -laneA).cut, clipRidges(armSide{clipOut, 1}, armSide{-clipOut, -1}).join)
	features = append(features, raised()...)
	features = append(features, pivot().join)
	features = append(features, keySlots(pivotX, pivotR, leverHi)...)
	features = append(features, bandSlots(wallTop, vertex{x: bandX, y: bandY}, vertex{x: bandX, y: -bandY}).cut)
	return apply(ctx, doc, body, features...)
}

// joinSockets is the cut at the end of each lane that takes the next module's tongue.
func joinSockets(lanes ...float64) shape {
	// Every face stands joinGap off the tongue's. The lips' corners are cut at 45 degrees, clear of the rounds on the
	// tongue.
	const (
		end, mouth = plateX2 - joinDepth, plateX2 + 1
		lip        = plateX2 - joinDepth + joinHead + 2*joinGap
		neck, wide = joinNeck + joinGap, joinWide + joinGap
		flare      = 0.4
	)
	var outlines [][]step
	for _, y := range lanes {
		outlines = append(outlines, rounded([]vertex{{end, y - wide, round}, {lip, y - wide, round}, {lip, y - neck - flare, 0}, {lip + flare, y - neck, 0},
			{plateX2 - flare, y - neck, 0}, {mouth, y - neck - flare - 1, 0}, {mouth, y + neck + flare + 1, 0},
			{plateX2 - flare, y + neck, 0}, {lip + flare, y + neck, 0}, {lip, y + neck + flare, 0}, {lip, y + wide, round}, {end, y + wide, round}}))
	}
	return shape{name: "join sockets", from: -plateT - 1, to: 1, outlines: outlines}
}

// clipsLowered takes the top off the arms in each box, so that they pass under the next plate.
func clipsLowered(boxes ...[]vertex) shape {
	return shape{name: "clip tops", from: clipTop, to: 2, outlines: allRounded(boxes...)}
}

// armSide is the side of a clip arm that lies at y and faces side, +1 or -1.
type armSide struct{ y, side float64 }

// clipRidges are the ridges on those sides of the arms.
func clipRidges(arms ...armSide) shape {
	const out, in, length, end = joinGap + clipCatch, 0.5, 3.0, clipEnd - 0.75
	var outlines [][]step
	for _, a := range arms {
		outlines = append(outlines, rounded(across(a.y, facing(a.side, []vertex{{-in, clipRidge - out - in, 0}, {out, clipRidge, 0},
			{-in, clipRidge + out + in, 0}}))))
	}
	return shape{name: "clip ridges", on: onSide, from: end - length, to: end, outlines: outlines}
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
func clipPockets() shape {
	// The arms spring clear of the rib in the middle and of the wall at the plate's side, which carry the roof.
	const rib, outerWall = clipIn - clipCatch - 0.4, 2*laneA - clipIn + clipCatch + 0.15
	middle := pocketSide(clipOut)
	side := facing(-1, pocketSide(clipOut-2*laneA)) // from the roof down
	half := slices.Concat([]vertex{{outerWall, -plateT - 2, 0}, {outerWall, pocketTop, 0}}, side, middle,
		[]vertex{{rib, pocketTop, 0}, {rib, -plateT - 1, 0}})
	return shape{name: "clip pockets", on: onSide, from: plateX0 - 1, to: plateX0 + pocketDeep, outlines: allRounded(slices.Concat(half, facing(-1, half)))}
}

// across moves an outline by y along its first axis.
func across(y float64, o []vertex) []vertex {
	o = slices.Clone(o)
	for i := range o {
		o[i].x += y
	}
	return o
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

// raised lists the features that stand on the plate, all but the lever's post.
func raised() []feature {
	const (
		inner    = laneA - slide
		innerLug = laneA - lugRoom
		back0    = 45.0 // the back walls begin, clear of the carrier and the lever's key
		back1    = plateX2 - 0.3
		outer    = laneA + slide
		outerLug = laneA + lugRoom
		edge     = halfW - wallInset
		end      = plateX2 - 0.5
		curb0    = 14.0 // the curb begins, clear of the carriage's arm
		cornerR  = 0.6
	)
	walls := [][]vertex{{{back0, -inner, 1}, {back1, -inner, round}, {back1, -5.4, round}, {back0 + 2.5, -5.4, 1},
		{back0 + 2.5, 5.4, 1}, {back1, 5.4, round}, {back1, inner, round}, {back0, inner, 1}}}
	var curbs [][]vertex
	for _, side := range []float64{1, -1} {
		walls = append(walls,
			// beside the input and the carrier
			flipY(side, []vertex{{plateX0, channel, 0}, {frontEnd, channel, round}, {frontEnd, laneA - frontRoom, round},
				{inStopX, laneA - frontRoom, round}, {inStopX, innerLug, round}, {inBackX, innerLug, round}, {inBackX, inner, round}, {plateX0, inner, 0}}),
			flipY(side, []vertex{{inStopX, laneA + frontRoom, round}, {24.3, laneA + frontRoom, round},
				{24.3, laneA + frontRoom + 2, round}, {inStopX, laneA + frontRoom + 2, round}}),
			// The walls along one side of the plate are one piece: beside the input, beside the output with the
			// carriage's stop, and the low curb between them. Drawn together, their inside corners are round.
			flipY(side, []vertex{{plateX0, outer, 0}, {inBackX, outer, round}, {inBackX, outerLug, round},
				{curb0, outerLug, round}, {curb0, curbIn, cornerR}, {carriageStop, curbIn, cornerR}, {carriageStop, outer, round}, {end, outer, 0},
				{end, edge, 0}, {plateX0, edge, 0}}))
		// The tall ends start 0.4 back from the curb's, so that this cut meets no face of the outline.
		curbs = append(curbs, flipY(side, box(curb0-0.4, outer-0.2, carriageStop+0.4, edge+1)))
	}
	return []feature{
		shape{name: "rail", from: -1, to: railTop, outlines: allRounded([]vertex{{railX0, -railHalf, round}, {railX1, -railHalf, round},
			{railX1, railHalf, round}, {railX0, railHalf, round}})}.join,
		shape{name: "walls", from: -1, to: wallTop, outlines: allRounded(walls...)}.join,
		shape{name: "curbs", from: curbTop, to: wallTop + 1, outlines: allRounded(curbs...)}.cut,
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
