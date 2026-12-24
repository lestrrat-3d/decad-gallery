package heldcheck

// CI: isolated-tests

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestRunRemembersLiveBodies runs a verified body again under a canceled context. Verify would return the context's
// error, so a nil error means Run did not verify the document a second time.
func TestRunRemembersLiveBodies(t *testing.T) {
	body := buildDisc(t)
	require.NoError(t, Run(t.Context(), body))
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	require.NoError(t, Run(canceled, body))
	require.ErrorIs(t, Run(canceled, buildDisc(t)), context.Canceled)
}

// TestRunReleasesDiscardedDocuments verifies a document, drops every reference to it, and requires the garbage collector
// to free the document and its body and Run's memory to lose the body's entry.
func TestRunReleasesDiscardedDocuments(t *testing.T) {
	doc, body := verifyAndDiscard(t)
	requireCollected(t, func() bool {
		_, remembered := checked.Load(body)
		return doc.Value() == nil && body.Value() == nil && !remembered
	})
}
