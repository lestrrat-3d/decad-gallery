package meshgap_test

// CI: isolated-tests

import (
	"math"
	"sync"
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

func TestRotatedUsingMatchesRotated(t *testing.T) {
	axis := r3.Vec{X: 1, Y: 2, Z: -.5}
	var buffer meshgap.RotationBuffer
	var previous meshgap.Mesh
	for _, n := range []int{2, 6, 3, 8, 1} {
		vertices, faces := cubeSurface(r3.Vec{X: 1, Y: 2, Z: 3}, 2, n)
		original, err := meshgap.New(vertices, faces, .01)
		require.NoError(t, err)
		for _, angle := range []float64{0, .3, -.8, math.Pi / 2} {
			want, err := original.Rotated(axis, angle)
			require.NoError(t, err)
			got, err := original.RotatedUsing(axis, angle, &buffer)
			require.NoError(t, err)
			alo, ahi := got.Bounds()
			blo, bhi := want.Bounds()
			for i, p := range [][2]float64{{alo.X, blo.X}, {alo.Y, blo.Y}, {alo.Z, blo.Z}, {ahi.X, bhi.X}, {ahi.Y, bhi.Y}, {ahi.Z, bhi.Z}} {
				if math.Float64bits(p[0]) != math.Float64bits(p[1]) {
					t.Fatalf("size %d angle %g bound component %d differs", n, angle, i)
				}
			}
			point := r3.Vec{X: 8, Y: -2, Z: 1}
			a, err := got.PointDistance(point)
			require.NoError(t, err)
			b, err := want.PointDistance(point)
			require.NoError(t, err)
			if math.Float64bits(a) != math.Float64bits(b) {
				t.Fatalf("size %d angle %g point distance differs", n, angle)
			}
			for _, clearance := range []float64{0, 1, 10} {
				gapA, exA, err := got.Exceeds(original, clearance)
				require.NoError(t, err)
				gapB, exB, err := want.Exceeds(original, clearance)
				require.NoError(t, err)
				if math.Float64bits(gapA) != math.Float64bits(gapB) || exA != exB {
					t.Fatalf("size %d angle %g clearance %g gap differs", n, angle, clearance)
				}
				a, err := got.ExceedsClearance(original, clearance)
				require.NoError(t, err)
				b, err := want.ExceedsClearance(original, clearance)
				require.NoError(t, err)
				if a != b {
					t.Fatalf("size %d angle %g clearance %g differs", n, angle, clearance)
				}
			}
			previous = got
		}
	}
	_, err := previous.RotatedUsing(axis, .1, &buffer)
	require.ErrorContains(t, err, "aliases buffer")
	_, err = previous.RotatedUsing(axis, .1, nil)
	require.ErrorContains(t, err, "nil rotation buffer")
}

func TestRotatedUsingConcurrent(t *testing.T) {
	vertices, faces := cubeSurface(r3.Vec{X: 1, Y: 2, Z: 3}, 2, 4)
	original, err := meshgap.New(vertices, faces, 0)
	require.NoError(t, err)
	errs := make(chan error, 4)
	var wg sync.WaitGroup
	for k := range 4 {
		wg.Go(func() {
			var buffer meshgap.RotationBuffer
			for i := range 25 {
				_, err := original.RotatedUsing(r3.Vec{Z: 1}, float64(k+i)/20, &buffer)
				if err != nil {
					errs <- err
					return
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}
