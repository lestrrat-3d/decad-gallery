package yosemunecross

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestEavesCrossing(t *testing.T) {
	doc := decad.New()
	b := builder{ctx: t.Context(), doc: doc}
	p := eavesParams{beamAInboard: 290, beamBInboard: 270, tongueHeight: 78, postMortiseDepth: 40, clearance: .25}
	model, err := b.buildEaves(p)
	require.NoError(t, err)
	for _, sk := range b.sketches {
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), sk))
	}
	requireClear(t, doc, []*decad.Body{model.beamA, model.beamB, model.nose}, p.clearance)

	requireLocation(t, model.beamA, r3.Vec{Z: p.postMortiseDepth - .05}, decad.PointOutside)
	requireLocation(t, model.beamA, r3.Vec{Z: p.postMortiseDepth + .05}, decad.PointInside)
	requireLocation(t, model.beamA, r3.Vec{X: 39.95, Z: 20}, decad.PointOutside)
	requireLocation(t, model.beamA, r3.Vec{X: 40.05, Z: 20}, decad.PointInside)
	requireLocation(t, model.beamA, r3.Vec{Y: 14.95, Z: 20}, decad.PointOutside)
	requireLocation(t, model.beamA, r3.Vec{Y: 15.05, Z: 20}, decad.PointInside)

	for i, tongue := range []*decad.Body{model.beamB, model.nose} {
		var matching int
		shoulder := 45 + p.clearance
		sign := 1 - 2*float64(i)
		atCenter := r3.Vec{Y: sign * (shoulder - 15), Z: 160 - p.tongueHeight}
		requireLocation(t, tongue, atCenter.Sub(r3.Vec{Z: .05}), decad.PointOutside)
		requireLocation(t, tongue, atCenter.Add(r3.Vec{Z: .05}), decad.PointInside)
		socketFloor := atCenter.Sub(r3.Vec{Z: p.clearance})
		requireLocation(t, model.beamA, socketFloor.Sub(r3.Vec{Z: .05}), decad.PointInside)
		requireLocation(t, model.beamA, socketFloor.Add(r3.Vec{Z: .05}), decad.PointOutside)
		nearNeck := r3.Vec{Y: sign * (shoulder - 1), Z: 115}
		requireLocation(t, tongue, nearNeck.Add(r3.Vec{X: 15.20}), decad.PointInside)
		requireLocation(t, tongue, nearNeck.Add(r3.Vec{X: 15.30}), decad.PointOutside)
		tip := r3.Vec{Y: sign * (shoulder - 30), Z: 115}
		requireLocation(t, tongue, tip.Add(r3.Vec{Y: sign * .05}), decad.PointInside)
		requireLocation(t, tongue, tip.Sub(r3.Vec{Y: sign * .05}), decad.PointOutside)
		for _, edge := range tongue.Edges() {
			start, end := edge.Start().Position().Value, edge.End().Position().Value
			if math.Abs(math.Abs(start.Y)-(shoulder-30)) < 1e-7 && math.Abs(start.Y-end.Y) < 1e-7 &&
				math.Abs(start.Z-end.Z) < 1e-7 {
				require.InDelta(t, 45, math.Abs(end.X-start.X), 1e-7)
				matching++
			}
		}
		require.Equal(t, 2, matching, "tongue %d has two 45 mm edges at its tip", i)
	}
}
