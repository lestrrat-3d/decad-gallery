package mechanicalnand_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/mechanicalnand"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestGate(t *testing.T) {
	for _, tc := range []struct {
		name            string
		a, b            bool
		endA, endB, tip float64
	}{
		{"00", false, false, 22, 22, 56.5},
		{"01", false, true, 22, 16, 56.5},
		{"10", true, false, 16, 22, 56.5},
		{"11", true, true, 16, 16, 50.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := decad.New()
			m, err := mechanicalnand.Build(t.Context(), doc, mechanicalnand.Params{A: tc.a, B: tc.b})
			require.NoError(t, err)
			require.NoError(t, doc.VerifyContainers().Err())
			kinds := map[*decad.Body]string{}
			for _, group := range doc.Root().Children() {
				for _, body := range group.Bodies() {
					kinds[body] = group.Name()
				}
			}
			require.Equal(t, 14, len(kinds))
			meshes := map[*decad.Body]*decad.Mesh{}
			boxes := map[*decad.Body]decad.Box{}
			for _, part := range []struct {
				body             *decad.Body
				group            string
				x, y, z, w, h, d float64
			}{
				{m.Bed, "Frame", -14, 0, -3, 28, 46, 3},
				{m.Left, "Frame", -13, 0, .5, 4, 46, 4},
				{m.Right, "Frame", 9, 0, .5, 4, 46, 4},
				{m.Divider, "Frame", -1, 0, .5, 2, 14, 4},
				{m.A, "Inputs", -8.5, tc.endA - 32, .5, 7, 32, 4},
				{m.B, "Inputs", 1.5, tc.endB - 32, .5, 7, 32, 4},
				{m.CapLeft, "Frame", -13, 0, 5, 6.5, 46, 2},
				{m.CapRight, "Frame", 6.5, 0, 5, 6.5, 46, 2},
				{m.Anchor, "Frame", -1, 2, 5, 2, 6, 3},
				{m.PadA, "Pads", -6, tc.endA - 31, 5, 2, 6, 3},
				{m.PadB, "Pads", 4, tc.endB - 31, 5, 2, 6, 3},
				{m.PadOut, "Pads", -2.5, tc.tip - 9, 5, 5, 8, 3},
				{m.Band, "Returns", -1, 2, 8.5, 2, tc.tip - 8, .5},
				{m.Output, "Outputs", -8.5, tc.tip - 34, .5, 17, 34, 4},
			} {
				require.Equal(t, part.group, kinds[part.body])
				box, err := part.body.Bounds()
				require.NoError(t, err)
				boxes[part.body] = box
				require.Less(t, box.Bound.Base(), 1e-4)
				for i, v := range []float64{box.Min.X, box.Min.Y, box.Min.Z, box.Max.X, box.Max.Y, box.Max.Z} {
					want := []float64{part.x, part.y, part.z, part.x + part.w, part.y + part.h, part.z + part.d}
					require.InDelta(t, want[i], v, 1e-6, "%s coordinate %d", part.group, i)
				}
				mesh, err := part.body.Tessellate(t.Context(), units.Millimeters(.02), decad.WithVerification(decad.VerifyAll))
				require.NoError(t, err)
				meshes[part.body] = mesh
				if part.body == m.Bed || part.body == m.Output {
					for _, v := range mesh.Vertices() {
						if math.Abs(v.Z-box.Min.Z) < 1e-6 || math.Abs(v.Z-box.Max.Z) < 1e-6 {
							require.InDelta(t, .5, math.Min(v.X-box.Min.X, box.Max.X-v.X), 1e-6)
							require.InDelta(t, .5, math.Min(v.Y-box.Min.Y, box.Max.Y-v.Y), 1e-6)
						}
					}
				}
			}
			for a, x := range boxes {
				for b, y := range boxes {
					if a == b {
						continue
					}
					gap := max(x.Min.X-y.Max.X, y.Min.X-x.Max.X, x.Min.Y-y.Max.Y, y.Min.Y-x.Max.Y, x.Min.Z-y.Max.Z, y.Min.Z-x.Max.Z)
					require.GreaterOrEqual(t, gap-x.Bound.Base()-y.Bound.Base(), .35, "%s vs %s", kinds[a], kinds[b])
				}
			}
			// The bond line stays within each guide footprint, away from both lanes.
			for _, guide := range []*decad.Body{m.Left, m.Right, m.Divider} {
				g := boxes[guide]
				for _, x := range []float64{g.Min.X + .1, g.Max.X - .1} {
					for _, y := range []float64{1, g.Max.Y - 1} {
						requireSurface(t, meshes[m.Bed], r3.Vec{}, r3.Vec{X: x, Y: y})
						requireSurface(t, meshes[guide], r3.Vec{}, r3.Vec{X: x, Y: y, Z: .5})
					}
				}
			}
			// The preloaded rubber strip seats the output at the first overlapping input end.
			out := boxes[m.Output]
			band := boxes[m.Band]
			anchor, pad := boxes[m.Anchor], boxes[m.PadOut]
			require.InDelta(t, 3, band.Max.Y-pad.Min.Y, 1e-6)
			require.InDelta(t, 6, anchor.Max.Y-band.Min.Y, 1e-6)
			// A 30 mm relaxed span stays in tension even after closing the axial gap.
			require.Greater(t, pad.Min.Y-.5-anchor.Max.Y, 30.)
			for _, cap := range []*decad.Body{m.CapLeft, m.CapRight} {
				c := boxes[cap]
				for _, slide := range []*decad.Body{m.A, m.B, m.Output} {
					b := boxes[slide]
					if slide == m.A && cap == m.CapRight || slide == m.B && cap == m.CapLeft {
						continue
					}
					require.GreaterOrEqual(t, min(c.Max.X, b.Max.X)-max(c.Min.X, b.Min.X), 1.99)
					require.Greater(t, min(c.Max.Y, b.Max.Y)-max(c.Min.Y, b.Min.Y), 15.)
				}
			}
			for _, input := range []*decad.Body{m.A, m.B} {
				in := boxes[input]
				require.GreaterOrEqual(t, min(in.Max.X, out.Max.X)-max(in.Min.X, out.Min.X), 6.99)
				require.GreaterOrEqual(t, min(in.Max.Z, out.Max.Z)-max(in.Min.Z, out.Min.Z), 3.99)
			}
			// Seat the slides on the bed and close the axial gap. Probe the actual
			// bearing faces near both ends and the shared contact patch at each active input.
			for _, slide := range []*decad.Body{m.A, m.B, m.Output} {
				box := boxes[slide]
				shift := r3.Vec{Z: -.5}
				if slide == m.Output {
					shift.Y = -.5
				}
				for _, x := range []float64{box.Min.X + 1, box.Max.X - 1} {
					for _, y := range []float64{max(1, box.Min.Y+1), min(45, box.Max.Y-1)} {
						pt := r3.Vec{X: x, Y: y}
						requireSurface(t, meshes[m.Bed], r3.Vec{}, pt)
						requireSurface(t, meshes[slide], shift, pt)
					}
					if slide == m.Output {
						continue
					}
					gap := out.Min.Y - .5 - box.Max.Y
					if gap > 1e-6 {
						require.InDelta(t, 6, gap, 1e-6)
						continue
					}
					for _, z := range []float64{1, 3} {
						pt := r3.Vec{X: x, Y: box.Max.Y, Z: z}
						requireSurface(t, meshes[slide], shift, pt)
						requireSurface(t, meshes[m.Output], r3.Vec{Y: -.5, Z: -.5}, pt)
					}
				}
			}
			require.InDelta(t, .5, out.Min.Y-max(boxes[m.A].Max.Y, boxes[m.B].Max.Y), 1e-6)
		})
	}
}
