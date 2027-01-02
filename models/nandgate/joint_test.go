package nandgate

import (
	"context"
	"errors"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// joint is one keyed pivot as assembled: the post, the part turning on it, and the key.
type joint struct {
	doc             *decad.Document
	post, held, key *decad.Body
}

// move is one part displaced from where it sits, and whether that must run it into the other.
type move struct {
	name    string
	part    *decad.Body
	by      r3.Vec
	against *decad.Body
	blocked bool
}

func leverJoint(ctx context.Context) (joint, error) {
	j := joint{doc: decad.New()}
	var err error
	if j.post, err = pivot().body(ctx, j.doc); err != nil {
		return j, err
	}
	if j.post, err = apply(ctx, j.doc, j.post, keySlots(pivotX, pivotR, leverHi)...); err != nil {
		return j, err
	}
	if j.held, err = Lever(ctx, j.doc); err != nil {
		return j, err
	}
	key, err := Key(ctx, j.doc)
	if err != nil {
		return j, err
	}
	j.key, err = at(ctx, key, r3.Vec{X: pivotX, Z: leverHi + keyAir})
	return j, err
}

func barJoint(ctx context.Context) (joint, error) {
	j := joint{doc: decad.New()}
	carrier, err := Carrier(ctx, j.doc)
	if err != nil {
		return j, err
	}
	if j.post, err = at(ctx, carrier, r3.Vec{Z: gap}); err != nil {
		return j, err
	}
	if j.held, err = Bar(ctx, j.doc); err != nil {
		return j, err
	}
	key, err := Key(ctx, j.doc)
	if err != nil {
		return j, err
	}
	j.key, err = at(ctx, key, r3.Vec{Z: barZ1 + keyAir})
	return j, err
}

// retention lists what a keyed pivot must allow and what it must stop.
func (j joint) retention() []move {
	return []move{
		{"seated key and post", j.key, r3.Vec{}, j.post, false},
		{"seated key and held part", j.key, r3.Vec{}, j.held, false},
		{"seated held part and post", j.held, r3.Vec{}, j.post, false},
		{"key up within its slot", j.key, r3.Vec{Z: 0.19}, j.post, false},
		{"key down within its slot", j.key, r3.Vec{Z: -0.19}, j.post, false},
		{"key sideways within its slot", j.key, r3.Vec{Y: 0.19}, j.post, false},
		{"key back up to the flat", j.key, r3.Vec{X: -0.3}, j.post, false},
		{"held part lifted", j.held, r3.Vec{Z: 0.5}, j.key, true},
		{"key lifted", j.key, r3.Vec{Z: 0.5}, j.post, true},
		{"key pulled out", j.key, r3.Vec{X: -0.6}, j.post, true},
		{"key pushed through", j.key, r3.Vec{X: 1}, j.post, true},
		{"key pulled, held part lifted", j.key, r3.Vec{X: -0.3, Z: -0.6}, j.held, true},
		{"key pushed, held part lifted", j.key, r3.Vec{X: 0.4, Z: -0.6}, j.held, true},
	}
}

// check requires every move to overlap or to stay clear as listed.
func (j joint) check(t *testing.T) {
	t.Helper()
	for _, m := range j.retention() {
		part := m.part
		if m.by != (r3.Vec{}) {
			var err error
			part, err = at(t.Context(), m.part, m.by)
			require.NoError(t, err, m.name)
		}
		volume, err := j.doc.IntersectionVolume(t.Context(), part, m.against)
		var empty *decad.BooleanError
		if errors.As(err, &empty) && empty.Code == decad.BooleanEmpty {
			require.False(t, m.blocked, "%s: nothing stops it", m.name)
			continue
		}
		require.NoError(t, err, m.name)
		require.True(t, m.blocked, "%s: they overlap by %v", m.name, volume.Value)
		require.Positive(t, volume.Value.Base(), m.name)
	}
}
