package yosemunet

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func requireCornerFits(t *testing.T, doc *decad.Document, model *Assembly, clearance float64) {
	t.Helper()
	ctx := t.Context()
	require.NoError(t, doc.VerifyContainers().Err())
	require.NotEmpty(t, model.Sketches)
	for _, sk := range model.Sketches {
		require.NoError(t, sketchcheck.VerifyFullyConstrained(ctx, sk))
	}
	parts := []struct {
		name, container string
		body            *decad.Body
	}{
		{"beam A", "Eaves Beams", model.BeamA},
		{"beam B", "Eaves Beams", model.BeamB},
		{"wedge", "Locking Wedge", model.Wedge},
		{"hip", "Hip Rafter", model.Hip},
		{"end jack rafter", "Jack Rafters", model.EndRafter},
		{"side jack rafter", "Jack Rafters", model.SideRafter},
	}
	meshes := make([]meshgap.Mesh, len(parts))
	for i, part := range parts {
		require.True(t, part.body.IsSolid(), "%s", part.name)
		container, err := doc.ContainerOf(part.body)
		require.NoError(t, err)
		require.Equal(t, part.container, container.Name())
		mesh, err := part.body.Tessellate(ctx, units.Millimeters(.01), decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err, "%s", part.name)
		meshes[i], err = meshgap.New(mesh.Vertices(), mesh.Triangles(), mesh.Bound().Base())
		require.NoError(t, err, "%s", part.name)
	}
	// Allow the mesh check's strict comparison and arithmetic margin at nominal contact pairs.
	const gapTolerance = 2e-6
	for i, part := range parts {
		for j := 0; j < i; j++ {
			clear, err := meshes[i].ExceedsClearance(meshes[j], clearance-gapTolerance)
			require.NoError(t, err, "%s and %s", part.name, parts[j].name)
			require.True(t, clear, "%s and %s must clear by at least %.2f mm", part.name, parts[j].name, clearance)
		}
	}
	report, err := doc.Verify(ctx)
	require.NoError(t, err)
	require.Zero(t, len(report.Interferences), "interfering body pairs")
}

