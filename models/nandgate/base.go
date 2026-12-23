// Package nandgate builds the base of a mechanical NAND gate, alone or as the joined base of two gates.
package nandgate

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

const (
	gap     = 0.35
	laneA   = 24.0  // input A's lane
	outLane = -46.0 // the output lug's lane

	pivotX  = 42.4 // the lever pivot
	pivotY  = -10.0
	spigotR = 3.2 // the lever turns on this printed post
	stubR   = 2.2 // the post's top, pressed into the cap's socket
	stubH   = 2.5
	leverZ  = 10.2
	leverT  = 3.0
	floorZ  = 8.4  // groove floor
	ringZ   = 10.0 // thrust ring and rail top
	ringIn  = 4.35
	ringOut = 5.17
	topRoot = 0.6                   // spigot root
	outRoot = 0.5                   // shoulder root on the wall top
	lipR    = 0.5                   // groove outer corner
	topZ    = leverZ + leverT + gap // the post's shoulder, the cap's underside
	sunk    = 1.0                   // how far the pivot and rail reach into the wall
	railIn  = 23.5
	railOut = 25.5
	railR   = 1.0
	sweep   = 19.3                       // degrees
	slotX   = -14.7                      // shuttle slot centre from the carriage lug's zero
	outX    = pivotX + gap - slotX - 9.4 // carriage lug x at travel 0
	plateT  = 3.0
	wallTop = 5.7
	stroke  = 9.4        // output travel, between the carriage's two stops
	postX   = outX + 7.4 // the carriage's stop post, in the groove under the carriage
)

// The second gate stands where its input A takes the first gate's output: these offsets from the first gate.
const (
	nextX = outX + 70
	nextY = outLane - laneA
)

// The plate's extent in one gate's own frame. The second gate's plate runs on to plateX2, under its band post.
const (
	plateX0, plateX1 = -10.0, 72.0
	plateX2          = bandX2 + 6
	plateY0, plateY1 = -60.0, 35.0
)

// maker builds one tool body in the first gate's place.
type maker struct {
	name string
	make func(context.Context, *decad.Document) (*decad.Body, error)
}

// boolean joins a tool to the body or cuts it away.
type boolean func(ctx context.Context, body, tool *decad.Body) (*decad.Body, error)

func union(ctx context.Context, body, tool *decad.Body) (*decad.Body, error) {
	return decad.Union(body, tool).Do(ctx)
}

func cut(ctx context.Context, body, tool *decad.Body) (*decad.Body, error) {
	return decad.Cut(body, tool).Do(ctx)
}

// apply builds each tool in turn and applies it to the body in the first gate's place, then as a copy at each of the
// other gates' offsets. The copies are made first, since applying a tool retires it.
func apply(ctx context.Context, doc *decad.Document, body *decad.Body, op boolean, others []r3.Vec,
	makers []maker) (*decad.Body, error) {
	for _, m := range makers {
		tool, err := m.make(ctx, doc)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", m.name, err)
		}
		tools := []*decad.Body{tool}
		for _, by := range others {
			move, err := r3.Translation(by)
			if err != nil {
				return nil, fmt.Errorf("%s offset: %w", m.name, err)
			}
			twin, err := decad.Copy(tool).Place(decad.CopyTransform{Transform: move}).Do(ctx)
			if err != nil {
				return nil, fmt.Errorf("%s copy: %w", m.name, err)
			}
			tools = append(tools, twin)
		}
		for i, t := range tools {
			if body, err = op(ctx, body, t); err != nil {
				return nil, fmt.Errorf("%s of gate %d: %w", m.name, i+1, err)
			}
		}
	}
	return body, nil
}

// Each base has one bias band post, on its band wall. The first gate of a pair drives the second, so its band is the
// longer one. The foot circle stays 0.0047 inside the wall's face.
const (
	p4Y            = -38.14
	bandX1, bandX2 = 106.0, 81.0
)

func bandPost(x float64) post { return post{"P4", x, p4Y, wallTop, 0} }

// GateBase builds one NAND gate's base: the plate and everything that stands on it.
func GateBase(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	return assemble(ctx, doc, box(plateX0, plateY0, plateX2, plateY1), []float64{bandX2})
}

// PairBase builds the bases of two gates as one part. The plate is one extrusion that covers both gates and the bridge
// between them, so the gates cannot shift against each other.
func PairBase(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
	outline := []vertex{
		{plateX0, plateY0, 0}, {plateX0 + nextX, plateY0, 0}, {plateX0 + nextX, plateY0 + nextY, 0},
		{plateX2 + nextX, plateY0 + nextY, 0}, {plateX2 + nextX, plateY1 + nextY, 0}, {plateX1, plateY1 + nextY, 0},
		{plateX1, plateY1, 0}, {plateX0, plateY1, 0},
	}
	return assemble(ctx, doc, outline, []float64{bandX1, bandX2}, r3.Vec{X: nextX, Y: nextY})
}

