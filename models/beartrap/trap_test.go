package beartrap

// CI: isolated-tests

import (
	"fmt"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/stretchr/testify/require"
)

func TestLoopSketchesFullyConstrained(t *testing.T) {
	frame := frameSketch()
	_, err := frame.Solve(t.Context())
	require.NoError(t, err)
	require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), frame), "frame")
	tongue := tongueSketch()
	_, err = tongue.Solve(t.Context())
	require.NoError(t, err)
	require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), tongue), "tongue")
}

// TestJawsFollowLoop proves the closing law in Decad: at each loop angle each jaw touches the frame at the lift the
// law gives, stands clear of it 0.5 degrees further shut, and overlaps it 2 degrees further open, so a lagging jaw
// cannot stay behind the frame.
func TestJawsFollowLoop(t *testing.T) {
	doc := NewDocument()
	loop := BuildLoop(t.Context(), doc)
	jaw := BuildJaw(t.Context(), doc)
	for _, th := range []float64{SetAngle() + .5, 3, 6, 10, 15, 20, 25, 30, 33} {
		for side := range 2 {
			lift := JawLift(side, th)
			at := func(d float64) *decad.ContactReport {
				r, err := doc.ContactPair(t.Context(), loop, jaw, LoopPose(th), JawPose(side, lift+d), contactRequest())
				require.NoError(t, err, "loop %g side %d lift %+g", th, side, d)
				return r
			}
			r := at(.02)
			require.Contains(t, []decad.ContactRelation{decad.ContactBand, decad.ContactTouching}, r.Relation,
				"loop %g side %d: jaw at the law does not touch the frame", th, side)
			r = at(.5)
			require.Equal(t, decad.ContactSeparated, r.Relation, "loop %g side %d: 0.5 deg shut", th, side)
			require.Positive(t, r.Gap.Value.Base()-r.Gap.Bound.Base(), "loop %g side %d: 0.5 deg shut", th, side)
			r = at(-2)
			require.Equal(t, decad.ContactOverlapping, r.Relation, "loop %g side %d: 2 deg open", th, side)
		}
	}
}

func TestBaseSketchesFullyConstrained(t *testing.T) {
	sketches := map[string]*sketch.Sketch{"recess": recessSketch(), "+Y lug": lugSketch(lugY1, blockFoot),
		"-Y lug": lugSketch(-lugY0, blockFoot), "+Y groove": grooveSketch(grooveY), "-Y groove": grooveSketch(-grooveY),
		"inner jaw keyway": innerKeywaySketch(postXs[2] - 1), "outer jaw keyway": outerKeywaySketch(postXs[3] - 1),
		"post": postSketch(postXs[2]), "loop pin keyway": loopKeySketch(loopPinY0+loopKeyLen+keyEndGap, LoopHinge.X-loopPinFlat-pressGap, pressGap, keywayFloor)}
	for name, s := range sketches {
		_, err := s.Solve(t.Context())
		require.NoError(t, err, name)
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), s), name)
	}
}

func TestPinSketchesFullyConstrained(t *testing.T) {
	sketches := map[string]*sketch.Sketch{"jaw pin foot": jawFootSketch(),
		"jaw pin": jawPinSketch(jawPinX0), "jaw key slot": jawKeySlotSketch(), "jaw key": jawKeySketch(),
		"loop pin": loopPinSketch(loopPinY1), "loop pin head": lugSketch(loopPinY0, headFoot),
		"loop pin key": loopKeySketch(loopPinY0+loopKeyLen, LoopHinge.X-loopPinFlat-.5, 0, keywayFloor+.25)}
	for name, s := range sketches {
		_, err := s.Solve(t.Context())
		require.NoError(t, err, name)
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), s), name)
	}
}

// TestSpringCloses proves the small spring closes the trap from the set pose: at every loop angle from set to sprung
// its torque on the loop beats what lifting solid-PLA jaws and loop takes, the wire stays below its bending yield,
// and the lower leg's tip stays in its groove.
func TestSpringCloses(t *testing.T) {
	w := measureWeights(t)
	set, closed := SetAngle(), ClosedAngle()
	for i := range 13 {
		th := set + (closed-set)*float64(i)/12
		require.Greater(t, HingeTorque(th), 1.1*w.closingLoad(th), "loop %.2f: spring %.1f Nmm, load %.1f Nmm",
			th, HingeTorque(th), w.closingLoad(th))
		stress, yield := SpringStress(th)
		require.Less(t, stress, yield, "loop %.2f", th)
		tip := LowerLegTip(th)
		require.InDelta(t, -grooveY, tip.Y, 1e-9, "loop %.2f", th)
		require.Greater(t, tip.X, grooveX0+.5, "loop %.2f: leg tip past the groove's end", th)
		require.Less(t, tip.X, grooveX1, "loop %.2f: leg tip out of the groove", th)
	}
}

// TestSpringFits proves in Decad that the spring sits in the loop's pocket and the base's groove at the set and sprung
// poses: it overlaps neither, its upper leg bears on the pocket roof and its lower leg on the groove floor.
func TestSpringFits(t *testing.T) {
	for _, th := range []float64{SetAngle(), ClosedAngle()} {
		doc := NewDocument()
		loop := mustPair(decad.Transform(BuildLoop(t.Context(), doc), LoopPose(th)).Do(t.Context()))
		base := BuildBase(t.Context(), doc)
		spring := BuildSpring(t.Context(), doc, th)
		requireBearing(t, doc, spring, loop, "upper leg on the pocket roof")
		requireBearing(t, doc, spring, base, "lower leg on the groove floor")
	}
}

