package beartrap

// CI: isolated-tests

import (
	"github.com/lestrrat-3d/decad"
	"testing"
)

func TestSquareRootBase(t *testing.T) {
	BuildBase(t.Context(), decad.New())
}
