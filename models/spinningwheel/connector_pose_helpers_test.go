package spinningwheel_test

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/decad-gallery/models/spinningwheel"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// requireConnectorPose rebuilds the compliant connector at one pose and checks the
// rebuilt solid on its own, without the full assembly.
func requireConnectorPose(t *testing.T, p spinningwheel.Params) (volume, bound float64) {
	t.Helper()
	doc := spinningwheel.NewDocument()
	connector, err := spinningwheel.BuildConnector(t.Context(), doc, p)
	require.NoError(t, err)
	require.Equal(t, 1, len(doc.Bodies()), "only the one-piece connector may remain live")
	require.NoError(t, heldcheck.Run(t.Context(), connector.Body))
	mesh, err := connector.Body.Tessellate(t.Context(), units.Millimeters(.01), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
	require.True(t, mesh.BoundaryVerified(), "boundary at wheel angle %g", p.WheelAngle)
	require.True(t, mesh.VolumeVerified(), "volume at wheel angle %g", p.WheelAngle)
	require.Equal(t, 1, meshComponents(len(mesh.Vertices()), mesh.Triangles()), "one physical piece")
	require.Equal(t, -2, meshEulerCharacteristic(mesh.Triangles()), "both clamp passages stay open")
	require.Greater(t, len(connector.Sketches), 0)
	for i, section := range connector.Sketches {
		report := section.Verify(t.Context())
		require.True(t, report.Status == sketch.FullyConstrained, "sketch %d status %s", i, report.Status)
		require.Zero(t, report.DOF, "sketch %d", i)
		require.Zero(t, len(report.Redundant), "sketch %d", i)
		require.Zero(t, len(report.Conflicts), "sketch %d", i)
		require.NoError(t, report.Check(), "sketch %d", i)
	}
	v, err := connector.Body.Volume()
	require.NoError(t, err)
	return v.Value.Base(), v.Bound.Base()
}

// connectorVolumeStep bounds the error of connectorVolume's midpoint sums, in mm^3: halving both
// steps moves the result by less than a tenth of it.
const connectorVolumeStep = 1e-3

// connectorVolume is the closed form of the connector's volume at p's pose (connector.go): two
// rods with flat ends, radius 3 and length 16*Scale along the treadle's normal, radius 2.9 and
// length 32*Scale along the rod, which meet at one axis point, less the part both share at the
// bend, less one through hole of radius 2.2 across each rod, its axis square to the rod's.
func connectorVolume(t *testing.T, p spinningwheel.Params) float64 {
	t.Helper()
	const lower, upper, hole = 3.0, 2.9, 2.2
	state, err := spinningwheel.Motion(p)
	require.NoError(t, err)
	n, u := state.PedalFrame.N(), state.RodFrame.U()
	c := n.Dot(u) / (n.Len() * u.Len())
	s := math.Sqrt(1 - c*c)
	// The lower rod ends at the origin and lies along -x; the upper one leaves the origin along
	// (c, s, 0). At (x, y) the shared part is as thick along z as the thinner rod there.
	const h = 0.002
	shared := 0.0
	for x := -upper + h/2; x < 0; x += h {
		for y := -lower + h/2; y < lower; y += h {
			along := x*c + y*s
			if along < 0 {
				continue
			}
			px, py := x-along*c, y-along*s
			if a, b := lower*lower-y*y, upper*upper-px*px-py*py; a > 0 && b > 0 {
				shared += 2 * math.Sqrt(math.Min(a, b))
			}
		}
	}
	shared *= h * h
	// A hole of radius hole across a rod of radius r removes the rod's chord times the hole's
	// chord at each offset from the plane of both axes.
	across := func(r float64) float64 {
		const steps = 200000
		sum, step := 0.0, 2*hole/steps
		for i := range steps {
			d := -hole + (float64(i)+0.5)*step
			sum += 4 * math.Sqrt(hole*hole-d*d) * math.Sqrt(r*r-d*d)
		}
		return sum * step
	}
	return math.Pi*(lower*lower*16+upper*upper*32)*p.Scale - shared - across(lower) - across(upper)
}
