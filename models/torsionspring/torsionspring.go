package torsionspring

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// MaxBodyTurns is the largest whole-turn count accepted by the model.
const MaxBodyTurns = 10

// MaxTotalTurns is the largest coil turn count, whole turns and the leg angle's part turn together. It stays below
// Decad's 10.625-turn limit for one helical sweep.
const MaxTotalTurns = 10.5

// Params describes a round-wire torsion spring.
type Params struct {
	WireDiameter    float64
	OuterDiameter   float64
	BodyTurns       int
	LowerLegLength  float64
	UpperLegLength  float64
	// LegAngleDegrees is the angle between the outward leg directions projected across the axis. A negative angle
	// puts the upper leg as far from the lower leg on the other side, which adds more than half a turn.
	LegAngleDegrees float64
	LeftHand        bool
}

// turns is the coil's turn count: the whole turns and the part turn the leg angle adds, from none at 180 degrees to
// just under one at -180 degrees.
func (p Params) turns() float64 { return float64(p.BodyTurns) + (180-p.LegAngleDegrees)/360 }

// DefaultParams returns the dimensions chosen from the product photo.
func DefaultParams() Params {
	return Params{
		WireDiameter:    1,
		OuterDiameter:   10,
		BodyTurns:       6,
		LowerLegLength:  28,
		UpperLegLength:  28,
		LegAngleDegrees: 150,
		LeftHand:        true,
	}
}

// Validate checks dimensions before any geometry is built.
func (p Params) Validate() error {
	values := []struct {
		name  string
		value float64
	}{
		{"WireDiameter", p.WireDiameter},
		{"OuterDiameter", p.OuterDiameter},
		{"LowerLegLength", p.LowerLegLength},
		{"UpperLegLength", p.UpperLegLength},
		{"LegAngleDegrees", p.LegAngleDegrees},
	}
	for _, value := range values {
		if math.IsNaN(value.value) || math.IsInf(value.value, 0) {
			return fmt.Errorf("torsionspring: %s %g must be finite", value.name, value.value)
		}
	}
	if p.WireDiameter < 0.01 || p.WireDiameter > 3 {
		return fmt.Errorf("torsionspring: WireDiameter %g is outside the allowed range [0.01, 3] mm",
			p.WireDiameter)
	}
	if p.OuterDiameter > 100 {
		return fmt.Errorf("torsionspring: OuterDiameter %g mm exceeds the absolute maximum of 100 mm",
			p.OuterDiameter)
	}
	maxOuterDiameter := math.Nextafter(120*p.WireDiameter, math.Inf(1))
	if p.OuterDiameter < 4*p.WireDiameter || p.OuterDiameter > maxOuterDiameter {
		diameterRatio := p.OuterDiameter / p.WireDiameter
		return fmt.Errorf("torsionspring: OuterDiameter %g mm and WireDiameter %g mm give ratio %g, outside the allowed range [4, 120]",
			p.OuterDiameter, p.WireDiameter, diameterRatio)
	}
	if p.BodyTurns < 1 || p.BodyTurns > MaxBodyTurns {
		return fmt.Errorf("torsionspring: BodyTurns %d is outside the allowed range [1, %d]", p.BodyTurns,
			MaxBodyTurns)
	}
	if p.LowerLegLength <= 0 {
		return fmt.Errorf("torsionspring: LowerLegLength %g mm must be positive", p.LowerLegLength)
	}
	if p.UpperLegLength <= 0 {
		return fmt.Errorf("torsionspring: UpperLegLength %g mm must be positive", p.UpperLegLength)
	}
	if p.LegAngleDegrees <= -180 || p.LegAngleDegrees > 180 {
		return fmt.Errorf("torsionspring: LegAngleDegrees %g is outside the allowed range (-180, 180] degrees",
			p.LegAngleDegrees)
	}
	if turns := p.turns(); turns > MaxTotalTurns {
		return fmt.Errorf("torsionspring: BodyTurns %d and LegAngleDegrees %g give %g turns, more than %g",
			p.BodyTurns, p.LegAngleDegrees, turns, MaxTotalTurns)
	}
	if _, err := springPitch(p); err != nil {
		return err
	}
	return nil
}

