package beartrap

// CI: isolated-tests

import (
	"github.com/lestrrat-3d/decad"
	"testing"
)

func TestCup(t *testing.T) {
	BuildCup(t.Context(), decad.New())
}
