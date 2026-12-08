package disclock

import (
	"context"
	"errors"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// shacklePath is the shackle's centre line in its locked pose: up the short leg, round the bow, down the long leg.
func shacklePath() (*decad.Path, error) {
	return decad.NewPath(r3.Vec{X: legX, Z: shortLegZ0},
		decad.LineTo{End: r3.Vec{X: legX, Z: bowZ}},
		decad.ArcAround{Center: r3.Vec{Z: bowZ}, Axis: r3.Vec{Y: -1}, End: r3.Vec{X: -legX, Z: bowZ}},
		decad.LineTo{End: r3.Vec{X: -legX, Z: longLegZ0}},
	)
}

// sweepSection sweeps the section drawn by draw, in the plane normal to the short leg at its foot (U along +X, V
// along +Y), along the shackle's centre line.
func (b *builder) sweepSection(draw func(*sketch.Sketch)) (*decad.Body, error) {
	s, err := sketchOn(r3.Vec{X: legX, Z: shortLegZ0}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	if err != nil {
		return nil, err
	}
	draw(s)
	profile, err := verifiedProfile(b.ctx, s, 0)
	if err != nil {
		return nil, err
	}
	path, err := shacklePath()
	if err != nil {
		return nil, err
	}
	return decad.Sweep(b.doc, s, profile, path).Do(b.ctx)
}

// shackle builds the U shackle in its locked pose: a round section of radius legRadius swept along its centre line,
// then the short leg's lock groove and the long leg's longer groove that keeps the opened shackle captive.
func (b *builder) shackle() (*decad.Body, error) {
	body, err := b.sweepSection(func(s *sketch.Sketch) { circle(s, s.Origin(), legRadius) })
	if err != nil {
		return nil, fmt.Errorf("shackle sweep: %w", err)
	}
	for _, leg := range []struct{ x, drop float64 }{{legX, 0}, {-legX, lift}} {
		if body, err = b.cutLegGroove(body, leg.x, leg.drop); err != nil {
			return nil, err
		}
	}
	return body, nil
}

// cutLegGroove cuts a cam groove round the leg at x, drop below the short leg's. Its profile is straight lines only,
// which Decad cuts exactly into the sweep's leg: the lower flank runs at 45 degrees, 0.35 normal to the lobe's
// gusset, and the top meets the core through a 45 degree bevel, so no corner turns more than 45 degrees.
func (b *builder) cutLegGroove(body *decad.Body, x, drop float64) (*decad.Body, error) {
	s, err := sketchOn(r3.Vec{X: x}, r3.Vec{X: 1}, r3.Vec{Z: 1})
	if err != nil {
		return nil, err
	}
	low := camZ - lobeHalf - chamberGap*1.4142 - (grooveCore - (legX - lobeOuter)) - drop
	out := legRadius + 0.5
	polygon(s, [2]float64{grooveCore, low}, [2]float64{out, low - (out - grooveCore)}, [2]float64{out, grooveTop},
		[2]float64{grooveCore + grooveBevel, grooveTop}, [2]float64{grooveCore, grooveTop - grooveBevel})
	cut, err := b.cutRevolve(body, s, 0, r3.Vec{X: x}, r3.Vec{Z: 1}, decad.FullRevolution{})
	if err != nil {
		return nil, fmt.Errorf("leg groove: %w", err)
	}
	return cut, nil
}

// cradle builds the shackle's print aid: a U-section channel swept along the shackle's centre line, from the bed up
// to the shackle's mid plane, whose groove follows the shackle's lower half aidGap below it. The section bevels its
// two bed corners by MinChamfer, which chamfers the large bed face's edges; Decad cannot chamfer the swept body.
func (b *builder) cradle() (*decad.Body, error) {
	inner := legRadius + aidGap
	w, h, c := inner+aidWall, inner+aidFloor, edgefinish.MinChamfer
	body, err := b.sweepSection(func(s *sketch.Sketch) {
		outline(s, []vertex{pt(-w+c, -h), pt(w-c, -h), pt(w, -h+c), pt(w, 0), cwArcFrom(inner, 0, 0, 0), pt(-inner, 0),
			pt(-w, 0), pt(-w, -h+c)})
	})
	if err != nil {
		return nil, fmt.Errorf("cradle sweep: %w", err)
	}
	return body, nil
}

// ShacklePrint is the shackle in its print pose, on its side with the layers along its legs, and its cradle.
type ShacklePrint struct {
	Shackle Part
	Cradle  Part
}

// PrintAidsContainer is the container BuildShacklePrint files the cradle in.
const PrintAidsContainer = "Print aids"

// BuildShacklePrint adds the shackle and its cradle, in the shackle's locked pose with the print bed below them at Y
// = -(legRadius + aidGap + aidFloor), to doc. Use a document of its own (NewDocument). ctx and doc must be non-nil.
func BuildShacklePrint(ctx context.Context, doc *decad.Document) (*ShacklePrint, error) {
	if ctx == nil || doc == nil {
		return nil, errors.New("shackle print needs a context and document")
	}
	b := &builder{ctx: ctx, doc: doc}
	shackle, err := b.shackle()
	if err != nil {
		return nil, fmt.Errorf("shackle: %w", err)
	}
	cradle, err := b.cradle()
	if err != nil {
		return nil, err
	}
	out := &ShacklePrint{}
	if out.Shackle, err = b.addBody("Shackle", "Shackle", shackle); err != nil {
		return nil, err
	}
	if out.Cradle, err = b.addBody(PrintAidsContainer, "Cradle", cradle); err != nil {
		return nil, err
	}
	out.Shackle.PrintUp, out.Cradle.PrintUp = r3.Vec{Y: 1}, r3.Vec{Y: 1}
	return out, nil
}
