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
		bump    *float64
		section bool
		count   int
	}{
		{"605", bearingdispenser.Bearing605, nil, false, 25},
		{"608", bearingdispenser.Bearing608, nil, false, 25},
		{"between", bearingdispenser.Bearing{OD: 17.3, Width: 6.1, Bore: 6}, nil, false, 25},
		{"605 test section", bearingdispenser.Bearing605, nil, true, 19},
		{"608 test section", bearingdispenser.Bearing608, nil, true, 19},
		{"605 no bump", bearingdispenser.Bearing605, new(0.0), true, 19},
		{"608 no bump", bearingdispenser.Bearing608, new(0.0), true, 19},
		{"605 bump 0.1", bearingdispenser.Bearing605, new(0.1), true, 19},
		{"608 bump 0.1", bearingdispenser.Bearing608, new(0.1), true, 19},
		{"608 bump 1", bearingdispenser.Bearing608, new(1.0), true, 19},
	} {
		t.Run(size.name, func(t *testing.T) {
			construct := bearingdispenser.Build
			if size.section {
				construct = bearingdispenser.BuildTestSection
			}
			m, err := construct(t.Context(), bearingdispenser.NewDocument(), bearingdispenser.Params{Bearing: size.bearing, LeverBump: size.bump})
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
