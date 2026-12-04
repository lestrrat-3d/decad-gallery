package main

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/yosemunetwist"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
)

var yosemuneTwistExplodedCamera = solidlens.Camera{
	Position: solidlens.Vec{X: -10000, Y: -10000, Z: 15000},
	Up:       solidlens.Vec{Z: 1},
}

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
				{id: "eaves-board-a", body: roof.EavesBoards[0], color: board},
				{id: "eaves-board-b", body: roof.EavesBoards[1], color: board},
			},
			{
				{id: "middle-rafter-a", body: roof.Rafters[2], color: beamA},
				{id: "middle-rafter-b", body: roof.Rafters[3], color: beamB},
				{id: "inner-rafter-a", body: roof.Rafters[4], color: beamA},
				{id: "inner-rafter-b", body: roof.Rafters[5], color: beamB},
			},
		}
		forward, _ := r3.Vec(yosemuneTwistExplodedCamera.Position).Scale(-1).Normalize()
		right, _ := forward.Cross(r3.Vec(yosemuneTwistExplodedCamera.Up)).Normalize()
		up := right.Cross(forward)
		const spacing = 120
		var parts []roofRenderPart
		var y float64
		for _, row := range rows {
			var x, height float64
			for i, part := range row {
				bounds, err := part.body.Bounds()
				if err != nil {
					return nil, fmt.Errorf("place %s in exploded view: %w", part.id, err)
				}
				left, bottom := math.Inf(1), math.Inf(1)
				rightmost, top := math.Inf(-1), math.Inf(-1)
				for _, px := range []float64{bounds.Min.X, bounds.Max.X} {
					for _, py := range []float64{bounds.Min.Y, bounds.Max.Y} {
						for _, pz := range []float64{bounds.Min.Z, bounds.Max.Z} {
							p := r3.Vec{X: px, Y: py, Z: pz}
							h, v := p.Dot(right), p.Dot(up)
							left, rightmost = min(left, h), max(rightmost, h)
							bottom, top = min(bottom, v), max(top, v)
						}
					}
				}
				depth := bounds.Min.Add(bounds.Max).Scale(.5).Dot(forward)
				row[i].offset = right.Scale(x - left).Add(up.Scale(y - bottom)).Sub(forward.Scale(depth))
				x += rightmost - left + spacing
				height = max(height, top-bottom)
			}
			for i := range row {
				row[i].offset = row[i].offset.Sub(right.Scale((x - spacing) / 2))
			}
			parts = append(parts, row...)
			y += height + spacing
		}
		return parts, nil
	})
}