// assemble extrudes the plate and adds each gate's features: the guide walls, the carriage's stop post, the grooved
// pivot post and the arc rail under the lever, then each gate's band wall and band post. posts gives each gate's band
// post position in that gate's own frame.
func assemble(ctx context.Context, doc *decad.Document, outline []vertex, posts []float64,
	others ...r3.Vec) (*decad.Body, error) {
	body, err := prism(ctx, doc, -plateT, 0, outline)
	if err != nil {
		return nil, fmt.Errorf("plate: %w", err)
	}
	if body, err = apply(ctx, doc, body, union, others, raised()); err != nil {
		return nil, err
	}
	offsets := append([]r3.Vec{{}}, others...)
	for i, x := range posts {
		wall, post := bandWall(x), bandPost(x)
		for _, m := range []maker{wall, {post.name, post.body}} {
			tool, err := m.make(ctx, doc)
			if err != nil {
				return nil, fmt.Errorf("%s of gate %d: %w", m.name, i+1, err)
			}
			if offsets[i] != (r3.Vec{}) {
				move, err := r3.Translation(offsets[i])
				if err != nil {
					return nil, fmt.Errorf("%s offset: %w", m.name, err)
				}
				if tool, err = decad.Copy(tool).Place(decad.CopyTransform{Transform: move}).Do(ctx); err != nil {
					return nil, fmt.Errorf("%s copy: %w", m.name, err)
				}
			}
			if body, err = union(ctx, body, tool); err != nil {
				return nil, fmt.Errorf("%s of gate %d: %w", m.name, i+1, err)
			}
		}
	}
	return body, nil
}

// bandWall is the guide wall below the output lane. It runs on to 4 past the band post at x. Beyond the plate's first
// gate it narrows to the post's width, which keeps it on the plate there.
func bandWall(x float64) maker {
	const (
		x0       = plateX0
		in0, in1 = -4.5, 13.2
		r0, r1   = 20.0, outX + 4 + stroke + gap
		ledgeY   = -35.5
	)
	end := x + 4
	o := []vertex{{x0, -40.64, 0}, {r0, -40.64, 0}, {r0, -37.64, 0}, {r1, -37.64, 0}, {r1, -40.64, 1}, {end, -40.64, 0},
		{end, ledgeY, 0}, {plateX1, ledgeY, 0}, {plateX1, -29.35, 0}, {in1, -29.35, 1}, {in1, -32.36, 0},
		{in0, -32.36, 0}, {in0, -29.35, 1}, {x0, -29.35, 0}}
	return maker{"band wall", func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
		return prism(ctx, doc, -1, wallTop, o)
	}}
}

// raised lists the features that stand on the plate.
func raised() []maker {
	const (
		x0, x1   = plateX0, plateX1
		in0, in1 = -4.5, 13.2                    // input lug recess
		r0, r1   = 20.0, outX + 4 + stroke + gap // the recess ends clear of the lug: the post alone stops it
	)
	var out []maker
	for i, o := range [][]vertex{
		{{x0, 29.35, 0}, {in0, 29.35, 1}, {in0, 32.36, 0}, {in1, 32.36, 0}, {in1, 29.35, 1}, {x1, 29.35, 0},
			{x1, 35, 0}, {x0, 35, 0}},
		{{x0, 4.36, 0}, {x1, 4.36, 0}, {x1, 18.65, 0}, {in1, 18.65, 1}, {in1, 15.65, 0}, {in0, 15.65, 0},
			{in0, 18.65, 1}, {x0, 18.65, 0}},
		{{x0, -18.65, 0}, {in0, -18.65, 1}, {in0, -15.65, 0}, {in1, -15.65, 0}, {in1, -18.65, 1}, {x1, -18.65, 0},
			{x1, -4.36, 0}, {x0, -4.36, 0}},
		{{x0, -60, 0}, {x1, -60, 0}, {x1, -51.37, 0}, {r1 + 0.02, -51.37, 1}, {r1 + 0.02, -54.87, 0}, {r0, -54.87, 0},
			{r0, -51.37, 0}, {x0, -51.37, 0}},
	} {
		out = append(out, maker{fmt.Sprintf("wall %d", i+1),
			func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
				return prism(ctx, doc, -1, wallTop, o)
			}})
	}
	return append(out,
		maker{"stop post", func(ctx context.Context, doc *decad.Document) (*decad.Body, error) {
			return prism(ctx, doc, -1, 2, rounded(postX-1, outLane-1.5, postX+1, outLane+1.5))
		}},
		maker{"pivot", pivot}, maker{"rail", rail})
}
