package cubepuzzle_test

// CI: isolated-tests

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// F1: each head top is flush with its face, each nut stays inside its cavity or pocket, and each tip lies inside its
// hole, none outside a face (instructions.md "Fasteners").
func TestCubePuzzleFastenerSeating(t *testing.T) {
	for _, c := range []paramCase{caseDEF(), caseSPIDER()} {
		t.Run(c.name, func(t *testing.T) {
			doc := cubepuzzle.NewDocument()
			m, err := cubepuzzle.Build(t.Context(), doc, c.params)
			require.NoError(t, err)
			dm := m.Dimensions
			for i, st := range m.Stacks {
				site, axis := dm.CenterSites[i], dm.CenterAxes[i]
				bb, err := st.Bolt.Body.Bounds()
				require.NoError(t, err)
				tol := bb.Bound.Base() + 1e-6
				lo, hi := boxAxial(bb, axis)
				require.InDelta(t, cubepuzzle.SleeveTop, hi, tol, "stack %d bolt head top is flush with the sleeve top", i)
				sb, err := st.Sleeve.Bounds()
				require.NoError(t, err)
				_, shi := boxAxial(sb, axis)
				require.InDelta(t, shi, hi, tol+sb.Bound.Base(), "stack %d head top and sleeve top", i)
				require.InDelta(t, cubepuzzle.SleeveTop-m2fastener.HeadPocketDepth-cubepuzzle.CenterBoltLength, lo, tol,
					"stack %d bolt tip", i)
				require.Greater(t, lo, 0.0, "stack %d tip stays inside the cube", i)
				require.LessOrEqual(t, lateralExtent(bb, r3.Vec{}, axis), m2fastener.HeadPocketRadius+tol,
					"stack %d bolt stays inside the head pocket radius", i)

				nb, err := st.Nut.Body.Bounds()
				require.NoError(t, err)
				ntol := nb.Bound.Base() + 1e-6
				nlo, nhi := boxAxial(nb, axis)
				cavityLo := cubepuzzle.SleeveTop - site.CavityFar()
				cavityHi := cubepuzzle.SleeveTop - site.Cavity
				require.GreaterOrEqual(t, nlo, cavityLo-ntol, "stack %d nut stays above the cavity floor", i)
				require.LessOrEqual(t, nhi, cavityHi+ntol, "stack %d nut stays below the cavity roof", i)
				require.InDelta(t, 11.2, nlo, 0.05+ntol, "stack %d nut near face", i)
				require.InDelta(t, 12.8, nhi, 0.05+ntol, "stack %d nut far face", i)
				require.LessOrEqual(t, lateralExtent(nb, r3.Vec{}, axis), m2fastener.NutCavityRadius+ntol,
					"stack %d nut inside the cavity circle", i)
			}
			if c.params.Core == cubepuzzle.CoreSpider {
				return
			}
			for i, site := range dm.JointSites {
				bb, err := m.JointBolts[i].Body.Bounds()
				require.NoError(t, err)
				tol := bb.Bound.Base() + 1e-6
				lo, hi := boxAxial(bb, r3.Vec{Z: 1})
				// The head top is flush with the upper counterbore floor z = 13.5; the tip stands at z = -13.5, inside the
				// lower nut pocket, which opens on the counterbore floor z = -13.6.
				require.InDelta(t, site.Head.Z, hi, tol, "joint bolt %d head top", i)
				require.InDelta(t, site.Head.Z-site.Tip(), lo, tol, "joint bolt %d tip", i)
				require.InDelta(t, -13.5, lo, tol, "joint bolt %d tip stands at z = -13.5", i)
				// The nut pocket opens on the lower counterbore floor z = -13.6; the tip stays above that floor.
				require.GreaterOrEqual(t, lo, -13.6-tol, "joint bolt %d tip stays inside the nut pocket", i)
				centerLine := r3.Vec{X: site.Head.X, Y: site.Head.Y}
				require.LessOrEqual(t, lateralExtent(bb, centerLine, r3.Vec{Z: 1}), m2fastener.HeadPocketRadius+tol)

				nb, err := m.JointNuts[i].Body.Bounds()
				require.NoError(t, err)
				ntol := nb.Bound.Base() + 1e-6
				nlo, nhi := boxAxial(nb, r3.Vec{Z: 1})
				require.GreaterOrEqual(t, nlo, -13.4-ntol, "joint nut %d near face", i)
				require.LessOrEqual(t, nhi, -11.8+ntol, "joint nut %d far face", i)
				require.LessOrEqual(t, lateralExtent(nb, centerLine, r3.Vec{Z: 1}), m2fastener.NutCavityRadius+ntol)
			}
		})
	}
}

