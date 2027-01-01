package bearingdispenser_test

// CI: isolated-tests

import (
	"fmt"
	"math"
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

// TestLeverPush puts a bearing on its lane's centre line where a lever with each height of bump should leave it at the
// end of its stroke, and requires the lever to touch it from behind: clear of it with the bearing 0.15 further forward.
func TestLeverPush(t *testing.T) {
	for _, size := range sizes {
		for _, bump := range leverBumps {
			t.Run(fmt.Sprintf("%s bump %g", size.name, bump), func(t *testing.T) {
				d, lever, _ := section(t, size.bearing, bump)
				require.InDelta(t, bearingdispenser.Travel+bump, d.Push, 1e-9)
				s := pulled(t, surface(t, lever), d, 1, 49.4)
				near := gap(t, s, ring(t, size.bearing, 0, -d.Push, 0))
				ahead := gap(t, s, ring(t, size.bearing, 0, -d.Push-0.15, 0))
				require.Less(t, near, 0.1, "the lever does not reach the bearing")
				require.Greater(t, ahead, near+0.05, "the lever reaches past the bearing")
			})
		}
	}
}

// TestLeverReturn lets each lever back from the end of its stroke and requires it never to jam: the lever must only
// move away from the bearing it pushed, stay clear of the body, and come to rest clear of a next bearing that lies
// against the back of its lane.
func TestLeverReturn(t *testing.T) {
	for _, size := range sizes {
		for _, bump := range leverBumps {
			t.Run(fmt.Sprintf("%s bump %g", size.name, bump), func(t *testing.T) {
				d, lever, body := section(t, size.bearing, bump)
				outline := leverPoints(t, lever, d)
				const step = 0.5
				last := pushAt(outline, d, size.bearing, 49)
				for angle := 49 - step; angle >= 0; angle -= step {
					at := pushAt(outline, d, size.bearing, angle)
					// Before the lever meets the bearing its hub may lie nearest, and the distance then hardly changes.
					if last > 0 {
						require.Less(t, at, last, "the lever pushes the bearing on its way back at %g degrees", angle)
					}
					last = at
				}
				require.Less(t, last, -0.4, "the lever at rest touches a bearing at the back of its lane")
				leverSurface, bodySurface := surface(t, lever), surface(t, body)
				for _, angle := range []float64{0, 12, 25, 37, 49.2} {
					require.Greater(t, gap(t, pulled(t, leverSurface, d, 1, angle), bodySurface), 0.05, "body at %g degrees", angle)
				}
			})
		}
	}
}

// TestLeverBumpRange requires an unset bump to be the default, zero to mean none, and other values to be refused.
func TestLeverBumpRange(t *testing.T) {
	p := bearingdispenser.DefaultParams()
	require.NoError(t, p.Validate())
	require.InDelta(t, 2.0, p.Dimensions().LeverBump, 0)
	for _, bump := range []float64{0, bearingdispenser.MinLeverBump, 1.3, bearingdispenser.MaxLeverBump} {
		p.LeverBump = &bump
		require.NoError(t, p.Validate())
		require.InDelta(t, bump, p.Dimensions().LeverBump, 0)
	}
	for _, bump := range []float64{-0.1, 0.05, 2.1, math.NaN()} {
		p.LeverBump = &bump
		require.Error(t, p.Validate(), "bump %g", bump)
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
