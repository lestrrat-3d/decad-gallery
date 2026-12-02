package cubepuzzle_test

import (
	"slices"
	"testing"
)

// caseCheck is one check of a parameter case: its name, the cases it covers and its body.
type caseCheck struct {
	name  string
	cases []paramCase
	run   func(t *testing.T, c paramCase)
}

// defAndSpider are the two cases of the defaults, one for each core.
func defAndSpider() []paramCase { return []paramCase{caseDEF(), caseSPIDER()} }

// caseChecks lists every check of the model in the order that one case runs them. The cube of a case is built once and
// every check of the case reads it. The order keeps the memory of one case low: the checks that read only the built
// cube come first, while no assembly is held; then the checks of the assembly with its tiles (the fit chords), then the
// checks that need no tiles (the path chords, which the assembly with tiles also serves), and last the continuous
// turns, which mesh the bodies at their own chords.
func caseChecks() []caseCheck {
	continuous := func(layer string, i int) caseCheck {
		return caseCheck{"TurnContinuous" + layer, []paramCase{caseDEF(), caseMIN(), caseSPIDER()}, requireTurnContinuous(i)}
	}
	return []caseCheck{
		// B1, B2 and the sketch check: every case.
		{"BuildCases", append(allCases(), caseRI55()), requireBuildCase},
		{"Sketches", allCases(), requireSketches},
		// C2, C4 and F1, F3: the defaults with each core.
		{"RadiusBounds", defAndSpider(), requireRadiusBounds},
		{"TileBounds", defAndSpider(), requireTileBounds},
		{"FastenerSeating", defAndSpider(), requireFastenerSeating},
		{"FastenerMaterial", defAndSpider(), requireFastenerMaterial},
		// P1: every case. P2 to P4: the four main cases.
		{"Corners", append(allCases(), caseRI55()), requireCorners},
		{"Overhang", mainCases(), requireOverhang},
		{"Walls", mainCases(), requireWalls},
		{"EdgeFinish", mainCases(), requireEdgeFinish},
		// The assembly with its tiles: C1 and C3 for every case, then the checks of the defaults.
		{"AssembledClearance", allCases(), requireAssembledClearance},
		{"ClampedContacts", defAndSpider(), requireClampedContacts},
		{"FastenerClearance", defAndSpider(), requireFastenerClearance},
		{"TurnSampled", defAndSpider(), requireTurnSampled},
		{"AssemblyStackLast", defAndSpider(), requireAssemblyStackLast},
		// The assembly without tiles.
		{"AssemblyCorners", defAndSpider(), requireAssemblyCorners},
		{"AssemblyEdges", defAndSpider(), requireAssemblyEdges},
		{"AssemblyStacksHome", defAndSpider(), requireAssemblyStacksHome},
		{"TurnOwnStack", defAndSpider(), requireTurnOwnStack},
		// T2 at the motion chords, one check for each outer layer.
		continuous("X", 0),
		continuous("Y", 1),
		continuous("Z", 2),
	}
}

// requireCaseChecks runs every check that covers the case, each as a subtest named for it. A subtest fails alone: the
// ones after it still run, and each subtest also passes when run alone (-run '^TestCubePuzzleCase<NAME>$/^<check>$').
func requireCaseChecks(t *testing.T, c paramCase) {
	t.Helper()
	for _, check := range caseChecks() {
		if !slices.ContainsFunc(check.cases, func(o paramCase) bool { return o.name == c.name }) {
			continue
		}
		t.Run(check.name, func(t *testing.T) { check.run(t, c) })
	}
}
