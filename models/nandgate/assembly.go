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
	BaseContainerName     = "Base"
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

// Assemble builds both gates on their base, placed as pose says, with every body filed in its container.
func Assemble(ctx context.Context, doc *decad.Document, pose Pair) ([]Part, error) {
	base, err := PairBase(ctx, doc)
	if err != nil {
		return nil, fmt.Errorf("base: %w", err)
	}
	out := []Part{{"base", BaseContainerName, base}}
	for _, p := range Placements(pose) {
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
	"input": InputSlider, "bar": Bar, "carrier": Carrier, "lever": Lever, "shuttle": Shuttle,
	"carriage": OutputCarriage, "link": Link, "key": Key, "foot pin": FootPin,
}

// Placement is one moving part of the pair: which part it is and where it stands.
type Placement struct {
	Name, Source, Container string
	At                      r3.Transform
}

// Placements lists every moving part of the pair with its pose. The base does not move.
func Placements(pose Pair) []Placement {
	move := func(x, y, z float64) r3.Transform {
		t, _ := r3.Translation(r3.Vec{X: x, Y: y, Z: z})
		return t
	}
	var out []Placement
	for i, g := range []Gate{pose.First, pose.Second} {
		var at r3.Vec
		if i == 1 {
			at = r3.Vec{X: nextX, Y: nextY}
		}
		name := func(s string) string { return fmt.Sprintf("%s %d", s, i+1) }
		add := func(part, source, container string, t r3.Transform) {
			t, _ = t.Then(move(at.X, at.Y, at.Z))
			out = append(out, Placement{name(part), source, container, t})
		}
		add("input A", "input", InputsContainerName, move(g.A, laneA, gap))
		add("input B", "input", InputsContainerName, move(g.B, -laneA, gap))

		turn, _ := r3.Rotation(r3.Vec{Z: 1}, units.Radians(g.Bar))
		bar, _ := turn.Then(move(g.Carrier, 0, 0))
		add("bar", "bar", BarsContainerName, bar)
		add("carrier", "carrier", CarriersContainerName, move(g.Carrier, 0, gap))

		swing, _ := r3.RotationAround(r3.Vec{X: pivotX, Y: pivotY}, r3.Vec{Z: 1},
			units.Radians(-math.Asin(g.Lever/armIn)))
		add("lever", "lever", LeversContainerName, swing)
		add("shuttle", "shuttle", OutputsContainerName, move(outX+g.Shuttle, outLane, gap))
		add("carriage", "carriage", OutputsContainerName, move(outX+g.Carriage, outLane, gap))
		add("lever key", "key", KeysContainerName, move(pivotX, pivotY, leverHi+keyAir))
		add("bar key", "key", KeysContainerName, move(g.Carrier, 0, barZ1+keyAir))
		for _, f := range []struct {
			slider string
			x, y   float64
		}{
			{"input A", g.A + inputFootX, laneA}, {"input B", g.B + inputFootX, -laneA},
			{"carrier", g.Carrier + carrierFootX, 0}, {"carriage", outX + g.Carriage + carriageFootX, outLane},
		} {
			add(f.slider+" pin", "foot pin", FootPinsContainerName, move(f.x, f.y, 0))
		}
	}
	out = append(out, Placement{"link", "link", LinkContainerName, move(outX+pose.Link, outLane, 0)})
	return out
}
