package meshgap

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/r3"
)

// The reference keeps the previous triangle-distance implementation and traversal.
func TestTriangleReuseMatchesOldPath(t *testing.T) {
	rng := newRNG(20261203)
	for i := range 100000 {
		scale := coordinateScales[rng.IntN(len(coordinateScales))]
		va, _ := randomSoup(rng, 1, soupKind(rng.IntN(int(soupKindCount))), scale)
		vb, _ := randomSoup(rng, 1, soupKind(rng.IntN(int(soupKindCount))), scale)
		a, b := [3]r3.Vec(va), [3]r3.Vec(vb)
		if i%7 == 0 {
			b = a
		}
		got, want := squaredTriangleGap(a, b), oldSquaredTriangleGap(a, b)
		if math.Float64bits(got) != math.Float64bits(want) && !(math.IsNaN(got) && math.IsNaN(want)) {
			t.Fatalf("triangle pair %d: got %g (%x), old %g (%x)", i, got, math.Float64bits(got), want, math.Float64bits(want))
		}
	}
	for seed := range uint64(1000) {
		c := makeDifferentialCase(seed)
		a, b, _, _, built, why := buildPair(c)
		if why != "" {
			t.Fatalf("seed %d: %s", seed, why)
		}
		if !built {
			continue
		}
		for _, clearance := range c.clearances {
			got, err := a.ExceedsClearance(b, clearance)
			want, oldErr := a.oldExceedsClearance(b, clearance)
			if got != want || (err == nil) != (oldErr == nil) || (err != nil && err.Error() != oldErr.Error()) {
				t.Fatalf("seed %d clearance %g: got %v %v, old %v %v", seed, clearance, got, err, want, oldErr)
			}
		}
	}
}

func TestTriangleReuseNearClearanceAndDegenerate(t *testing.T) {
	a := []r3.Vec{{X: 1, Y: -1}, {Y: 1, Z: -1}, {X: -1, Z: 1}}
	faces := [][3]int{{0, 1, 2}}
	ma, err := New(a, faces, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, offset := range []float64{0, math.Nextafter(0.01, 0), 0.01, math.Nextafter(0.01, math.Inf(1))} {
		for _, degenerate := range []bool{false, true} {
			b := make([]r3.Vec, 3)
			for i, p := range a {
				b[i] = p.Add(r3.Vec{X: offset, Y: offset, Z: offset})
			}
			if degenerate {
				b[2] = b[1]
			}
			mb, err := New(b, faces, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, clearance := range []float64{0, math.Sqrt(3)*0.01 - 1e-6} {
				got, err := ma.ExceedsClearance(mb, clearance)
				want, oldErr := ma.oldExceedsClearance(mb, clearance)
				if got != want || (err == nil) != (oldErr == nil) {
					t.Fatalf("offset %g degenerate %v clearance %g: got %v %v, old %v %v", offset, degenerate, clearance, got, err, want, oldErr)
				}
			}
		}
	}
}
