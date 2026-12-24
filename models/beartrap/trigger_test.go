package beartrap

// CI: isolated-tests

import (
	"fmt"
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/decad-gallery/internal/splitcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestTriggerSketchesFullyConstrained(t *testing.T) {
	sketches := map[string]*sketch.Sketch{
		"pan": panSketch(), "-X cheek": cheekSketch(-cheekX1), "+X cheek": cheekSketch(cheekX0),
		"+X leaf slit": slotSketch(-1, slitInX, leafRoot, slitInX, slitTipY, slitInW/2),
		"tip slit":     slotSketch(-1, slitOutX, slitTipY, slitInX, slitTipY, slitTipW/2),
		"dog":          chainSketch(r3.Vec{X: -dogHalfW}, r3.Vec{Y: 1}, r3.Vec{Z: 1}, dogOutline),
		"arm":          armSketch(),
		"nose":         chainSketch(r3.Vec{Y: noseHalfY}, r3.Vec{X: 1}, r3.Vec{Z: 1}, noseOutline()),
	}
	for name, s := range sketches {
		_, err := s.Solve(t.Context())
		require.NoError(t, err, name)
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), s), name)
	}
}

// TestDogHoldsJaw proves the set dog stops the +Y jaw at SetLift: a tooth tip meets the dog's underside there, and
// 0.05° higher the jaw would run into it.
func TestDogHoldsJaw(t *testing.T) {
	doc := NewDocument()
	jaw, dog := BuildJaw(t.Context(), doc), BuildDog(t.Context(), doc)
	requireTouchOrNear(t, doc, jaw, dog, JawPose(1, SetLift), DogPose(0), .05, "jaw at SetLift")
	requireOverlap(t, doc, jaw, dog, JawPose(1, SetLift+.05), DogPose(0), "jaw past SetLift")
}

// TestDogCatchesRim proves the set dog bears up on the rim's outer bottom corner without sharing material, the corner
// resting on the dog's sloping top face past its end, and that P lies on the face's normal through the corner, so the
// jaw's push on the dog does not turn the pan.
func TestDogCatchesRim(t *testing.T) {
	doc := NewDocument()
	pan, dog := BuildPan(t.Context(), doc), BuildDog(t.Context(), doc)
	// DogSetTurn places the dog on the rim's corner exactly. Decad reads the pair within the pan's mesh bound, so a
	// turn of 0.02° down (0.02 mm at the catch) is proven clear, and 0.05° up overlaps, which brackets the touch.
	requireHeld(t, doc, pan, dog, PanPose(0), DogPose(0), .04, "dog under the rim")
	requireGap(t, doc, pan, dog, PanPose(0), DogPose(.02), 0, roundRequest(), "dog turned down 0.02°")
	requireOverlap(t, doc, pan, dog, PanPose(0), DogPose(-.05), "dog turned up into the rim")
	// The rim's outer bottom corner rests on the dog's sloping top face, and P lies on the face's normal through it:
	// the jaw's push on the dog passes through P and does not turn the pan.
	a, along, normal := dogTopFace(t)
	corner := r3.Vec{Y: panR - panEdge, Z: rimBottom}
	require.InDelta(t, 0, corner.Sub(a).Dot(normal), .01, "the rim corner lies on the dog's top face")
	require.Greater(t, corner.Sub(a).Dot(along), .5, "the rim corner sits past the dog's end")
	p := r3.Vec{Y: TriggerPivot[0], Z: TriggerPivot[1]}
	require.InDelta(t, 0, p.Sub(corner).Dot(along), .05, "P lies on the face's normal through the rim corner")
}

