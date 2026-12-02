package cubepuzzle_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// requireBuildCase is B1 and B2 for one parameter case: the build, its body counts, containers, sketches and verified
// tessellations. The cube is the one the case shares with its other checks, built on first use (builtCaseFor).
func requireBuildCase(t *testing.T, c paramCase) {
	t.Helper()
	start := time.Now()
	b := builtCaseFor(t, c.params)
	doc, m := b.doc, b.model
	t.Logf("%s ready in %v", c.name, time.Since(start))

	// B1: body counts, containers, sketches.
	want := expectedCounts(c.params.Core)
	require.Equal(t, want, containerCounts(doc), "container body counts, keys %v", sortedKeys(want))
	total := 0
	for _, n := range want {
		total += n
	}
	require.Len(t, doc.Bodies(), total, "live bodies: no stray body stays outside the containers")
	require.NoError(t, doc.VerifyContainers().Err())
	requireSketchesConstrained(t, c.name, m)
	require.InDelta(t, c.rout, m.Dimensions.Rout, 1e-9)
	if c.name == "SIDE" || c.name == "RI55" {
		return // SIDE and RI55 run B1 only
	}

	// B2: every body is solid, has one shell and a verified tessellation at its chord.
	for _, nb := range modelBodies(m, c.params.Core) {
		requireVerifiedBody(t, t.Context(), nb.name, nb.body, nb.chord)
	}
	require.Len(t, modelBodies(m, c.params.Core), total)
}

// requireSketches requires every sketch of the case's cube to be fully constrained and each to be its own object.
func requireSketches(t *testing.T, c paramCase) {
	t.Helper()
	m := builtCaseFor(t, c.params).model
	requireSketchesConstrained(t, c.name, m)
	// Every sketch is its own object: no sketch is appended twice.
	seen := map[any]struct{}{}
	for _, sk := range m.Sketches {
		seen[sk] = struct{}{}
	}
	require.Len(t, seen, len(m.Sketches), "%s: duplicate sketch entries", c.name)
}
