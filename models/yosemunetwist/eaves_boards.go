package yosemunetwist

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

func (b *builder) buildEavesBoards(drop, outboard, gap float64) ([2]*decad.Body, error) {
	var boards [2]*decad.Body
	if !isFiniteTwist(drop) || !isFiniteTwist(outboard) || !isFiniteTwist(gap) ||
		drop <= 0 || outboard <= 0 || gap < 0.2 || gap >= 1 {
		return boards, fmt.Errorf("eaves boards: invalid drop, outboard run or fit gap")
	}
	sqrt5 := math.Sqrt(5)
	section := [2]struct {
		along  r3.Vec
		across r3.Vec
		ref    r3.Vec
		d      r3.Vec
		v0     float64
	}{
		{
			along:  r3.Vec{X: 2 / sqrt5, Z: 1 / sqrt5},
			across: r3.Vec{Y: 1},
			ref:    r3.Vec{X: -60, Z: 160 - drop},
			d:      r3.Vec{X: -1 / math.Sqrt2, Y: 1 / math.Sqrt2},
			v0:     -520,
		},
		{
			along:  r3.Vec{Y: 2 / sqrt5, Z: 1 / sqrt5},
			across: r3.Vec{X: -1},
			ref:    r3.Vec{Y: -60, Z: 160 - drop},
			d:      r3.Vec{X: 1 / math.Sqrt2, Y: -1 / math.Sqrt2},
			v0:     -535,
		},
	}
	for i, side := range section {
		up := side.along.Cross(side.across)
		boardOffset := 55 + gap + gap*math.Sqrt(81.0/80.0)
		frame, err := r3.NewFrame(side.ref.Add(up.Scale(boardOffset)), side.along, side.across)
		if err != nil {
			return boards, fmt.Errorf("eaves boards: make side %d frame: %w", i, err)
		}
		board, err := b.prism(frame, -outboard+40, side.v0, 105, 1055, 18)
		if err != nil {
			return boards, fmt.Errorf("eaves boards: build side %d stock: %w", i, err)
		}
		boards[i], err = b.keepHalfspace(board, side.d, gap/2)
		if err != nil {
			return boards, fmt.Errorf("eaves boards: miter side %d: %w", i, err)
		}
	}
	return boards, nil
}
