package yosemunetwist

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

func (b *builder) buildFaceBoards(p outerPostParams, gap float64) ([4]*decad.Body, error) {
	var boards [4]*decad.Body
	if !isFiniteTwist(gap) || gap < 0 {
		return boards, fmt.Errorf("face boards: invalid fit gap %v", gap)
	}

	stations := [][2]float64{{0, p.firstSeat}, {p.firstSeat, p.secondSeat}}
	const boardTop = 500.0
	sqrt5 := math.Sqrt(5)
	sectionU := r3.Vec{X: 2 / sqrt5, Z: 1 / sqrt5}
	acrossX := r3.Vec{Y: 1}
	sectionV := sectionU.Cross(acrossX)
	roofX, err := r3.NewFrame(
		r3.Vec{X: -60, Z: 160 - p.rafterDrop}.Add(sectionV.Scale(55-gap)),
		sectionU,
		acrossX,
	)
	if err != nil {
		return boards, fmt.Errorf("face boards: make X-rising roof frame: %w", err)
	}
	sectionUY := r3.Vec{Y: 2 / sqrt5, Z: 1 / sqrt5}
	acrossY := r3.Vec{X: -1}
	sectionVY := sectionUY.Cross(acrossY)
	roofY, err := r3.NewFrame(
		r3.Vec{Y: -60, Z: 160 - p.rafterDrop}.Add(sectionVY.Scale(55-gap)),
		sectionUY,
		acrossY,
	)
	if err != nil {
		return boards, fmt.Errorf("face boards: make Y-rising roof frame: %w", err)
	}
	for i, bay := range stations {
		start, end := bay[0]+22.5+gap, bay[1]-22.5-gap
		if !finite(start) || !finite(end) || end <= start {
			return boards, fmt.Errorf("face boards: bay %d has no board length", i)
		}
		board, err := b.box(-56, start, 160+gap, 14, end-start, boardTop-(160+gap))
		if err != nil {
			return boards, fmt.Errorf("face boards: build X-rising bay %d: %w", i, err)
		}
		roof, err := b.prism(roofX, -1000, -1000, 2000, 2000, 1000)
		if err != nil {
			return boards, fmt.Errorf("face boards: build X-rising roof cutter %d: %w", i, err)
		}
		boards[i], err = decad.Cut(board, roof).Do(b.ctx)
		if err != nil {
			return boards, fmt.Errorf("face boards: trim X-rising bay %d: %w", i, err)
		}
	}

	for i, bay := range stations {
		start, end := bay[0]+22.5+gap, bay[1]-22.5-gap
		board, err := b.box(start, -56, 160+gap, end-start, 14, boardTop-(160+gap))
		if err != nil {
			return boards, fmt.Errorf("face boards: build Y-rising bay %d: %w", i, err)
		}
		roof, err := b.prism(roofY, -1000, -1000, 2000, 2000, 1000)
		if err != nil {
			return boards, fmt.Errorf("face boards: build Y-rising roof cutter %d: %w", i, err)
		}
		boards[i+2], err = decad.Cut(board, roof).Do(b.ctx)
		if err != nil {
			return boards, fmt.Errorf("face boards: trim Y-rising bay %d: %w", i, err)
		}
	}
	return boards, nil
}
