package cubepuzzle_test

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// printPart is one printed body in its print orientation: heights are offsets along axis, and hBed is the offset of the
// bed face. The bodies are the canonical ones at index 0 (or the tile, sleeve, key and core halves of the model).
type printPart struct {
	name string
	body *decad.Body
	axis r3.Vec
	hBed float64
	// sphere marks a part with spherical faces: it is read at heights every 0.25 above the bed (instructions.md
	// "Corners and roots") because MidHeights cuts only between planar levels and skips runs that end on a sphere.
	// Every other part is read at MidHeights.
	sphere  bool
	entries []listed
}

// listed is one section-read corner of instructions.md "Retained sharp corners": a region, in the canonical pose, where
// findings are expected and exempt. A non-optional entry must claim a finding, so it exists only in the cases where its
// feature exists. insideOnly entries claim inside corners only: a tip in the same region still fails.
type listed struct {
	name       string
	optional   bool
	insideOnly bool
	maxTurn    float64 // when positive, a finding turning more than this is not claimed
	near       func(p r3.Vec) bool
}

var (
	axisX = r3.Vec{X: 1}
	axisY = r3.Vec{Y: 1}
	axisZ = r3.Vec{Z: 1}
)

func within(v, lo, hi float64) bool { return v >= lo && v <= hi }

// axialOf returns the distance of p from the line through the origin along the unit axis, and p's position along it.
func axialOf(p, axis r3.Vec) (radius, along float64) {
	a := p.Dot(axis)
	return p.Sub(axis.Scale(a)).Len(), a
}

// sdRoundedRect is the signed distance, positive outside, from the point (a, b) to the rounded square of half width
// half with corner radius radius, centred at the origin.
func sdRoundedRect(a, b, half, radius float64) float64 {
	qa, qb := math.Abs(a)-(half-radius), math.Abs(b)-(half-radius)
	return math.Hypot(math.Max(qa, 0), math.Max(qb, 0)) + math.Min(math.Max(qa, qb), 0) - radius
}

// pocketEntries are the tile pocket rows for one vertical face: the floor-to-wall corner (mating pair with the tile's
// floor-face edge) and the groove bottom (mating with the tile bead). plane returns the depth of a point along the face
// normal from the origin, and its in-plane offsets from the pocket centre.
func pocketEntries(face string, bead float64, groove listedOptional, plane func(p r3.Vec) (depth, a, b float64)) []listed {
	out := []listed{{name: face + " pocket floor-to-wall corner", near: func(p r3.Vec) bool {
		d, a, b := plane(p)
		return math.Abs(d-cubepuzzle.HalfSize+cubepuzzle.PocketDepth) <= 0.3 &&
			sdRoundedRect(a, b, cubepuzzle.PocketHalf, cubepuzzle.PocketCornerRadius) <= 0.3
	}}}
	if bead > 0 {
		level := cubepuzzle.HalfSize - cubepuzzle.PocketDepth + 0.05 + cubepuzzle.BeadLevel
		out = append(out, listed{name: face + " groove bottom", optional: groove == optionalGroove, near: func(p r3.Vec) bool {
			d, a, b := plane(p)
			return math.Hypot(d-level, sdRoundedRect(a, b, cubepuzzle.TileHalf, cubepuzzle.TileCornerRadius)-(bead+0.05)) <= 0.3
		}})
	}
	return out
}

// listedOptional says whether a groove row may claim no finding (the corner's) or must claim one (the edge's).
type listedOptional bool

const (
	optionalGroove listedOptional = true
	requiredGroove listedOptional = false
)

