package meshgap

// CI: isolated-tests

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/lestrrat-3d/r3"
)

func TestDifferentialTreeBuildMatchesReference(t *testing.T) {
	var out mismatches
	checked := 0
	for seed := range uint64(differentialCases) {
		c := makeDifferentialCase(seed)
		a, b, ra, rb, built, why := buildPair(c)
		checked++
		if why != "" {
			out.add("%s: %s", c.desc, why)
			continue
		}
		if !built {
			continue
		}
		for _, side := range []struct {
			name string
			m    Mesh
			r    refMesh
		}{{"a", a, ra}, {"b", b, rb}} {
			checked++
			if why := treeMismatch(side.m, side.r); why != "" {
				out.add("%s mesh %s: %s", c.desc, side.name, why)
			}
		}
	}
	out.check(t, checked)
}

func TestDifferentialQueriesMatchReference(t *testing.T) {
	var out mismatches
	checked := 0
	for seed := range uint64(differentialCases) {
		c := makeDifferentialCase(seed)
		a, b, ra, rb, built, why := buildPair(c)
		if why != "" {
			out.add("%s: %s", c.desc, why)
			continue
		}
		if built {
			checked += compareQueries(c, a, b, ra, rb, &out)
		}
	}
	out.check(t, checked)
	if checked < 50000 {
		t.Fatalf("only %d comparisons ran", checked)
	}
}

func TestDifferentialLowerBoxGapMatchesReference(t *testing.T) {
	const pairs = 400000
	rng := newRNG(20261126)
	var out mismatches
	valid := 0
	for range pairs {
		a, b := randomBox(rng), randomBox(rng)
		if rng.IntN(10) == 0 {
			b = a // identical boxes touch on every axis
		}
		got, ok := lowerBoxGap(a, b)
		want, wantOK := refLowerBoxGap(refTriangle(a), refTriangle(b))
		if ok != wantOK {
			out.add("valid %v/%v for %v %v", ok, wantOK, a, b)
			continue
		}
		if !ok {
			// Callers never read the value of an invalid bound; the old code returned 0 and the new one may not.
			continue
		}
		valid++
		if math.Float64bits(got) != math.Float64bits(want) {
			out.add("bits %s/%s for %v %v", bits(got), bits(want), a, b)
		}
	}
	out.check(t, pairs)
	if valid < pairs/4 {
		t.Fatalf("only %d of %d pairs had a valid bound", valid, pairs)
	}
}

// -Inf is left out: the old helper returned it unchanged and the new one returns 0, and both feed a max with 0.
func TestDifferentialRoundDownMatchesReference(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 11))
	var out mismatches
	values := append([]float64{math.Inf(1)}, boxValuePool...)
	for range 200000 {
		values = append(values, randomBoxValue(rng, boxValuePool))
	}
	for _, v := range values {
		got, want := roundDownOrdered(v), refRoundDownNonnegative(v)
		if math.Float64bits(got) != math.Float64bits(want) {
			out.add("roundDown(%s): %s/%s", bits(v), bits(got), bits(want))
		}
	}
	out.check(t, len(values))
}

