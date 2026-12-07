package beartrap

// CI: isolated-tests

import (
	"slices"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestSpringFixturePoses(t *testing.T) {
	for _, set := range []bool{false, true} {
		doc := decad.New()
		f := BuildFixture(t.Context(), doc, set)
		require.NoError(t, doc.VerifyContainers().Err())
		for name, bodies := range map[string][]*decad.Body{"Springs": {f.Spring}, "Spring Anchors": {f.Anchor},
			"Bolts": {f.Bolt}, "Nuts": {f.Nut}, "Jaws": f.Jaws[:], "Bases": {f.Base}} {
			for _, body := range bodies {
				container, err := doc.ContainerOf(body)
				require.NoError(t, err)
				require.Equal(t, name, container.Name())
			}
		}
		for _, body := range []*decad.Body{f.Spring, f.Anchor, f.Jaws[1]} {
			_, err := body.Tessellate(t.Context(), units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
			require.NoError(t, err)
		}

		// Verify reports no interferences. The listed pairs are the ones it leaves undecided: the spring's sweep has no
		// supported payload, the anchor sits clamped on the jaw and under the bolt head, the nut is on the bolt, and in
		// the closed pose the moving jaw rests near the stop. It reports no other pair.
		report, err := doc.Verify(t.Context())
		require.NoError(t, err)
		require.Empty(t, report.Interferences)
		names := fixtureNames(f)
		var open []string
		for _, d := range report.Diagnostics {
			if d.Pair == nil {
				continue
			}
			pair := []string{names[d.Pair.A], names[d.Pair.B]}
			slices.Sort(pair)
			open = append(open, pair[0]+" & "+pair[1])
		}
		want := []string{"anchor & bolt", "anchor & moving jaw", "anchor & spring", "base & spring", "bolt & nut",
			"collar 3 & spring", "pin 1 & spring"}
		if !set {
			want = append(want, "base & moving jaw")
		}
		slices.Sort(open)
		slices.Sort(want)
		require.Equal(t, want, open, "set %v", set)

		id := r3.Identity()
		for _, pair := range []struct {
			a, b    *decad.Body
			minimum float64
		}{
			{f.Spring, f.Anchor, regularFit}, {f.Spring, f.Base, regularFit}, {f.Spring, f.Jaws[1], regularFit},
			{f.Spring, f.Jaws[0], regularFit}, {f.Anchor, f.Base, regularFit}, {f.Anchor, f.Jaws[0], regularFit},
			{f.Bolt, f.Jaws[1], .25}, {f.Nut, f.Jaws[1], .1},
		} {
			requireGap(t, doc, pair.a, pair.b, id, id, pair.minimum, names[pair.a]+" & "+names[pair.b])
		}
		// The anchor bar is clamped flat on the ring's upper face.
		seam, err := doc.ContactPair(t.Context(), f.Anchor, f.Jaws[1], id, id, springContactRequest())
		require.NoError(t, err)
		require.Equal(t, decad.ContactBand, seam.Relation)
		require.LessOrEqual(t, seam.Gap.Bound.Base(), .1)
		// Decad has no gap proof yet between the spring and the outer collar it wraps, or the pin inside it.
		for _, other := range []*decad.Body{f.Collars[3], f.Pins[1]} {
			r, err := doc.ContactPair(t.Context(), f.Spring, other, id, id, springContactRequest())
			require.NoError(t, err)
			require.Equal(t, decad.ContactUndecided, r.Relation, names[other])
			require.Equal(t, decad.ContactNoGapProof, r.Reason, names[other])
		}
	}
}

func TestSpringAnchorParts(t *testing.T) {
	doc := decad.New()
	f := BuildFixture(t.Context(), doc, false)
	moving := movingJawPose(closedAngle)
	findings, err := cornercheck.Check(t.Context(), f.Anchor, moving.ApplyDir(r3.Vec{X: 1}), nil)
	require.NoError(t, err)
	require.Empty(t, findings, cornercheck.Report(findings, 8))

	// The jaw prints on its upper face. Its section keeps the four groove turns and the six sharp nut pocket corners.
	fixed := mustPair(mustPair(r3.Translation(r3.Vec{X: -4.25})).Then(upright()))
	up := fixed.ApplyDir(r3.Vec{Z: 1})
	site := anchorBolt()
	exempt := []cornercheck.Exempt{{Reason: "nut pocket corners match the nut",
		Near: cornercheck.Disc(fixed.Apply(site.Head), up, 2.6)}}
	for _, x := range []float64{-67, -61, 61, 67} {
		exempt = append(exempt, cornercheck.Exempt{Reason: "ring groove turn",
			Near: cornercheck.Disc(fixed.Apply(r3.Vec{X: x}), up, .1)})
	}
	findings, err = cornercheck.Check(t.Context(), f.Jaws[0], up, exempt)
	require.NoError(t, err)
	require.Empty(t, findings, cornercheck.Report(findings, 8))

	// In the jaw's own frame the head ends flush with the bar, the tip stays above the ring's lower face and the nut
	// lies inside its pocket.
	back := mustPair(moving.Inverse())
	for _, part := range []struct {
		body     *decad.Body
		min, max float64
	}{{f.Bolt, 6, 18}, {f.Nut, 5.2, 6.8}, {f.Anchor, -3, 18}} {
		local := mustPair(decad.Transform(part.body, back).Do(t.Context()))
		bounds, err := local.Bounds()
		require.NoError(t, err)
		require.InDelta(t, part.min, bounds.Min.Z, 1e-6)
		require.InDelta(t, part.max, bounds.Max.Z, 1e-6)
	}
}

func TestSpringMotion(t *testing.T) {
	doc := decad.New()
	f := BuildFixture(t.Context(), doc, false)
	id := r3.Identity()
	// The spring bends, so its legs are checked against a spring built at each sampled jaw angle.
	for angle := closedAngle; angle >= setAngle; angle -= 2 {
		spring, _, _ := buildSpring(t.Context(), doc, angle)
		turn := turnedAbout(t, angle-closedAngle)
		requireGap(t, doc, f.Anchor, spring, turn, id, regularFit, "anchor & spring")
		requireGap(t, doc, f.Jaws[1], spring, turn, id, regularFit, "moving jaw & spring")
		requireGap(t, doc, f.Base, spring, id, id, regularFit, "base & spring")
		require.NoError(t, decad.Remove(spring).Do(t.Context()))
	}

	// The anchor, bolt and nut turn rigidly with the jaw. Decad reports no collisions and no interferences at the
	// sampled poses, and leaves every interval between them undecided.
	require.NoError(t, decad.Remove(f.Spring).Do(t.Context()))
	require.NoError(t, decad.Remove(f.Jaws[1]).Do(t.Context()))
	motion := decad.Revolute{Center: r3.Vec{Z: 32}, Axis: r3.Vec{X: 1}, From: units.Degrees(0),
		To: units.Degrees(setAngle - closedAngle)}
	report, err := doc.VerifyMotion(t.Context(), []*decad.Body{f.Anchor, f.Bolt, f.Nut}, motion,
		decad.WithResolution(units.Degrees(.25)))
	require.NoError(t, err)
	require.Empty(t, report.Collisions)
	require.Len(t, report.Poses, 65)
	for _, pose := range report.Poses {
		require.Empty(t, pose.Interferences, "at %v", pose.At)
	}
	for _, interval := range report.Intervals {
		require.Equal(t, decad.IntervalUndecided, interval.Outcome, "from %v", interval.From)
	}
}
