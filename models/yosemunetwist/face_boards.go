package yosemunetwist

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

func (b *builder) buildFaceBoards(p outerPostParams, gap float64) ([4]*decad.Body, error) {
	var boards [4]*decad.Body
	if !isFiniteTwist(gap) || !isFiniteTwist(p.firstSeat) || !isFiniteTwist(p.secondSeat) || !isFiniteTwist(p.rafterDrop) ||
		gap < 0.2 || gap >= 1 || p.firstSeat <= 0 || p.secondSeat <= p.firstSeat || p.rafterDrop <= 0 {
		return boards, fmt.Errorf("face boards: invalid stations, rafter drop or fit gap")
	}
	stations := [][2]float64{
		{0, p.firstSeat - 22.5 - gap},
		{p.firstSeat + 22.5 + gap, p.secondSeat - 22.5 - gap},
	}
	if stations[0][1] <= stations[0][0] || stations[1][1] <= stations[1][0] {
		return boards, fmt.Errorf("face boards: rafter stations leave no board length")
	}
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
		start, end := bay[0], bay[1]
		if !isFiniteTwist(start) || !isFiniteTwist(end) || end <= start {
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
		if i == 0 {
			boards[i], err = b.keepHalfspace(boards[i], r3.Vec{X: -1 / math.Sqrt2, Y: 1 / math.Sqrt2}, 45+gap)
			if err != nil {
				return boards, fmt.Errorf("face boards: trim X-rising front board at hip: %w", err)
			}
		}
	}

	for i, bay := range stations {
		start, end := bay[0], bay[1]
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
		if i == 0 {
			boards[i+2], err = b.keepHalfspace(boards[i+2], r3.Vec{X: 1 / math.Sqrt2, Y: -1 / math.Sqrt2}, 45+gap)
			if err != nil {
				return boards, fmt.Errorf("face boards: trim Y-rising front board at hip: %w", err)
			}
		}
	}
	return boards, nil
}

func (b *builder) keepHalfspace(body *decad.Body, normal r3.Vec, offset float64) (*decad.Body, error) {
	cutNormal := normal.Scale(-1)
	u := r3.Vec{Z: 1}
	v := cutNormal.Cross(u)
	frame, err := r3.NewFrame(normal.Scale(offset), u, v)
	if err != nil {
		return nil, fmt.Errorf("make half-space frame: %w", err)
	}
	tool, err := b.prism(frame, -1000, -1000, 2000, 2000, 2000)
	if err != nil {
		return nil, fmt.Errorf("build half-space tool: %w", err)
	}
	trimmed, err := decad.Cut(body, tool).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("cut half-space: %w", err)
	}
	return trimmed, nil
}
