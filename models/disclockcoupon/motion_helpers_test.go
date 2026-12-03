package disclockcoupon_test

import (
	"errors"
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/fastenertool"
	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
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
	read := func(body *decad.Body) meshgap.Mesh {
		mesh, err := body.Tessellate(t.Context(), units.Millimeters(0.01), decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err)
		prepared, err := meshgap.New(mesh.Vertices(), mesh.Triangles(), mesh.Bound().Base())
		require.NoError(t, err)
		return prepared
	}
	bound, adequate, err := read(a).Exceeds(read(b), want)
	require.NoError(t, err)
	require.True(t, adequate, "proven gap %.4f mm, need %.4f mm", bound, want)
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
