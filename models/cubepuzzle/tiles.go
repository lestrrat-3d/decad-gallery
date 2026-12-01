package cubepuzzle

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// pocketPose is the pose of a tile pocket: its center on the face, the outward face normal and the direction U across
// the face. The face's second direction is Normal x U.
type pocketPose struct{ Center, Normal, U r3.Vec }

// Chamfer and offset constants of the tile, its bead and the pocket's groove, in millimeters.
const (
	// tileFlank is the height of the bead plate's caps above its center, beyond the bead height itself.
	tileFlank = 0.35
	// beadCap is the extra cap height of the bead: the 0.05 flat band plus the 0.3 chamfer margin.
	beadCap = 0.05 + 0.3
	// grooveCap is the extra cap height of the groove: the bead grown by 0.05 along every normal.
	grooveCap = 0.4207
	// pocketStock is the reach of a pocket tool above the face it opens.
	pocketStock = 1.0
	// grooveChamfer is the extra chamfer of the groove plate beyond the bead height.
	grooveChamfer = 0.35
)

// cornerPoses are the pockets of the canonical corner: faces x, y and z = -28.5.
var cornerPoses = []pocketPose{
	{Center: v3(-HalfSize, -19.25, -19.25), Normal: v3(-1, 0, 0), U: v3(0, 1, 0)},
	{Center: v3(-19.25, -HalfSize, -19.25), Normal: v3(0, -1, 0), U: v3(1, 0, 0)},
	{Center: v3(-19.25, -19.25, -HalfSize), Normal: v3(0, 0, -1), U: v3(1, 0, 0)},
}

// edgePoses are the pockets of the canonical edge: faces z = -28.5 and y = -28.5.
var edgePoses = []pocketPose{
	{Center: v3(0, -19.125, -HalfSize), Normal: v3(0, 0, -1), U: v3(1, 0, 0)},
	{Center: v3(0, -HalfSize, -19.125), Normal: v3(0, -1, 0), U: v3(1, 0, 0)},
}

// centerPoses is the pocket of the canonical center: face z = -28.5.
var centerPoses = []pocketPose{
	{Center: v3(0, 0, -HalfSize), Normal: v3(0, 0, -1), U: v3(1, 0, 0)},
}

// bothCaps selects the outer loops of both caps of the extrude b.
func bothCaps(b *decad.Body) *decad.EdgeQuery {
	return decad.Edges(decad.OuterLoopOf(decad.CapStart(b))).Or(decad.OuterLoopOf(decad.CapEnd(b)))
}

// plate extrudes the rounded square of the given half width and corner radius from the plane at f, chamfers both
// cap loops by chamfer and returns the plate.
func plate(ctx context.Context, doc *decad.Document, f r3.Frame, half, corner, height, chamfer float64) (*decad.Body,
	*sketch.Sketch, error) {
	b, sk, err := prismFrom(ctx, doc, f, -half, -half, half, half, [4]float64{corner, corner, corner, corner}, height)
	if err != nil {
		return nil, nil, err
	}
	out, err := decad.Chamfer(b, bothCaps(b), mm(chamfer)).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("chamfer plate: %w", err)
	}
	return out, sk, nil
}

// tileBody builds the canonical tile: the floor-facing face on z = 0 and the visible face on z = 2.0, the
// visible-face loop chamfered, with the snap bead when TileBead is positive.
func tileBody(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error) {
	f, err := frameAt(r3.Vec{})
	if err != nil {
		return nil, nil, wrap("tile frame", err)
	}
	r := TileCornerRadius
	b0, sk, err := prismFrom(ctx, doc, f, -TileHalf, -TileHalf, TileHalf, TileHalf, [4]float64{r, r, r, r}, TileThickness)
	if err != nil {
		return nil, nil, wrap("tile prism", err)
	}
	sketches := []*sketch.Sketch{sk}
	tile, err := decad.Chamfer(b0, decad.Edges(decad.OuterLoopOf(decad.CapEnd(b0))), mm(TileTopChamfer)).Do(ctx)
	if err != nil {
		return nil, nil, wrap("tile top chamfer", err)
	}
	b := p.TileBead
	if !(b > 0) {
		return tile, sketches, nil
	}
	pf, err := frameAt(r3.Vec{Z: BeadLevel - (b + tileFlank)})
	if err != nil {
		return nil, nil, wrap("bead frame", err)
	}
	bead, bsk, err := plate(ctx, doc, pf, TileHalf+b, TileCornerRadius+b, 2*(b+tileFlank), b+0.3)
	if err != nil {
		return nil, nil, wrap("bead plate", err)
	}
	sketches = append(sketches, bsk)
	out, err := decad.Union(tile, bead).Do(ctx)
	if err != nil {
		return nil, nil, wrap("join tile and bead", err)
	}
	return out, sketches, nil
}

