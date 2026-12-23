package nandgate

// CI: isolated-tests

import (
	"fmt"
	"testing"

	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// The first gate's output is NAND of its inputs, and it reaches the second gate's input A through the link.
func TestGatesFollowNAND(t *testing.T) {
	t.Parallel()
	at := map[bool]float64{false: Released, true: Pressed}
	for _, a := range []bool{false, true} {
		for _, b := range []bool{false, true} {
			for _, b2 := range []bool{false, true} {
				for _, rising := range []bool{false, true} {
					pose := SolvePair(at[a], at[b], at[b2], rising)
					require.Equal(t, !(a && b), pose.First.Output(), "gate 1 of %v %v", a, b)
					require.Equal(t, !(!(a && b) && b2), pose.Second.Output(), "gate 2 of %v %v %v", a, b, b2)
				}
			}
		}
	}
}

// At every input state the assembled bodies are clear of each other, the drive faces touch, and both levers stay under
// their keys.
func TestPosesAreClearAndDriven(t *testing.T) {
	t.Parallel()
	at := map[bool]float64{false: Released, true: Pressed}
	for _, s := range []struct {
		a, b, b2, rising bool
	}{
		{false, false, true, true}, {false, true, true, true}, {true, false, true, true}, {true, true, true, false},
	} {
		t.Run(fmt.Sprintf("A=%v B=%v", s.a, s.b), func(t *testing.T) {
			t.Parallel()
			pose := SolvePair(at[s.a], at[s.b], at[s.b2], s.rising)
			hits, err := collisions(t.Context(), pose)
			require.NoError(t, err)
			require.Empty(t, hits)

			p, _, err := assemblePose(t.Context(), pose)
			require.NoError(t, err)
			for _, d := range drives(pose, s.rising) {
				what := d.driven + " against " + d.driver
				moved, err := atBody(t.Context(), p, d.driven, d.by)
				require.NoError(t, err, what)
				hit, err := p.overlaps(t.Context(), moved, p.parts[d.driver])
				require.NoError(t, err, what)
				require.True(t, hit, "%s: they are not touching", what)
			}
			for _, gate := range []string{"1", "2"} {
				lifted, err := atBody(t.Context(), p, "lever "+gate, r3.Vec{Z: 0.5})
				require.NoError(t, err)
				hit, err := p.overlaps(t.Context(), lifted, p.parts["lever key "+gate])
				require.NoError(t, err)
				require.True(t, hit, "lever %s can lift off", gate)
			}
		})
	}
}
