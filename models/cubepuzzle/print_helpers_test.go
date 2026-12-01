package cubepuzzle_test

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// P2: overhang. In its print orientation no part leans a face past 45.5 degrees over air except in the zones that
// instructions.md "Printing and bed" lists, and the Rin and Ru spheres, the K dome, the sleeve journal and the flange
// underside have none. The area of the supported Rout faces is logged for the slicer.
func requireOverhang(t *testing.T, c paramCase) {
	t.Helper()
	m := builtModel(t, c.params)
	for _, part := range overhangParts(m, c.params) {
		t.Run(part.name, func(t *testing.T) {
			r := readOverhang(t, part)
			t.Logf("P2 %s: downward area %.3f mm2, by zone %v, forbidden %v", part.name, r.downward, r.zoneArea, r.forbidden)
			require.Empty(t, r.forbidden, "%s: downward faces in forbidden zones", part.name)
			require.Zero(t, len(r.loose), "%s: %s", part.name, describeLoose(part, r.loose))
		})
	}
}

// P3: walls. A part that bends in use (the feet and arms) is 1.2 mm or more; every other wall is 0.8 mm or more. The
// figures that the profile fixes are checked as formulas from the fixed dimensions; the rest are read on sections of the
// printed parts in their print orientation, as the least distance between two loops of one section less both loops' proven
// distance to the surface. The walls round the K nut cavities, the joint head and nut pockets and the sleeve's head pocket
// (1.0 mm or more) are checked by requireFastenerMaterial; the wall between the joint counterbores and the +-Z bore
// is read here.
func requireWalls(t *testing.T, c paramCase) {
	t.Helper()
	const bend, wall = 1.2, 0.8
	m := builtModel(t, c.params)
	dm := m.Dimensions

	// Formulas (D6, D8): the foot and the arm are one shell between Rin and Rout; the tongue slab is 2 w wide; the
	// center tube is 0.85 round the counterbore; the sleeve journal is 0.9 round the bolt bore.
	require.GreaterOrEqual(t, dm.Rout-cubepuzzle.Rin, bend, "foot and arm shell")
	require.GreaterOrEqual(t, 2*dm.TongueHalfWidth, bend, "tongue slab")
	require.GreaterOrEqual(t, cubepuzzle.TongueTip, bend, "tongue tip distance from the face axis")
	require.GreaterOrEqual(t, cubepuzzle.CenterTubeRadius-cubepuzzle.CounterboreRadius, wall-1e-9, "center tube at the counterbore")
	require.GreaterOrEqual(t, cubepuzzle.SleeveJournalRadius-1.3, wall-1e-9, "sleeve journal")

	// Sections. The center prints visible face down (bed z = -28.5): its cap side wall is the material between the
	// block's side and the Ru sphere's circle just above the CenterCut plane (a = 22.0), and the tile pocket on its bed
	// face is read at heights above the bed. The corner and the edge are read at the same heights for their bed-face
	// pocket.
	capFrames := []r3.Frame{axialFrame(t, axisZ, -(cubepuzzle.CenterCut + 0.02))}
	least := requireMaterialGap(t, "center cap side wall", m.Centers[0].Body, capFrames, 3, wall)
	t.Logf("P3 %s center cap side wall: least gap %.4f", c.name, least)
	pocketFrames := func(heights ...float64) []r3.Frame {
		var out []r3.Frame
		for _, h := range heights {
			out = append(out, axialFrame(t, axisZ, -cubepuzzle.HalfSize+h))
		}
		return out
	}
	heights := []float64{0.125, 0.625, 1.125, 1.625, 2.0}
	for _, p := range []struct {
		name string
		body *decad.Body
	}{{"corner", m.Corners[0].Body}, {"edge", m.Edges[0].Body}, {"center", m.Centers[0].Body}} {
		least := requireMaterialGap(t, p.name+" tile pocket wall", p.body, pocketFrames(heights...), 2, wall)
		t.Logf("P3 %s %s tile pocket wall: least gap %.4f", c.name, p.name, least)
	}
	if c.params.Core == cubepuzzle.CoreSpider {
		return
	}
	// The key pockets: 3.3 from the nearest void at the defaults (0.8 asked).
	for i, half := range m.CoreHalves {
		sign := 1.0
		if i == 1 {
			sign = -1
		}
		least := requireMaterialGap(t, "K half key pockets", half, []r3.Frame{axialFrame(t, axisZ, sign*1.0)}, 3, wall)
		t.Logf("P3 %s half %d key pockets: least gap %.4f", c.name, i, least)
		// The wall between the joint counterbores and the +-Z bore, 1.0 or more. It is 2.46 between the two cylinders
		// and narrows toward the dome, where the blunting cone cuts the counterbore wider: 1.70 where the cone meets
		// the dome (z 19.44 at the defaults, 19.29 at the maximum). The planes run from the bore's start (a = 15.0)
		// to 0.1 under that line, so the thinnest reading is the one near the dome.
		var frames []r3.Frame
		for _, z := range []float64{15.25, 15.75, 16.5, 17.5, 18.5, 19.0, 19.2} {
			frames = append(frames, axialFrame(t, axisZ, sign*z))
		}
		least = requireMaterialGap(t, "K half counterbore to the +-Z bore", half, frames, 2, 1.0)
		t.Logf("P3 %s half %d counterbore to the +-Z bore: least gap %.4f", c.name, i, least)
	}
}

// P4: surface edge finishing. The K seam face is the one planar face of 400 mm2 or more, and its rim carries the 0.5
// chamfer; no other planar face group of any printed part reaches 400 mm2.
func requireEdgeFinish(t *testing.T, c paramCase) {
	t.Helper()
	m := builtModel(t, c.params)
	for _, part := range overhangParts(m, c.params) {
		t.Run(part.name, func(t *testing.T) {
			big := bigPlanarGroups(t, part)
			if part.name != "K upper half" && part.name != "K lower half" {
				require.Empty(t, big, "%s: planar face groups of 400 mm2 or more: %v", part.name, big)
				return
			}
			// The seam face is the one large group, and its rim stops 0.5 inside the sphere: the chamfer.
			require.Len(t, big, 1, "%s: planar face groups of 400 mm2 or more: %v", part.name, big)
			require.InDelta(t, 0, math.Abs(big[0].offset), 1e-9, "%s: the large face is the seam z = 0", part.name)
			rim := seamRimRadius(t, part)
			require.InDelta(t, m.Dimensions.RK-0.5, rim, part.bound(t)+1e-6, "%s seam rim radius", part.name)
		})
	}
}

// P1: every printed part in its print orientation reads no sharp inside corner and no sharp tip that
// instructions.md "Retained sharp corners" does not list (internal/cornercheck sections; the section-read rows are
// passed as exemptions, the unread rows lie on edges parallel to the bed and are never passed). Every non-optional
// row must claim a finding, so a row exists only in the cases where its feature exists.
func requireCorners(t *testing.T, c paramCase) {
	t.Helper()
	m := builtModel(t, c.params)
	for _, part := range printParts(t, m, c.params) {
		t.Run(part.name, func(t *testing.T) { readCorners(t.Context(), t, part) })
	}
}
