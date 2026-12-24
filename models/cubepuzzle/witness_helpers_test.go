package cubepuzzle

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// Mesh chords of the retention checks, as in instructions.md "Part fits": corner pieces use 0.025 (Decad refuses 0.01
// there), K hemispheres 0.02, edge pieces 0.015 (the faceted end of the J3 round holds a mesh bound of 0.010 to 0.012,
// and Decad refuses a finer chord), every other body 0.01.
const (
	chordCorner     = 0.025
	chordHemisphere = 0.02
	chordEdge       = 0.015
	chordFit        = 0.01
)

// locate returns where the point lies in the body, with the chord as the tessellation tolerance of the query.
func locate(t *testing.T, name string, body *decad.Body, point r3.Vec, chord float64) decad.PointLocation {
	t.Helper()
	got, err := body.LocatePoint(t.Context(), point, units.Millimeters(chord))
	require.NoError(t, err, "%s", name)
	return got
}

// requireWitnessLocation requires the point to lie at want in the body.
func requireWitnessLocation(t *testing.T, name string, body *decad.Body, point r3.Vec, want decad.PointLocation,
	chord float64) {
	t.Helper()
	require.Equal(t, want, locate(t, name, body, point, chord), "%s at (%.4f, %.4f, %.4f)", name, point.X, point.Y,
		point.Z)
}

// meshSide tessellates the body at the chord and reports on which side of the verified mesh the point lies. It decides
// only when the point is farther from the mesh than the mesh bound, so the true boundary lies between the point and the
// mesh surface's far side: then three rays in fixed directions must agree on the parity of their crossings.
func meshSide(t *testing.T, name string, b *decad.Body, chord float64, q r3.Vec) (inside, decided bool) {
	t.Helper()
	require.NoError(t, heldcheck.Run(t.Context(), b))
	m, err := b.Tessellate(t.Context(), units.Millimeters(chord), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err, "%s mesh at chord %g", name, chord)
	require.True(t, m.BoundaryVerified(), "%s boundary is not verified", name)
	vs, tris := m.Vertices(), m.Triangles()
	g, err := decad.NewMeshSurface(t.Context(), m)
	require.NoError(t, err, "%s gap mesh", name)
	r, err := g.DistanceToPoint(t.Context(), q)
	require.NoError(t, err, "%s point distance", name)
	if r.MeshDistance.Value.Base()-m.Bound().Base() <= 1e-6 {
		return false, false
	}
	votes := 0
	for _, dir := range []r3.Vec{{X: 0.5773, Y: 0.3137, Z: 0.7541}, {X: -0.2711, Y: 0.8219, Z: 0.5017},
		{X: 0.1013, Y: -0.4421, Z: 0.8909}} {
		crossings := 0
		for _, tri := range tris {
			if rayHits(q, dir, vs[tri[0]], vs[tri[1]], vs[tri[2]]) {
				crossings++
			}
		}
		votes += crossings % 2
	}
	if votes != 0 && votes != 3 {
		return false, false
	}
	return votes == 3, true
}

// rayHits is the Moller-Trumbore test for the ray from o along d, counting hits ahead of the origin.
func rayHits(o, d, a, b, c r3.Vec) bool {
	e1, e2 := b.Sub(a), c.Sub(a)
	pv := d.Cross(e2)
	det := e1.Dot(pv)
	if math.Abs(det) < 1e-14 {
		return false
	}
	inv := 1 / det
	tv := o.Sub(a)
	u := tv.Dot(pv) * inv
	if u < 0 || u > 1 {
		return false
	}
	qv := tv.Cross(e1)
	v := d.Dot(qv) * inv
	if v < 0 || u+v > 1 {
		return false
	}
	return e2.Dot(qv)*inv > 1e-12
}

// requireInside requires the point to lie inside the body. Decad's own query decides first (exact records, or the
// operation history of a mesh Boolean). A mesh body leaves a point undecided unless it lies deep enough that a ball
// round it exceeds the body's whole symmetric-difference bound; such a point may still lie farther from the verified
// mesh than its bound, and then meshSide decides it.
func requireInside(t *testing.T, name string, b *decad.Body, q r3.Vec, chord float64) {
	t.Helper()
	switch got := locate(t, name, b, q, chord); got {
	case decad.PointInside:
		return
	case decad.PointUndecided:
		inside, decided := meshSide(t, name, b, chord, q)
		require.True(t, decided, "%s at (%.4f, %.4f, %.4f): Decad and the mesh leave the witness undecided", name, q.X,
			q.Y, q.Z)
		require.True(t, inside, "%s at (%.4f, %.4f, %.4f) is outside by the mesh", name, q.X, q.Y, q.Z)
	default:
		require.Failf(t, "witness not inside", "%s at (%.4f, %.4f, %.4f) is %v", name, q.X, q.Y, q.Z, got)
	}
}

// movedBody is a body displaced by a pure translation: the displaced body holds a point exactly when the body holds the
// point moved back by the displacement.
type movedBody struct {
	name   string
	body   *decad.Body
	chord  float64
	offset r3.Vec
}

// requireHolds requires the displaced body to hold the point, which is the body locating the point moved back.
func (m movedBody) requireHolds(t *testing.T, point r3.Vec) {
	t.Helper()
	requireInside(t, m.name+" displaced", m.body, point.Sub(m.offset), m.chord)
}

// requireCornerHolds requires the canonical corner (before its tiles) to hold the point once moved back by offset. The
// corner is a mesh Boolean whose foot blob Decad leaves undecided, so its own query decides nothing and the verified
// mesh decides (requireInside at chord 0.025): the nearest witness, the R4 point 0.02 outside the Rin sphere (inside the piece's Rin face), lies 0.0251
// from the mesh, beyond the mesh bound of 0.0221. If a change shrinks that margin the check fails as undecided. The
// Rin ball is an operand of the corner (pieceOperands) and an exact record, so the same point must also lie outside it
// by Decad's exact query.
func (f *retention) requireCornerHolds(t *testing.T, point, offset r3.Vec) {
	t.Helper()
	q := point.Sub(offset)
	requireInside(t, "corner", f.Corner(t), q, chordCorner)
	requireWitnessLocation(t, "BallRin", f.cornerBallRin(t), q, decad.PointOutside, chordFit)
}