// TestPinFits proves the owner's keyed pins fit every part they pass through: the jaw pins turn loosely in the jaws
// (0.5 mm), the loop turns on its pin with a Regular fit (0.35 mm), each foot keeps the Tight 0.2 mm in its keyway,
// and each key presses into its keyway, and a jaw key into its pin's slot, with 0.05 mm on its sides. The jaws and the
// loop turn about the pins' axes, so the set pose stands for every pose.
func TestPinFits(t *testing.T) {
	doc := NewDocument()
	trap := BuildTrap(t.Context(), doc, SetAngle())
	id := r3.Identity()
	for i := range 2 {
		requireGap(t, doc, trap.JawPins[i], trap.Base, id, id, .2, fmt.Sprintf("jaw pin %d in its posts", i))
		requirePress(t, doc, trap.JawKeys[i], trap.Base, fmt.Sprintf("jaw key %d in its keyway", i))
		requirePress(t, doc, trap.JawKeys[i], trap.JawPins[i], fmt.Sprintf("jaw key %d in its pin", i))
		for side := range 2 {
			requireGap(t, doc, trap.JawPins[i], trap.Jaws[side], id, id, .45,
				fmt.Sprintf("jaw pin %d in jaw %d", i, side))
		}
	}
	requirePress(t, doc, trap.LoopPin, trap.Base, "loop pin key in its keyway")
	requireGap(t, doc, trap.LoopPin, trap.Loop, id, id, .3, "loop on its pin")
}

// TestPinStops proves each pin's foot or key meets its keyway's blind end within keyEndGap: a jaw pin pushed outward,
// or the loop pin pushed toward +Y, stays clear 0.2 mm along and runs into the base 0.3 mm along. The other way the
// press-fit keys hold the pins by friction, which no geometry check can show.
func TestPinStops(t *testing.T) {
	doc := NewDocument()
	trap := BuildTrap(t.Context(), doc, SetAngle())
	for _, c := range []struct {
		name string
		body *decad.Body
		dir  r3.Vec
	}{
		{"-X jaw pin", trap.JawPins[0], r3.Vec{X: -1}}, {"+X jaw pin", trap.JawPins[1], r3.Vec{X: 1}},
		{"loop pin", trap.LoopPin, r3.Vec{Y: 1}},
	} {
		requireGap(t, doc, c.body, trap.Base, mustPair(r3.Translation(c.dir.Scale(.2))), r3.Identity(), 0, c.name+" short of its stop")
		r, err := doc.ContactPair(t.Context(), c.body, trap.Base, mustPair(r3.Translation(c.dir.Scale(.3))), r3.Identity(),
			contactRequest())
		require.NoError(t, err, c.name)
		require.Equal(t, decad.ContactOverlapping, r.Relation, "%s past its stop", c.name)
	}
}

// TestTrapPoses builds the whole trap set and sprung and proves every pair of bodies apart, except the jaws on the
// frame and, sprung, the jaws' teeth on each other.
func TestTrapPoses(t *testing.T) {
	for _, th := range []float64{SetAngle(), ClosedAngle()} {
		doc := NewDocument()
		trap := BuildTrap(t.Context(), doc, th)
		require.NoError(t, doc.VerifyContainers().Err())
		var names []string
		for _, c := range doc.Root().Children() {
			names = append(names, c.Name())
		}
		require.ElementsMatch(t, []string{"Bases", "Jaws", "Loops", "Loop Springs", "Jaw Pins",
			"Jaw Keys", "Loop Pins"}, names)
		touching := map[[2]*decad.Body]bool{
			{trap.Jaws[0], trap.Loop}: true, {trap.Jaws[1], trap.Loop}: true,
			{trap.Spring, trap.Loop}: true, {trap.Spring, trap.Base}: true,
		}
		if th == ClosedAngle() {
			touching[[2]*decad.Body{trap.Jaws[0], trap.Jaws[1]}] = true
		}
		allowed := func(a, b *decad.Body) bool { return touching[[2]*decad.Body{a, b}] || touching[[2]*decad.Body{b, a}] }
		report, err := doc.Verify(t.Context())
		require.NoError(t, err)
		for _, p := range report.Interferences {
			require.True(t, allowed(p.A, p.B), "loop %g: bodies share material", th)
		}
		for _, d := range report.Diagnostics {
			if d.Pair != nil {
				require.True(t, allowed(d.Pair.A, d.Pair.B), "loop %g: pair undecided: %s", th, d.Code)
			}
		}
	}
}

func TestPrintedPartCorners(t *testing.T) {
	doc := NewDocument()
	for _, part := range []struct {
		name string
		body *decad.Body
		up   r3.Vec
	}{
		{"base", BuildBase(t.Context(), doc), r3.Vec{Z: 1}},
		{"loop", BuildLoop(t.Context(), doc), r3.Vec{Z: 1}},
	} {
		findings, err := cornercheck.Check(t.Context(), part.body, part.up, nil)
		require.NoError(t, err, part.name)
		require.Empty(t, findings, "%s: %s", part.name, cornercheck.Report(findings, 8))
	}
}
