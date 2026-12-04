package yosemunetwist

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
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
			require.Len(t, doc.Bodies(), 24)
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
				{"Eaves Boards", roof.EavesBoards[:]},
			} {
				members = append(members, group.bodies...)
				for _, part := range group.bodies {
					container, err := doc.ContainerOf(part)
					require.NoError(t, err)
					require.Equal(t, group.name, container.Name())
				}
			}
			require.Len(t, members, 24)
			requireClear(t, doc, members)

			gap := fixture.p.FitClearance
			for i, board := range roof.FaceBoards {
				bayStart := float64(i%2) * 207
				bayEnd := []float64{207, 414}[i%2]
				for _, upslope := range []float64{-56, -42} {
					topZ := 140 + (upslope+60)/2 + (55-gap)*math.Sqrt(5)/2
					inner := bayStart + 22.5 + gap
					if i%2 == 0 {
						inner = upslope + (45+gap)*math.Sqrt2
					}
					for _, station := range []float64{inner, bayEnd - 22.5 - gap} {
						point := r3.Vec{X: upslope, Y: station}
						if i >= 2 {
							point.X, point.Y = point.Y, point.X
						}
						requireVertex(t, board, point.Add(r3.Vec{Z: 160 + gap}))
						requireVertex(t, board, point.Add(r3.Vec{Z: topZ}))
					}
				}
				if i%2 == 0 {
					for _, upslope := range []float64{-54, -44} {
						point := r3.Vec{X: upslope, Y: upslope + (45+gap)*math.Sqrt2, Z: 175}
						outward := r3.Vec{X: -1 / math.Sqrt2, Y: 1 / math.Sqrt2}
						if i >= 2 {
							point.X, point.Y = point.Y, point.X
							outward = outward.Scale(-1)
						}
						seat, err := roof.Hip.ClosestPoint(t.Context(), point, units.Millimeters(.005))
						require.NoError(t, err)
						bound := seat.OffSurface.Base()
						require.Less(t, bound, .001)
						require.Less(t, seat.Point.Sub(point.Sub(outward.Scale(gap))).Len(), bound+1e-4)
					}
				}
			}
			for i, board := range roof.EavesBoards {
				ref := r3.Vec{X: -60, Z: 140}
				along := r3.Vec{X: 2 / math.Sqrt(5), Z: 1 / math.Sqrt(5)}
				across := r3.Vec{Y: 1}
				outward := r3.Vec{X: -1 / math.Sqrt2, Y: 1 / math.Sqrt2}
				far := 585.0
				if i == 1 {
					ref.X, ref.Y = ref.Y, ref.X
					along.X, along.Y = along.Y, along.X
					across = r3.Vec{X: -1}
					outward, far = outward.Scale(-1), -far
				}
				up := along.Cross(across)
				boardGap := gap * (1 + math.Sqrt(81.0/80))
				for _, run := range []float64{-394, -289} {
					for _, depth := range []float64{55 + boardGap, 73 + boardGap} {
						point := ref.Add(along.Scale(run)).Add(up.Scale(depth))
						miter := (gap/2 - outward.Dot(point)) / outward.Dot(across)
						requireVertex(t, board, point.Add(across.Scale(miter)))
						requireVertex(t, board, point.Add(across.Scale(far)))
					}
				}
				rafters := []*decad.Body{roof.ShortArms[i], roof.Rafters[i], roof.Rafters[i+2], roof.Rafters[i+4]}
				for j, station := range []float64{-207, 0, 207, 414} {
					atRafter := r3.Vec{Y: station}
					if i == 1 {
						atRafter = r3.Vec{X: station}
					}
					onTop := ref.Add(atRafter).Add(along.Scale(-341.5)).Add(up.Scale(55))
					surface, err := rafters[j].ClosestPoint(t.Context(), onTop, units.Millimeters(.005))
					require.NoError(t, err)
					require.Less(t, surface.Point.Sub(onTop).Len(), 1e-4)
					bearing, err := board.ClosestPoint(t.Context(), onTop, units.Millimeters(.005))
					require.NoError(t, err)
					require.Less(t, bearing.OffSurface.Base(), 1e-4)
					require.Less(t, bearing.Point.Sub(onTop.Add(up.Scale(boardGap))).Len(), 1e-4)
				}
			}
			nose := math.Inf(1)
			for _, vertex := range roof.Hip.Vertices() {
				point := vertex.Position().Value
				nose = min(nose, (point.X+point.Y)/math.Sqrt2)
			}
			miter := math.Inf(1)
			for _, vertex := range roof.EavesBoards[0].Vertices() {
				point := vertex.Position().Value
				miter = min(miter, (point.X+point.Y)/math.Sqrt2)
			}
			require.Greater(t, miter-nose, 50.0, "hip nose extends past the eaves board miter")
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
