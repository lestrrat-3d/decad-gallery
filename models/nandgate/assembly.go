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
	LinkContainerName     = "Links"
	KeysContainerName     = "Keys"
	FootPinsContainerName = "Foot Pins"
	PegsContainerName     = "Band Pegs"

	LatchBasesContainerName   = "Latch Bases"
	LatchSlidersContainerName = "Latch Sliders"
	CranksContainerName       = "Cranks"
	FingersContainerName      = "Fingers"
	ButtonsContainerName      = "Buttons"
)

// Part is one body of an assembly.
type Part struct {
	Name, Container string
	Body            *decad.Body
}

// Assemble builds three joined modules, placed as pose says, with every body filed in its container.
func Assemble(ctx context.Context, doc *decad.Document, pose Tree) ([]Part, error) {
	return assemble(ctx, doc, Placements(pose))
}

// AssembleLatched builds three joined modules with a latch on each of the four inputs people press.
func AssembleLatched(ctx context.Context, doc *decad.Document, pose Latched) ([]Part, error) {
	return assemble(ctx, doc, LatchedPlacements(pose))
}

// Lane is the input a module's output is in line with. The same parts serve both.
type Lane float64

const (
	WithA Lane = 1
	WithB Lane = -1
)

// AssembleModule builds one module on its own, with its output on the given lane.
func AssembleModule(ctx context.Context, doc *decad.Document, g Gate, out Lane) ([]Part, error) {
	return assemble(ctx, doc, module(g, 1, r3.Vec{}, out))
}

