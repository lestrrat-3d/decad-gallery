package beartrap

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// regularFit is the Regular class minimum from docs/model-pipeline.md "Part clearances".
const regularFit = .35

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
