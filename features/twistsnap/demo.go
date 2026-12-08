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
	// DemoSize is the side of each square demo block.
	DemoSize = 56.0
	// DemoFemaleDepth is the female block's thickness.
	DemoFemaleDepth = 22.0
	// DemoFlangeThickness is the male block's thickness.
	DemoFlangeThickness = 8.0
	// DemoChamfer is the chamfer on the demo blocks' edges.
	DemoChamfer = 0.5
	// SocketBlocksContainerName is the container holding the female block.
	SocketBlocksContainerName = "Socket Blocks"
	// PlugBlocksContainerName is the container holding the male block.
	PlugBlocksContainerName = "Plug Blocks"
)

// Demo is the demo joint: two square blocks shaped by Apply at the world frame.
type Demo struct {
	// Params are the inputs the demo was built with.
	Params Params
	// Frame is the joint frame, DemoFrame.
	Frame r3.Frame
	// Female is the finished female block.
	Female *decad.Body
	// Male is the finished male block.
	Male *decad.Body
	// Joint is the result of Apply.
	Joint *Joint
	// Sketches are the two block sketches followed by the joint's sketches.
	Sketches []*sketch.Sketch
}

// DemoFrame returns the demo's joint frame: the world origin with U = +X and V = +Y.
func DemoFrame() r3.Frame {
	f, _ := r3.NewFrame(r3.Vec{}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	return f
}

// demoBlock extrudes a square centred on the axis from the plane at height z0 by depth.
func demoBlock(ctx context.Context, doc *decad.Document, record *[]*sketch.Sketch, z0, depth float64) (*decad.Body, error) {
	sk, err := newPlaneSketch(record, r3.Vec{Z: z0}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	if err != nil {
		return nil, err
	}
	const h = DemoSize / 2
	c0 := sk.CreatePoint(-h, -h)
	c1 := sk.CreatePoint(h, -h)
	c2 := sk.CreatePoint(h, h)
	c3 := sk.CreatePoint(-h, h)
	l01 := sk.CreateLine(c0, c1)
	l12 := sk.CreateLine(c1, c2)
	sk.CreateLine(c2, c3)
	sk.CreateLine(c3, c0)
	sk.AddConstraint(
		sketch.NewHorizontal(l01),
		sketch.NewVertical(l12),
		sketch.NewMidpointOf(sk.Origin(), c0, c2),
		sketch.NewMidpointOf(sk.Origin(), c1, c3),
		sketch.NewHorizontalDistance(c0, c1, DemoSize),
		sketch.NewVerticalDistance(c1, c2, DemoSize),
	)
	pr, err := finish(ctx, sk)
	if err != nil {
		return nil, err
	}
	body, err := decad.Extrude(doc, sk, pr, decad.Distance{D: units.Millimeters(depth), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("extrude: %w", err)
	}
	return body, nil
}

// BuildDemo builds the two demo blocks, chamfers them and applies the joint at DemoFrame.
func BuildDemo(ctx context.Context, doc *decad.Document, p Params) (*Demo, error) {
	if ctx == nil {
		return nil, errors.New("twistsnap: nil context")
	}
	if doc == nil {
		return nil, errors.New("twistsnap: nil document")
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	var record []*sketch.Sketch
	female, err := demoBlock(ctx, doc, &record, -DemoFemaleDepth, DemoFemaleDepth)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: female block: %w", err)
	}
	female, err = decad.Chamfer(female, decad.Edges().Exactly(12), units.Millimeters(DemoChamfer)).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: female block chamfer: %w", err)
	}
	male, err := demoBlock(ctx, doc, &record, 0, DemoFlangeThickness)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: male block: %w", err)
	}
	edges := decad.Edges(decad.ParallelTo(r3.Vec{X: 1})).Or(decad.ParallelTo(r3.Vec{Y: 1})).Exactly(8)
	male, err = decad.Chamfer(male, edges, units.Millimeters(DemoChamfer)).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: male block chamfer: %w", err)
	}
	sockets, err := doc.Root().ChildNamed(SocketBlocksContainerName)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: socket container: %w", err)
	}
	plugs, err := doc.Root().ChildNamed(PlugBlocksContainerName)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: plug container: %w", err)
	}
	if err := sockets.AddBody(female); err != nil {
		return nil, fmt.Errorf("twistsnap: place female block: %w", err)
	}
	if err := plugs.AddBody(male); err != nil {
		return nil, fmt.Errorf("twistsnap: place male block: %w", err)
	}
	f := DemoFrame()
	joint, err := Apply(ctx, doc, p, f, female, male)
	if err != nil {
		return nil, err
	}
	if err := doc.VerifyContainers().Err(); err != nil {
		return nil, fmt.Errorf("twistsnap: containers: %w", err)
	}
	return &Demo{
		Params:   p,
		Frame:    f,
		Female:   joint.Female,
		Male:     joint.Male,
		Joint:    joint,
		Sketches: append(record, joint.Sketches...),
	}, nil
}
