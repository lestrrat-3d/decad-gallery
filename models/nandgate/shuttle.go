package nandgate

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
)

const (
	shuttleH = 5.0

	biasPegX, biasPegY = -28.6, 6.85 // the bias band's peg, toward the module's edge
	outPegX            = -12.5       // the output band's peg

	pegR      = 2.6 // the peg's body
	pegHoleR  = pegR + 0.2
	pegFootR  = 3.3 // its foot, caught under the shuttle
	pegFootT  = 1.2
	pegPocket = 1.5 // the foot's pocket, one in each face with 2 mm between them
)

// Shuttle builds the slider under the lever's long arm, drawn about the carriage's stop lug for the output in line with
// input B: the slot the lever's pin drives, open to the module's edge, and a +X face that pushes the lug near that
// edge. Both faces are alike, so turned over it serves input A's lane. Its two band posts are loose pegs.
func Shuttle(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	const (
		half  = pinR + gap
		edge  = -12.9                                    // short of the module's edge
		inner = 3.4                                      // clear of the carrier's fork
		front = biasPegX + pegFootR + 0.25 + 2 + edgeCut // 2 mm past the peg's pocket, chamfer and all
	)
	body, err := prism(ctx, doc, 0, shuttleH, []vertex{
		{slotX - half - 4, edge, 1}, {slotX - half, edge, 1}, {slotX - half, -5.4, 0.5}, {slotX + half, -5.4, 0.5},
		{slotX + half, edge, 1}, {front, edge, 1}, {front, -8, 0.5}, {-4, -8, 1}, {-4, -5, 0},
		{-5, -4, 0}, {-5, 8, 1}, {-21, 8, 1}, {-21, inner, 0.5}, {slotX - half - 4, inner, 1},
	})
	if err != nil {
		return nil, fmt.Errorf("block: %w", err)
	}
	if body, err = chamfered(ctx, body, 0, shuttleH); err != nil {
		return nil, err
	}
	for _, p := range [][2]float64{{biasPegX, -biasPegY}, {outPegX, 0}} {
		for _, c := range []struct{ r, z0, z1 float64 }{
			{pegHoleR, -1, shuttleH + 1}, {pegFootR + 0.25, -1, pegPocket}, {pegFootR + 0.25, shuttleH - pegPocket, shuttleH + 1},
		} {
			tool, err := disc(ctx, doc, p[0], p[1], c.r, c.z0, c.z1)
			if err != nil {
				return nil, fmt.Errorf("peg tool: %w", err)
			}
			if body, err = cut(ctx, body, tool); err != nil {
				return nil, fmt.Errorf("peg hole: %w", err)
			}
		}
	}
	if body, err = footHole(ctx, doc, body, shuttleFootX); err != nil {
		return nil, err
	}
	// The foot pin's pocket is on both faces, for the shuttle turned over.
	pocket, err := prism(ctx, doc, -1, shuttleH-footFloor, box(shuttleFootX-footSlotX, -footPocket, shuttleFootX+footSlotX, footPocket))
	if err != nil {
		return nil, fmt.Errorf("pocket tool: %w", err)
	}
	if body, err = cut(ctx, body, pocket); err != nil {
		return nil, fmt.Errorf("pocket: %w", err)
	}
	return body, nil
}

// Peg builds one loose band post, its axis at the origin and z = 0 at the shuttle's underside. It goes in from below,
// and its foot stops it there.
func Peg(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	const foot, top = pegPocket - 0.2 - pegFootT, pegPocket - 0.2
	return turned(ctx, doc, 0, 0, []step{
		line(0, foot), line(pegFootR, foot), line(pegFootR, top), line(pegR, top),
		line(pegR, shuttleH), line(postR, shuttleH+pegR-postR), line(postR, flare-gap), line(pegR, flare-gap+pegR-postR),
		line(pegR, tip-gap), line(0, tip-gap),
	})
}
