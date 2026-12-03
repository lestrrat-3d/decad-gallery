package yosemune_test

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func bearingHost(t *testing.T) (*decad.Document, *decad.Body) {
	t.Helper()
	doc := decad.New()
	frame, err := r3.NewFrame(r3.Vec{}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	require.NoError(t, err)
	body, _, err := yosemune.RectangularPrism(t.Context(), doc, frame, -180, -180, 360, 360, 160)
	require.NoError(t, err)
	return doc, body
}

func requireVerifiedCutter(t *testing.T, body *decad.Body, sk *sketch.Sketch) {
	t.Helper()
	require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), sk))
	require.True(t, body.IsSolid())
	_, err := body.Tessellate(t.Context(), units.Millimeters(.05), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
}

func requireBearingFace(t *testing.T, body *decad.Body, normal, point r3.Vec) {
	t.Helper()
	for _, face := range body.Faces() {
		plane, ok := face.Surface().(decad.Plane)
		if !ok {
			continue
		}
		origin := plane.Frame.Origin()
		n, err := face.NormalAt(origin)
		require.NoError(t, err)
		if n.Value.Sub(normal).Len() < 1e-7 {
			require.InDelta(t, 0, origin.Sub(point).Dot(normal), 1e-7)
			return
		}
	}
	t.Fatalf("missing cut plane through %v with normal %v", point, normal)
}
