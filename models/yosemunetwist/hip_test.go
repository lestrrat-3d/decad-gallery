package yosemunetwist

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestHipFitsThroughCornerPost(t *testing.T) {
	doc := decad.New()
	b := builder{ctx: t.Context(), doc: doc}
	lap := lapParams{
		beamAOutboard: 180, beamAInboard: 360, beamBInboard: 390,
		postBelow: 160, postAbove: 100, clearance: .25,
	}
	h := hipParams{depth: 105, backingDrop: 9, outboard: 350, inboard: 540, rafterDrop: 20}
	built, err := b.buildFrameWithHip(lap, h)
	require.NoError(t, err)
	require.Len(t, doc.Bodies(), 4)
	for _, sk := range b.sketches {
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), sk))
	}
	requireClear(t, doc, []*decad.Body{built.beamA, built.beamB, built.cornerPost, built.hip})
	report, err := doc.Verify(t.Context())
	require.NoError(t, err)
	for i, body := range report.Bodies {
		require.Equal(t, decad.ValidityValid, body.Validity.Outcome, "body %d: %+v", i, body.Validity.Diagnostics)
	}

	for _, point := range []r3.Vec{{X: 15.25, Z: 175}, {Y: 15.25, Z: 175}} {
		towardWall := r3.Vec{X: point.X / 15.25, Y: point.Y / 15.25}.Scale(.05)
		requirePoint(t, built.hip, point.Sub(towardWall), decad.PointOutside)
		requirePoint(t, built.hip, point.Add(towardWall), decad.PointInside)
	}
	requirePoint(t, built.hip, r3.Vec{X: 59, Y: 62, Z: 159}, decad.PointOutside)
	requirePoint(t, built.hip, r3.Vec{X: 62, Y: 59, Z: 159}, decad.PointOutside)
	requirePoint(t, built.hip, r3.Vec{X: 62, Y: 62, Z: 159}, decad.PointInside)

	upZ := 2 * math.Sqrt2 / 3
	center := -60 + 2*h.rafterDrop + 45/math.Sqrt2
	bearingDepth := h.depth - h.backingDrop - 55*math.Sqrt(10)/3
	keepBelow := lap.clearance * math.Sqrt(10) / 3
	crownCorners := make(map[[2]float64]struct{})
	for _, vertex := range built.cornerPost.Vertices() {
		point := vertex.Position().Value
		if point.Z <= 160 {
			continue
		}
		require.LessOrEqual(t, math.Abs(point.X), 15+1e-6)
		require.LessOrEqual(t, math.Abs(point.Y), 15+1e-6)
		seatHeight := 160 + (point.X+point.Y-2*center)/4
		transverse := math.Abs(point.X-point.Y) / math.Sqrt2
		crownDepth := h.depth - transverse/3
		z := seatHeight + (lap.clearance/upZ-bearingDepth+crownDepth-keepBelow)/upZ
		require.InDelta(t, z, point.Z, 1e-6, "crown vertex %v", point)
		if math.Abs(point.X) >= 15-1e-6 && math.Abs(point.Y) >= 15-1e-6 {
			corner := [2]float64{math.Copysign(1, point.X), math.Copysign(1, point.Y)}
			crownCorners[corner] = struct{}{}
		}
	}
	require.Len(t, crownCorners, 4)
}
