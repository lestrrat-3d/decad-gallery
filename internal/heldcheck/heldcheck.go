// Package heldcheck runs the body checks Decad holds back until Document.Verify. Until they run, section, point and
// contact readers and mesh verification state no proof about a body and refuse it.
package heldcheck

import (
	"context"
	"runtime"
	"sync"
	"weak"

	"github.com/lestrrat-3d/decad"
)

// checked holds a weak pointer to each body already verified. A body's geometry never changes, so one Verify answers it
// for good. A weak pointer keeps neither the body nor its document alive, and forget drops the entry once the body is
// collected.
var checked sync.Map

func forget(p weak.Pointer[decad.Body]) { checked.Delete(p) }

// Run verifies the document of every body not verified before. Each must be a live body of its document. It leaves
// every pair out of the interference pass, so it says nothing about how bodies sit against each other.
func Run(ctx context.Context, bodies ...*decad.Body) error {
	for _, b := range bodies {
		if _, ok := checked.Load(weak.Make(b)); ok {
			continue
		}
		doc := b.Document()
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
		for _, a := range all {
			p := weak.Make(a)
			if _, ok := checked.LoadOrStore(p, struct{}{}); !ok {
				runtime.AddCleanup(a, forget, p)
			}
		}
	}
	return nil
}
