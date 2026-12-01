package cubepuzzle

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// rotation is a turn about the origin by the right-hand rule. A zero angle is the identity.
type rotation struct {
	axis    r3.Vec
	degrees float64
}

func v3(x, y, z float64) r3.Vec { return r3.Vec{X: x, Y: y, Z: z} }

// canonical is the identity row.
var canonical = rotation{axis: v3(0, 0, 1)}

// cornerRotations maps the canonical (-,-,-) corner onto each position, in placement order.
var cornerRotations = [8]rotation{
	canonical,           // (-,-,-)
	{v3(0, 0, 1), 180},  // (+,+,-)
	{v3(0, 1, 0), 180},  // (+,-,+)
	{v3(1, 0, 0), 180},  // (-,+,+)
	{v3(0, 0, 1), 90},   // (+,-,-)
	{v3(0, 0, 1), -90},  // (-,+,-)
	{v3(1, 0, -1), 180}, // (+,+,+)
	{v3(1, 0, 0), -90},  // (-,-,+)
}

// edgeRotations maps the canonical (0,-,-) edge onto each position, in placement order.
var edgeRotations = [12]rotation{
	canonical,           // (0,-,-)
	{v3(1, 0, 0), 90},   // (0,+,-)
	{v3(1, 0, 0), -90},  // (0,-,+)
	{v3(1, 0, 0), 180},  // (0,+,+)
	{v3(0, 0, 1), -90},  // (-,0,-)
	{v3(0, 0, 1), 90},   // (+,0,-)
	{v3(1, 1, 0), 180},  // (-,0,+)
	{v3(1, -1, 0), 180}, // (+,0,+)
	{v3(0, 1, 0), 90},   // (-,-,0)
	{v3(0, 1, 0), -90},  // (+,-,0)
	{v3(1, 0, 1), 180},  // (-,+,0)
	{v3(1, 0, -1), 180}, // (+,+,0)
}

// centerRotations maps the canonical -Z center onto each position, in placement order.
var centerRotations = [6]rotation{
	canonical,          // -Z
	{v3(1, 0, 0), 180}, // +Z
	{v3(0, 1, 0), 90},  // -X
	{v3(0, 1, 0), -90}, // +X
	{v3(1, 0, 0), -90}, // -Y
	{v3(1, 0, 0), 90},  // +Y
}

var cornerTargets = [8]r3.Vec{
	v3(-1, -1, -1), v3(1, 1, -1), v3(1, -1, 1), v3(-1, 1, 1), v3(1, -1, -1), v3(-1, 1, -1), v3(1, 1, 1), v3(-1, -1, 1),
}

var edgeTargets = [12]r3.Vec{
	v3(0, -1, -1), v3(0, 1, -1), v3(0, -1, 1), v3(0, 1, 1), v3(-1, 0, -1), v3(1, 0, -1),
	v3(-1, 0, 1), v3(1, 0, 1), v3(-1, -1, 0), v3(1, -1, 0), v3(-1, 1, 0), v3(1, 1, 0),
}

var centerTargets = [6]r3.Vec{
	v3(0, 0, -1), v3(0, 0, 1), v3(-1, 0, 0), v3(1, 0, 0), v3(0, -1, 0), v3(0, 1, 0),
}

// Canonical directions of the three piece kinds.
var (
	canonicalCorner = v3(-1, -1, -1)
	canonicalEdge   = v3(0, -1, -1)
	canonicalCenter = v3(0, 0, -1)
)

// rotationTolerance is how far a rotated canonical direction may stray from its target.
const rotationTolerance = 1e-12

// rotationTransform returns the transform of r, and the identity for a zero angle.
func rotationTransform(r rotation) (r3.Transform, error) {
	if r.degrees == 0 {
		return r3.Identity(), nil
	}
	t, err := r3.RotationAround(r3.Vec{}, r.axis, units.Degrees(r.degrees))
	if err != nil {
		return r3.Transform{}, fmt.Errorf("rotation about %v by %g degrees: %w", r.axis, r.degrees, err)
	}
	return t, nil
}

// checkRotation requires every row of rows to map from onto the matching target within rotationTolerance.
func checkRotation(kind string, from r3.Vec, rows []rotation, targets []r3.Vec) error {
	for i, r := range rows {
		t, err := rotationTransform(r)
		if err != nil {
			return fmt.Errorf("cubepuzzle: %s rotation %d: %w", kind, i, err)
		}
		got := t.ApplyDir(from)
		want := targets[i]
		if math.Abs(got.X-want.X) > rotationTolerance || math.Abs(got.Y-want.Y) > rotationTolerance ||
			math.Abs(got.Z-want.Z) > rotationTolerance {
			return fmt.Errorf("cubepuzzle: %s rotation %d does not map the canonical direction onto its target", kind, i)
		}
	}
	return nil
}

// checkRotations asserts that every rotation table row maps its canonical direction onto its target.
func checkRotations() error {
	if err := checkRotation("corner", canonicalCorner, cornerRotations[:], cornerTargets[:]); err != nil {
		return err
	}
	if err := checkRotation("edge", canonicalEdge, edgeRotations[:], edgeTargets[:]); err != nil {
		return err
	}
	return checkRotation("center", canonicalCenter, centerRotations[:], centerTargets[:])
}

// copyRotated copies src rotated by r about the origin and leaves src live.
func copyRotated(ctx context.Context, src *decad.Body, r rotation) (*decad.Body, error) {
	body, err := decad.Copy(src).Place(decad.CopyRotation{
		Center: r3.Vec{},
		Axis:   r.axis,
		Angle:  units.Degrees(r.degrees),
	}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("copy rotated: %w", err)
	}
	return body, nil
}

// copyTile places the canonical tile on a pocket of a piece that is rotated by r. When last is true the canonical
// tile is moved itself, so that no stray canonical tile stays live.
func copyTile(ctx context.Context, tile *decad.Body, pose pocketPose, r rotation, last bool) (*decad.Body, error) {
	t, err := pocketPoseTransform(pose)
	if err != nil {
		return nil, err
	}
	if r.degrees != 0 {
		rot, err := rotationTransform(r)
		if err != nil {
			return nil, err
		}
		if t, err = t.Then(rot); err != nil {
			return nil, fmt.Errorf("compose tile placement: %w", err)
		}
	}
	var body *decad.Body
	if last {
		body, err = decad.Transform(tile, t).Do(ctx)
	} else {
		body, err = decad.Copy(tile).Place(decad.CopyTransform{Transform: t}).Do(ctx)
	}
	if err != nil {
		return nil, fmt.Errorf("place tile: %w", err)
	}
	return body, nil
}
