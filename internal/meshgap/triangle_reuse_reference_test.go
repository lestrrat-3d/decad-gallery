package meshgap

// CI: isolated-tests

import (
	"github.com/lestrrat-3d/r3"
	"math"
)

// These are the unchanged pre-pruning clearance paths.
func (m Mesh) oldExceedsClearance(other Mesh, clearance float64) (bool, error) {
	if len(m.triangles) == 0 || len(other.triangles) == 0 ||
		!finite(clearance) || clearance < 0 || clearance > clearanceFastPathLimit ||
		!m.clearanceEligible || !other.clearanceEligible {
		_, separated, err := m.Exceeds(other, clearance)
		return separated, err
	}

	margin := m.bound + other.bound + 1e-6
	limit := clearance + margin
	limitSquared := limit * limit
	box := squaredBoxGap(triangle{lo: m.lo, hi: m.hi}, triangle{lo: other.lo, hi: other.hi})
	if !finite(limitSquared) || !finite(box) {
		_, separated, err := m.Exceeds(other, clearance)
		return separated, err
	}
	if box > limitSquared {
		return true, nil
	}

	separated, decided := m.oldExceedsClearanceThreshold(other, clearance, limitSquared)
	if decided {
		return separated, nil
	}
	_, separated, err := m.Exceeds(other, clearance)
	return separated, err
}

// exceedsClearanceThreshold reports whether the bounded DFS reached a decision. A false
// decision flag asks the caller to repeat the query through Exceeds for identical error handling.
func (m Mesh) oldExceedsClearanceThreshold(other Mesh, clearance, limitSquared float64) (bool, bool) {
	threshold, ok := clearanceThresholdUpper(clearance, m.bound, other.bound)
	if !ok {
		return false, false
	}
	type pair struct{ a, b int }
	pending := []pair{{0, 0}}
	for len(pending) != 0 {
		current := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		a, b := m.nodes[current.a], other.nodes[current.b]
		lower, valid := lowerBoxGap(triangle{lo: a.lo, hi: a.hi}, triangle{lo: b.lo, hi: b.hi})
		if !valid {
			return false, false
		}
		if lower > threshold {
			continue
		}
		if a.left >= 0 || b.left >= 0 {
			if b.left < 0 || (a.left >= 0 && span(a) >= span(b)) {
				pending = append(pending, pair{a.left, current.b}, pair{a.right, current.b})
			} else {
				pending = append(pending, pair{current.a, b.left}, pair{current.a, b.right})
			}
			continue
		}
		nodeB := triangle{lo: b.lo, hi: b.hi}
		for _, ta := range m.triangles[a.start:a.end] {
			// lowerBoxGap is monotone in each box, and tb's box lies in nodeB's, so every pair this skips
			// has lower > threshold too. Eligible coordinates keep every lower bound finite (valid).
			if lower, _ = lowerBoxGap(ta, nodeB); lower > threshold {
				continue
			}
			for _, tb := range other.triangles[b.start:b.end] {
				lower, valid = lowerBoxGap(ta, tb)
				if !valid {
					return false, false
				}
				if lower > threshold {
					continue
				}
				distance := oldSquaredTriangleGap(ta.p, tb.p)
				if !finite(distance) || distance < 0 {
					return false, false
				}
				if distance <= limitSquared {
					if !thinTriangle(ta.p) && !thinTriangle(tb.p) {
						return false, true
					}
					if _, separated := subdividedBoxGap(ta.p, tb.p, threshold); !separated {
						return false, true
					}
				}
			}
		}
	}
	return true, true
}

func oldSquaredTriangleGap(a, b [3]r3.Vec) float64 {
	best := math.Inf(1)
	for i := range 3 {
		if oldSegmentPierces(a[i], a[(i+1)%3], b) || oldSegmentPierces(b[i], b[(i+1)%3], a) {
			return 0
		}
		best = min(best, oldSquaredPointTriangle(a[i], b))
		best = min(best, oldSquaredPointTriangle(b[i], a))
		for j := range 3 {
			best = min(best, oldSquaredSegments(a[i], a[(i+1)%3], b[j], b[(j+1)%3]))
		}
	}
	return best
}

