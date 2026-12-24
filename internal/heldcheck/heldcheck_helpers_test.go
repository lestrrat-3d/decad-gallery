package heldcheck

import (
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// buildDisc builds a disc 10 mm across and 10 mm high in a document of its own.
func buildDisc(t *testing.T) *decad.Body {
	t.Helper()
	f, err := r3.NewFrame(r3.Vec{}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	require.NoError(t, err)
	w := sketch.NewWorld()
	plane, err := w.CreatePlaneFromFrame(f)
	require.NoError(t, err)
	s, err := w.CreateSketch(plane)
	require.NoError(t, err)
	s.AddConstraint(sketch.NewRadius(s.CreateCircle(s.Origin(), 5), 5))
	_, err = s.Solve(t.Context())
	require.NoError(t, err)
	require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), s))
	profiles := s.Profiles()
	require.Len(t, profiles, 1)
	body, err := decad.Extrude(decad.New(), s, profiles[0],
		decad.Distance{D: units.Millimeters(10), Dir: decad.Along}).Do(t.Context())
	require.NoError(t, err)
	return body
}

// verifyAndDiscard verifies a new document and returns weak pointers to it and to its body. No strong reference
// outlives the call.
//
//go:noinline
func verifyAndDiscard(t *testing.T) (weak.Pointer[decad.Document], weak.Pointer[decad.Body]) {
	t.Helper()
	body := buildDisc(t)
	require.NoError(t, Run(t.Context(), body))
	_, remembered := checked.Load(weak.Make(body))
	require.True(t, remembered)
	return weak.Make(body.Document()), weak.Make(body)
}

// requireCollected runs the garbage collector until done reports true. Cleanups run on their own goroutine after a
// collection, so it allows them up to 10 seconds.
func requireCollected(t *testing.T, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !done() {
		require.True(t, time.Now().Before(deadline), "the discarded document is still held")
		runtime.GC()
		time.Sleep(time.Millisecond)
	}
}
