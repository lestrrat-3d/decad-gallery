package mechanicalnand

import (
	"context"
	"errors"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

type Params struct{ A, B bool }

type Model struct {
	Bed, Left, Right, Divider *decad.Body
	A, B, Output              *decad.Body
	CapLeft, CapRight, Anchor *decad.Body
	PadA, PadB, PadOut, Band  *decad.Body
}

type Pair struct {
	First, Second *Model
	Link          *decad.Body
}

func Build(ctx context.Context, doc *decad.Document, p Params) (*Model, error) {
	return buildModule(ctx, doc, p, false)
}

func buildModule(ctx context.Context, doc *decad.Document, p Params, rotated bool) (*Model, error) {
	if ctx == nil {
		return nil, errors.New("mechanicalnand: context must not be nil")
	}
	if doc == nil {
		return nil, errors.New("mechanicalnand: document must not be nil")
	}
	m := &Model{}
	build := func(name string, w, l, h float64, pos r3.Vec, chamfer bool) (*decad.Body, error) {
		return box(ctx, doc, rotated, name, w, l, h, pos, chamfer)
	}
	var err error
	if m.Bed, err = build("bed", 28, 46, 3, r3.Vec{X: -14, Y: 0, Z: -3}, true); err != nil {
		return nil, err
	}

	if m.Left, err = build("left guide", 4, 46, 4, r3.Vec{X: -13, Y: 0, Z: 0.5}, false); err != nil {
		return nil, err
	}
	if m.Right, err = build("right guide", 4, 46, 4, r3.Vec{X: 9, Y: 0, Z: 0.5}, false); err != nil {
		return nil, err
	}
	if m.Divider, err = build("divider", 2, 14, 4, r3.Vec{X: -1, Y: 0, Z: 0.5}, false); err != nil {
		return nil, err
	}
	yA, yB := 22.0, 22.0
	if p.A {
		yA = 16
	}
	if p.B {
		yB = 16
	}
	if m.A, err = build("input A", 7, 32, 4, r3.Vec{X: -8.5, Y: yA - 32, Z: 0.5}, false); err != nil {
		return nil, err
	}
	if m.B, err = build("input B", 7, 32, 4, r3.Vec{X: 1.5, Y: yB - 32, Z: 0.5}, false); err != nil {
		return nil, err
	}
	outY := max(yA, yB)
	if m.Output, err = build("output", 17, 34, 4, r3.Vec{X: -8.5, Y: outY + 0.5, Z: 0.5}, true); err != nil {
		return nil, err
	}
	if m.CapLeft, err = build("left retaining strip", 6.5, 46, 2, r3.Vec{X: -13, Y: 0, Z: 5}, false); err != nil {
		return nil, err
	}
	if m.CapRight, err = build("right retaining strip", 6.5, 46, 2, r3.Vec{X: 6.5, Y: 0, Z: 5}, false); err != nil {
		return nil, err
	}
	if m.Anchor, err = build("anchor", 2, 6, 3, r3.Vec{X: -1, Y: 2, Z: 5}, false); err != nil {
		return nil, err
	}
	if m.PadA, err = build("pad A", 2, 6, 3, r3.Vec{X: -6, Y: yA - 31, Z: 5}, false); err != nil {
		return nil, err
	}
	if m.PadB, err = build("pad B", 2, 6, 3, r3.Vec{X: 4, Y: yB - 31, Z: 5}, false); err != nil {
		return nil, err
	}
	if m.PadOut, err = build("output pad", 5, 8, 3, r3.Vec{X: -2.5, Y: outY + 25.5, Z: 5}, false); err != nil {
		return nil, err
	}
	if m.Band, err = build("elastic band", 2, outY+26.5, 0.5, r3.Vec{X: -1, Y: 2, Z: 8.5}, false); err != nil {
		return nil, err
	}
	for _, group := range []struct {
		name   string
		bodies []*decad.Body
	}{
		{"Frame", []*decad.Body{m.Bed, m.Left, m.Right, m.Divider, m.CapLeft, m.CapRight, m.Anchor}},
		{"Inputs", []*decad.Body{m.A, m.B}},
		{"Outputs", []*decad.Body{m.Output}},
		{"Pads", []*decad.Body{m.PadA, m.PadB, m.PadOut}},
		{"Returns", []*decad.Body{m.Band}},
	} {
		c, err := doc.Root().ChildNamed(group.name)
		if err != nil {
			return nil, fmt.Errorf("create %s container: %w", group.name, err)
		}
		for _, b := range group.bodies {
			if err := c.AddBody(b); err != nil {
				return nil, fmt.Errorf("add body to %s: %w", group.name, err)
			}
		}
	}
	if report := doc.VerifyContainers(); report.Err() != nil {
		return nil, fmt.Errorf("verify containers: %w", report.Err())
	}
	return m, nil
}

func BuildPair(ctx context.Context, doc *decad.Document, p Params, freeA bool) (*Pair, error) {
	first, err := Build(ctx, doc, p)
	if err != nil {
		return nil, fmt.Errorf("build first module: %w", err)
	}
	bounds, err := first.Output.Bounds()
	if err != nil {
		return nil, fmt.Errorf("measure first output: %w", err)
	}
	outY := bounds.Min.Y - 0.5
	secondParams := Params{A: freeA, B: outY > 19}
	second, err := buildModule(ctx, doc, secondParams, true)
	if err != nil {
		return nil, fmt.Errorf("build second module: %w", err)
	}
	link, err := box(ctx, doc, false, "link", 39, 3, 2,
		r3.Vec{X: -2, Y: outY + 30, Z: 8.5}, false)
	if err != nil {
		return nil, fmt.Errorf("build link: %w", err)
	}
	couplings, err := doc.Root().ChildNamed("Couplings")
	if err != nil {
		return nil, fmt.Errorf("find couplings container: %w", err)
	}
	if err := couplings.AddBody(link); err != nil {
		return nil, fmt.Errorf("add link: %w", err)
	}
	if report := doc.VerifyContainers(); report.Err() != nil {
		return nil, fmt.Errorf("verify pair containers: %w", report.Err())
	}
	return &Pair{First: first, Second: second, Link: link}, nil
}

func box(ctx context.Context, doc *decad.Document, rotated bool, name string, w, l, h float64, pos r3.Vec, chamfer bool) (*decad.Body, error) {
	if rotated {
		pos.X = 40 - pos.X - w
		pos.Y = 40 - pos.Y - l
	}
	world := sketch.NewWorld()
	frame, err := r3.NewFrame(r3.Vec{}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	if err != nil {
		return nil, fmt.Errorf("%s frame: %w", name, err)
	}
	plane, err := world.CreatePlaneFromFrame(frame)
	if err != nil {
		return nil, fmt.Errorf("%s sketch plane: %w", name, err)
	}
	sk, err := world.CreateSketch(plane)
	if err != nil {
		return nil, fmt.Errorf("%s sketch: %w", name, err)
	}
	rect := sk.CreateRectangle(0, 0, w, l)
	sk.AddConstraint(sketch.NewCoincident(rect.A, sk.Origin()),
		sketch.NewHorizontalDistance(rect.A, rect.B, w),
		sketch.NewVerticalDistance(rect.A, rect.D, l))
	if _, err := sk.Solve(ctx); err != nil {
		return nil, fmt.Errorf("%s solve sketch: %w", name, err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, sk); err != nil {
		return nil, fmt.Errorf("%s verify sketch: %w", name, err)
	}
	profiles := sk.Profiles()
	if len(profiles) != 1 || !profiles[0].Valid || len(profiles[0].Holes) != 0 {
		return nil, fmt.Errorf("%s sketch has no unique solid profile", name)
	}
	body, err := decad.Extrude(doc, sk, profiles[0], decad.Distance{D: units.Millimeters(h), Dir: decad.Along}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s extrude: %w", name, err)
	}
	if !body.IsSolid() {
		return nil, fmt.Errorf("%s extrusion is not solid", name)
	}
	if chamfer {
		var n int
		body, n, err = edgefinish.Chamfer(ctx, body, r3.Vec{Z: 1}, []float64{0, h}, edgefinish.Outer, 0.5)
		if err != nil {
			return nil, fmt.Errorf("%s chamfer: %w", name, err)
		}
		if n != 8 {
			return nil, fmt.Errorf("%s chamfer selected %d edges, want 8", name, n)
		}
		if !body.IsSolid() {
			return nil, fmt.Errorf("%s chamfer result is not solid", name)
		}
	}
	t, err := r3.Translation(pos)
	if err != nil {
		return nil, fmt.Errorf("%s placement: %w", name, err)
	}
	body, err = decad.Transform(body, t).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s transform: %w", name, err)
	}
	return body, nil
}
