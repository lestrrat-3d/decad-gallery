package beartrap

import (
	"fmt"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// regularFit is the Regular class minimum from docs/model-pipeline.md "Part clearances".
const regularFit = .35

func springContactRequest() decad.ContactRequest {
	return decad.ContactRequest{PointResolution: units.Millimeters(.05), NormalResolution: units.Radians(.01),
		HeldChord: units.Millimeters(.05)}
}

// fixtureNames names every fixture body for failure messages and pair sets.
func fixtureNames(f *Fixture) map[*decad.Body]string {
	names := map[*decad.Body]string{f.Base: "base", f.Jaws[0]: "fixed jaw", f.Jaws[1]: "moving jaw", f.Spring: "spring",
		f.Anchor: "anchor", f.Bolt: "bolt", f.Nut: "nut"}
	for i, pin := range f.Pins {
		names[pin] = fmt.Sprintf("pin %d", i)
	}
	for i, collar := range f.Collars {
		names[collar] = fmt.Sprintf("collar %d", i)
	}
	return names
}

// requireGap requires a proven separation whose lower bound is at least minimum.
func requireGap(t *testing.T, doc *decad.Document, a, b *decad.Body, poseA, poseB r3.Transform, minimum float64,
	name string) float64 {
	t.Helper()
	r, err := doc.ContactPair(t.Context(), a, b, poseA, poseB, springContactRequest())
	require.NoError(t, err, name)
	require.Equal(t, decad.ContactSeparated, r.Relation, "%s: reason %v", name, r.Reason)
	require.NotNil(t, r.Gap, name)
	lower := r.Gap.Value.Base() - r.Gap.Bound.Base()
	require.GreaterOrEqual(t, lower, minimum, "%s: gap %g ± %g", name, r.Gap.Value.Base(), r.Gap.Bound.Base())
	return lower
}

// turnedAbout returns the turn by angle degrees about the pivot axis.
func turnedAbout(t *testing.T, angle float64) r3.Transform {
	t.Helper()
	xf, err := r3.RotationAround(r3.Vec{Z: 32}, r3.Vec{X: 1}, units.Degrees(angle))
	require.NoError(t, err)
	return xf
}
