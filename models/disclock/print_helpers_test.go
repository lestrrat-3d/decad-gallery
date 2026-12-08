package disclock

import (
	"fmt"
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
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
	// maxBridge is the widest in mm a downward face steeper than maxOverhang may be, across its narrowest direction in
	// the bed's plane, for the printer to bridge it: the gallery's Split shafts bridge.
	maxBridge = 6.0
	// printTol is the chord tolerance in mm the print checks tessellate at.
	printTol = 0.03
)

// downFace is one connected downward-facing surface of a part in its print orientation that leans more than
// maxOverhang from vertical: the printer must bridge it or hold it up with support.
type downFace struct {
	// Span is the face's narrowest width in mm in the bed's plane.
	Span float64
	// Low is the height in mm of its lowest point above the bed.
	Low float64
	// OnBed is true when it reaches down to the bed, within the mesh's bound.
	OnBed bool
	// Flat is true for a level roof: every point lies at one height.
	Flat bool
	// Lean is its steepest lean from vertical, in degrees.
	Lean float64
	// At is one of its points, in the part's built pose.
	At r3.Vec
}

func (f downFace) String() string {
	kind := "sloped or curved"
	if f.Flat {
		kind = "level"
	}
	return fmt.Sprintf("%s face near (%.2f, %.2f, %.2f), %.2f mm across, %.2f mm above the bed, leaning %.1f degrees",
		kind, f.At.X, f.At.Y, f.At.Z, f.Span, f.Low, f.Lean)
}

// bridged reports whether the printer can print f without support: a face no wider than maxBridge that stands clear
// of the bed, so walls hold up both its sides. A face that reaches down to the bed grows out over the edge of the
// layer below it, with nothing on its outer side, and needs support whatever its width.
func (f downFace) bridged() bool { return f.Span <= maxBridge+1e-6 && !f.OnBed }

// downwardFaces tessellates body and returns its downward faces steeper than maxOverhang, with up pointing away from
// the bed. The bed face itself, at the body's lowest height, is not one.
func downwardFaces(t *testing.T, body *decad.Body, up r3.Vec) []downFace {
	t.Helper()
	mesh, err := body.Tessellate(t.Context(), units.Millimeters(printTol), decad.WithVerification(decad.VerifyBoundary))
	require.NoError(t, err)
	require.True(t, mesh.BoundaryVerified())
	vertices, triangles, faces := mesh.Vertices(), mesh.Triangles(), mesh.SourceFaces()
	require.Len(t, faces, len(triangles))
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
	var out []downFace
	for _, group := range connected(vertices, triangles, faces, steep) {
		lo, hi, steepest := math.Inf(1), math.Inf(-1), 0.0
		for _, i := range group {
			steepest = math.Max(steepest, down[i])
			for _, v := range triangles[i] {
				h := vertices[v].Dot(up)
				lo, hi = math.Min(lo, h), math.Max(hi, h)
			}
		}
		out = append(out, downFace{Span: narrowest(vertices, triangles, group, up), Low: lo - bed, OnBed: lo-bed < onBed, Flat: hi-lo < 1e-4,
			Lean: math.Asin(math.Min(1, steepest)) * 180 / math.Pi, At: vertices[triangles[group[0]][0]]})
	}
	return out
}

// connected groups the triangles of set into faces: triangles that share a vertex position and approximate the same
// face of the body. A floor's edge round, for example, stays apart from the floor it rounds, so each is measured as
// the printer meets it: the round as a narrow ledge along the wall, the floor as the strip it bridges.
func connected(vertices []r3.Vec, triangles [][3]int, faces []*decad.Face, set []int) [][]int {
	parent := make([]int, len(set))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	type key struct {
		at   [3]int64
		face *decad.Face
	}
	q := func(v r3.Vec, f *decad.Face) key {
		return key{[3]int64{int64(math.Round(v.X * 1e6)), int64(math.Round(v.Y * 1e6)), int64(math.Round(v.Z * 1e6))}, f}
	}
	owner := map[key]int{}
	for i, tr := range set {
		for _, v := range triangles[tr] {
			k := q(vertices[v], faces[tr])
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

// narrowest returns the narrowest width of the triangles group in the plane normal to up, read over directions 1
// degree apart.
func narrowest(vertices []r3.Vec, triangles [][3]int, group []int, up r3.Vec) float64 {
	e1, ok := up.Cross(r3.Vec{X: 1}).Normalize()
	if !ok || math.Abs(up.X) > 0.9 {
		e1, _ = up.Cross(r3.Vec{Y: 1}).Normalize()
	}
	e2 := up.Cross(e1)
	best := math.Inf(1)
	for deg := range 180 {
		a := float64(deg) * math.Pi / 180
		d := e1.Scale(math.Cos(a)).Add(e2.Scale(math.Sin(a)))
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, i := range group {
			for _, v := range triangles[i] {
				x := vertices[v].Dot(d)
				lo, hi = math.Min(lo, x), math.Max(hi, x)
			}
		}
		best = math.Min(best, hi-lo)
	}
	return best
}
