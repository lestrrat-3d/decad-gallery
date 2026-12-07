package disclockcoupon_test

import (
	"errors"
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/fastenertool"
	"github.com/lestrrat-3d/decad-gallery/models/disclockcoupon"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func rotate(t *testing.T, angle float64) r3.Transform {
	t.Helper()
	pose, err := r3.Rotation(r3.Vec{Z: 1}, units.Degrees(angle))
	require.NoError(t, err)
	return pose
}

func retract(t *testing.T, side float64) r3.Transform {
	t.Helper()
	pose, err := r3.Translation(r3.Vec{X: -4, Y: side})
	require.NoError(t, err)
	return pose
}

func contact(t *testing.T, doc *decad.Document, a, b *decad.Body, poseA, poseB r3.Transform) decad.ContactRelation {
	t.Helper()
	measured, err := intersect(t, doc, a, b, poseA, poseB)
	var empty *decad.BooleanError
	if errors.As(err, &empty) && empty.Code == decad.BooleanEmpty {
		return decad.ContactSeparated
	}
	require.NoError(t, err)
	require.Greater(t, measured.Value.Base(), measured.Bound.Base())
	return decad.ContactOverlapping
}

func intersect(t *testing.T, doc *decad.Document, a, b *decad.Body, poseA, poseB r3.Transform) (decad.Measurement, error) {
	t.Helper()
	ctx := t.Context()
	m := func(body *decad.Body, pose r3.Transform) *decad.Body {
		copyBody, err := decad.Copy(body).Do(ctx)
		require.NoError(t, err)
		moved, err := decad.Transform(copyBody, pose).Do(ctx)
		require.NoError(t, err)
		return moved
	}
	return doc.IntersectionVolume(ctx, m(a, poseA), m(b, poseB))
}

func checkSeat(t *testing.T, doc *decad.Document, kit *disclockcoupon.Kit, dialAngle float64, discAngles []float64, want bool) {
	t.Helper()
	target := retract(t, 0)
	dial := contact(t, doc, kit.Dial.Body, kit.Sidebar.Body, rotate(t, dialAngle), target)
	require.Contains(t, []decad.ContactRelation{decad.ContactSeparated, decad.ContactOverlapping}, dial)
	clear := dial == decad.ContactSeparated
	for i, disc := range kit.Discs {
		rel := contact(t, doc, disc.Body, kit.Sidebar.Body, rotate(t, discAngles[i]), target)
		require.Contains(t, []decad.ContactRelation{decad.ContactSeparated, decad.ContactOverlapping}, rel)
		clear = clear && rel == decad.ContactSeparated
	}
	require.Equal(t, want, clear, "dial %g°, discs %v", dialAngle, discAngles)
}

func checkMarks(t *testing.T, doc *decad.Document, part disclockcoupon.Part, start, radius, offset float64, count, sites int) {
	t.Helper()
	bounds, err := part.Body.Bounds()
	require.NoError(t, err)
	for i := range sites {
		phi := (start + 25*float64(i)) * math.Pi / 180
		at := r3.Vec{X: offset + radius*math.Cos(phi), Y: radius * math.Sin(phi), Z: bounds.Min.Z - 1}
		frame, err := r3.NewFrame(at, r3.Vec{X: 1}, r3.Vec{Y: 1})
		require.NoError(t, err)
		pin, _, err := fastenertool.Cylinder(t.Context(), doc, frame, 0.4, bounds.Max.Z-bounds.Min.Z+2)
		require.NoError(t, err)
		want := decad.ContactOverlapping
		if i < count {
			want = decad.ContactSeparated
		}
		require.Equal(t, want, contact(t, doc, part.Body, pin, r3.Identity(), r3.Identity()), "%s mark %d", part.Name, i+1)
	}
}

func checkAssemblyPartFits(t *testing.T, doc *decad.Document, kit *disclockcoupon.Kit, p disclockcoupon.Params) {
	t.Helper()
	identity := r3.Identity()
	require.NoError(t, doc.VerifyContainers().Err())
	containers := map[string]int{}
	for _, container := range doc.Root().Children() {
		containers[container.Name()] = len(container.Bodies())
	}
	require.Equal(t, map[string]int{
		"Base": 1, "Stops": 2, "Guides": 1, "Discs": 1, "Thrust washers": 1,
		"Timing dials": 2, "Sidebars": 1, "Steel pins": 2,
	}, containers)

	disc, guide := kit.Discs[0].Body, kit.Guides[0].Body
	checkGap(t, disc, guide, p.RadialFit-0.025)
	checkGap(t, disc, kit.Pilot.Body, 0.77)
	checkGap(t, disc, kit.Capture.Body, p.AxialFit-0.025)
	checkGap(t, disc, kit.Top.Body, p.AxialFit-0.025)
	for _, body := range []*decad.Body{guide, kit.Pilot.Body, kit.Capture.Body, kit.Top.Body} {
		require.Equal(t, decad.ContactSeparated, contact(t, doc, body, disc, identity, identity))
	}
	for _, x := range []float64{-0.05, -2, -3.95} {
		stroke, err := r3.Translation(r3.Vec{X: x})
		require.NoError(t, err)
		for _, part := range []disclockcoupon.Part{kit.Base, kit.Capture, kit.Top, kit.Guides[0]} {
			require.Equal(t, decad.ContactSeparated, contact(t, doc, part.Body, kit.Sidebar.Body, identity, stroke),
				"%s at sidebar displacement %.2f", part.Name, x)
		}
	}
	for _, x := range []float64{0.25, -4.25} {
		overrun, err := r3.Translation(r3.Vec{X: x})
		require.NoError(t, err)
		require.Equal(t, decad.ContactOverlapping, contact(t, doc, kit.Top.Body, kit.Sidebar.Body, identity, overrun))
	}
}

func checkGap(t *testing.T, a, b *decad.Body, want float64) {
	t.Helper()
	read := func(body *decad.Body) *decad.MeshSurface {
		mesh, err := body.Tessellate(t.Context(), units.Millimeters(0.01), decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err)
		prepared, err := decad.NewMeshSurface(t.Context(), mesh)
		require.NoError(t, err)
		return prepared
	}
	sa, sb := read(a), read(b)
	adequate, err := sa.ProveFartherThan(t.Context(), sb, units.Millimeters(want))
	require.NoError(t, err)
	if adequate {
		return
	}
	// Read the gap only on failure: Distance visits every tying pair, ProveFartherThan stops early.
	d, err := sa.Distance(t.Context(), sb)
	require.NoError(t, err)
	require.Failf(t, "gap too small", "proven gap %.4f mm, need %.4f mm", d.Lower().Base(), want)
}

func checkGuideRadius(t *testing.T, guide *decad.Body, want float64) {
	t.Helper()
	radius := 0.0
	for _, face := range guide.Faces() {
		if cylinder, ok := face.Surface().(decad.Cylinder); ok && cylinder.Radius.Base() > 10 &&
			cylinder.Radius.Base() < 25 {
			radius = cylinder.Radius.Base()
		}
	}
	require.InDelta(t, want, radius, 0.002, "guide bore radius")
}

func checkRunnerClearances(t *testing.T, kit *disclockcoupon.Kit, side float64) {
	t.Helper()
	bar, err := kit.Sidebar.Body.Bounds()
	require.NoError(t, err)
	roof, err := kit.Capture.Body.Bounds()
	require.NoError(t, err)
	floorZ := horizontalRunnerDatum(t, kit.Base, 0.05, bar.Min.Z)
	footTop := horizontalRunnerDatum(t, kit.Sidebar, bar.Min.Z+0.05, roof.Min.Z)
	floorGap := bar.Min.Z - floorZ
	roofGap := roof.Min.Z - footTop
	require.InDelta(t, 0.35, floorGap, 0.004, "runner gap above groove floor")
	require.InDelta(t, 0.55, roofGap, 0.004, "runner gap below the cover")
	require.LessOrEqual(t, math.Atan2(floorGap+roofGap, bar.Max.X-bar.Min.X)*180/math.Pi, 2.30, "runner pitch")
	checkChannelWalls(t, kit.Base, bar, 0.80)
	checkChannelWalls(t, kit.Capture, bar, side)
	checkChannelWalls(t, kit.Top, bar, side)
	for _, guide := range kit.Guides {
		checkChannelWalls(t, guide, bar, side)
	}
}

func horizontalRunnerDatum(t *testing.T, part disclockcoupon.Part, lo, hi float64) float64 {
	t.Helper()
	var levels []float64
	for _, face := range part.Body.Faces() {
		plane, ok := face.Surface().(decad.Plane)
		if !ok || math.Abs(plane.Frame.N().Z) < 0.999 {
			continue
		}
		z := plane.Frame.Origin().Z
		if z <= lo || z >= hi {
			continue
		}
		for _, edge := range face.Edges() {
			if edge.Start().Position().Value.X > 30 || edge.End().Position().Value.X > 30 {
				levels = append(levels, z)
				break
			}
		}
	}
	require.NotEmpty(t, levels, "%s has no runner bearing plane in %.2f–%.2f", part.Name, lo, hi)
	for _, level := range levels[1:] {
		require.InDelta(t, levels[0], level, 0.001, "%s runner bearing plane height", part.Name)
	}
	return levels[0]
}

func checkChannelWalls(t *testing.T, part disclockcoupon.Part, bar decad.Box, gap float64) {
	t.Helper()
	minY, maxY := channelWallPositions(part, r3.Vec{Y: 1})
	require.InDelta(t, gap, bar.Min.Y-minY, 0.004, "%s clearance on negative Y", part.Name)
	require.InDelta(t, gap, maxY-bar.Max.Y, 0.004, "%s clearance on positive Y", part.Name)
}

func channelWallPositions(part disclockcoupon.Part, across r3.Vec) (float64, float64) {
	minWall, maxWall := math.Inf(1), math.Inf(-1)
	for _, face := range part.Body.Faces() {
		plane, ok := face.Surface().(decad.Plane)
		if !ok || math.Abs(plane.Frame.N().Dot(across)) < 0.999 {
			continue
		}
		wall := plane.Frame.Origin().Dot(across)
		minWall, maxWall = math.Min(minWall, wall), math.Max(maxWall, wall)
	}
	return minWall, maxWall
}

func checkPilotSleeve(t *testing.T, doc *decad.Document, kit *disclockcoupon.Kit) {
	t.Helper()
	bounds, err := kit.Dial.Body.Bounds()
	require.NoError(t, err)
	frame, err := r3.NewFrame(r3.Vec{Z: bounds.Max.Z + 0.20}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	require.NoError(t, err)
	envelope, _, err := fastenertool.Cylinder(t.Context(), doc, frame, 4.25, 4)
	require.NoError(t, err)
	checkGap(t, envelope, kit.DrivePin.Body, 0.70)
	for _, angle := range []float64{-5, 0, 45, 90, 115} {
		require.Equal(t, decad.ContactSeparated,
			contact(t, doc, envelope, kit.DrivePin.Body, r3.Identity(), rotate(t, angle)))
	}
}

func runnerCollisionWitness(t *testing.T, doc *decad.Document, kit *disclockcoupon.Kit, pose r3.Transform) bool {
	t.Helper()
	for _, fixed := range []disclockcoupon.Part{kit.Base, kit.Capture} {
		measured, err := intersect(t, doc, fixed.Body, kit.Sidebar.Body, r3.Identity(), pose)
		if err == nil && measured.Value.Base() > measured.Bound.Base() {
			return true
		}
		t.Logf("%s overlap %.4f with bound %.4f, err %v", fixed.Name, measured.Value.Base(), measured.Bound.Base(), err)
	}
	return false
}