func oldSegmentPierces(p, q r3.Vec, t [3]r3.Vec) bool {
	n := t[1].Sub(t[0]).Cross(t[2].Sub(t[0]))
	a, b := p.Sub(t[0]).Dot(n), q.Sub(t[0]).Dot(n)
	if a*b > 0 || math.Abs(a-b) < 1e-20 {
		return false
	}
	u := a / (a - b)
	if u < 0 || u > 1 {
		return false
	}
	return oldSquaredPointTriangle(p.Add(q.Sub(p).Scale(u)), t) < 1e-16
}

func oldSquaredPointTriangle(p r3.Vec, t [3]r3.Vec) float64 {
	a, b, c := t[0], t[1], t[2]
	ab, ac, ap := b.Sub(a), c.Sub(a), p.Sub(a)
	d1, d2 := ab.Dot(ap), ac.Dot(ap)
	if d1 <= 0 && d2 <= 0 {
		return ap.Dot(ap)
	}
	bp := p.Sub(b)
	d3, d4 := ab.Dot(bp), ac.Dot(bp)
	if d3 >= 0 && d4 <= d3 {
		return bp.Dot(bp)
	}
	vc := d1*d4 - d3*d2
	if vc <= 0 && d1 >= 0 && d3 <= 0 {
		d := p.Sub(a.Add(ab.Scale(oldRatio(d1, d1-d3))))
		return d.Dot(d)
	}
	cp := p.Sub(c)
	d5, d6 := ab.Dot(cp), ac.Dot(cp)
	if d6 >= 0 && d5 <= d6 {
		return cp.Dot(cp)
	}
	vb := d5*d2 - d1*d6
	if vb <= 0 && d2 >= 0 && d6 <= 0 {
		d := p.Sub(a.Add(ac.Scale(oldRatio(d2, d2-d6))))
		return d.Dot(d)
	}
	va := d3*d6 - d5*d4
	if va <= 0 && (d4-d3) >= 0 && (d5-d6) >= 0 {
		w := oldRatio(d4-d3, (d4-d3)+(d5-d6))
		d := p.Sub(b.Add(c.Sub(b).Scale(w)))
		return d.Dot(d)
	}
	denom := va + vb + vc
	if math.Abs(denom) < 1e-30 {
		return 0
	}
	d := p.Sub(a.Add(ab.Scale(vb / denom)).Add(ac.Scale(vc / denom)))
	return d.Dot(d)
}

// ratio returns num/den, or 0 when den is 0. A sliver triangle whose vertices nearly coincide has such a denominator;
// the vertex the edge parameter 0 selects is then as close as the sliver gets.
func oldRatio(num, den float64) float64 {
	if den == 0 {
		return 0
	}
	return num / den
}

func oldSquaredSegments(p1, q1, p2, q2 r3.Vec) float64 {
	d1, d2, r := q1.Sub(p1), q2.Sub(p2), p1.Sub(p2)
	a, e, f := d1.Dot(d1), d2.Dot(d2), d2.Dot(r)
	s, u := 0.0, 0.0
	if a <= 1e-20 && e <= 1e-20 {
		return r.Dot(r)
	}
	if a <= 1e-20 {
		u = max(0, min(1, f/e))
	} else {
		c := d1.Dot(r)
		if e <= 1e-20 {
			s = max(0, min(1, -c/a))
		} else {
			b := d1.Dot(d2)
			denom := a*e - b*b
			if denom != 0 {
				s = max(0, min(1, (b*f-c*e)/denom))
			}
			u = (b*s + f) / e
			if u < 0 {
				u = 0
				s = max(0, min(1, -c/a))
			} else if u > 1 {
				u = 1
				s = max(0, min(1, (b-c)/a))
			}
		}
	}
	d := p1.Add(d1.Scale(s)).Sub(p2.Add(d2.Scale(u)))
	return d.Dot(d)
}
