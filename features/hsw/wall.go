package hsw

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

// The profile of a cell of the original wall, in mm. Depth is measured from the wall's front face.
const (
	cellChamfer      = 0.4  // how much wider each side of the cell is at the front face
	cellChamferDepth = 0.5  // how deep that lead-in goes
	grooveStart      = 5.1  // depth where the cell starts to widen into the groove the catches hook
	grooveEnd        = 6.0  // depth where the groove reaches its full width
	grooveApothem    = 11.0 // half the groove's width across flats
)

// wallWeb is the wall's material the demo keeps beyond the outermost cells, from their centres.
const wallWeb = 14.0

// wall builds a rectangular patch of the original wall with a cell at each centre. Its front face lies on z = 0 and
// it extends toward +Z, the way it sits on a part whose knobs stand along +Z.
func (b *builder) wall(ctx context.Context, centres []Point, turn float64) (*decad.Body, error) {
	lo, hi := bounds(centres)
	body, err := b.prism(ctx, b.world.XY(), 0, WallDepth, []Point{{lo.U - wallWeb, lo.V - wallWeb},
		{hi.U + wallWeb, lo.V - wallWeb}, {hi.U + wallWeb, hi.V + wallWeb}, {lo.U - wallWeb, hi.V + wallWeb}}, "wall")
	if err != nil {
		return nil, err
	}
	tool, err := b.cell(ctx, turn)
	if err != nil {
		return nil, err
	}
	for i, c := range centres {
		move, err := r3.Translation(r3.Vec{X: c.U, Y: c.V})
		if err != nil {
			return nil, fmt.Errorf("hsw: place cell %d: %w", i, err)
		}
		at, err := placed(ctx, tool, move)
		if err != nil {
			return nil, fmt.Errorf("hsw: place cell %d: %w", i, err)
		}
		if body, err = decad.Cut(body, at).Do(ctx); err != nil {
			return nil, fmt.Errorf("hsw: cut cell %d: %w", i, err)
		}
	}
	if err := decad.Remove(tool).Do(ctx); err != nil {
		return nil, fmt.Errorf("hsw: remove cell tool: %w", err)
	}
	return body, nil
}

// placed returns a copy of source moved by t.
func placed(ctx context.Context, source *decad.Body, t r3.Transform) (*decad.Body, error) {
	c, err := decad.Copy(source).Do(ctx)
	if err != nil {
		return nil, err
	}
	return decad.Transform(c, t).Do(ctx)
}

// cell is the space of one wall cell, reaching past both faces of the wall so it can be cut out.
func (b *builder) cell(ctx context.Context, turn float64) (*decad.Body, error) {
	const half = CellAcrossFlats / 2
	const past = 0.1
	loft := func(z0, a0, z1, a1 float64, what string) (*decad.Body, error) {
		low, lowProfile, err := b.hexagon(ctx, z0, a0, turn, what+" low")
		if err != nil {
			return nil, err
		}
		high, highProfile, err := b.hexagon(ctx, z1, a1, turn, what+" high")
		if err != nil {
			return nil, err
		}
		out, err := decad.Loft(b.doc, low, lowProfile, high, highProfile).Do(ctx)
		if err != nil {
			return nil, fmt.Errorf("hsw: loft %s: %w", what, err)
		}
		return out, nil
	}
	lead, err := loft(-past, half+cellChamfer*(1+past/cellChamferDepth), cellChamferDepth, half, "cell lead-in")
	if err != nil {
		return nil, err
	}
	straight, err := loft(cellChamferDepth, half, grooveStart, half, "cell")
	if err != nil {
		return nil, err
	}
	ledge, err := loft(grooveStart, half, grooveEnd, grooveApothem, "cell ledge")
	if err != nil {
		return nil, err
	}
	groove, err := loft(grooveEnd, grooveApothem, WallDepth+past, grooveApothem, "cell groove")
	if err != nil {
		return nil, err
	}
	out, err := decad.Union(lead, straight, ledge, groove).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("hsw: join cell: %w", err)
	}
	return out, nil
}
