package yosemunetwist

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
)

type hipArmFit struct {
	hip  *decad.Body
	arms [2]*decad.Body
}

func (b *builder) fitHipArms(hip *decad.Body, rafterDrop, gap, station, outboard, housing float64) (hipArmFit, error) {
	var result hipArmFit
	if hip == nil {
		return result, fmt.Errorf("fit hip arms: hip is nil")
	}
	if !(gap > 0 && housing > gap && housing < 27) || math.IsNaN(gap+housing+rafterDrop+station+outboard) ||
		math.IsInf(gap+housing+rafterDrop+station+outboard, 0) || !(outboard > 0) {
		return result, fmt.Errorf("fit hip arms: invalid dimensions or housing depth; require gap < housing < 27 mm")
	}
	result.hip = hip
	for i, risesX := range []bool{true, false} {
		rafter := yosemune.JackRafter{
			Station: station, Drop: rafterDrop, Outboard: outboard,
			Clearance: gap, RisesX: risesX,
		}
		cutHip, arm, err := b.fitHipArm(result.hip, rafter, housing)
		if err != nil {
			return hipArmFit{}, fmt.Errorf("fit %s-rising hip arm: %w", map[bool]string{true: "X", false: "Y"}[risesX], err)
		}
		result.hip = cutHip
		result.arms[i] = arm
	}
	return result, nil
}

func (b *builder) fitHipArm(hip *decad.Body, r yosemune.JackRafter, housing float64) (*decad.Body, *decad.Body, error) {
	return b.fitHipArmBands(hip, r, housing, housing)
}

