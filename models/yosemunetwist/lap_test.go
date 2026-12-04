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

func TestCrossedBeamsAndPost(t *testing.T) {
	doc := decad.New()
	b := builder{ctx: t.Context(), doc: doc}
	p := lapParams{beamAOutboard: 180, beamAInboard: 360, beamBInboard: 390, postBelow: 160, postAbove: 100, clearance: .25}
	frame, err := b.buildFrame(p)
	require.NoError(t, err)
	for _, sk := range b.sketches {
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), sk))
	}
	require.Equal(t, 3, len(doc.Bodies()))
	requireClear(t, doc, []*decad.Body{frame.beamA, frame.beamB, frame.cornerPost})
}

func TestLapRemovesTheSameVolumeFromBothBeams(t *testing.T) {
	b := builder{ctx: t.Context(), doc: decad.New()}
	p := lapParams{beamAOutboard: 180, beamAInboard: 360, beamBInboard: 390, postBelow: 160, postAbove: 100, clearance: .25}
	a, c, err := b.crossedBeams(p)
	require.NoError(t, err)
	va, err := a.Volume()
	require.NoError(t, err)
	vc, err := c.Volume()
	require.NoError(t, err)
	lossA := (p.beamAOutboard+p.beamAInboard)*120*160 - va.Value.Base()
	lossB := (180+p.beamBInboard)*120*160 - vc.Value.Base()
	require.InDelta(t, lossA, lossB, va.Bound.Base()+vc.Bound.Base()+1e-6)
	require.Greater(t, lossA, 120.0*120*80)
}

func TestLapAndWidePostShouldersKeepQuarterPitchInBothAxes(t *testing.T) {
	b := builder{ctx: t.Context(), doc: decad.New()}
	p := lapParams{beamAOutboard: 180, beamAInboard: 360, beamBInboard: 390, postBelow: 160, postAbove: 100, clearance: .25}
	frame, err := b.buildFrame(p)
	require.NoError(t, err)

	dz := p.clearance / (2 * math.Sqrt(8.0/9))
	for _, signX := range []float64{-1, 1} {
		for _, signY := range []float64{-1, 1} {
			a := r3.Vec{X: 60 * signX, Y: (60 + p.clearance) * signY}
			a.Z = 80 + (a.X+a.Y)/4 - dz
			requireVertex(t, frame.beamA, a)

			upper := r3.Vec{X: (60 + p.clearance) * signX, Y: 60 * signY}
			upper.Z = 80 + (upper.X+upper.Y)/4 + dz
			requireVertex(t, frame.beamB, upper)

			post := r3.Vec{X: 15 * signX, Y: 40 * signY}
			post.Z = 80 + (post.X+post.Y)/4 - dz
			requireVertex(t, frame.cornerPost, post)
		}
	}
}
