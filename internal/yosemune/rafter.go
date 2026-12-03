package yosemune

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

const (
	BeamHalfWidth   = 60
	BeamDepth       = 160
	RafterHalfWidth = 22.5
	RafterDepth     = 55
	TightGap        = .2
)

// JackRafter locates a 45 by 55 mm rafter with a compound head and a square cutoff.
type JackRafter struct {
	Station, Drop, Outboard, Clearance float64
	RisesX                             bool
}

// RafterBearing identifies a cutter for a 5-sun rafter or its exposed roof line.
type RafterBearing struct {
	// Station is the world coordinate across the slope at the center of the cut.
	Station float64
	// Drop measures the bearing below the beam top at the outside eaves face.
	Drop float64
	// Clearance lowers the plane normal to its slope.
	Clearance float64
	// Height raises the plane normally from the bearing to the exposed roof line.
	Height float64
	// HalfWidth is measured across the slope and includes any side allowance.
	HalfWidth float64
	// RisesX selects a plane rising in +X. The default plane rises in +Y.
	RisesX bool
}

// BuildJackRafter cuts the head at the nominal hip side with a normal fit allowance.
func BuildJackRafter(ctx context.Context, doc *decad.Document, r JackRafter) (
	*decad.Body, []*sketch.Sketch, error,
) {
	if r.Outboard <= 0 || r.Clearance < TightGap || r.Drop <= 0 ||
		math.IsNaN(r.Station+r.Drop+r.Outboard+r.Clearance) || math.IsInf(r.Station+r.Drop+r.Outboard+r.Clearance, 0) {
		return nil, nil, fmt.Errorf("invalid rafter station, drop, stock run, or clearance")
	}
	sqrt5 := math.Sqrt(5)
	head := sqrt5 / 2 * (r.Station + BeamHalfWidth - (HipHalfWidth+r.Clearance)*math.Sqrt2)
	if head-sqrt5*RafterHalfWidth/2 <= -r.Outboard {
		return nil, nil, fmt.Errorf("rafter head crosses the outboard end")
	}
	reference := r3.Vec{X: r.Station, Y: -BeamHalfWidth, Z: BeamDepth - r.Drop}
	along := r3.Vec{Y: 2 / sqrt5, Z: 1 / sqrt5}
	across := r3.Vec{X: -1}
	diagonal := r3.Vec{X: math.Sqrt2 / 2, Y: math.Sqrt2 / 2}
	inward := r3.Vec{X: -diagonal.X, Y: diagonal.Y}
	if r.RisesX {
		reference.X, reference.Y = reference.Y, reference.X
		along.X, along.Y = along.Y, along.X
		across = r3.Vec{Y: 1}
		diagonal, inward = diagonal.Scale(-1), inward.Scale(-1)
	}
	stockFrame, err := r3.NewFrame(reference.Sub(along.Scale(r.Outboard)), across, along.Cross(across))
	if err != nil {
		return nil, nil, fmt.Errorf("place rafter section: %w", err)
	}
	stock, stockSketch, err := RectangularPrism(ctx, doc, stockFrame, -RafterHalfWidth, 0,
		2*RafterHalfWidth, RafterDepth, r.Outboard+head+sqrt5*RafterHalfWidth/2+float64(RafterDepth)/2+1)
	if err != nil {
		return nil, nil, fmt.Errorf("build rafter stock: %w", err)
	}
	box, err := stock.Bounds()
	if err != nil {
		return nil, nil, fmt.Errorf("measure rafter stock: %w", err)
	}

	toolOrigin := inward.Scale(-(HipHalfWidth + r.Clearance))
	toolOrigin.Z = box.Min.Z - 1
	toolFrame, err := r3.NewFrame(toolOrigin, diagonal, inward)
	if err != nil {
		return nil, nil, fmt.Errorf("place rafter head cutter: %w", err)
	}
	reach := math.Max(box.Max.Sub(toolOrigin).Len(), box.Min.Sub(toolOrigin).Len()) + box.Max.Sub(box.Min).Len() + 1
	tool, toolSketch, err := RectangularPrism(ctx, doc, toolFrame, -reach, 0,
		2*reach, reach, box.Max.Z-toolOrigin.Z+1)
	if err != nil {
		return nil, nil, fmt.Errorf("build rafter head cutter: %w", err)
	}
	body, err := decad.Cut(stock, tool).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("cut rafter head on the hip side plane: %w", err)
	}
	return body, []*sketch.Sketch{stockSketch, toolSketch}, nil
}

