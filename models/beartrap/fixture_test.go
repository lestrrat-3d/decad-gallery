package beartrap

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestFixturePoses(t *testing.T) {
	for _, set := range []bool{false, true} {
		doc := decad.New()
		f := BuildFixture(t.Context(), doc, set)
		require.NoError(t, doc.VerifyContainers().Err())
		requireBoreFaces(t, f.Base, 5, r3.Vec{X: 1}, 4)
		findings, err := cornercheck.Check(t.Context(), f.Base, r3.Vec{Z: 1}, nil)
		require.NoError(t, err)
		require.Empty(t, findings, cornercheck.Report(findings, 8))
		base, err := f.Base.Tessellate(t.Context(), units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
		require.NoError(t, err)
		var jaws [2]*decad.Mesh
		for i, body := range f.Jaws {
			jaws[i], err = body.Tessellate(t.Context(), units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
			require.NoError(t, err)
		}
		for _, step := range []float64{.5, .25} {
			volume, gap, odd := fixtureColumns(base, jaws[1], step, 0)
			require.Zero(t, odd, "set %v grid %g: odd columns", set, step)
			require.InDelta(t, 0, volume, 1e-8, "set %v grid %g base overlap", set, step)
			if set {
				require.Greater(t, gap, .35)
			} else {
				require.LessOrEqual(t, gap, .3)
			}
			volume, gap, odd = fixtureColumns(jaws[0], jaws[1], step, 40)
			require.Zero(t, odd, "set %v grid %g jaw columns", set, step)
			require.InDelta(t, 0, volume, 1e-8, "set %v grid %g jaw overlap", set, step)
			require.GreaterOrEqual(t, gap, 8.0, "set %v grid %g sampled jaw gap", set, step)
		}
		for i, pin := range f.Pins {
			bounds, err := pin.Bounds()
			require.NoError(t, err)
			require.InDelta(t, 50, bounds.Max.X-bounds.Min.X, .01)
			require.InDelta(t, 9, bounds.Max.Y-bounds.Min.Y, .01)
			require.InDelta(t, []float64{-89, 39}[i], bounds.Min.X, .01)
			require.InDelta(t, 0, (bounds.Min.Y+bounds.Max.Y)/2, .01)
			require.InDelta(t, 32, (bounds.Min.Z+bounds.Max.Z)/2, .01)
			requireBoreFaces(t, pin, 4.5, r3.Vec{X: 1}, 1)
		}
		for i, collar := range f.Collars {
			bounds, err := collar.Bounds()
			require.NoError(t, err)
			require.InDelta(t, 10, bounds.Max.X-bounds.Min.X, .01)
			require.InDelta(t, 18, bounds.Max.Y-bounds.Min.Y, .01)
			requireBoreFaces(t, collar, 4.5, r3.Vec{X: 1}, 1)
			cm, err := collar.Tessellate(t.Context(), units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
			require.NoError(t, err)
			for j, jaw := range jaws {
				volume, _, odd := fixtureColumns(cm, jaw, .5, 0)
				require.Zero(t, odd, "set %v collar %d jaw %d columns", set, i, j)
				require.InDelta(t, 0, volume, 1e-8, "set %v collar %d jaw %d overlap", set, i, j)
			}
		}
		// The two collar pairs lie outside the support faces with a 0.35 mm gap.
		for i, want := range []float64{-88.1, -49.9, 39.9, 78.1} {
			bounds, err := f.Collars[i].Bounds()
			require.NoError(t, err)
			require.InDelta(t, want, bounds.Min.X, .01)
		}
	}
}
