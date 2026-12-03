package disclockcoupon_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/decad-gallery/models/disclockcoupon"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestSidebarSeatsOnlyAtTheGate(t *testing.T) {
	ctx := t.Context()
	// The gate cut carries a certified facet bound into the interference measurement.
	doc := decad.New(decad.WithChainTolerance(units.Millimeters(0.005)))
	cell, err := disclockcoupon.BuildCell(ctx, doc)
	require.NoError(t, err)
	require.NoError(t, doc.VerifyContainers().Err())

	push, err := r3.Translation(r3.Vec{X: -4})
	require.NoError(t, err)
	seated, err := decad.Transform(cell.Bar, push).Do(ctx)
	require.NoError(t, err)
	_, err = doc.IntersectionVolume(ctx, cell.Disc, seated)
	var empty *decad.BooleanError
	require.ErrorAs(t, err, &empty)
	require.Equal(t, decad.BooleanEmpty, empty.Code)

	wrong, err := r3.Rotation(r3.Vec{Z: 1}, units.Degrees(25))
	require.NoError(t, err)
	misaligned, err := decad.Transform(cell.Disc, wrong).Do(ctx)
	require.NoError(t, err)
	overlap, err := doc.IntersectionVolume(ctx, misaligned, seated)
	require.NoError(t, err)
	require.Greater(t, overlap.Value.Base(), overlap.Bound.Base())
}

func TestOneDiscFixture(t *testing.T) {
	doc := disclockcoupon.NewDocument()
	kit, err := disclockcoupon.Build(t.Context(), doc, disclockcoupon.DefaultParams())
	require.NoError(t, err)
	require.Len(t, kit.Discs, 1)
	require.NoError(t, doc.VerifyContainers().Err())
	checkSeat(t, doc, kit, 90, []float64{55}, true)
	checkSeat(t, doc, kit, 70, []float64{55}, false)
	checkSeat(t, doc, kit, 90, []float64{80}, false)

	// The spare dial sits beside the fixture. Install it with its notch at the release angle.
	install, err := r3.Translation(r3.Vec{X: -55})
	require.NoError(t, err)
	wrongDial, err := install.Then(rotate(t, 90))
	require.NoError(t, err)
	require.Equal(t, decad.ContactSeparated,
		contact(t, doc, kit.WrongDial.Body, kit.DrivePin.Body, wrongDial, rotate(t, 115)))
	require.Equal(t, decad.ContactOverlapping,
		contact(t, doc, kit.WrongDial.Body, kit.DrivePin.Body, wrongDial, rotate(t, 90)))
}

func TestThreeDiscsDriveAndReset(t *testing.T) {
	doc := disclockcoupon.NewDocument()
	p := disclockcoupon.DefaultParams()
	p.Discs = 3
	kit, err := disclockcoupon.Build(t.Context(), doc, p)
	require.NoError(t, err)
	require.Len(t, kit.Discs, 3)
	require.NoError(t, doc.VerifyContainers().Err())
	checkSeat(t, doc, kit, 90, []float64{30, 55, 80}, true)
	for i := range kit.Discs {
		angles := []float64{30, 55, 80}
		angles[i] -= 25
		checkSeat(t, doc, kit, 90, angles, false)
	}

	limits := []float64{60, 35, 10}
	for i, disc := range kit.Discs {
		for _, step := range []struct {
			angle, discAngle float64
		}{
			{-3, 0},
			{limits[i] - 2, 0},
			{90, 92 - limits[i]},
			{89 - limits[i], 92 - limits[i]},
			{-3, 0},
		} {
			got := contact(t, doc, disc.Body, kit.DrivePin.Body,
				rotate(t, step.discAngle), rotate(t, step.angle))
			require.Equal(t, decad.ContactSeparated, got, "%s, dial %g°, disc %g°", disc.Name, step.angle, step.discAngle)
		}
		for _, blocked := range []float64{-9, limits[i] + 4} {
			got := contact(t, doc, disc.Body, kit.DrivePin.Body, r3.Identity(), rotate(t, blocked))
			require.Equal(t, decad.ContactOverlapping, got, "%s fails to constrain the pin at %g°", disc.Name, blocked)
		}
	}
}

func TestFixtureFitsAtTheNominalLimits(t *testing.T) {
	p := disclockcoupon.DefaultParams()
	p.Discs = 3
	p.RadialFit, p.AxialFit, p.SidebarFit = 0.7, 0.6, 0.75
	doc := disclockcoupon.NewDocument()
	kit, err := disclockcoupon.Build(t.Context(), doc, p)
	require.NoError(t, err)
	for _, angle := range []float64{0, 90, 180, 270} {
		a := angle * math.Pi / 180
		drift, err := r3.Translation(r3.Vec{X: 0.7 * math.Cos(a), Y: 0.7 * math.Sin(a), Z: 0.6})
		require.NoError(t, err)
		for i, advance := range []float64{30, 55, 80} {
			pose, err := rotate(t, advance+1.5).Then(drift)
			require.NoError(t, err)
			require.Equal(t, decad.ContactSeparated,
				contact(t, doc, kit.Discs[i].Body, kit.Sidebar.Body, pose, retract(t, -0.75)))
		}
	}
}

func TestPrintedCorners(t *testing.T) {
	doc := disclockcoupon.NewDocument()
	p := disclockcoupon.DefaultParams()
	p.Discs = 3
	p.RadialFit, p.AxialFit, p.SidebarFit, p.GateLead = 0.4, 0.4, 0.45, 0.4
	kit, err := disclockcoupon.Build(t.Context(), doc, p)
	require.NoError(t, err)
	for _, part := range kit.Parts {
		if part.Name == kit.Pilot.Name || part.Name == kit.DrivePin.Name {
			continue
		}
		axis := r3.Vec{Z: 1}
		if part.Name == kit.Sidebar.Name {
			axis = r3.Vec{Y: 1}
		}
		findings, err := cornercheck.Check(t.Context(), part.Body, axis, nil)
		require.NoError(t, err, "%s", part.Name)
		require.Empty(t, findings, "%s", part.Name)
	}
}

func TestCodeMarksPassThroughEachPart(t *testing.T) {
	p := disclockcoupon.DefaultParams()
	p.Discs = 3
	doc := disclockcoupon.NewDocument()
	kit, err := disclockcoupon.Build(t.Context(), doc, p)
	require.NoError(t, err)
	for i, part := range kit.Discs {
		checkMarks(t, doc, part, 135, 0, i+1, 3)
	}
	checkMarks(t, doc, kit.Dial, 125, 0, 1, 2)
	checkMarks(t, doc, kit.WrongDial, 125, 55, 2, 2)
}
