package cubepuzzle

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// Bead and groove plate dimensions: the plate caps lie this far past the V ridge's flat band.
const (
	beadCapMargin    = 0.35   // bead plate cap height beyond the bead: 0.05 band plus 0.3
	beadChamferExtra = 0.3    // bead plate chamfer beyond the bead height
	grooveCapMargin  = 0.4207 // groove plate cap height beyond the bead: 0.1207 plus 0.3
	grooveChamfer    = 0.35   // groove plate chamfer beyond the bead height
	grooveGrowth     = 0.05   // how far the groove grows the bead along every normal
	pocketStock      = 1.0    // how far the pocket tool starts above the face
)

// pocketPose places a tile pocket on a face: its center on the face, the outward face normal and the direction U
// across the face. V is Normal x U.
type pocketPose struct{ Center, Normal, U r3.Vec }

// cornerPoses are the pockets of the canonical corner, in the order of Piece.Tiles.
var cornerPoses = []pocketPose{
	{Center: r3.Vec{X: -28.5, Y: -19.25, Z: -19.25}, Normal: r3.Vec{X: -1}, U: r3.Vec{Y: 1}},
	{Center: r3.Vec{X: -19.25, Y: -28.5, Z: -19.25}, Normal: r3.Vec{Y: -1}, U: r3.Vec{X: 1}},
	{Center: r3.Vec{X: -19.25, Y: -19.25, Z: -28.5}, Normal: r3.Vec{Z: -1}, U: r3.Vec{X: 1}},
}

// edgePoses are the pockets of the canonical edge, in the order of Piece.Tiles.
var edgePoses = []pocketPose{
	{Center: r3.Vec{Y: -19.125, Z: -28.5}, Normal: r3.Vec{Z: -1}, U: r3.Vec{X: 1}},
	{Center: r3.Vec{Y: -28.5, Z: -19.125}, Normal: r3.Vec{Y: -1}, U: r3.Vec{X: 1}},
}

// centerPoses is the pocket of the canonical center.
var centerPoses = []pocketPose{
	{Center: r3.Vec{Z: -28.5}, Normal: r3.Vec{Z: -1}, U: r3.Vec{X: 1}},
}

// tileBody builds the canonical tile: the rounded square L extruded 2.0 along +z from the plane z = 0, with the
// visible-face loop chamfered, and with the snap bead plate unioned when TileBead is above zero.
func tileBody(ctx context.Context, doc *decad.Document, p Params) (*decad.Body, []*sketch.Sketch, error) {
	if err := checkCtx(ctx, "tile"); err != nil {
		return nil, nil, err
	}
	f, err := standardFrame(r3.Vec{})
	if err != nil {
		return nil, nil, wrap("tile frame", err)
	}
	h, r := TileHalf, TileCornerRadius
	b0, sk, err := prismFrom(ctx, doc, f, -h, -h, h, h, [4]float64{r, r, r, r}, TileThickness)
	if err != nil {
		return nil, nil, wrap("tile prism", err)
	}
	sks := []*sketch.Sketch{sk}
	tile, err := decad.Chamfer(b0, decad.Edges(decad.OuterLoopOf(decad.CapEnd(b0))), mm(TileTopChamfer)).Do(ctx)
	if err != nil {
		return nil, nil, wrap("tile top chamfer", err)
	}
	b := p.TileBead
	if b <= 0 {
		return tile, sks, nil
	}
	pf, err := standardFrame(r3.Vec{Z: BeadLevel - (b + beadCapMargin)})
	if err != nil {
		return nil, nil, wrap("bead frame", err)
	}
	pw, pr := h+b, r+b
	plate, psk, err := prismFrom(ctx, doc, pf, -pw, -pw, pw, pw, [4]float64{pr, pr, pr, pr}, 2*(b+beadCapMargin))
	if err != nil {
		return nil, nil, wrap("bead plate", err)
	}
	sks = append(sks, psk)
	plate, err = chamferBothCaps(ctx, plate, b+beadChamferExtra)
	if err != nil {
		return nil, nil, wrap("bead plate chamfer", err)
	}
	joined, err := decad.Union(tile, plate).Do(ctx)
	if err != nil {
		return nil, nil, wrap("bead union", err)
	}
	return joined, sks, nil
}