// TestPanDetent checks the detent: the pan's weight alone stays well under the crest force, a press of about 93 g at
// the pan's centre fires it, a pan 50% heavier still needs about 84 g, and the leaf's root stress at full bend stays
// low for PLA.
func TestPanDetent(t *testing.T) {
	pan := BuildPan(t.Context(), NewDocument())
	weight, centroidY := panWeight(t, pan)
	press := FirePress(weight, centroidY)
	require.InDelta(t, .909, press, .05, "press %g N (%g g) to fire", press, press/gravity)
	require.Greater(t, press, 2*weight, "the pan's weight alone comes near firing it")
	// A pan 50% heavier, from a denser print or a heavier filament, still needs a firm press.
	heavy := FirePress(1.5*weight, centroidY)
	require.InDelta(t, .825, heavy, .05, "heavy pan: press %g N (%g g) to fire", heavy, heavy/gravity)
	require.Greater(t, heavy, 2*1.5*weight, "a 50%% heavier pan comes near firing it")
	require.Less(t, LeafRootStress(), 15.0)
}

// TestTriggerReleases proves the order of the pan's travel: the bump passes the ridge's crest, then the rim leaves
// the dog's end, then the nose lands on the pocket's floor and stops the pan with the dog clear by 0.4 mm or more.
// Up to the release the rim's corner presses into the dog's face by under 0.05 mm, which the jaw's spring takes.
func TestTriggerReleases(t *testing.T) {
	doc := NewDocument()
	pan, dog := BuildPan(t.Context(), doc), BuildDog(t.Context(), doc)
	snap, release, stop := SnapTilt(), releaseTilt(t, doc, pan, dog), PanStopTilt()
	require.InDelta(t, 1.001, snap, .05)
	require.InDelta(t, 2.801, release, .05)
	require.InDelta(t, 4.945, stop, .05)
	require.Less(t, snap, release, "snap %g, release %g", snap, release)
	require.Less(t, release, stop-1, "release %g, stop %g", release, stop)
	requireGap(t, doc, pan, dog, PanPose(stop), DogPose(0), .4, contactRequest(), "dog clear of the stopped pan")
	// The rim's corner turns about P on the dog face's normal, so it slides along the face and presses into it only by
	// the arc's sag, which the jaw's spring takes.
	a, _, normal := dogTopFace(t)
	corner := PanPose(release).Apply(r3.Vec{Y: panR - panEdge, Z: rimBottom})
	require.Less(t, corner.Sub(a).Dot(normal), .05, "the rim's corner presses into the dog's face")
}

// TestPanFits proves the pan turns freely on its axle (Regular fit) and the axle presses into both ears, and checks
// the axle against Split shafts: its two halves, split on the plane through its axis and Z, have no violation.
func TestPanFits(t *testing.T) {
	doc := NewDocument()
	base, pan, axle := BuildBase(t.Context(), doc), BuildPan(t.Context(), doc), BuildPanAxle(t.Context(), doc)
	id := r3.Identity()
	requireGap(t, doc, axle, pan, id, id, .3, roundRequest(), "pan on its axle")
	requirePress(t, doc, axle, base, "axle in its ears")
	for i, end := range []float64{-1, 1} {
		// Decad reads the base within its mesh bound, about 0.047 mm here.
		requireHeld(t, doc, BuildPanCollar(t.Context(), doc, end), base, id, id, .05, fmt.Sprintf("collar %d on its ear", i))
	}
}

// TestPanAxleSplits checks the stepped pan axle against Split shafts: split by the plane through its axis and Z
// (normal Y), it has no violation, and sections up from the seam read no corner sharper than the rule allows, at the
// heights SplitHeights gives for its smallest radius, the -X ear section's 3.0.
func TestPanAxleSplits(t *testing.T) {
	axle := BuildPanAxle(t.Context(), NewDocument())
	p, seam := r3.Vec{Y: TriggerPivot[0], Z: TriggerPivot[1]}, r3.Vec{Y: 1}
	report, err := splitcheck.Check(t.Context(), splitcheck.Shaft{Body: axle, Point: p, Axis: r3.Vec{X: 1}, Normal: seam}, .01)
	require.NoError(t, err)
	require.Empty(t, report.Violations)
	require.InDelta(t, 1, math.Abs(report.Normal.Dot(seam)), 1e-9)
	heights, err := cornercheck.SplitHeights(p, seam, panAxleRm)
	require.NoError(t, err)
	fs, err := cornercheck.CheckAt(t.Context(), axle, seam, heights, nil)
	require.NoError(t, err)
	require.Empty(t, fs, cornercheck.Report(fs, 5))
}

