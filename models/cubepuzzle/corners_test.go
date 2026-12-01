package cubepuzzle_test

// CI: isolated-tests

import (
	"testing"
)

// P1: every printed part in its print orientation reads no sharp inside corner and no sharp tip that
// instructions.md "Retained sharp corners" does not list (internal/cornercheck sections; the section-read rows are
// passed as exemptions, the unread rows lie on edges parallel to the bed and are never passed). Every non-optional
// row must claim a finding, so a row exists only in the cases where its feature exists.
func TestCubePuzzleCorners(t *testing.T) {
	for _, c := range allCases() {
		t.Run(c.name, func(t *testing.T) {
			m := builtModel(t, c.params)
			for _, part := range printParts(t, m, c.params) {
				t.Run(part.name, func(t *testing.T) { readCorners(t.Context(), t, part) })
			}
		})
	}
}
