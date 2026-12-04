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

func TestBraceFitsBothBeams(t *testing.T) {
	doc := decad.New()
	b := builder{ctx: t.Context(), doc: doc}
	lap := lapParams{
		beamAOutboard: 180, beamAInboard: 690, beamBInboard: 700,
		postBelow: 105, postAbove: 100, clearance: .25,
	}
	h := hipParams{depth: 105, backingDrop: 9, outboard: 350, inboard: 540, rafterDrop: 20}
	hipFit, err := b.buildFrameWithHip(lap, h)
	require.NoError(t, err)
	posts := outerPostParams{endSetback: 60, tenonHeight: 25, firstSeat: 205, secondSeat: 435, rafterDrop: 20}
	frame, err := b.fitOuterPosts(hipFit.frameMembers, lap, posts)
	require.NoError(t, err)
	braced, err := b.fitBrace(frame, lap, 590)
	require.NoError(t, err)
	require.Len(t, doc.Bodies(), 7)
	for _, sk := range b.sketches {
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), sk))
	}
	requireClear(t, doc, []*decad.Body{
		braced.beamA, braced.beamB, braced.cornerPost, braced.outerA, braced.outerB, braced.brace, hipFit.hip,
	})

	bounds, err := braced.brace.Bounds()
	require.NoError(t, err)
	require.InDelta(t, 55, bounds.Min.Z, 1e-6)
	require.InDelta(t, 160, bounds.Max.Z, 1e-6)
	gap := lap.clearance
	shoulderHalf := (52.5 + gap) * math.Sqrt2
	receiverDepth := 30 + gap
	receiverHalf := 15 + receiverDepth/4 + gap*math.Hypot(1, .25)
	for _, joint := range []struct {
		beam     *decad.Body
		shoulder r3.Vec
		across   r3.Vec
		depth    r3.Vec
	}{
		{braced.beamA, r3.Vec{X: 45, Y: 605}, r3.Vec{Y: 1}, r3.Vec{X: -1}},
		{braced.beamB, r3.Vec{X: 605, Y: 45}, r3.Vec{X: 1}, r3.Vec{Y: -1}},
	} {
		for _, sign := range []float64{-1, 1} {
			landing := joint.shoulder.Add(joint.across.Scale(sign * 52.5 * math.Sqrt2))
			requireVertex(t, braced.brace, landing.Add(r3.Vec{Z: 55}))
			housing := joint.shoulder.Add(joint.depth.Scale(gap)).Add(joint.across.Scale(gap + sign*shoulderHalf))
			requireVertex(t, joint.beam, housing.Add(r3.Vec{Z: 55 - gap}))

			neck := joint.shoulder.Add(joint.across.Scale(sign * 15))
			tip := joint.shoulder.Add(joint.depth.Scale(30)).Add(joint.across.Scale(sign * 22.5))
			requireVertex(t, braced.brace, neck.Add(r3.Vec{Z: 107.5}))
			requireVertex(t, braced.brace, tip.Add(r3.Vec{Z: 107.5}))
			receiver := joint.shoulder.Add(joint.depth.Scale(receiverDepth)).Add(joint.across.Scale(sign * receiverHalf))
			requireVertex(t, joint.beam, receiver.Add(r3.Vec{Z: 107.5 - gap}))
		}
	}
}
