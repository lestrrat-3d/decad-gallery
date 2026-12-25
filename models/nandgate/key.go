package nandgate

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// Both printed pivots are held by the same flat key. Its bar passes through a slot in the top of the pivot post, above
// the part that turns, so that part cannot lift off. Its two arms curve round the post, and their barbs spring in behind a
// flat on the post, so the key cannot back out. The head stops it going further in. The key prints flat, so its arms
// bend within a layer and it has no overhang.
const (
	keyT     = 2.0                         // the key's thickness, along the post
	keyHalf  = 0.95                        // half the width of the bar in the slot
	slotGap  = 0.25                        // the key's clearance in the slot on every side
	slotWall = 2.0                         // the post above the slot
	flatX    = 1.5                         // the post's flat, from its axis, on the side the barbs catch
	keyAir   = 0.35                        // the key's height over the part it holds
	keyRoot  = 0.6                         // the rounds at the arms' roots
	barbY    = 2.4                         // the barbs' tips: each arm springs 0.8 mm to pass the post
	barbX    = flatX + keyAir              // the barbs' catching faces
	keyTop   = keyAir + keyT               // above the held part
	postOver = keyTop + slotGap + slotWall // the post's height above the held part
)

// The key is a disc whose centre lies 1.7 behind the post's axis. A second circle, off its centre, leaves the two arms: they
// are 2 thick at the back and 1.22 at their thinnest. Pressing a barb the 0.8 mm it springs takes about 4.6 N in PETG, by
// calculation. Thicker arms are an option after a test print: voidR 5.4 makes them 1.5 at their thinnest and takes 8 N.
const (
	keyR, keyX   = 7.2, -1.7
	voidR, voidX = 5.7, -1.2
	tipX, tipY   = 3.7, 3.5 // the arms' ends, which guide the post in between the barbs
)

// keyOutline is the key in plan, the post's axis at the origin, pushed on toward +X.
func keyOutline() []step {
	const (
		ear, earX = 1.7, -3.4 // the bar widens here, so it cannot slide far in
		nose      = keyR + keyX
		r         = 0.5
	)
	// Each fillet inside the void touches its circle and one straight edge.
	reach := func(radius, off float64) float64 { return math.Sqrt((voidR-radius)*(voidR-radius) - off*off) }
	onVoid := func(x, y float64) (float64, float64) {
		l := math.Hypot(x-voidX, y)
		return voidX + (x-voidX)*voidR/l, y * voidR / l
	}
	tip := math.Sqrt(keyR*keyR - (tipX-keyX)*(tipX-keyX))
	const catchX = barbX - r
	catchY := reach(r, catchX-voidX)
	backX := voidX - reach(keyRoot, ear+keyRoot)
	c1x, c1y := onVoid(catchX, catchY)
	c2x, c2y := onVoid(backX, ear+keyRoot)
	void := func(x, y float64) step { return step{r: x, z: y, arc: true, cr: voidX, cw: true} }
	fillet := func(x, y, cx, cy float64) step { return step{r: x, z: y, arc: true, cr: cx, cz: cy, cw: true} }
	return []step{
		{r: tipX, z: tip, arc: true, cr: keyX},
		line(tipX, -tip), line(tipX, -tipY), line(barbX+0.5, -barbY), line(barbX, -barbY),
		fillet(barbX, -catchY, catchX, -catchY), void(c1x, -c1y), fillet(c2x, -c2y, backX, -ear-keyRoot),
		line(backX, -ear), line(earX, -ear), fillet(earX, -keyHalf-r, earX+r, -keyHalf-r), line(earX+r, -keyHalf),
		{r: nose - r, z: -keyHalf, arc: true, cr: nose - r, cz: -keyHalf + r}, line(nose, -keyHalf+r),
		{r: nose, z: keyHalf - r, arc: true, cr: nose - r, cz: keyHalf - r}, line(nose-r, keyHalf),
		fillet(earX+r, keyHalf, earX+r, keyHalf+r), line(earX, keyHalf+r), line(earX, ear),
		fillet(backX, ear, backX, ear+keyRoot), void(c2x, c2y), fillet(c1x, c1y, catchX, catchY),
		line(barbX, catchY), line(barbX, barbY), line(barbX+0.5, barbY), line(tipX, tipY),
	}
}

// Key builds one retaining key with its underside at z = 0 and its post's axis at the origin.
func Key(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	return extrude(ctx, doc, r3.Vec{}, r3.Vec{Y: 1}, keyT, 0, func(s *sketch.Sketch) { drawSteps(s, keyOutline()) })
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