// Model is a built torsion spring and its construction inputs.
type Model struct {
	Body    *decad.Body
	Profile *sketch.Sketch
	Path    *decad.Path
	Pitch   float64
}

// Build adds one torsion spring body to doc.
func Build(ctx context.Context, doc *decad.Document, p Params) (*Model, error) {
	if ctx == nil {
		return nil, fmt.Errorf("torsionspring: context must not be nil")
	}
	if doc == nil {
		return nil, fmt.Errorf("torsionspring: document must not be nil")
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("torsionspring: before creating section: %w", err)
	}
	pitch, err := springPitch(p)
	if err != nil {
		return nil, err
	}
	radius := (p.OuterDiameter - p.WireDiameter) / 2
	turns := p.turns()

	world := sketch.NewWorld()
	section, err := world.CreateSketch(world.XY())
	if err != nil {
		return nil, fmt.Errorf("torsionspring: create wire section sketch: %w", err)
	}
	circle := section.CreateCircle(section.Origin(), p.WireDiameter/2)
	section.AddConstraint(sketch.NewDiameter(circle, p.WireDiameter))
	if _, err := section.Solve(ctx); err != nil {
		return nil, fmt.Errorf("torsionspring: solve wire section sketch: %w", err)
	}
	if err := sketchcheck.VerifyFullyConstrained(ctx, section); err != nil {
		return nil, fmt.Errorf("torsionspring: verify wire section sketch: %w", err)
	}
	profiles := section.Profiles()
	if len(profiles) != 1 || !profiles[0].Valid {
		return nil, fmt.Errorf("torsionspring: expected one valid wire section profile, got %d", len(profiles))
	}

	path, err := decad.NewPath(r3.Vec{X: radius}, decad.Helix{
		AxisPoint: r3.Vec{},
		Axis:      r3.Vec{Z: 1},
		Pitch:     units.Millimeters(pitch),
		Turns:     units.Scalar(turns),
		LeftHand:  p.LeftHand,
	})
	if err != nil {
		return nil, fmt.Errorf("torsionspring: create helical centerline: %w", err)
	}
	path, err = path.WithTangentExtensions(units.Millimeters(p.LowerLegLength), units.Millimeters(p.UpperLegLength))
	if err != nil {
		return nil, fmt.Errorf("torsionspring: add tangent legs: %w", err)
	}
	body, err := decad.Sweep(doc, section, profiles[0], path).AttachAtPathStart().Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("torsionspring: sweep round wire (OuterDiameter=%g mm, WireDiameter=%g mm, "+
			"ratio=%g, BodyTurns=%d, LegAngleDegrees=%g, LowerLegLength=%g mm, UpperLegLength=%g mm): %w",
			p.OuterDiameter, p.WireDiameter, diameterRatio(p), p.BodyTurns, p.LegAngleDegrees,
			p.LowerLegLength, p.UpperLegLength, err)
	}
	if body == nil || !body.IsSolid() {
		return nil, fmt.Errorf("torsionspring: swept wire is not a solid")
	}
	if len(body.Lumps()) != 1 || len(body.Shells()) != 1 {
		return nil, fmt.Errorf("torsionspring: expected one lump and one shell, got %d lumps and %d shells",
			len(body.Lumps()), len(body.Shells()))
	}
	return &Model{Body: body, Profile: section, Path: path, Pitch: pitch}, nil
}

func diameterRatio(p Params) float64 {
	return p.OuterDiameter / p.WireDiameter
}

func springPitch(p Params) (float64, error) {
	radius := (p.OuterDiameter - p.WireDiameter) / 2
	wireRadius := p.WireDiameter / 2
	ratio := 1 / math.Sqrt(1-math.Pow(math.Asin(wireRadius/radius)/math.Pi, 2))
	roundedRatio := (math.Floor(ratio*1000) + 1) / 1000
	pitch := p.WireDiameter * roundedRatio
	if math.IsNaN(pitch) || math.IsInf(pitch, 0) || pitch <= 0 {
		return 0, fmt.Errorf("torsionspring: derived pitch must be finite and positive")
	}
	return pitch, nil
}
