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
// from the slider's stop lug.
const (
	linkW = 5.0 - 0.02 // across Y

	fingerX0, fingerX1 = 17.0, 19.9 // the finger window, whose width is the room the finger bends in
	windowWall         = 2.0        // between the two windows; the tongue bears on it
	tongueX0           = fingerX1 + windowWall
	tongueX1           = tongueX0 + 3.7
	connectorEnd       = tongueX1 + 2.0 // the slider's end

	linkSpan = 64.2 // between the two sliders' lugs

	sliderH      = 5.0
	sliderRib    = 9.0
	windowChamf  = 2.5 // the 45 degree face the finger's hook catches under
	windowCorner = 0.3
	// The hook's face stands 0.015 back from the slider's, measured square to it.
	hookTrim = 0.015 * math.Sqrt2
)

// Link builds the snap link where it sits with both sliders' lugs at x = 0 and x = linkSpan, in the middle of its
// play: X is the signal direction, Z is up, and it is centred on y = 0. It prints lying on its side.
func Link(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	const (
		push   = tongueX0 + gap // the tongue's two bearing faces
		pull   = tongueX1 - gap
		barLow = 6.0 // the bar's underside, high enough for a round where it meets a tongue
	)
	// One end, from the finger's lower inner corner round to the top of the bar.
	end := []vertex{
		{18.7, 0.55, 0}, {17.1, 0.55, 0}, {16.2, 1.45, 0}, {16.2, 1.55 - hookTrim, 0}, {17.5, 2.85 - hookTrim, 0},
		{17.5, 9.4, 0}, {16.9, 10, 0}, {16.9, 11, 0}, {17.5, 11.6, 0}, {17.5, 17, 1}, {pull, 17, 1}, {pull, 9.7, 1},
	}
	mirrored := slices.Clone(end)
	for i := range mirrored {
		mirrored[i].x = linkSpan - mirrored[i].x
	}
	slices.Reverse(mirrored)
	// The underside between the two fingers: the far end's root and tongue, the bar, then this end's.
	under := []vertex{
		{linkSpan - 18.7, 15, 1}, {linkSpan - push, 15, 1}, {linkSpan - push, 1.35, 0}, {linkSpan - pull, 1.35, 0},
		{linkSpan - pull, barLow, 0.6}, {pull, barLow, 0.6}, {pull, 1.35, 0}, {push, 1.35, 0}, {push, 15, 1}, {18.7, 15, 1},
	}
	return sidePrism(ctx, doc, slices.Concat(end, mirrored, under), linkW)
}

// InputSlider builds a gate's input slider with its stop lug at x = 0: the link's windows toward -X, and a rib on top
// toward +X.
func InputSlider(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	const windowY = 2.5 + gap
	outline := []vertex{
		{-connectorEnd, -5, 1}, {-4, -5, 0.5}, {-4, -8, 1}, {4, -8, 1}, {4, -5, 0.5}, {25, -5, 0.8}, {25, -2, 0.5},
		{28, -2, 0.5}, {28, -5, 0.8}, {30, -5, 0.8}, {30, 5, 0.8}, {28, 5, 0.8}, {28, 2, 0.5}, {25, 2, 0.5},
		{25, 5, 0.8}, {4, 5, 0.5}, {4, 8, 1}, {-4, 8, 1}, {-4, 5, 0.5}, {-connectorEnd, 5, 1},
	}
	// The windows sit at -X, a half turn about Z from the carriage's.
	finger := []vertex{
		{-fingerX0, windowY, 0}, {-fingerX1, windowY, windowCorner}, {-fingerX1, -windowY, windowCorner},
		{-fingerX0, -windowY, 0},
	}
	tongue := []vertex{
		{-tongueX0, windowY, windowCorner}, {-tongueX1, windowY, windowCorner}, {-tongueX1, -windowY, windowCorner},
		{-tongueX0, -windowY, windowCorner},
	}
	body, err := prism(ctx, doc, 0, sliderH, outline, finger, tongue)
	if err != nil {
		return nil, fmt.Errorf("outline: %w", err)
	}
	const past = 0.5
	wedge, err := sidePrism(ctx, doc, []vertex{{-(fingerX0 - windowChamf - 1), -1, 0}, {-(fingerX0 + past), -1, 0},
		{-(fingerX0 + past), windowChamf + past, 0}}, 2*windowY)
	if err != nil {
		return nil, fmt.Errorf("chamfer tool: %w", err)
	}
	if body, err = cut(ctx, body, wedge); err != nil {
		return nil, fmt.Errorf("chamfer: %w", err)
	}
	if body, err = chamfered(ctx, body, 0, sliderH); err != nil {
		return nil, err
	}
	rib, err := prism(ctx, doc, sliderH-1, sliderRib-gap,
		[]vertex{{8, -3, 0.5}, {22, -3, 0}, {22, 3, 0}, {14, 3, 0}})
	if err != nil {
		return nil, fmt.Errorf("rib: %w", err)
	}
	if body, err = union(ctx, body, rib); err != nil {
		return nil, fmt.Errorf("rib union: %w", err)
	}
	return footHole(ctx, doc, body, inputFootX)
}