// F2: no fastener overlaps a part it passes through. Every bolt and nut keeps a positive proven gap to every nearby
// body, except the clamped contacts that C1 excludes (checked by TestCubePuzzleClampedContacts).
func TestCubePuzzleFastenerClearance(t *testing.T) {
	for _, c := range []paramCase{caseDEF(), caseSPIDER()} {
		t.Run(c.name, func(t *testing.T) {
			a := buildAssembly(t, c.params)
			isFastener := func(k partKind) bool {
				return k == kindCenterBolt || k == kindCenterNut || k == kindJointBolt || k == kindJointNut
			}
			var failures []string
			nFail, checked := 0, 0
			for i := range a.parts {
				for j := range a.parts {
					pa, pb := a.parts[i], a.parts[j]
					if i == j || !isFastener(pa.kind) || (isFastener(pb.kind) && j < i) || !boxesNear(pa.checkedPart, pb.checkedPart) {
						continue
					}
					f := fitOf(pa, pb)
					if f.clamped {
						continue
					}
					lower, ok, err := pa.mesh.Exceeds(pb.mesh, hostRequired)
					require.NoError(t, err, "%s and %s", pa.name, pb.name)
					checked++
					if !ok {
						nFail++
						if len(failures) < 10 {
							failures = append(failures, fmt.Sprintf("%s and %s: proven lower bound %.6f", pa.name, pb.name, lower))
						}
					}
				}
			}
			// The clamped pairs keep a shank in a hole along their whole length: each shank is proven clear of its
			// hole's wall on the triangles below the head's floor (the head's own seat is the clamped contact).
			shanks := 0
			for i, axis := range a.model.Dimensions.CenterAxes {
				floor := cubepuzzle.SleeveTop - m2fastener.HeadPocketDepth - 0.05
				bolt, sleeve := a.find(t, kindCenterBolt, i), a.find(t, kindSleeve, i)
				shank := clipAtPlane(t, bolt.checkedPart, axis, floor, false)
				bore := clipAtPlane(t, sleeve.checkedPart, axis, floor, false)
				requireWallKept(t, "bolt shank", shank, r3.Vec{}, axis, 1.0, 0.05, floor-0.05, floor)
				requireWallKept(t, "bolt shank", shank, r3.Vec{}, axis, 1.0, 0.05, 6, 8)
				requireWallKept(t, "sleeve bore", bore, r3.Vec{}, axis, 1.3, 0.01, floor-0.05, floor)
				requireWallKept(t, "sleeve bore", bore, r3.Vec{}, axis, 1.3, 0.01, cubepuzzle.Seat, cubepuzzle.Seat+0.1)
				lower, ok, err := shank.mesh.Exceeds(bore.mesh, hostRequired)
				require.NoError(t, err)
				require.True(t, ok, "stack %d bolt shank and sleeve bore: proven lower bound %.6f", i, lower)
				t.Logf("F2 %s stack %d shank to sleeve bore: %.6f", c.name, i, lower)
				shanks++
			}
			if c.params.Core == cubepuzzle.CoreSphere {
				up := a.find(t, kindHalf, 0)
				for i, site := range a.model.Dimensions.JointSites {
					bolt := a.find(t, kindJointBolt, i)
					z := r3.Vec{Z: 1}
					line := r3.Vec{X: site.Head.X, Y: site.Head.Y}
					shank := clipAtPlane(t, bolt.checkedPart, z, 11.5-0.05, false)
					hole := clipAtPlane(t, up.checkedPart, z, 11.5-0.05, false)
					requireWallKept(t, "joint shank", shank, line, z, 1.0, 0.05, 11.3, 11.45)
					requireWallKept(t, "upper half joint hole", hole, line, z, 1.3, 0.01, 11.3, 11.45)
					requireWallKept(t, "upper half joint hole", hole, line, z, 1.3, 0.01, 0, 1)
					lower, ok, err := shank.mesh.Exceeds(hole.mesh, hostRequired)
					require.NoError(t, err)
					require.True(t, ok, "joint bolt %d shank and the upper half hole: proven lower bound %.6f", i, lower)
					t.Logf("F2 %s joint %d shank to hole: %.6f", c.name, i, lower)
					shanks++
				}
			}
			t.Logf("F2 %s: %d clamped shanks proven clear of their holes", c.name, shanks)
			require.Positive(t, checked)
			require.Zero(t, nFail, "%d fastener pairs overlap or touch; first %d: %s", nFail, len(failures),
				strings.Join(failures, "; "))
			t.Logf("F2 %s: %d fastener pairs with a positive gap", c.name, checked)
		})
	}
}

