package handcranksiren_test

import (
	"math"
	"strings"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/decad-gallery/models/handcranksiren"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func isGearbox(name string) bool {
	return strings.HasPrefix(name, "gearbox-") && !strings.Contains(name, "bolt") && !strings.Contains(name, "nut")
}

// requireOrientation checks the held pose of instructions.md: the horn points forward (-X) and is the frontmost part, the
// horn's axis runs through (throatY, 84), the crank is on the right (+Y), the table is Z = 0 and only the gearbox pieces
// reach it, and the pin lies on the arm.
func requireOrientation(t *testing.T, p handcranksiren.Params, parts map[string]handcranksiren.Part) {
	box := map[string]decad.Box{}
	for name, part := range parts {
		box[name] = bounds(t, part)
	}
	minX, maxY := math.Inf(1), math.Inf(-1)
	minXName, maxYName := "", ""
	minZ, minZBound := math.Inf(1), 0.0
	for name, b := range box {
		if b.Min.X < minX {
			minX, minXName = b.Min.X, name
		}
		if b.Max.Y > maxY {
			maxY, maxYName = b.Max.Y, name
		}
		if b.Min.Z < minZ {
			minZ, minZBound = b.Min.Z, b.Bound.Base()
		}
	}
	require.Equal(t, "horn", minXName, "the horn is the frontmost part")
	hornBox := box["horn"]
	require.InDelta(t, -65.90, (hornBox.Min.Y+hornBox.Max.Y)/2, 1e-3+hornBox.Bound.Base(), "the horn's axis is at throatY")
	require.InDelta(t, 84, (hornBox.Min.Z+hornBox.Max.Z)/2, 1e-3+hornBox.Bound.Base(), "the horn's axis is at Z 84")
	require.True(t, strings.HasPrefix(maxYName, "crank-"), "%s is the rightmost part", maxYName)
	require.Less(t, box["grip"].Max.Y, box["gearbox-front"].Min.Y, "the grip is left of the gearbox")
	require.InDelta(t, 0, minZ, 1e-6+minZBound, "the table is Z = 0")
	for name, b := range box {
		if b.Min.Z < 1e-3+b.Bound.Base() {
			require.True(t, isGearbox(name), "%s reaches the table", name)
		}
	}
	state, err := handcranksiren.Motion(p)
	require.NoError(t, err)
	pin := box["crank-pin"]
	centre := r3.Vec{X: (pin.Min.X + pin.Max.X) / 2, Z: (pin.Min.Z + pin.Max.Z) / 2}
	want := state.Crank.Add(state.ArmDirection.Scale(55))
	require.Less(t, math.Hypot(centre.X-want.X, centre.Z-want.Z), 0.5, "the pin lies on the arm")
}

// requireNoOverlap runs the document's pairwise check on every pair but the exempt ones, which Verify skips: a bolt
// in its head host is proved in the fasteners subtest, and a bolt in its own nut and the two meshing pairs share
// space by design (the mesh subtest proves the meshing pairs). Verify must name exactly the exempt pairs as
// skipped, and every other pair must be free of interference.
func requireNoOverlap(t *testing.T, doc *decad.Document, p handcranksiren.Params, parts map[string]handcranksiren.Part) {
	names := map[*decad.Body]string{}
	for name, part := range parts {
		names[part.Body] = name
	}
	exempt := map[[2]string]struct{}{}
	var skips []decad.VerifyOption
	add := func(a, b string) {
		if _, ok := exempt[[2]string{a, b}]; ok {
			return
		}
		exempt[[2]string{a, b}], exempt[[2]string{b, a}] = struct{}{}, struct{}{}
		skips = append(skips, decad.WithSkippedPair(parts[a].Body, parts[b].Body))
	}
	add("crank-gear", "intermediate-pinion")
	add("intermediate-gear", "rotor-pinion")
	fasteners, err := handcranksiren.Fasteners(p)
	require.NoError(t, err)
	for _, f := range fasteners {
		add(f.Bolt, f.HeadHost)
		add(f.Bolt, f.Nut)
	}
	report, err := doc.Verify(t.Context(), skips...)
	require.NoError(t, err)
	require.Len(t, report.SkippedPairs, len(skips), "Verify skips every exempt pair once")
	for _, pair := range report.SkippedPairs {
		_, ok := exempt[[2]string{names[pair.A], names[pair.B]}]
		require.True(t, ok, "%s and %s are skipped but not exempt", names[pair.A], names[pair.B])
	}
	for _, pair := range report.Interferences {
		require.Failf(t, "interference", "%s and %s share material", names[pair.A], names[pair.B])
	}
	for _, d := range report.Diagnostics {
		if d.Pair == nil {
			continue
		}
		// A shaft equals its bearing's bore, so the two touch and Decad cannot decide the pair. The T4 rows of the
		// clearances subtest prove their sections meet with no gap, and the pair is still checked for interference.
		touching := bearingShaft(names[d.Pair.A], names[d.Pair.B])
		require.True(t, touching && d.Code == decad.DiagUnsupportedPairContact,
			"%s and %s are undecided: %s", names[d.Pair.A], names[d.Pair.B], d.Code)
	}
}

// bearingShaft reports whether the two part names are a shaft and a bearing, in either order.
func bearingShaft(a, b string) bool {
	isShaft := func(n string) bool { return strings.HasSuffix(n, "-shaft") }
	isBearing := func(n string) bool { return strings.HasPrefix(n, "bearing-") }
	return isShaft(a) && isBearing(b) || isShaft(b) && isBearing(a)
}

// requireTessellates builds a verified mesh of the parts whose boundary or volume Decad can check.
func requireTessellates(t *testing.T, parts map[string]handcranksiren.Part) {
	for _, name := range []string{"gearbox-front", "gearbox-frame", "gearbox-rear", "drum", "rotor", "stator", "horn",
		"collector", "grip", "crank-arm", "crank-handle", "crank-gear", "collector-nut-1"} {
		require.NoError(t, heldcheck.Run(t.Context(), parts[name].Body))
		mesh, err := parts[name].Body.Tessellate(t.Context(), units.Millimeters(0.1), decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err, name)
		require.True(t, mesh.BoundaryVerified(), name)
		require.True(t, mesh.VolumeVerified(), name)
	}
}
