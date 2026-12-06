package meshgap

import (
	"math"
	"slices"

	"github.com/lestrrat-3d/r3"
)

// TranslationBuffer owns the reused triangles and tree nodes of a translated
// mesh. Each worker needs its own buffer. A result is valid until the buffer
// is next used.
type TranslationBuffer struct {
	triangles []triangle
	nodes     []node
}

// TranslatedUsing shifts the held coordinates by offset and keeps the tree's
// topology. It returns false if the shifted inputs might leave the bounded
// clearance path, or if the source and destination buffers alias.
func (m Mesh) TranslatedUsing(offset r3.Vec, buffer *TranslationBuffer) (Mesh, bool) {
	if buffer == nil || len(m.triangles) == 0 || !m.clearanceEligible {
		return Mesh{}, false
	}
	if len(buffer.triangles) != 0 && &m.triangles[0] == &buffer.triangles[0] {
		return Mesh{}, false
	}
	magnitude := m.inputMagnitude + maxComponentMagnitude(offset)
	if !(magnitude <= clearanceFastPathLimit) {
		return Mesh{}, false
	}

	// Float addition is monotone, so moving each box endpoint encloses
	// exactly the same translated vertices as recomputing the extrema.
	buffer.triangles = slices.Grow(buffer.triangles[:0], len(m.triangles))[:len(m.triangles)]
	for i, t := range m.triangles {
		for j, p := range t.p {
			t.p[j] = p.Add(offset)
		}
		t.lo, t.hi = t.lo.Add(offset), t.hi.Add(offset)
		buffer.triangles[i] = t
	}
	buffer.nodes = slices.Grow(buffer.nodes[:0], len(m.nodes))[:len(m.nodes)]
	for i, n := range m.nodes {
		n.lo, n.hi = n.lo.Add(offset), n.hi.Add(offset)
		buffer.nodes[i] = n
	}
	m.triangles, m.nodes = buffer.triangles, buffer.nodes
	m.lo, m.hi = m.lo.Add(offset), m.hi.Add(offset)
	m.inputMagnitude = magnitude
	return m, true
}

func maxComponentMagnitude(v r3.Vec) float64 {
	return max(math.Abs(v.X), math.Abs(v.Y), math.Abs(v.Z))
}
