package cubepuzzle_test

import (
	"testing"

	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/stretchr/testify/require"
)

// paramCase is one parameter case of the model's checks with the derived values that
// instructions.md "Representative cases" lists for it.
type paramCase struct {
	name   string
	params cubepuzzle.Params

	rout, rk, w                       float64
	boreRadius, boreTop               float64
	tubeEnd, shoulder, junctionMargin float64
	jointTilt, bluntRadius            float64
	j1Rounded                         bool    // J1 is the six-edge loop the model rounds; MAX's is one closed edge
	lobeRound                         float64 // J2 round radius
}

// caseDEF is the defaults with the K core.
func caseDEF() paramCase {
	return paramCase{
		name: "DEF", params: cubepuzzle.DefaultParams(),
		rout: 23.05, rk: 20.55, w: 4.55, boreRadius: 2.45, boreTop: 2.85,
		tubeEnd: 15.25, shoulder: 22.35, junctionMargin: 0.30, jointTilt: 31.073440, bluntRadius: 4.336107,
		j1Rounded: true, lobeRound: 0.5,
	}
}

// caseSPIDER is the defaults with the S core.
func caseSPIDER() paramCase {
	c := caseDEF()
	c.name = "SPIDER"
	c.params.Core = cubepuzzle.CoreSpider
	c.jointTilt, c.bluntRadius = 0, 0
	return c
}

// caseMIN sets every field to its range minimum, the K core and no bead.
func caseMIN() paramCase {
	c := caseDEF()
	c.name = "MIN"
	c.params = cubepuzzle.Params{
		Core: cubepuzzle.CoreSphere, RadialClearance: 0.45, SideClearance: 0.45,
		FaceRound: 2.5, InnerRound: 5.0, CenterInnerRound: 3.5,
		CenterRadialGap: 0.25, CenterAxialGap: 0.25, TileBead: 0,
	}
	return c
}

// caseMAX sets every field to its range maximum with the K core.
func caseMAX() paramCase {
	return paramCase{
		name: "MAX",
		params: cubepuzzle.Params{
			Core: cubepuzzle.CoreSphere, RadialClearance: 0.60, SideClearance: 0.60,
			FaceRound: 3.0, InnerRound: 6.0, CenterInnerRound: 6.0,
			CenterRadialGap: 0.40, CenterAxialGap: 0.40, TileBead: 0.20,
		},
		rout: 22.90, rk: 20.40, w: 4.40, boreRadius: 2.60, boreTop: 3.00,
		tubeEnd: 15.40, shoulder: 22.20, junctionMargin: 1.15, jointTilt: 31.327654, bluntRadius: 4.346160,
		lobeRound: 0.55,
	}
}

// caseSIDE is the defaults with SideClearance 0.60, the smallest junction landing margin.
func caseSIDE() paramCase {
	c := caseDEF()
	c.name = "SIDE"
	c.params.SideClearance = 0.60
	c.w = 4.40
	c.junctionMargin = 0.15
	return c
}

// caseRI55 is the defaults with InnerRound 5.5, above J1MaxInnerRound (outside the J1 round box): J1 is the six-
// edge loop but stays sharp, because decad refuses its round there. It runs the build (B1) and corner checks only.
func caseRI55() paramCase {
	c := caseDEF()
	c.name = "RI55"
	c.params.InnerRound = 5.5
	c.junctionMargin = 0.80
	c.j1Rounded = false
	return c
}

// mainCases are the four cases that every check runs.
func mainCases() []paramCase {
	return []paramCase{caseDEF(), caseSPIDER(), caseMIN(), caseMAX()}
}

// allCases adds SIDE, which runs in the build, clearance and corner checks only.
func allCases() []paramCase {
	return append(mainCases(), caseSIDE())
}

// expectedCounts are the body counts of every container for a core.
func expectedCounts(core cubepuzzle.CoreKind) map[string]int {
	counts := map[string]int{"Corners": 8, "Edges": 12, "Centers": 6, "Tiles": 54, "Sleeves": 6}
	if core == cubepuzzle.CoreSpider {
		counts["Core"], counts["Bolts"], counts["Nuts"] = 1, 6, 6
		return counts
	}
	counts["Core Halves"], counts["Keys"], counts["Bolts"], counts["Nuts"] = 2, 2, 8, 8
	return counts
}

// requireSketchesConstrained requires every sketch of the model to be fully constrained: status FullyConstrained,
// DOF 0, no redundancy and no conflict.
func requireSketchesConstrained(t *testing.T, name string, m *cubepuzzle.Model) {
	t.Helper()
	require.NotEmpty(t, m.Sketches, name)
	failed := 0
	for i, sk := range m.Sketches {
		require.NotNil(t, sk, "%s sketch %d", name, i)
		if err := sketchcheck.VerifyFullyConstrained(t.Context(), sk); err != nil {
			failed++
			if failed <= 10 {
				t.Errorf("%s sketch %d of %d: %v", name, i, len(m.Sketches), err)
			}
		}
	}
	require.Zero(t, failed, "%s: %d of %d sketches are not fully constrained", name, failed, len(m.Sketches))
}