func (b *builder) fitHipArmBands(hip *decad.Body, r yosemune.JackRafter, lowerDepth, upperDepth float64) (*decad.Body, *decad.Body, error) {
	if hip == nil {
		return nil, nil, fmt.Errorf("fit hip arm bands: hip is nil")
	}
	if !(lowerDepth > r.Clearance && upperDepth > r.Clearance && lowerDepth < 27 && upperDepth < 27) ||
		!(r.Outboard > 0) || math.IsNaN(lowerDepth+upperDepth+r.Clearance+r.Outboard+r.Station+r.Drop) ||
		math.IsInf(lowerDepth+upperDepth+r.Clearance+r.Outboard+r.Station+r.Drop, 0) {
		return nil, nil, fmt.Errorf("fit hip arm bands: depths must exceed the gap and remain below 27 mm")
	}
	equalDepths := lowerDepth == upperDepth
	extra := upperDepth * math.Sqrt(5.0/2)
	extended := r
	extended.Outboard += extra
	arm, sketches, err := yosemune.BuildJackRafter(b.ctx, b.doc, extended)
	if err != nil {
		return nil, nil, fmt.Errorf("build extended 45 by 55 arm: %w", err)
	}
	b.sketches = append(b.sketches, sketches...)
	along := r3.Vec{Y: 2 / math.Sqrt(5), Z: 1 / math.Sqrt(5)}
	if r.RisesX {
		along.X, along.Y = along.Y, along.X
	}
	shift, err := r3.Translation(along.Scale(extra))
	if err != nil {
		return nil, nil, fmt.Errorf("place arm at its square tail cutoff: %w", err)
	}
	arm, err = decad.Transform(arm, shift).Do(b.ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("move arm inboard by housing allowance: %w", err)
	}
	box, err := hip.Bounds()
	if err != nil {
		return nil, nil, fmt.Errorf("measure hip for arm housing: %w", err)
	}
	ref := r3.Vec{X: r.Station, Y: -60, Z: 160 - r.Drop}
	if r.RisesX {
		ref.X, ref.Y = ref.Y, ref.X
	}
	pad := box.Max.Sub(box.Min).Len() + ref.Sub(box.Min).Len() + extra + 60
	if !(pad > 0) || math.IsInf(pad, 0) || math.IsNaN(pad) {
		return nil, nil, fmt.Errorf("fit hip arm bands: invalid housing reach from hip bounds")
	}
	axis := r3.Vec{Y: 2 / math.Sqrt(5), Z: 1 / math.Sqrt(5)}
	if r.RisesX {
		axis.X, axis.Y = axis.Y, axis.X
	}
	across := r3.Vec{X: -1}
	if r.RisesX {
		across = r3.Vec{Y: 1}
	}
	up := axis.Cross(across)
	direction := r3.Vec{X: -1 / math.Sqrt2, Y: 1 / math.Sqrt2}
	if !r.RisesX {
		direction = direction.Scale(-1)
	}
	buildCheekHalfspace := func(d r3.Vec, threshold, zmin, zmax float64) (*decad.Body, error) {
		base := d.Scale(threshold)
		base.Z = zmin - pad
		frame, err := r3.NewFrame(base, d.Cross(r3.Vec{Z: 1}), d)
		if err != nil {
			return nil, fmt.Errorf("place cheek half-space: %w", err)
		}
		tool, err := b.prism(frame, -pad, 0, 2*pad, 2*pad, zmax-zmin+2*pad)
		if err != nil {
			return nil, fmt.Errorf("build cheek half-space: %w", err)
		}
		return tool, nil
	}
	if equalDepths {
		toolOrigin := ref.Sub(axis.Scale(pad)).Sub(up.Scale(r.Clearance))
		frame, err := r3.NewFrame(toolOrigin, across, up)
		if err != nil {
			return nil, nil, fmt.Errorf("place continuous arm housing tool: %w", err)
		}
		raftTool, err := b.prism(frame, -22.5-r.Clearance, 0, 45+2*r.Clearance,
			55+2*r.Clearance, 2*pad)
		if err != nil {
			return nil, nil, fmt.Errorf("build continuous arm housing tool: %w", err)
		}
		halfspace, err := buildCheekHalfspace(direction, 45-upperDepth, box.Min.Z, box.Max.Z)
		if err != nil {
			return nil, nil, err
		}
		tool, err := decad.Intersect(raftTool, halfspace).Do(b.ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("clip continuous housing tool to cheek depth: %w", err)
		}
		cutHip, err := decad.Cut(hip, tool).Do(b.ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("cut continuous arm housing into hip: %w", err)
		}
		return cutHip, arm, nil
	}

	// Set the lower half of the arm back from the deeper upper head plane.
	armOrigin := ref.Add(along.Scale(extra)).Sub(along.Scale(pad))
	armFrame, err := r3.NewFrame(armOrigin, across, up)
	if err != nil {
		return nil, nil, fmt.Errorf("place lower arm band cutter: %w", err)
	}
	lowerBand, err := b.prism(armFrame, -22.5, -1, 45, 28.5, 2*pad)
	if err != nil {
		return nil, nil, fmt.Errorf("build lower arm band cutter: %w", err)
	}
	lowerHalfspace, err := buildCheekHalfspace(direction.Scale(-1), -(45 - lowerDepth + r.Clearance), box.Min.Z, box.Max.Z)
	if err != nil {
		return nil, nil, err
	}
	lowerTrim, err := decad.Intersect(lowerBand, lowerHalfspace).Do(b.ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("limit lower arm band to its cheek depth: %w", err)
	}
	arm, err = decad.Cut(arm, lowerTrim).Do(b.ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("shorten lower arm band: %w", err)
	}

	cutHip := hip
	for _, band := range []struct {
		low, high, depth float64
	}{
		{low: -r.Clearance, high: 27.5 + r.Clearance, depth: lowerDepth},
		{low: 27.5 - r.Clearance, high: 55 + r.Clearance, depth: upperDepth},
	} {
		toolOrigin := ref.Add(up.Scale(band.low)).Sub(axis.Scale(pad))
		frame, err := r3.NewFrame(toolOrigin, across, up)
		if err != nil {
			return nil, nil, fmt.Errorf("place hip socket band tool: %w", err)
		}
		bandTool, err := b.prism(frame, -22.5-r.Clearance, 0, 45+2*r.Clearance,
			band.high-band.low, 2*pad)
		if err != nil {
			return nil, nil, fmt.Errorf("build hip socket band tool: %w", err)
		}
		halfspace, err := buildCheekHalfspace(direction, 45-band.depth, box.Min.Z, box.Max.Z)
		if err != nil {
			return nil, nil, err
		}
		socket, err := decad.Intersect(bandTool, halfspace).Do(b.ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("clip hip socket band to cheek depth: %w", err)
		}
		cutHip, err = decad.Cut(cutHip, socket).Do(b.ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("cut hip socket band: %w", err)
		}
	}
	return cutHip, arm, nil
}
