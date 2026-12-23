package bevelgear_test

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/decad-gallery/models/bevelgear"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// The real-body checks are slow, so run them one at a time:
//
//	go test ./models/bevelgear -run '^TestRealEightToothFullPatternJoin$' -timeout 5m
//	go test ./models/bevelgear -run '^TestJoinedEightToothPairThroughBore$' -timeout 10m
//	go test ./models/bevelgear -run '^TestSourceDefaultSpiralPair$' -timeout 15m
//	go test ./models/bevelgear -run '^TestSourceSixteenTwelveStraightPair$' -timeout 15m
//	go test ./models/bevelgear -run '^TestSourceSixteenTwelveStraightPairAutoBore$' -timeout 18m
//	go test ./models/bevelgear -run '^TestSourceThirtyTwoSixteenStraightPair$' -timeout 18m
//	go test ./models/bevelgear -run '^TestSourceFourFourStraightMember$' -timeout 5m
//	go test ./models/bevelgear -run '^TestSourceFourFourStraightMemberAutoBore$' -timeout 5m
//	go test ./models/bevelgear -run '^TestSourceFourFourStraightPairAutoBore$' -timeout 18m
//
// They check a closed outer shell before the bore, two placed solids with through-holes
// afterward, and VerifyAll for each member. The pair tests check both 16/12 members
// (Module 4, 90° shaft angle, 15 flank samples, the source-order tooth variadic
// decad.Union before each optional bore) without rebuilding them in separate member
// tests. The 4/4 case is the smallest virtual tooth count in the source's solid table
// and covers both automatic bores. The source-default 31/31 spiral pair patterns 31
// trimmed teeth per member, joins each to its blank, cuts both 7.75 mm bores, and
// passes both placed bodies through VerifyAll at 0.1 mm.

func TestBuildRejectsUnverifiedFullPatternCaseBeforeAddingBodies(t *testing.T) {
	p := spiralDefaults()
	p.Samples = 14
	doc := decad.New()
	_, err := bevelgear.Build(t.Context(), doc, p)
	require.ErrorContains(t, err, "15 flank samples")
	require.Empty(t, doc.Bodies())
}

