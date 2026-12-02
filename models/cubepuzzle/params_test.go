package cubepuzzle_test

// CI: isolated-tests

import (
	"math"
	"strings"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestCubePuzzleParamsDefaults(t *testing.T) {
	p := cubepuzzle.DefaultParams()
	require.Equal(t, cubepuzzle.CoreSphere, p.Core)
	require.Equal(t, 0.45, p.RadialClearance)
	require.Equal(t, 0.45, p.SideClearance)
	require.Equal(t, 3.0, p.FaceRound)
	require.Equal(t, 5.0, p.InnerRound)
	require.Equal(t, 6.0, p.CenterInnerRound)
	require.Equal(t, 0.25, p.CenterRadialGap)
	require.Equal(t, 0.25, p.CenterAxialGap)
	require.Equal(t, 0.12, p.TileBead)
	require.NoError(t, p.Validate())
	require.Equal(t, "sphere", cubepuzzle.CoreSphere.String())
	require.Equal(t, "spider", cubepuzzle.CoreSpider.String())
	for _, c := range append(allCases(), caseRI55()) {
		require.NoError(t, c.params.Validate(), c.name)
	}
}

func TestCubePuzzleParamsRejects(t *testing.T) {
	type field struct {
		name   string
		lo, hi float64
		set    func(*cubepuzzle.Params, float64)
	}
	fields := []field{
		{"RadialClearance", 0.45, 0.60, func(p *cubepuzzle.Params, v float64) { p.RadialClearance = v }},
		{"SideClearance", 0.45, 0.60, func(p *cubepuzzle.Params, v float64) { p.SideClearance = v }},
		{"FaceRound", 2.5, 3.0, func(p *cubepuzzle.Params, v float64) { p.FaceRound = v }},
		// The default FaceRound 3.0 lets InnerRound run from 5.0 to min(6.0, 6.0).
		{"InnerRound", 5.0, 6.0, func(p *cubepuzzle.Params, v float64) { p.InnerRound = v }},
		// CenterInnerRound runs from FaceRound + 1 to FaceRound + 3.
		{"CenterInnerRound", 4.0, 6.0, func(p *cubepuzzle.Params, v float64) { p.CenterInnerRound = v }},
		{"CenterRadialGap", 0.25, 0.40, func(p *cubepuzzle.Params, v float64) { p.CenterRadialGap = v }},
		{"CenterAxialGap", 0.25, 0.40, func(p *cubepuzzle.Params, v float64) { p.CenterAxialGap = v }},
		{"TileBead", 0, 0.20, func(p *cubepuzzle.Params, v float64) { p.TileBead = v }},
	}
	requireRejected := func(t *testing.T, name string, p cubepuzzle.Params) {
		t.Helper()
		err := p.Validate()
		require.Error(t, err, name)
		require.True(t, strings.HasPrefix(err.Error(), "cubepuzzle: "), "%s: %s", name, err.Error())
		require.Contains(t, err.Error(), name)
		_, derr := p.Derive()
		require.Error(t, derr, name)
		require.EqualError(t, derr, err.Error())
	}
	for _, f := range fields {
		for _, v := range []float64{f.lo - 0.01, f.hi + 0.01, math.NaN(), math.Inf(1), math.Inf(-1)} {
			p := cubepuzzle.DefaultParams()
			f.set(&p, v)
			requireRejected(t, f.name, p)
		}
		for _, v := range []float64{f.lo, f.hi} {
			p := cubepuzzle.DefaultParams()
			f.set(&p, v)
			if f.name == "FaceRound" {
				// The limits of the two inner rounds follow FaceRound; keep them inside their ranges.
				p.CenterInnerRound = v + 1
				p.InnerRound = 5.0
			}
			require.NoError(t, p.Validate(), "%s at %g", f.name, v)
		}
	}

	// InnerRound below 5.0 is rejected by the junction layout rule even when 4.0 would clear FaceRound + 1.
	p := cubepuzzle.DefaultParams()
	p.InnerRound = 4.99
	requireRejected(t, "InnerRound", p)
	// The limits of InnerRound and CenterInnerRound follow FaceRound.
	p = cubepuzzle.DefaultParams()
	p.FaceRound = 2.5
	p.InnerRound = 5.6
	requireRejected(t, "InnerRound", p)
	p.InnerRound = 5.5
	p.CenterInnerRound = 3.4
	requireRejected(t, "CenterInnerRound", p)
	// An unknown core.
	p = cubepuzzle.DefaultParams()
	p.Core = cubepuzzle.CoreKind(7)
	requireRejected(t, "Core", p)
	require.Equal(t, "CoreKind(7)", p.Core.String())
}

func TestCubePuzzleDeriveCases(t *testing.T) {
	const tol = 1e-9
	const angleTol = 1e-6
	for _, c := range append(allCases(), caseRI55()) {
		t.Run(c.name, func(t *testing.T) {
			dm, err := c.params.Derive()
			require.NoError(t, err)
			require.InDelta(t, c.rout, dm.Rout, tol)
			require.InDelta(t, c.rk, dm.RK, tol)
			require.InDelta(t, c.w, dm.TongueHalfWidth, tol)
			require.InDelta(t, c.boreRadius, dm.CenterBoreRadius, tol)
			require.InDelta(t, c.boreTop, dm.CenterBoreTop, tol)
			require.InDelta(t, c.tubeEnd, dm.CenterTubeEnd, tol)
			require.InDelta(t, c.shoulder, dm.CenterShoulder, tol)
			require.InDelta(t, c.junctionMargin, dm.JunctionMargin, tol)
			require.Equal(t, c.j1Rounded, dm.J1Rounded, "J1Rounded")
			require.InDelta(t, c.lobeRound, dm.LobeRound, tol, "LobeRound")
			require.InDelta(t, 26.45, dm.PocketFloor, tol)
			require.InDelta(t, 26.5, dm.TileUnderside, tol)
			require.InDelta(t, 0.70, dm.HeadToTileGap, tol)
			require.InDelta(t, c.jointTilt, dm.JointTilt, angleTol)
			require.InDelta(t, c.bluntRadius, dm.BluntRadius, angleTol)
			require.LessOrEqual(t, dm.CenterBoreTop, cubepuzzle.SleeveFlangeRadius-0.2+tol)
			require.GreaterOrEqual(t, dm.JunctionMargin, 0.15-tol)

			// Every center site is a valid M2 x 18 site on its axis, in the order -Z, +Z, -X, +X, -Y, +Y.
			for i, axis := range dm.CenterAxes {
				site := dm.CenterSites[i]
				require.NoError(t, site.Validate(), "center site %d", i)
				require.InDelta(t, 0, site.Head.Sub(axis.Scale(cubepuzzle.SleeveTop)).Len(), tol, "site %d head", i)
				require.InDelta(t, 0, site.Dir.Add(axis).Len(), tol, "site %d dir", i)
				require.Equal(t, cubepuzzle.CenterBoltLength, site.Length)
				require.InDelta(t, cubepuzzle.SleeveTop-13.0, site.Cavity, tol)
			}
			if c.params.Core == cubepuzzle.CoreSpider {
				// The spider's keyhole slots take a different nut direction than the K core's.
				require.InDelta(t, 0, dm.CenterSites[0].Corner.Sub(r3.Vec{X: 1, Y: 1}.Scale(1/math.Sqrt2)).Len(), tol)
				require.InDelta(t, 0, dm.CenterSites[2].Corner.Sub(r3.Vec{Z: 1}).Len(), tol)
				return
			}
			require.InDelta(t, 0, dm.CenterSites[0].Corner.Sub(r3.Vec{X: 1}).Len(), tol)
			require.InDelta(t, 0, dm.CenterSites[2].Corner.Sub(r3.Vec{Y: 1}).Len(), tol)
			for i, want := range []r3.Vec{{X: 7.5, Y: 7.5, Z: 13.5}, {X: -7.5, Y: -7.5, Z: 13.5}} {
				site := dm.JointSites[i]
				require.NoError(t, site.Validate(), "joint site %d", i)
				require.InDelta(t, 0, site.Head.Sub(want).Len(), tol)
				require.InDelta(t, 0, site.Dir.Sub(r3.Vec{Z: -1}).Len(), tol)
				require.Equal(t, cubepuzzle.JointBoltLength, site.Length)
				require.InDelta(t, 25.1, site.Cavity, tol)
				require.True(t, site.Length <= m2fastener.BoltSize.StandardLengths[len(m2fastener.BoltSize.StandardLengths)-1])
			}
		})
	}

	t.Run("placement directions", func(t *testing.T) {
		dm, err := cubepuzzle.DefaultParams().Derive()
		require.NoError(t, err)
		require.InDelta(t, 0, dm.CornerSigns[0].Add(r3.Vec{X: 1, Y: 1, Z: 1}).Len(), 1e-12)
		require.InDelta(t, 0, dm.EdgeDirs[0].Add(r3.Vec{Y: 1, Z: 1}).Len(), 1e-12)
		require.InDelta(t, 0, dm.CenterAxes[0].Add(r3.Vec{Z: 1}).Len(), 1e-12)
		// Every direction is distinct.
		seen := map[r3.Vec]struct{}{}
		for _, v := range dm.CornerSigns {
			seen[v] = struct{}{}
		}
		for _, v := range dm.EdgeDirs {
			seen[v] = struct{}{}
		}
		for _, v := range dm.CenterAxes {
			seen[v] = struct{}{}
		}
		require.Len(t, seen, 8+12+6)
	})
}
