package main

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/yosemunetwist"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
)

func yosemuneTwistModel() renderkit.Model {
	return roofCornerModel("yosemunetwist", func(ctx context.Context) ([]roofRenderPart, error) {
		roof, err := yosemunetwist.Build(ctx, decad.New(), yosemunetwist.DefaultParams())
		if err != nil {
			return nil, err
		}
		beamA := solidlens.RGB(.74, .49, .32)
		beamB := solidlens.RGB(.81, .57, .39)
		post := solidlens.RGB(.66, .43, .28)
		hip := solidlens.RGB(.85, .63, .37)
		board := solidlens.RGB(.83, .60, .39)
		key := solidlens.RGB(.48, .27, .17)
		rows := [][]roofRenderPart{
			{
				{id: "beam-a", body: roof.BeamA, color: beamA},
				{id: "beam-b", body: roof.BeamB, color: beamB},
				{id: "brace", body: roof.Brace, color: beamA},
				{id: "hip", body: roof.Hip, color: hip},
			},
			{
				{id: "corner-post", body: roof.CornerPost, color: post},
				{id: "outer-post-a", body: roof.OuterPostA, color: post},
				{id: "outer-post-b", body: roof.OuterPostB, color: post},
				{id: "short-support", body: roof.HipSupport, color: post},
				{id: "inner-post", body: roof.InnerPost, color: post},
				{id: "hip-key", body: roof.Key, color: key},
				{id: "front-board-a", body: roof.FaceBoards[0], color: board},
				{id: "inner-board-a", body: roof.FaceBoards[1], color: board},
				{id: "front-board-b", body: roof.FaceBoards[2], color: board},
				{id: "inner-board-b", body: roof.FaceBoards[3], color: board},
			},
			{
				{id: "short-arm-a", body: roof.ShortArms[0], color: beamA},
				{id: "short-arm-b", body: roof.ShortArms[1], color: beamB},
				{id: "end-rafter-a", body: roof.Rafters[0], color: beamA},
				{id: "end-rafter-b", body: roof.Rafters[1], color: beamB},
			},
			{
				{id: "middle-rafter-a", body: roof.Rafters[2], color: beamA},
				{id: "middle-rafter-b", body: roof.Rafters[3], color: beamB},
				{id: "inner-rafter-a", body: roof.Rafters[4], color: beamA},
				{id: "inner-rafter-b", body: roof.Rafters[5], color: beamB},
			},
		}
		const spacing = 170
		var parts []roofRenderPart
		var y float64
		for _, row := range rows {
			var x, height float64
			for i, part := range row {
				bounds, err := part.body.Bounds()
				if err != nil {
					return nil, fmt.Errorf("place %s in exploded view: %w", part.id, err)
				}
				row[i].offset = r3.Vec{X: x, Y: y}.Sub(bounds.Min)
				size := bounds.Max.Sub(bounds.Min)
				x += size.X + spacing
				height = max(height, size.Y)
			}
			for i := range row {
				row[i].offset.X -= (x - spacing) / 2
			}
			parts = append(parts, row...)
			y += height + spacing
		}
		return parts, nil
	})
}
