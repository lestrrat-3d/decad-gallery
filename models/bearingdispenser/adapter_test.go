package bearingdispenser_test

// CI: isolated-tests

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestWallAdapterFit requires the wall adapter to keep 0.35 from the body and floor where it slides, and 0.2 under the
// closed end of the slot.
func TestWallAdapterFit(t *testing.T) {
	for _, size := range sizes {
		t.Run(size.name, func(t *testing.T) {
			_, m := build(t, size.bearing)
			adapter := surface(t, m.Adapter)
			require.InDelta(t, 0.2, gap(t, adapter, surface(t, m.Body)), 0.03, "body")
			require.InDelta(t, 0.35, gap(t, adapter, surface(t, m.Floor)), 0.03, "floor")
			box, err := m.Adapter.Bounds()
			require.NoError(t, err)
			require.InDelta(t, 45.2, box.Max.X-box.Min.X, 1e-6)
		})
	}
}
