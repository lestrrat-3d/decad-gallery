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
	ctx := t.Context()
	m := func(body *decad.Body, pose r3.Transform) *decad.Body {
		copyBody, err := decad.Copy(body).Do(ctx)
		require.NoError(t, err)
		moved, err := decad.Transform(copyBody, pose).Do(ctx)
		require.NoError(t, err)
		return moved
	}
	measured, err := doc.IntersectionVolume(ctx, m(a, poseA), m(b, poseB))
	var empty *decad.BooleanError
	if errors.As(err, &empty) && empty.Code == decad.BooleanEmpty {
		return decad.ContactSeparated
	}
	require.NoError(t, err)
	require.Greater(t, measured.Value.Base(), measured.Bound.Base())
	return decad.ContactOverlapping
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

func checkMarks(t *testing.T, doc *decad.Document, part disclockcoupon.Part, start, offset float64, count, sites int) {
	t.Helper()
	bounds, err := part.Body.Bounds()
	require.NoError(t, err)
	for i := range sites {
		phi := (start + 25*float64(i)) * math.Pi / 180
		at := r3.Vec{X: offset + 7.5*math.Cos(phi), Y: 7.5 * math.Sin(phi), Z: bounds.Min.Z - 1}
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
