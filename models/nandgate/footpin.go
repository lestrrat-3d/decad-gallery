package nandgate

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// Each slider is held down by a foot pin: two sprung arms pushed up through the plate and the slider, whose barbs catch
// on the floor of a pocket in the slider's top, and a head that runs in a groove in the plate's underside. The groove's
// roof and the head's shoulders slope at 45 degrees, so the plate prints over the groove without a bridge. The pin
// prints flat on its side, so its arms bend within a layer and it has no overhang.
const (
	footT      = 2.0                    // the pin's thickness along X
	footWeb    = 0.55                   // half the gap between the arms
	footArm    = 1.2                    // each arm's thickness
	footStem   = footWeb + footArm      // half the width across both arms
	footBarb   = footSlotY + 0.45       // the barbs' tips: each arm springs 0.45 mm to pass the slider
	footRoot   = 0.5                    // the rounds at the arms' roots and under the barbs
	footHead   = 2.6                    // half the head
	footHeadZ0 = -3.75                  // the head's underside, clear of the table
	footCatch  = gap + footFloor + 0.35 // the barbs' undersides
	footTip    = 5.1                    // below every slider's top at 5.35

	footSlotX  = footT/2 + 0.25  // half the hole through the slider along X
	footSlotY  = footStem + 0.25 // and across Y
	footPocket = footBarb + 0.25 // half the slider's pocket across Y
	footFloor  = 3.6             // the pocket's floor above the slider's underside

	trackEase = 0.4                  // the pin's clearance in the plate
	trackY    = footStem + trackEase // half the slot in the plate
	trackTop  = -2.0                 // where the groove's sloping roof meets the slot
	grooveY   = footHead + trackEase // half the groove
	// The shoulders stand trackEase below the roof, measured square to it.
	shoulderZ = trackTop + (trackY - footStem) - trackEase*math.Sqrt2
)

// Where each slider's foot pin stands along X from the slider's own origin.
const (
	inputFootX    = 0.0
	carrierFootX  = -14.0
	carriageFootX = 36.9
	latchFootX    = 5.0
)

// FootPin builds one foot pin where it stands, its slider's underside at z = gap and its axis at the origin.
func FootPin(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	const gapZ = shoulderZ - 0.5 // the gap between the arms runs down into the head, to lengthen them
	body, err := sidePrism(ctx, doc, []vertex{
		{-footHead, footHeadZ0, 0}, {footHead, footHeadZ0, 0}, {footHead, shoulderZ - (footHead - footStem), 0},
		{footStem, shoulderZ, 0}, {footStem, footCatch, footRoot}, {footBarb, footCatch, 0},
		{footBarb, footCatch + 0.2, 0}, {footStem, footTip, 0},
		{footWeb, footTip, 0}, {footWeb, gapZ, footRoot}, {-footWeb, gapZ, footRoot}, {-footWeb, footTip, 0},
		{-footStem, footTip, 0}, {-footBarb, footCatch + 0.2, 0}, {-footBarb, footCatch, 0},
		{-footStem, footCatch, footRoot}, {-footStem, shoulderZ, 0}, {-footHead, shoulderZ - (footHead - footStem), 0},
	}, footT)
	if err != nil {
		return nil, err
	}
	return quarterTurn(ctx, body, 0, 0)
}

// quarterTurn turns a body drawn by sidePrism so that its outline lies across Y, then moves it to (x, y).
func quarterTurn(ctx context.Context, body *decad.Body, x, y float64) (*decad.Body, error) {
	turn, err := r3.Rotation(r3.Vec{Z: 1}, units.Degrees(90))
	if err != nil {
		return nil, err
	}
	move, err := r3.Translation(r3.Vec{X: x, Y: y})
	if err != nil {
		return nil, err
	}
	if turn, err = turn.Then(move); err != nil {
		return nil, err
	}
	return decad.Transform(body, turn).Do(ctx)
}

// footHole cuts a foot pin's hole and the barbs' pocket through a slider drawn with its underside at z = 0. With both
// set there is a pocket in each face, for a slider that is turned over.
func footHole(ctx context.Context, doc *decad.Document, body *decad.Body, x float64, both bool) (*decad.Body, error) {
	const h, p, top = footSlotY, footPocket, sliderH + 1
	o := []vertex{{h, -1, 0}, {h, footFloor, 0}, {p, footFloor, 0}, {p, top, 0}, {-p, top, 0}, {-p, footFloor, 0}, {-h, footFloor, 0}, {-h, -1, 0}}
	if both {
		const roof = sliderH - footFloor
		o = []vertex{{p, -1, 0}, {p, roof, 0}, {h, roof, 0}, {h, footFloor, 0}, {p, footFloor, 0}, {p, top, 0},
			{-p, top, 0}, {-p, footFloor, 0}, {-h, footFloor, 0}, {-h, roof, 0}, {-p, roof, 0}, {-p, -1, 0}}
	}
	tool, err := sidePrism(ctx, doc, o, 2*footSlotX)
	if err != nil {
		return nil, fmt.Errorf("foot pin tool: %w", err)
	}
	if tool, err = quarterTurn(ctx, tool, x, 0); err != nil {
		return nil, fmt.Errorf("foot pin tool: %w", err)
	}
	if body, err = cut(ctx, body, tool); err != nil {
		return nil, fmt.Errorf("foot pin hole: %w", err)
	}
	return body, nil
}

// trackEnds is one foot track: the slider's lane and its pin's first and last place along X.
type trackEnds struct {
	name        string
	y, from, to float64
}

// footTrackEnds lists the tracks one gate's plate needs, each long enough for the slider's whole travel between its
// stops.
func footTrackEnds() []trackEnds {
	return []trackEnds{
		{"input A track", laneA, inputFootX - overrun, inputFootX + stroke},
		{"input B track", -laneA, inputFootX - overrun, inputFootX + stroke},
		{"carrier track", 0, carrierFootX + carrierBack - 0.5, carrierFootX + barRest + stroke + 0.3},
		{"carriage track on A", laneA, carriageFootX - overrun, carriageFootX + stroke},
		{"carriage track on B", -laneA, carriageFootX - overrun, carriageFootX + stroke},
	}
}

// footTracks lists the cuts under the pinned sliders: one slot each for the pin's arms, opening below into a groove
// for its head.
func footTracks() []maker {
	var out []maker
	for _, t := range footTrackEnds() {
		out = append(out, footTrack(t.name, t.y, t.from, t.to))
	}
	return out
}

// footTrack is the cut one foot pin runs in, with its axis from one x to the other.
func footTrack(name string, y, from, to float64) maker {
	return maker{name, func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
		const wall = trackTop - (grooveY - trackY) // where the sloping roof meets the groove's side
		tool, err := sidePrism(ctx, doc, []vertex{
			{-grooveY, -plateT - 1, 0}, {grooveY, -plateT - 1, 0}, {grooveY, wall, 0}, {trackY, trackTop, 0},
			{trackY, 1, 0}, {-trackY, 1, 0}, {-trackY, trackTop, 0}, {-grooveY, wall, 0},
		}, to-from+footT+2*trackEase)
		if err != nil {
			return nil, err
		}
		return quarterTurn(ctx, tool, (from+to)/2, y)
	}}
}
