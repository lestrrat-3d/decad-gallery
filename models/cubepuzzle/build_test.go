package cubepuzzle_test

// CI: isolated-tests

import (
	"context"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/stretchr/testify/require"
)

func TestCubePuzzleBuildCases(t *testing.T) {
	for _, c := range allCases() {
		t.Run(c.name, func(t *testing.T) {
			doc := cubepuzzle.NewDocument()
			start := time.Now()
			m, err := cubepuzzle.Build(t.Context(), doc, c.params)
			require.NoError(t, err)
			t.Logf("%s built in %v", c.name, time.Since(start))

			// B1: body counts, containers, sketches.
			want := expectedCounts(c.params.Core)
			require.Equal(t, want, containerCounts(doc), "container body counts, keys %v", sortedKeys(want))
			total := 0
			for _, n := range want {
				total += n
			}
			require.Len(t, doc.Bodies(), total, "live bodies: no stray body stays outside the containers")
			require.NoError(t, doc.VerifyContainers().Err())
			requireSketchesConstrained(t, c.name, m)
			require.InDelta(t, c.rout, m.Dimensions.Rout, 1e-9)
			if c.name == "SIDE" {
				return // SIDE runs B1 only
			}

			// B2: every body is solid, has one shell and a verified tessellation at its chord.
			for _, nb := range modelBodies(m, c.params.Core) {
				requireVerifiedBody(t, t.Context(), nb.name, nb.body, nb.chord)
			}
			require.Len(t, modelBodies(m, c.params.Core), total)
		})
	}
}

func TestCubePuzzleBuildRejects(t *testing.T) {
	requireNoBodies := func(t *testing.T, doc *decad.Document) {
		t.Helper()
		require.Empty(t, doc.Bodies())
		require.Empty(t, doc.Root().Children())
	}

	t.Run("invalid params", func(t *testing.T) {
		cases := []struct {
			field string
			set   func(*cubepuzzle.Params)
		}{
			{"RadialClearance", func(p *cubepuzzle.Params) { p.RadialClearance = 0.30 }},
			{"SideClearance", func(p *cubepuzzle.Params) { p.SideClearance = 0.61 }},
			{"FaceRound", func(p *cubepuzzle.Params) { p.FaceRound = 3.5 }},
			{"InnerRound", func(p *cubepuzzle.Params) { p.InnerRound = 4.9 }},
			{"CenterInnerRound", func(p *cubepuzzle.Params) { p.CenterInnerRound = 7 }},
			{"CenterRadialGap", func(p *cubepuzzle.Params) { p.CenterRadialGap = 0.1 }},
			{"CenterAxialGap", func(p *cubepuzzle.Params) { p.CenterAxialGap = math.NaN() }},
			{"TileBead", func(p *cubepuzzle.Params) { p.TileBead = -0.01 }},
			{"Core", func(p *cubepuzzle.Params) { p.Core = cubepuzzle.CoreKind(9) }},
		}
		for _, tc := range cases {
			doc := cubepuzzle.NewDocument()
			p := cubepuzzle.DefaultParams()
			tc.set(&p)
			m, err := cubepuzzle.Build(t.Context(), doc, p)
			require.Error(t, err, tc.field)
			require.True(t, m == nil, "%s: Build returned a model with its error", tc.field)
			require.True(t, strings.HasPrefix(err.Error(), "cubepuzzle: "), "%s: %s", tc.field, err.Error())
			require.Contains(t, err.Error(), tc.field)
			requireNoBodies(t, doc)
		}
	})

	t.Run("nil context and document", func(t *testing.T) {
		doc := cubepuzzle.NewDocument()
		var noCtx context.Context
		m, err := cubepuzzle.Build(noCtx, doc, cubepuzzle.DefaultParams())
		require.Error(t, err)
		require.True(t, m == nil, "Build returned a model with its error")
		require.True(t, strings.HasPrefix(err.Error(), "cubepuzzle: "), err.Error())
		require.Contains(t, err.Error(), "context")
		requireNoBodies(t, doc)

		m, err = cubepuzzle.Build(t.Context(), nil, cubepuzzle.DefaultParams())
		require.Error(t, err)
		require.True(t, m == nil, "Build returned a model with its error")
		require.True(t, strings.HasPrefix(err.Error(), "cubepuzzle: "), err.Error())
		require.Contains(t, err.Error(), "document")
	})

	t.Run("cancelled context", func(t *testing.T) {
		doc := cubepuzzle.NewDocument()
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		m, err := cubepuzzle.Build(ctx, doc, cubepuzzle.DefaultParams())
		require.Error(t, err)
		require.True(t, m == nil, "Build returned a model with its error")
		require.True(t, strings.HasPrefix(err.Error(), "cubepuzzle: "), err.Error())
		requireNoBodies(t, doc)
	})

	t.Run("sleeve trim", func(t *testing.T) {
		for _, trim := range []float64{-0.41, 0.01, math.NaN(), math.Inf(-1)} {
			doc := cubepuzzle.NewDocument()
			b, err := cubepuzzle.BuildSleeve(t.Context(), doc, cubepuzzle.DefaultParams(), trim)
			require.Error(t, err, "trim %g", trim)
			require.True(t, b == nil, "BuildSleeve returned a body with its error")
			require.True(t, strings.HasPrefix(err.Error(), "cubepuzzle: "), err.Error())
			require.Contains(t, err.Error(), "trim")
			requireNoBodies(t, doc)
		}
		doc := cubepuzzle.NewDocument()
		p := cubepuzzle.DefaultParams()
		p.RadialClearance = 0.1
		b, err := cubepuzzle.BuildSleeve(t.Context(), doc, p, 0)
		require.Error(t, err)
		require.True(t, b == nil, "BuildSleeve returned a body with its error")
		require.Contains(t, err.Error(), "RadialClearance")
		requireNoBodies(t, doc)

		var noCtx context.Context
		_, err = cubepuzzle.BuildSleeve(noCtx, doc, cubepuzzle.DefaultParams(), 0)
		require.Error(t, err)
		_, err = cubepuzzle.BuildSleeve(t.Context(), nil, cubepuzzle.DefaultParams(), 0)
		require.Error(t, err)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		_, err = cubepuzzle.BuildSleeve(ctx, doc, cubepuzzle.DefaultParams(), 0)
		require.Error(t, err)
		requireNoBodies(t, doc)
	})
}

