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

func (b *builder) fitHipArms(hip *decad.Body, rafterDrop, gap, station, outboard float64) (hipArmFit, error) {
	result := hipArmFit{hip: hip}
	if hip == nil {
		return result, fmt.Errorf("fit short hip arms: hip is nil")
	}
	if !finiteRafterValues(rafterDrop, gap, station, outboard) ||
		rafterDrop <= 0 || gap < yosemune.TightGap || outboard <= 0 {
		return result, fmt.Errorf("fit short hip arms: invalid drop, fit gap or stock run")
	}
	for i, risesX := range []bool{true, false} {
		arm, sketches, err := yosemune.BuildJackRafter(b.ctx, b.doc, yosemune.JackRafter{
			Station: station, Drop: rafterDrop, Outboard: outboard, Clearance: gap, RisesX: risesX,
		})
		if err != nil {
			return result, fmt.Errorf("build short hip arm %d: %w", i, err)
		}
		b.sketches = append(b.sketches, sketches...)
		result.arms[i] = arm
	}
	return result, nil
}

// cutCheekHalfspace retains the part of body on the requested side of D·p=limit.
func (b *builder) cutCheekHalfspace(body *decad.Body, d r3.Vec, limit float64, keepGreater bool) (*decad.Body, error) {
	if body == nil {
		return nil, fmt.Errorf("cut hip cheek: body is nil")
	}
	d, ok := d.Normalize()
	if !ok {
		return nil, fmt.Errorf("cut hip cheek: invalid plan normal")
	}
	box, err := body.Bounds()
	if err != nil {
		return nil, fmt.Errorf("measure cheek body: %w", err)
	}
	reach := box.Max.Sub(box.Min).Len() + box.Min.Len() + box.Max.Len() + math.Abs(limit) + 1
	axis := d
	if !keepGreater {
		axis = d.Scale(-1)
	}
	origin := d.Scale(limit)
	origin.Z = box.Min.Z - reach
	frame, err := r3.NewFrame(origin, axis.Cross(r3.Vec{Z: 1}), axis)
	if err != nil {
		return nil, fmt.Errorf("place cheek halfspace: %w", err)
	}
	tool, err := b.prism(frame, -reach, 0, 2*reach, reach, box.Max.Z-box.Min.Z+2*reach)
	if err != nil {
		return nil, fmt.Errorf("build cheek halfspace: %w", err)
	}
	return decad.Intersect(body, tool).Do(b.ctx)
}

