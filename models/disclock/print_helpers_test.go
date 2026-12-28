package disclock

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

const (
	// maxOverhang is the steepest a downward-facing surface may lean from vertical, in degrees, before it needs
	// support or a bridge.
	maxOverhang = 45.0
	// facetSlack is how far in degrees past its surface a facet of the mesh may lean: the chords of a 45 degree cone,
	// such as a hole's chamfer, lean a little more than the cone.
	facetSlack = 0.5
	// maxBridge is the longest strand in mm the printer may bridge between two supported ends: the gallery's 6 mm
	// bridge.
	maxBridge = 6.0
	// lineWidth is the width in mm of one printed line.
	lineWidth = 0.4
	// printTol is the chord tolerance in mm the print checks tessellate at.
	printTol = 0.03
	// strandDirections is how many directions, evenly spread over a half turn, a strand is tried along. 72 of
	// them miss the strands of the slivers between a bridge square's corner rounds and the slot's walls.
	strandDirections = 1440
)

// downFace is one connected downward-facing surface of a part in its print orientation that leans more than
// maxOverhang from vertical: the printer must bridge it or hold it up with support.
type downFace struct {
	// Strand is the longest strand in mm any point of the face needs: for each point, the shortest straight line in
	// the bed's plane through it, across the face, whose two ends both lie on edges held up from below. It is
	// infinite when some point has no such line.
	Strand float64
	// Worst is the point that needs the longest strand, in the part's built pose.
	Worst r3.Vec
	// Low is the height in mm of the face's lowest point above the bed.
	Low float64
	// OnBed is true when the face reaches down to the bed, within the mesh's bound.
	OnBed bool
	// Lean is its steepest lean from vertical, in degrees.
	Lean float64
}

func (f downFace) String() string {
	strand := "no strand with two supported ends"
	if !math.IsInf(f.Strand, 1) {
		strand = fmt.Sprintf("a %.2f mm strand", f.Strand)
	}
	return fmt.Sprintf("face needing %s at (%.2f, %.2f, %.2f), %.2f mm above the bed, leaning %.1f degrees",
		strand, f.Worst.X, f.Worst.Y, f.Worst.Z, f.Low, f.Lean)
}

// bridged reports whether the printer can print f without support: every point of f lies on a strand no longer than
// maxBridge whose two ends rest on material below, and f stands clear of the bed. A face that reaches down to the
// bed grows out over the edge of the layer below it, with nothing on its outer side, and needs support.
func (f downFace) bridged() bool { return f.Strand <= maxBridge+1e-6 && !f.OnBed }

// downwardFaces tessellates body and returns its downward faces steeper than maxOverhang, with up pointing away from
// the bed. The bed face itself, at the body's lowest height, is not one. A face is a connected set of steep downward
// facets, so a roof and the rounds along its edges are one face, as the printer meets them in one layer.
func downwardFaces(t *testing.T, body *decad.Body, up r3.Vec) []downFace {
	t.Helper()
	require.NoError(t, heldcheck.Run(t.Context(), body))
	mesh, err := body.Tessellate(t.Context(), units.Millimeters(printTol), decad.WithVerification(decad.VerifyBoundary))
	require.NoError(t, err)
	require.True(t, mesh.BoundaryVerified())
	vertices, triangles := mesh.Vertices(), mesh.Triangles()
	// A vertex within the mesh's bound of the bed may lie on it.
	onBed := mesh.Bound().Base() + 1e-6
	bed := math.Inf(1)
	for _, v := range vertices {
		bed = math.Min(bed, v.Dot(up))
	}
	limit := math.Sin((maxOverhang + facetSlack) * math.Pi / 180)
	var steep []int
	down := make([]float64, len(triangles))
	for i, tr := range triangles {
		a, b, c := vertices[tr[0]], vertices[tr[1]], vertices[tr[2]]
		n, ok := b.Sub(a).Cross(c.Sub(a)).Normalize()
		if !ok {
			continue
		}
		down[i] = -n.Dot(up)
		if down[i] <= limit+1e-6 {
			continue
		}
		if math.Max(a.Dot(up), math.Max(b.Dot(up), c.Dot(up)))-bed < onBed {
			continue // the bed face
		}
		steep = append(steep, i)
	}
	plane := newBedPlane(up)
	edges, corners := map[edgeKey][]int{}, map[vertexKey][]int{}
	for i, tr := range triangles {
		for k := range 3 {
			key := edgeOf(vertices[tr[k]], vertices[tr[(k+1)%3]])
			edges[key] = append(edges[key], i)
			corners[keyOf(vertices[tr[k]])] = append(corners[keyOf(vertices[tr[k]])], i)
		}
	}
	var out []downFace
	for _, group := range connected(vertices, triangles, steep) {
		lo, steepest := math.Inf(1), 0.0
		for _, i := range group {
			steepest = math.Max(steepest, down[i])
			for _, v := range triangles[i] {
				lo = math.Min(lo, vertices[v].Dot(up))
			}
		}
		f := downFace{Low: lo - bed, OnBed: lo-bed < onBed, Lean: math.Asin(math.Min(1, steepest)) * 180 / math.Pi}
		s := newStrandFace(vertices, triangles, group, plane)
		s.support(edges, corners, up)
		s.perimeters()
		f.Strand, f.Worst = s.longest()
		out = append(out, f)
	}
	return out
}

