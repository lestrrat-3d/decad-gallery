package main

import (
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/r3"
)

func roofInsertionClear(moving *decad.Mesh, fixed meshgap.Mesh, offset r3.Vec, lo, hi float64) error {
	mid := (lo + hi) / 2
	shift := offset.Scale(mid)
	vertices := moving.Vertices()
	shifted := make([]r3.Vec, len(vertices))
	for i, v := range vertices {
		shifted[i] = v.Add(shift)
	}
	mesh, err := meshgap.New(shifted, moving.Triangles(), moving.Bound().Base())
	if err != nil {
		return err
	}

	// Every point moves at most half the interval length from the midpoint.
	// A greater boundary clearance rules out a crossing anywhere in the interval.
	reach := offset.Len() * (hi - lo) / 2
	clear, err := mesh.ExceedsClearance(fixed, reach)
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
