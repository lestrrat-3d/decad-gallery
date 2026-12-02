package meshgap_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// A rotated mesh answers every query as a mesh built from the rotated vertices does.
func TestRotatedMatchesRebuiltMesh(t *testing.T) {
	axis := r3.Vec{X: 1, Y: 2, Z: -0.5}
	vs, fs := cubeSurface(r3.Vec{X: 1.5, Y: 0.4, Z: -0.7}, 2, 6)
	ovs, ofs := cubeSurface(r3.Vec{X: 6.2, Y: 1.1, Z: 0.3}, 2, 5)
	base, err := meshgap.New(vs, fs, 0.01)
	require.NoError(t, err)
	other, err := meshgap.New(ovs, ofs, 0.02)
	require.NoError(t, err)
	for _, angle := range []float64{0, 0.3, 1.1, math.Pi / 2, 2.9, -0.8} {
		rotated, err := base.Rotated(axis, angle)
		require.NoError(t, err)
		rebuilt, err := meshgap.New(rotateAbout(axis, angle, vs), fs, 0.01)
		require.NoError(t, err)
		require.InDelta(t, base.Bound(), rotated.Bound(), 0)
		lo, hi := rotated.Bounds()
		wlo, whi := rebuilt.Bounds()
		require.InDelta(t, wlo.X, lo.X, 1e-12)
		require.InDelta(t, wlo.Y, lo.Y, 1e-12)
		require.InDelta(t, wlo.Z, lo.Z, 1e-12)
		require.InDelta(t, whi.X, hi.X, 1e-12)
		require.InDelta(t, whi.Y, hi.Y, 1e-12)
		require.InDelta(t, whi.Z, hi.Z, 1e-12)
		for _, clearance := range []float64{0, 0.5, 2, 20} {
			gotGap, got, err := rotated.Exceeds(other, clearance)
			require.NoError(t, err)
			wantGap, want, err := rebuilt.Exceeds(other, clearance)
			require.NoError(t, err)
			require.Equal(t, want, got, "angle %g clearance %g", angle, clearance)
			if got {
				require.InDelta(t, wantGap, gotGap, 1e-9, "angle %g clearance %g", angle, clearance)
			}
			gotClear, err := rotated.ExceedsClearance(other, clearance)
			require.NoError(t, err)
			wantClear, err := rebuilt.ExceedsClearance(other, clearance)
			require.NoError(t, err)
			require.Equal(t, wantClear, gotClear, "angle %g clearance %g", angle, clearance)
		}
		p := r3.Vec{X: 0.3, Y: -4, Z: 2.2}
		gotDist, err := rotated.PointDistance(p)
		require.NoError(t, err)
		wantDist, err := rebuilt.PointDistance(p)
		require.NoError(t, err)
		require.InDelta(t, wantDist, gotDist, 1e-9)
	}
}

// Rotating about an axis through the origin keeps every distance to the origin, so the distance of the rotated mesh
// to the origin does not change.
func TestRotatedKeepsOriginDistance(t *testing.T) {
	vs, fs := cubeSurface(r3.Vec{X: 5, Y: 3, Z: -4}, 1.5, 4)
	base, err := meshgap.New(vs, fs, 0.01)
	require.NoError(t, err)
	want, err := base.PointDistance(r3.Vec{})
	require.NoError(t, err)
	for _, angle := range []float64{0.4, 1.3, 3.0} {
		rotated, err := base.Rotated(r3.Vec{Z: 1}, angle)
		require.NoError(t, err)
		got, err := rotated.PointDistance(r3.Vec{})
		require.NoError(t, err)
		require.InDelta(t, want, got, 1e-9)
	}
}

func TestRotatedRejectsBadInput(t *testing.T) {
	vs, fs := cubeSurface(r3.Vec{}, 1, 1)
	base, err := meshgap.New(vs, fs, 0)
	require.NoError(t, err)
	_, err = base.Rotated(r3.Vec{}, 0.1)
	require.Error(t, err)
	_, err = base.Rotated(r3.Vec{X: math.NaN(), Y: 1}, 0.1)
	require.Error(t, err)
	_, err = base.Rotated(r3.Vec{Z: 1}, math.Inf(1))
	require.Error(t, err)
	_, err = meshgap.Mesh{}.Rotated(r3.Vec{Z: 1}, 0.1)
	require.Error(t, err)
}

// A turn that carries a vertex past the fast-path coordinate limit still answers clearance queries as Exceeds does.
func TestRotatedLeavesClearanceFastPath(t *testing.T) {
	vs, fs := cubeSurface(r3.Vec{X: 50000, Y: 50000}, 1, 4)
	base, err := meshgap.New(vs, fs, 0.01)
	require.NoError(t, err)
	rotated, err := base.Rotated(r3.Vec{Z: 1}, math.Pi/4)
	require.NoError(t, err)
	ovs, ofs := cubeSurface(r3.Vec{Y: 50000*math.Sqrt2 + 4}, 1, 4)
	other, err := meshgap.New(ovs, ofs, 0.01)
	require.NoError(t, err)
	for _, clearance := range []float64{0.5, 1, 5} {
		_, want, err := rotated.Exceeds(other, clearance)
		require.NoError(t, err)
		got, err := rotated.ExceedsClearance(other, clearance)
		require.NoError(t, err)
		require.Equal(t, want, got, "clearance %g", clearance)
	}
	_, near, err := rotated.Exceeds(other, 1)
	require.NoError(t, err)
	require.True(t, near)
	_, far, err := rotated.Exceeds(other, 5)
	require.NoError(t, err)
	require.False(t, far)
}
