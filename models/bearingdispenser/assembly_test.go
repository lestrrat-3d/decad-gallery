package bearingdispenser_test

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/bearingdispenser"
	"github.com/stretchr/testify/require"
)

func TestAssemblyBuilds(t *testing.T) {
	for _, size := range sizes {
		t.Run(size.name, func(t *testing.T) {
			doc, m := build(t, size.bearing)
			require.NoError(t, doc.VerifyContainers().Err())
			require.Len(t, bearingdispenser.Bodies(m), 9)

			report, err := doc.Verify(t.Context())
			require.NoError(t, err)
			for i, body := range report.Bodies {
				require.Equal(t, decad.ValidityValid, body.Validity.Outcome, "body %d: %+v", i, body.Validity.Diagnostics)
			}
			names := map[*decad.Body]string{}
			for _, part := range bearingdispenser.Bodies(m) {
				names[part.Body] = part.Name
			}
			for _, p := range report.Interferences {
				t.Errorf("%s and %s share material", names[p.A], names[p.B])
			}
			for _, d := range report.Diagnostics {
				if d.Pair != nil {
					t.Logf("undecided: %s and %s: %s", names[d.Pair.A], names[d.Pair.B], d.Code)
				}
			}

			d := bearingdispenser.Params{Bearing: size.bearing}.Dimensions()
			body, err := m.Body.Bounds()
			require.NoError(t, err)
			require.InDelta(t, -d.Outer, body.Min.X, 1e-6)
			require.InDelta(t, bearingdispenser.Pitch+d.Outer, body.Max.X, 1e-6)
			require.InDelta(t, 0, body.Min.Z, 1e-6)
			require.InDelta(t, bearingdispenser.BodyTop, body.Max.Z, 1e-6)
			for _, bolt := range m.Bolts {
				box, err := bolt.Body.Bounds()
				require.NoError(t, err)
				require.InDelta(t, -4, box.Min.Z, 1e-6, "the head lies flush with the floor's underside")
			}
			for _, nut := range m.Nuts {
				box, err := nut.Body.Bounds()
				require.NoError(t, err)
				require.Greater(t, box.Min.Z, 6.0)
				require.Less(t, box.Max.Z, 8.0)
			}
		})
	}
}

func TestTestSectionBuilds(t *testing.T) {
	doc := bearingdispenser.NewDocument()
	m, err := bearingdispenser.BuildTestSection(t.Context(), doc, bearingdispenser.DefaultParams())
	require.NoError(t, err)
	require.NoError(t, doc.VerifyContainers().Err())
	require.Nil(t, m.Adapter)
	box, err := m.Body.Bounds()
	require.NoError(t, err)
	require.InDelta(t, bearingdispenser.SectionTop, box.Max.Z, 1e-6)
}
