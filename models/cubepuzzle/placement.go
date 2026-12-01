package cubepuzzle

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// rotation is a rotation about the origin by the right-hand rule. A zero angle is the identity.
type rotation struct {
	axis    r3.Vec
	degrees float64
}

func rot(x, y, z, degrees float64) rotation {
	return rotation{axis: r3.NewVec(x, y, z), degrees: degrees}
}

var canonicalRotation = rot(0, 0, 1, 0)

// cornerRotations are in the order of cornerTargets.
var cornerRotations = [8]rotation{
	canonicalRotation,  // (-,-,-)
	rot(0, 0, 1, 180),  // (+,+,-)
	rot(0, 1, 0, 180),  // (+,-,+)
	rot(1, 0, 0, 180),  // (-,+,+)
	rot(0, 0, 1, 90),   // (+,-,-)
	rot(0, 0, 1, -90),  // (-,+,-)
	rot(1, 0, -1, 180), // (+,+,+)
	rot(1, 0, 0, -90),  // (-,-,+)
}

// edgeRotations are in the order of edgeTargets.
var edgeRotations = [12]rotation{
	canonicalRotation,  // (0,-,-)
	rot(1, 0, 0, 90),   // (0,+,-)
	rot(1, 0, 0, -90),  // (0,-,+)
	rot(1, 0, 0, 180),  // (0,+,+)
	rot(0, 0, 1, -90),  // (-,0,-)
	rot(0, 0, 1, 90),   // (+,0,-)
	rot(1, 1, 0, 180),  // (-,0,+)
	rot(1, -1, 0, 180), // (+,0,+)
	rot(0, 1, 0, 90),   // (-,-,0)
	rot(0, 1, 0, -90),  // (+,-,0)
	rot(1, 0, 1, 180),  // (-,+,0)
	rot(1, 0, -1, 180), // (+,+,0)
}

// centerRotations are in the order of centerTargets.
var centerRotations = [6]rotation{
	canonicalRotation, // -Z
	rot(1, 0, 0, 180), // +Z
	rot(0, 1, 0, 90),  // -X
	rot(0, 1, 0, -90), // +X
	rot(1, 0, 0, -90), // -Y
	rot(1, 0, 0, 90),  // +Y
}

var cornerTargets = [8]r3.Vec{
	r3.NewVec(-1, -1, -1), r3.NewVec(1, 1, -1), r3.NewVec(1, -1, 1), r3.NewVec(-1, 1, 1),
	r3.NewVec(1, -1, -1), r3.NewVec(-1, 1, -1), r3.NewVec(1, 1, 1), r3.NewVec(-1, -1, 1),
}

var edgeTargets = [12]r3.Vec{
	r3.NewVec(0, -1, -1), r3.NewVec(0, 1, -1), r3.NewVec(0, -1, 1), r3.NewVec(0, 1, 1),
	r3.NewVec(-1, 0, -1), r3.NewVec(1, 0, -1), r3.NewVec(-1, 0, 1), r3.NewVec(1, 0, 1),
	r3.NewVec(-1, -1, 0), r3.NewVec(1, -1, 0), r3.NewVec(-1, 1, 0), r3.NewVec(1, 1, 0),
}

var centerTargets = [6]r3.Vec{
	r3.NewVec(0, 0, -1), r3.NewVec(0, 0, 1), r3.NewVec(-1, 0, 0),
	r3.NewVec(1, 0, 0), r3.NewVec(0, -1, 0), r3.NewVec(0, 1, 0),
}

// rotationTransform returns the rotation about the origin, or the identity for a zero angle.
func rotationTransform(r rotation) (r3.Transform, error) {
	if r.degrees == 0 {
		return r3.Identity(), nil
	}
	return r3.RotationAround(r3.Vec{}, r.axis, units.Degrees(r.degrees))
}

// checkRotations requires each rotation to map its canonical direction onto its target.
func checkRotations() error {
	check := func(kind string, canonical r3.Vec, rotations []rotation, targets []r3.Vec) error {
		for i, r := range rotations {
			t, err := rotationTransform(r)
			if err != nil {
				return fmt.Errorf("cubepuzzle: %s rotation %d: %w", kind, i, err)
			}
			got, want := t.ApplyDir(canonical), targets[i]
			for _, d := range []float64{got.X - want.X, got.Y - want.Y, got.Z - want.Z} {
				if !(math.Abs(d) <= directionTolerance) {
					return fmt.Errorf("cubepuzzle: %s rotation %d maps the canonical direction to %v, want %v",
						kind, i, got, want)
				}
			}
		}
		return nil
	}
	if err := check("corner", r3.NewVec(-1, -1, -1), cornerRotations[:], cornerTargets[:]); err != nil {
		return err
	}
	if err := check("edge", r3.NewVec(0, -1, -1), edgeRotations[:], edgeTargets[:]); err != nil {
		return err
	}
	return check("center", r3.NewVec(0, 0, -1), centerRotations[:], centerTargets[:])
}

// copyRotated returns a copy of src rotated about the origin.
func copyRotated(ctx context.Context, src *decad.Body, r rotation) (*decad.Body, error) {
	if err := checkCtx(ctx, "copy rotated"); err != nil {
		return nil, err
	}
	out, err := decad.Copy(src).Place(decad.CopyRotation{
		Center: r3.Vec{},
		Axis:   r.axis,
		Angle:  units.Degrees(r.degrees),
	}).Do(ctx)
	if err != nil {
		return nil, wrap("copy rotated", err)
	}
	return out, nil
}

// copyTile places the canonical tile on a pocket of a piece turned by r. When last is true it moves the tile itself,
// so that no canonical tile stays live.
func copyTile(ctx context.Context, tile *decad.Body, pose pocketPose, r rotation, last bool) (*decad.Body, error) {
	if err := checkCtx(ctx, "copy tile"); err != nil {
		return nil, err
	}
	t, err := pocketPoseTransform(pose)
	if err != nil {
		return nil, wrap("tile pose", err)
	}
	if r.degrees != 0 {
		turn, err := rotationTransform(r)
		if err != nil {
			return nil, wrap("tile rotation", err)
		}
		if t, err = t.Then(turn); err != nil {
			return nil, wrap("tile placement", err)
		}
	}
	if last {
		return transformBody(ctx, "place last tile", tile, t)
	}
	out, err := decad.Copy(tile).Place(decad.CopyTransform{Transform: t}).Do(ctx)
	if err != nil {
		return nil, wrap("copy tile", err)
	}
	return out, nil
}
