package disclock

// CI: isolated-tests

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestPrintsWithoutSupport reads every printed part in its print orientation and requires each surface that faces
// downward more than 45 degrees from vertical to be a bridge: no wider than 6 mm across, and clear of the bed. A
// round surface lying on the bed, such as a round shackle on its side or a rounded bed edge, fails, because its lowest
// layers grow out over nothing.
func TestPrintsWithoutSupport(t *testing.T) {
	_, kit := buildKit(t)
	for _, p := range printedParts(kit) {
		for _, f := range downwardFaces(t, p.Body, p.PrintUp) {
			require.True(t, f.bridged(), "%s: %v", p.Name, f)
		}
	}
}