// cornerListed is the section-read list of the canonical corner (instructions.md rows "Corner"). The corner prints on
// its z = -28.5 face, so the pockets on x = -28.5 and y = -28.5 are the ones sections read.
func cornerListed(dm cubepuzzle.Dimensions, p cubepuzzle.Params) []listed {
	centre := (cubepuzzle.HalfSize + cubepuzzle.CornerInner) / 2
	out := pocketEntries("corner x-face", p.TileBead, optionalGroove, func(q r3.Vec) (float64, float64, float64) {
		return -q.X, q.Y + centre, q.Z + centre
	})
	out = append(out, pocketEntries("corner y-face", p.TileBead, optionalGroove, func(q r3.Vec) (float64, float64, float64) {
		return -q.Y, q.X + centre, q.Z + centre
	})...)
	out = append(out,
		listed{name: "corner foot plane to Rout tips", near: func(q r3.Vec) bool {
			return math.Abs(q.Len()-dm.Rout) <= 0.3 && (math.Abs(q.X+cubepuzzle.FootPlane) <= 0.3 ||
				math.Abs(q.Y+cubepuzzle.FootPlane) <= 0.3) && q.Z <= -15
		}},
		// The foot's R2 round meets Rout in tips that read in every case (5 findings).
		listed{name: "corner foot round to Rout tip", near: func(q r3.Vec) bool {
			return math.Abs(q.Len()-dm.Rout) <= 0.3 && math.Hypot(q.X+7, q.Y+7) <= 2.3 && q.Z <= -20
		}},
	)
	// J1: where the column's rounds rise from the foot's Rout top. The round reads at a slant where the J1 loop runs
	// nearly parallel to the bed, at 105 degrees or less; a sharp J1 reads 127 degrees or more, so the round's entry
	// claims nothing over 115 and a sharp J1 fails the check. Where J1 is one closed edge that decad cannot round, it
	// reads sharp, and so does the six-edge loop outside the J1 round box, where decad refuses the round.
	j1 := listed{name: "corner J1 round read at a slant", insideOnly: true, maxTurn: 115}
	switch {
	case dm.J1Rounded:
	case j1IsLoop(dm, p):
		j1 = listed{name: "corner J1 loop outside the J1 round box, sharp (pending decad blends)", insideOnly: true}
	default:
		j1 = listed{name: "corner J1 closed edge, sharp (pending a decad sphere-sphere blend)", insideOnly: true}
	}
	j1.near = func(q r3.Vec) bool {
		return math.Abs(q.Len()-dm.Rout) <= 1.0 && math.Max(q.X, math.Max(q.Y, q.Z)) <= -9
	}
	out = append(out, j1)
	return out
}

// edgeListed is the section-read list of the canonical edge (instructions.md rows "Edge"). The edge prints on its
// z = -28.5 face, so the pocket on y = -28.5 is the one sections read.
func edgeListed(dm cubepuzzle.Dimensions, p cubepuzzle.Params) []listed {
	centre := (cubepuzzle.HalfSize + cubepuzzle.LayerInner) / 2
	w := dm.TongueHalfWidth
	out := pocketEntries("edge y-face", p.TileBead, requiredGroove, func(q r3.Vec) (float64, float64, float64) {
		return -q.Y, q.X, q.Z + centre
	})
	// SIDE's narrower tongue and R0.75 tip round leave no section finding here; an unclaimed finding still fails.
	if p.SideClearance != 0.60 || p.RadialClearance != 0.45 {
		out = append(out, listed{name: "edge slab face to Rout tips", near: func(q r3.Vec) bool {
			return math.Abs(q.Len()-dm.Rout) <= 0.3 && math.Abs(math.Abs(q.X)-w) <= 0.3 && q.Z <= -19
		}})
	}
	out = append(out,
		listed{name: "edge slab face to Rin tips", near: func(q r3.Vec) bool {
			return math.Abs(q.Len()-cubepuzzle.Rin) <= 0.3 && math.Abs(math.Abs(q.X)-w) <= 0.3 && q.Z <= -17
		}},
		listed{name: "edge tongue tip plane to Rout tips", near: func(q r3.Vec) bool {
			return math.Abs(q.Len()-dm.Rout) <= 0.3 && math.Abs(q.Y+cubepuzzle.TongueTip) <= 0.3
		}},
		// J2, the slab face to the lobe underside: its round reads at a slant where it runs nearly parallel to the
		// bed.
		listed{name: "edge J2 round read at a slant", insideOnly: true, near: func(q r3.Vec) bool {
			return math.Abs(math.Abs(q.X)-w) <= 1.0 && math.Abs(q.Len()-cubepuzzle.Ru) <= 1.0
		}},
	)
	// J3, the neck face y = -9.75 to the arm top. The round reads at a slant where it runs nearly parallel to the bed,
	// at 146 degrees or less (106.9 to 145.8 by case); a sharp J3 reads up to 177.8, so the round's entry claims nothing
	// over 150 and a sharp J3 fails the check.
	out = append(out, listed{name: "edge J3 round read at a slant", insideOnly: true, maxTurn: 150, near: func(q r3.Vec) bool {
		return math.Abs(q.Y+cubepuzzle.LayerInner) <= 1.0 && math.Abs(q.X) <= w+1 && math.Abs(q.Len()-dm.Rout) <= 1.0
	}})
	// The slab face meets Rout in a true edge of 101 degrees. Where the J3 round on the neck face z = -9.75 ends on
	// Rout (at z = -(LayerInner - ArmRootRound) Rout / (Rout + ArmRootRound), -8.667 at the defaults), the two
	// sections just above it read that edge as a tip of 123.3 degrees at the defaults (no section lands there in
	// MIN, SIDE and MAX).
	end := -(cubepuzzle.LayerInner - cubepuzzle.ArmRootRound) * dm.Rout / (dm.Rout + cubepuzzle.ArmRootRound)
	out = append(out, listed{name: "edge slab face to Rout tips above the J3 round", optional: true, near: func(q r3.Vec) bool {
		return math.Abs(q.Len()-dm.Rout) <= 0.3 && math.Abs(math.Abs(q.X)-w) <= 0.3 && within(q.Z, end, end+0.5)
	}})
	return out
}

