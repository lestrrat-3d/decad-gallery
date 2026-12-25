package nandgate

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

// Both printed pivots are held by the same flat key. Its bar passes through a slot in the top of the pivot post, above
// the part that turns, so that part cannot lift off. Its two arms run past the post, and their barbs spring in behind a
// flat on the post, so the key cannot back out. The head stops it going further in. The key prints flat, so its arms
// bend within a layer and it has no overhang.
const (
	keyT     = 2.0  // the key's thickness, along the post
	keyHalf  = 0.95 // half the width of the bar in the slot
	slotGap  = 0.25 // the key's clearance in the slot on every side
	slotWall = 2.0  // the post above the slot
	flatX    = 1.5  // the post's flat, from its axis, on the side the barbs catch
	keyAir   = 0.35 // the key's height over the part it holds
	armIn2   = 3.6  // the arms' inner faces, from the post's axis
	armOut2  = 4.8
	keyRoot  = 0.6                         // half an arm
	barbY    = 2.4                         // the barbs' tips: each arm springs 0.8 mm to pass the post
	barbX    = flatX + keyAir              // the barbs' catching faces
	keyTop   = keyAir + keyT               // above the held part
	postOver = keyTop + slotGap + slotWall // the post's height above the held part
)

// keyOutline is the key in plan, the post's axis at the origin, pushed on toward +X.
func keyOutline() []vertex {
	const (
		head0, head1 = -9.0, -7.0
		ear, earX    = 1.7, -3.4 // the bar widens here, so it cannot slide far in
		tip, nose    = 4.2, 5.5
	)
	return []vertex{
		{head0, -armOut2, 1}, {tip, -armOut2, 0}, {tip, -armIn2, 0}, {barbX + 0.5, -barbY, 0}, {barbX, -barbY, 0},
		{barbX, -armIn2, 0.5}, {head1, -armIn2, keyRoot}, {head1, -ear, keyRoot}, {earX, -ear, 0}, {earX, -keyHalf, 0.5},
		{nose, -keyHalf, 0.5}, {nose, keyHalf, 0.5}, {earX, keyHalf, 0.5}, {earX, ear, 0}, {head1, ear, keyRoot},
		{head1, armIn2, keyRoot}, {barbX, armIn2, 0.5}, {barbX, barbY, 0}, {barbX + 0.5, barbY, 0}, {tip, armIn2, 0},
		{tip, armOut2, 0}, {head0, armOut2, 1},
	}
}

// Key builds one retaining key with its underside at z = 0 and its post's axis at the origin.
func Key(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	return prism(ctx, doc, 0, keyT, keyOutline())
}

// keyed cuts the key's slot and the barbs' flat into a post of radius r at (x, y), for a held part whose top is at
// height held.
func keyed(ctx context.Context, doc *decad.Document, post *decad.Body, x, y, r, held float64) (*decad.Body, error) {
	low := held + keyAir - slotGap
	flat, err := prism(ctx, doc, low-0.05, held+postOver+1, box(x+flatX, y-r-1, x+r+1, y+r+1))
	if err != nil {
		return nil, fmt.Errorf("flat: %w", err)
	}
	if post, err = cut(ctx, post, flat); err != nil {
		return nil, fmt.Errorf("flat cut: %w", err)
	}
	half := keyHalf + slotGap
	slot, err := prism(ctx, doc, low, held+keyTop+slotGap, box(x-r-1, y-half, x+r+1, y+half))
	if err != nil {
		return nil, fmt.Errorf("slot: %w", err)
	}
	if post, err = cut(ctx, post, slot); err != nil {
		return nil, fmt.Errorf("slot cut: %w", err)
	}
	return post, nil
}

// at is a copy of body moved by v.
func at(ctx context.Context, body *decad.Body, v r3.Vec) (*decad.Body, error) {
	move, err := r3.Translation(v)
	if err != nil {
		return nil, err
	}
	return decad.Copy(body).Place(decad.CopyTransform{Transform: move}).Do(ctx)
}
