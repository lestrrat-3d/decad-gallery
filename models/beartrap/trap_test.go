package beartrap

// CI: isolated-tests

import (
	"fmt"
	"math"
	"strings"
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
	set := LoopAngles(SetAngle())
	for _, th := range []float64{set[1], set[0], 3, 6, 10, 15, 20, 25, 30, ClosedAngle()} {
		for side := range 2 {
			lift := JawLift(side, th)
			at := func(d float64) *decad.ContactReport {
				require.NoError(t, heldcheck.Run(t.Context(), loop, jaw))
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
	sketches := map[string]*sketch.Sketch{"recess": recessSketch(), "+Y lug": lugSketch(1, lugY1, plateT),
		"-Y lug": lugSketch(1, -lugY0, plateT), "-X end lug": lugSketch(-1, lugY1, plateT), "+Y groove": grooveSketch(grooveY), "-Y groove": grooveSketch(-grooveY),
		"post": roundTopSketch(postXs[2], 0, PivotZ, postT/2, blockFoot), "ear": roundTopSketch(earXs[1], TriggerPivot[0], TriggerPivot[1], hubR, plateT),
		"-X leaf slit": slotSketch(-1, slitOutX, leafRoot, slitOutX, slitTipY, slitOutW/2)}
	for _, c := range socketSketches() {
		sketches[c.name] = c.s
	}
	for name, s := range sketches {
		_, err := s.Solve(t.Context())
		require.NoError(t, err, name)
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), s), name)
	}
}

func TestPinSketchesFullyConstrained(t *testing.T) {
	sketches := map[string]*sketch.Sketch{"jaw pin": jawPinSketch(), "loop pin": loopPinSketch()}
	for name, s := range sketches {
		_, err := s.Solve(t.Context())
		require.NoError(t, err, name)
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), s), name)
	}
}

// TestSpringCloses proves the small spring closes the trap from the set pose: at every loop angle from set to sprung
// its torque on the loop beats what lifting solid-PLA jaws and loop takes, the wire stays below its bending yield,
// and the lower leg's tip stays in its groove. Both springs together beat both jaws and both loops by about 120%.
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
	// With both springs, both loops' torque against both jaws and both loops, the loops taken at one angle.
	least := math.Inf(1)
	for i := range 401 {
		th := set + (closed-set)*float64(i)/400
		c := LoopPose(th).Apply(w.loopAt)
		load := w.closingLoad(th) + w.loop*gravity*math.Abs(LoopHinge.X-c.X)
		least = min(least, 2*HingeTorque(th)/load)
	}
	require.InDelta(t, 2.2, least, .02, "two loops beat the load by about 120%%")
}

// TestSpringFits proves in Decad that each spring sits in its loop's pocket and the base's groove at the set and
// sprung poses: it overlaps neither, its upper leg bears on the pocket roof and its lower leg on the groove floor.
func TestSpringFits(t *testing.T) {
	for _, th := range []float64{SetAngle(), ClosedAngle()} {
		doc, trap := sharedTrap(t, th)
		for i := range 2 {
			name := fmt.Sprintf("loop %d at %.2f: ", i, trap.LoopAngles[i])
			requireBearing(t, doc, trap.Springs[i], trap.Loops[i], name+"upper leg on the pocket roof")
			requireBearing(t, doc, trap.Springs[i], trap.Base, name+"lower leg on the groove floor")
		}
	}
}