func assemble(ctx context.Context, doc *decad.Document, places []Placement) ([]Part, error) {
	// Each kind is built once. Every placement but its last takes a copy, and the last takes the body itself.
	left, built := map[string]int{}, map[string]*decad.Body{}
	for _, p := range places {
		left[p.Source]++
	}
	var out []Part
	for _, p := range places {
		body, ok := built[p.Source]
		var err error
		if !ok {
			if body, err = BuildPart(ctx, doc, p.Source); err != nil {
				return nil, fmt.Errorf("%s: %w", p.Name, err)
			}
			built[p.Source] = body
		}
		left[p.Source]--
		if left[p.Source] > 0 {
			body, err = decad.Copy(body).Place(decad.CopyTransform{Transform: p.At}).Do(ctx)
		} else {
			body, err = decad.Transform(body, p.At).Do(ctx)
		}
		if err != nil {
			return nil, fmt.Errorf("%s placement: %w", p.Name, err)
		}
		out = append(out, Part{p.Name, p.Container, body})
	}
	containers := map[string]*decad.Container{}
	for _, p := range out {
		c, ok := containers[p.Container]
		if !ok {
			var err error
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
	"peg":        Peg,
	"latch base": LatchBase, "latch slider": LatchSlider, "crank": Crank, "finger": Finger, "button": Button,
}

// BuildPart builds the part a Placement names as its Source, in the part's own frame.
func BuildPart(ctx context.Context, doc *decad.Document, source string) (*decad.Body, error) {
	build, ok := sources[source]
	if !ok {
		return nil, fmt.Errorf("no part %q", source)
	}
	return build(ctx, doc)
}

// ModulePlacements lists the parts of one module with its output on the given lane.
func ModulePlacements(g Gate, out Lane) []Placement { return module(g, 1, r3.Vec{}, out) }

// LatchPlacements lists the parts of one latch where it joins input A of the module at the origin.
func LatchPlacements(l Latch) []Placement { return latchParts(l, 1, r3.Vec{}, laneA) }

// LatchLink places the snap link between that latch and that input, both let out.
func LatchLink() Placement {
	return Placement{"latch link 1", "link", LinkContainerName, shiftBy(-linkSpan, laneA, 0)}
}

// Placement is one part of an assembly: which part it is and where it stands.
type Placement struct {
	Name, Source, Container string
	At                      r3.Transform
}

func shiftBy(x, y, z float64) r3.Transform {
	t, _ := r3.Translation(r3.Vec{X: x, Y: y, Z: z})
	return t
}

// Placements lists every part of three joined modules with its pose. The third gate stands at the origin.
func Placements(pose Tree) []Placement {
	out := module(pose.First, 1, r3.Vec{X: -nextX, Y: 2 * laneA}, WithB)
	out = append(out, module(pose.Second, 2, r3.Vec{X: -nextX, Y: -2 * laneA}, WithA)...)
	out = append(out, module(pose.Third, 3, r3.Vec{}, WithA)...)
	return append(out, Placement{"link A", "link", LinkContainerName, shiftBy(pose.LinkA-linkSpan, laneA, 0)},
		Placement{"link B", "link", LinkContainerName, shiftBy(pose.LinkB-linkSpan, -laneA, 0)})
}

// LatchedPlacements lists every part of three joined modules with a latch on each of the four inputs people press.
func LatchedPlacements(pose Latched) []Placement {
	out := Placements(pose.Tree)
	for i, l := range pose.Latches {
		at, lane := r3.Vec{X: -nextX, Y: 2 * laneA}, laneA
		if i >= 2 {
			at.Y = -at.Y
		}
		if i%2 == 1 {
			lane = -lane
		}
		out = append(out, latchParts(l, i+1, at, lane)...)
		out = append(out, Placement{fmt.Sprintf("latch link %d", i+1), "link", LinkContainerName,
			shiftBy(at.X+pose.Links[i]-linkSpan, at.Y+lane, 0)})
	}
	return out
}

// module lists the parts of the module numbered n, standing at the given place with its output on the given lane.
func module(g Gate, n int, at r3.Vec, out Lane) []Placement {
	var parts []Placement
	add := func(part, source, container string, t r3.Transform) {
		t, _ = t.Then(shiftBy(at.X, at.Y, at.Z))
		parts = append(parts, Placement{fmt.Sprintf("%s %d", part, n), source, container, t})
	}
	lane := float64(out) * laneA
	add("base", "base", BaseContainerName, r3.Identity())
	add("input A", "input", InputsContainerName, shiftBy(g.A, laneA, gap))
	add("input B", "input", InputsContainerName, shiftBy(g.B, -laneA, gap))

	turn, _ := r3.Rotation(r3.Vec{Z: 1}, units.Radians(g.Bar))
	bar, _ := turn.Then(shiftBy(g.Carrier, 0, 0))
	add("bar", "bar", BarsContainerName, bar)
	add("carrier", "carrier", CarriersContainerName, shiftBy(g.Carrier, 0, gap))

	// The lever and the shuttle are drawn for input B's lane. For A's the lever goes on its post half a turn round, and
	// the shuttle is turned over.
	swing := -math.Asin(g.Lever / armIn)
	over := r3.Identity()
	if out == WithA {
		swing = math.Pi - swing
		over, _ = r3.Rotation(r3.Vec{X: 1}, units.Degrees(180))
		over, _ = over.Then(shiftBy(0, 0, shuttleH))
	}
	lever, _ := r3.RotationAround(r3.Vec{X: pivotX}, r3.Vec{Z: 1}, units.Radians(swing))
	add("lever", "lever", LeversContainerName, lever)
	shuttle, _ := over.Then(shiftBy(outX+g.Shuttle, lane, gap))
	add("shuttle", "shuttle", OutputsContainerName, shuttle)
	add("carriage", "carriage", OutputsContainerName, shiftBy(outX+g.Carriage, lane, gap))
	add("bias peg", "peg", PegsContainerName, shiftBy(outX+g.Shuttle+biasPegX, lane+float64(out)*biasPegY, gap))
	add("output peg", "peg", PegsContainerName, shiftBy(outX+g.Shuttle+outPegX, lane, gap))
	add("lever key", "key", KeysContainerName, shiftBy(pivotX, 0, leverHi+keyAir))
	add("bar key", "key", KeysContainerName, shiftBy(g.Carrier, 0, barZ1+keyAir))
	for _, f := range []struct {
		slider string
		x, y   float64
	}{
		{"input A", g.A + inputFootX, laneA}, {"input B", g.B + inputFootX, -laneA},
		{"carrier", g.Carrier + carrierFootX, 0}, {"carriage", outX + g.Carriage + carriageFootX, lane},
		{"shuttle", outX + g.Shuttle + shuttleFootX, lane},
	} {
		add(f.slider+" pin", "foot pin", FootPinsContainerName, shiftBy(f.x, f.y, 0))
	}
	return parts
}