// F3: 1.0 mm or more of material round every pocket and under every head pocket, measured on sections of the core and
// the sleeve (D9 figures), and as formulas where the profile fixes the figure.
func TestCubePuzzleFastenerMaterial(t *testing.T) {
	// Closed-form walls, from the fixed dimensions.
	for name, v := range map[string]float64{
		"sleeve flange wall round the head pocket":      cubepuzzle.SleeveFlangeRadius - m2fastener.HeadPocketRadius,
		"sleeve material under the head pocket":         (cubepuzzle.SleeveTop - m2fastener.HeadPocketDepth) - cubepuzzle.SleeveFlangeStart,
		"core between a center nut cavity and the seat": cubepuzzle.Seat - (cubepuzzle.SleeveTop - 12.8),
	} {
		require.GreaterOrEqual(t, v, 1.0-1e-9, name)
	}

	zLevels := func(levels ...float64) []r3.Frame {
		var out []r3.Frame
		for _, z := range levels {
			out = append(out, axialFrame(t, r3.Vec{Z: 1}, z))
		}
		return out
	}
	for _, c := range []paramCase{caseDEF(), caseSPIDER()} {
		t.Run(c.name, func(t *testing.T) {
			doc := cubepuzzle.NewDocument()
			m, err := cubepuzzle.Build(t.Context(), doc, c.params)
			require.NoError(t, err)

			// The sleeve: the flange wall round the head pocket (the journal wall of 0.9 is a bushing wall, not a pocket wall;
			// P3 checks it at 0.8).
			sleeve := m.Stacks[1].Sleeve
			least := requireMaterialGap(t, "sleeve", sleeve, zLevels(24.05, 24.55, 25.05, 25.55), 2, 1.0)
			t.Logf("F3 %s sleeve: least gap %.4f", c.name, least)

			// Only closed pockets have a wall to measure. The bores, the seam grooves, the counterbores and the spider's
			// keyhole slots open on the outside, and the thin lips where they break through the dome or the cone are
			// features of those openings, not pocket walls (the print checks of Task 10 list the corners they leave). The planes below cut the
			// enclosed pockets: the K +-Z cavities, the joint head and nut pockets, the key pockets, and the spider's bolt
			// holes.
			if c.params.Core == cubepuzzle.CoreSpider {
				least := requireMaterialGap(t, "spider", m.Spider, zLevels(-14.5, -14.0, -13.5, 13.5, 14.0, 14.5), 2, 1.0)
				t.Logf("F3 %s spider: least gap %.4f", c.name, least)
				return
			}
			upper := requireMaterialGap(t, "upper half pockets", m.CoreHalves[0], zLevels(11.75, 12.25, 12.75), 4, 1.0)
			lower := requireMaterialGap(t, "lower half pockets", m.CoreHalves[1], zLevels(-11.75, -12.25, -12.75, -13.25), 4, 1.0)
			// Key pockets and the seam-split nut cavities, near the seam: 1.0 or more for both (key pockets need 0.8 by "Root
			// width"). At z = +-0.5 the cavities join their bolt grooves to the bore, so they merge with the outside.
			upperKey := requireMaterialGap(t, "upper half seam pockets", m.CoreHalves[0], zLevels(0.5, 1.5), 3, 1.0)
			lowerKey := requireMaterialGap(t, "lower half seam pockets", m.CoreHalves[1], zLevels(-0.5, -1.5), 3, 1.0)
			t.Logf("F3 %s halves: least gap upper %.4f lower %.4f; key pockets upper %.4f lower %.4f", c.name, upper, lower,
				upperKey, lowerKey)
		})
	}
}
