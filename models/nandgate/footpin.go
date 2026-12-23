package nandgate

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// Each slider is held down by a foot pin: two sprung arms pushed up through the plate and the slider, whose barbs catch
// on the floor of a pocket in the slider's top, and a head that runs in a groove in the plate's underside. The pin
// prints flat on its side, so its arms bend within a layer and it has no overhang.
const (
	footT      = 2.0  // the pin's thickness along X
	footWeb    = 0.7  // half the gap between the arms
	footStem   = 1.7  // half the width across both arms
	footBarb   = 2.45 // the barbs' tips: each arm springs 0.6 mm to pass the slider
	footHead   = 2.9
	footHeadZ0 = -3.75 // the head's underside, clear of the table
	footHeadZ1 = -2.15
	footCatch  = 3.45 // the barbs' undersides
	footTip    = 4.8  // below every slider's top at 5.35

	footSlotX  = footT/2 + 0.25 // half the hole through plate and slider along X
	footSlotY  = footStem + 0.15
	footPocket = footBarb + 0.3 // half the slider's pocket across Y
	footFloor  = 3.0            // the pocket's floor above the slider's underside
	grooveY    = 3.0            // half the plate's groove: a 6 mm bridge
	grooveH    = 2.0            // the groove's depth, leaving 2 mm of plate over it
)

// Where each slider's foot pin stands along X from the slider's own origin.
const (
	inputFootX    = 2.0
	carrierFootX  = 6.7
	carriageFootX = 11.5
)

// FootPin builds one foot pin where it stands, its slider's underside at z = gap and its axis at the origin.
func FootPin(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	const gapZ = footHeadZ1 - 0.25 // the gap between the arms runs down into the head, to lengthen them
	body, err := sidePrism(ctx, doc, []vertex{
		{-footHead, footHeadZ0, 0}, {footHead, footHeadZ0, 0}, {footHead, footHeadZ1, 0}, {footStem, footHeadZ1, 0.4},
		{footStem, footCatch, 0}, {footBarb, footCatch, 0}, {footBarb, footCatch + 0.45, 0}, {footStem, footTip, 0},
		{footWeb, footTip, 0}, {footWeb, gapZ, 0.3}, {-footWeb, gapZ, 0.3}, {-footWeb, footTip, 0},
		{-footStem, footTip, 0}, {-footBarb, footCatch + 0.45, 0}, {-footBarb, footCatch, 0}, {-footStem, footCatch, 0},
		{-footStem, footHeadZ1, 0.4}, {-footHead, footHeadZ1, 0},
	}, footT)
	if err != nil {
		return nil, err
	}
	turn, err := r3.Rotation(r3.Vec{Z: 1}, units.Degrees(90))
	if err != nil {
		return nil, err
	}
	return decad.Transform(body, turn).Do(ctx)
}

// footHole cuts a foot pin's hole and the barbs' pocket through a slider drawn with its underside at z = 0.
func footHole(ctx context.Context, doc *decad.Document, body *decad.Body, x float64) (*decad.Body, error) {
	for _, c := range []struct{ y, z0 float64 }{{footSlotY, -1}, {footPocket, footFloor}} {
		tool, err := prism(ctx, doc, c.z0, sliderH+1, box(x-footSlotX, -c.y, x+footSlotX, c.y))
		if err != nil {
			return nil, fmt.Errorf("foot pin tool: %w", err)
		}
		if body, err = cut(ctx, body, tool); err != nil {
			return nil, fmt.Errorf("foot pin hole: %w", err)
		}
	}
	return body, nil
}

// footTracks lists the cuts one gate's plate needs: under each pinned slider a slot the pin's arms run in and a wider
// groove for its head, long enough for the slider's whole travel between its stops.
func footTracks() []maker {
	var out []maker
	for _, t := range []struct {
		name        string
		y, from, to float64
	}{
		{"input A track", laneA, inputFootX - 0.5, inputFootX + 9.2},
		{"input B track", -laneA, inputFootX - 0.5, inputFootX + 9.2},
		{"carrier track", 0, carrierFootX + barRest - 1, carrierFootX + barRest + Pressed + 1},
		{"carriage track", outLane, outX + carriageFootX, outX + carriageFootX + stroke},
	} {
		for _, c := range []struct {
			name     string
			half, z1 float64
		}{{"slot", footSlotY, 1}, {"groove", grooveY, -plateT + grooveH}} {
			out = append(out, maker{t.name + " " + c.name, func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
				return prism(ctx, doc, -plateT-1, c.z1, box(t.from-footSlotX, t.y-c.half, t.to+footSlotX, t.y+c.half))
			}})
		}
	}
	return out
}