func TestSourceFourFourStraightMember(t *testing.T) {
	p := spiralDefaults()
	p.Module = 4
	p.Teeth, p.MateTeeth = 4, 4
	p.SpiralAngle = 0
	p.EnableBore = false
	doc := decad.New()
	gear, err := bevelgear.Build(t.Context(), doc, p)
	require.NoError(t, err)
	require.Len(t, doc.Bodies(), 1)
	require.True(t, gear.IsSolid())
	require.NoError(t, heldcheck.Run(t.Context(), gear))
	mesh, err := gear.Tessellate(t.Context(), units.Millimeters(0.1),
		decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
	require.True(t, mesh.BoundaryVerified())
	require.True(t, mesh.VolumeVerified())
	require.Equal(t, 2, meshEuler(mesh), "the unbored member has one closed outer shell")
}

func TestSourceFourFourStraightMemberAutoBore(t *testing.T) {
	p := spiralDefaults()
	p.Module = 4
	p.Teeth, p.MateTeeth = 4, 4
	p.SpiralAngle = 0
	doc := decad.New()
	gear, err := bevelgear.Build(t.Context(), doc, p)
	require.NoError(t, err)
	require.Len(t, doc.Bodies(), 1)
	require.True(t, gear.IsSolid())
	require.NoError(t, heldcheck.Run(t.Context(), gear))
	mesh, err := gear.Tessellate(t.Context(), units.Millimeters(0.1),
		decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
	require.True(t, mesh.BoundaryVerified())
	require.True(t, mesh.VolumeVerified())
	require.Equal(t, 0, meshEuler(mesh), "the automatic bore pierces the member")
}

// The 4/4 pair is the smallest straight pair with both automatic bores, so one build checks both the
// members and where the pair puts them. Both blanks revolve from one sketch in "Pair". Each member draws its
// tooth, cone and bore sketches in its own container, lands there, keeps the volume it had before, and is a
// verified solid with one through-hole.
func TestSourceFourFourStraightPairAutoBore(t *testing.T) {
	p := spiralDefaults()
	p.Module = 4
	p.Teeth, p.MateTeeth = 4, 4
	p.SpiralAngle = 0
	doc := decad.New()
	pair, err := bevelgear.BuildPair(t.Context(), doc, p)
	require.NoError(t, err)
	require.Len(t, doc.Bodies(), 2)

	require.Equal(t, []string{"Pair"}, children(doc.Root()))
	pairContainer := doc.Root().Children()[0]
	require.Equal(t, []string{"Driving Gear", "Pinion Gear"}, children(pairContainer))
	require.Equal(t, "Pair/Driving Gear", containerPath(t, doc, pair.Driving))
	require.Equal(t, "Pair/Pinion Gear", containerPath(t, doc, pair.Pinion))
	require.Empty(t, doc.Root().Bodies())
	require.Empty(t, pairContainer.Bodies())
	require.Len(t, pairContainer.Sketches(), 1, "both blanks are revolved from one shared sketch")
	for _, member := range pairContainer.Children() {
		require.Len(t, member.Bodies(), 1, member.Name())
		// tooth, toe cone, heel cone and bore; the blank is in the shared sketch of "Pair"
		require.Len(t, member.Sketches(), 4, member.Name())
	}

	for name, gear := range map[string]*decad.Body{"driving": pair.Driving, "pinion": pair.Pinion} {
		volume, bound := volumeOf(t, gear)
		require.InDelta(t, 583.199708659, volume, 1e-6+bound, name)
		require.True(t, gear.IsSolid(), name)
		require.NoError(t, heldcheck.Run(t.Context(), gear))
		mesh, err := gear.Tessellate(t.Context(), units.Millimeters(0.1),
			decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err, name)
		require.True(t, mesh.BoundaryVerified(), name)
		require.True(t, mesh.VolumeVerified(), name)
		require.Equal(t, 0, meshEuler(mesh), "%s has one through-hole", name)
	}
}

func TestSourceSixteenTwelveStraightPair(t *testing.T) {
	p := spiralDefaults()
	p.Module = 4
	p.Teeth, p.MateTeeth = 16, 12
	p.SpiralAngle = 0
	p.EnableBore = false
	doc := decad.New()
	pair, err := bevelgear.BuildPair(t.Context(), doc, p)
	require.NoError(t, err)
	require.Len(t, doc.Bodies(), 2)
	for name, gear := range map[string]*decad.Body{"driving": pair.Driving, "pinion": pair.Pinion} {
		require.True(t, gear.IsSolid(), name)
		require.NoError(t, heldcheck.Run(t.Context(), gear))
		mesh, err := gear.Tessellate(t.Context(), units.Millimeters(0.1),
			decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err, name)
		require.True(t, mesh.BoundaryVerified(), name)
		require.True(t, mesh.VolumeVerified(), name)
		require.Equal(t, 2, meshEuler(mesh), "%s has one closed outer shell", name)
	}
}

func TestSourceThirtyTwoSixteenStraightPair(t *testing.T) {
	p := spiralDefaults()
	p.Module = 4
	p.Teeth, p.MateTeeth = 32, 16
	p.SpiralAngle = 0
	p.EnableBore = false
	doc := decad.New()
	pair, err := bevelgear.BuildPair(t.Context(), doc, p)
	require.NoError(t, err)
	require.Len(t, doc.Bodies(), 2)
	for name, gear := range map[string]*decad.Body{"driving": pair.Driving, "pinion": pair.Pinion} {
		require.True(t, gear.IsSolid(), name)
		require.NoError(t, heldcheck.Run(t.Context(), gear))
		mesh, err := gear.Tessellate(t.Context(), units.Millimeters(0.1),
			decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err, name)
		require.True(t, mesh.BoundaryVerified(), name)
		require.True(t, mesh.VolumeVerified(), name)
		require.Equal(t, 2, meshEuler(mesh), "%s has one closed outer shell", name)
	}
}

func TestSourceSixteenTwelveStraightPairAutoBore(t *testing.T) {
	p := spiralDefaults()
	p.Module = 4
	p.Teeth, p.MateTeeth = 16, 12
	p.SpiralAngle = 0
	doc := decad.New()
	pair, err := bevelgear.BuildPair(t.Context(), doc, p)
	require.NoError(t, err)
	require.Len(t, doc.Bodies(), 2)
	for name, gear := range map[string]*decad.Body{"driving": pair.Driving, "pinion": pair.Pinion} {
		require.True(t, gear.IsSolid(), name)
		require.NoError(t, heldcheck.Run(t.Context(), gear))
		mesh, err := gear.Tessellate(t.Context(), units.Millimeters(0.1),
			decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err, name)
		require.True(t, mesh.BoundaryVerified(), name)
		require.True(t, mesh.VolumeVerified(), name)
		require.Equal(t, 0, meshEuler(mesh), "%s has one through-hole", name)
	}
}
