package hsw_test

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/features/hsw"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/stretchr/testify/require"
)

func TestDemoSketchesBoundsAndContainers(t *testing.T) {
	for name, p := range cases() {
		doc, d := build(t, p)
		require.NotEmpty(t, d.Sketches, name)
		for i, s := range d.Sketches {
			report := s.Verify(t.Context())
			require.True(t, report.Status == sketch.FullyConstrained, "%s: sketch %d: %s", name, i, report.Status)
			require.Zero(t, report.DOF, name)
			require.Zero(t, len(report.Redundant), name)
			require.Zero(t, len(report.Conflicts), name)
		}
		require.True(t, d.Plate.IsSolid(), name)
		box, err := d.Plate.Bounds()
		require.NoError(t, err, name)
		require.InDelta(t, hsw.KnobLength, box.Max.Z, 0.05, name)
		require.InDelta(t, -hsw.DefaultThickness, box.Min.Z, 0.05, name)
		require.NoError(t, doc.VerifyContainers().Err(), name)
	}
}

// The knobs seat in the wall without overlap, and pulling the part 0.5 mm makes each catch run into the wall's groove.
func TestKnobsSeatAndHold(t *testing.T) {
	for _, name := range []string{"default", "point top"} {
		doc, d := build(t, cases()[name])
		report, err := doc.Verify(t.Context())
		require.NoError(t, err, name)
		require.True(t, report.Status == decad.Sound, "%s: status %s", name, report.Status)
		require.Zero(t, len(report.Interferences), name)

		pull, err := r3.Translation(r3.Vec{Z: 0.5})
		require.NoError(t, err)
		_, err = decad.Transform(d.Wall, pull).Do(t.Context())
		require.NoError(t, err)
		report, err = doc.Verify(t.Context())
		require.NoError(t, err, name)
		require.NotZero(t, len(report.Interferences), "%s: nothing holds the part in the wall", name)
	}
}

func TestPlateCorners(t *testing.T) {
	_, d := build(t, hsw.DefaultParams())
	findings, err := cornercheck.Check(t.Context(), d.Plate, r3.Vec{Z: 1}, slotEnds(d.Centres))
	require.NoError(t, err)
	require.Empty(t, findings, cornercheck.Report(findings, 8))
}

func TestPlaceAndApplyRefuseNil(t *testing.T) {
	f, err := r3.NewFrame(r3.Vec{}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	require.NoError(t, err)
	_, err = hsw.Apply(t.Context(), decad.New(), hsw.DefaultParams(), f, nil)
	require.Error(t, err)
	_, err = hsw.Place(t.Context(), nil, hsw.DefaultParams(), f)
	require.Error(t, err)
	_, err = hsw.BuildDemo(t.Context(), decad.New(), hsw.DefaultParams(), 1)
	require.Error(t, err)
}

func TestPlaceOnAnotherFrame(t *testing.T) {
	// A frame on a vertical face: U along +Y, V up, so the knobs stand along +X.
	f, err := r3.NewFrame(r3.Vec{X: 5}, r3.Vec{Y: 1}, r3.Vec{Z: 1})
	require.NoError(t, err)
	p := hsw.DefaultParams()
	p.Count = 2
	k, err := hsw.Place(t.Context(), decad.New(), p, f)
	require.NoError(t, err)
	require.Len(t, k.Bodies, 2)
	for i, body := range k.Bodies {
		box, err := body.Bounds()
		require.NoError(t, err)
		require.InDelta(t, 5, box.Min.X, 0.05)
		require.InDelta(t, 5+hsw.KnobLength, box.Max.X, 0.05)
		require.InDelta(t, k.Centres[i].U, (box.Min.Y+box.Max.Y)/2, 0.05)
		require.InDelta(t, k.Centres[i].V, (box.Min.Z+box.Max.Z)/2, 0.05)
	}
}
