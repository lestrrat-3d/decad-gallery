package spinningwheel_test

import (
	"context"
	"math"
	"sync"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// Boundary separation alone does not exclude containment. Test vertices of every possible component as well.
func (s collisionShape) meshSeparation(other collisionShape) (float64, bool) {
	return prepareShape(s).separation(prepareShape(other))
}

// meshSeparationBy is meshSeparation requiring the boundary gap to exceed limit millimetres after both bounds.
func (s collisionShape) meshSeparationBy(other collisionShape, limit float64) (float64, bool) {
	return prepareShape(s).separationBy(prepareShape(other), limit)
}

// preparedShape is a collision shape whose decad.MeshSurface is built on first use and then reused.
// sync.OnceValues makes the build safe when several goroutines share one shape, and copies share the result.
type preparedShape struct {
	collisionShape
	mesh func() (*decad.MeshSurface, error)
}

func prepareShape(s collisionShape) preparedShape {
	return preparedShape{collisionShape: s, mesh: sync.OnceValues(func() (*decad.MeshSurface, error) {
		ctx := context.Background()
		body, err := decad.NewMeshBody(ctx, s.points, s.triangles)
		if err != nil {
			return nil, err
		}
		return decad.NewMeshBodySurface(ctx, body, units.Millimeters(s.bound))
	})}
}

// surfaceGap returns the lower bound of the distance between a and b after both bounds.
func surfaceGap(a, b *decad.MeshSurface) (float64, error) {
	d, err := a.Distance(context.Background(), b)
	if err != nil {
		return 0, err
	}
	return d.Lower().Base(), nil
}

func (s preparedShape) separation(other preparedShape) (float64, bool) {
	a, err := s.mesh()
	if err != nil {
		return 0, false
	}
	b, err := other.mesh()
	if err != nil {
		return 0, false
	}
	clear, err := a.ProveFartherThan(context.Background(), b, units.Millimeters(0))
	if err != nil {
		return 0, false
	}
	if !clear {
		gap, err := surfaceGap(a, b)
		if err != nil {
			return 0, false
		}
		return gap, false
	}
	if s.contains(other) {
		return 0, false
	}
	return 0, true
}

// separationBy is meshSeparationBy on shapes whose meshes may already be built.
func (s preparedShape) separationBy(other preparedShape, limit float64) (float64, bool) {
	a, err := s.mesh()
	if err != nil {
		return 0, false
	}
	b, err := other.mesh()
	if err != nil {
		return 0, false
	}
	clear, err := a.ProveFartherThan(context.Background(), b, units.Millimeters(limit))
	if err != nil {
		return 0, false
	}
	gap, err := surfaceGap(a, b)
	if err != nil || !clear {
		return gap, false
	}
	// The surface check proved the meshes apart, so no connected component crosses the other.
	// Each component is then wholly inside or wholly outside, and one vertex per component decides it.
	if s.contains(other) {
		return 0, false
	}
	return gap, true
}

// contains checks one vertex per component after the surface check proves that no component crosses either mesh.
func (s preparedShape) contains(other preparedShape) bool {
	for _, p := range componentRepresentatives(s.collisionShape) {
		if meshContains(other.collisionShape, p) {
			return true
		}
	}
	for _, p := range componentRepresentatives(other.collisionShape) {
		if meshContains(s.collisionShape, p) {
			return true
		}
	}
	return false
}

// componentRepresentatives returns one vertex of each connected component of the triangle mesh.
// Vertices that no triangle uses are their own components, so none is skipped.
func componentRepresentatives(s collisionShape) []r3.Vec {
	parent := make([]int, len(s.points))
	for i := range parent {
		parent[i] = i
	}
	root := func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	for _, f := range s.triangles {
		parent[root(f[1])] = root(f[0])
		parent[root(f[2])] = root(f[0])
	}
	seen := make(map[int]struct{})
	var reps []r3.Vec
	for i, p := range s.points {
		r := root(i)
		if _, ok := seen[r]; ok {
			continue
		}
		seen[r] = struct{}{}
		reps = append(reps, p)
	}
	return reps
}

func meshContains(s collisionShape, p r3.Vec) bool {
	angle := 0.0
	for _, f := range s.triangles {
		a, b, c := s.points[f[0]].Sub(p), s.points[f[1]].Sub(p), s.points[f[2]].Sub(p)
		la, lb, lc := a.Len(), b.Len(), c.Len()
		denom := la*lb*lc + a.Dot(b)*lc + b.Dot(c)*la + c.Dot(a)*lb
		angle += 2 * math.Atan2(a.Dot(b.Cross(c)), denom)
	}
	return math.Abs(angle) > 2*math.Pi
}
