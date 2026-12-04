package yosemunetwist

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

type hipRoofFixture struct {
	builder *builder
	parts   []*decad.Body
	arms    hipArmFit
	under   r3.Frame
	hip     hipParams
	lap     lapParams
	seats   outerPostParams
	gap     float64
}

func fitHipRoof(t *testing.T) hipRoofFixture {
	t.Helper()
	doc := decad.New()
	b := &builder{ctx: t.Context(), doc: doc}
	lap := lapParams{
		beamAOutboard: 180, beamAInboard: 690, beamBInboard: 700,
		postBelow: 105, postAbove: 100, clearance: .25,
	}
	h := hipParams{depth: 105, backingDrop: 9, outboard: 720, inboard: 720, rafterDrop: 20}
	hipFit, err := b.buildFrameWithHip(lap, h)
	require.NoError(t, err)
	posts := outerPostParams{endSetback: 60, tenonHeight: 25, firstSeat: 207, secondSeat: 414, rafterDrop: 20}
	frame, err := b.fitOuterPosts(hipFit.frameMembers, lap, posts)
	require.NoError(t, err)
	braced, err := b.fitBrace(frame, lap, 590)
	require.NoError(t, err)
	support, err := b.fitHipSupport(hipFit, h, 590, lap.clearance)
	require.NoError(t, err)
	under := hipFit.hipUnderside
	hip, err := b.shapeHipTongue(support.hip, under, h, 415, lap.clearance)
	require.NoError(t, err)
	hip, err = b.relieveInnerHipCheeks(hip, posts, lap.clearance, false)
	require.NoError(t, err)
	arms, err := b.fitHipArms(hip, h.rafterDrop, lap.clearance, -207, 410)
	require.NoError(t, err)
	return hipRoofFixture{
		builder: b, arms: arms, under: under, hip: h, lap: lap, seats: posts, gap: lap.clearance,
		parts: []*decad.Body{
			braced.beamA, braced.beamB, braced.cornerPost, braced.outerA, braced.outerB, braced.brace,
			support.support, arms.arms[0], arms.arms[1],
		},
	}
}

func requirePoint(t *testing.T, body *decad.Body, point r3.Vec, want decad.PointLocation) {
	t.Helper()
	got, err := body.LocatePoint(t.Context(), point, units.Millimeters(.005))
	require.NoError(t, err, "point %v", point)
	require.Equal(t, want, got, "point %v", point)
}

func requireVertex(t *testing.T, body *decad.Body, want r3.Vec) {
	t.Helper()
	distance := math.Inf(1)
	for _, vertex := range body.Vertices() {
		distance = min(distance, vertex.Position().Value.Sub(want).Len())
	}
	require.Less(t, distance, 1e-4, "vertex near %v", want)
}

func requireJointWood(t *testing.T, b *builder, body *decad.Body, point r3.Vec) {
	t.Helper()
	const side = .3
	probe, err := b.box(point.X-side/2, point.Y-side/2, point.Z-side/2, side, side, side)
	require.NoError(t, err)
	wood, err := b.doc.IntersectionVolume(t.Context(), body, probe)
	require.NoError(t, err)
	require.InDelta(t, side*side*side, wood.Value.Base(), 1e-6, "material near %v", point)
}

func requireJointWall(t *testing.T, body *decad.Body, point, intoOpening r3.Vec) {
	t.Helper()
	const offset = .05
	query := point.Add(intoOpening.Scale(offset))
	surface, err := body.ClosestPoint(t.Context(), query, units.Millimeters(.005))
	require.NoError(t, err)
	require.Less(t, surface.OffSurface.Base(), .001)
	// At this offset the solid classification can be undecided.
	// The verified mesh still reports the nearest boundary point.
	require.Less(t, surface.Point.Sub(point).Len(), 1e-4, "wall at %v", point)
}

func requireClear(t *testing.T, doc *decad.Document, bodies []*decad.Body) {
	t.Helper()
	meshes := make([]meshgap.Mesh, len(bodies))
	for i, body := range bodies {
		require.True(t, body.IsSolid(), "body %d", i)
		mesh, err := body.Tessellate(t.Context(), units.Millimeters(.01), decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err, "body %d", i)
		meshes[i], err = meshgap.New(mesh.Vertices(), mesh.Triangles(), mesh.Bound().Base())
		require.NoError(t, err, "body %d", i)
		for j := 0; j < i; j++ {
			clear, err := meshes[i].ExceedsClearance(meshes[j], yosemune.TightGap)
			require.NoError(t, err, "pair %d and %d", i, j)
			require.True(t, clear, "pair %d and %d must clear by at least %.2f mm", i, j, yosemune.TightGap)
		}
	}
	report, err := doc.Verify(t.Context())
	require.NoError(t, err)
	require.Zero(t, len(report.Interferences), "interfering body pairs")
}