// bedPlane projects points onto the bed's plane.
type bedPlane struct{ e1, e2 r3.Vec }

func newBedPlane(up r3.Vec) bedPlane {
	e1, ok := up.Cross(r3.Vec{X: 1}).Normalize()
	if !ok || math.Abs(up.X) > 0.9 {
		e1, _ = up.Cross(r3.Vec{Y: 1}).Normalize()
	}
	return bedPlane{e1: e1, e2: up.Cross(e1)}
}

func (p bedPlane) at(v r3.Vec) [2]float64 { return [2]float64{v.Dot(p.e1), v.Dot(p.e2)} }

// edgeKey names a mesh edge by its two end positions, in either order.
type edgeKey [2]vertexKey

type vertexKey [3]int64

func keyOf(v r3.Vec) vertexKey {
	return vertexKey{int64(math.Round(v.X * 1e6)), int64(math.Round(v.Y * 1e6)), int64(math.Round(v.Z * 1e6))}
}

func edgeOf(a, b r3.Vec) edgeKey {
	ka, kb := keyOf(a), keyOf(b)
	if slices.Compare(ka[:], kb[:]) > 0 {
		ka, kb = kb, ka
	}
	return edgeKey{ka, kb}
}

// strandFace is one downward face laid flat in the bed's plane, with each of its outer edges marked held up from
// below or free.
type strandFace struct {
	vertices  []r3.Vec
	triangles [][3]int
	group     []int
	plane     bedPlane
	flat      [][3][2]float64 // each facet's corners in the bed's plane
	uses      map[edgeKey]int // how many of the face's facets use each edge
	held      map[edgeKey]bool
	// laid lists the free edges the printer spans with the layer's perimeter line: each run of free edges that ends on
	// held edges at both ends and is no longer than maxBridge.
	laid [][2][2]float64
}

func newStrandFace(vertices []r3.Vec, triangles [][3]int, group []int, plane bedPlane) *strandFace {
	s := &strandFace{vertices: vertices, triangles: triangles, group: group, plane: plane,
		uses: map[edgeKey]int{}, held: map[edgeKey]bool{}}
	for _, i := range group {
		tr := triangles[i]
		var f [3][2]float64
		for k := range 3 {
			f[k] = plane.at(vertices[tr[k]])
			s.uses[edgeOf(vertices[tr[k]], vertices[tr[(k+1)%3]])]++
		}
		s.flat = append(s.flat, f)
	}
	return s
}

// support marks each outer edge of the face held when the surface on its far side runs down from it, as a wall or a
// surface no steeper than 45 degrees does, and free when that surface runs up, as the side of a slot or the far side
// of a ledge does. edges lists every mesh facet by the edges it uses, and corners by the vertex positions it uses.
// Where the far face splits the edge at points of its own, its facets share only an end and a line with the edge.
func (s *strandFace) support(edges map[edgeKey][]int, corners map[vertexKey][]int, up r3.Vec) {
	in := map[int]bool{}
	for _, i := range s.group {
		in[i] = true
	}
	for _, i := range s.group {
		tr := s.triangles[i]
		for k := range 3 {
			a, b := s.vertices[tr[k]], s.vertices[tr[(k+1)%3]]
			key := edgeOf(a, b)
			if s.uses[key] != 1 {
				continue
			}
			edge := math.Min(a.Dot(up), b.Dot(up))
			far := func(j int) {
				for _, v := range s.triangles[j] {
					if s.vertices[v].Dot(up) < edge-1e-6 {
						s.held[key] = true
					}
				}
			}
			found := false
			for _, j := range edges[key] {
				if !in[j] {
					found = true
					far(j)
				}
			}
			if found {
				continue
			}
			for _, j := range append(slices.Clone(corners[keyOf(a)]), corners[keyOf(b)]...) {
				if !in[j] && s.alongEdge(j, a, b) {
					far(j)
				}
			}
		}
	}
}

