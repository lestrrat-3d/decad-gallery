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
}

func Build(ctx context.Context, doc *decad.Document, p Params) (*Model, error) {
	if ctx == nil {
		return nil, errors.New("mechanicalnand: context must not be nil")
	}
	if doc == nil {
		return nil, errors.New("mechanicalnand: document must not be nil")
	}
	m := &Model{}
	build := func(name string, w, l, h float64, pos r3.Vec, chamfer bool) (*decad.Body, error) {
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
		sk.AddConstraint(sketch.NewCoincident(rect.A, sk.Origin()), sketch.NewHorizontalDistance(rect.A, rect.B, w), sketch.NewVerticalDistance(rect.A, rect.D, l))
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
	for _, group := range []struct {
		name   string
		bodies []*decad.Body
	}{{"Frame", []*decad.Body{m.Bed, m.Left, m.Right, m.Divider}}, {"Inputs", []*decad.Body{m.A, m.B}}, {"Outputs", []*decad.Body{m.Output}}} {
		c, err := doc.Root().NewChild(group.name)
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