// TestPanCollars checks the axle's two collar rings against Arbor collars: each is collarLen (3.0 mm) long and
// 2*collarR (11 mm) across, its bore wall 1.6 mm or more, it stops on its axle cone, it stands 0.2 mm (Tight) off its
// cheek, and it prints on a face with no face leaning down more than 45° from vertical.
func TestPanCollars(t *testing.T) {
	doc := NewDocument()
	pan, axle := BuildPan(t.Context(), doc), BuildPanAxle(t.Context(), doc)
	id := r3.Identity()
	for i, end := range []float64{-1, 1} {
		ring := BuildPanCollar(t.Context(), doc, end)
		name := fmt.Sprintf("collar %d", i)
		box, err := ring.Bounds()
		require.NoError(t, err, name)
		require.InDelta(t, collarLen, box.Max.X-box.Min.X, 1e-6, name)
		require.GreaterOrEqual(t, box.Max.X-box.Min.X, 3.0-1e-9, name)
		require.InDelta(t, 2*collarR, box.Max.Y-box.Min.Y, 1e-6, name)
		require.InDelta(t, end*(collarX0+collarLen/2), (box.Min.X+box.Max.X)/2, 1e-6, name)
		require.GreaterOrEqual(t, collarR-max(panAxleR, panAxleRm)-pressGap, 1.6, "collar bore wall")
		requireHeld(t, doc, ring, axle, id, id, .02, name+" on its axle cone")
		// The pan's mesh reads its cheek faces within about 0.022 mm.
		require.NoError(t, heldcheck.Run(t.Context(), ring, pan))
		r, err := doc.ContactPair(t.Context(), ring, pan, id, id, roundRequest())
		require.NoError(t, err, name)
		require.Equal(t, decad.ContactSeparated, r.Relation, name+" off its cheek")
		require.InDelta(t, collarX0-cheekX1, r.Gap.Value.Base(), r.Gap.Bound.Base()+1e-3, name+" off its cheek")
		require.Zero(t, overhangs(t, ring, r3.Vec{X: 1}), name+" downward faces")
	}
}

// TestPanTravel proves the pan touches the base level, where the nose's bump lies on the ridge, and on its stop,
// where the nose's tip lies on the pocket floor, and clears the base by 0.05 mm or more 0.3° before the stop. Between,
// the leaf bends aside as the bump passes, so the tilts between are not checked. The pan's clearance on its axle does
// not change as it tilts; TestPanFits checks it.
func TestPanTravel(t *testing.T) {
	doc := NewDocument()
	base, pan := BuildBase(t.Context(), doc), BuildPan(t.Context(), doc)
	id := r3.Identity()
	requireTouchOrNear(t, doc, pan, base, PanPose(0), id, .01, "bump on the ridge")
	requireTouchOrNear(t, doc, pan, base, PanPose(PanStopTilt()), id, .01, "nose on the pocket floor")
	requireGap(t, doc, pan, base, PanPose(PanStopTilt()-.3), id, .05, contactRequest(), "pan past the ridge")
}

// TestPanClearsJaws proves the pan clears both jaws set, and on its stop clears them through their whole rise.
func TestPanClearsJaws(t *testing.T) {
	doc := NewDocument()
	pan, jaw := BuildPan(t.Context(), doc), BuildJaw(t.Context(), doc)
	for side := range 2 {
		lift := JawLifts(SetAngle())[side]
		requireGap(t, doc, pan, jaw, PanPose(0), JawPose(side, lift), .5, contactRequest(), fmt.Sprintf("jaw %d set", side))
	}
	for _, th := range []float64{SetAngle(), 10, 20, ClosedAngle()} {
		for side := range 2 {
			requireGap(t, doc, pan, jaw, PanPose(PanStopTilt()), JawPose(side, JawLifts(th)[side]), .5, contactRequest(),
				fmt.Sprintf("jaw %d with the loop at %g", side, th))
		}
	}
}

