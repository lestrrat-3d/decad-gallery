package nandgate

import (
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

// sliced cuts a mesh at height z and returns the cut's pieces.
func sliced(mesh *decad.Mesh, z float64) [][2]r3.Vec {
	var out [][2]r3.Vec
	v := mesh.Vertices()
	for _, t := range mesh.Triangles() {
		var ends []r3.Vec
		for i := range 3 {
			a, b := v[t[i]], v[t[(i+1)%3]]
			if (a.Z > z) != (b.Z > z) {
				ends = append(ends, a.Add(b.Sub(a).Scale((z-a.Z)/(b.Z-a.Z))))
			}
		}
		if len(ends) == 2 {
			out = append(out, [2]r3.Vec{ends[0], ends[1]})
		}
	}
	return out
}

// toPiece is the distance from p to a piece of a section.
func toPiece(p r3.Vec, s [2]r3.Vec) float64 {
	d := s[1].Sub(s[0])
	t := 0.0
	if l := d.Dot(d); l > 0 {
		t = math.Min(math.Max(p.Sub(s[0]).Dot(d)/l, 0), 1)
	}
	return p.Sub(s[0].Add(d.Scale(t))).Len()
}

// thinnestBeside is the least distance at height z between the hook's window, with the cut behind it, and the slider's
// outer sides. It is read off the finished part, and is infinite when the section lacks either of them.
func thinnestBeside(mesh *decad.Mesh, z float64) (float64, r3.Vec) {
	var inner, outer [][2]r3.Vec
	for _, s := range sliced(mesh, z) {
		mid := s[0].Add(s[1]).Scale(.5)
		switch {
		case math.Abs(mid.Y) > windowY+0.1:
			outer = append(outer, s)
		case mid.X > carriageHook-windowChamf-1 && mid.X < carriageHook+fingerEnd+0.1:
			inner = append(inner, s)
		}
	}
	least, where := math.Inf(1), r3.Vec{}
	// Two pieces that do not cross are nearest at an end of one of them.
	for _, i := range inner {
		for _, o := range outer {
			for k := range 2 {
				if d := toPiece(i[k], o); d < least {
					least, where = d, i[k]
				}
				if d := toPiece(o[k], i); d < least {
					least, where = d, o[k]
				}
			}
		}
	}
	return least, where
}
