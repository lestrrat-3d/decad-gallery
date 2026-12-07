package main

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func checkRoofWithdrawal(model, id string, step roofAssemblyStep) error {
	if step.offset == (r3.Vec{}) {
		return nil
	}
	want := r3.Vec{Z: 1}
	switch model {
	case "yosemunet":
		switch id {
		case "beam-a":
			want = r3.Vec{Y: 1}
		case "wedge":
			want = r3.Vec{X: -9, Y: -60}
		}
	case "yosemunetwist":
		// The overview lifts the roof group off the frame along the hip bearing's vertical direction.
		if !slices.Contains(step.parts, "hip") {
			switch id {
			case "inner-post":
				want = r3.Vec{X: 2, Y: 2, Z: 1}
			case "hip-key":
				want = r3.Vec{X: -1, Y: 1}
			case "middle-rafter-a", "inner-rafter-a":
				want = r3.Vec{X: -2, Z: -1}
			case "middle-rafter-b", "inner-rafter-b":
				want = r3.Vec{Y: -2, Z: -1}
			}
		}
	}
	actual, _ := step.offset.Normalize()
	direction, _ := want.Normalize()
	if actual.Sub(direction).Len() > 1e-9 {
		return fmt.Errorf("wrong withdrawal direction: offset %v must follow %v", step.offset, want)
	}
	return nil
}

func requireRoofGuideSeats(t *testing.T, view roofExplosion, scene solidlens.Scene, meshes map[string]*decad.MeshSurface) {
	t.Helper()
	offsets := view.offsets()
	drawn := make([]solidlens.TriangleSource, 0, len(scene.Models))
	for _, model := range scene.Models {
		drawn = append(drawn, model.Mesh)
	}
	for _, joint := range view.joints {
		require.Contains(t, offsets, joint.part)
		require.Contains(t, offsets, joint.seat)
		require.NoError(t, checkRoofGuideJoint(joint, meshes))
		at := joint.seatPoint.Add(offsets[joint.seat])
		require.True(t, slices.ContainsFunc(scene.Lines, func(line solidlens.Line) bool {
			return len(line.Points) == 2 && r3.Vec(line.Points[0]).Sub(at).Len() < .01
		}), "%s guide must reach its %s seat in the rendered scene", joint.part, joint.seat)
		require.False(t, anchorHidden(r3.Vec(scene.Camera.Position), at, drawn),
			"%s guide ends behind timber at the %s seat", joint.part, joint.seat)
	}
}

func checkRoofGuideJoint(joint roofJointGuide, meshes map[string]*decad.MeshSurface) error {
	for _, endpoint := range []struct {
		part, role string
		at         r3.Vec
	}{
		{joint.seat, "receiving timber", joint.seatPoint},
		{joint.part, "moving timber", joint.partPoint},
	} {
		reading, err := meshes[endpoint.part].DistanceToPoint(context.Background(), endpoint.at)
		if err != nil {
			return err
		}
		if distance := reading.MeshDistance.Value.Base(); distance > .05 {
			return fmt.Errorf("%s guide end is %.2f mm off the %s %s", joint.part, distance, endpoint.role, endpoint.part)
		}
	}
	// The contact points may straddle the fit clearance or the edge of a pocket.
	// The same points must be close together when the timbers are seated.
	if gap := joint.seatPoint.Sub(joint.partPoint).Len(); gap > .75 {
		return fmt.Errorf("%s and %s guide ends do not meet at the joint: %.2f mm apart", joint.part, joint.seat, gap)
	}
	return nil
}

func requireVisibleMiddleJoint(t *testing.T, view string, layout roofExplosion, scene solidlens.Scene,
	meshes map[string]*decad.MeshSurface,
) {
	t.Helper()
	// This point lies on the pitched floor, 12 mm behind the opening at station 207.
	mortise := r3.Vec{X: 155, Y: 207, Z: 247.22}
	// The tenon's upper face is one half-section above the pitched underside.
	tenon := r3.Vec{X: 166, Y: 207, Z: 283.75}
	rafter := "middle-rafter-a"
	switch view {
	case "exploded":
		requireRoofGuide(t, layout, "hip-key", "inner-post")
		return
	case "exploded-rafters":
		requireRoofGuide(t, layout, "middle-rafter-a", "beam-a")
		requireRoofGuide(t, layout, "middle-rafter-b", "beam-b")
		return
	case "exploded-rafters-near":
	case "exploded-rafters-opposite":
		mortise.X, mortise.Y = mortise.Y, mortise.X
		tenon.X, tenon.Y = tenon.Y, tenon.X
		rafter = "middle-rafter-b"
	default:
		return
	}
	requireRoofGuide(t, layout, rafter, "hip")
	var drawn []solidlens.TriangleSource
	for _, model := range scene.Models {
		drawn = append(drawn, model.Mesh)
	}
	offsets := layout.offsets()
	for _, witness := range []struct {
		part, feature string
		at            r3.Vec
	}{
		{"hip", "mortise floor", mortise},
		{rafter, "tenon top", tenon},
	} {
		reading, err := meshes[witness.part].DistanceToPoint(t.Context(), witness.at)
		require.NoError(t, err)
		require.Less(t, reading.MeshDistance.Value.Base(), .05, "witness must lie on the %s", witness.feature)
		at := witness.at.Add(offsets[witness.part])
		require.False(t, anchorHidden(r3.Vec(scene.Camera.Position), at, drawn), "the %s must be visible", witness.feature)
	}
}

func requireRoofGuide(t *testing.T, layout roofExplosion, part, seat string) {
	t.Helper()
	require.True(t, slices.ContainsFunc(layout.joints, func(joint roofJointGuide) bool {
		return joint.part == part && joint.seat == seat
	}), "%s needs a guide to %s", part, seat)
}

func roofInsertionClear(moving, fixed *decad.MeshSurface, offset r3.Vec, lo, hi float64) error {
	mid := (lo + hi) / 2
	shift, err := r3.Translation(offset.Scale(mid))
	if err != nil {
		return err
	}
	shifted, err := moving.Transformed(context.Background(), shift)
	if err != nil {
		return err
	}

	// Every point moves at most half the interval length from the midpoint.
	// A greater boundary clearance rules out a crossing anywhere in the interval.
	reach := offset.Len() * (hi - lo) / 2
	clear, err := shifted.ProveFartherThan(context.Background(), fixed, units.Millimeters(reach))
	if clear || err != nil {
		return err
	}
	if reach <= .01 {
		return fmt.Errorf("could not certify clearance at %.3f mm from the seat", mid*offset.Len())
	}
	if err := roofInsertionClear(moving, fixed, offset, lo, mid); err != nil {
		return err
	}
	return roofInsertionClear(moving, fixed, offset, mid, hi)
}
