package sevensegment

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// pivotSection cuts body with the plane normal to segment seg's axis at u from its middle and returns its loops as
// (s, z - RotorAxisZ): the horizontal coordinate across the rotor and the height above the modeled axis.
func pivotSection(t *testing.T, body *decad.Body, seg Segment, u float64) [][]r3.Vec {
	t.Helper()
	f := rotorFrame(seg)
	origin := f.Origin().Add(f.N().Scale(u))
	return planeSection(t, body, origin, f.U(), r3.Vec{Z: 1})
}

// scanEdge returns the coordinate along one axis of a section at which the material of loops starts or ends, found by
// bisection between a point in the void (void) and a point in the material (solid), each given as the coordinate along
// the axis; at returns the section point for a coordinate.
func scanEdge(loops [][]r3.Vec, at func(c float64) r3.Vec, void, solid float64) float64 {
	lo, hi := void, solid
	for i := 0; i < 40; i++ {
		m := (lo + hi) / 2
		if insideLoops(loops, at(m)) == insideLoops(loops, at(solid)) {
			hi = m
		} else {
			lo = m
		}
	}
	return (lo + hi) / 2
}

// placedPivotBlock returns segment seg's block at the +u (end 1) or -u (end 0) end, in the world at turn 0.
func placedPivotBlock(t *testing.T, r *run, seg Segment, end int) *decad.Body {
	t.Helper()
	proto, err := r.pivotBlock()
	require.NoError(t, err)
	sgn := float64(2*end - 1)
	b, err := r.toSegment(seg, sgn, proto)
	require.NoError(t, err)
	return b
}

// pivotMesh tessellates body to tolerance tol (mm).
func pivotMesh(t *testing.T, body *decad.Body, tol float64) *decad.Mesh {
	t.Helper()
	require.NoError(t, heldcheck.Run(t.Context(), body))
	m, err := body.Tessellate(t.Context(), units.Millimeters(tol))
	require.NoError(t, err)
	return m
}

// pivotMeshGap returns the distance between the triangles of a that keep accepts (all of them when
// keep is nil) and the triangles of b moved by shift. keep takes a triangle's centre.
// It returns MeshDistance, not Lower: the callers hold their limit against the uncharged triangle distance, with neither
// tessellation bound taken off.
func pivotMeshGap(t *testing.T, a *decad.Mesh, keep func(c r3.Vec) bool, b *decad.Mesh, shift r3.Vec) float64 {
	t.Helper()
	var faces [][3]int
	vs := a.Vertices()
	for _, tri := range a.Triangles() {
		c := vs[tri[0]].Add(vs[tri[1]]).Add(vs[tri[2]]).Scale(1.0 / 3)
		if keep == nil || keep(c) {
			faces = append(faces, tri)
		}
	}
	// The kept triangles carry the whole mesh's bound.
	body, err := decad.NewMeshBody(t.Context(), vs, faces)
	require.NoError(t, err)
	ma, err := decad.NewMeshBodySurface(t.Context(), body, a.Bound())
	require.NoError(t, err)
	whole, err := decad.NewMeshSurface(t.Context(), b)
	require.NoError(t, err)
	move, err := r3.Translation(shift)
	require.NoError(t, err)
	mb, err := whole.Transformed(t.Context(), move)
	require.NoError(t, err)
	d, err := ma.Distance(t.Context(), mb)
	require.NoError(t, err)
	return d.MeshDistance.Value.Base()
}