// kAxes are the four horizontal bore axes of the core: +-X and +-Y.
var kAxes = []r3.Vec{axisX, axisX.Scale(-1), axisY, axisY.Scale(-1)}

// anyBoreAxis tests a point against a band round each of the given axes: its distance from the axis in [rLo, rHi] and
// its position along the axis in one of the ranges.
func anyBoreAxis(axes []r3.Vec, rLo, rHi float64, ranges ...[2]float64) func(r3.Vec) bool {
	return func(q r3.Vec) bool {
		for _, ax := range axes {
			r, a := axialOf(q, ax)
			if !within(r, rLo, rHi) {
				continue
			}
			for _, rg := range ranges {
				if within(a, rg[0], rg[1]) {
					return true
				}
			}
		}
		return false
	}
}

// hemisphereListed is the section-read list of both K hemispheres (instructions.md rows "K upper", "K lower", "K
// both"). Each half prints with its seam face on the bed. The upper half holds the +Z cavity; the lower half holds the
// -Z cavity and the joint nut pockets.
func hemisphereListed(upper bool, dm cubepuzzle.Dimensions) []listed {
	var out []listed
	if upper {
		out = append(out, listed{name: "K upper +Z cavity hex corners", near: func(q r3.Vec) bool {
			r, _ := axialOf(q, axisZ)
			return within(r, 1.8, 2.8) && within(q.Z, 11, 13)
		}})
	} else {
		out = append(out, listed{name: "K lower -Z cavity hex corners", near: func(q r3.Vec) bool {
			r, _ := axialOf(q, axisZ)
			return within(r, 1.8, 2.8) && within(q.Z, -13, -11)
		}})
		for _, s := range dm.JointSites {
			line := r3.Vec{X: s.Head.X, Y: s.Head.Y}
			out = append(out, listed{name: fmt.Sprintf("K lower joint nut pocket hex corners (%+.1f, %+.1f)", line.X, line.Y),
				near: func(q r3.Vec) bool {
					r, _ := axialOf(q.Sub(line), axisZ)
					return within(r, 1.8, 2.8) && within(q.Z, -13.6, -11.6)
				}})
		}
	}
	out = append(out,
		listed{name: "K bore floor R0.5 rounds read at a slant", near: anyBoreAxis(kAxes, 4.3, 5.0, [2]float64{14.9, 15.6})},
		listed{name: "K bolt-hole far-end R0.55 rounds read at a slant", near: anyBoreAxis(kAxes, 0.6, 1.4, [2]float64{4.7, 5.5})},
		listed{name: "K seam cavity hex side rounds", optional: true,
			near: anyBoreAxis(kAxes, 1.0, 2.8, [2]float64{10.9, 11.6}, [2]float64{12.4, 13.1})},
		// Where the roof-edge chamfers meet the top-edge chamfer of a teardrop start cap, a section 0.05 under the flat top
		// (height 6.425) reads two chamfer turns together over the 0.4 window: 51.9 to 52.8 degrees, four findings in each half.
		listed{name: "K teardrop start-cap chamfer vertices at the flat top", insideOnly: true, near: func(q r3.Vec) bool {
			for _, ax := range kAxes {
				_, a := axialOf(q, ax)
				across := q.Sub(ax.Scale(a))
				across.Z = 0
				if within(a, 15.8, 16.7) && math.Abs(math.Abs(q.Z)-6.375) <= 0.3 && across.Len() <= 1.5 {
					return true
				}
			}
			return false
		}},
		listed{name: "K rim-blunting cone to dome tips", near: func(q r3.Vec) bool {
			for _, s := range dm.JointSites {
				r, _ := axialOf(q.Sub(r3.Vec{X: s.Head.X, Y: s.Head.Y}), axisZ)
				if within(r, 3.2, 4.5) && within(math.Abs(q.Z), 14.4, 15.8) {
					return true
				}
			}
			return false
		}},
	)
	return out
}

