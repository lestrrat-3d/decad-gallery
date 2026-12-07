package beartrap

import (
	"math"
	"sort"

	"github.com/lestrrat-3d/decad"
)

type fixtureGridKey struct{ x, z int }

func fixtureBuckets(m *decad.Mesh, step float64) map[fixtureGridKey][]int {
	vertices, triangles := m.Vertices(), m.Triangles()
	buckets := make(map[fixtureGridKey][]int)
	for i, t := range triangles {
		a, b, c := vertices[t[0]], vertices[t[1]], vertices[t[2]]
		for x := int(math.Floor(math.Min(a.X, math.Min(b.X, c.X)) / step)); x <= int(math.Floor(math.Max(a.X, math.Max(b.X, c.X))/step)); x++ {
			for z := int(math.Floor(math.Min(a.Z, math.Min(b.Z, c.Z)) / step)); z <= int(math.Floor(math.Max(a.Z, math.Max(b.Z, c.Z))/step)); z++ {
				key := fixtureGridKey{x, z}
				buckets[key] = append(buckets[key], i)
			}
		}
	}
	return buckets
}

func fixtureIntervals(m *decad.Mesh, ids []int, x, z float64) []float64 {
	vertices, triangles := m.Vertices(), m.Triangles()
	var hits []float64
	for _, i := range ids {
		t := triangles[i]
		a, b, c := vertices[t[0]], vertices[t[1]], vertices[t[2]]
		d := (b.Z-c.Z)*(a.X-c.X) + (c.X-b.X)*(a.Z-c.Z)
		if math.Abs(d) < 1e-12 {
			continue
		}
		u := ((b.Z-c.Z)*(x-c.X) + (c.X-b.X)*(z-c.Z)) / d
		v := ((c.Z-a.Z)*(x-c.X) + (a.X-c.X)*(z-c.Z)) / d
		if u >= 0 && v >= 0 && u+v <= 1 {
			hits = append(hits, u*a.Y+v*b.Y+(1-u-v)*c.Y)
		}
	}
	sort.Float64s(hits)
	out := hits[:0]
	for _, y := range hits {
		if len(out) == 0 || math.Abs(y-out[len(out)-1]) > 1e-7 {
			out = append(out, y)
		}
	}
	return out
}

// fixtureColumns samples overlap volume and column gap. It is not a minimum-distance proof.
func fixtureColumns(a, b *decad.Mesh, step, minZ float64) (float64, float64, int) {
	ab, bb := fixtureBuckets(a, step), fixtureBuckets(b, step)
	volume, gap, odd := 0.0, math.Inf(1), 0
	for key, ids := range ab {
		other, ok := bb[key]
		if !ok {
			continue
		}
		x, z := (float64(key.x)+.371)*step, (float64(key.z)+.619)*step
		if z < minZ {
			continue
		}
		as, bs := fixtureIntervals(a, ids, x, z), fixtureIntervals(b, other, x, z)
		if len(as)%2 != 0 || len(bs)%2 != 0 {
			odd++
			continue
		}
		for i := 0; i < len(as); i += 2 {
			for j := 0; j < len(bs); j += 2 {
				lo, hi := math.Max(as[i], bs[j]), math.Min(as[i+1], bs[j+1])
				if hi > lo {
					volume += (hi - lo) * step * step
				} else {
					gap = math.Min(gap, lo-hi)
				}
			}
		}
	}
	return volume, gap, odd
}
