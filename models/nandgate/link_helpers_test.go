package nandgate

import (
	"context"
	"errors"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// linkPose is the carriage's travel c, the link's l and the input's a, with the driving faces 0.0001 apart.
type linkPose struct {
	name    string
	c, l, a float64
}

func linkPoses() []linkPose {
	return []linkPose{
		{"rest", 0, 0.1999, 0.3998},
		{"push", 2.0, 1.8001, 1.6002},
		{"pull", 0.5, 0.6999, 0.8998},
		{"top", 9.4, 9.2001, 9.0002},
	}
}

// linked is the link and the two sliders it joins, placed as assembled.
type linked struct {
	doc                   *decad.Document
	link, carriage, input *decad.Body
}

func assembleLink(ctx context.Context, p linkPose) (linked, error) {
	k := linked{doc: decad.New()}
	link, err := Link(ctx, k.doc)
	if err != nil {
		return k, err
	}
	carriage, err := OutputCarriage(ctx, k.doc)
	if err != nil {
		return k, err
	}
	input, err := InputSlider(ctx, k.doc)
	if err != nil {
		return k, err
	}
	if k.link, err = at(ctx, link, r3.Vec{X: p.l}); err != nil {
		return k, err
	}
	if k.carriage, err = at(ctx, carriage, r3.Vec{X: p.c - carriageHook, Z: gap}); err != nil {
		return k, err
	}
	k.input, err = at(ctx, input, r3.Vec{X: linkSpan - inputHook + p.a, Z: gap})
	return k, err
}

// requireMove moves the link by the given amount and requires it to overlap the slider, or to stay clear.
func (k linked) requireMove(t *testing.T, by r3.Vec, slider *decad.Body, overlaps bool, what string) {
	t.Helper()
	link := k.link
	if by != (r3.Vec{}) {
		var err error
		link, err = at(t.Context(), k.link, by)
		require.NoError(t, err, what)
	}
	volume, err := k.doc.IntersectionVolume(t.Context(), link, slider)
	var empty *decad.BooleanError
	if errors.As(err, &empty) && empty.Code == decad.BooleanEmpty {
		require.False(t, overlaps, "%s: nothing stops it", what)
		return
	}
	require.NoError(t, err, what)
	require.True(t, overlaps, "%s: they overlap by %v", what, volume.Value)
	require.Positive(t, volume.Value.Base(), what)
}
