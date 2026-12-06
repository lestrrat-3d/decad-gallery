package beartrap

// CI: isolated-tests

import (
	"github.com/lestrrat-3d/decad"
	"testing"
)

func TestRoundedJaw(t *testing.T) {
	BuildJaw(t.Context(), decad.New())
}
