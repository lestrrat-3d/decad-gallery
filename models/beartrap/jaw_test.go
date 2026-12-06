package beartrap

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

func TestJawWithOneBarrel(t *testing.T) {
	body := BuildJaw(t.Context(), decad.New())
	requireBodyBounds(t, body, r3.Vec{X: -68, Y: -16, Z: -8}, r3.Vec{X: 68, Y: 68, Z: 15})
	requireBoreFaces(t, body, 5, r3.Vec{X: 1}, 2)
}
