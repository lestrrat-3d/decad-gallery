package beartrap

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func contactRequest() decad.ContactRequest {
	return decad.ContactRequest{PointResolution: units.Millimeters(.05), NormalResolution: units.Radians(.01),
		HeldChord: units.Millimeters(.05)}
}

// roundRequest measures a fit between round faces: a 0.05 mm press gap, or a running gap read to within 0.05 mm,
// needs a held chord well under 0.05 mm.
func roundRequest() decad.ContactRequest {
	return decad.ContactRequest{PointResolution: units.Millimeters(.005), NormalResolution: units.Radians(.01),
		HeldChord: units.Millimeters(.005)}
}

// requireGap requires a proven separation whose lower bound is at least minimum.
func requireGap(t *testing.T, doc *decad.Document, a, b *decad.Body, poseA, poseB r3.Transform, minimum float64,
	name string) float64 {
	t.Helper()
	return requireGapWith(t, doc, a, b, poseA, poseB, minimum, contactRequest(), name)
}

// requireGapWith is requireGap measured with req.
func requireGapWith(t *testing.T, doc *decad.Document, a, b *decad.Body, poseA, poseB r3.Transform, minimum float64,
	req decad.ContactRequest, name string) float64 {
	t.Helper()
	r, err := doc.ContactPair(t.Context(), a, b, poseA, poseB, req)
	require.NoError(t, err, name)
	require.Equal(t, decad.ContactSeparated, r.Relation, "%s: reason %v", name, r.Reason)
	require.NotNil(t, r.Gap, name)
	lower := r.Gap.Value.Base() - r.Gap.Bound.Base()
	require.GreaterOrEqual(t, lower, minimum, "%s: gap %g ± %g", name, r.Gap.Value.Base(), r.Gap.Bound.Base())
	return lower
}

// requirePress requires a press fit: a and b, as placed, apart by pressGap, to within the measurement's bound.
func requirePress(t *testing.T, doc *decad.Document, a, b *decad.Body, name string) {
	t.Helper()
	r, err := doc.ContactPair(t.Context(), a, b, r3.Identity(), r3.Identity(), roundRequest())
	require.NoError(t, err, name)
	require.Equal(t, decad.ContactSeparated, r.Relation, "%s: reason %v", name, r.Reason)
	require.NotNil(t, r.Gap, name)
	gap, bound := r.Gap.Value.Base(), r.Gap.Bound.Base()
	require.InDelta(t, pressGap, gap, bound+1e-3, "%s: gap %g ± %g", name, gap, bound)
}

// requireBearing requires a and b not to overlap and to lie within 0.2 mm of each other: a leg bearing on a face.
func requireBearing(t *testing.T, doc *decad.Document, a, b *decad.Body, name string) {
	t.Helper()
	r, err := doc.ContactPair(t.Context(), a, b, r3.Identity(), r3.Identity(), contactRequest())
	require.NoError(t, err, name)
	require.NotEqual(t, decad.ContactOverlapping, r.Relation, name)
	require.NotNil(t, r.Gap, name)
	require.Less(t, r.Gap.Value.Base()+r.Gap.Bound.Base(), .2, "%s: gap %g", name, r.Gap.Value.Base())
}

// Solid PLA, the heaviest a printed part can be, and gravity, for the closing load.
const (
	plaDensity = 1.24e-3 // g per mm^3
	gravity    = 9.81e-3 // N per g
)

// weights holds the masses and centres of the jaw and the loop as built.
type weights struct {
	jaw, loop     float64 // g
	jawAt, loopAt r3.Vec  // centres in the bodies' own frames
}

func measureWeights(t *testing.T) weights {
	t.Helper()
	doc := NewDocument()
	jaw, loop := BuildJaw(t.Context(), doc), BuildLoop(t.Context(), doc)
	mass := func(b *decad.Body) (float64, r3.Vec) {
		v, err := b.Volume()
		require.NoError(t, err)
		c, err := b.Centroid()
		require.NoError(t, err)
		return v.Value.Base() * plaDensity, c.Value
	}
	var w weights
	w.jaw, w.jawAt = mass(jaw)
	w.loop, w.loopAt = mass(loop)
	return w
}

// closingLoad is the torque about the loop pin, in Nmm, that lifting both jaws and the loop takes with the loop at th:
// each jaw's weight about its pivot times its lift per degree of loop, plus the loop's weight. Friction is left out.
func (w weights) closingLoad(th float64) float64 {
	const h = .25
	load := 0.0
	for side := range 2 {
		rate := (JawLift(side, th+h) - JawLift(side, th-h)) / (2 * h)
		c := JawPose(side, JawLift(side, th)).Apply(w.jawAt)
		load += w.jaw * gravity * math.Abs(c.Y) * rate
	}
	c := LoopPose(th).Apply(w.loopAt)
	return load + w.loop*gravity*math.Abs(LoopHinge.X-c.X)
}
