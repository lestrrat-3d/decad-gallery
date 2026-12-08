package disclock

import (
	"context"
	"errors"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/m5fastener"
	"github.com/lestrrat-3d/r3"
)

// Build adds the lock in its locked pose, with the key of p inserted at home, to doc. The discs always carry the
// gates of DefaultParams; another p builds a wrong key. Use NewDocument. ctx and doc must be non-nil.
func Build(ctx context.Context, doc *decad.Document, p Params) (*Kit, error) {
	if ctx == nil || doc == nil {
		return nil, errors.New("disc lock needs a context and document")
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	b := &builder{ctx: ctx, doc: doc}
	kit := &Kit{Cuts: p.KeyCuts}
	add := func(container, name string, up r3.Vec, body *decad.Body, err error) (Part, error) {
		if err != nil {
			return Part{}, fmt.Errorf("%s: %w", name, err)
		}
		part, err := b.addBody(container, name, body)
		if err != nil {
			return Part{}, fmt.Errorf("place %s: %w", name, err)
		}
		part.PrintUp = up
		kit.Parts = append(kit.Parts, part)
		return part, nil
	}

	halves, err := b.housing()
	if err != nil {
		return nil, fmt.Errorf("housing: %w", err)
	}
	// Each half prints on its outer face, so every cavity is an open trough; the discs, rings, carrier and rear cap
	// print on their front faces, the key and shackle on their sides, and the sidebar on one side.
	z, up := r3.Vec{Z: 1}, [2]r3.Vec{{Y: 1}, {Y: -1}}
	for i, name := range []string{"Back housing half", "Front housing half"} {
		if kit.Housing[i], err = add("Housing", name, up[i], halves[i], nil); err != nil {
			return nil, err
		}
	}
	carrier, err := b.carrier()
	if kit.Carrier, err = add("Carrier", "Carrier", z, carrier, err); err != nil {
		return nil, err
	}
	for i := range kit.Discs {
		disc, err := b.disc(i, codes[i])
		name := fmt.Sprintf("Disc %d", i+1)
		if kit.Discs[i], err = add("Discs", name, z, disc, err); err != nil {
			return nil, err
		}
	}
	for k := range kit.Separators {
		sep, err := b.separator(k)
		if kit.Separators[k], err = add("Separators", fmt.Sprintf("Separator %d", k+1), z, sep, err); err != nil {
			return nil, err
		}
	}
	rear, err := b.rearCap()
	if kit.RearCap, err = add("Rear cap", "Rear cap", z, rear, err); err != nil {
		return nil, err
	}
	bar, err := b.sidebar()
	if kit.Sidebar, err = add("Sidebar", "Sidebar", r3.Vec{X: 1}, bar, err); err != nil {
		return nil, err
	}
	key, err := b.key(p.KeyCuts)
	if kit.Key, err = add("Key", "Key", r3.Vec{Y: 1}, key, err); err != nil {
		return nil, err
	}
	shackle, err := b.shackle()
	if kit.Shackle, err = add("Shackle", "Shackle", r3.Vec{Y: 1}, shackle, err); err != nil {
		return nil, err
	}
	// The bolts and nuts differ only in place, so the first of each is built and the others are copies moved along
	// the housing's face.
	sites := boltSites()
	bolt, err := m5fastener.PlaceBolt(ctx, doc, sites[0])
	if err != nil {
		return nil, err
	}
	f, err := r3.NewFrame(r3.Vec{X: sites[0].Head.X, Y: -bodyHalfY + 0.2, Z: sites[0].Head.Z}, r3.Vec{Z: 1}, r3.Vec{X: 1})
	if err != nil {
		return nil, err
	}
	nut, err := m5fastener.PlaceNut(ctx, doc, f)
	if err != nil {
		return nil, err
	}
	for i, site := range sites {
		boltBody, nutBody := bolt.Body, nut.Body
		if i > 0 {
			shift, err := r3.Translation(site.Head.Sub(sites[0].Head))
			if err != nil {
				return nil, err
			}
			if boltBody, err = b.moved(bolt.Body, shift); err != nil {
				return nil, fmt.Errorf("bolt %d: %w", i+1, err)
			}
			if nutBody, err = b.moved(nut.Body, shift); err != nil {
				return nil, fmt.Errorf("nut %d: %w", i+1, err)
			}
		}
		if kit.Bolts[i], err = add("Bolts", fmt.Sprintf("Bolt %d", i+1), r3.Vec{}, boltBody, nil); err != nil {
			return nil, err
		}
		if kit.Nuts[i], err = add("Nuts", fmt.Sprintf("Nut %d", i+1), r3.Vec{}, nutBody, nil); err != nil {
			return nil, err
		}
	}
	return kit, nil
}

// BuildKey adds only the key for p, at home, to doc: the part of Build that depends on p. Use NewDocument. ctx and
// doc must be non-nil.
func BuildKey(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, error) {
	if ctx == nil || doc == nil {
		return nil, errors.New("disc lock key needs a context and document")
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	b := &builder{ctx: ctx, doc: doc}
	return b.key(p.KeyCuts)
}

// moved returns a copy of body moved by t.
func (b *builder) moved(body *decad.Body, t r3.Transform) (*decad.Body, error) {
	copied, err := decad.Copy(body).Do(b.ctx)
	if err != nil {
		return nil, err
	}
	return decad.Transform(copied, t).Do(b.ctx)
}