// TestPinFits proves the rods fit every part they pass through: each rod presses into both its sockets with 0.05 mm
// all round, the jaws turn loosely on the jaw rods (0.5 mm) and the loop on its rod with a Regular fit (0.35 mm). The
// jaws and the loop turn about the rods' axes, so the set pose stands for every pose.
func TestPinFits(t *testing.T) {
	doc, trap := sharedTrap(t, SetAngle())
	id := r3.Identity()
	for i := range 2 {
		requirePress(t, doc, trap.JawPins[i], trap.Base, fmt.Sprintf("jaw rod %d in its sockets", i))
		for side := range 2 {
			requireGap(t, doc, trap.JawPins[i], trap.Jaws[side], id, id, .45, roundRequest(),
				fmt.Sprintf("jaw rod %d in jaw %d", i, side))
		}
	}
	for i := range 2 {
		requirePress(t, doc, trap.LoopPins[i], trap.Base, fmt.Sprintf("loop rod %d in its sockets", i))
		requireGap(t, doc, trap.LoopPins[i], trap.Loops[i], id, id, .3, roundRequest(), fmt.Sprintf("loop %d on its rod", i))
	}
}

// TestPinSockets proves each rod sits in a socket at both ends, so the sockets hold its two halves together: the rod
// fills each of its two socket holes, and the post or lug round each hole runs 2 mm or more along the rod, where
// TestPinFits proves the base 0.05 mm off the rod all round. Its outer end lies flush with the outer face of its post
// or lug.
func TestPinSockets(t *testing.T) {
	doc := NewDocument()
	holes := map[string]*decad.Body{}
	spans := map[string][2]float64{} // each hole's span along its rod's axis, measured along +X or +Y
	// walls are the post's or lug's faces each socket runs between: the material that grips the rod.
	walls := map[string][2]float64{
		"+X inner socket": {postXs[2], postXs[2] + postW}, "-X inner socket": {postXs[1], postXs[1] + postW},
		"+X outer socket": {postXs[3], postXs[3] + postW}, "-X outer socket": {postXs[0], postXs[0] + postW},
		"-Y lug socket": {-lugY1, -lugY0}, "+Y lug socket": {lugY0, lugY1},
	}
	for _, c := range socketSketches() {
		holes[c.name] = c.build(t.Context(), doc)
		b, err := holes[c.name].Bounds()
		require.NoError(t, err, c.name)
		if strings.Contains(c.name, "lug") {
			spans[c.name] = [2]float64{b.Min.Y, b.Max.Y}
			continue
		}
		spans[c.name] = [2]float64{b.Min.X, b.Max.X}
	}
	half := mustPair(r3.Rotation(r3.Vec{Z: 1}, units.Degrees(180)))
	for _, c := range []struct {
		name    string
		body    *decad.Body
		span    [2]float64 // the rod's span along +X or +Y
		radius  float64
		sockets [2]string
		flush   float64 // the outer face the rod's outer end lies in, along +X or +Y
	}{
		{"-X jaw rod", mustPair(decad.Transform(BuildJawPin(t.Context(), doc), half).Do(t.Context())),
			[2]float64{-jawPinX1, -jawPinX0}, jawPinR, [2]string{"-X inner socket", "-X outer socket"}, postXs[0]},
		{"+X jaw rod", BuildJawPin(t.Context(), doc), [2]float64{jawPinX0, jawPinX1}, jawPinR,
			[2]string{"+X inner socket", "+X outer socket"}, postXs[3] + postW},
		{"loop rod", BuildLoopPin(t.Context(), doc), [2]float64{loopPinY0, loopPinY1}, loopPinR,
			[2]string{"-Y lug socket", "+Y lug socket"}, lugY1},
	} {
		for i, name := range c.sockets {
			hole := spans[name]
			shared := math.Min(c.span[1], hole[1]) - math.Max(c.span[0], hole[0])
			want := math.Pi * c.radius * c.radius * shared
			if i == 0 {
				// The blind socket holds the rod's inner end, less its tip chamfer's ring.
				want -= math.Pi * rodTipChamfer * rodTipChamfer * (c.radius - rodTipChamfer/3)
			}
			wall := walls[name]
			gripped := math.Min(c.span[1], wall[1]) - math.Max(c.span[0], wall[0])
			require.GreaterOrEqual(t, gripped, 2.0, "%s: %s grips under 2 mm of it", c.name, name)
			dup := mustPair(decad.Copy(c.body).Do(t.Context()))
			in, err := decad.Intersect(dup, mustPair(decad.Copy(holes[name]).Do(t.Context()))).Do(t.Context())
			require.NoError(t, err, "%s in %s", c.name, name)
			v, err := in.Volume()
			require.NoError(t, err, "%s in %s", c.name, name)
			require.InEpsilon(t, want, v.Value.Base(), .002, "%s in %s", c.name, name)
		}
		require.Contains(t, []float64{c.span[0], c.span[1]}, c.flush, "%s: outer end not flush", c.name)
	}
}

