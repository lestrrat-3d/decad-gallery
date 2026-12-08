package beartrap

import (
	"context"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/r3"
)

// Trap holds the trap's bodies posed with the loop, the pan and the dog each at one angle.
type Trap struct {
	LoopAngle float64    // degrees the loop stands turned up from its rest
	Lifts     [2]float64 // each jaw's lift from lying flat, in degrees: -Y jaw, then +Y jaw
	PanAngle  float64    // degrees the pan is pressed down from set
	DogAngle  float64    // degrees the dog is thrown up from set

	Base    *decad.Body
	Jaws    [2]*decad.Body // -Y jaw, then +Y jaw
	Loop    *decad.Body
	Springs [2]*decad.Body // -Y coil (right-hand), then +Y coil (left-hand)
	Hubs    [2]*decad.Body
	JawPins [2]*decad.Body // -X pin, then +X pin
	LoopPin *decad.Body

	Lever *decad.Body // the pan's lever
	Disc  *decad.Body // the pan's disc
	Dog   *decad.Body
	Arm   *decad.Body
	// Bolts and Nuts are the M2 hardware: the pan pivot, the dog pivot, the disc bolt, then the two foot bolts.
	Bolts, Nuts []*decad.Body
}

// SprungDog is how far the sprung trap shows the dog thrown up: past upright, falling back over the arm.
const SprungDog = 120.0

// JawLifts are the jaw lifts the frame forces with the loop at th, neither below lying flat.
func JawLifts(th float64) [2]float64 {
	return [2]float64{JawLift(0, th), JawLift(1, th)}
}

// BuildTrap builds the whole trap with the loop turned th degrees, from SetAngle (set) to ClosedAngle (sprung). The
// trap is set at SetAngle, with the pan up and the dog on the jaw; any other angle shows it sprung, with the dog
// thrown up by SprungDog.
func BuildTrap(ctx context.Context, doc *decad.Document, th float64) *Trap {
	dog := 0.0
	if th != SetAngle() {
		dog = SprungDog
	}
	return BuildTrapPosed(ctx, doc, th, 0, dog)
}

// BuildTrapPosed builds the whole trap with the loop turned th degrees, the pan pressed pan degrees and the dog thrown
// up dog degrees.
func BuildTrapPosed(ctx context.Context, doc *decad.Document, th, pan, dog float64) *Trap {
	t := &Trap{LoopAngle: th, Lifts: JawLifts(th), PanAngle: pan, DogAngle: dog, Base: BuildBase(ctx, doc)}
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
	panPose, dogPose := PanPose(pan), DogPose(dog)
	t.Lever = mustPair(decad.Transform(BuildPan(ctx, doc), panPose).Do(ctx))
	t.Disc = mustPair(decad.Transform(BuildDisc(ctx, doc), panPose).Do(ctx))
	t.Dog = mustPair(decad.Transform(BuildDog(ctx, doc), dogPose).Do(ctx))
	t.Arm = BuildArm(ctx, doc)
	for _, f := range []struct {
		site m2fastener.Site
		pose r3.Transform
	}{
		{panPivotSite(), r3.Identity()}, {dogPivotSite(), r3.Identity()}, {discSite(), panPose},
		{footSite(footBolts[0]), r3.Identity()}, {footSite(footBolts[1]), r3.Identity()},
	} {
		bolt := mustPair(m2fastener.PlaceBolt(ctx, doc, f.site)).Body
		nut := mustPair(m2fastener.PlaceNut(ctx, doc, f.site)).Body
		t.Bolts = append(t.Bolts, mustPair(decad.Transform(bolt, f.pose).Do(ctx)))
		t.Nuts = append(t.Nuts, mustPair(decad.Transform(nut, f.pose).Do(ctx)))
	}
	for _, group := range []struct {
		name   string
		bodies []*decad.Body
	}{
		{"Bases", []*decad.Body{t.Base}}, {"Jaws", t.Jaws[:]}, {"Loops", []*decad.Body{t.Loop}},
		{"Loop Springs", t.Springs[:]}, {"Spring Hubs", t.Hubs[:]}, {"Jaw Pins", t.JawPins[:]},
		{"Loop Pins", []*decad.Body{t.LoopPin}}, {"Pan Levers", []*decad.Body{t.Lever}},
		{"Pan Discs", []*decad.Body{t.Disc}}, {"Dogs", []*decad.Body{t.Dog}}, {"Dog Arms", []*decad.Body{t.Arm}},
		{"Bolts", t.Bolts}, {"Nuts", t.Nuts},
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