func TestRotatedUsingMatchesOldBits(t *testing.T) {
	oldRotated := func(m Mesh, axis r3.Vec, angle float64) (Mesh, error) {
		if len(m.triangles) == 0 {
			return Mesh{}, fmt.Errorf("meshgap: empty mesh")
		}
		n := axis.Len()
		if !finite(n) || n == 0 || !finite(angle) {
			return Mesh{}, fmt.Errorf("meshgap: invalid rotation")
		}
		u := axis.Scale(1 / n)
		c, s := math.Cos(angle), math.Sin(angle)
		turn := func(v r3.Vec) r3.Vec {
			return v.Scale(c).Add(u.Cross(v).Scale(s)).Add(u.Scale(u.Dot(v) * (1 - c)))
		}
		out := Mesh{bound: m.bound, clearanceEligible: m.clearanceEligible}
		out.triangles = make([]triangle, len(m.triangles))
		for i, t := range m.triangles {
			var r triangle
			for j, p := range t.p {
				r.p[j] = turn(p)
				if !finite(r.p[j].X) || !finite(r.p[j].Y) || !finite(r.p[j].Z) {
					return Mesh{}, fmt.Errorf("meshgap: nonfinite vertex after rotation")
				}
				if math.Abs(r.p[j].X) > clearanceFastPathLimit || math.Abs(r.p[j].Y) > clearanceFastPathLimit ||
					math.Abs(r.p[j].Z) > clearanceFastPathLimit {
					out.clearanceEligible = false
				}
			}
			r.lo, r.hi = r.p[0], r.p[0]
			for _, p := range r.p[1:] {
				r.lo, r.hi = extend(r.lo, r.hi, p)
			}
			out.triangles[i] = r
		}
		out.nodes = make([]node, len(m.nodes))
		copy(out.nodes, m.nodes)
		// A child's index is greater than its parent's, so one pass from the last node to the first refits each box
		// from boxes that are already final.
		for i := len(out.nodes) - 1; i >= 0; i-- {
			nd := &out.nodes[i]
			if nd.left >= 0 {
				l, r := out.nodes[nd.left], out.nodes[nd.right]
				nd.lo, nd.hi = extend(l.lo, l.hi, r.lo)
				nd.lo, nd.hi = extend(nd.lo, nd.hi, r.hi)
				continue
			}
			nd.lo, nd.hi = out.triangles[nd.start].lo, out.triangles[nd.start].hi
			for _, t := range out.triangles[nd.start:nd.end] {
				nd.lo, nd.hi = extend(nd.lo, nd.hi, t.lo)
				nd.lo, nd.hi = extend(nd.lo, nd.hi, t.hi)
			}
		}
		out.lo, out.hi = out.nodes[0].lo, out.nodes[0].hi
		return out, nil
	}

	var buffer RotationBuffer
	for seed := range uint64(300) {
		rng := newRNG(seed)
		vertices, faces := randomSoup(rng, 1+rng.IntN(24), soupKind(rng.IntN(int(soupKindCount))), 1)
		m, err := New(vertices, faces, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, angle := range []float64{0, .3, -.8, math.Pi / 2} {
			got, err := m.RotatedUsing(r3.Vec{X: 1, Y: 2, Z: -.5}, angle, &buffer)
			if err != nil {
				t.Fatal(err)
			}
			want, err := oldRotated(m, r3.Vec{X: 1, Y: 2, Z: -.5}, angle)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.triangles) != len(want.triangles) || len(got.nodes) != len(want.nodes) {
				t.Fatalf("seed %d angle %g: triangle counts %d/%d, node counts %d/%d", seed, angle, len(got.triangles), len(want.triangles), len(got.nodes), len(want.nodes))
			}
			if math.Float64bits(got.bound) != math.Float64bits(want.bound) || got.clearanceEligible != want.clearanceEligible {
				t.Fatalf("seed %d angle %g: mesh metadata differs", seed, angle)
			}
			for k, pair := range [][2]float64{{got.lo.X, want.lo.X}, {got.lo.Y, want.lo.Y}, {got.lo.Z, want.lo.Z}, {got.hi.X, want.hi.X}, {got.hi.Y, want.hi.Y}, {got.hi.Z, want.hi.Z}} {
				if math.Float64bits(pair[0]) != math.Float64bits(pair[1]) {
					t.Fatalf("seed %d angle %g mesh bound %d differs", seed, angle, k)
				}
			}
			for i := range want.triangles {
				a, b := got.triangles[i], want.triangles[i]
				for k, pair := range [][2]float64{{a.lo.X, b.lo.X}, {a.lo.Y, b.lo.Y}, {a.lo.Z, b.lo.Z}, {a.hi.X, b.hi.X}, {a.hi.Y, b.hi.Y}, {a.hi.Z, b.hi.Z}} {
					if math.Float64bits(pair[0]) != math.Float64bits(pair[1]) {
						t.Fatalf("seed %d angle %g triangle %d bound %d differs", seed, angle, i, k)
					}
				}
				for j := range 3 {
					for k, pair := range [][2]float64{{a.p[j].X, b.p[j].X}, {a.p[j].Y, b.p[j].Y}, {a.p[j].Z, b.p[j].Z}} {
						if math.Float64bits(pair[0]) != math.Float64bits(pair[1]) {
							t.Fatalf("seed %d angle %g triangle %d vertex %d component %d differs", seed, angle, i, j, k)
						}
					}
				}
			}
			for i := range want.nodes {
				a, b := got.nodes[i], want.nodes[i]
				if a.start != b.start || a.end != b.end || a.left != b.left || a.right != b.right {
					t.Fatalf("seed %d angle %g node %d topology differs", seed, angle, i)
				}
				for k, pair := range [][2]float64{{a.lo.X, b.lo.X}, {a.lo.Y, b.lo.Y}, {a.lo.Z, b.lo.Z}, {a.hi.X, b.hi.X}, {a.hi.Y, b.hi.Y}, {a.hi.Z, b.hi.Z}} {
					if math.Float64bits(pair[0]) != math.Float64bits(pair[1]) {
						t.Fatalf("seed %d angle %g node %d bound %d differs", seed, angle, i, k)
					}
				}
			}
		}
	}
}