// TestTriggerSetContacts proves the trigger's parts that bear on each other in the set trap touch without sharing
// material: the rim on the dog, the nose's bump on the ridge and the arm on its slot's roof.
func TestTriggerSetContacts(t *testing.T) {
	doc := NewDocument()
	base, pan := BuildBase(t.Context(), doc), BuildPan(t.Context(), doc)
	dog, arm := BuildDog(t.Context(), doc), BuildArm(t.Context(), doc)
	id := r3.Identity()
	requireHeld(t, doc, pan, dog, PanPose(0), DogPose(0), .04, "rim on the dog")
	requireHeld(t, doc, pan, base, PanPose(0), id, .08, "nose on the ridge")
	requireHeld(t, doc, arm, base, id, id, .08, "arm on the slot's roof")
}

// TestJawClearsTrigger proves the +Y jaw, from lying flat to closed, clears the base's tab and ears and the carrier's
// axle by 5 mm or more. No point of the jaw lies more than 80 mm from its pivot axis (76.2 at its corners), so a 2.5°
// step moves it at most 3.5 mm, and no contact hides between steps.
func TestJawClearsTrigger(t *testing.T) {
	doc := NewDocument()
	jaw, axle, ears := BuildJaw(t.Context(), doc), BuildPanAxle(t.Context(), doc), triggerStandIn(t, doc)
	id := r3.Identity()
	closed := JawLifts(ClosedAngle())[1]
	for lift := 0.0; ; lift = min(lift+2.5, closed) {
		requireGap(t, doc, jaw, ears, JawPose(1, lift), id, 5, contactRequest(), fmt.Sprintf("jaw at %g° off the ears", lift))
		requireGap(t, doc, jaw, axle, JawPose(1, lift), id, 5, contactRequest(), fmt.Sprintf("jaw at %g° off the axle", lift))
		if lift == closed {
			break
		}
	}
}

// TestDogPrintsFlat proves the dog prints on its bar's -X face with no support: its axle starts on that face, so
// nothing stands below it, and no face leans down more than 45° from vertical.
func TestDogPrintsFlat(t *testing.T) {
	dog := BuildDog(t.Context(), NewDocument())
	box, err := dog.Bounds()
	require.NoError(t, err)
	require.InDelta(t, -dogHalfW, box.Min.X, 1e-6, "the dog's lowest point lies on its bed face")
	require.Zero(t, overhangs(t, dog, r3.Vec{X: 1}), "the dog's downward faces")
}

// TestDogSweep checks the fired dog's path at six turns: from 55° up, near the arm it strikes on the throw, back down
// past the stopped pan, to its rest on the carrier's axle. At each it clears the pan by 0.3 mm or more and the arm.
// The turns between are not checked. The dog turns in the arm's clip with 0.5 mm all round.
func TestDogSweep(t *testing.T) {
	doc := NewDocument()
	pan, dog, arm := BuildPan(t.Context(), doc), BuildDog(t.Context(), doc), BuildArm(t.Context(), doc)
	axle := BuildPanAxle(t.Context(), doc)
	id := r3.Identity()
	requireGap(t, doc, dog, arm, DogPose(0), id, .45, roundRequest(), "dog in the clip")
	requireTouchOrNear(t, doc, dog, axle, DogPose(DogFiredTurn()), id, .01, "dog resting on the axle")
	for _, turn := range []float64{-55, -40, -20, 0, 10, DogFiredTurn()} {
		requireGap(t, doc, dog, pan, DogPose(turn), PanPose(PanStopTilt()), .3, contactRequest(),
			fmt.Sprintf("dog at %g° past the stopped pan", turn))
		requireGap(t, doc, dog, arm, DogPose(turn), id, 0, contactRequest(), fmt.Sprintf("dog at %g° off the arm", turn))
	}
}

