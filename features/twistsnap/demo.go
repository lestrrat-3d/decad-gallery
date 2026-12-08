package twistsnap

import (
	"context"
	"errors"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// Demo sizes and container names.
const (
	// DemoSize is the side of both square blocks.
	DemoSize = 56.0
	// DemoFemaleDepth is the female block's depth below the joint plane.
	DemoFemaleDepth = 22.0
	// DemoFlangeThickness is the male block's thickness above the joint plane.
	DemoFlangeThickness = 8.0
	// DemoChamfer is the chamfer on the blocks' large edges.
	DemoChamfer = 0.5
	// SocketBlocksContainerName names the container of the female block.
	SocketBlocksContainerName = "Socket Blocks"
	// PlugBlocksContainerName names the container of the male block.
	PlugBlocksContainerName = "Plug Blocks"
)

// Demo is a built demonstration joint.
type Demo struct {
	// Params are the joint inputs used.
	Params Params
	// Frame is the joint frame.
	Frame r3.Frame
	// Female is the finished female block.
	Female *decad.Body
	// Male is the finished male block.
	Male *decad.Body
	// Joint is the Apply result.
	Joint *Joint
	// Sketches are the two block sketches, then the joint's.
	Sketches []*sketch.Sketch
}

// DemoFrame returns the world frame: origin, U = +X, V = +Y.
func DemoFrame() r3.Frame {
	f, err := r3.NewFrame(r3.NewVec(0, 0, 0), r3.NewVec(1, 0, 0), r3.NewVec(0, 1, 0))
	if err != nil {
		panic("twistsnap: world frame: " + err.Error()) //nolint:forbidigo // constant inputs cannot fail
	}
	return f
}

// BuildDemo builds two 56 mm square blocks and joins them with Apply at the world frame.
func BuildDemo(ctx context.Context, doc *decad.Document, p Params) (*Demo, error) {
	if ctx == nil {
		return nil, errors.New("twistsnap: nil context")
	}
	if doc == nil {
		return nil, errors.New("twistsnap: nil document")
	}
	f := DemoFrame()
	b := &builder{ctx: ctx, doc: doc, f: f, p: p}
	female, err := b.block(-DemoFemaleDepth, DemoFemaleDepth)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: demo female block: %w", err)
	}
	female, err = decad.Chamfer(female, decad.Edges().Exactly(12), units.Millimeters(DemoChamfer)).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: demo female chamfer: %w", err)
	}
	male, err := b.block(0, DemoFlangeThickness)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: demo male block: %w", err)
	}
	male, err = decad.Chamfer(male,
		decad.Edges(decad.ParallelTo(r3.NewVec(1, 0, 0))).Or(decad.ParallelTo(r3.NewVec(0, 1, 0))).Exactly(8),
		units.Millimeters(DemoChamfer)).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: demo male chamfer: %w", err)
	}
	socket, err := doc.Root().ChildNamed(SocketBlocksContainerName)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: demo container: %w", err)
	}
	plug, err := doc.Root().ChildNamed(PlugBlocksContainerName)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: demo container: %w", err)
	}
	if err := socket.AddBody(female); err != nil {
		return nil, fmt.Errorf("twistsnap: demo container: %w", err)
	}
	if err := plug.AddBody(male); err != nil {
		return nil, fmt.Errorf("twistsnap: demo container: %w", err)
	}
	joint, err := Apply(ctx, doc, p, f, female, male)
	if err != nil {
		return nil, err
	}
	if err := doc.VerifyContainers().Err(); err != nil {
		return nil, fmt.Errorf("twistsnap: demo containers: %w", err)
	}
	return &Demo{
		Params:   p,
		Frame:    f,
		Female:   joint.Female,
		Male:     joint.Male,
		Joint:    joint,
		Sketches: append(append([]*sketch.Sketch{}, b.sketches...), joint.Sketches...),
	}, nil
}

// block builds a DemoSize square prism from N = bottom, extruded by length.
func (b *builder) block(bottom, length float64) (*decad.Body, error) {
	sk, err := b.planeSketch(b.atN(bottom), b.f.U(), b.f.V())
	if err != nil {
		return nil, err
	}
	h := DemoSize / 2
	o := sk.Origin()
	c0 := sk.CreatePoint(-h, -h)
	c1 := sk.CreatePoint(h, -h)
	c2 := sk.CreatePoint(h, h)
	c3 := sk.CreatePoint(-h, h)
	l := polyLines(sk, c0, c1, c2, c3)
	sk.AddConstraint(
		sketch.NewHorizontal(l[0]),
		sketch.NewVertical(l[1]),
		sketch.NewMidpointOf(o, c0, c2),
		sketch.NewMidpointOf(o, c1, c3),
		sketch.NewHorizontalDistance(c0, c1, DemoSize),
		sketch.NewVerticalDistance(c1, c2, DemoSize),
	)
	pr, err := b.finish(sk)
	if err != nil {
		return nil, err
	}
	return b.extrude(sk, pr, length)
}