// TestPinStops proves each rod's blind socket floor stops it rodEndGap further in: pushed 0.2 mm inward it stays
// clear, pushed 0.3 mm it runs into the base. Outward the sockets' press fit holds it by friction, which no geometry
// check can show.
func TestPinStops(t *testing.T) {
	doc, trap := sharedTrap(t, SetAngle())
	for _, c := range []struct {
		name string
		body *decad.Body
		dir  r3.Vec
	}{
		{"-X jaw rod", trap.JawPins[0], r3.Vec{X: 1}}, {"+X jaw rod", trap.JawPins[1], r3.Vec{X: -1}},
		{"+X loop rod", trap.LoopPins[0], r3.Vec{Y: -1}}, {"-X loop rod", trap.LoopPins[1], r3.Vec{Y: 1}},
	} {
		requireGap(t, doc, c.body, trap.Base, mustPair(r3.Translation(c.dir.Scale(.2))), r3.Identity(), 0,
			roundRequest(), c.name+" short of its stop")
		require.NoError(t, heldcheck.Run(t.Context(), c.body, trap.Base))
		r, err := doc.ContactPair(t.Context(), c.body, trap.Base, mustPair(r3.Translation(c.dir.Scale(.3))), r3.Identity(),
			roundRequest())
		require.NoError(t, err, c.name)
		require.Equal(t, decad.ContactOverlapping, r.Relation, "%s past its stop", c.name)
	}
}

// TestPinSplits checks each rod against Split shafts in docs/model-pipeline.md, split on the plane through its axis
// and Z: the split check finds no violation, and each half, read on its cut face at the heights SplitHeights gives,
// has no corner finding.
func TestPinSplits(t *testing.T) {
	_, trap := sharedTrap(t, SetAngle())
	for _, c := range []struct {
		name        string
		body        *decad.Body
		point, axis r3.Vec
		seam        r3.Vec
		radius      float64
	}{
		{"-X jaw rod", trap.JawPins[0], r3.Vec{Z: PivotZ}, r3.Vec{X: 1}, jawSeam, jawPinR},
		{"+X jaw rod", trap.JawPins[1], r3.Vec{Z: PivotZ}, r3.Vec{X: 1}, jawSeam, jawPinR},
		{"+X loop rod", trap.LoopPins[0], LoopHinge, r3.Vec{Y: 1}, loopSeam, loopPinR},
		{"-X loop rod", trap.LoopPins[1], halfTurn().Apply(LoopHinge), r3.Vec{Y: 1}, loopSeam, loopPinR},
	} {
		report, err := splitcheck.Check(t.Context(), splitcheck.Shaft{
			Body: c.body, Point: c.point, Axis: c.axis, Normal: c.seam,
		}, .01)
		require.NoError(t, err, c.name)
		require.Empty(t, report.Violations, c.name)
		require.InDelta(t, 1, math.Abs(report.Normal.Dot(c.seam)), 1e-9, c.name)
		heights, err := cornercheck.SplitHeights(c.point, c.seam, c.radius)
		require.NoError(t, err, c.name)
		fs, err := cornercheck.CheckAt(t.Context(), c.body, c.seam, heights, nil)
		require.NoError(t, err, c.name)
		require.Empty(t, fs, "%s: %s", c.name, cornercheck.Report(fs, 5))
	}
}

