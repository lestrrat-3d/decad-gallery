package beartrap

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/units"
)

func roundArmRoots(ctx context.Context, jaw *decad.Body) (*decad.Body, error) {
	const radius = 1.5 // Half the 3 mm arm thickness.
	var roots *decad.EdgeQuery
	for _, edge := range jaw.Edges() {
		if edge.Start() == nil || edge.End() == nil || !joinsArmToJawWall(edge) {
			continue
		}
		start := decad.EndpointAt(edge.Start().Position().Value)
		end := decad.EndpointAt(edge.End().Position().Value)
		if roots == nil {
			roots = decad.Edges(start, end)
		} else {
			roots = roots.Or(start, end)
		}
	}
	if roots == nil {
		return nil, fmt.Errorf("no jaw arm side roots found")
	}
	// The union splits the two roots into three plane-cylinder and two cylinder-cylinder edges.
	rounded, err := decad.Fillet(jaw, roots.Exactly(5), units.Millimeters(radius)).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("round both jaw arm side roots to R%g: %w", radius, err)
	}
	return rounded, nil
}

func joinsArmToJawWall(edge *decad.Edge) bool {
	var jawWall, armWall bool
	for _, face := range edge.Faces() {
		switch surface := face.Surface().(type) {
		case decad.Cylinder:
			jawWall = jawWall || math.Abs(surface.Axis.Z) == 1
			armWall = armWall || math.Abs(surface.Axis.Y) == 1
		case decad.Plane:
			normal := surface.Frame.N()
			armWall = armWall || (normal.Y == 0 && normal.X != 0 && normal.Z != 0)
		}
	}
	return jawWall && armWall
}
