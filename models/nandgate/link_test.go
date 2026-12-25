package nandgate

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// The seated link is clear of both sliders, its hooks stop a lift, and past them it comes away.
func TestLinkSnapsOntoBothSliders(t *testing.T) {
	t.Parallel()
	for _, p := range linkPoses() {
		k, err := assembleLink(t.Context(), p)
		require.NoError(t, err, p.name)
		for _, s := range []struct {
			name string
			push float64 // the link's move, relative to this slider, that meets its tongue face
		}{{"carriage", -0.05}, {"input", 0.05}} {
			slider := k.carriage
			if s.name == "input" {
				slider = k.input
			}
			what := p.name + " " + s.name
			k.requireMove(t, r3.Vec{}, slider, false, what+" seated")
			k.requireMove(t, r3.Vec{Z: 1.0}, slider, true, what+" lifted")
			k.requireMove(t, r3.Vec{Z: 6.0}, slider, false, what+" removed")
			if p.name == "push" {
				k.requireMove(t, r3.Vec{X: s.push}, slider, true, what+" tongue against the wall")
			}
		}
	}
}
