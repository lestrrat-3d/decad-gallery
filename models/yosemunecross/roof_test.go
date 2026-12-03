package yosemunecross

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestAssembledRoofCorner(t *testing.T) {
	p := DefaultParams()
	other := p
	other.CommonRafterDrop, other.HipDepth, other.HipBackingDrop = 18, 101, 10
	for _, fixture := range []struct {
		name string
		p    Params
	}{{"demonstrator", p}, {"deeper hip and higher roof bearing", other}} {
		t.Run(fixture.name, func(t *testing.T) {
			doc := decad.New()
			roof, err := Build(t.Context(), doc, fixture.p)
			require.NoError(t, err)
			require.NoError(t, doc.VerifyContainers().Err())
			for _, sk := range roof.Sketches {
				require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), sk))
			}
			bodies := []*decad.Body{roof.BeamA, roof.BeamB, roof.Nose, roof.Hip}
			bodies = append(bodies, roof.Rafters[:]...)
			require.Equal(t, 8, len(doc.Bodies()))
			for i, name := range []string{
				"Eaves Beams", "Eaves Beams", "Eaves Beams", "Hip Rafter",
				"Jack Rafters", "Jack Rafters", "Jack Rafters", "Jack Rafters",
			} {
				c, err := doc.ContainerOf(bodies[i])
				require.NoError(t, err)
				require.Equal(t, name, c.Name())
			}
			requireClear(t, doc, bodies)
		})
	}
}

func TestHipNoseFasciaPlanes(t *testing.T) {
	p := DefaultParams()
	doc := decad.New()
	b := builder{ctx: t.Context(), doc: doc}
	center := -60 + 2*p.CommonRafterDrop + 45/math.Sqrt2
	seat, err := yosemune.HipFrame(r3.Vec{X: center, Y: center, Z: 160})
	require.NoError(t, err)
	seatDepth := p.HipDepth - p.HipBackingDrop - 55*math.Sqrt(10)/3
	hip, err := b.hip(yosemune.HipStock{
		Depth: p.HipDepth, BackingDrop: p.HipBackingDrop, Outboard: p.HipOutboard, Inboard: p.HipInboard,
	}, seat, seatDepth, p.FitClearance)
	require.NoError(t, err)
	underside := seat.Origin().Add(seat.V().Scale(p.FitClearance - seatDepth))
	var fasciaNormals int
	sideMarks := make(map[r3.Vec]struct{})
	axes := []r3.Vec{{X: -2 / math.Sqrt(5), Z: -1 / math.Sqrt(5)}, {Y: -2 / math.Sqrt(5), Z: -1 / math.Sqrt(5)}}
	for _, face := range hip.Faces() {
		pl, planar := face.Surface().(decad.Plane)
		if !planar {
			continue
		}
		normal, err := face.NormalAt(pl.Frame.Origin())
		require.NoError(t, err)
		for _, axis := range axes {
			if normal.Value.Sub(axis).Len() >= 1e-7 {
				continue
			}
			fasciaNormals++
			for _, edge := range face.Edges() {
				for _, vertex := range []r3.Vec{edge.Start().Position().Value, edge.End().Position().Value} {
					relative := vertex.Sub(underside)
					if math.Abs(math.Abs(relative.Dot(seat.U()))-45) < 1e-7 &&
						math.Abs(relative.Dot(seat.V())-(p.HipDepth-p.HipBackingDrop)) < 1e-7 {
						require.InDelta(t, 30*math.Sqrt2, relative.Dot(seat.N())+p.HipOutboard, 1e-7)
						sideMarks[vertex] = struct{}{}
					}
				}
			}
		}
	}
	require.Equal(t, 2, fasciaNormals)
	require.Equal(t, 2, len(sideMarks))
}

func TestRejectShortHip(t *testing.T) {
	p := DefaultParams()
	p.HipOutboard = 100
	doc := decad.New()
	_, err := Build(t.Context(), doc, p)
	require.ErrorContains(t, err, "must cover the rafter head")
	require.Zero(t, len(doc.Bodies()))
}
