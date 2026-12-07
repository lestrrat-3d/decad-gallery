package twistsnap

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// Demo contains the two demo parts at the nominal locked pose and the frame of the joint.
type Demo struct {
	Joint
	Frame r3.Frame
}

const (
	ReceiversContainerName = "Receivers"
	RotorsContainerName    = "Rotors"
)

// BuildDemo shapes and assembles two chamfered disk blanks at the world origin in doc.
func BuildDemo(ctx context.Context, doc *decad.Document, p Params) (*Demo, error) {
	if ctx == nil || doc == nil {
		return nil, fmt.Errorf("twistsnap demo: a context and document are required")
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	f, err := r3.NewFrame(r3.Vec{}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	if err != nil {
		return nil, err
	}
	b := builder{ctx: ctx, doc: doc, p: p, f: f}
	receiver, err := b.blank("receiver blank", 27, -4)
	if err != nil {
		return nil, err
	}
	rotor, err := b.blank("rotor blank", 14, 11)
	if err != nil {
		return nil, err
	}
	joint, err := Apply(ctx, doc, p, f, receiver, rotor)
	if err != nil {
		return nil, err
	}
	lock, err := r3.RotationAround(f.Origin(), f.N(), units.Degrees(LockAngle))
	if err != nil {
		return nil, err
	}
	joint.Rotor, err = decad.Transform(joint.Rotor, lock).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("twistsnap demo: turn to lock: %w", err)
	}
	joint.Sketches = append(b.sketches, joint.Sketches...)
	for _, part := range []struct {
		name string
		body *decad.Body
	}{{ReceiversContainerName, joint.Receiver}, {RotorsContainerName, joint.Rotor}} {
		container, err := doc.Root().ChildNamed(part.name)
		if err != nil {
			return nil, fmt.Errorf("twistsnap demo: container %s: %w", part.name, err)
		}
		if err := container.AddBody(part.body); err != nil {
			return nil, fmt.Errorf("twistsnap demo: add body to %s: %w", part.name, err)
		}
	}
	return &Demo{Joint: *joint, Frame: f}, nil
}

func (b *builder) blank(name string, r, z float64) (*decad.Body, error) {
	return b.revolve(name, r3.Vec{}, []vertex{
		{0, z, 0}, {r - 0.5, z, 0}, {r, z + 0.5, 0}, {r, z + 3.5, 0}, {r - 0.5, z + 4, 0}, {0, z + 4, 0},
	})
}
