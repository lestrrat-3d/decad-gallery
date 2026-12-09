package planetarygearbox_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/models/planetarygearbox"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestHelixAngleProblems(t *testing.T) {
	for _, kit := range planetarygearbox.SupportedCombinations() {
		for _, degrees := range []float64{15, -15, 30, -30} {
			p, err := planetarygearbox.DefaultParamsFor(kit.Name)
			require.NoError(t, err)
			p.HelixAngle = degrees * math.Pi / 180
			require.Empty(t, planetarygearbox.Problems(p), "%s at %v°", kit.Name, degrees)
		}
	}
	for name, tc := range map[string]struct {
		degrees float64
		want    string
	}{
		"past 30°":              {31, "helix angle"},
		"past 30° left":         {-31, "helix angle"},
		"planet twist under 1°": {1, "twists the planet"},
		"not finite":            {math.Inf(1), "HelixAngle must be finite"},
	} {
		p := planetarygearbox.DefaultParams()
		p.HelixAngle = tc.degrees * math.Pi / 180
		require.ErrorContains(t, p.Validate(), tc.want, name)
	}
	// At 1° the ring tool twists 0.45° over its 16 mm, also under 1°.
	p := planetarygearbox.DefaultParams()
	p.HelixAngle = math.Pi / 180
	require.Contains(t, planetarygearbox.Problems(p), "helix angle 0.017453292519943295 twists the ring 0.45° over 16 mm; "+
		"a helical part must twist 1° to 45°")
	// A thick gear twists the sun past 45°.
	p = planetarygearbox.DefaultParams()
	p.HelixAngle, p.GearThickness = 30*math.Pi/180, 12
	require.Contains(t, planetarygearbox.Problems(p), "helix angle 0.5235987755982989 twists the sun 61.07° over 12 mm; "+
		"a helical part must twist 1° to 45°")
}

func TestHelicalGearbox(t *testing.T) {
	p := helicalParams()
	doc, box := helicalGearbox(t)
	require.Len(t, doc.Bodies(), 42)
	for _, nb := range box.Named() {
		require.True(t, nb.Body.IsSolid(), "%s is solid", nb.Name)
	}
	requireContainers(t, doc, box)
	requireFitClearances(t, box, p)
	requireEdgeFinishing(t, box, p)
}

// The helical loft is ruled between its two sections, so the ring roots sink toward the tool's middle; the ring tool
// reaches deeper by that sag, which keeps the ring root to planet tip clearance at the gear faces, at 15° and at 30°.
func TestHelicalTipRootClearance(t *testing.T) {
	_, box := helicalGearbox(t)
	requireTipRootClearance(t, box, helicalParams())
	requireFaceTipRootClearance(t, box, helicalParams())
}

func TestSteepHelicalTipRootClearance(t *testing.T) {
	doc, box := steepHelicalGearbox(t)
	require.Len(t, doc.Bodies(), 42)
	requireFaceTipRootClearance(t, box, steepHelicalParams())
}

func TestHelicalMeshThroughCarrierTurn(t *testing.T) {
	_, box := helicalGearbox(t)
	requireHelicalMesh(t, box, helicalParams(), 0, 12)
}

// Helical teeth block a straight pull along the axis, so Explode keeps the ring, the sun, the planets and the nuts in
// the ring together: they move by one offset and only they may share space.
func TestHelicalExplodedGearbox(t *testing.T) {
	p := helicalParams()
	doc, box := helicalGearbox(t)
	set, err := box.Set(doc, p)
	require.NoError(t, err)
	layout, err := box.Explode(t.Context(), set)
	require.NoError(t, err)
	offsets := map[string]r3.Vec{}
	for _, part := range layout.Parts {
		offsets[part.Name] = part.Offset
	}
	group := map[string]bool{planetarygearbox.RingName: true, planetarygearbox.SunName(0): true}
	for i := range box.Stages[0].Planets {
		group[planetarygearbox.PlanetName(0, i)] = true
	}
	for i := range len(box.Nuts) / 2 {
		group[planetarygearbox.FrontNutName(i)], group[planetarygearbox.RearNutName(i)] = true, true
	}
	for i := range box.EarNuts {
		group[planetarygearbox.EarNutName(i)] = true
	}
	ring := offsets[planetarygearbox.RingName]
	require.Positive(t, ring.Len(), "the ring moves")
	for name := range group {
		require.InDelta(t, 0, offsets[name].Sub(ring).Len(), 1e-9, "%s moves with the ring", name)
	}
	for _, pair := range layout.Overlaps {
		require.True(t, group[pair[0]] && group[pair[1]], "%s and %s share space", pair[0], pair[1])
	}
	l, _, err := set.Linkage(planetarygearbox.RingName, nil)
	require.NoError(t, err)
	// The input shaft with its sun, the carrier with its output shaft, and each planet with its bearing.
	require.Len(t, l.Links(), 2+p.PlanetCount)
}

// In a two-stage helical gearbox the ring's helix runs on into the second stage, whose sun and planets are turned to
// meet it; the second sun's D bore is turned back so its flat still meets the link shaft's flat.
func TestHelicalTwoStages(t *testing.T) {
	p := helicalTwoStageParams()
	_, box := helicalTwoStageGearbox(t)
	requireHelicalMesh(t, box, p, 1, 4)
	pitch := p.GearThickness + p.CarrierThickness + 2*p.StageGap
	requireSectionClearance(t, box.Stages[1].Sun, box.Stages[0].Shaft, pitch+p.GearThickness/2, 0)
}
