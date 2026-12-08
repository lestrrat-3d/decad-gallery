package torsionspring_test

import (
	"cmp"
	"math"
	"slices"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/decad-gallery/models/torsionspring"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func checkSpring(t *testing.T, p torsionspring.Params) float64 {
	t.Helper()
	ctx := t.Context()
	doc := decad.New()
	m, err := torsionspring.Build(ctx, doc, p)
	require.NoError(t, err)
	require.NoError(t, sketchcheck.VerifyFullyConstrained(ctx, m.Profile))
	require.True(t, m.Body.IsSolid())
	require.Len(t, m.Body.Lumps(), 1)
	require.Len(t, m.Body.Shells(), 1)

	report, err := doc.Verify(ctx)
	require.NoError(t, err)
	require.Equal(t, decad.Sound, report.Status)
	require.Len(t, report.Bodies, 1)
	require.Equal(t, decad.ValidityValid, report.Bodies[0].Validity.Outcome)
	mesh, err := m.Body.Tessellate(ctx, units.Millimeters(0.04), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
	require.True(t, mesh.BoundaryVerified())
	require.True(t, mesh.VolumeVerified())

	// Each leg shares a circular rim with the coil. The first and last rims are the cut ends.
	var rings []decad.Circle3
	for _, edge := range m.Body.Edges() {
		ring, ok := edge.Curve().(decad.Circle3)
		require.True(t, ok, "all four sweep sections must be round")
		require.InDelta(t, p.WireDiameter/2, ring.Radius.Base(), 1e-9)
		rings = append(rings, ring)
	}
	require.Len(t, rings, 4)
	slices.SortFunc(rings, func(a, b decad.Circle3) int { return cmp.Compare(a.Center.Z, b.Center.Z) })
	lower := rings[0].Center.Sub(rings[1].Center)
	upper := rings[3].Center.Sub(rings[2].Center)
	require.InDelta(t, p.LowerLegLength, lower.Len(), 1e-9)
	require.InDelta(t, p.UpperLegLength, upper.Len(), 1e-9)
	require.InDelta(t, 0.0, m.Path.Start().Sub(rings[0].Center).Len(), 1e-9)
	require.InDelta(t, 0.0, m.Path.End().Sub(rings[3].Center).Len(), 1e-9)

	turns := float64(p.BodyTurns) + (180-p.LegAngleDegrees)/360
	r := (p.OuterDiameter - p.WireDiameter) / 2
	endAngle := (180 - p.LegAngleDegrees) * math.Pi / 180
	hand := 1.0
	if p.LeftHand {
		hand = -1
	}
	startCenter := r3.Vec{X: r}
	endCenter := r3.Vec{X: r * math.Cos(endAngle), Y: hand * r * math.Sin(endAngle), Z: m.Pitch * turns}
	require.InDelta(t, 0.0, rings[1].Center.Sub(startCenter).Len(), 1e-9)
	require.InDelta(t, 0.0, rings[2].Center.Sub(endCenter).Len(), 1e-9)

	lead := m.Pitch / (2 * math.Pi)
	startTangent := r3.Vec{Y: hand * r, Z: lead}
	endTangent := r3.Vec{X: -r * math.Sin(endAngle), Y: hand * r * math.Cos(endAngle), Z: lead}
	for _, leg := range []struct {
		vector, tangent r3.Vec
		end, join       decad.Circle3
	}{{lower.Scale(-1), startTangent, rings[0], rings[1]}, {upper, endTangent, rings[3], rings[2]}} {
		direction, ok := leg.vector.Normalize()
		require.True(t, ok)
		tangent, ok := leg.tangent.Normalize()
		require.True(t, ok)
		require.InDelta(t, 0.0, direction.Sub(tangent).Len(), 1e-9)
		require.InDelta(t, 0.0, direction.Cross(leg.join.Axis).Len(), 1e-9)
		require.InDelta(t, 0.0, direction.Cross(leg.end.Axis).Len(), 1e-9)
	}
	lower.Z, upper.Z = 0, 0
	// Seen down the axis, a positive leg angle turns from the lower leg to the upper leg against the winding, and a
	// negative one with it. At 180 degrees the legs point opposite ways, so only the size of the angle is defined.
	angle := math.Atan2(lower.Cross(upper).Z, lower.Dot(upper)) * 180 / math.Pi
	if math.Abs(p.LegAngleDegrees) == 180 {
		require.InDelta(t, 180, math.Abs(angle), 1e-9)
	} else {
		require.InDelta(t, -hand*p.LegAngleDegrees, angle, 1e-9)
	}

	expectedLength := p.LowerLegLength + p.UpperLegLength + turns*math.Hypot(2*math.Pi*r, m.Pitch)
	volume, err := m.Body.Volume()
	require.NoError(t, err)
	require.InDelta(t, math.Pi*p.WireDiameter*p.WireDiameter/4*expectedLength, volume.Value.Base(), 1e-7)
	return m.Pitch
}