// chamferBothCaps chamfers the outer loops of both caps of an extrude body in one call.
func chamferBothCaps(ctx context.Context, b *decad.Body, leg float64) (*decad.Body, error) {
	loops := decad.Edges(decad.OuterLoopOf(decad.CapStart(b))).Or(decad.OuterLoopOf(decad.CapEnd(b)))
	return decad.Chamfer(b, loops, mm(leg)).Do(ctx)
}

// pocketFrame is the frame of a pocket tool sketch at offset along the face normal from the face center: U across the
// face, V = -(Normal x U), so that the frame's normal points into the part.
func pocketFrame(pose pocketPose, offset float64) (r3.Frame, error) {
	origin := pose.Center.Add(pose.Normal.Scale(offset))
	f, err := r3.NewFrame(origin, pose.U, pose.Normal.Cross(pose.U).Scale(-1))
	if err != nil {
		return r3.Frame{}, fmt.Errorf("create pocket frame: %w", err)
	}
	return f, nil
}

// pocketTool builds the cutter of a tile pocket: the rounded square L offset by 0.05, from 1.0 above the face to the
// pocket depth below it, with the groove plate unioned when TileBead is above zero.
func pocketTool(ctx context.Context, doc *decad.Document, p Params, pose pocketPose) (*decad.Body, []*sketch.Sketch,
	error) {
	if err := checkCtx(ctx, "pocket tool"); err != nil {
		return nil, nil, err
	}
	f, err := pocketFrame(pose, pocketStock)
	if err != nil {
		return nil, nil, wrap("pocket frame", err)
	}
	h, r := PocketHalf, PocketCornerRadius
	tool, sk, err := prismFrom(ctx, doc, f, -h, -h, h, h, [4]float64{r, r, r, r}, pocketStock+PocketDepth)
	if err != nil {
		return nil, nil, wrap("pocket prism", err)
	}
	sks := []*sketch.Sketch{sk}
	b := p.TileBead
	if b <= 0 {
		return tool, sks, nil
	}
	capH := b + grooveCapMargin
	gf, err := pocketFrame(pose, -(TileThickness-BeadLevel)+capH)
	if err != nil {
		return nil, nil, wrap("groove frame", err)
	}
	gw, gr := TileHalf+b+grooveGrowth, TileCornerRadius+b+grooveGrowth
	plate, gsk, err := prismFrom(ctx, doc, gf, -gw, -gw, gw, gw, [4]float64{gr, gr, gr, gr}, 2*capH)
	if err != nil {
		return nil, nil, wrap("groove plate", err)
	}
	sks = append(sks, gsk)
	plate, err = chamferBothCaps(ctx, plate, b+grooveChamfer)
	if err != nil {
		return nil, nil, wrap("groove plate chamfer", err)
	}
	joined, err := decad.Union(tool, plate).Do(ctx)
	if err != nil {
		return nil, nil, wrap("groove union", err)
	}
	return joined, sks, nil
}

// pocketPoseTransform returns the transform that places the canonical tile, whose floor-facing face lies on z = 0,
// in its pocket: the frame origin lies at the tile's floor-facing face and the frame's normal is the face normal.
func pocketPoseTransform(pose pocketPose) (r3.Transform, error) {
	origin := pose.Center.Sub(pose.Normal.Scale(TileThickness))
	f, err := r3.NewFrame(origin, pose.U, pose.Normal.Cross(pose.U))
	if err != nil {
		return r3.Transform{}, fmt.Errorf("create tile frame: %w", err)
	}
	t, err := r3.FromFrame(f)
	if err != nil {
		return r3.Transform{}, fmt.Errorf("create tile transform: %w", err)
	}
	return t, nil
}

// cutPockets cuts one fresh pocket tool per pose from body and collects the tool sketches. The piece names the
// piece in errors.
func cutPockets(ctx context.Context, doc *decad.Document, p Params, piece string, body *decad.Body,
	poses []pocketPose, sks []*sketch.Sketch) (*decad.Body, []*sketch.Sketch, error) {
	for i, pose := range poses {
		tool, tsks, err := pocketTool(ctx, doc, p, pose)
		if err != nil {
			return nil, nil, wrap(fmt.Sprintf("%s pocket %d tool", piece, i), err)
		}
		sks = append(sks, tsks...)
		if body, err = decad.Cut(body, tool).Do(ctx); err != nil {
			return nil, nil, wrap(fmt.Sprintf("%s cut pocket %d", piece, i), err)
		}
	}
	return body, sks, nil
}
