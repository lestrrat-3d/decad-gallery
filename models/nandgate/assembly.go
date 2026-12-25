package nandgate

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// Container names, one per kind of body.
const (
	BaseContainerName     = "Bases"
	InputsContainerName   = "Input Sliders"
	BarsContainerName     = "Bars"
	CarriersContainerName = "Carriers"
	LeversContainerName   = "Levers"
	OutputsContainerName  = "Output Sliders"
	LinkContainerName     = "Link"
	KeysContainerName     = "Keys"
	FootPinsContainerName = "Foot Pins"
)

// Part is one body of the assembled pair.
type Part struct {
	Name, Container string
	Body            *decad.Body
}

// Assemble builds two joined modules, placed as pose says, with every body filed in its container.
func Assemble(ctx context.Context, doc *decad.Document, pose Pair) ([]Part, error) {
	return assemble(ctx, doc, Placements(pose))
}

// AssembleModule builds one module on its own.
func AssembleModule(ctx context.Context, doc *decad.Document, g Gate) ([]Part, error) {
	return assemble(ctx, doc, module(g, 0))
}

func assemble(ctx context.Context, doc *decad.Document, places []Placement) ([]Part, error) {
	var out []Part
	var err error
	for _, p := range places {
		build := sources[p.Source]
		body, err := build(ctx, doc)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.Name, err)
		}
		placed, err := decad.Transform(body, p.At).Do(ctx)
		if err != nil {
			return nil, fmt.Errorf("%s placement: %w", p.Name, err)
		}
		out = append(out, Part{p.Name, p.Container, placed})
	}
	containers := map[string]*decad.Container{}
	for _, p := range out {
		c, ok := containers[p.Container]
		if !ok {
			if c, err = doc.Root().NewChild(p.Container); err != nil {
				return nil, fmt.Errorf("container %s: %w", p.Container, err)
			}
			containers[p.Container] = c
		}
		if err := c.AddBody(p.Body); err != nil {
			return nil, fmt.Errorf("file %s: %w", p.Name, err)
		}
	}
	return out, nil
}

var sources = map[string]func(context.Context, *decad.Document) (*decad.Body, error){
	"base": Base, "input": InputSlider, "bar": Bar, "carrier": Carrier, "lever": Lever, "shuttle": Shuttle,
	"carriage": OutputCarriage, "link": Link, "key": Key, "foot pin": FootPin,
}

// Placement is one part of the pair: which part it is and where it stands.
type Placement struct {
	Name, Source, Container string
	At                      r3.Transform
}

func shiftBy(x, y, z float64) r3.Transform {
	t, _ := r3.Translation(r3.Vec{X: x, Y: y, Z: z})
	return t
}

// Placements lists every part of two joined modules with its pose.
func Placements(pose Pair) []Placement {
	out := append(module(pose.First, 0), module(pose.Second, 1)...)
	return append(out, Placement{"link", "link", LinkContainerName, shiftBy(outX+pose.Link, outLane, 0)})
}

// module lists the parts of the i'th module of a chain, from 0.
func module(g Gate, i int) []Placement {
	var out []Placement
	at := r3.Vec{X: nextX, Y: nextY}.Scale(float64(i))
	name := func(s string) string { return fmt.Sprintf("%s %d", s, i+1) }
	add := func(part, source, container string, t r3.Transform) {
		t, _ = t.Then(shiftBy(at.X, at.Y, at.Z))
		out = append(out, Placement{name(part), source, container, t})
	}
	add("base", "base", BaseContainerName, r3.Identity())
	add("input A", "input", InputsContainerName, shiftBy(g.A, laneA, gap))
	add("input B", "input", InputsContainerName, shiftBy(g.B, -laneA, gap))

	turn, _ := r3.Rotation(r3.Vec{Z: 1}, units.Radians(g.Bar))
	bar, _ := turn.Then(shiftBy(g.Carrier, 0, 0))
	add("bar", "bar", BarsContainerName, bar)
	add("carrier", "carrier", CarriersContainerName, shiftBy(g.Carrier, 0, gap))

	swing, _ := r3.RotationAround(r3.Vec{X: pivotX, Y: pivotY}, r3.Vec{Z: 1},
		units.Radians(-math.Asin(g.Lever/armIn)))
	add("lever", "lever", LeversContainerName, swing)
	add("shuttle", "shuttle", OutputsContainerName, shiftBy(outX+g.Shuttle, outLane, gap))
	add("carriage", "carriage", OutputsContainerName, shiftBy(outX+g.Carriage, outLane, gap))
	add("lever key", "key", KeysContainerName, shiftBy(pivotX, pivotY, leverHi+keyAir))
	add("bar key", "key", KeysContainerName, shiftBy(g.Carrier, 0, barZ1+keyAir))
	for _, f := range []struct {
		slider string
		x, y   float64
	}{
		{"input A", g.A + inputFootX, laneA}, {"input B", g.B + inputFootX, -laneA},
		{"carrier", g.Carrier + carrierFootX, 0}, {"carriage", outX + g.Carriage + carriageFootX, outLane},
	} {
		add(f.slider+" pin", "foot pin", FootPinsContainerName, shiftBy(f.x, f.y, 0))
	}
	return out
}