func requireAssemblyCuts(t *testing.T, model *Assembly, p Params) {
	t.Helper()
	gap := p.FitClearance
	seatShoulder := -60 - gap
	housingFace := 60 - p.BeamHousingInset

	requireHeightAt(t, model.BeamA, -40, housingFace+gap+.1, 160, decad.PointInside)
	requireHeightAt(t, model.BeamB, -40, housingFace-.1, 160, decad.PointInside)

	// Probe both sides of each cut in the finished assembly.
	requireTimberAt(t, model.BeamB, r3.Vec{X: -40, Y: -59.97, Z: 115}, decad.PointInside)
	requireTimberAt(t, model.BeamB, r3.Vec{X: -40, Y: -60.03, Z: 115}, decad.PointOutside)
	requireTimberAt(t, model.BeamB, r3.Vec{Y: housingFace - .03, Z: 120}, decad.PointInside)
	requireTimberAt(t, model.BeamB, r3.Vec{Y: housingFace + .03, Z: 120}, decad.PointOutside)
	requireTimberAt(t, model.BeamB, r3.Vec{X: 39.97, Z: 20}, decad.PointOutside)
	requireTimberAt(t, model.BeamB, r3.Vec{X: 40.03, Z: 20}, decad.PointInside)
	requireTimberAt(t, model.BeamB, r3.Vec{Y: 14.97, Z: 20}, decad.PointOutside)
	requireTimberAt(t, model.BeamB, r3.Vec{Y: 15.03, Z: 20}, decad.PointInside)
	requireTimberAt(t, model.BeamB, r3.Vec{Z: p.PostMortiseDepth - .03}, decad.PointOutside)
	requireTimberAt(t, model.BeamB, r3.Vec{Z: p.PostMortiseDepth + .03}, decad.PointInside)
	requireTimberAt(t, model.Hip, r3.Vec{X: -40, Y: seatShoulder - .03, Z: 115}, decad.PointInside)
	requireTimberAt(t, model.Hip, r3.Vec{X: -40, Y: seatShoulder + .03, Z: 115}, decad.PointOutside)

	// Check the pitched bearing and the horizontal ramp at occupied patches,
	// with an upper as well as a lower limit on the height of the hip.
	bearingHeight := 190 - p.CommonRafterDrop - 45*math.Sqrt2/4
	requireHeightAt(t, model.BeamB, 0, 0, bearingHeight, decad.PointInside)
	requireHeightAt(t, model.Hip, 0, 0, bearingHeight+gap*9/8, decad.PointOutside)
	requireHeightAt(t, model.BeamA, 34, 52, 160, decad.PointInside)
	requireHeightAt(t, model.Hip, 34, 52, 160+gap, decad.PointOutside)
	requireTimberAt(t, model.Hip, r3.Vec{X: 59, Y: 59, Z: 159}, decad.PointOutside)
	requireTimberAt(t, model.Hip, r3.Vec{X: 62, Y: 59, Z: 159}, decad.PointOutside)
	requireTimberAt(t, model.Hip, r3.Vec{X: 59, Y: 62, Z: 159}, decad.PointOutside)
	requireTimberAt(t, model.Hip, r3.Vec{X: 62, Y: 62, Z: 159}, decad.PointInside)
	seat := layoutSeat(p)
	nose := seat.underside.Sub(seat.along.Scale(p.HipOutboard)).Add(r3.Vec{Z: 30})
	inward := r3.Vec{X: math.Sqrt2 / 2, Y: math.Sqrt2 / 2}
	requireTimberAt(t, model.Hip, nose.Add(inward.Scale(.03)), decad.PointInside)
	requireTimberAt(t, model.Hip, nose.Sub(inward.Scale(.03)), decad.PointOutside)

	wedgeY := -60 + p.WedgeInsertion/2
	wedgeX := -9 * p.WedgeInsertion / (2 * p.WedgeLength)
	requireTimberAt(t, model.Wedge, r3.Vec{X: wedgeX, Y: wedgeY, Z: 80}, decad.PointInside)
	requireTimberAt(t, model.BeamA, r3.Vec{X: wedgeX, Y: wedgeY, Z: 80}, decad.PointOutside)
	requireTimberAt(t, model.BeamA, r3.Vec{X: -14, Y: wedgeY, Z: 80}, decad.PointInside)

	// The vertical gap at fixed plan coordinates follows from the 1:2 pitch.
	clearanceZ := gap * math.Sqrt(5) / 2
	sideY := min(-30, p.SideRafterStation-(45+gap)*math.Sqrt2-6)
	sideHeight := 160 - p.CommonRafterDrop + (sideY+60)/2
	endHeight := 140 - p.CommonRafterDrop
	const bevelX = -175.0
	bevelHeight := 160 - p.CommonRafterDrop + (bevelX+60)/2 + 55*math.Sqrt(5)/2
	requireHeightAt(t, model.BeamB, bevelX, 35, bevelHeight, decad.PointInside)
	requireHeightAt(t, model.BeamB, bevelX, -35, bevelHeight, decad.PointInside)
	requireHeightAt(t, model.BeamB, p.SideRafterStation, sideY, sideHeight-clearanceZ, decad.PointInside)
	requireHeightAt(t, model.SideRafter, p.SideRafterStation, sideY, sideHeight, decad.PointOutside)
	if p.SideRafterStation < 60 {
		requireTimberAt(t, model.BeamB, r3.Vec{X: 180, Y: -59, Z: 159}, decad.PointInside)
	}
	requireHeightAt(t, model.BeamB, -100, 0, endHeight-clearanceZ, decad.PointInside)
	requireHeightAt(t, model.EndRafter, -100, 0, endHeight, decad.PointOutside)

	for _, rafter := range []struct {
		body *decad.Body
		side r3.Vec
		mid  r3.Vec
	}{
		{model.SideRafter, r3.Vec{X: math.Sqrt2 / 2, Y: -math.Sqrt2 / 2},
			r3.Vec{X: p.SideRafterStation, Y: p.SideRafterStation - (45+gap)*math.Sqrt2}},
		{model.EndRafter, r3.Vec{X: -math.Sqrt2 / 2, Y: math.Sqrt2 / 2},
			r3.Vec{X: -(45 + gap) * math.Sqrt2}},
	} {
		rafter.mid.Z = 215 - p.CommonRafterDrop + min(rafter.mid.X, rafter.mid.Y)/2
		requireTimberAt(t, rafter.body, rafter.mid.Add(rafter.side.Scale(.03)), decad.PointInside)
		requireTimberAt(t, rafter.body, rafter.mid.Sub(rafter.side.Scale(.03)), decad.PointOutside)
		hipSide := rafter.mid.Sub(rafter.side.Scale(gap))
		requireTimberAt(t, model.Hip, hipSide.Add(rafter.side.Scale(.03)), decad.PointOutside)
		requireTimberAt(t, model.Hip, hipSide.Sub(rafter.side.Scale(.03)), decad.PointInside)
	}
}

func requireHeightAt(t *testing.T, body *decad.Body, x, y, z float64, below decad.PointLocation) {
	t.Helper()
	above := decad.PointInside
	if below == decad.PointInside {
		above = decad.PointOutside
	}
	requireTimberAt(t, body, r3.Vec{X: x, Y: y, Z: z - .03}, below)
	requireTimberAt(t, body, r3.Vec{X: x, Y: y, Z: z + .03}, above)
}

func requireTimberAt(t *testing.T, body *decad.Body, point r3.Vec, want decad.PointLocation) {
	t.Helper()
	got, err := body.LocatePoint(t.Context(), point, units.Millimeters(.005))
	require.NoError(t, err, "point %v", point)
	require.Equal(t, want, got, "point %v", point)
}
