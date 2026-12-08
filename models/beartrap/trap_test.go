package beartrap

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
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
	doc := decad.New()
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

// TestSpringLegs checks the spring's legs: the inner leg bears on the frame at every loop angle, and the outer leg's
// seat stays clear of the wire through the stroke.
func TestSpringLegs(t *testing.T) {
	require.InDelta(t, 80, SetDeflection(), 2)
	for _, th := range []float64{SetAngle(), ClosedAngle()} {
		doc := decad.New()
		loop := mustPair(decad.Transform(BuildLoop(t.Context(), doc), LoopPose(th)).Do(t.Context()))
		base := BuildBase(t.Context(), doc)
		for side := range 2 {
			spring := BuildSpring(t.Context(), doc, side, th)
			r, err := doc.ContactPair(t.Context(), spring, loop, r3.Identity(), r3.Identity(), contactRequest())
			require.NoError(t, err)
			require.NotEqual(t, decad.ContactOverlapping, r.Relation, "loop %g side %d", th, side)
			require.NotNil(t, r.Gap, "loop %g side %d", th, side)
			require.Less(t, r.Gap.Value.Base()+r.Gap.Bound.Base(), .2, "loop %g side %d: leg off the frame", th, side)
			requireGap(t, doc, spring, base, r3.Identity(), r3.Identity(), 0, "outer leg in its seat")
		}
	}
}

// TestTrapPoses builds the whole trap set and sprung and proves every pair of bodies apart, except the pairs that
// bear on each other: the jaws and spring legs on the frame, the lever on the base (its stop, and its leaf's preload),
// the disc on the lever's seat, the arm's foot under the base, each bolt head on its pocket's floor, and, set, the
// dog on the jaw and the lip on the dog, or, sprung, the jaws' teeth on each other.
func TestTrapPoses(t *testing.T) {
	for _, th := range []float64{SetAngle(), ClosedAngle()} {
		doc := decad.New()
		trap := BuildTrap(t.Context(), doc, th)
		require.NoError(t, doc.VerifyContainers().Err())
		var names []string
		for _, c := range doc.Root().Children() {
			names = append(names, c.Name())
		}
		require.ElementsMatch(t, []string{"Bases", "Jaws", "Loops", "Loop Springs", "Spring Hubs", "Jaw Pins",
			"Loop Pins", "Pan Levers", "Pan Discs", "Dogs", "Dog Arms", "Bolts", "Nuts"}, names)
		touching := map[[2]*decad.Body]bool{
			{trap.Jaws[0], trap.Loop}: true, {trap.Jaws[1], trap.Loop}: true,
			{trap.Springs[0], trap.Loop}: true, {trap.Springs[1], trap.Loop}: true,
			{trap.Lever, trap.Base}: true, {trap.Disc, trap.Lever}: true, {trap.Arm, trap.Base}: true,
		}
		// Bolts: the pan pivot, the dog pivot, the disc bolt, then the two foot bolts. Each head bears on the part
		// its pocket is in.
		// Each bolt's shank also runs through the bore of its own nut.
		for i, part := range []*decad.Body{trap.Base, trap.Arm, trap.Disc, trap.Arm, trap.Arm} {
			touching[[2]*decad.Body{trap.Bolts[i], part}] = true
			touching[[2]*decad.Body{trap.Bolts[i], trap.Nuts[i]}] = true
		}
		if th == ClosedAngle() {
			touching[[2]*decad.Body{trap.Jaws[0], trap.Jaws[1]}] = true
		} else {
			touching[[2]*decad.Body{trap.Dog, trap.Jaws[1]}] = true
			touching[[2]*decad.Body{trap.Dog, trap.Lever}] = true
		}
		bodyNames := trapBodyNames(trap)
		allowed := func(a, b *decad.Body) bool { return touching[[2]*decad.Body{a, b}] || touching[[2]*decad.Body{b, a}] }
		report, err := doc.Verify(t.Context())
		require.NoError(t, err)
		for _, p := range report.Interferences {
			require.True(t, allowed(p.A, p.B), "loop %g: %s and %s share material", th, bodyNames[p.A], bodyNames[p.B])
		}
		for _, d := range report.Diagnostics {
			if d.Pair != nil {
				require.True(t, allowed(d.Pair.A, d.Pair.B), "loop %g: %s and %s undecided: %s", th, bodyNames[d.Pair.A],
					bodyNames[d.Pair.B], d.Code)
			}
		}
	}
}

func TestPrintedPartCorners(t *testing.T) {
	doc := decad.New()
	for _, part := range []struct {
		name   string
		body   *decad.Body
		up     r3.Vec
		exempt []cornercheck.Exempt
	}{
		{"base", BuildBase(t.Context(), doc), r3.Vec{Z: 1}, footNutExempt()},
		{"loop", BuildLoop(t.Context(), doc), r3.Vec{Z: 1}, nil},
		{"hub", BuildHub(t.Context(), doc, 1), r3.Vec{Y: 1}, nil},
		{"lever", BuildPan(t.Context(), doc), r3.Vec{X: 1}, nil},
		{"disc", BuildDisc(t.Context(), doc), r3.Vec{Z: 1}, nil},
		{"dog", BuildDog(t.Context(), doc), r3.Vec{X: 1}, nil},
		{"arm", BuildArm(t.Context(), doc), r3.Vec{Z: 1}, nil},
	} {
		findings, err := cornercheck.Check(t.Context(), part.body, part.up, part.exempt)
		require.NoError(t, err, part.name)
		require.Empty(t, findings, "%s: %s", part.name, cornercheck.Report(findings, 8))
	}
}