// CutRafterBearing cuts the beam above the specified roof plane within the bearing strip.
// A zero-height bearing uses the Tight fit. A raised roof-line cut may use zero
// clearance. The context, document and body must be non-nil.
func CutRafterBearing(ctx context.Context, doc *decad.Document, body *decad.Body, r RafterBearing) (
	*decad.Body, *sketch.Sketch, error,
) {
	if ctx == nil || doc == nil || body == nil {
		return nil, nil, fmt.Errorf("rafter bearing requires a context, document and host")
	}
	if math.IsNaN(r.Station) || math.IsInf(r.Station, 0) {
		return nil, nil, fmt.Errorf("rafter bearing station must be finite")
	}
	if !(r.Drop > 0) || math.IsInf(r.Drop, 0) {
		return nil, nil, fmt.Errorf("rafter bearing drop must be positive and finite")
	}
	if !(r.HalfWidth > 0) || math.IsInf(r.HalfWidth, 0) {
		return nil, nil, fmt.Errorf("rafter bearing half-width must be positive and finite")
	}
	if !(r.Height >= 0) || math.IsInf(r.Height, 0) {
		return nil, nil, fmt.Errorf("rafter bearing height must be nonnegative and finite")
	}
	if !(r.Clearance >= 0) || math.IsInf(r.Clearance, 0) {
		return nil, nil, fmt.Errorf("rafter bearing clearance must be nonnegative and finite")
	}
	if r.Height == 0 && r.Clearance < TightGap {
		return nil, nil, fmt.Errorf("rafter bearing seat clearance must be at least %.2f mm", TightGap)
	}
	box, err := body.Bounds()
	if err != nil {
		return nil, nil, fmt.Errorf("measure rafter bearing host: %w", err)
	}
	minStation, maxStation := box.Min.X, box.Max.X
	if r.RisesX {
		minStation, maxStation = box.Min.Y, box.Max.Y
	}
	if r.Station < minStation || r.Station > maxStation {
		return nil, nil, fmt.Errorf("rafter bearing station %g is outside host span %g to %g", r.Station, minStation, maxStation)
	}

	sqrt5 := math.Sqrt(5)
	reference := r3.Vec{X: r.Station, Y: -BeamHalfWidth, Z: BeamDepth - r.Drop}
	along := r3.Vec{Y: 2 / sqrt5, Z: 1 / sqrt5}
	across := r3.Vec{X: -1}
	if r.RisesX {
		reference.X, reference.Y = reference.Y, reference.X
		along.X, along.Y = along.Y, along.X
		across = r3.Vec{Y: 1}
	}
	up := along.Cross(across)
	planeRef := reference.Add(up.Scale(r.Height - r.Clearance))
	reach := box.Max.Sub(box.Min).Len() + box.Min.Sub(planeRef).Len() + 1
	frame, err := r3.NewFrame(planeRef.Sub(along.Scale(reach)), across, up)
	if err != nil {
		return nil, nil, fmt.Errorf("place rafter tool: %w", err)
	}
	tool, sk, err := RectangularPrism(ctx, doc, frame, -r.HalfWidth, 0, 2*r.HalfWidth, reach, 2*reach)
	if err != nil {
		return nil, nil, fmt.Errorf("build rafter tool: %w", err)
	}
	result, err := decad.Cut(body, tool).Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("cut the rafter bearing plane: %w", err)
	}
	return result, sk, nil
}
