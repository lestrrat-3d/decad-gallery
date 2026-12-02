package cubepuzzle_test

// CI: isolated-tests

import (
	"testing"
)

// One test for each parameter case builds the cube once and runs every check of the case on it (caseChecks lists the
// checks and the cases each covers). The cube of a case is read-only, so the checks share it, and the next case drops it.

func TestCubePuzzleCaseDEF(t *testing.T) {
	requireCaseChecks(t, caseDEF())
}

func TestCubePuzzleCaseSPIDER(t *testing.T) {
	requireCaseChecks(t, caseSPIDER())
}

func TestCubePuzzleCaseMIN(t *testing.T) {
	requireCaseChecks(t, caseMIN())
}

func TestCubePuzzleCaseMAX(t *testing.T) {
	requireCaseChecks(t, caseMAX())
}

func TestCubePuzzleCaseSIDE(t *testing.T) {
	requireCaseChecks(t, caseSIDE())
}

func TestCubePuzzleCaseRI55(t *testing.T) {
	requireCaseChecks(t, caseRI55())
}
