package nandgate

import (
	"context"
	"fmt"
	"math"
	"slices"

	"github.com/lestrrat-3d/decad"
)

// The snap link carries the first gate's output to the second gate's input. It drops into two windows in each of the
// two sliders: a finger that hooks under one, and a tongue that pushes and pulls in the other. Positions along X are
// from the edge of the finger's window that the hook catches under, away from that slider's body.
const (
	linkW = 4.5 - 0.02 // across Y

	fingerEnd  = 2.8 // the finger window's far side; its width is the room the finger bends in
	windowWall = 2.0 // between the two windows; the tongue bears on it
	tongueX0   = fingerEnd + windowWall
	tongueX1   = tongueX0 + 2.7
	windowsEnd = tongueX1 + 2.0 // the slider's end

	linkSpan = 2*windowsEnd + 0.8 // between the hooks' edges of two joined sliders, whose ends stand 0.8 apart

	// Where that edge is on each slider, from the slider's own origin.
	carriageHook = 44.0 // the slider is near its full width here, which leaves about 2 mm of wall beside the window
	latchHook    = 12.9
	inputHook    = -9.0
	inputEnd     = inputHook - windowsEnd

	sliderH      = 5.0
	sliderRib    = 9.0
	ribX         = 14.0 // the rib's face, which pushes the bar
	windowY      = 2.25 + gap
	windowLand   = 0.8 // the upright edge the hook's 45 degree face ends at, halfway up the slider
	windowChamf  = (sliderH - windowLand) / 2
	windowBack   = 1.15 // how far that face runs back under the slider: the hook's 0.8, its play and some air
	windowCorner = 0.3
	// The hook's face stands 0.015 back from the slider's, measured square to it.
	hookTrim = 0.015 * math.Sqrt2
)

// Link builds the snap link where it sits with the hooks' edges of both sliders at x = 0 and x = linkSpan, in the
// middle of its play: X is the signal direction, Z is up, and it is centred on y = 0. It prints lying on its side.
func Link(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	const (
		push   = tongueX0 + linkPlay // the tongue's two bearing faces
		pull   = tongueX1 - linkPlay
		barLow = 6.0 // the bar's underside, high enough for a round where it meets a tongue
	)
	// One end, from the finger's lower inner corner round to the top of the bar.
	end := []vertex{
		{1.7, 0.4, 0}, {-0.15, 0.4, 0}, {-0.8, 1.05, 0}, {-0.8, 1.15 - hookTrim, 0}, {0.5, 2.45 - hookTrim, 0},
		{0.5, 9.4, 0}, {-0.1, 10, 0}, {-0.1, 11, 0}, {0.5, 11.6, 0}, {0.5, 17, 1}, {pull, 17, 1}, {pull, 9.7, 1},
	}
	mirrored := slices.Clone(end)
	for i := range mirrored {
		mirrored[i].x = linkSpan - mirrored[i].x
	}
	slices.Reverse(mirrored)
	// The underside between the two fingers: the far end's root and tongue, the bar, then this end's.
	under := []vertex{
		{linkSpan - 1.7, 15, 1}, {linkSpan - push, 15, 1}, {linkSpan - push, 1.35, 0}, {linkSpan - pull, 1.35, 0},
		{linkSpan - pull, barLow, 0.6}, {pull, barLow, 0.6}, {pull, 1.35, 0}, {push, 1.35, 0}, {push, 15, 1}, {1.7, 15, 1},
	}
	return sidePrism(ctx, doc, slices.Concat(end, mirrored, under), linkW)
}

// windowed is a slider of the given outline and height with the link's two windows. The hook catches at x = hook, and
// the windows lie beyond it toward dir. With both set the hook finds its 45 degree face whichever face is down.
func windowed(ctx context.Context, doc *decad.Document, outline []vertex, high, hook, dir, half float64, both bool) (*decad.Body, error) {
	window := func(a, b, r float64) []vertex {
		o := []vertex{{hook + dir*a, -half, r}, {hook + dir*b, -half, windowCorner}, {hook + dir*b, half, windowCorner}, {hook + dir*a, half, r}}
		if dir < 0 {
			slices.Reverse(o)
		}
		return o
	}
	body, err := prism(ctx, doc, 0, high, outline, window(0, fingerEnd, 0), window(tongueX0, tongueX1, windowCorner))
	if err != nil {
		return nil, fmt.Errorf("outline: %w", err)
	}
	// One tool cuts the hook's face, and the one in the other face with it, through the window.
	const past, over = 0.2, 0.5
	o := []vertex{{hook - dir*windowBack, -1, 0}, {hook - dir*windowBack, windowChamf - windowBack, 0}, {hook + dir*past, windowChamf + past, 0}}
	if both {
		o = append(o, vertex{hook + dir*past, high - windowChamf - past, 0}, vertex{hook - dir*windowBack, high - windowChamf + windowBack, 0},
			vertex{hook - dir*windowBack, high + 1, 0},
			vertex{hook + dir*over, high + 1, 0})
	} else {
		o = append(o, vertex{hook + dir*over, windowChamf + past, 0})
	}
	o = append(o, vertex{hook + dir*over, -1, 0})
	if dir > 0 {
		slices.Reverse(o)
	}
	wedge, err := sidePrism(ctx, doc, o, 2*half)
	if err != nil {
		return nil, fmt.Errorf("chamfer tool: %w", err)
	}
	if body, err = cut(ctx, body, wedge); err != nil {
		return nil, fmt.Errorf("chamfer: %w", err)
	}
	return body, nil
}

// InputSlider builds a gate's input slider with its stop lug at x = 0: the link's windows toward -X, and a rib on top
// toward +X. It fits either lane.
func InputSlider(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	const front, narrow = ribX + 1, 2.6
	body, err := windowed(ctx, doc, []vertex{
		{inputEnd, -5, 1}, {-4, -5, 0.5}, {-4, -lugSide, 0.7}, {4, -lugSide, 0.7}, {4, -narrow, 0.6}, {front, -narrow, 0.8},
		{front, narrow, 0.8}, {4, narrow, 0.6}, {4, lugSide, 0.7}, {-4, lugSide, 0.7}, {-4, 5, 0.5}, {inputEnd, 5, 1},
	}, sliderH, inputHook, -1, windowY, false)
	if err != nil {
		return nil, err
	}
	if body, err = chamfered(ctx, body, 0, sliderH); err != nil {
		return nil, err
	}
	rib, err := prism(ctx, doc, sliderH-1, sliderRib-gap, []vertex{{4, -2, 0.5}, {ribX, -2, 0}, {ribX, 2, 0}, {4, 2, 0.5}})
	if err != nil {
		return nil, fmt.Errorf("rib: %w", err)
	}
	if body, err = union(ctx, body, rib); err != nil {
		return nil, fmt.Errorf("rib union: %w", err)
	}
	return footHole(ctx, doc, body, inputFootX, false)
}
