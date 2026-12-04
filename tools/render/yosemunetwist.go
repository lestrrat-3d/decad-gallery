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
		{[]string{"beam-a"}, r3.Vec{Z: 245}},
		{[]string{"beam-b"}, r3.Vec{Z: 510}},
		{[]string{"brace"}, r3.Vec{Z: 760}},
		{[]string{"short-support"}, r3.Vec{Z: 1000}},
	}
	frameJoints := []roofJointGuide{
		{"beam-a", "outer-post-a", r3.Vec{X: -5, Y: 630, Z: 24.75}, r3.Vec{X: -5, Y: 630, Z: 25}},
		{"beam-a", "corner-post", r3.Vec{X: -15, Y: -38, Z: 60}, r3.Vec{X: -15.25, Y: -38, Z: 60}},
		{"beam-b", "outer-post-b", r3.Vec{X: 640, Z: 24.75}, r3.Vec{X: 640, Z: 25}},
		{"beam-b", "beam-a", r3.Vec{X: -33, Y: -38, Z: 62.12}, r3.Vec{X: -33.06, Y: -38.06, Z: 62.35}},
		// Point at the open dovetail lips so the beam walls leave both ends visible.
		{"brace", "beam-a", r3.Vec{X: 25, Y: 625.3, Z: 160}, r3.Vec{X: 24.93, Y: 625.02, Z: 160}},
		{"brace", "beam-b", r3.Vec{X: 625.3, Y: 25, Z: 160}, r3.Vec{X: 625.02, Y: 24.93, Z: 160}},
		{"short-support", "brace", r3.Vec{X: 325, Y: 325, Z: 160}, r3.Vec{X: 325, Y: 325, Z: 160.25}},
	}
	// The two short arms are pinned or nailed to the hip before it is lowered.
	hip := []roofAssemblyStep{
		{[]string{"hip", "short-arm-a", "short-arm-b"}, r3.Vec{Z: 330}},
	}
	hipJoints := []roofJointGuide{
		{"hip", "short-support", r3.Vec{X: 337.5, Y: 325, Z: 290}, r3.Vec{X: 337.75, Y: 325, Z: 290}},
		{"hip", "corner-post", r3.Vec{X: 15, Y: -7, Z: 200}, r3.Vec{X: 15.25, Y: -7, Z: 200}},
	}
	key := []roofAssemblyStep{
		{[]string{"inner-post"}, r3.Vec{X: 155, Y: 155, Z: 77.5}},
		{[]string{"hip-key"}, r3.Vec{X: -130, Y: 130}},
	}
	keyJoints := []roofJointGuide{
		{"inner-post", "hip", r3.Vec{X: 439.68, Y: 460.89, Z: 394.64}, r3.Vec{X: 439.50, Y: 461.07, Z: 394.64}},
		{"hip-key", "hip", r3.Vec{X: 442.69, Y: 463.90, Z: 402}, r3.Vec{X: 442.76, Y: 463.97, Z: 401.71}},
	}
	keyInPost := roofJointGuide{
		"hip-key", "inner-post", r3.Vec{X: 434.15, Y: 467.5, Z: 392.48}, r3.Vec{X: 434.31, Y: 467.67, Z: 392.57},
	}
	rafters := []roofAssemblyStep{
		{[]string{"end-rafter-a"}, r3.Vec{Z: 1375}},
		{[]string{"end-rafter-b"}, r3.Vec{Z: 1625}},
		{[]string{"middle-rafter-a"}, r3.Vec{X: -350, Z: -175}},
		{[]string{"middle-rafter-b"}, r3.Vec{Y: -350, Z: -175}},
		{[]string{"inner-rafter-a"}, r3.Vec{X: -175, Z: -87.5}},
		{[]string{"inner-rafter-b"}, r3.Vec{Y: -175, Z: -87.5}},
	}
	rafterJoints := []roofJointGuide{
		{"end-rafter-a", "beam-b", r3.Vec{X: -167, Z: 86.22}, r3.Vec{X: -167.11, Z: 86.44}},
		{"end-rafter-b", "beam-a", r3.Vec{X: -2, Y: -167, Z: 86.22}, r3.Vec{X: -2, Y: -167.11, Z: 86.44}},
		// The overview guides the middle rafters to the lower bearing on each beam.
		// The flank views show where the tenons enter the hip.
		{"middle-rafter-a", "beam-a", r3.Vec{X: -20, Y: 194, Z: 159.72}, r3.Vec{X: -20, Y: 194, Z: 160}},
		{"middle-rafter-b", "beam-b", r3.Vec{X: 194, Y: -20, Z: 159.72}, r3.Vec{X: 194, Y: -20, Z: 160}},
		{"inner-rafter-a", "inner-post", r3.Vec{X: 374.75, Y: 418, Z: 367.375}, r3.Vec{X: 374.5, Y: 418, Z: 367.375}},
		{"inner-rafter-b", "inner-post", r3.Vec{X: 418, Y: 374.75, Z: 367.375}, r3.Vec{X: 418, Y: 374.5, Z: 367.375}},
	}
	boards := []roofAssemblyStep{
		{[]string{"front-board-a"}, r3.Vec{Z: 235}},
		{[]string{"inner-board-a"}, r3.Vec{Z: 355}},
		{[]string{"front-board-b"}, r3.Vec{Z: 295}},
		{[]string{"inner-board-b"}, r3.Vec{Z: 420}},
		{[]string{"eaves-board-a"}, r3.Vec{Z: 1090}},
		{[]string{"eaves-board-b"}, r3.Vec{Z: 1210}},
	}
	boardJoints := []roofJointGuide{
		{"front-board-a", "beam-a", r3.Vec{X: -55, Y: 112, Z: 160}, r3.Vec{X: -55, Y: 112, Z: 160.25}},
		{"inner-board-a", "beam-a", r3.Vec{X: -49, Y: 307, Z: 160}, r3.Vec{X: -49, Y: 307, Z: 160.25}},
		{"front-board-b", "beam-b", r3.Vec{X: 112, Y: -49, Z: 160}, r3.Vec{X: 112, Y: -49, Z: 160.25}},
		{"inner-board-b", "beam-b", r3.Vec{X: 307, Y: -50, Z: 160}, r3.Vec{X: 307, Y: -50, Z: 160.25}},
		{"eaves-board-a", "middle-rafter-a", r3.Vec{X: -394, Y: 207, Z: 34.49}, r3.Vec{X: -394.225, Y: 207, Z: 34.94}},
		{"eaves-board-b", "middle-rafter-b", r3.Vec{X: 207, Y: -392, Z: 35.49}, r3.Vec{X: 207, Y: -392.225, Z: 35.94}},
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
	roof.offset.Z = 2240
	return map[string]roofExplosion{
		"exploded": {
			camera:           roofExplosionCamera(-9370, 2510, 8000),
			steps:            append(frame, roof),
			joints:           append(frameJoints, keyInPost),
			subassemblyMoves: []roofAssemblyStep{{[]string{"hip-key"}, r3.Vec{X: -115, Y: 115}}},
		},
		"exploded-frame":   {camera: roofExplosionCamera(-8000, -6500, 10000), steps: frame, joints: frameJoints},
		"exploded-hip":     {camera: roofExplosionCamera(7500, -4600, 5000), steps: append(seated(frame), hip...), joints: hipJoints},
		"exploded-key":     {camera: roofExplosionCamera(-8200, 5200, 9000), steps: append(seated(hip), key...), joints: keyJoints},
		"exploded-rafters": {camera: roofExplosionCamera(-6500, -6300, 13000), steps: append(seated(frame, hip, key), rafters...), joints: rafterJoints},
		"exploded-rafters-near": {
			camera: roofExplosionCamera(-4000, 5000, 12000),
			steps: []roofAssemblyStep{
				{parts: []string{"hip"}},
				{[]string{"middle-rafter-a"}, r3.Vec{X: -175, Z: -87.5}},
			},
			joints: []roofJointGuide{
				{"middle-rafter-a", "hip", r3.Vec{X: 150.36, Y: 214, Z: 277.28}, r3.Vec{X: 150.18, Y: 214.18, Z: 277.28}},
			},
		},
		"exploded-rafters-opposite": {
			camera: roofExplosionCamera(5000, -4000, 12000),
			steps: []roofAssemblyStep{
				{parts: []string{"hip"}},
				{[]string{"middle-rafter-b"}, r3.Vec{Y: -175, Z: -87.5}},
			},
			joints: []roofJointGuide{
				{"middle-rafter-b", "hip", r3.Vec{X: 214, Y: 150.36, Z: 276.39}, r3.Vec{X: 214.18, Y: 150.18, Z: 276.39}},
			},
		},
		"exploded-boards": {camera: roofExplosionCamera(-6600, -5400, 7000), steps: append(seated(frame, hip, key, rafters), boards...), joints: boardJoints},
	}
}
