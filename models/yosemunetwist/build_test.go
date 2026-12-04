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

func TestBuildFitsTheFourFaceBoards(t *testing.T) {
	p := DefaultParams()
	other := Params{BeamAInboard: 725, BeamBInboard: 715, PostHeight: 120, FitClearance: .35}
	for _, fixture := range []struct {
		name string
		p    Params
	}{{"demonstrator", p}, {"longer beams and taller posts", other}} {
		t.Run(fixture.name, func(t *testing.T) {
			doc := decad.New()
			roof, err := Build(t.Context(), doc, fixture.p)
			require.NoError(t, err)
			require.NoError(t, doc.VerifyContainers().Err())
			require.Len(t, doc.Bodies(), 22)
			for _, sk := range roof.Sketches {
				require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), sk))
			}
			var members []*decad.Body
			for _, group := range []struct {
				name   string
				bodies []*decad.Body
			}{
				{"Eaves Beams", []*decad.Body{roof.BeamA, roof.BeamB}},
				{"Base Posts", []*decad.Body{roof.CornerPost, roof.OuterPostA, roof.OuterPostB}},
				{"Diagonal Brace", []*decad.Body{roof.Brace}},
				{"Hip Supports", []*decad.Body{roof.HipSupport, roof.InnerPost}},
				{"Hip Rafter", []*decad.Body{roof.Hip}},
				{"Hip Key", []*decad.Body{roof.Key}},
				{"Common Rafters", roof.ShortArms[:]},
				{"Common Rafters", roof.Rafters[:]},
				{"Face Boards", roof.FaceBoards[:]},
			} {
				members = append(members, group.bodies...)
				for _, part := range group.bodies {
					container, err := doc.ContainerOf(part)
					require.NoError(t, err)
					require.Equal(t, group.name, container.Name())
				}
			}
			require.Len(t, members, 22)
			requireClear(t, doc, members)

			gap := fixture.p.FitClearance
			for i, board := range roof.FaceBoards {
				bayStart := float64(i%2) * 205
				bayEnd := bayStart + 205
				for _, upslope := range []float64{-56, -42} {
					topZ := 140 + (upslope+60)/2 + (55-gap)*math.Sqrt(5)/2
					for _, station := range []float64{bayStart + 22.5 + gap, bayEnd - 22.5 - gap} {
						point := r3.Vec{X: upslope, Y: station}
						if i >= 2 {
							point.X, point.Y = point.Y, point.X
						}
						requireVertex(t, board, point.Add(r3.Vec{Z: 160 + gap}))
						requireVertex(t, board, point.Add(r3.Vec{Z: topZ}))
					}
				}
			}
			for _, part := range []struct {
				body    *decad.Body
				wantMax r3.Vec
				wantMin float64
			}{
				{roof.BeamA, r3.Vec{X: 60, Y: fixture.p.BeamAInboard, Z: 160}, 0},
				{roof.BeamB, r3.Vec{X: fixture.p.BeamBInboard, Y: 60, Z: 160}, 0},
				{roof.CornerPost, r3.Vec{}, -fixture.p.PostHeight - gap},
			} {
				bounds, err := part.body.Bounds()
				require.NoError(t, err)
				require.InDelta(t, part.wantMin, bounds.Min.Z, 1e-6)
				if part.wantMax.Z > 0 {
					require.Less(t, bounds.Max.Sub(part.wantMax).Len(), 1e-6)
				}
			}
		})
	}
}

func TestBuildRejectsInvalidDemonstratorInputs(t *testing.T) {
	for _, fixture := range []struct {
		name   string
		change func(*Params)
	}{
		{"beam cutoff hits brace", func(p *Params) { p.BeamAInboard = 650 }},
		{"negative common post height", func(p *Params) { p.PostHeight = -1 }},
		{"gap below tight fit", func(p *Params) { p.FitClearance = .19 }},
		{"nonfinite beam cutoff", func(p *Params) { p.BeamBInboard = math.Inf(1) }},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			doc := decad.New()
			p := DefaultParams()
			fixture.change(&p)
			_, err := Build(t.Context(), doc, p)
			require.Error(t, err)
			require.Empty(t, doc.Bodies())
		})
	}
}
