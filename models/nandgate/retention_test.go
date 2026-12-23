package nandgate

// CI: isolated-tests

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLeverIsKeyedOnItsPost(t *testing.T) {
	t.Parallel()
	j, err := leverJoint(t.Context())
	require.NoError(t, err)
	j.check(t)
}

func TestBarIsKeyedOnItsPost(t *testing.T) {
	t.Parallel()
	j, err := barJoint(t.Context())
	require.NoError(t, err)
	j.check(t)
}
