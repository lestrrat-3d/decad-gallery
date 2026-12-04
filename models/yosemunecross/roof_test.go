package yosemunecross

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestAssembledRoofCorner(t *testing.T) {
	p := DefaultParams()
	other := p
	other.CommonRafterDrop, other.HipDepth, other.HipBackingDrop = 18, 101, 10
	other.DovetailDepth = 65
	other.FitClearance = .35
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
			require.Equal(t, 6, len(doc.Bodies()))
			for i, name := range []string{
				"Eaves Beams", "Eaves Beams", "Eaves Beams", "Hip Rafter",
				"Jack Rafters", "Jack Rafters",
			} {
				c, err := doc.ContainerOf(bodies[i])
				require.NoError(t, err)
				require.Equal(t, name, c.Name())
			}
			requireClear(t, doc, bodies, fixture.p.FitClearance)
			requireEndBevel(t, roof.BeamA, true, fixture.p.CommonRafterDrop)
			requireEndBevel(t, roof.Nose, false, fixture.p.CommonRafterDrop)
			requireLocation(t, roof.Hip, r3.Vec{X: 59, Y: 62, Z: 159}, decad.PointOutside)
			requireLocation(t, roof.Hip, r3.Vec{X: 62, Y: 59, Z: 159}, decad.PointOutside)
			requireLocation(t, roof.Hip, r3.Vec{X: 62, Y: 62, Z: 159}, decad.PointInside)
			center := -60 + 2*fixture.p.CommonRafterDrop + 45/math.Sqrt2
			noseTongueTop := 160 + (8.0-30-2*center)/4 - 8*3/(2*math.Sqrt2)
			requireLocation(t, roof.Nose, r3.Vec{X: 8, Y: -30, Z: noseTongueTop - .05}, decad.PointInside)
			requireLocation(t, roof.Nose, r3.Vec{X: 8, Y: -30, Z: noseTongueTop + .05}, decad.PointOutside)
			noseTongueFloor := 160 - fixture.p.DovetailDepth
			requireLocation(t, roof.Nose, r3.Vec{Y: -30, Z: noseTongueFloor - .05}, decad.PointOutside)
			requireLocation(t, roof.Nose, r3.Vec{Y: -30, Z: noseTongueFloor + .05}, decad.PointInside)
			requireLocation(t, roof.BeamB, r3.Vec{X: 8, Y: 30, Z: 159.95}, decad.PointInside)
			bearing := 160 + (-140-2*center)/4 - 8*3/(2*math.Sqrt2)
			hipSeat := bearing + fixture.p.FitClearance*9/8
			requireLocation(t, roof.Nose, r3.Vec{X: -50, Y: -90, Z: bearing - .03}, decad.PointInside)
			requireLocation(t, roof.Nose, r3.Vec{X: -50, Y: -90, Z: bearing + .03}, decad.PointOutside)
			requireLocation(t, roof.Hip, r3.Vec{X: -50, Y: -90, Z: hipSeat - .03}, decad.PointOutside)
			requireLocation(t, roof.Hip, r3.Vec{X: -50, Y: -90, Z: hipSeat + .03}, decad.PointInside)
			for i, check := range []struct {
				beam    *decad.Body
				station float64
			}{{roof.BeamA, fixture.p.BeamARafterStation}, {roof.Nose, fixture.p.BeamBRafterStation}} {
				p := fixture.p
				z := 160 - p.CommonRafterDrop - 80 + 37.5*math.Sqrt(5)/2
				projection := r3.Vec{X: -220, Z: z}
				cheek := r3.Vec{X: 1 / math.Sqrt2, Y: -1 / math.Sqrt2}
				y := check.station - (45-p.RafterHousingDepth)*math.Sqrt2
				wall := r3.Vec{X: check.station, Y: y, Z: 190 - p.CommonRafterDrop + y/2 + 20*math.Sqrt(5)/2}
				if i == 1 {
					projection.X, projection.Y = projection.Y, projection.X
					cheek = cheek.Scale(-1)
					wall.X, wall.Y = wall.Y, wall.X
				}
				requireLocation(t, check.beam, projection, decad.PointInside)
				requireLocation(t, check.beam, projection.Sub(r3.Vec{Z: 35}), decad.PointOutside)
				requireLocation(t, roof.Hip, wall.Sub(cheek.Scale(.05)), decad.PointInside)
				requireLocation(t, roof.Hip, wall.Add(cheek.Scale(.05)), decad.PointOutside)
				head := wall.Add(cheek.Scale(p.FitClearance))
				requireLocation(t, roof.Rafters[i], head.Sub(cheek.Scale(.05)), decad.PointOutside)
				requireLocation(t, roof.Rafters[i], head.Add(cheek.Scale(.05)), decad.PointInside)

				upperHead := r3.Vec{Z: 30 * math.Sqrt(5) / 2}
				requireLocation(t, roof.Hip, wall.Add(cheek.Scale(.05)).Add(upperHead), decad.PointOutside)
				requireLocation(t, roof.Rafters[i], head.Add(cheek.Scale(.05)).Add(upperHead), decad.PointInside)
				// At this depth, a full-height tool stopped at the normal
				// fit gap would leave a skin between the tool and hip flank.
				// Check the midpoint of that band using the hip's vertical lift.
				hipLift := p.FitClearance * math.Sqrt(81.0/80)
				skinPoint := wall.Add(r3.Vec{Z: (35 + (p.FitClearance+hipLift)/2) * math.Sqrt(5) / 2})
				// Stay inside the cut without changing elevation relative to the pitch.
				skinPoint = skinPoint.Add(cheek.Scale(.2))
				skinPoint.Z -= .1 / math.Sqrt2
				loc, err := roof.Hip.LocatePoint(t.Context(), skinPoint, units.Millimeters(.0001))
				require.NoError(t, err)
				require.Equal(t, decad.PointOutside, loc, "housing opens through the lifted hip flank")
				projectionUpper := projection.Add(r3.Vec{Z: 12.5 * math.Sqrt(5) / 2})
				upperLocation := decad.PointInside
				if i == 1 {
					upperLocation = decad.PointOutside
				}
				requireLocation(t, check.beam, projectionUpper, upperLocation)
			}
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
	underside := seat.Origin().Add(seat.V().Scale(p.FitClearance/seat.V().Z - seatDepth))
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
	p.HipInboard = 100
	doc := decad.New()
	_, err := Build(t.Context(), doc, p)
	require.ErrorContains(t, err, "must cover the rafter head")
	require.Zero(t, len(doc.Bodies()))
}

func TestRejectsBrokenEavesJoints(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Params)
		want string
	}{
		{"shallow dovetails", func(p *Params) { p.DovetailDepth = 10 }, "full neck below the nose bearing"},
		{"hip ends inside the crossing", func(p *Params) { p.HipOutboard = 50 }, "cover the outer bearing shoulder"},
		{"mortise breaks into roof", func(p *Params) { p.PostMortiseDepth = 155 }, "stop below beam A's hip bearing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := DefaultParams()
			tc.edit(&p)
			doc := decad.New()
			_, err := Build(t.Context(), doc, p)
			require.ErrorContains(t, err, tc.want)
			require.Empty(t, doc.Bodies())
		})
	}
}