// perimeters finds the runs of free outer edges that the printer bridges with the layer's perimeter line. A run that
// ends on a held edge at both ends and is no longer than maxBridge is laid as one strand along the edge, so a sliver
// within a line width of it, such as where a round meets a straight wall, needs no strand across.
func (s *strandFace) perimeters() {
	free := map[vertexKey][]edgeKey{}
	heldAt := map[vertexKey]bool{}
	ends := map[edgeKey][2]r3.Vec{}
	for _, i := range s.group {
		tr := s.triangles[i]
		for k := range 3 {
			a, b := s.vertices[tr[k]], s.vertices[tr[(k+1)%3]]
			key := edgeOf(a, b)
			if s.uses[key] != 1 {
				continue
			}
			if s.held[key] {
				heldAt[keyOf(a)], heldAt[keyOf(b)] = true, true
				continue
			}
			ends[key] = [2]r3.Vec{a, b}
			free[keyOf(a)] = append(free[keyOf(a)], key)
			free[keyOf(b)] = append(free[keyOf(b)], key)
		}
	}
	seen := map[edgeKey]bool{}
	for start := range ends {
		if seen[start] {
			continue
		}
		var run []edgeKey
		queue := []edgeKey{start}
		seen[start] = true
		for len(queue) > 0 {
			e := queue[0]
			queue = queue[1:]
			run = append(run, e)
			for _, v := range ends[e] {
				for _, next := range free[keyOf(v)] {
					if !seen[next] {
						seen[next] = true
						queue = append(queue, next)
					}
				}
			}
		}
		length, tips := 0.0, 0
		for _, e := range run {
			length += ends[e][1].Sub(ends[e][0]).Len()
			for _, v := range ends[e] {
				if len(free[keyOf(v)]) == 1 {
					tips++
					if !heldAt[keyOf(v)] {
						tips = -1 << 30
					}
				}
			}
		}
		if tips != 2 || length > maxBridge+1e-6 {
			continue
		}
		for _, e := range run {
			s.laid = append(s.laid, [2][2]float64{s.plane.at(ends[e][0]), s.plane.at(ends[e][1])})
		}
	}
}

// onPerimeter reports whether p lies within a line width of an edge the perimeter line spans.
func (s *strandFace) onPerimeter(p [2]float64) bool {
	for _, e := range s.laid {
		d := [2]float64{e[1][0] - e[0][0], e[1][1] - e[0][1]}
		w := [2]float64{p[0] - e[0][0], p[1] - e[0][1]}
		t := 0.0
		if n := d[0]*d[0] + d[1]*d[1]; n > 0 {
			t = math.Max(0, math.Min(1, (w[0]*d[0]+w[1]*d[1])/n))
		}
		if math.Hypot(w[0]-t*d[0], w[1]-t*d[1]) <= lineWidth {
			return true
		}
	}
	return false
}

// alongEdge reports whether mesh facet j has an edge on the line through a and b that overlaps the segment ab.
func (s *strandFace) alongEdge(j int, a, b r3.Vec) bool {
	ab := b.Sub(a)
	size := ab.Len()
	if size == 0 {
		return false
	}
	u := ab.Scale(1 / size)
	tr := s.triangles[j]
	for k := range 3 {
		p, q := s.vertices[tr[k]], s.vertices[tr[(k+1)%3]]
		if p.Sub(a).Cross(u).Len() > 1e-6 || q.Sub(a).Cross(u).Len() > 1e-6 {
			continue
		}
		lo, hi := math.Min(p.Sub(a).Dot(u), q.Sub(a).Dot(u)), math.Max(p.Sub(a).Dot(u), q.Sub(a).Dot(u))
		if hi > 1e-6 && lo < size-1e-6 {
			return true
		}
	}
	return false
}

