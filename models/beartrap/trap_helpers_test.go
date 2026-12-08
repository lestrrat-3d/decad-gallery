package beartrap

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func contactRequest() decad.ContactRequest {
	return decad.ContactRequest{PointResolution: units.Millimeters(.05), NormalResolution: units.Radians(.01),
		HeldChord: units.Millimeters(.05)}
}

// requireGap requires a proven separation whose lower bound is at least minimum.
func requireGap(t *testing.T, doc *decad.Document, a, b *decad.Body, poseA, poseB r3.Transform, minimum float64,
	name string) float64 {
	t.Helper()
	r, err := doc.ContactPair(t.Context(), a, b, poseA, poseB, contactRequest())
	require.NoError(t, err, name)
	require.Equal(t, decad.ContactSeparated, r.Relation, "%s: reason %v", name, r.Reason)
	require.NotNil(t, r.Gap, name)
	lower := r.Gap.Value.Base() - r.Gap.Bound.Base()
	require.GreaterOrEqual(t, lower, minimum, "%s: gap %g ± %g", name, r.Gap.Value.Base(), r.Gap.Bound.Base())
	return lower
}

// leafTop is a height between the lever's leaf and its body: a cut there splits the leaf from the rest of the lever.
const leafTop = 11.0

// requireTouch requires a proven contact: touching, or within the contact band.
func requireTouch(t *testing.T, doc *decad.Document, a, b *decad.Body, poseA, poseB r3.Transform, name string) {
	t.Helper()
	r, err := doc.ContactPair(t.Context(), a, b, poseA, poseB, contactRequest())
	require.NoError(t, err, name)
	require.Contains(t, []decad.ContactRelation{decad.ContactBand, decad.ContactTouching}, r.Relation,
		"%s: relation %v, reason %v", name, r.Relation, r.Reason)
}

// requireOverlap requires the two bodies to share material.
func requireOverlap(t *testing.T, doc *decad.Document, a, b *decad.Body, poseA, poseB r3.Transform, name string) {
	t.Helper()
	r, err := doc.ContactPair(t.Context(), a, b, poseA, poseB, contactRequest())
	require.NoError(t, err, name)
	require.Equal(t, decad.ContactOverlapping, r.Relation, "%s: relation %v, reason %v", name, r.Relation, r.Reason)
}

// triggerSketches are every sketch the trigger's parts are built from, by name.
func triggerSketches() map[string]*sketch.Sketch {
	return map[string]*sketch.Sketch{
		"plate": plateSketch(), "cheeks": cheekPlanSketch(), "boss 0": bossSketch(footBolts[0]),
		"boss 1": bossSketch(footBolts[1]), "foot slot": slotSketch(), "arm": armSketch(), "dog": dogSketch(),
		"lever": leverSketch(), "lever corner 0": leverCornerSketch(0), "lever corner 1": leverCornerSketch(1),
		"disc": discSketch(),
	}
}

// footNutExempt names the corners of the foot bolts' nut pockets, which open upward in the base's nut bosses: they
// match the nut's own sharp corners.
func footNutExempt() []cornercheck.Exempt {
	var out []cornercheck.Exempt
	for _, y := range footBolts {
		out = append(out, cornercheck.Exempt{Reason: "hex nut pocket corners match the nut's sharp corners",
			Near: cornercheck.Disc(r3.Vec{X: footX, Y: y}, r3.Vec{Z: 1}, m2fastener.NutCavityRadius+.3)})
	}
	return out
}

// trapBodyNames names every body of the trap, for failure messages.
func trapBodyNames(t *Trap) map[*decad.Body]string {
	names := map[*decad.Body]string{
		t.Base: "base", t.Jaws[0]: "-Y jaw", t.Jaws[1]: "+Y jaw", t.Loop: "loop", t.Springs[0]: "-Y spring",
		t.Springs[1]: "+Y spring", t.Hubs[0]: "-Y hub", t.Hubs[1]: "+Y hub", t.JawPins[0]: "-X jaw pin",
		t.JawPins[1]: "+X jaw pin", t.LoopPin: "loop pin", t.Lever: "pan lever", t.Disc: "pan disc", t.Dog: "dog",
		t.Arm: "arm",
	}
	for i, site := range []string{"pan pivot", "dog pivot", "disc", "foot 0", "foot 1"} {
		names[t.Bolts[i]], names[t.Nuts[i]] = site+" bolt", site+" nut"
	}
	return names
}

// bearingPairs are the pairs of trap bodies that bear on each other in every pose: the jaws and spring legs on the
// frame, the lever on the base, the disc on the lever's seat, the arm's foot under the base, each bolt head on its
// pocket's floor and each bolt's shank in its own nut's bore.
func bearingPairs(trap *Trap) map[[2]*decad.Body]struct{} {
	touching := map[[2]*decad.Body]struct{}{
		{trap.Jaws[0], trap.Loop}: {}, {trap.Jaws[1], trap.Loop}: {},
		{trap.Springs[0], trap.Loop}: {}, {trap.Springs[1], trap.Loop}: {},
		{trap.Lever, trap.Base}: {}, {trap.Disc, trap.Lever}: {}, {trap.Arm, trap.Base}: {},
	}
	// Bolts: the pan pivot, the dog pivot, the disc bolt, then the two foot bolts.
	for i, part := range []*decad.Body{trap.Base, trap.Arm, trap.Disc, trap.Arm, trap.Arm} {
		touching[[2]*decad.Body{trap.Bolts[i], part}] = struct{}{}
		touching[[2]*decad.Body{trap.Bolts[i], trap.Nuts[i]}] = struct{}{}
	}
	return touching
}

// requireOnlyTouching runs Document.Verify on the trap and requires every pair that shares material or stays
// undecided to be one of touching, in either order.
func requireOnlyTouching(t *testing.T, doc *decad.Document, trap *Trap, touching map[[2]*decad.Body]struct{}) {
	t.Helper()
	allowed := func(a, b *decad.Body) bool {
		_, ab := touching[[2]*decad.Body{a, b}]
		_, ba := touching[[2]*decad.Body{b, a}]
		return ab || ba
	}
	names := trapBodyNames(trap)
	report, err := doc.Verify(t.Context())
	require.NoError(t, err)
	for _, p := range report.Interferences {
		require.True(t, allowed(p.A, p.B), "loop %g: %s and %s share material", trap.LoopAngle, names[p.A], names[p.B])
	}
	for _, d := range report.Diagnostics {
		if d.Pair != nil {
			require.True(t, allowed(d.Pair.A, d.Pair.B), "loop %g: %s and %s undecided: %s", trap.LoopAngle,
				names[d.Pair.A], names[d.Pair.B], d.Code)
		}
	}
}
