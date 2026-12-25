package nandgate

// CI: isolated-tests

import (
	"fmt"
	"math"
	"testing"

	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// Every slider stays on the plate whichever way the module is held: its pin is caught in it, and the pin's head is
// caught under the plate. Lifted as far as that play allows, the carriage still meets its stop.
func TestSlidersAreHeldDown(t *testing.T) {
	t.Parallel()
	const (
		rise = trackEase*math.Sqrt2 + 0.1        // more than the pin's play under the sloping groove roof
		lift = footCatch - gap - footFloor + 0.1 // more than the slider's play on its pin
		play = rise + lift - 0.2                 // all of it together
	)
	pose := SolveTree(pressed(0)) // the first two outputs stand at their far stop
	p, _, err := assemblePose(t.Context(), pose)
	require.NoError(t, err)
	blocked := func(what string, mover string, by r3.Vec, against string, want bool) {
		moved, err := atBody(t.Context(), p, mover, by)
		require.NoError(t, err, what)
		hit, err := p.overlaps(t.Context(), moved, p.parts[against])
		require.NoError(t, err, what)
		require.Equal(t, want, hit, what)
	}
	for gate := 1; gate <= 2; gate++ { // one module with its output on each lane
		base := fmt.Sprintf("base %d", gate)
		for _, name := range []string{"input A", "input B", "carrier", "carriage", "shuttle"} {
			slider := fmt.Sprintf("%s %d", name, gate)
			pin := fmt.Sprintf("%s pin %d", name, gate)
			blocked(slider+" rests free of its pin", slider, r3.Vec{}, pin, false)
			blocked(slider+" lifts off its pin", slider, r3.Vec{Z: lift}, pin, true)
			blocked(pin+" rests free of the plate", pin, r3.Vec{}, base, false)
			blocked(pin+" pulls up through the plate", pin, r3.Vec{Z: rise}, base, true)
			blocked(pin+" drops out of its slider", pin, r3.Vec{Z: -lift}, slider, true)
		}
		carriage := fmt.Sprintf("carriage %d", gate)
		blocked(carriage+" passes its stop when lifted", carriage, r3.Vec{X: 0.1, Z: play}, base, true)
	}
}
