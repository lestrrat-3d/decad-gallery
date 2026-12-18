package mechanicalnand_test

// CI: isolated-tests

import (
	"fmt"
	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/mechanicalnand"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestPair(t *testing.T) {
	for i := range 8 {
		t.Run(fmt.Sprintf("%03b", i), func(t *testing.T) {
			doc := decad.New()
			pair, err := mechanicalnand.BuildPair(t.Context(), doc, mechanicalnand.Params{A: i&4 != 0, B: i&2 != 0}, i&1 != 0)
			require.NoError(t, err)
			require.NoError(t, doc.VerifyContainers().Err())
			bounds := map[*decad.Body]decad.Box{}
			groups := map[*decad.Body]string{}
			for _, group := range doc.Root().Children() {
				for _, body := range group.Bodies() {
					box, err := body.Bounds()
					require.NoError(t, err)
					for other, b := range bounds {
						gap := max(box.Min.X-b.Max.X, b.Min.X-box.Max.X, box.Min.Y-b.Max.Y, b.Min.Y-box.Max.Y, box.Min.Z-b.Max.Z, b.Min.Z-box.Max.Z)
						require.GreaterOrEqual(t, gap-box.Bound.Base()-b.Bound.Base(), .35, "%s vs %s", group.Name(), groups[other])
					}
					groups[body] = group.Name()
					bounds[body] = box
				}
			}
			require.Equal(t, 29, len(bounds))
			require.Equal(t, "Couplings", groups[pair.Link])
			first, second := pair.First, pair.Second
			// Pulling both first-stage inputs retracts its tip and pushes B into the second stage.
			high := i < 6
			require.Equal(t, high, bounds[first.Output].Max.Y > 53)
			require.Equal(t, high, bounds[second.B].Max.Y > 53)
			require.Equal(t, !(high && i&1 != 0), bounds[second.Output].Min.Y < -13)
			// Neither signal relies on a change in height. The link moves 6 mm across a level bed.
			link := bounds[pair.Link]
			require.InDelta(t, 8.5, link.Min.Z, 1e-6)
			y := 47.5
			if high {
				y += 6
			}
			require.InDelta(t, y, (link.Max.Y+link.Min.Y)/2, 1e-6)
			// Seat the first output against its inputs before bonding. The link then overlaps
			// both flat pad faces in the same world frame, including at both sides of the stroke.
			for _, joint := range []struct {
				body     *decad.Body
				x, dy, z float64
			}{
				{first.PadOut, 0, -.5, 8}, {second.PadB, 35, 0, 8}, {pair.Link, 0, -.5, 8.5}, {pair.Link, 35, -.5, 8.5},
			} {
				mesh, err := joint.body.Tessellate(t.Context(), units.Millimeters(.02), decad.WithVerification(decad.VerifyAll))
				require.NoError(t, err)
				for _, dx := range []float64{-.9, .9} {
					for _, dy := range []float64{-1.4, 1.4} {
						requireSurface(t, mesh, r3.Vec{Y: joint.dy}, r3.Vec{X: joint.x + dx, Y: y - .5 + dy, Z: joint.z})
					}
				}
			}
		})
	}
}
