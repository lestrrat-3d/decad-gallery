package bevelgear_test

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/decad-gallery/models/bevelgear"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// A spiral cutter radius other than the mean cone distance changes the tooth curve, not the blank. The lone
// member builds but its mesh cannot be verified at 0.1 mm, while the pair below verifies.
func TestSpiralCutterRadiusBuildsMember(t *testing.T) {
	t.Parallel()
	spiral := func() bevelgear.Params {
		p := spiralDefaults()
		p.EnableBore = false
		return p
	}
	var base memberResult
	t.Run("default", func(t *testing.T) {
		base = buildSpiralMemberFor(t, spiral())
	})
	t.Run("cutter_30", func(t *testing.T) {
		p := spiral()
		p.CutterRadius = 30
		got := buildSpiralMemberChecked(t, p, false)
		require.InDelta(t, base.xmax, got.xmax, 1e-6)
		require.InDelta(t, base.xmin, got.xmin, 0.01, "the toe edge shifts by the trace, not by a cone")
		require.NotEqual(t, base.volume, got.volume, "a different cutter circle moves the flanks")
	})
}

// The pair mirrors the identical pinion for the driving gear, so one cutter radius serves both members.
func TestSpiralPairCutterRadius(t *testing.T) {
	t.Parallel()
	p := spiralDefaults()
	p.EnableBore = false
	p.CutterRadius = 30
	doc := chainDocument()
	pair, err := bevelgear.BuildPair(t.Context(), doc, p)
	require.NoError(t, err)
	require.Len(t, doc.Bodies(), 2)
	require.Equal(t, "Pair/Driving Gear", containerPath(t, doc, pair.Driving))
	require.Equal(t, "Pair/Pinion Gear", containerPath(t, doc, pair.Pinion))
	for name, body := range map[string]*decad.Body{"driving": pair.Driving, "pinion": pair.Pinion} {
		require.True(t, body.IsSolid(), name)
		require.NoError(t, heldcheck.Run(t.Context(), body))
		mesh, err := body.Tessellate(t.Context(), units.Millimeters(0.1), decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err, name)
		require.True(t, mesh.BoundaryVerified(), name)
		require.True(t, mesh.VolumeVerified(), name)
	}
}

// Left hand, face width and base height change the tooth trace and the blank. Each member and pair builds a verified
// closed shell, and a narrower face moves the toe end toward the heel.
func TestSpiralHandWidthAndBaseHeight(t *testing.T) {
	t.Parallel()
	spiral := func() bevelgear.Params {
		p := spiralDefaults()
		p.EnableBore = false
		return p
	}
	var base memberResult
	t.Run("default", func(t *testing.T) {
		base = buildSpiralMemberFor(t, spiral())
	})
	t.Run("members", func(t *testing.T) {
		t.Run("left_hand", func(t *testing.T) {
			t.Parallel()
			p := spiral()
			p.SpiralHand = "left"
			got := buildSpiralMemberFor(t, p)
			require.InDelta(t, base.xmin, got.xmin, 0.01)
			require.InDelta(t, base.xmax, got.xmax, 1e-6)
		})
		t.Run("base_height_2", func(t *testing.T) {
			t.Parallel()
			p := spiral()
			p.BaseHeight = 2
			got := buildSpiralMemberFor(t, p)
			require.InDelta(t, base.xmax-(31.0/8-2), got.xmax, 1e-6,
				"a base height of 2 instead of the default 31/8 lowers the heel end by 31/8 - 2")
			require.Less(t, got.volume, base.volume)
		})
		t.Run("face_width_6", func(t *testing.T) {
			t.Parallel()
			p := spiral()
			p.FaceWidth = 6
			got := buildSpiralMemberFor(t, p)
			require.InDelta(t, base.xmax, got.xmax, 1e-6, "the heel stays put")
			require.Greater(t, got.xmin, base.xmin, "a narrower face ends the toe closer to the heel")
			require.Less(t, got.volume, base.volume)
		})
	})
}

func TestSpiralPairHandWidthAndBaseHeight(t *testing.T) {
	t.Parallel()
	for name, mod := range map[string]func(p *bevelgear.Params){
		"left_hand":    func(p *bevelgear.Params) { p.SpiralHand = "left" },
		"face_width_6": func(p *bevelgear.Params) { p.FaceWidth = 6 },
		"base_heights": func(p *bevelgear.Params) { p.BaseHeight, p.MateBaseHeight = 2, 2.5 },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := spiralDefaults()
			p.EnableBore = false
			mod(&p)
			doc := chainDocument()
			pair, err := bevelgear.BuildPair(t.Context(), doc, p)
			require.NoError(t, err)
			require.Len(t, doc.Bodies(), 2)
			for member, body := range map[string]*decad.Body{"driving": pair.Driving, "pinion": pair.Pinion} {
				require.True(t, body.IsSolid(), member)
				require.NoError(t, heldcheck.Run(t.Context(), body))
				mesh, err := body.Tessellate(t.Context(), units.Millimeters(0.1), decad.WithVerification(decad.VerifyAll))
				require.NoError(t, err, member)
				require.True(t, mesh.BoundaryVerified(), member)
				require.True(t, mesh.VolumeVerified(), member)
			}
		})
	}
}
