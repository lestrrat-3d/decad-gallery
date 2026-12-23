package heldcheck

// CI: isolated-tests

import (
	"testing"
)

// TestRunReleasesDiscardedDocuments verifies a document, drops every reference to it, and requires the garbage collector
// to free the document and its body.
func TestRunReleasesDiscardedDocuments(t *testing.T) {
	doc, body := verifyAndDiscard(t)
	requireCollected(t, func() bool {
		return doc.Value() == nil && body.Value() == nil
	})
}
