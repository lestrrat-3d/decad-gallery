package meshgap

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/r3"
)

// Bounds returns the least and greatest corner of the box that holds every vertex of the mesh.
func (m Mesh) Bounds() (r3.Vec, r3.Vec) { return m.lo, m.hi }

// Rotated returns the mesh turned by angle radians, right-handed, about the line through the origin along axis.
// It keeps the triangle order and the tree shape of m and refits only the boxes, so it costs a pass over the
// triangles where New also sorts them; a sampled turn that needs the mesh at hundreds of angles uses it. The
// displacement bound is unchanged because a rotation moves every point by the same rigid map. The boxes are
// exact for the turned triangles, though a tree built for the unturned mesh splits less tightly than a fresh one.
//
// The axis must be finite and not zero, and the angle finite. This reads immutable mesh data and may run
// concurrently on the same Mesh.
func (m Mesh) Rotated(axis r3.Vec, angle float64) (Mesh, error) {
	return m.rotated(axis, angle, nil)
}

// RotationBuffer owns reusable storage for RotatedUsing. A returned mesh is valid until the next call using this
// buffer. The buffer must not be used concurrently or used to rotate one of its own previous results.
type RotationBuffer struct {
	triangles []triangle
	nodes     []node
}

// RotatedUsing returns the same mesh as Rotated, reusing storage held by buffer. The caller must not retain the
// returned mesh across the next use of buffer; each concurrent worker needs its own buffer.
func (m Mesh) RotatedUsing(axis r3.Vec, angle float64, buffer *RotationBuffer) (Mesh, error) {
	if buffer == nil {
		return Mesh{}, fmt.Errorf("meshgap: nil rotation buffer")
	}
	if len(m.triangles) > 0 && len(buffer.triangles) > 0 && &m.triangles[0] == &buffer.triangles[0] {
		return Mesh{}, fmt.Errorf("meshgap: rotation input aliases buffer")
	}
	return m.rotated(axis, angle, buffer)
}

func (m Mesh) rotated(axis r3.Vec, angle float64, buffer *RotationBuffer) (Mesh, error) {
	if len(m.triangles) == 0 {
		return Mesh{}, fmt.Errorf("meshgap: empty mesh")
	}
	n := axis.Len()
	if !finite(n) || n == 0 || !finite(angle) {
		return Mesh{}, fmt.Errorf("meshgap: invalid rotation")
	}
	u := axis.Scale(1 / n)
	c, s := math.Cos(angle), math.Sin(angle)
	turn := func(v r3.Vec) r3.Vec {
		return v.Scale(c).Add(u.Cross(v).Scale(s)).Add(u.Scale(u.Dot(v) * (1 - c)))
	}
	out := Mesh{bound: m.bound, clearanceEligible: m.clearanceEligible}
	if buffer == nil {
		out.triangles = make([]triangle, len(m.triangles))
	} else {
		if cap(buffer.triangles) < len(m.triangles) {
			buffer.triangles = make([]triangle, len(m.triangles))
		} else {
			buffer.triangles = buffer.triangles[:len(m.triangles)]
		}
		out.triangles = buffer.triangles
	}
	for i, t := range m.triangles {
		var r triangle
		for j, p := range t.p {
			r.p[j] = turn(p)
			if !finite(r.p[j].X) || !finite(r.p[j].Y) || !finite(r.p[j].Z) {
				return Mesh{}, fmt.Errorf("meshgap: nonfinite vertex after rotation")
			}
			if math.Abs(r.p[j].X) > clearanceFastPathLimit || math.Abs(r.p[j].Y) > clearanceFastPathLimit ||
				math.Abs(r.p[j].Z) > clearanceFastPathLimit {
				out.clearanceEligible = false
			}
		}
		r.lo, r.hi = r.p[0], r.p[0]
		for _, p := range r.p[1:] {
			r.lo, r.hi = extend(r.lo, r.hi, p)
		}
		out.triangles[i] = r
	}
	if buffer == nil {
		out.nodes = make([]node, len(m.nodes))
	} else {
		if cap(buffer.nodes) < len(m.nodes) {
			buffer.nodes = make([]node, len(m.nodes))
		} else {
			buffer.nodes = buffer.nodes[:len(m.nodes)]
		}
		out.nodes = buffer.nodes
	}
	copy(out.nodes, m.nodes)
	// A child's index is greater than its parent's, so one pass from the last node to the first refits each box
	// from boxes that are already final.
	for i := len(out.nodes) - 1; i >= 0; i-- {
		nd := &out.nodes[i]
		if nd.left >= 0 {
			l, r := out.nodes[nd.left], out.nodes[nd.right]
			nd.lo, nd.hi = extend(l.lo, l.hi, r.lo)
			nd.lo, nd.hi = extend(nd.lo, nd.hi, r.hi)
			continue
		}
		nd.lo, nd.hi = out.triangles[nd.start].lo, out.triangles[nd.start].hi
		for _, t := range out.triangles[nd.start:nd.end] {
			nd.lo, nd.hi = extend(nd.lo, nd.hi, t.lo)
			nd.lo, nd.hi = extend(nd.lo, nd.hi, t.hi)
		}
	}
	out.lo, out.hi = out.nodes[0].lo, out.nodes[0].hi
	out.inputMagnitude = max(maxComponentMagnitude(out.lo), maxComponentMagnitude(out.hi))
	return out, nil
}
