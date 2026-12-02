package meshgap_test

import (
	"math"

	"github.com/lestrrat-3d/r3"
)

// cubeSurface returns the triangles of a cube surface of the given half size about center, each face split into n by n
// squares. Faces do not share vertices, which the clearance queries do not need.
func cubeSurface(center r3.Vec, half float64, n int) ([]r3.Vec, [][3]int) {
	var vs []r3.Vec
	var fs [][3]int
	at := func(axis int, sign float64, a, b float64) r3.Vec {
		c := [3]float64{}
		c[axis] = sign * half
		c[(axis+1)%3] = a
		c[(axis+2)%3] = b
		return r3.Vec{X: c[0], Y: c[1], Z: c[2]}.Add(center)
	}
	for axis := range 3 {
		for _, sign := range []float64{-1, 1} {
			for i := range n {
				for j := range n {
					a0 := -half + 2*half*float64(i)/float64(n)
					a1 := -half + 2*half*float64(i+1)/float64(n)
					b0 := -half + 2*half*float64(j)/float64(n)
					b1 := -half + 2*half*float64(j+1)/float64(n)
					k := len(vs)
					vs = append(vs, at(axis, sign, a0, b0), at(axis, sign, a1, b0), at(axis, sign, a1, b1), at(axis, sign, a0, b1))
					fs = append(fs, [3]int{k, k + 1, k + 2}, [3]int{k, k + 2, k + 3})
				}
			}
		}
	}
	return vs, fs
}

// rotateAbout returns the vertices turned about the axis through the origin by the angle in radians.
func rotateAbout(axis r3.Vec, angle float64, vs []r3.Vec) []r3.Vec {
	u := axis.Scale(1 / axis.Len())
	c, s := math.Cos(angle), math.Sin(angle)
	out := make([]r3.Vec, len(vs))
	for i, v := range vs {
		out[i] = v.Scale(c).Add(u.Cross(v).Scale(s)).Add(u.Scale(u.Dot(v) * (1 - c)))
	}
	return out
}
