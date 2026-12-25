package nandgate

// CI: isolated-tests

import (
	"fmt"
	"testing"

	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// Every slider stays on the plate whichever way the pair is held: its pin is caught in it, the pin's head is caught
// under the plate, and the shuttle is caught under the lever. The pose tests hold the other half, that nothing binds.
func TestSlidersAreHeldDown(t *testing.T) {
	t.Parallel()
	p, _, err := assemblePose(t.Context(), SolvePair(Released, Pressed, Pressed, true))
	require.NoError(t, err)
	blocked := func(what string, mover string, by r3.Vec, against string, want bool) {
		moved, err := atBody(t.Context(), p, mover, by)
		require.NoError(t, err, what)
		hit, err := p.overlaps(t.Context(), moved, p.parts[against])
		require.NoError(t, err, what)
		require.Equal(t, want, hit, what)
	}
	for gate := 1; gate <= 2; gate++ {
		base := fmt.Sprintf("base %d", gate)
		for _, name := range []string{"input A", "input B", "carrier", "carriage"} {
			slider := fmt.Sprintf("%s %d", name, gate)
			pin := fmt.Sprintf("%s pin %d", name, gate)
			blocked(slider+" rests free of its pin", slider, r3.Vec{}, pin, false)
			blocked(slider+" lifts off its pin", slider, r3.Vec{Z: 0.5}, pin, true)
			blocked(pin+" rests free of the plate", pin, r3.Vec{}, base, false)
			blocked(pin+" pulls up through the plate", pin, r3.Vec{Z: 0.5}, base, true)
			blocked(pin+" drops out of its slider", pin, r3.Vec{Z: -0.5}, slider, true)
		}
		shuttle := fmt.Sprintf("shuttle %d", gate)
		blocked(shuttle+" lifts off the plate", shuttle, r3.Vec{Z: 1}, fmt.Sprintf("lever %d", gate), true)
	}
}