// spiderListed is the section-read list of the spider (instructions.md rows "Spider").
func spiderListed() []listed {
	slotWall := func(q r3.Vec) bool {
		r := math.Hypot(q.X, q.Y)
		onCone := math.Abs(r-(21-q.Z)) <= 0.3 && within(q.Z, 5, 15)
		// A slot along +-X has its side walls on y = +-2.17, along +-Y on x = +-2.17.
		wallX := math.Abs(math.Abs(q.Y)-2.17) <= 0.3 && math.Abs(q.X) >= 3
		wallY := math.Abs(math.Abs(q.X)-2.17) <= 0.3 && math.Abs(q.Y) >= 3
		return onCone && (wallX || wallY)
	}
	xy := []r3.Vec{axisX, axisX.Scale(-1), axisY, axisY.Scale(-1)}
	return []listed{
		{name: "S +-Z keyhole hex corners", near: func(q r3.Vec) bool {
			r, _ := axialOf(q, axisZ)
			return within(r, 1.8, 2.8) && within(math.Abs(q.Z), 11, 13)
		}},
		{name: "S +-X/+-Y keyhole slot walls leaving the upper cone", near: slotWall},
		{name: "S +-X/+-Y bolt-hole far-end R0.55 rounds", optional: true, near: anyBoreAxis(xy, 0.6, 1.4, [2]float64{4.7, 5.5})},
		{name: "S +-X/+-Y keyhole cap R0.5 rounds", near: anyBoreAxis(xy, 1.0, 2.8, [2]float64{10.9, 11.6}, [2]float64{12.4, 13.1})},
	}
}

// planarLevels returns the offsets along axis of the body's planar faces that are normal to axis.
func planarLevels(b *decad.Body, axis r3.Vec) []float64 {
	var out []float64
	for _, f := range b.Faces() {
		pl, ok := f.Surface().(decad.Plane)
		if !ok || math.Abs(math.Abs(pl.Frame.N().Dot(axis))-1) > 1e-9 {
			continue
		}
		out = append(out, pl.Frame.Origin().Dot(axis))
	}
	slices.Sort(out)
	return out
}

// sectionHeights returns the offsets at which to read the part: every 0.25 from 0.125 above the bed up to the part's top,
// less any within 0.02 of a bed-parallel planar face level, for a sphere-faced part; MidHeights otherwise.
func sectionHeights(t *testing.T, p printPart) []float64 {
	t.Helper()
	if !p.sphere {
		h, err := cornercheck.MidHeights(p.body, p.axis)
		require.NoError(t, err, p.name)
		return h
	}
	box, err := p.body.Bounds()
	require.NoError(t, err, p.name)
	_, top := boxAxial(box, p.axis)
	levels := planarLevels(p.body, p.axis)
	var out []float64
	for k := 0; ; k++ {
		h := p.hBed + 0.125 + 0.25*float64(k)
		if h >= top {
			break
		}
		skip := false
		for _, l := range levels {
			if math.Abs(l-h) < 0.02 {
				skip = true
			}
		}
		if !skip {
			out = append(out, h)
		}
	}
	require.NotEmpty(t, out, p.name)
	return out
}

