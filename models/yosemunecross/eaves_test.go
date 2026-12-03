package yosemunecross

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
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
	requireClear(t, doc, []*decad.Body{model.beamA, model.beamB, model.nose})

	for i, tongue := range []*decad.Body{model.beamB, model.nose} {
		var matching int
		shoulder := 45 + p.clearance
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