func TestCubePuzzleBuildSleeveTrim(t *testing.T) {
	const tol = 1e-6
	var volumes []float64
	for _, trim := range []float64{0, -0.1, -0.4} {
		doc := cubepuzzle.NewDocument()
		b, err := cubepuzzle.BuildSleeve(t.Context(), doc, cubepuzzle.DefaultParams(), trim)
		require.NoError(t, err, "trim %g", trim)
		require.Len(t, doc.Bodies(), 1)
		bound := requireVerifiedBody(t, t.Context(), "sleeve", b, chordFit)
		box, err := b.Bounds()
		require.NoError(t, err)
		// The sleeve stands on +Z with its inner end at a = 15.0; every flange vertex moves by trim, so the flange top
		// ends at 25.8 + trim.
		require.InDelta(t, 15.0, box.Min.Z, bound+tol, "trim %g", trim)
		require.InDelta(t, 25.8+trim, box.Max.Z, bound+tol, "trim %g", trim)
		require.InDelta(t, cubepuzzle.SleeveFlangeRadius, box.Max.X, bound+tol, "trim %g", trim)
		v, err := b.Volume()
		require.NoError(t, err)
		volumes = append(volumes, v.Value.Base())
	}
	// A negative trim shortens the flange side of the journal and the bore, so the sleeve loses material.
	require.Greater(t, volumes[0], volumes[1])
	require.Greater(t, volumes[1], volumes[2])
	// Every vertex above a = 22.0 moves by trim, so the wall between the bore and the journal shortens by -trim.
	wall := math.Pi * (2.2*2.2 - 1.3*1.3)
	require.InDelta(t, 0.1*wall, volumes[0]-volumes[1], 0.01)
	require.InDelta(t, 0.4*wall, volumes[0]-volumes[2], 0.01)
}

func TestCubePuzzleSketches(t *testing.T) {
	for _, c := range allCases() {
		t.Run(c.name, func(t *testing.T) {
			doc := cubepuzzle.NewDocument()
			m, err := cubepuzzle.Build(t.Context(), doc, c.params)
			require.NoError(t, err)
			requireSketchesConstrained(t, c.name, m)
			// Every sketch is its own object: no sketch is appended twice.
			seen := map[any]struct{}{}
			for _, sk := range m.Sketches {
				seen[sk] = struct{}{}
			}
			require.Len(t, seen, len(m.Sketches), "%s: duplicate sketch entries", c.name)
		})
	}
}
