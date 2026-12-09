package beartrap

import (
	"context"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

// Trap holds the trap's bodies posed with the loop at one angle.
type Trap struct {
	LoopAngles [2]float64 // degrees each loop stands turned up from its rest: +X loop, then -X loop
	Lifts      [2]float64 // each jaw's lift from lying flat, in degrees: -Y jaw, then +Y jaw

	Base     *decad.Body
	Jaws     [2]*decad.Body // -Y jaw, then +Y jaw
	Loops    [2]*decad.Body // +X loop, then -X loop, the +X one turned a half turn about Z
	Springs  [2]*decad.Body // the small torsion spring in the pocket under each loop
	JawPins  [2]*decad.Body // -X rod, then +X rod: plain printed rods, each split in two halves to print
	LoopPins [2]*decad.Body // each loop's plain printed rod, split in two halves to print
	Pan      *decad.Body    // the pan with its carrier and nose: level when set, on its stop when sprung
	PanAxle  *decad.Body    // the carrier's stepped printed axle, split in two halves to print
	Collars  [2]*decad.Body // the printed collar rings on the axle beside the -X and +X cheeks
	Arm      *decad.Body    // the arm that holds the dog, in the slot under the base
	Dog      *decad.Body    // the dog: under the rim when set, fallen onto the carrier's axle when sprung
}

// JawLifts are the jaw lifts the two frames force with the +X loop at th, each loop at LoopAngles(th). The -X loop
// lifts each jaw as the +X loop lifts the other, and each jaw stands at the higher of its two lifts.
func JawLifts(th float64) [2]float64 {
	a := LoopAngles(th)
	return [2]float64{max(JawLift(0, a[0]), JawLift(1, a[1])), max(JawLift(1, a[0]), JawLift(0, a[1]))}
}

// BuildTrap builds the whole trap with the +X loop turned th degrees, from SetAngle (set) to ClosedAngle (sprung).
func BuildTrap(ctx context.Context, doc *decad.Document, th float64) *Trap {
	t := &Trap{LoopAngles: LoopAngles(th), Lifts: JawLifts(th), Base: BuildBase(ctx, doc)}
	jaw := BuildJaw(ctx, doc)
	jaws := [2]*decad.Body{jaw, mustPair(decad.Copy(jaw).Do(ctx))}
	for side := range 2 {
		t.Jaws[side] = mustPair(decad.Transform(jaws[side], JawPose(side, t.Lifts[side])).Do(ctx))
	}
	// The -X loop, its spring and rod are the +X ones turned a half turn about Z, and so is the -X jaw rod.
	half := halfTurn()
	for i, pose := range []r3.Transform{r3.Identity(), half} {
		th := t.LoopAngles[i]
		t.Springs[i] = mustPair(decad.Transform(BuildSpring(ctx, doc, th), pose).Do(ctx))
		t.Loops[i] = mustPair(decad.Transform(BuildLoop(ctx, doc), mustPair(LoopPose(th).Then(pose))).Do(ctx))
		t.LoopPins[i] = mustPair(decad.Transform(BuildLoopPin(ctx, doc), pose).Do(ctx))
	}
	for i, pose := range []r3.Transform{half, r3.Identity()} {
		t.JawPins[i] = mustPair(decad.Transform(BuildJawPin(ctx, doc), pose).Do(ctx))
	}
	tilt, turn := 0.0, 0.0
	if th > SetAngle()+1e-9 {
		tilt, turn = PanStopTilt(), DogFiredTurn()
	}
	t.Pan = mustPair(decad.Transform(BuildPan(ctx, doc), PanPose(tilt)).Do(ctx))
	t.PanAxle = BuildPanAxle(ctx, doc)
	t.Collars = [2]*decad.Body{BuildPanCollar(ctx, doc, -1), BuildPanCollar(ctx, doc, 1)}
	t.Arm = BuildArm(ctx, doc)
	t.Dog = mustPair(decad.Transform(BuildDog(ctx, doc), DogPose(turn)).Do(ctx))
	for _, group := range []struct {
		name   string
		bodies []*decad.Body
	}{
		{"Bases", []*decad.Body{t.Base}}, {"Jaws", t.Jaws[:]}, {"Loops", t.Loops[:]},
		{"Loop Springs", t.Springs[:]}, {"Jaw Pins", t.JawPins[:]},
		{"Loop Pins", t.LoopPins[:]}, {"Pans", []*decad.Body{t.Pan}}, {"Pan Axles", []*decad.Body{t.PanAxle}},
		{"Pan Collars", t.Collars[:]},
		{"Arms", []*decad.Body{t.Arm}}, {"Dogs", []*decad.Body{t.Dog}},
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
