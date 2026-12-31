package bearingdispenser_test

// CI: isolated-tests

import (
	"fmt"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/bearingdispenser"
	"github.com/stretchr/testify/require"
)

// TestLeverSwing turns each lever through its stroke and requires it to stay clear of the body, the floor and the
// other lever, whether that one is pulled or at rest.
func TestLeverSwing(t *testing.T) {
	for _, size := range sizes {
		t.Run(size.name, func(t *testing.T) {
			_, m := build(t, size.bearing)
			d := bearingdispenser.Params{Bearing: size.bearing}.Dimensions()
			body, floor := surface(t, m.Body), surface(t, m.Floor)
			leftLever, rightLever := surface(t, m.Levers[0]), surface(t, m.Levers[1])
			for _, angle := range []float64{0, 25, 49.2} {
				left, right := pulled(t, leftLever, d, 1, angle), pulled(t, rightLever, d, -1, angle)
				for _, lever := range []*decad.MeshSurface{left, right} {
					at := fmt.Sprintf("lever at %g degrees", angle)
					require.Greater(t, gap(t, lever, body), 0.05, "%s: body", at)
					require.Greater(t, gap(t, lever, floor), 0.05, "%s: floor", at)
				}
				require.Greater(t, gap(t, left, right), 0.5, "levers at %g degrees", angle)
				require.Greater(t, gap(t, left, rightLever), 0.5, "left lever alone at %g degrees", angle)
				require.Greater(t, gap(t, leftLever, right), 0.5, "right lever alone at %g degrees", angle)
			}
		})
	}
}

// TestStraightPush places a bearing on its lane's centre line 0, 3 and 6 forward and requires the lever, turned to
// its angle for that travel, to touch it from straight behind: clear of it with the bearing 0.15 further forward.
func TestStraightPush(t *testing.T) {
	for _, size := range sizes {
		t.Run(size.name, func(t *testing.T) {
			_, m := build(t, size.bearing)
			d := bearingdispenser.Params{Bearing: size.bearing}.Dimensions()
			lever := surface(t, m.Levers[0])
			for _, step := range []struct{ angle, travel float64 }{{5.4, 0}, {27.3, 3}, {49.4, 6}} {
				s := pulled(t, lever, d, 1, step.angle)
				near := gap(t, s, ring(t, size.bearing, 0, -step.travel, 0))
				ahead := gap(t, s, ring(t, size.bearing, 0, -step.travel-0.15, 0))
				require.Less(t, near, 0.1, "at %g degrees the lever does not reach the bearing", step.angle)
				require.Greater(t, ahead, near, "at %g degrees the lever does not sit behind the bearing", step.angle)
				// A push off the lane's line leaves the bearing shifted to one side nearer than shifted to the other.
				inward := gap(t, s, ring(t, size.bearing, 0.5, -step.travel, 0))
				outward := gap(t, s, ring(t, size.bearing, -0.5, -step.travel, 0))
				require.InDelta(t, inward, outward, 0.09, "at %g degrees the push is not straight", step.angle)
			}
		})
	}
}

// TestBearingsRestClear requires a bearing at rest to clear the body, the floor's bump and the lever at rest, and
// the bump to stand in the way of a bearing that rolls 4 forward.
func TestBearingsRestClear(t *testing.T) {
	for _, size := range sizes {
		t.Run(size.name, func(t *testing.T) {
			_, m := build(t, size.bearing)
			floor := surface(t, m.Floor)
			// The bearing rests on the floor; lift it by 0.05 so the two faces do not count.
			bearing := ring(t, size.bearing, 0, 0, 0.05)
			require.Greater(t, gap(t, bearing, surface(t, m.Body)), 0.3, "body")
			require.Greater(t, gap(t, bearing, surface(t, m.Levers[0])), 0.3, "lever")
			require.Greater(t, gap(t, bearing, floor), 0.04, "floor")
			require.Greater(t, gap(t, ring(t, size.bearing, 0, -0.4, 0.05), floor), 0.04, "the bump is too close")
			require.Less(t, gap(t, ring(t, size.bearing, 0, -4, 0.05), floor), 1e-6, "the bump does not hold")
		})
	}
}
