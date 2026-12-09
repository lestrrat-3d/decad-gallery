package spurgear_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/models/spurgear"
	"github.com/lestrrat-3d/sketch"
	"github.com/stretchr/testify/require"
)

func TestVariantTwistedProfileReadsDefine(t *testing.T) {
	p := spurgear.Params{Module: 1, Teeth: 13, PressureAngle: 20 * math.Pi / 180, Thickness: 8, Samples: 5}
	v := exprVariant(map[string]string{"root_radius": "pitch_radius - module * 1.5"})
	world := sketch.NewWorld()
	s, profile, roots, err := v.BuildTwistedProfile(t.Context(), world, world.XY(), p, 0.3)
	require.NoError(t, err)
	require.True(t, profile.Valid)
	report := s.Verify(t.Context())
	require.Equal(t, sketch.FullyConstrained, report.Status)
	require.Zero(t, report.DOF)
	require.Len(t, roots, 2*p.Teeth)
	for i, q := range roots {
		require.InDelta(t, 5, math.Hypot(q[0], q[1]), 1e-9, "root contact %d", i)
	}

	// The zero Variant draws the package function's outline.
	world = sketch.NewWorld()
	_, _, plain, err := spurgear.Variant{}.BuildTwistedProfile(t.Context(), world, world.XY(), p, 0.3)
	require.NoError(t, err)
	world = sketch.NewWorld()
	_, _, pkg, err := spurgear.BuildTwistedProfile(t.Context(), world, world.XY(), p, 0.3)
	require.NoError(t, err)
	require.Equal(t, pkg, plain)
}

func TestVariantTwistedProfileRejectsBadDefine(t *testing.T) {
	p := spurgear.Params{Module: 1, Teeth: 13, PressureAngle: 20 * math.Pi / 180, Thickness: 8, Samples: 5}
	v := exprVariant(map[string]string{"root_radius": "no_such_parameter"})
	world := sketch.NewWorld()
	_, _, _, err := v.BuildTwistedProfile(t.Context(), world, world.XY(), p, 0)
	require.Error(t, err)
}

// A twisted embedded outline whose root arc crosses the root circle's seam, the point (root, 0), has that arc split
// in two there.
func TestTwistedEmbeddedProfileSeamSplit(t *testing.T) {
	p := spurgear.Params{Module: 1, Teeth: 71, PressureAngle: 20 * math.Pi / 180, Thickness: 10, Samples: 5}
	v := exprVariant(map[string]string{
		"root_radius": "pitch_radius - module", "tip_radius": "pitch_radius + module * 1.5", "fillet_radius": "0",
	})
	for _, tc := range []struct {
		degrees float64
		curves  int
	}{{0, 4 * 71}, {-2, 4*71 + 1}, {2, 4*71 + 1}} {
		world := sketch.NewWorld()
		s, profile, roots, err := v.BuildTwistedProfile(t.Context(), world, world.XY(), p, tc.degrees*math.Pi/180)
		require.NoError(t, err, "twist %v°", tc.degrees)
		require.True(t, profile.Valid)
		require.Len(t, profile.Outer, tc.curves, "twist %v°", tc.degrees)
		require.Len(t, roots, 2*p.Teeth)
		report := s.Verify(t.Context())
		require.Equal(t, sketch.FullyConstrained, report.Status)
		require.Zero(t, report.DOF)
	}
}
