package cubepuzzle

import (
	"context"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// pocketPose is a pocket's center on its face, the outward face normal and a direction U across the face. V is
// Normal x U.
type pocketPose struct{ Center, Normal, U r3.Vec }

// Canonical pocket poses, in the pocket order of Piece.Tiles.
var (
	cornerPoses = []pocketPose{
		{Center: r3.NewVec(-HalfSize, -19.25, -19.25), Normal: r3.NewVec(-1, 0, 0), U: r3.NewVec(0, 1, 0)},
		{Center: r3.NewVec(-19.25, -HalfSize, -19.25), Normal: r3.NewVec(0, -1, 0), U: r3.NewVec(1, 0, 0)},
		{Center: r3.NewVec(-19.25, -19.25, -HalfSize), Normal: r3.NewVec(0, 0, -1), U: r3.NewVec(1, 0, 0)},
	}
	edgePoses = []pocketPose{
		{Center: r3.NewVec(0, -19.125, -HalfSize), Normal: r3.NewVec(0, 0, -1), U: r3.NewVec(1, 0, 0)},
		{Center: r3.NewVec(0, -HalfSize, -19.125), Normal: r3.NewVec(0, -1, 0), U: r3.NewVec(1, 0, 0)},
	}
	centerPoses = []pocketPose{
		{Center: r3.NewVec(0, 0, -HalfSize), Normal: r3.NewVec(0, 0, -1), U: r3.NewVec(1, 0, 0)},
	}
)

// tileBody builds the canonical tile: its floor-facing face is on z = 0 and its visible face on z = TileThickness.
func tileBody(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error) {
	f, err := xyFrame(r3.Vec{})
	if err != nil {
		return nil, nil, wrap("tile frame", err)
	}
	r := TileCornerRadius
	b0, sk, err := prismFrom(ctx, doc, f, -TileHalf, -TileHalf, TileHalf, TileHalf, [4]float64{r, r, r, r}, TileThickness)
	if err != nil {
		return nil, nil, err
	}
	sketches := []*sketch.Sketch{sk}
	tile, err := chamferBody(ctx, "tile top chamfer", b0, decad.Edges(decad.OuterLoopOf(decad.CapEnd(b0))), TileTopChamfer)
	if err != nil {
		return nil, nil, err
	}
	if p.TileBead <= 0 {
		return tile, sketches, nil
	}
	b := p.TileBead
	h := b + 0.35
	pf, err := xyFrame(r3.NewVec(0, 0, BeadLevel-h))
	if err != nil {
		return nil, nil, wrap("tile bead frame", err)
	}
	rb := r + b
	plate0, psk, err := prismFrom(ctx, doc, pf, -(TileHalf + b), -(TileHalf + b), TileHalf+b, TileHalf+b,
		[4]float64{rb, rb, rb, rb}, 2*h)
	if err != nil {
		return nil, nil, err
	}
	sketches = append(sketches, psk)
	plate, err := chamferBody(ctx, "tile bead chamfer", plate0, loopsOfBothCaps(plate0), b+0.3)
	if err != nil {
		return nil, nil, err
	}
	tile, err = unionBodies(ctx, "tile bead union", tile, plate)
	if err != nil {
		return nil, nil, err
	}
	return tile, sketches, nil
}

// pocketFrame is the frame of a pocket tool: its origin lies 1.0 above the face, and its normal points into the part.
func pocketFrame(pose pocketPose, origin r3.Vec) (r3.Frame, error) {
	return r3.NewFrame(origin, pose.U, pose.Normal.Cross(pose.U).Scale(-1))
}

// pocketTool builds the cutter of one pocket for a pose.
func pocketTool(ctx context.Context, doc *decad.Document, p Params, pose pocketPose) (*decad.Body, []*sketch.Sketch,
	error) {
	f, err := pocketFrame(pose, pose.Center.Add(pose.Normal.Scale(1.0)))
	if err != nil {
		return nil, nil, wrap("pocket frame", err)
	}
	r := PocketCornerRadius
	tool, sk, err := prismFrom(ctx, doc, f, -PocketHalf, -PocketHalf, PocketHalf, PocketHalf, [4]float64{r, r, r, r},
		1.0+PocketDepth)
	if err != nil {
		return nil, nil, err
	}
	sketches := []*sketch.Sketch{sk}
	if p.TileBead <= 0 {
		return tool, sketches, nil
	}
	b := p.TileBead
	h := b + 0.4207
	level := pose.Center.Sub(pose.Normal.Scale(TileThickness - BeadLevel))
	gf, err := pocketFrame(pose, level.Add(pose.Normal.Scale(h)))
	if err != nil {
		return nil, nil, wrap("groove frame", err)
	}
	half := TileHalf + b + 0.05
	rg := TileCornerRadius + b + 0.05
	plate0, gsk, err := prismFrom(ctx, doc, gf, -half, -half, half, half, [4]float64{rg, rg, rg, rg}, 2*h)
	if err != nil {
		return nil, nil, err
	}
	sketches = append(sketches, gsk)
	plate, err := chamferBody(ctx, "pocket groove chamfer", plate0, loopsOfBothCaps(plate0), b+0.35)
	if err != nil {
		return nil, nil, err
	}
	if tool, err = unionBodies(ctx, "pocket groove union", tool, plate); err != nil {
		return nil, nil, err
	}
	return tool, sketches, nil
}

// pocketPoseTransform places the canonical tile in the pocket of a pose.
func pocketPoseTransform(pose pocketPose) (r3.Transform, error) {
	f, err := r3.NewFrame(pose.Center.Sub(pose.Normal.Scale(TileThickness)), pose.U, pose.Normal.Cross(pose.U))
	if err != nil {
		return r3.Transform{}, err
	}
	return r3.FromFrame(f)
}