const carriageH = sliderH - 0.01

// windowed is a slider of the given outline with the link's two windows toward +X.
func windowed(ctx context.Context, doc *decad.Document, outline []vertex) (*decad.Body, error) {
	const windowY = 2.5 + gap + 0.01
	finger := []vertex{
		{fingerX0, -windowY, 0}, {fingerX1, -windowY, windowCorner}, {fingerX1, windowY, windowCorner},
		{fingerX0, windowY, 0},
	}
	tongue := []vertex{
		{tongueX0, -windowY, windowCorner}, {tongueX1, -windowY, windowCorner}, {tongueX1, windowY, windowCorner},
		{tongueX0, windowY, windowCorner},
	}
	body, err := prism(ctx, doc, 0, carriageH, outline, finger, tongue)
	if err != nil {
		return nil, fmt.Errorf("outline: %w", err)
	}
	wedge, err := sidePrism(ctx, doc,
		[]vertex{{fingerX0 - windowChamf - 1, -1, 0}, {fingerX0 + 0.5, windowChamf + 0.5, 0}, {fingerX0 + 0.5, -1, 0}},
		2*windowY)
	if err != nil {
		return nil, fmt.Errorf("chamfer tool: %w", err)
	}
	if body, err = cut(ctx, body, wedge); err != nil {
		return nil, fmt.Errorf("chamfer: %w", err)
	}
	return body, nil
}

// OutputCarriage builds a gate's output carriage with its stop lug at x = 0: the link's windows toward +X, the groove
// that rides over the base's stop post, and a band post on its centre line. It fits either lane.
func OutputCarriage(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	const grooveY, postBase = 1.5 + gap, gap + 0.01
	body, err := windowed(ctx, doc, []vertex{
		{-4, -8, 1}, {4, -8, 1}, {4, -5, 0.5}, {connectorEnd, -5, 1}, {connectorEnd, 5, 1}, {4, 5, 0.5}, {4, 8, 1}, {-4, 8, 1},
	})
	if err != nil {
		return nil, err
	}
	groove, err := prism(ctx, doc, -1, 2, rounded(7.4-1-stroke, -grooveY, 7.4+1, grooveY))
	if err != nil {
		return nil, fmt.Errorf("groove tool: %w", err)
	}
	if body, err = cut(ctx, body, groove); err != nil {
		return nil, fmt.Errorf("groove: %w", err)
	}
	if body, err = footHole(ctx, doc, body, carriageFootX); err != nil {
		return nil, err
	}
	stud, err := post{"P2", 1, 0, carriageH, postBase}.body(ctx, doc)
	if err != nil {
		return nil, fmt.Errorf("band post: %w", err)
	}
	return union(ctx, body, stud)
}
