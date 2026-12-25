package nandgate

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// One press leaves the input held in, the next lets it out, and neither end of the travel is set by the pins.
func TestLatchHoldsAndReleases(t *testing.T) {
	t.Parallel()
	cycle := LatchCycle()
	end := func(i int) Latch { return cycle[i][len(cycle[i])-1] }
	require.InDelta(t, pressFull, end(0).Press, 1e-6, "the first press runs all the way in")
	require.Greater(t, end(1).Press, camEnd+0.3, "the button rests where the crank is locked")
	require.InDelta(t, stroke, end(1).Slide, 1e-6, "the input is held")
	require.InDelta(t, pressFull, end(2).Press, 1e-6, "so does the second press")
	require.InDelta(t, 0, end(3).Press, 1e-6, "the button comes all the way out")
	require.InDelta(t, 0, end(3).Slide, 1e-6, "the input is let go")
	for _, i := range []int{0, 2} {
		const stop = pressFull + stopPlay + gap
		past := end(i).push(stop)
		require.InDelta(t, stop, past[len(past)-1].Press, 1e-6, "stroke %d: the finger's pin has room past the base's stop", i)
	}
}

// On both presses the base stops the button, with the crank's and the finger's pins still clear of their slots' ends.
func TestBaseStopsBothPresses(t *testing.T) {
	t.Parallel()
	cycle := LatchCycle()
	for i, name := range map[int]string{0: "first press", 2: "second press"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			at := cycle[i][len(cycle[i])-1]
			for _, c := range []struct {
				past   float64
				stands bool // whether the base is in the way
			}{{stopPlay - 0.02, false}, {stopPlay + 0.02, true}, {stopPlay + 0.3, true}} {
				p, err := latchPose(t.Context(), at.pushedPast(c.past))
				require.NoError(t, err)
				for part, stands := range map[string]bool{"latch base 1": c.stands, "crank 1": false, "finger 1": false} {
					hit, err := p.overlaps(t.Context(), p.parts[part], p.parts["button 1"])
					require.NoError(t, err)
					require.Equal(t, stands, hit, "%s, %.2f past", part, c.past)
				}
			}
		})
	}
}

// Latched inputs work the gates.
func TestLatchesDriveGates(t *testing.T) {
	t.Parallel()
	for state := range 16 {
		var set [4]bool
		for i := range set {
			set[i] = state>>i&1 != 0
		}
		first, second := nand(set[0], set[1]), nand(set[2], set[3])
		pose := SolveLatched(set).Tree
		require.Equal(t, first, pose.First.Output(), "%04b", state)
		require.Equal(t, second, pose.Second.Output(), "%04b", state)
		require.Equal(t, nand(first, second), pose.Third.Output(), "%04b", state)
	}
}

func TestLatchStaysClear(t *testing.T) {
	t.Parallel()
	steps := latchSteps(16)
	require.NoError(t, everyPose(len(steps), func(i int) ([]string, error) {
		return latchTooClose(t.Context(), latchParts(steps[i], 1, r3.Vec{}, laneA))
	}))
}

// Four latches side by side clear each other and the gates they are joined to.
func TestLatchesFitGates(t *testing.T) {
	t.Parallel()
	sets := [][4]bool{{}, {true, true, true, true}, {true, false, false, true}}
	require.NoError(t, everyPose(len(sets), func(i int) ([]string, error) {
		return latchTooClose(t.Context(), LatchedPlacements(SolveLatched(sets[i])))
	}))
}

// The parts that work on each other do not overlap at rest, and block each other the way the latch needs.
func TestLatchBlocks(t *testing.T) {
	t.Parallel()
	pairs := [][2]string{{"latch base 1", "button 1"}, {"crank 1", "button 1"}, {"finger 1", "button 1"}, {"latch slider 1", "crank 1"}}
	held, out := Rest(true), Rest(false)
	pushed := held
	pushed.Slide -= 0.8
	for _, c := range []struct {
		name   string
		at     Latch
		mover  string
		by     r3.Vec
		blocks string
	}{
		{"the held button moves out", held, "button 1", r3.Vec{X: -0.3}, "finger 1"},
		{"the gate pushes the held input back", pushed, "", r3.Vec{}, "button 1"},
		{"the button lifts off when out", out, "button 1", r3.Vec{Z: 1}, "latch base 1"},
		{"the button lifts off when held", held, "button 1", r3.Vec{Z: 1}, "latch base 1"},
		{"the button comes out too far", out, "button 1", r3.Vec{X: -0.3}, "latch base 1"},
		{"the button goes in too far", LatchCycle()[0][len(LatchCycle()[0])-1], "button 1", r3.Vec{X: 0.3}, "latch base 1"},
		{"the crank lifts off", held, "crank 1", r3.Vec{Z: 0.5}, "button 1"},
		{"the finger lifts off", held, "finger 1", r3.Vec{Z: 0.5}, "button 1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			p, err := latchPose(t.Context(), c.at)
			require.NoError(t, err)
			if c.mover == "" { // the crank, turned back by its slider
				hit, err := p.overlaps(t.Context(), p.parts["crank 1"], p.parts[c.blocks])
				require.NoError(t, err)
				require.True(t, hit)
				return
			}
			for _, pair := range pairs {
				hit, err := p.overlaps(t.Context(), p.parts[pair[0]], p.parts[pair[1]])
				require.NoError(t, err)
				require.False(t, hit, "%s overlaps %s", pair[0], pair[1])
			}
			moved, err := atBody(t.Context(), p, c.mover, c.by)
			require.NoError(t, err)
			hit, err := p.overlaps(t.Context(), moved, p.parts[c.blocks])
			require.NoError(t, err)
			require.True(t, hit)
		})
	}
}
