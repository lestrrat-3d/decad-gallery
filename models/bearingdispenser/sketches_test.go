package bearingdispenser_test

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad-gallery/models/bearingdispenser"
	"github.com/lestrrat-3d/sketch"
	"github.com/stretchr/testify/require"
)

// TestSketchesFullyConstrained measures every sketch of the finished dispenser and of its test section, those of its
// bolts and nuts included. The counts make a sketch that the model leaves out of its list fail here.
func TestSketchesFullyConstrained(t *testing.T) {
	for _, size := range []struct {
		name    string
		bearing bearingdispenser.Bearing
		section bool
		count   int
	}{
		{"605", bearingdispenser.Bearing605, false, 58},
		{"608", bearingdispenser.Bearing608, false, 58},
		{"between", bearingdispenser.Bearing{OD: 17.3, Width: 6.1, Bore: 6}, false, 58},
		{"605 test section", bearingdispenser.Bearing605, true, 49},
		{"608 test section", bearingdispenser.Bearing608, true, 49},
	} {
		t.Run(size.name, func(t *testing.T) {
			construct := bearingdispenser.Build
			if size.section {
				construct = bearingdispenser.BuildTestSection
			}
			m, err := construct(t.Context(), bearingdispenser.NewDocument(), bearingdispenser.Params{Bearing: size.bearing})
			require.NoError(t, err)
			sketches := allSketches(m)
			require.Len(t, sketches, size.count)
			for i, s := range sketches {
				report := s.Verify(t.Context())
				t.Logf("sketch %d: %s, %d points, %d curves, %d constraints, DOF %d, %d redundant, %d conflicts", i,
					report.Status, len(s.Points()), len(s.Entities()), len(s.Constraints()), report.DOF,
					len(report.Redundant), len(report.Conflicts))
				require.Equal(t, sketch.FullyConstrained, report.Status, "sketch %d", i)
				require.Zero(t, report.DOF, "sketch %d", i)
				require.Empty(t, report.Redundant, "sketch %d", i)
				require.Empty(t, report.Conflicts, "sketch %d", i)
				require.NoError(t, report.Check(), "sketch %d", i)
				for j, p := range s.Points() {
					require.False(t, p.IsFixed(), "sketch %d point %d is fixed in place", i, j)
				}
			}
		})
	}
}
