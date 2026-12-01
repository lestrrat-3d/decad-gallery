package cubepuzzle

import (
	"context"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// rotation turns a canonical body about the line through the origin along axis, by degrees, right-handed.
type rotation struct {
	axis    r3.Vec
	degrees float64
}

var canonicalRotation = rotation{axis: r3.Vec{Z: 1}}

// cornerRotations place the canonical corner at (-,-,-) onto each corner octant, in the order of cornerTargets.
var cornerRotations = [8]rotation{
	canonicalRotation,                         // (-,-,-)
	{axis: r3.Vec{Z: 1}, degrees: 180},        // (+,+,-)
	{axis: r3.Vec{Y: 1}, degrees: 180},        // (+,-,+)
	{axis: r3.Vec{X: 1}, degrees: 180},        // (-,+,+)
	{axis: r3.Vec{Z: 1}, degrees: 90},         // (+,-,-)
	{axis: r3.Vec{Z: 1}, degrees: -90},        // (-,+,-)
	{axis: r3.Vec{X: 1, Z: -1}, degrees: 180}, // (+,+,+)
	{axis: r3.Vec{X: 1}, degrees: -90},        // (-,-,+)
}

// edgeRotations place the canonical edge along X at (0,-,-) onto each edge, in the order of edgeTargets.
var edgeRotations = [12]rotation{
	canonicalRotation,                         // (0,-,-)
	{axis: r3.Vec{X: 1}, degrees: 90},         // (0,+,-)
	{axis: r3.Vec{X: 1}, degrees: -90},        // (0,-,+)
	{axis: r3.Vec{X: 1}, degrees: 180},        // (0,+,+)
	{axis: r3.Vec{Z: 1}, degrees: -90},        // (-,0,-)
	{axis: r3.Vec{Z: 1}, degrees: 90},         // (+,0,-)
	{axis: r3.Vec{X: 1, Y: 1}, degrees: 180},  // (-,0,+)
	{axis: r3.Vec{X: 1, Y: -1}, degrees: 180}, // (+,0,+)
	{axis: r3.Vec{Y: 1}, degrees: 90},         // (-,-,0)
	{axis: r3.Vec{Y: 1}, degrees: -90},        // (+,-,0)
	{axis: r3.Vec{X: 1, Z: 1}, degrees: 180},  // (-,+,0)
	{axis: r3.Vec{X: 1, Z: -1}, degrees: 180}, // (+,+,0)
}

// centerRotations place the canonical center on -Z onto each center axis, in the order of centerTargets.
var centerRotations = [6]rotation{
	canonicalRotation,                  // -Z
	{axis: r3.Vec{X: 1}, degrees: 180}, // +Z
	{axis: r3.Vec{Y: 1}, degrees: 90},  // -X
	{axis: r3.Vec{Y: 1}, degrees: -90}, // +X
	{axis: r3.Vec{X: 1}, degrees: -90}, // -Y
	{axis: r3.Vec{X: 1}, degrees: 90},  // +Y
}

// cornerTargets are the corner sign vectors in table order.
var cornerTargets = [8]r3.Vec{
	{X: -1, Y: -1, Z: -1}, {X: 1, Y: 1, Z: -1}, {X: 1, Y: -1, Z: 1}, {X: -1, Y: 1, Z: 1},
	{X: 1, Y: -1, Z: -1}, {X: -1, Y: 1, Z: -1}, {X: 1, Y: 1, Z: 1}, {X: -1, Y: -1, Z: 1},
}

// edgeTargets are the edge directions in table order.
var edgeTargets = [12]r3.Vec{
	{Y: -1, Z: -1}, {Y: 1, Z: -1}, {Y: -1, Z: 1}, {Y: 1, Z: 1},
	{X: -1, Z: -1}, {X: 1, Z: -1}, {X: -1, Z: 1}, {X: 1, Z: 1},
	{X: -1, Y: -1}, {X: 1, Y: -1}, {X: -1, Y: 1}, {X: 1, Y: 1},
}

// centerTargets are the center axes in table order: -Z, +Z, -X, +X, -Y, +Y.
var centerTargets = [6]r3.Vec{{Z: -1}, {Z: 1}, {X: -1}, {X: 1}, {Y: -1}, {Y: 1}}

// rotationTransform returns the rotation about the origin, and the identity for a zero angle.
func rotationTransform(r rotation) (r3.Transform, error) {
	if r.degrees == 0 {
		return r3.Identity(), nil
	}
	t, err := r3.RotationAround(r3.Vec{}, r.axis, units.Degrees(r.degrees))
	if err != nil {
		return r3.Transform{}, fmt.Errorf("create rotation: %w", err)
	}
	return t, nil
}

// copyRotated copies src and rotates the copy by r. The source stays live.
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

// copyTile places the canonical tile on a pocket of a piece that is rotated by r. When last is true the canonical tile
// itself is moved, so that no stray canonical tile stays live.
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
	if last {
		body, err := decad.Transform(tile, t).Do(ctx)
		if err != nil {
			return nil, fmt.Errorf("move tile: %w", err)
		}
		return body, nil
	}
	body, err := decad.Copy(tile).Place(decad.CopyTransform{Transform: t}).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("copy tile: %w", err)
	}
	return body, nil
}
