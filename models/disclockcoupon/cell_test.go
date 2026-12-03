package disclockcoupon_test

// CI: isolated-tests

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/decad-gallery/models/disclockcoupon"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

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

func TestRunnerPreventsTiltedRelease(t *testing.T) {
	for _, tc := range []struct {
		discs int
		tilt  float64
	}{
		{1, 14}, {1, 16}, {3, 8.5},
	} {
		p := disclockcoupon.DefaultParams()
		p.Discs = tc.discs
		doc := disclockcoupon.NewDocument()
		kit, err := disclockcoupon.Build(t.Context(), doc, p)
		require.NoError(t, err)
		// Reproduce a grip pressed inward while the bar meets the first wrong rim.
		pivot := r3.Vec{X: 19.1, Z: 11.15}
		pitch, err := r3.RotationAround(pivot, r3.Vec{Y: 1}, units.Degrees(-tc.tilt))
		require.NoError(t, err)
		// These include the floor and ceiling positions allowed by the upright runner.
		for _, lift := range []float64{-0.35, 0, 0.275, 0.55} {
			push, err := r3.Translation(r3.Vec{X: -1.05, Z: lift})
			require.NoError(t, err)
			pose, err := pitch.Then(push)
			require.NoError(t, err)
			require.True(t, runnerCollisionWitness(t, doc, kit, pose),
				"runner must restrain %g° tilt and %.2f lift in the %d-disc fixture", tc.tilt, lift, tc.discs)
		}
	}
}

func TestAssemblyClearanceAndStops(t *testing.T) {
	for i, radial := range []float64{0.4, 0.5, 0.6, 0.7} {
		p := disclockcoupon.DefaultParams()
		p.RadialFit = radial
		p.AxialFit = []float64{0.4, 0.5, 0.6, 0.5}[i]
		p.SidebarFit = []float64{0.45, 0.6, 0.75, 0.6}[i]
		doc := disclockcoupon.NewDocument()
		kit, err := disclockcoupon.Build(t.Context(), doc, p)
		require.NoError(t, err)
		disc := kit.Discs[0].Body
		guide := kit.Guides[0].Body
		checkAssemblyPartFits(t, doc, kit, p)
		checkRunnerClearances(t, kit, p.SidebarFit)
		displacement, err := r3.Translation(r3.Vec{Y: p.RadialFit - 0.02})
		require.NoError(t, err)
		require.Equal(t, decad.ContactSeparated, contact(t, doc, disc, kit.Pilot.Body, displacement, r3.Identity()))
		checkGuideRadius(t, guide, 18+p.RadialFit)
	}
}

func TestThreeDiscSidebarClearances(t *testing.T) {
	for _, fit := range []float64{0.45, 0.60, 0.75} {
		t.Run(fmt.Sprintf("%.2f_mm", fit), func(t *testing.T) {
			p := disclockcoupon.DefaultParams()
			p.Discs = 3
			p.SidebarFit = fit
			doc := disclockcoupon.NewDocument()
			kit, err := disclockcoupon.Build(t.Context(), doc, p)
			require.NoError(t, err)
			bar, err := kit.Sidebar.Body.Bounds()
			require.NoError(t, err)
			for _, guide := range kit.Guides {
				checkChannelWalls(t, guide, bar, fit)
			}
			var separators int
			for _, part := range kit.Parts {
				if strings.HasPrefix(part.Name, "Separator ") {
					separators++
					checkChannelWalls(t, part, bar, fit)
				}
			}
			require.Equal(t, 2, separators)

			// Turning a dial 90° to release maps its local X across the notch to Y across the sidebar.
			for _, dial := range []struct {
				part    disclockcoupon.Part
				centerX float64
			}{{kit.Dial, 0}, {kit.WrongDial, 55}} {
				minX, maxX := channelWallPositions(dial.part, r3.Vec{X: 1})
				require.InDelta(t, fit, bar.Min.Y-(minX-dial.centerX), 0.004, "%s notch clearance on negative Y", dial.part.Name)
				require.InDelta(t, fit, (maxX-dial.centerX)-bar.Max.Y, 0.004, "%s notch clearance on positive Y", dial.part.Name)
			}
		})
	}
}

func TestPilotSleeveClearsDrivePin(t *testing.T) {
	doc := disclockcoupon.NewDocument()
	kit, err := disclockcoupon.Build(t.Context(), doc, disclockcoupon.DefaultParams())
	require.NoError(t, err)
	checkPilotSleeve(t, doc, kit)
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
		checkMarks(t, doc, part, 135, 7.5, 0, i+1, 3)
	}
	checkMarks(t, doc, kit.Dial, 125, 12, 0, 1, 2)
	checkMarks(t, doc, kit.WrongDial, 125, 12, 55, 2, 2)
}
