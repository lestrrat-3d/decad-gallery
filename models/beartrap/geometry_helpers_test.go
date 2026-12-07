package beartrap

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func requireBodyBounds(t *testing.T, body *decad.Body, min, max r3.Vec) {
	t.Helper()
	require.NotNil(t, body)
	require.True(t, body.IsSolid())
	b, err := body.Bounds()
	require.NoError(t, err)
	tol := b.Bound.Base() + 1e-6
	for _, v := range []struct{ got, want float64 }{
		{b.Min.X, min.X}, {b.Min.Y, min.Y}, {b.Min.Z, min.Z},
		{b.Max.X, max.X}, {b.Max.Y, max.Y}, {b.Max.Z, max.Z},
	} {
		require.InDelta(t, v.want, v.got, tol)
	}
}

func requireBoreFaces(t *testing.T, body *decad.Body, radius float64, axis r3.Vec, count int) {
	t.Helper()
	got := 0
	for _, face := range body.Faces() {
		c, ok := face.Surface().(decad.Cylinder)
		if ok && math.Abs(c.Radius.Base()-radius) < 1e-6 && math.Abs(c.Axis.Dot(axis)) > 1-1e-9 {
			got++
		}
	}
	require.Equal(t, count, got, "bore face count")
}
