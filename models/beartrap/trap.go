package beartrap

import (
	"context"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

// Trap holds the trap's bodies posed with the loop at one angle.
type Trap struct {
	LoopAngle float64    // degrees the loop stands turned up from its rest
	Lifts     [2]float64 // each jaw's lift from lying flat, in degrees: -Y jaw, then +Y jaw

	Base    *decad.Body
	Jaws    [2]*decad.Body // -Y jaw, then +Y jaw
	Loop    *decad.Body
	Springs [2]*decad.Body // -Y coil (right-hand), then +Y coil (left-hand)
	Hubs    [2]*decad.Body
	JawPins [2]*decad.Body // -X pin, then +X pin
	LoopPin *decad.Body
}

// JawLifts are the jaw lifts the frame forces with the loop at th, neither below lying flat.
func JawLifts(th float64) [2]float64 {
	return [2]float64{JawLift(0, th), JawLift(1, th)}
}

// BuildTrap builds the whole trap with the loop turned th degrees, from SetAngle (set) to ClosedAngle (sprung).
func BuildTrap(ctx context.Context, doc *decad.Document, th float64) *Trap {
	t := &Trap{LoopAngle: th, Lifts: JawLifts(th), Base: BuildBase(ctx, doc)}
	jaw := BuildJaw(ctx, doc)
	jaws := [2]*decad.Body{jaw, mustPair(decad.Copy(jaw).Do(ctx))}
	for side := range 2 {
		t.Jaws[side] = mustPair(decad.Transform(jaws[side], JawPose(side, t.Lifts[side])).Do(ctx))
		t.Springs[side] = BuildSpring(ctx, doc, side, th)
		t.Hubs[side] = BuildHub(ctx, doc, side)
	}
	t.Loop = mustPair(decad.Transform(BuildLoop(ctx, doc), LoopPose(th)).Do(ctx))
	for i, x := range []float64{-postXs[3] - postW, postXs[2]} {
		t.JawPins[i] = rod(ctx, doc, r3.Vec{X: x, Z: PivotZ}, r3.Vec{X: 1}, postXs[3]+postW-postXs[2], jawPinR, "jaw pin")
	}
	t.LoopPin = rod(ctx, doc, r3.Vec{X: LoopHinge.X, Y: -lugY1, Z: LoopHinge.Z}, r3.Vec{Y: 1}, 2*lugY1, loopPinR,
		"loop pin")
	for _, group := range []struct {
		name   string
		bodies []*decad.Body
	}{
		{"Bases", []*decad.Body{t.Base}}, {"Jaws", t.Jaws[:]}, {"Loops", []*decad.Body{t.Loop}},
		{"Loop Springs", t.Springs[:]}, {"Spring Hubs", t.Hubs[:]}, {"Jaw Pins", t.JawPins[:]},
		{"Loop Pins", []*decad.Body{t.LoopPin}},
	} {
		container := mustPair(doc.Root().ChildNamed(group.name))
		for _, body := range group.bodies {
			if err := container.AddBody(body); err != nil {
				panic(err)
			}
		}
	}
	return t
}
