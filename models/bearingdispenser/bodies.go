package bearingdispenser

import "github.com/lestrrat-3d/decad-gallery/internal/viewer"

// Bodies lists the assembly's parts, in their assembled places.
func Bodies(m *Model) []viewer.Part {
	part := func(name, group string) viewer.Part { return viewer.Part{Name: name, Group: []string{group}} }
	out := []viewer.Part{part("body", HousingContainer), part("floor", HousingContainer),
		part("left-lever", LeverContainer), part("right-lever", LeverContainer)}
	out[0].Body, out[1].Body, out[2].Body, out[3].Body = m.Body, m.Floor, m.Levers[0], m.Levers[1]
	if m.Adapter != nil {
		adapter := part("wall-adapter", AdapterContainer)
		adapter.Body = m.Adapter
		out = append(out, adapter)
	}
	for i, side := range []string{"left", "right"} {
		bolt, nut := part(side+"-bolt", BoltContainer), part(side+"-nut", NutContainer)
		bolt.Body, nut.Body = m.Bolts[i].Body, m.Nuts[i].Body
		out = append(out, bolt, nut)
	}
	return out
}
