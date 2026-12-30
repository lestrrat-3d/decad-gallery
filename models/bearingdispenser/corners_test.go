package bearingdispenser_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/decad-gallery/models/bearingdispenser"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// TestPrintedPartCorners applies "Corners and roots" to every printed part along its print axis. The body prints
// upside down and the floor and levers flat, so their layers are normal to Z. The wall plate prints on its tongue and
// rails, so its layers are normal to Y.
func TestPrintedPartCorners(t *testing.T) {
	for _, size := range sizes {
		t.Run(size.name, func(t *testing.T) {
			_, m := build(t, size.bearing)
			d := bearingdispenser.Params{Bearing: size.bearing}.Dimensions()
			// The thin steps that bridge the nut slot's roof and the head pocket's floor meet the screw hole at corners a
			// few layers high.
			bridges := []cornercheck.Exempt{{Reason: "bridge step over a screw hole", Optional: true,
				Near: func(p r3.Vec) bool {
					left := math.Hypot(p.X-bearingdispenser.PivotX, p.Y-d.PivotY)
					right := math.Hypot(p.X-(bearingdispenser.Pitch-bearingdispenser.PivotX), p.Y-d.PivotY)
					nut, head := p.Z > 5.1 && p.Z < 6.2, p.Z > -2.2 && p.Z < -1.1
					return math.Min(left, right) < 2.6 && (nut || head)
				}}}
			for _, part := range []struct {
				name string
				body *decad.Body
				up   r3.Vec
			}{
				{"body", m.Body, r3.Vec{Z: 1}},
				{"floor", m.Floor, r3.Vec{Z: 1}},
				{"lever", m.Levers[0], r3.Vec{Z: 1}},
				{"wall adapter", m.Adapter, r3.Vec{Y: -1}},
			} {
				var exempt []cornercheck.Exempt
				if part.name == "body" || part.name == "floor" {
					exempt = bridges
				}
				if part.name == "wall adapter" {
					exempt = knobSlotEnds(t, m)
				}
				findings, err := cornercheck.Check(t.Context(), part.body, part.up, exempt)
				require.NoError(t, err, part.name)
				require.Empty(t, findings, "%s: %s", part.name, cornercheck.Report(findings, 40))
			}
		})
	}
}