// readCorners reads the part's sections, and requires that every finding is claimed by a listed entry and that every
// non-optional entry claims one. It returns the number of sections and findings read.
func readCorners(ctx context.Context, t *testing.T, p printPart) (sections, findings int) {
	t.Helper()
	began := time.Now()
	heights := sectionHeights(t, p)
	claims := make([]int, len(p.entries))
	var rest []cornercheck.Finding
	for _, h := range heights {
		fs, err := cornercheck.Section(ctx, p.body, p.axis, h)
		require.NoError(t, err, "%s at height %.3f", p.name, h)
		for _, f := range fs {
			hit := false
			for i, e := range p.entries {
				if e.insideOnly && f.Kind != cornercheck.Inside {
					continue
				}
				if e.maxTurn > 0 && f.Turn > e.maxTurn {
					continue
				}
				if e.near(f.At) {
					claims[i]++
					hit = true
				}
			}
			if !hit {
				rest = append(rest, f)
			}
			findings++
		}
	}
	var unused []string
	for i, e := range p.entries {
		if claims[i] == 0 && !e.optional {
			unused = append(unused, e.name)
		}
	}
	for i, e := range p.entries {
		t.Logf("P1 %s: %q claimed %d findings (optional %v)", p.name, e.name, claims[i], e.optional)
	}
	t.Logf("P1 %s: %d sections, %d findings, %d unclaimed, in %v", p.name, len(heights), findings, len(rest),
		time.Since(began).Round(time.Second))
	require.Empty(t, rest, "%s: unlisted corners: %s", p.name, cornercheck.Report(rest, 10))
	require.Empty(t, unused, "%s: listed corners that claim no finding: %s", p.name, strings.Join(unused, "; "))
	return len(heights), findings
}

// printParts returns the printed bodies of a built model in their print orientation (D15): the canonical corner, edge and
// center, the tile, the sleeve, the K halves and key or the spider.
func printParts(t *testing.T, m *cubepuzzle.Model, p cubepuzzle.Params) []printPart {
	t.Helper()
	dm := m.Dimensions
	parts := []printPart{
		{name: "corner", body: m.Corners[0].Body, axis: axisZ, hBed: -cubepuzzle.HalfSize, sphere: true,
			entries: cornerListed(dm, p)},
		{name: "edge", body: m.Edges[0].Body, axis: axisZ, hBed: -cubepuzzle.HalfSize, sphere: true,
			entries: edgeListed(dm, p)},
		{name: "center", body: m.Centers[0].Body, axis: axisZ, hBed: -cubepuzzle.HalfSize, sphere: true},
		{name: "tile", body: tileOn(t, m, "z"), axis: axisZ},
		{name: "sleeve", body: m.Stacks[0].Sleeve, axis: axisZ},
	}
	if p.Core == cubepuzzle.CoreSpider {
		return append(parts, printPart{name: "spider", body: m.Spider, axis: axisZ, hBed: -15, sphere: true,
			entries: spiderListed()})
	}
	return append(parts,
		printPart{name: "K upper half", body: m.CoreHalves[0], axis: axisZ, hBed: 0, sphere: true,
			entries: hemisphereListed(true, dm)},
		// The lower half prints seam down, flipped: its print axis is -Z and the heights run from the seam.
		printPart{name: "K lower half", body: m.CoreHalves[1], axis: axisZ.Scale(-1), hBed: 0, sphere: true,
			entries: hemisphereListed(false, dm)},
		printPart{name: "key", body: m.Keys[0], axis: axisZ},
	)
}

// tileOn returns a tile whose thickness axis is the given world axis ("x", "y" or "z"): a tile lying on a face of that
// normal. Sections of a tile are read normal to its thickness.
func tileOn(t *testing.T, m *cubepuzzle.Model, axis string) *decad.Body {
	t.Helper()
	idx := map[string]int{"x": 0, "y": 1, "z": 2}[axis]
	for _, pc := range [][]cubepuzzle.Piece{m.Corners[:1], m.Edges[:1], m.Centers[:1]} {
		for _, p := range pc {
			for _, tile := range p.Tiles {
				box, err := tile.Bounds()
				require.NoError(t, err)
				ext := [3]float64{box.Max.X - box.Min.X, box.Max.Y - box.Min.Y, box.Max.Z - box.Min.Z}
				if ext[idx] < 3 && ext[(idx+1)%3] > 3 && ext[(idx+2)%3] > 3 {
					return tile
				}
			}
		}
	}
	require.FailNow(t, "no tile with that thickness axis", axis)
	return nil
}

// j1IsLoop reports whether the corner's J1 is the six-edge loop (the column's plan-round cylinders meet Rout), from the
// closed form of steps.md corner step 4: d = 2 ri^2 - s^2 > 0.
func j1IsLoop(dm cubepuzzle.Dimensions, p cubepuzzle.Params) bool {
	ri := p.InnerRound
	c := cubepuzzle.CornerInner + ri
	s := (ri*ri + 3*c*c - dm.Rout*dm.Rout) / (2 * c)
	return 2*ri*ri-s*s > 0
}
