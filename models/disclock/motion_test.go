package disclock_test

// CI: isolated-tests

import (
	"fmt"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/models/disclock"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestRightKeyOpens(t *testing.T) {
	l := buildLock(t, disclock.DefaultParams())
	l.at("locked", l.kit.PoseAt(0, false)).requireClear(true)
	for _, angle := range []float64{20, 45, 70, 94, 96, 100, 110, 125, l.kit.Stop()} {
		l.at(fmt.Sprintf("turn %.0f°", angle), l.kit.PoseAt(angle, false)).requireClear(false)
	}
	open := l.kit.PoseAt(l.kit.Stop(), true)
	require.InDelta(t, 12, open.Lift, 1e-9)
	l.at("open", open).requireClear(false)
}

func TestWrongDiscHolds(t *testing.T) {
	for disc, cut := range []float64{100, 125, 100} {
		t.Run(fmt.Sprintf("disc %d", disc+1), func(t *testing.T) {
			p := disclock.DefaultParams()
			p.KeyCuts[disc] = cut
			l := buildLock(t, p)
			for _, angle := range []float64{50, 94, l.kit.Stop()} {
				l.at(fmt.Sprintf("turn %.0f°", angle), l.kit.PoseAt(angle, false)).requireClear(false)
			}
			held := l.kit.PoseAt(l.kit.Stop(), false)
			require.True(t, held.Blocked)

			// Two degrees further, the groove forces the bar in past the rim gap, and the wrong disc's rim is there.
			past := held
			past.Carrier += 2
			past.BarIn = 0.6
			l.at("bar held out", past).requireOverlap("Sidebar", "Front housing half")
			past.BarIn = 0.7
			l.at("bar pushed in", past).requireOverlap("Sidebar", fmt.Sprintf("Disc %d", disc+1))
		})
	}
}

func TestDiscsReset(t *testing.T) {
	l := buildLock(t, disclock.DefaultParams())
	for _, angle := range []float64{l.kit.Stop(), 120, 100, 76, 60, 40, 20, 0, -5} {
		l.at(fmt.Sprintf("back to %.0f°", angle), l.kit.ReturnPose(angle)).requireClear(false)
	}
	home := l.kit.ReturnPose(-5)
	for i, d := range home.Discs {
		require.InDelta(t, -0.2, d, 1e-9, "disc %d", i+1)
	}
	require.InDelta(t, -0.2, home.Carrier, 1e-9)
	require.Zero(t, home.BarIn)
}

// The keyway lets the key out between -5 and 5 degrees. At -5 degrees the key's face lies on the keyway's face, a
// designed touch no overlap check can call free, so the test pulls it at -4 and 4 degrees.
func TestKeyLeavesOnlyAtHome(t *testing.T) {
	l := buildLock(t, disclock.DefaultParams())
	for _, tc := range []struct {
		angle, pull float64
		free        bool
	}{{0, 10, true}, {0, 25, true}, {0, 40, true}, {-4, 2, true}, {4, 2, true}, {8, 2, false}, {20, 2, false}} {
		l.at("pull", l.kit.PoseAt(0, false))
		turn, err := r3.Rotation(r3.Vec{Z: 1}, units.Degrees(tc.angle))
		require.NoError(t, err)
		out, err := r3.Translation(r3.Vec{Z: -tc.pull})
		require.NoError(t, err)
		pose, err := turn.Then(out)
		require.NoError(t, err)
		key := l.place(l.kit.Key.Body, pose)
		hits := 0
		for _, part := range l.kit.Parts {
			if part.Body == l.kit.Key.Body {
				continue
			}
			hit, err := l.overlaps(key, part.Body)
			require.NoError(t, err, "%s", part.Name)
			if hit {
				hits++
			}
		}
		require.Equal(t, tc.free, hits == 0, "key at %.0f° pulled %.0f mm: %d parts in the way", tc.angle, tc.pull, hits)
	}
}

// TestShackleHeld requires the cam to hold the shackle down when locked and at the end of its lift when open, and the
// housing's chambers to stop the cam 5 degrees before home (the short chamber leaves it 4) and past its 47 degree
// travel.
func TestShackleHeld(t *testing.T) {
	l := buildLock(t, disclock.DefaultParams())
	locked := l.kit.PoseAt(0, false)
	locked.Lift = 1
	l.at("locked, lifted 1 mm", locked).requireOverlap("Shackle", "Rear cap")

	open := l.kit.PoseAt(l.kit.Stop(), true)
	open.Lift += 1
	l.at("open, lifted past travel", open).requireOverlap("Shackle", "Rear cap")

	for _, carrier := range []float64{-5, 48} {
		p := l.kit.PoseAt(0, false)
		p.Carrier = carrier
		l.at(fmt.Sprintf("cam at %.0f°", carrier), p)
		// Either half stopping the cam is enough, so the first half that overlaps it settles the question.
		stopped := false
		for _, half := range []string{"Back housing half", "Front housing half"} {
			hit, err := l.overlaps(l.part("Rear cap"), l.part(half))
			require.NoError(t, err, half)
			if stopped = hit; stopped {
				break
			}
		}
		require.True(t, stopped, "the housing must stop the cam at %.0f°", carrier)
	}
}