// TestArmHook proves the arm's rib holds it in the base: in place it clears the base, 0.15 mm lower it still does,
// and 0.25 mm lower the rib meets the groove's floor. It goes in 6.4 mm +Y of its place, the rib rising through
// the entry notch, and slides -Y into place clear of the base.
func TestArmHook(t *testing.T) {
	// The trap builds its base and arm unposed, as this test reads them.
	doc, trap := sharedTrap(t, SetAngle())
	base, arm := trap.Base, trap.Arm
	id := r3.Identity()
	requireTouchOrNear(t, doc, arm, base, id, id, .01, "arm on the slot's roof")
	requireGap(t, doc, arm, base, shift(r3.Vec{Z: -.15}), id, 0, contactRequest(), "arm 0.15 mm down")
	requireOverlap(t, doc, arm, base, shift(r3.Vec{Z: -.25}), id, "arm 0.25 mm down")
	for _, at := range []r3.Vec{{Y: armDrop, Z: -6}, {Y: armDrop, Z: -3}, {Y: armDrop, Z: -.05}, {Y: armDrop / 2, Z: -.05}} {
		requireGap(t, doc, arm, base, shift(at), id, 0, contactRequest(), fmt.Sprintf("arm going in at %v", at))
	}
}

// TestClipWall proves the clip keeps its full 2.0 mm wall round the dog's axle through its whole thickness, up to the
// arm's X = 5 face, whose chamfer stops at the clip.
func TestClipWall(t *testing.T) {
	arm := BuildArm(t.Context(), NewDocument())
	require.NoError(t, heldcheck.Run(t.Context(), arm))
	pivot := r3.Vec{Y: DogPivot[0], Z: DogPivot[1]}
	for _, x := range []float64{clipX0 + .05, 4, armX1 - armEdge/2, armX1 - .02} {
		plane, err := r3.NewFrame(r3.Vec{X: x}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
		require.NoError(t, err)
		section, err := arm.SectionOutline(t.Context(), plane, units.Millimeters(.005))
		require.NoError(t, err)
		center := pivot.Add(r3.Vec{X: x})
		require.Len(t, section.Loops, 2, "the arm's outline and the bore at X = %g", x)
		// near and far are the least and greatest distance of each loop from the bore's axis.
		var near, far [2]float64
		for i, loop := range section.Loops {
			near[i] = math.Inf(1)
			for k, a := range loop {
				side := loop[(k+1)%len(loop)].Sub(a)
				along := 0.0
				if n := side.Dot(side); n > 0 {
					along = max(0, min(1, center.Sub(a).Dot(side)/n))
				}
				near[i] = min(near[i], a.Add(side.Scale(along)).Sub(center).Len())
				far[i] = max(far[i], a.Sub(center).Len())
			}
		}
		outer, bore := 0, 1
		if far[0] < far[1] {
			outer, bore = 1, 0
		}
		require.InDelta(t, clipR-clipBoreR, near[outer]-far[bore], .02, "the clip's wall at X = %g", x)
	}
}

// TestTriggerPartCorners reads each printed trigger part in its print orientation: the pan upside down, the arm on
// its X = 5 face, the dog on its side. The dog's inside corner at its bend is the owner's and stays sharp. The
// carrier's corners in the rim round stay sharp; see rimCorners.
func TestTriggerPartCorners(t *testing.T) {
	doc := NewDocument()
	bend := cornercheck.Exempt{Reason: "the owner's dog bend",
		Near: cornercheck.Disc(r3.Vec{Y: 76.88, Z: 55}, r3.Vec{X: 1}, 1)}
	for _, part := range []struct {
		name   string
		body   *decad.Body
		up     r3.Vec
		exempt []cornercheck.Exempt
	}{
		{"pan", BuildPan(t.Context(), doc), r3.Vec{Z: -1}, rimCorners()},
		{"arm", BuildArm(t.Context(), doc), r3.Vec{X: -1}, nil},
		{"dog", BuildDog(t.Context(), doc), r3.Vec{X: 1}, []cornercheck.Exempt{bend}},
	} {
		findings, err := cornercheck.Check(t.Context(), part.body, part.up, part.exempt)
		require.NoError(t, err, part.name)
		require.Empty(t, findings, "%s: %s", part.name, cornercheck.Report(findings, 8))
	}
}
