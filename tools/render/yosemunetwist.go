package main

import (
	"context"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/yosemunetwist"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
)

func yosemuneTwistModel() renderkit.Model {
	return roofCornerModel("yosemunetwist", buildYosemuneTwist)
}

func buildYosemuneTwist(ctx context.Context) ([]roofRenderPart, error) {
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
	return []roofRenderPart{
		{id: "beam-a", body: roof.BeamA, color: beamA},
		{id: "beam-b", body: roof.BeamB, color: beamB},
		{id: "brace", body: roof.Brace, color: beamA},
		{id: "hip", body: roof.Hip, color: hip},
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
		{id: "short-arm-a", body: roof.ShortArms[0], color: beamA},
		{id: "short-arm-b", body: roof.ShortArms[1], color: beamB},
		{id: "end-rafter-a", body: roof.Rafters[0], color: beamA},
		{id: "end-rafter-b", body: roof.Rafters[1], color: beamB},
		{id: "eaves-board-a", body: roof.EavesBoards[0], color: board},
		{id: "eaves-board-b", body: roof.EavesBoards[1], color: board},
		{id: "middle-rafter-a", body: roof.Rafters[2], color: beamA},
		{id: "middle-rafter-b", body: roof.Rafters[3], color: beamB},
		{id: "inner-rafter-a", body: roof.Rafters[4], color: beamA},
		{id: "inner-rafter-b", body: roof.Rafters[5], color: beamB},
	}, nil
}

func twistExplosions() map[string]roofExplosion {
	posts := roofAssemblyStep{parts: []string{"corner-post", "outer-post-a", "outer-post-b"}}
	frame := []roofAssemblyStep{
		posts,
		{[]string{"beam-a"}, r3.Vec{Z: 210}, r3.Vec{Z: 70}},
		{[]string{"beam-b"}, r3.Vec{Z: 410}, r3.Vec{Z: 125}},
		{[]string{"brace"}, r3.Vec{Z: 590}, r3.Vec{X: 325, Y: 325, Z: 55}},
		{[]string{"short-support"}, r3.Vec{Z: 700}, r3.Vec{X: 325, Y: 325, Z: 160}},
	}
	// The two short arms are pinned or nailed to the hip before it is lowered.
	hip := []roofAssemblyStep{
		{[]string{"hip", "short-arm-a", "short-arm-b"}, r3.Vec{Z: 330}, r3.Vec{X: 12, Y: 12, Z: 160}},
	}
	key := []roofAssemblyStep{
		{[]string{"inner-post"}, r3.Vec{X: 155, Y: 155, Z: 77.5}, r3.Vec{X: 362.5, Y: 362.5, Z: 347}},
		{[]string{"hip-key"}, r3.Vec{X: -130, Y: 130}, r3.Vec{X: 447, Y: 461, Z: 394}},
	}
	rafters := []roofAssemblyStep{
		{[]string{"end-rafter-a"}, r3.Vec{Z: 218}, r3.Vec{X: -162, Z: 110}},
		{[]string{"end-rafter-b"}, r3.Vec{Z: 270}, r3.Vec{Y: -162, Z: 110}},
		{[]string{"middle-rafter-a"}, r3.Vec{X: -175, Z: -87.5}, r3.Vec{X: 156, Y: 207, Z: 253}},
		{[]string{"middle-rafter-b"}, r3.Vec{Y: -175, Z: -87.5}, r3.Vec{X: 207, Y: 156, Z: 253}},
		{[]string{"inner-rafter-a"}, r3.Vec{X: -175, Z: -87.5}, r3.Vec{X: 371, Y: 414, Z: 370}},
		{[]string{"inner-rafter-b"}, r3.Vec{Y: -175, Z: -87.5}, r3.Vec{X: 414, Y: 371, Z: 370}},
	}
	boards := []roofAssemblyStep{
		{[]string{"front-board-a"}, r3.Vec{X: -220}, r3.Vec{X: -49, Y: 112, Z: 180}},
		{[]string{"inner-board-a"}, r3.Vec{X: -340}, r3.Vec{X: -49, Y: 310, Z: 180}},
		{[]string{"front-board-b"}, r3.Vec{Y: -220}, r3.Vec{X: 112, Y: -49, Z: 180}},
		{[]string{"inner-board-b"}, r3.Vec{Y: -340}, r3.Vec{X: 310, Y: -49, Z: 180}},
		{[]string{"eaves-board-a"}, r3.Vec{Z: 565}, r3.Vec{X: -391, Y: 164, Z: 37}},
		{[]string{"eaves-board-b"}, r3.Vec{Z: 690}, r3.Vec{X: 164, Y: -391, Z: 37}},
	}
	seated := func(groups ...[]roofAssemblyStep) []roofAssemblyStep {
		var parts []string
		for _, group := range groups {
			for _, step := range group {
				parts = append(parts, step.parts...)
			}
		}
		return []roofAssemblyStep{{parts: parts}}
	}
	roof := seated(hip, key, rafters, boards)[0]
	roof.offset.Z = 1430
	roof.joint = hip[0].joint
	return map[string]roofExplosion{
		"exploded":         {roofExplosionCamera(-7400, -4500, 4200), append(frame, roof)},
		"exploded-frame":   {roofExplosionCamera(-7400, -5600, 4700), frame},
		"exploded-hip":     {roofExplosionCamera(4500, -7900, 6400), append(seated(frame), hip...)},
		"exploded-key":     {roofExplosionCamera(6400, -7200, 4850), append(seated(hip), key...)},
		"exploded-rafters": {roofExplosionCamera(-7600, -4050, 6500), append(seated(frame, hip, key), rafters...)},
		"exploded-boards":  {roofExplosionCamera(-6600, -5400, 5200), append(seated(frame, hip, key, rafters), boards...)},
	}
}
