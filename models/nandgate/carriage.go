package nandgate

import (
	"context"

	"github.com/lestrrat-3d/decad"
)

// The output carriage is drawn along the module's X, where it stands at travel 0, and about its own lane across Y. The
// slot for the lever's long pin opens toward the module's edge.
const (
	slotFront = pivotX + armOut*leverHalf/armIn + leverPin - stroke // the face the lever pushes to bring the output forward
	slotRear  = slotFront - 2*leverPin - 2*gap                      // and the one it pulls back
	slotWall0 = slotFront + 2.6                                     // the wall ahead of the slot, which meets the stop
	slotFloor = 5.45

	carriageStop = slotWall0 + stroke // the base's stop
	armX0        = 18.05              // the arm that keeps the slider straight, beside the input slider
	armEdge      = 10.5
	armInner     = 5.3
)

// OutputCarriage builds a gate's output slider: the slot the lever's long pin drives, and the link's windows toward +X.
// Its arm reaches back beside the input slider, so the lever's push off its middle line does not jam it. Both faces are
// alike, so turned over it serves the other lane.
func OutputCarriage(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	const (
		end = carriageHook + windowsEnd
		// The slope from the full width to the slim part runs clear of the carrier's wings and pads.
		step0, step1 = 41.08, 43.16
		slim         = 3.8
		back         = 28.45 // clear of the input slider
	)
	body, err := windowed(ctx, doc, []vertex{
		{armX0, -armEdge, 1}, {slotRear, -armEdge, 0.4}, {slotRear, -slotFloor, 0.8}, {slotFront, -slotFloor, 0.8},
		{slotFront, -armEdge, 0.4}, {slotWall0, -armEdge, 0.8}, {slotWall0, -5, 0.5}, {end, -5, 1}, {end, 5, 1}, {step1, 5, 1},
		{step0, slim, 1}, {back, slim, 1}, {back, -armInner, 1}, {armX0, -armInner, 1},
	}, sliderH, carriageHook, 1, windowY+0.01, true)
	if err != nil {
		return nil, err
	}
	if body, err = chamfered(ctx, body, 0, sliderH); err != nil {
		return nil, err
	}
	return footHole(carriageFootX, true).cut(ctx, doc, body)
}
