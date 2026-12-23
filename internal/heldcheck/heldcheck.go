// Package heldcheck runs the body checks Decad holds back until Document.Verify. Until they run, section, point and
// contact readers and mesh verification state no proof about a body and refuse it.
package heldcheck

import (
	"context"

	"github.com/lestrrat-3d/decad"
)

// Run verifies each body's document, once per document. Each body must be a live body of its document. It leaves
// every pair out of the interference pass, so it says nothing about how bodies sit against each other.
func Run(ctx context.Context, bodies ...*decad.Body) error {
	verified := make(map[*decad.Document]bool)
	for _, b := range bodies {
		doc := b.Document()
		if verified[doc] {
			continue
		}
		all := doc.Bodies()
		var skips []decad.VerifyOption
		for i, a := range all {
			for _, c := range all[i+1:] {
				skips = append(skips, decad.WithSkippedPair(a, c))
			}
		}
		if _, err := doc.Verify(ctx, skips...); err != nil {
			return err
		}
		verified[doc] = true
	}
	return nil
}