func (b *builder) fitMiddleRafter(hip *decad.Body, r yosemune.JackRafter) (*decad.Body, *decad.Body, error) {
	if hip == nil {
		return nil, nil, fmt.Errorf("fit middle rafter: hip is nil")
	}
	const mortiseDepth = 24
	const halfDepth = yosemune.RafterDepth / 2.0
	advance := mortiseDepth * math.Sqrt(5.0/2)
	originalOutboard := r.Outboard
	r.Outboard += advance
	arm, sketches, err := yosemune.BuildJackRafter(b.ctx, b.doc, r)
	if err != nil {
		return nil, nil, fmt.Errorf("build advanced middle rafter: %w", err)
	}
	b.sketches = append(b.sketches, sketches...)
	axes, err := rafterAxes(r.Station, originalOutboard, r.Drop, r.RisesX)
	if err != nil {
		return nil, nil, fmt.Errorf("place advanced middle rafter: %w", err)
	}
	lift, err := r3.Translation(axes.frame.N().Scale(advance))
	if err != nil {
		return nil, nil, fmt.Errorf("make middle rafter translation: %w", err)
	}
	arm, err = decad.Transform(arm, lift).Do(b.ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("advance middle rafter head: %w", err)
	}
	d := rafterCheekNormal(r.RisesX)
	// The matching cheek cutter uses the same section axes as the rafter.
	armBounds, err := arm.Bounds()
	if err != nil {
		return nil, nil, fmt.Errorf("measure middle rafter: %w", err)
	}
	hipBounds, err := hip.Bounds()
	if err != nil {
		return nil, nil, fmt.Errorf("measure hip for rafter mortise: %w", err)
	}
	tail := axes.frame.Origin()
	stripReach := func(bounds decad.Box) float64 {
		return bounds.Max.Sub(bounds.Min).Len() + bounds.Min.Sub(tail).Len()
	}
	reach := max(stripReach(armBounds), stripReach(hipBounds)) + 1
	stripFrame, err := r3.NewFrame(tail.Sub(axes.frame.N().Scale(reach)), axes.frame.U(), axes.frame.V())
	if err != nil {
		return nil, nil, fmt.Errorf("place middle rafter cheek strips: %w", err)
	}
	upperTool, err := b.prism(stripFrame, -23.5, halfDepth, 47, halfDepth+1, 2*reach)
	if err != nil {
		return nil, nil, fmt.Errorf("build upper cheek cutter: %w", err)
	}
	upperTool, err = b.cutCheekHalfspace(upperTool, d, 45+r.Clearance, false)
	if err != nil {
		return nil, nil, fmt.Errorf("limit upper cheek cutter: %w", err)
	}
	arm, err = decad.Cut(arm, upperTool).Do(b.ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("cut upper middle rafter shoulder: %w", err)
	}
	arm, err = b.clipMiddleTenonSides(arm, r, mortiseDepth, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("taper middle rafter tenon: %w", err)
	}
	// The two tapered planes define the side walls. Start with a
	// wider strip so the nominal stock width cannot clip their clearance.
	lowerTool, err := b.prism(stripFrame, -22.5-2*r.Clearance, -r.Clearance, 45+4*r.Clearance,
		halfDepth+2*r.Clearance, 2*reach)
	if err != nil {
		return nil, nil, fmt.Errorf("build lower cheek socket: %w", err)
	}
	lowerTool, err = b.cutCheekHalfspace(lowerTool, d, yosemune.HipHalfWidth-mortiseDepth, true)
	if err != nil {
		return nil, nil, fmt.Errorf("limit lower cheek socket: %w", err)
	}
	lowerTool, err = b.clipMiddleTenonSides(lowerTool, r, mortiseDepth, r.Clearance)
	if err != nil {
		return nil, nil, fmt.Errorf("taper lower cheek socket: %w", err)
	}
	cutHip, err := decad.Cut(hip, lowerTool).Do(b.ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("cut lower hip cheek mortise: %w", err)
	}
	return cutHip, arm, nil
}

func (b *builder) clipMiddleTenonSides(body *decad.Body, r yosemune.JackRafter, depth, allowance float64) (*decad.Body, error) {
	w := r3.Vec{Y: 1}
	if !r.RisesX {
		w = r3.Vec{X: 1}
	}
	d := rafterCheekNormal(r.RisesX).Scale(1 / math.Sqrt2)

	outboardNormal := w.Add(d.Scale(5 / depth))
	outboardLength := math.Sqrt(
		outboardNormal.X*outboardNormal.X +
			outboardNormal.Y*outboardNormal.Y +
			outboardNormal.Z*outboardNormal.Z,
	)
	outboardLimit := (r.Station - 22.5 + 225/depth) / outboardLength
	var err error
	body, err = b.cutCheekHalfspace(body, outboardNormal, outboardLimit-allowance, true)
	if err != nil {
		return nil, err
	}

	inboardNormal := w.Scale(-1).Add(d.Scale(3 / depth))
	inboardLength := math.Sqrt(
		inboardNormal.X*inboardNormal.X +
			inboardNormal.Y*inboardNormal.Y +
			inboardNormal.Z*inboardNormal.Z,
	)
	inboardLimit := (-r.Station - 22.5 + 135/depth) / inboardLength
	body, err = b.cutCheekHalfspace(body, inboardNormal, inboardLimit-allowance, true)
	if err != nil {
		return nil, err
	}
	return body, nil
}