// poseFrame returns the frame at origin with U = pose.U and V = -(Normal x U), whose normal is -Normal.
func poseFrame(origin r3.Vec, pose pocketPose) (r3.Frame, error) {
	return r3.NewFrame(origin, pose.U, pose.Normal.Cross(pose.U).Scale(-1))
}

// pocketTool builds the cutter of one tile pocket: the rounded square offset by 0.05 from 1.0 above the face to
// PocketDepth below it, with the groove plate when TileBead is positive.
func pocketTool(ctx context.Context, doc *decad.Document, p Params, pose pocketPose) (*decad.Body, []*sketch.Sketch,
	error) {
	f, err := poseFrame(pose.Center.Add(pose.Normal.Scale(pocketStock)), pose)
	if err != nil {
		return nil, nil, wrap("pocket frame", err)
	}
	r := PocketCornerRadius
	tool, sk, err := prismFrom(ctx, doc, f, -PocketHalf, -PocketHalf, PocketHalf, PocketHalf,
		[4]float64{r, r, r, r}, pocketStock+PocketDepth)
	if err != nil {
		return nil, nil, wrap("pocket tool", err)
	}
	sketches := []*sketch.Sketch{sk}
	b := p.TileBead
	if !(b > 0) {
		return tool, sketches, nil
	}
	// The groove is centered BeadLevel above the pocket floor plus 0.05, which lies TileThickness - BeadLevel below the
	// face. Its plate starts on the outer cap and runs into the part.
	mid := pose.Center.Sub(pose.Normal.Scale(TileThickness - BeadLevel))
	gf, err := poseFrame(mid.Add(pose.Normal.Scale(b+grooveCap)), pose)
	if err != nil {
		return nil, nil, wrap("groove frame", err)
	}
	groove, gsk, err := plate(ctx, doc, gf, TileHalf+b+0.05, TileCornerRadius+b+0.05, 2*(b+grooveCap), b+grooveChamfer)
	if err != nil {
		return nil, nil, wrap("groove plate", err)
	}
	sketches = append(sketches, gsk)
	out, err := decad.Union(tool, groove).Do(ctx)
	if err != nil {
		return nil, nil, wrap("join pocket and groove", err)
	}
	return out, sketches, nil
}

// pocketPoseTransform returns the transform that places the canonical tile in the pocket of pose: the tile's
// floor-facing face lands TileThickness below the face center and its normal on the face normal.
func pocketPoseTransform(pose pocketPose) (r3.Transform, error) {
	f, err := r3.NewFrame(pose.Center.Sub(pose.Normal.Scale(TileThickness)), pose.U, pose.Normal.Cross(pose.U))
	if err != nil {
		return r3.Transform{}, fmt.Errorf("pocket pose frame: %w", err)
	}
	t, err := r3.FromFrame(f)
	if err != nil {
		return r3.Transform{}, fmt.Errorf("pocket pose transform: %w", err)
	}
	return t, nil
}

// cutPockets cuts a fresh pocket tool for each pose from body, one at a time.
func cutPockets(ctx context.Context, doc *decad.Document, p Params, body *decad.Body, poses []pocketPose) (
	*decad.Body, []*sketch.Sketch, error) {
	var sketches []*sketch.Sketch
	for i, pose := range poses {
		if err := checkCtx(ctx, "before pocket"); err != nil {
			return nil, nil, err
		}
		tool, sks, err := pocketTool(ctx, doc, p, pose)
		if err != nil {
			return nil, nil, wrap(fmt.Sprintf("pocket %d tool", i), err)
		}
		sketches = append(sketches, sks...)
		if body, err = decad.Cut(body, tool).Do(ctx); err != nil {
			return nil, nil, wrap(fmt.Sprintf("cut pocket %d", i), err)
		}
	}
	return body, sketches, nil
}
