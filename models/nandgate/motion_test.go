package nandgate

// CI: isolated-tests

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// The last output is NAND of the first two gates' outputs, each NAND of its own inputs, however the inputs got there.
func TestGatesFollowNAND(t *testing.T) {
	t.Parallel()
	for state := range 16 {
		on := func(i int) bool { return state>>i&1 != 0 }
		first, second := nand(on(0), on(1)), nand(on(2), on(3))
		for from := range 16 {
			pose := SolveTree(pressed(from)).Move(pressed(state))
			require.Equal(t, first, pose.First.Output(), "gate 1, %04b to %04b", from, state)
			require.Equal(t, second, pose.Second.Output(), "gate 2, %04b to %04b", from, state)
			require.Equal(t, nand(first, second), pose.Third.Output(), "gate 3, %04b to %04b", from, state)
		}
	}
}

// Every output makes its whole stroke, also behind another gate and with the play in between against it.
func TestOutputsMoveFully(t *testing.T) {
	t.Parallel()
	for i, pose := range strokes(1) {
		for gate, g := range []Gate{pose.First, pose.Second, pose.Third} {
			if g.Output() {
				require.InDelta(t, stroke, g.Carriage, 0.01, "stroke %d, gate %d", i, gate+1)
			} else {
				require.LessOrEqual(t, g.Carriage, 0.0, "stroke %d, gate %d", i, gate+1)
				require.Greater(t, g.Carriage, -overrun, "stroke %d, gate %d", i, gate+1)
			}
		}
	}
}

// Every pair of parts keeps its clearance through every way one input can change.
func TestPartsStayClear(t *testing.T) {
	t.Parallel()
	poses := strokes(4)
	require.NoError(t, everyPose(len(poses), func(i int) ([]string, error) { return tooClose(t.Context(), poses[i], Placements(poses[i])) }))
}

// The parts stay clear with every input pushed or pulled right against its stop, past where a button leaves it.
func TestPartsStayClearAtStops(t *testing.T) {
	t.Parallel()
	poses := atStops()
	require.NoError(t, everyPose(len(poses), func(i int) ([]string, error) { return tooClose(t.Context(), poses[i], Placements(poses[i])) }))
}

// An input 0.1 mm into the bar is found, both where the two push and where the input has just gone back from the bar.
func TestInputInsideBarIsFound(t *testing.T) {
	t.Parallel()
	for _, pose := range nearBar() {
		for _, input := range []string{"input A 3", "input B 3"} {
			hits, err := tooClose(t.Context(), pose, Placements(pose))
			require.NoError(t, err)
			require.Empty(t, hits)
			hits, err = tooClose(t.Context(), pose, shifted(Placements(pose), input, 0.1))
			require.NoError(t, err)
			require.Contains(t, strings.Join(hits, "; "), input+" / bar 3", "gap %.4f", barGap(pose.Third))
		}
	}
}

// The inputs and the bar they push share no volume in any pose, checked on the solids themselves.
func TestInputsNeverOverlapBar(t *testing.T) {
	t.Parallel()
	poses := barPoses(append(strokes(4), atStops()...))
	require.NotEmpty(t, poses)
	require.NoError(t, everyPose(len(poses), func(i int) ([]string, error) { return barOverlaps(t.Context(), poses[i], 0) }))
	require.Less(t, barGap(poses[0]), 2*contact, "the first pose must push the bar")
	for _, x := range []float64{0.002, 0.005, 0.1} {
		hits, err := barOverlaps(t.Context(), poses[0], x)
		require.NoError(t, err)
		require.Len(t, hits, 2, "inputs moved %g toward the bar", x)
	}
}

// In each state every driven part touches its driver, and the levers stay under their keys.
func TestPartsAreDriven(t *testing.T) {
	t.Parallel()
	for _, state := range []int{0b0000, 0b0111, 0b1111} {
		t.Run(fmt.Sprintf("%04b", state), func(t *testing.T) {
			t.Parallel()
			pose := SolveTree(pressed(state))
			p, _, err := assemblePose(t.Context(), pose)
			require.NoError(t, err)
			for _, d := range drives(pose) {
				what := d.driven + " against " + d.driver
				moved, err := atBody(t.Context(), p, d.driven, d.by)
				require.NoError(t, err, what)
				hit, err := p.overlaps(t.Context(), moved, p.parts[d.driver])
				require.NoError(t, err, what)
				require.True(t, hit, "%s: they are not touching", what)
			}
			for gate := 1; gate <= 3; gate++ {
				lifted, err := atBody(t.Context(), p, fmt.Sprintf("lever %d", gate), r3.Vec{Z: 0.5})
				require.NoError(t, err)
				hit, err := p.overlaps(t.Context(), lifted, p.parts[fmt.Sprintf("lever key %d", gate)])
				require.NoError(t, err)
				require.True(t, hit, "lever %d can lift off", gate)
			}
		})
	}
}
