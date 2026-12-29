package clamparm_test

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/m5fastener"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// TestClampArmFastenersContactVerdict checks the decision for a pair that decad answers with 0 +/- a bound: the adapter
// nut on its pocket floor passes, the same nut sunk 0.01 mm into the floor fails, and a pair that no section plane
// cuts, two nuts far apart, fails as undecided.
func TestClampArmFastenersContactVerdict(t *testing.T) {
	c := asmCases(t)[0]
	_, m := asmBuild(t, c)
	frame := m.Dimensions.AdapterNutFrame
	axis := asmWorldNutFrames(t, c, m.Dimensions)[5]
	touching := decad.Measurement{Value: units.CubicMillimeters(0), Bound: units.CubicMillimeters(1)}
	require.Empty(t, asmContactVerdict(t, "adapter nut", "adapter", m.Nuts[5].Body, m.Adapter.Body, axis, touching))

	sunk, err := r3.NewFrame(frame.Origin().Sub(frame.N().Scale(0.01)), frame.U(), frame.V())
	require.NoError(t, err)
	nut, err := m5fastener.PlaceNut(t.Context(), decad.New(), sunk)
	require.NoError(t, err)
	require.NotEmpty(t, asmContactVerdict(t, "sunk nut", "adapter", nut.Body, m.Adapter.Body, axis, touching))

	away, err := r3.NewFrame(frame.Origin().Add(r3.NewVec(1000, 500, 1000)), frame.U(), frame.V())
	require.NoError(t, err)
	other, err := m5fastener.PlaceNut(t.Context(), decad.New(), away)
	require.NoError(t, err)
	require.Contains(t, asmContactVerdict(t, "adapter nut", "far nut", m.Nuts[5].Body, other.Body, axis, touching),
		"undecided")
}
