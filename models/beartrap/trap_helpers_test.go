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
