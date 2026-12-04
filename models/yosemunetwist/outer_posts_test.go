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

func TestOuterPostsFitTheTwistedFrame(t *testing.T) {
	doc := decad.New()
	b := builder{ctx: t.Context(), doc: doc}
	lap := lapParams{
		beamAOutboard: 180, beamAInboard: 690, beamBInboard: 700,
		postBelow: 105, postAbove: 100, clearance: .25,
	}
	h := hipParams{depth: 105, backingDrop: 9, outboard: 350, inboard: 540, rafterDrop: 20}
	firstFit, err := b.buildFrameWithHip(lap, h)
	require.NoError(t, err)
	opts := outerPostParams{endSetback: 60, tenonHeight: 25, firstSeat: 207, secondSeat: 414, rafterDrop: 20}
	frame, err := b.fitOuterPosts(firstFit.frameMembers, lap, opts)
	require.NoError(t, err)
	require.Len(t, doc.Bodies(), 6)
	for _, sk := range b.sketches {
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), sk))
	}
	requireClear(t, doc, []*decad.Body{
		frame.beamA, frame.beamB, frame.cornerPost, frame.outerA, frame.outerB, firstFit.hip,
	})
	for _, post := range []*decad.Body{frame.cornerPost, frame.outerA, frame.outerB} {
		bounds, err := post.Bounds()
		require.NoError(t, err)
		require.InDelta(t, -105.25, bounds.Min.Z, 1e-7)
	}
	for _, joint := range []struct {
		beam, post *decad.Body
		center     r3.Vec
	}{
		{frame.beamA, frame.outerA, r3.Vec{Y: 630}},
		{frame.beamB, frame.outerB, r3.Vec{X: 640}},
	} {
		requirePoint(t, joint.post, joint.center.Add(r3.Vec{Z: 24.70}), decad.PointInside)
		requirePoint(t, joint.post, joint.center.Add(r3.Vec{Z: 24.80}), decad.PointOutside)
		requirePoint(t, joint.beam, joint.center.Add(r3.Vec{Z: 24.95}), decad.PointOutside)
		requirePoint(t, joint.beam, joint.center.Add(r3.Vec{Z: 25.05}), decad.PointInside)
	}
	for _, seat := range []struct {
		beam   *decad.Body
		center r3.Vec
		across r3.Vec
	}{
		{frame.beamA, r3.Vec{X: -55, Y: 207}, r3.Vec{Y: 1}},
		{frame.beamA, r3.Vec{X: -55, Y: 414}, r3.Vec{Y: 1}},
		{frame.beamB, r3.Vec{X: 207, Y: -55}, r3.Vec{X: 1}},
		{frame.beamB, r3.Vec{X: 414, Y: -55}, r3.Vec{X: 1}},
	} {
		floor := seat.center.Add(r3.Vec{Z: 142.5 - lap.clearance*math.Sqrt(5)/2})
		requirePoint(t, seat.beam, floor.Sub(r3.Vec{Z: .05}), decad.PointInside)
		requirePoint(t, seat.beam, floor.Add(r3.Vec{Z: .05}), decad.PointOutside)
		cheek := seat.center.Add(r3.Vec{Z: 150}).Add(seat.across.Scale(22.5 + lap.clearance))
		requirePoint(t, seat.beam, cheek.Sub(seat.across.Scale(.05)), decad.PointOutside)
		requirePoint(t, seat.beam, cheek.Add(seat.across.Scale(.05)), decad.PointInside)
	}
	for _, end := range []struct {
		beam  *decad.Body
		along r3.Vec
	}{
		{frame.beamA, r3.Vec{Y: 1}},
		{frame.beamB, r3.Vec{X: 1}},
	} {
		stop := end.along.Scale(-180 + 18 + lap.clearance).Add(r3.Vec{Z: 110})
		requirePoint(t, end.beam, stop.Sub(end.along.Scale(.05)), decad.PointOutside)
		requirePoint(t, end.beam, stop.Add(end.along.Scale(.05)), decad.PointInside)
		across := r3.Vec{X: end.along.Y, Y: end.along.X}
		cheek := stop.Sub(end.along).Add(across.Scale(22.5 + lap.clearance))
		requirePoint(t, end.beam, cheek.Sub(across.Scale(.05)), decad.PointOutside)
		requirePoint(t, end.beam, cheek.Add(across.Scale(.05)), decad.PointInside)
	}
}
