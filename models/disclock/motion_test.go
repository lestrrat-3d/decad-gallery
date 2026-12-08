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

// TestSidebarEntry follows the right key from 96 to 100 degrees, where the housing groove's flank starts pushing the
// bar into the disc gates. Every pair but the bar and the front half is held apart by the gaps at a few poses and
// the most either part can move between them. The bar slides along the groove's flank 0.05 mm ahead of it, too close
// for that bound, so that pair is followed in a section across the bar in fine steps: the bar is a prism along the
// lock's axis, the groove's trough is too, and the groove's end ramps lie a Regular gap past the bar's ends.
func TestSidebarEntry(t *testing.T) {
	l := buildLock(t, disclock.DefaultParams())
	pose := func(angle float64) disclock.Pose { return l.kit.PoseAt(angle, false) }
	barAndFront := func(a, b string) bool {
		return a+"/"+b == "Front housing half/Sidebar" || a+"/"+b == "Sidebar/Front housing half"
	}
	l.requireSweepClear("turn", pose, 96, 100, 4, 4, barAndFront)

	bar := l.kit.Sidebar
	bb, err := bar.Body.Bounds()
	require.NoError(t, err)
	place := func(angle float64) (r3.Transform, float64, float64) {
		p := pose(angle)
		tr, err := l.kit.Transform(bar, p)
		require.NoError(t, err)
		return tr, p.Carrier, p.BarIn
	}
	requireSectionClear(t, bar.Body, l.kit.Housing[1].Body, (bb.Min.Z+bb.Max.Z)/2, place, 96, 100, 4000)
}

// TestShackleLifts follows the open lock's shackle from home to the end of its 12 mm lift. Only the shackle moves,
// straight up, so the gaps at a few lifts and the distance between them hold it clear of every part on the way.
func TestShackleLifts(t *testing.T) {
	l := buildLock(t, disclock.DefaultParams())
	open := l.kit.PoseAt(l.kit.Stop(), true)
	pose := func(lift float64) disclock.Pose {
		p := open
		p.Lift = lift
		return p
	}
	l.requireSweepClear("lift", pose, 0, open.Lift, 12, 4, func(string, string) bool { return false })
}

// TestWrongDiscHolds turns a key with one wrong cut, for each of the six single wrong cuts, to its stop, then forces
// it 3 degrees further with the discs and carrier turned as the key drives them. There the housing groove's flank
// holds the bar out until it is about 1.4 mm in, and the wrong disc's solid rim stops it 0.6 mm in. The test splits
// the bar's travel at 1.0 mm: at the split the bar meets both the housing and the wrong disc, and the housing still
// holds it fully out while the disc still stops it fully in. No position along the bar's travel lets the carrier
// turn, and the other discs cannot open a path through a rim that already stops the bar.
func TestWrongDiscHolds(t *testing.T) {
	const split, fullIn = 1.0, 1.9
	codes := disclock.DefaultParams().KeyCuts
	for disc := range codes {
		for _, cut := range []float64{75, 100, 125} {
			if cut == codes[disc] {
				continue
			}
			t.Run(fmt.Sprintf("disc %d cut %.0f", disc+1, cut), func(t *testing.T) {
				p := disclock.DefaultParams()
				p.KeyCuts[disc] = cut
				l := buildLock(t, p)
				for _, angle := range []float64{50, 94, l.kit.Stop()} {
					l.at(fmt.Sprintf("turn %.0f°", angle), l.kit.PoseAt(angle, false)).requireClear(false)
				}
				wrong := fmt.Sprintf("Disc %d", disc+1)
				l.at("forced, bar at the split", l.kit.PastStop(3, split))
				l.requireOverlap("Sidebar", "Front housing half")
				l.requireOverlap("Sidebar", wrong)
				l.at("forced, bar out", l.kit.PastStop(3, 0)).requireOverlap("Sidebar", "Front housing half")
				l.at("forced, bar in", l.kit.PastStop(3, fullIn)).requireOverlap("Sidebar", wrong)
			})
		}
	}
}

func TestDiscsReset(t *testing.T) {
	l := buildLock(t, disclock.DefaultParams())
	for _, angle := range []float64{l.kit.Stop(), 120, 100, 76, 60, 40, 20, 0, -5} {
		l.at(fmt.Sprintf("back to %.0f°", angle), l.kit.ReturnPose(angle)).requireClear(false)
	}
	home := l.kit.ReturnPose(-5)
	for i, d := range home.Discs {
		require.InDelta(t, -1.0, d, 1e-9, "disc %d", i+1)
	}
	require.InDelta(t, -1.0, home.Carrier, 1e-9)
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
// housing's chambers to stop the cam 5 degrees before home and past its 47 degree travel. At exactly 5 degrees the
// lobes touch the chambers' ends, which no overlap check can decide, so the test turns the cam 6 degrees back.
func TestShackleHeld(t *testing.T) {
	l := buildLock(t, disclock.DefaultParams())
	locked := l.kit.PoseAt(0, false)
	locked.Lift = 1
	l.at("locked, lifted 1 mm", locked).requireOverlap("Shackle", "Rear cap")

	open := l.kit.PoseAt(l.kit.Stop(), true)
	open.Lift += 1
	l.at("open, lifted past travel", open).requireOverlap("Shackle", "Rear cap")

	for _, carrier := range []float64{-6, 48} {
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
