package cubepuzzle_test

// CI: isolated-tests

import (
	"fmt"
	"math"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// C1 and C3 for the defaults with each core. The range cases run in TestCubePuzzleAssembledClearanceRange, so that each
// test stays under five minutes (every case builds the whole cube first).
func TestCubePuzzleAssembledClearance(t *testing.T) {
	for _, c := range []paramCase{caseDEF(), caseSPIDER()} {
		t.Run(c.name, func(t *testing.T) { requireAssembledClearance(t, c) })
	}
}

// C1 and C3 for the range cases MIN, MAX and SIDE.
func TestCubePuzzleAssembledClearanceRange(t *testing.T) {
	for _, c := range []paramCase{caseMIN(), caseMAX(), caseSIDE()} {
		t.Run(c.name, func(t *testing.T) { requireAssembledClearance(t, c) })
	}
}

// Clamped contacts are designed to touch. They are excluded from C1 and checked by bounds and by sections 0.05 off
// the contact face (instructions.md "Part fits").
func TestCubePuzzleClampedContacts(t *testing.T) {
	for _, c := range []paramCase{caseDEF(), caseSPIDER()} {
		t.Run(c.name, func(t *testing.T) {
			a := buildAssembly(t, c.params)
			dm := a.model.Dimensions
			cores := a.coreParts()
			for i, axis := range dm.CenterAxes {
				sleeve := a.find(t, kindSleeve, i)
				bolt := a.find(t, kindCenterBolt, i)
				nut := a.find(t, kindCenterNut, i)
				name := fmt.Sprintf("stack %d", i)

				// The sleeve's inner end lies on the core seat, a = 15.
				lo, hi := axialRange(sleeve.checkedPart, axis)
				require.InDelta(t, cubepuzzle.Seat, lo, sleeve.bound+1e-6, "%s sleeve inner end", name)
				require.InDelta(t, cubepuzzle.SleeveTop, hi, sleeve.bound+1e-6, "%s sleeve top", name)
				for _, core := range cores {
					if ownsAxis(core, i) {
						requireNoSectionOverlap(t, name+" sleeve and "+core.name+" above the seat", sleeve.body, core.body,
							axialFrame(t, axis, cubepuzzle.Seat+0.05), core.kind == kindHalf)
					}
				}

				// The bolt head stands on the sleeve's head-pocket floor, 2.0 below the flange top.
				floor := cubepuzzle.SleeveTop - 2.0
				_, bhi := axialRange(bolt.checkedPart, axis)
				require.InDelta(t, cubepuzzle.SleeveTop, bhi, bolt.bound+1e-6, "%s bolt head top", name)
				blo, _ := axialRange(bolt.checkedPart, axis)
				require.InDelta(t, floor-cubepuzzle.CenterBoltLength, blo, bolt.bound+1e-6, "%s bolt tip", name)
				for _, off := range []float64{0.05, -0.05} {
					requireNoSectionOverlap(t, fmt.Sprintf("%s bolt and sleeve at the floor %+g", name, off), bolt.body,
						sleeve.body, axialFrame(t, axis, floor+off), true)
				}

				// The nut turns on the bolt thread inside its cavity: its axial span lies in [11.2, 12.8].
				nlo, nhi := axialRange(nut.checkedPart, axis)
				require.GreaterOrEqual(t, nlo, 11.2-nut.bound-1e-6, "%s nut near face", name)
				require.LessOrEqual(t, nhi, 12.8+nut.bound+1e-6, "%s nut far face", name)
				require.InDelta(t, 0, nut.lo.Add(nut.hi).Scale(0.5).Sub(axis.Scale(nut.lo.Add(nut.hi).Scale(0.5).Dot(axis))).Len(),
					nut.bound+1e-6, "%s nut centered on the axis", name)
			}
			if c.params.Core == cubepuzzle.CoreSpider {
				return
			}

			// The halves meet at the seam z = 0.
			upper, lower := a.find(t, kindHalf, 0), a.find(t, kindHalf, 1)
			require.InDelta(t, 0, upper.lo.Z, upper.bound+1e-6, "upper half seam face")
			require.InDelta(t, 0, lower.hi.Z, lower.bound+1e-6, "lower half seam face")

			// A joint bolt head stands on the head-pocket floor z = 11.5 of the upper half.
			for i := range dm.JointSites {
				bolt := a.find(t, kindJointBolt, i)
				_, bhi := axialRange(bolt.checkedPart, r3.Vec{Z: 1})
				require.InDelta(t, 13.5, bhi, bolt.bound+1e-6, "joint bolt %d head top", i)
				for _, off := range []float64{0.05, -0.05} {
					requireNoSectionOverlap(t, fmt.Sprintf("joint bolt %d and the upper half at the floor %+g", i, off),
						bolt.body, upper.body, axialFrame(t, r3.Vec{Z: 1}, 11.5+off), true)
				}
				nut := a.find(t, kindJointNut, i)
				nlo, nhi := axialRange(nut.checkedPart, r3.Vec{Z: 1})
				require.GreaterOrEqual(t, nlo, -13.4-nut.bound-1e-6, "joint nut %d near the lower counterbore", i)
				require.LessOrEqual(t, nhi, -11.8+nut.bound+1e-6, "joint nut %d far face", i)
			}
		})
	}
}

// C2: the radius bound. Every corner and edge body keeps its distance to the origin, less each K hemisphere's greatest
// vertex radius plus its bound, at 0.35 or more; turns preserve radius, so it holds in every turn state.
func TestCubePuzzleRadiusBounds(t *testing.T) {
	for _, c := range []paramCase{caseDEF(), caseSPIDER()} {
		t.Run(c.name, func(t *testing.T) {
			doc := cubepuzzle.NewDocument()
			m, err := cubepuzzle.Build(t.Context(), doc, c.params)
			require.NoError(t, err)

			coreRadius := 0.0
			if c.params.Core == cubepuzzle.CoreSpider {
				p := checkMesh(t, t.Context(), "spider", m.Spider, chordFit)
				for _, v := range p.vertices {
					coreRadius = max(coreRadius, v.Len()+p.bound)
				}
				require.LessOrEqual(t, coreRadius, 16.9, "spider vertex radius with its bound")
			} else {
				for i, b := range m.CoreHalves {
					p := checkMesh(t, t.Context(), fmt.Sprintf("half %d", i), b, chordHemisphere)
					for _, v := range p.vertices {
						coreRadius = max(coreRadius, v.Len()+p.bound)
					}
				}
				require.LessOrEqual(t, coreRadius, m.Dimensions.RK+0.02, "hemisphere vertex radius with its bound")
			}
			for _, group := range []struct {
				name   string
				pieces []cubepuzzle.Piece
				chord  float64
			}{{"corner", m.Corners[:], chordCorner}, {"edge", m.Edges[:], chordFit}} {
				for i, pc := range group.pieces {
					d, err := pc.Body.DistanceToPoint(t.Context(), r3.Vec{}, units.Millimeters(group.chord))
					require.NoError(t, err, "%s %d", group.name, i)
					lower := d.Value.Base() - d.Bound.Base()
					require.GreaterOrEqual(t, lower-coreRadius, 0.35, "%s %d: distance lower bound %.6f, core radius %.6f",
						group.name, i, lower, coreRadius)
				}
			}
		})
	}
}

// C4: every tile lies inside its piece's block box and 26.4 mm or more from the origin along its face normal, so
// layer-plane separation covers the tiles in every turn.
func TestCubePuzzleTileBounds(t *testing.T) {
	const faceMin, faceMax = cubepuzzle.LayerInner, cubepuzzle.HalfSize
	for _, c := range []paramCase{caseDEF(), caseSPIDER()} {
		t.Run(c.name, func(t *testing.T) {
			doc := cubepuzzle.NewDocument()
			m, err := cubepuzzle.Build(t.Context(), doc, c.params)
			require.NoError(t, err)
			tiles := 0
			for _, group := range []struct {
				name        string
				pieces      []cubepuzzle.Piece
				cornerLayer bool
			}{{"corner", m.Corners[:], true}, {"edge", m.Edges[:], false}, {"center", m.Centers[:], false}} {
				for i, pc := range group.pieces {
					// The block box: a layer axis (Dir component nonzero) spans [inner, 28.5] on the side of Dir; a
					// free axis spans +-9.25.
					inner := faceMin
					if group.cornerLayer {
						inner = cubepuzzle.CornerInner
					}
					dirs := [3]float64{pc.Dir.X, pc.Dir.Y, pc.Dir.Z}
					for j, tile := range pc.Tiles {
						box, err := tile.Bounds()
						require.NoError(t, err)
						tol := box.Bound.Base() + 1e-6
						lo := [3]float64{box.Min.X, box.Min.Y, box.Min.Z}
						hi := [3]float64{box.Max.X, box.Max.Y, box.Max.Z}
						thin := -1
						for k := range 3 {
							var blo, bhi float64
							switch {
							case dirs[k] > 0:
								blo, bhi = inner, faceMax
							case dirs[k] < 0:
								blo, bhi = -faceMax, -inner
							default:
								blo, bhi = -cubepuzzle.EdgeHalfLength, cubepuzzle.EdgeHalfLength
							}
							require.GreaterOrEqual(t, lo[k], blo-tol, "%s %d tile %d axis %d low", group.name, i, j, k)
							require.LessOrEqual(t, hi[k], bhi+tol, "%s %d tile %d axis %d high", group.name, i, j, k)
							if hi[k]-lo[k] < 3 {
								require.Equal(t, -1, thin, "%s %d tile %d has two thin axes", group.name, i, j)
								thin = k
							}
						}
						require.GreaterOrEqual(t, thin, 0, "%s %d tile %d has no thin axis", group.name, i, j)
						// Along the face normal the tile lies 26.4 or more from the origin.
						near := math.Min(math.Abs(lo[thin]), math.Abs(hi[thin]))
						require.Equal(t, lo[thin] > 0, hi[thin] > 0, "%s %d tile %d straddles the origin plane", group.name, i, j)
						require.GreaterOrEqual(t, near, 26.4-tol, "%s %d tile %d distance along its normal", group.name, i, j)
						tiles++
					}
				}
			}
			require.Equal(t, 54, tiles)
		})
	}
}
