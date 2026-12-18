package mechanicalnand_test

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

// requireSurface checks the finished mesh at a point after shifting a slide into contact.
func requireSurface(t *testing.T, mesh *decad.Mesh, shift, point r3.Vec) {
	t.Helper()
	vertices := mesh.Vertices()
	p := point.Sub(shift)
	for _, tri := range mesh.Triangles() {
		a, b, c := vertices[tri[0]], vertices[tri[1]], vertices[tri[2]]
		normal, ok := b.Sub(a).Cross(c.Sub(a)).Normalize()
		if !ok || math.Abs(normal.Dot(p.Sub(a))) > 1e-6 {
			continue
		}
		if b.Sub(a).Cross(p.Sub(a)).Dot(normal) >= -1e-6 &&
			c.Sub(b).Cross(p.Sub(b)).Dot(normal) >= -1e-6 &&
			a.Sub(c).Cross(p.Sub(c)).Dot(normal) >= -1e-6 {
			return
		}
	}
	t.Fatalf("no surface at (%g, %g, %g)", point.X, point.Y, point.Z)
}
