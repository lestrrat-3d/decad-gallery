package bevelgear_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/decad-gallery/models/bevelgear"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestRealEightToothBlankOneToothJoin(t *testing.T) {
	p := spiralDefaults()
	p.Teeth, p.MateTeeth, p.Samples = 8, 8, 5
	doc := decad.New()
	blank, err := bevelgear.BuildBlank(t.Context(), doc, p)
	require.NoError(t, err)
	tooth, err := bevelgear.BuildPointTooth(t.Context(), doc, p)
	require.NoError(t, err)
	toeCone, err := bevelgear.BuildToeCone(t.Context(), doc, p)
	require.NoError(t, err)
	toeKeeper, err := decad.Cut(tooth, toeCone).Do(t.Context())
	require.NoError(t, err)
	heelCone, err := bevelgear.BuildHeelCone(t.Context(), doc, p)
	require.NoError(t, err)
	finalTooth, err := decad.Intersect(toeKeeper, heelCone).Do(t.Context())
	require.NoError(t, err)
	requireAnalyticTrim(t, finalTooth)

	// Confirm that the trimmed tooth seats inside the piecewise revolved blank.
	require.NoError(t, heldcheck.Run(t.Context(), finalTooth))
	toothMesh, err := finalTooth.Tessellate(t.Context(), units.Millimeters(0.1),
		decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
	dedStation := 4 + 1.25/math.Sqrt2
	dedRadius := 4 - 1.25/math.Sqrt2
	rootSlope := dedRadius / dedStation
	maxRadialMargin := math.Inf(-1)
	interiorTriangles := 0
	vertices := toothMesh.Vertices()
	for _, triangle := range toothMesh.Triangles() {
		centroid := vertices[triangle[0]].Add(vertices[triangle[1]]).Add(vertices[triangle[2]]).Scale(1.0 / 3)
		if centroid.X <= 4.05 || centroid.X >= 4.95 {
			continue
		}
		outerRadius := rootSlope * centroid.X
		if centroid.X > dedStation {
			outerRadius = dedRadius + (3-dedRadius)*(centroid.X-dedStation)/(5-dedStation)
		}
		margin := outerRadius - math.Hypot(centroid.Y, centroid.Z)
		if margin > 0.01 {
			interiorTriangles++
		}
		maxRadialMargin = math.Max(maxRadialMargin, margin)
	}
	require.Positive(t, interiorTriangles)
	require.Greater(t, maxRadialMargin, 0.05)

	blankVolume, err := blank.Volume()
	require.NoError(t, err)
	joined, err := decad.Union(blank, finalTooth).Do(t.Context())
	require.NoError(t, err)
	require.True(t, joined.IsSolid())
	joinedVolume, err := joined.Volume()
	require.NoError(t, err)
	require.Greater(t, joinedVolume.Value.Base()-joinedVolume.Bound.Base(),
		blankVolume.Value.Base()+blankVolume.Bound.Base())
	require.NoError(t, heldcheck.Run(t.Context(), joined))
	mesh, err := joined.Tessellate(t.Context(), units.Millimeters(0.1),
		decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
	require.True(t, mesh.BoundaryVerified())
	require.True(t, mesh.VolumeVerified())
}

func TestRealEightToothSecondPatternedJoin(t *testing.T) {
	p := spiralDefaults()
	p.Teeth, p.MateTeeth, p.Samples = 8, 8, 5
	doc, toeKeeper := buildToeTrimmedTooth(t, p)
	heelCone, err := bevelgear.BuildHeelCone(t.Context(), doc, p)
	require.NoError(t, err)
	finalTooth, err := decad.Intersect(toeKeeper, heelCone).Do(t.Context())
	require.NoError(t, err)
	requireAnalyticTrim(t, finalTooth)

	turn, err := r3.Rotation(r3.NewVec(1, 0, 0), units.Radians(2*math.Pi/float64(p.Teeth)))
	require.NoError(t, err)
	secondTooth, err := decad.Copy(finalTooth).Place(decad.CopyTransform{Transform: turn}).Do(t.Context())
	require.NoError(t, err)
	blank, err := bevelgear.BuildBlank(t.Context(), doc, p)
	require.NoError(t, err)
	firstJoin, err := decad.Union(blank, finalTooth).Do(t.Context())
	require.NoError(t, err)
	joined, err := decad.Union(firstJoin, secondTooth).Do(t.Context())
	require.NoError(t, err)
	require.True(t, joined.IsSolid())
	require.NoError(t, heldcheck.Run(t.Context(), joined))
	mesh, err := joined.Tessellate(t.Context(), units.Millimeters(0.1),
		decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
	require.True(t, mesh.BoundaryVerified())
	require.True(t, mesh.VolumeVerified())
}

func TestRealEightToothFullPatternJoin(t *testing.T) {
	p := spiralDefaults()
	p.Teeth, p.MateTeeth, p.Samples = 8, 8, 5
	p.SpiralAngle = 0
	p.EnableBore = false
	doc := decad.New()
	joined, err := bevelgear.Build(t.Context(), doc, p)
	require.NoError(t, err)
	require.True(t, joined.IsSolid())
	require.Len(t, doc.Bodies(), 1)
	require.NoError(t, heldcheck.Run(t.Context(), joined))
	mesh, err := joined.Tessellate(t.Context(), units.Millimeters(0.1),
		decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
	require.True(t, mesh.BoundaryVerified())
	require.True(t, mesh.VolumeVerified())
	require.Equal(t, 2, meshEuler(mesh), "the unbored gear must have one closed outer shell")
}
