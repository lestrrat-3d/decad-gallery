package nandgate

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// A module joined behind another, in line or half a gate to the side, is held along X, across Y and against lifting.
// Past the clips' ridges it lifts away.
func TestBasesJoin(t *testing.T) {
	t.Parallel()
	for _, side := range []float64{0, 2 * laneA, -2 * laneA} {
		p := posed{doc: decad.New(), parts: map[string]*decad.Body{}}
		first, err := Base(t.Context(), p.doc)
		require.NoError(t, err)
		next, err := Base(t.Context(), p.doc)
		require.NoError(t, err)
		seat := r3.Vec{X: nextX, Y: side}
		for _, m := range []struct {
			name string
			by   r3.Vec
			hit  bool
		}{
			{"seated", r3.Vec{}, false}, {"pulled away", r3.Vec{X: 0.3}, true}, {"pushed in", r3.Vec{X: -0.3}, true},
			{"pushed aside", r3.Vec{Y: 0.3}, true}, {"pushed to the other side", r3.Vec{Y: -0.3}, true},
			{"lifted", r3.Vec{Z: 0.6}, true}, {"pressed down", r3.Vec{Z: -0.6}, true}, {"lifted off", r3.Vec{Z: 6}, false},
		} {
			moved, err := at(t.Context(), next, seat.Add(m.by))
			require.NoError(t, err, m.name)
			hit, err := p.overlaps(t.Context(), moved, first)
			require.NoError(t, err, m.name)
			require.Equal(t, m.hit, hit, "%s, %g to the side", m.name, side)
		}
	}
}
