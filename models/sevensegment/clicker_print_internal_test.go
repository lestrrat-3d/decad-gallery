package sevensegment

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// TestClickerButtonOverhang reads the button head down, the way it prints, and requires every surface off the bed to
// lean 45 degrees or less from vertical where it faces down. The bed is the plane of the head's outer face, and the
// three key flanges must lie on it too.
func TestClickerButtonOverhang(t *testing.T) {
	t.Parallel()
	body, err := newTestRun(t).button()
	require.NoError(t, err)
	require.NoError(t, heldcheck.Run(t.Context(), body))
	mesh, err := body.Tessellate(t.Context(), units.Millimeters(0.1), decad.WithVerification(decad.VerifyBoundary))
	require.NoError(t, err)
	const bed = buttonUndersideY - buttonHeadThick // the teeth point toward +Y, away from the bed
	limit := math.Sin(45.5 * math.Pi / 180)        // half a degree for the chords of a curved face
	slack := mesh.Bound().Base() + 1e-6
	vs := mesh.Vertices()
	reach, steep := 0.0, 0.0
	for _, tri := range mesh.Triangles() {
		a, b, c := vs[tri[0]], vs[tri[1]], vs[tri[2]]
		cross := b.Sub(a).Cross(c.Sub(a))
		n, ok := cross.Normalize()
		if !ok || -n.Y <= limit {
			continue
		}
		if math.Max(a.Y, math.Max(b.Y, c.Y))-bed > slack {
			steep += cross.Len() / 2
			continue
		}
		for _, v := range []r3.Vec{a, b, c} {
			reach = math.Max(reach, math.Hypot(v.X, v.Z-ShaftZ))
		}
	}
	require.InDelta(t, 0, steep, 0.01, "area in mm2 of downward faces off the bed that need support")
	require.InDelta(t, math.Hypot(buttonKeyOuter, buttonKeyWidth/2), reach, 0.01, "the flanges reach the bed out to the lugs")
}