// TestTrapPoses builds the whole trap set and sprung and proves every pair of bodies apart, except the jaws on the
// frame and, sprung, the jaws' teeth on each other.
func TestTrapPoses(t *testing.T) {
	for _, th := range []float64{SetAngle(), ClosedAngle()} {
		doc, trap := sharedTrap(t, th)
		require.NoError(t, doc.VerifyContainers().Err())
		var names []string
		for _, c := range doc.Root().Children() {
			names = append(names, c.Name())
		}
		require.ElementsMatch(t, []string{"Bases", "Jaws", "Loops", "Loop Springs", "Jaw Pins", "Loop Pins", "Pans",
			"Pan Axles", "Pan Collars", "Arms", "Dogs"}, names)
		// The pan's nose bears on the base (on the ridge set, on the pocket's floor fired) and the arm on its slot's
		// roof in both poses.
		touching := map[[2]*decad.Body]bool{
			{trap.Jaws[0], trap.Loops[0]}: true, {trap.Jaws[1], trap.Loops[0]}: true,
			{trap.Jaws[0], trap.Loops[1]}: true, {trap.Jaws[1], trap.Loops[1]}: true,
			{trap.Springs[0], trap.Loops[0]}: true, {trap.Springs[0], trap.Base}: true,
			{trap.Springs[1], trap.Loops[1]}: true, {trap.Springs[1], trap.Base}: true,
			{trap.Pan, trap.Base}: true, {trap.Arm, trap.Base}: true,
			// Each collar ring rests on its ear's inner face and on its axle cone.
			{trap.Collars[0], trap.Base}: true, {trap.Collars[0], trap.PanAxle}: true,
			{trap.Collars[1], trap.Base}: true, {trap.Collars[1], trap.PanAxle}: true,
		}
		if th == ClosedAngle() {
			touching[[2]*decad.Body{trap.Jaws[0], trap.Jaws[1]}] = true
			touching[[2]*decad.Body{trap.Dog, trap.PanAxle}] = true // the fired dog rests on the axle
		} else {
			touching[[2]*decad.Body{trap.Dog, trap.Pan}] = true     // the rim on the dog
			touching[[2]*decad.Body{trap.Dog, trap.Jaws[1]}] = true // the jaw's tooth under the dog
		}
		allowed := func(a, b *decad.Body) bool { return touching[[2]*decad.Body{a, b}] || touching[[2]*decad.Body{b, a}] }
		report, err := doc.Verify(t.Context())
		require.NoError(t, err)
		for i, body := range report.Bodies {
			require.Equal(t, decad.ValidityValid, body.Validity.Outcome, "loop %g: body %d: %+v", th, i, body.Validity.Diagnostics)
		}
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
	_, trap := sharedTrap(t, SetAngle())
	for _, part := range []struct {
		name string
		body *decad.Body
		up   r3.Vec
	}{
		// The trap builds its base unposed; its loops are posed, so the loop is built here as it prints.
		{"base", trap.Base, r3.Vec{Z: 1}},
		{"loop", BuildLoop(t.Context(), NewDocument()), r3.Vec{Z: 1}},
	} {
		findings, err := cornercheck.Check(t.Context(), part.body, part.up, nil)
		require.NoError(t, err, part.name)
		require.Empty(t, findings, "%s: %s", part.name, cornercheck.Report(findings, 8))
	}
}

// TestSocketFloorCorners reads the base at the jaw pivot's and the loop pin's heights, the blind sockets' axes, and
// finds no sharp inside corner: there each socket's floor meets its wall in the floorRound round. Sections off the
// axis read the round sharper; instructions.md lists it under Retained sharp corners. MidHeights reads the base only
// between its flat faces, below both sockets.
func TestSocketFloorCorners(t *testing.T) {
	_, trap := sharedTrap(t, SetAngle())
	findings, err := cornercheck.CheckAt(t.Context(), trap.Base, r3.Vec{Z: 1}, []float64{PivotZ, LoopHinge.Z}, nil)
	require.NoError(t, err)
	require.Empty(t, findings, cornercheck.Report(findings, 8))
}