// longest returns the longest strand any point of the face needs, and that point. It reads each facet's centre and
// each of its corners, moved a tenth of the way toward the centre, so the face's edges, where strands run longest, are read too.
func (s *strandFace) longest() (float64, r3.Vec) {
	worst, at := 0.0, r3.Vec{}
	hint := 0
	for n, i := range s.group {
		tr := s.triangles[i]
		f := s.flat[n]
		c := [2]float64{(f[0][0] + f[1][0] + f[2][0]) / 3, (f[0][1] + f[1][1] + f[2][1]) / 3}
		centre := s.vertices[tr[0]].Add(s.vertices[tr[1]]).Add(s.vertices[tr[2]]).Scale(1.0 / 3)
		points := [][2]float64{c}
		places := []r3.Vec{centre}
		for k := range 3 {
			points = append(points, [2]float64{f[k][0] + (c[0]-f[k][0])*0.1, f[k][1] + (c[1]-f[k][1])*0.1})
			places = append(places, s.vertices[tr[k]].Add(centre.Sub(s.vertices[tr[k]]).Scale(0.1)))
		}
		for m, p := range points {
			if s.onPerimeter(p) {
				continue
			}
			best := math.Inf(1)
			for j := range strandDirections {
				k := (hint + j) % strandDirections
				a := float64(k) * math.Pi / strandDirections
				if l, ok := s.strand(p, [2]float64{math.Cos(a), math.Sin(a)}); ok && l < best {
					best = l
					if l <= maxBridge {
						hint = k
						break
					}
				}
			}
			if best > worst {
				worst, at = best, places[m]
			}
		}
	}
	return worst, at
}

// hit is where a line crosses one facet: the line's parameter at each side and the facet edge it crosses there.
type hit struct {
	lo, hi         float64
	loEdge, hiEdge edgeKey
}

// strand returns the length of the line through c along d that stays on the face, and whether both its ends lie on
// held edges.
func (s *strandFace) strand(c, d [2]float64) (float64, bool) {
	var hits []hit
	for n, i := range s.group {
		if h, ok := s.cross(n, i, c, d); ok {
			hits = append(hits, h)
		}
	}
	slices.SortFunc(hits, func(a, b hit) int { return cmpFloat(a.lo, b.lo) })
	// Join overlapping crossings into runs and keep the run that holds c, at parameter zero.
	const join = 1e-7
	var run *hit
	for i := range hits {
		h := hits[i]
		if run != nil && h.lo <= run.hi+join {
			if h.hi > run.hi {
				run.hi, run.hiEdge = h.hi, h.hiEdge
			}
			continue
		}
		if run != nil && run.lo <= join && run.hi >= -join {
			break
		}
		run = &h
	}
	if run == nil || run.lo > join || run.hi < -join {
		return 0, false
	}
	return run.hi - run.lo, s.held[run.hiEdge] && s.held[run.loEdge]
}

func cmpFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// cross intersects the line through c along d with facet n (mesh triangle i) in the bed's plane.
func (s *strandFace) cross(n, i int, c, d [2]float64) (hit, bool) {
	f := s.flat[n]
	tr := s.triangles[i]
	h := hit{lo: math.Inf(1), hi: math.Inf(-1)}
	for k := range 3 {
		p, q := f[k], f[(k+1)%3]
		e := [2]float64{q[0] - p[0], q[1] - p[1]}
		den := d[0]*e[1] - d[1]*e[0]
		if math.Abs(den) < 1e-12 {
			continue
		}
		w := [2]float64{p[0] - c[0], p[1] - c[1]}
		t := (w[0]*e[1] - w[1]*e[0]) / den
		u := (w[0]*d[1] - w[1]*d[0]) / den
		if u < -1e-9 || u > 1+1e-9 {
			continue
		}
		key := edgeOf(s.vertices[tr[k]], s.vertices[tr[(k+1)%3]])
		if t < h.lo {
			h.lo, h.loEdge = t, key
		}
		if t > h.hi {
			h.hi, h.hiEdge = t, key
		}
	}
	return h, h.hi > h.lo
}

// connected groups the triangles of set into faces of triangles that share a vertex position.
func connected(vertices []r3.Vec, triangles [][3]int, set []int) [][]int {
	parent := make([]int, len(set))
	for i := range parent {
		parent[i] = i
	}
	find := func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	owner := map[vertexKey]int{}
	for i, tr := range set {
		for _, v := range triangles[tr] {
			k := keyOf(vertices[v])
			if j, ok := owner[k]; ok {
				parent[find(i)] = find(j)
				continue
			}
			owner[k] = i
		}
	}
	groups := map[int][]int{}
	var roots []int
	for i, tr := range set {
		r := find(i)
		if _, ok := groups[r]; !ok {
			roots = append(roots, r)
		}
		groups[r] = append(groups[r], tr)
	}
	out := make([][]int, 0, len(roots))
	for _, r := range roots {
		out = append(out, groups[r])
	}
	return out
}
