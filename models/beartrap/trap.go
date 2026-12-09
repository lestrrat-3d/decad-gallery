package beartrap

import (
	"context"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// Trap holds the trap's bodies posed with the loop at one angle.
type Trap struct {
	LoopAngle float64    // degrees the loop stands turned up from its rest
	Lifts     [2]float64 // each jaw's lift from lying flat, in degrees: -Y jaw, then +Y jaw

	Base    *decad.Body
	Jaws    [2]*decad.Body // -Y jaw, then +Y jaw
	Loop    *decad.Body
	Spring  *decad.Body    // the small torsion spring in the pocket under the loop
	JawPins [2]*decad.Body // -X pin, then +X pin: the owner's printed keyed pins
	JawKeys [2]*decad.Body // the keys that lock each jaw pin's outer end, -X first
	LoopPin *decad.Body    // the owner's printed loop pin, its head plate and key on the -Y side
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
	}
	t.Spring = BuildSpring(ctx, doc, th)
	t.Loop = mustPair(decad.Transform(BuildLoop(ctx, doc), LoopPose(th)).Do(ctx))
	// The -X pin and key are the +X ones turned a half turn about Z.
	half := mustPair(r3.Rotation(r3.Vec{Z: 1}, units.Degrees(180)))
	for i, pose := range []r3.Transform{half, r3.Identity()} {
		t.JawPins[i] = mustPair(decad.Transform(BuildJawPin(ctx, doc), pose).Do(ctx))
		t.JawKeys[i] = mustPair(decad.Transform(BuildJawKey(ctx, doc), pose).Do(ctx))
	}
	t.LoopPin = BuildLoopPin(ctx, doc)
	for _, group := range []struct {
		name   string
		bodies []*decad.Body
	}{
		{"Bases", []*decad.Body{t.Base}}, {"Jaws", t.Jaws[:]}, {"Loops", []*decad.Body{t.Loop}},
		{"Loop Springs", []*decad.Body{t.Spring}}, {"Jaw Pins", t.JawPins[:]},
		{"Jaw Keys", t.JawKeys[:]}, {"Loop Pins", []*decad.Body{t.LoopPin}},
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
