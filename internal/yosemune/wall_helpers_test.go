package yosemune_test

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

type wallTriangle struct {
	p [3]r3.Vec
	n r3.Vec
}

type wallResult struct {
	Minimum float64
	Witness r3.Vec
}

// minimumParallelWall measures opposing planar surfaces over their common
// projected area. The solid-angle check selects material rather than air.
// The mesh bound covers the position of each of the two surfaces.
func minimumParallelWall(ctx context.Context, body *decad.Body) (wallResult, error) {
	mesh, err := body.Tessellate(ctx, units.Millimeters(.001), decad.WithVerification(decad.VerifyAll))
	if err != nil {
		return wallResult{}, err
	}
	vertices := mesh.Vertices()
	indices := mesh.Triangles()
	triangles := make([]wallTriangle, 0, len(indices))
	for _, ids := range indices {
		p := [3]r3.Vec{vertices[ids[0]], vertices[ids[1]], vertices[ids[2]]}
		n, ok := p[1].Sub(p[0]).Cross(p[2].Sub(p[0])).Normalize()
		if ok {
			triangles = append(triangles, wallTriangle{p, n})
		}
	}
	result := wallResult{Minimum: math.Inf(1)}
	bound := mesh.Bound().Base()
	for i, a := range triangles {
		for _, b := range triangles[i+1:] {
			angle := a.n.Dot(b.n)
			if angle > -.999999 {
				continue
			}
			poly := coplanarOverlap(a, b)
			if len(poly) < 3 || polygonArea(poly, a.n) < 1e-7 {
				continue
			}
			centroid := polygonCentroid(poly)
			for _, p := range append(poly, centroid) {
				distance := p.Sub(b.p[0]).Dot(b.n) / angle
				// Test timber just inside the common footprint, away from polygon boundaries.
				interior := p.Scale(.99).Add(centroid.Scale(.01))
				interiorDistance := interior.Sub(b.p[0]).Dot(b.n) / angle
				if distance <= 0 || distance >= result.Minimum+2*bound {
					continue
				}
				mid := interior.Sub(a.n.Scale(interiorDistance / 2))
				if !insideSolid(mid, triangles) {
					continue
				}
				result.Minimum = max(0, distance-2*bound)
				result.Witness = mid
			}
		}
	}
	if math.IsInf(result.Minimum, 1) {
		return result, fmt.Errorf("no interior parallel-face wall candidates")
	}
	return result, nil
}

func coplanarOverlap(a, b wallTriangle) []r3.Vec {
	poly := make([]r3.Vec, 0, 6)
	for _, p := range b.p {
		poly = append(poly, p.Sub(a.n.Scale(p.Sub(a.p[0]).Dot(a.n))))
	}
	for i, p := range a.p {
		edge := a.p[(i+1)%3].Sub(p)
		dist := func(q r3.Vec) float64 { return edge.Cross(q.Sub(p)).Dot(a.n) }
		clipped := make([]r3.Vec, 0, len(poly)+1)
		for j, q := range poly {
			r := poly[(j+1)%len(poly)]
			u, v := dist(q), dist(r)
			if u >= 0 {
				clipped = append(clipped, q)
			}
			if (u >= 0) != (v >= 0) {
				clipped = append(clipped, q.Add(r.Sub(q).Scale(u/(u-v))))
			}
		}
		poly = clipped
		if len(poly) == 0 {
			break
		}
	}
	return poly
}

func polygonArea(poly []r3.Vec, normal r3.Vec) float64 {
	var area float64
	for i, p := range poly {
		area += p.Sub(poly[0]).Cross(poly[(i+1)%len(poly)].Sub(poly[0])).Dot(normal) / 2
	}
	return math.Abs(area)
}

func polygonCentroid(poly []r3.Vec) r3.Vec {
	var center r3.Vec
	for _, p := range poly {
		center = center.Add(p)
	}
	return center.Scale(1 / float64(len(poly)))
}

func insideSolid(p r3.Vec, triangles []wallTriangle) bool {
	var angleSum float64
	for _, face := range triangles {
		u, v, w := face.p[0].Sub(p), face.p[1].Sub(p), face.p[2].Sub(p)
		numerator := u.Dot(v.Cross(w))
		denominator := u.Len()*v.Len()*w.Len() + u.Dot(v)*w.Len() + v.Dot(w)*u.Len() + w.Dot(u)*v.Len()
		angleSum += 2 * math.Atan2(numerator, denominator)
	}
	return math.Abs(angleSum) > 2*math.Pi
}
