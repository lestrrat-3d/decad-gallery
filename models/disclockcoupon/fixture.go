package disclockcoupon

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

const (
	discPitch      = 7.6
	fixtureRadius  = 33.0
	baseHeight     = 5.0
	captureHeight  = 1.6
	topHeight      = 3.0
	thrustHeight   = 1.2
	dialRadius     = 18.4
	dialHeight     = 3.0
	driveRadius    = 6.5
	drivePinRadius = 1.5
	slotRadius     = 2.1
	homeAngle      = -5.0
	settingAngle   = 90.0
	runnerStart    = 8.3
	runnerEnd      = 31.4
	runnerFloor    = 1.1
	runnerZ        = 1.45
	runnerHeight   = 3.0
	runnerWidth    = 4.8
	stopRelief     = 0.02
	pilotSeat      = 2.55
)

// Params selects a coupon stack and the measured fits, in millimetres per side.
type Params struct {
	Discs      int
	RadialFit  float64
	AxialFit   float64
	SidebarFit float64
	GateLead   float64
}

// DefaultParams returns the one-disc gauge and the proposed production fits.
func DefaultParams() Params {
	return Params{Discs: 1, RadialFit: 0.6, AxialFit: 0.5, SidebarFit: 0.6, GateLead: 0.6}
}

// NewDocument gives the coupon's curved cuts and verification a certified chain budget.
func NewDocument() *decad.Document {
	return decad.New(decad.WithChainTolerance(units.Millimeters(0.01)))
}

// Part is one printed piece of the assembled coupon.
type Part struct {
	Name string
	Body *decad.Body
}

// Kit holds the assembled coupon and the spare wrong-code dial.
type Kit struct {
	Parts     []Part
	Discs     []Part
	Sidebar   Part
	Base      Part
	Capture   Part
	Top       Part
	Guides    []Part
	Dial      Part
	WrongDial Part
	Pilot     Part
	DrivePin  Part
}

// Build adds the selected coupon to doc. Use NewDocument. The context and document must be non-nil.
func Build(ctx context.Context, doc *decad.Document, p Params) (*Kit, error) {
	if ctx == nil || doc == nil {
		return nil, errors.New("disc lock coupon needs a context and document")
	}
	if (p.Discs != 1 && p.Discs != 3) ||
		!slices.Contains([]float64{0.4, 0.5, 0.6, 0.7}, p.RadialFit) ||
		!slices.Contains([]float64{0.4, 0.5, 0.6}, p.AxialFit) ||
		!slices.Contains([]float64{0.45, 0.6, 0.75}, p.SidebarFit) ||
		!slices.Contains([]float64{0.4, 0.6}, p.GateLead) {
		return nil, fmt.Errorf("unsupported coupon dimensions: %+v", p)
	}
	kit := &Kit{}
	register := func(name, family string, body *decad.Body, err error) (Part, error) {
		if err != nil {
			return Part{}, fmt.Errorf("%s: %w", name, err)
		}
		if err := addBody(doc, family, body); err != nil {
			return Part{}, fmt.Errorf("place %s: %w", name, err)
		}
		part := Part{Name: name, Body: body}
		kit.Parts = append(kit.Parts, part)
		return part, nil
	}

	base, err := fixturePlate(ctx, doc, 0, baseHeight, 0, 0)
	if err == nil {
		base, err = cutSlotFrom(ctx, base, runnerFloor, baseHeight-runnerFloor+1,
			0, runnerStart-barStroke-0.3, runnerEnd+0.3, runnerWidth)
	}
	kit.Base, err = register("Base", "Base", base, err)
	if err != nil {
		return nil, err
	}

	height := discThickness + 2*p.AxialFit
	width := barWidth + 2*p.SidebarFit
	capture, err := stopPlate(ctx, doc, baseHeight, captureHeight, width)
	kit.Capture, err = register("Runner cover", "Stops", capture, err)
	if err != nil {
		return nil, err
	}
	firstZ := baseHeight + captureHeight
	for i := range p.Discs {
		z := firstZ + float64(i)*discPitch
		if i > 0 {
			separator, err := fixturePlate(ctx, doc, z-discPitch+height, discPitch-height, 9.2, width)
			if _, err := register(fmt.Sprintf("Separator %d", i), "Separators", separator, err); err != nil {
				return nil, err
			}
		}
		guide, err := fixturePlate(ctx, doc, z, height, discRadius+p.RadialFit, width)
		part, err := register(fmt.Sprintf("Guide %d", i+1), "Guides", guide, err)
		if err != nil {
			return nil, err
		}
		kit.Guides = append(kit.Guides, part)
		code := i + 1
		if p.Discs == 1 {
			code = 2
		}
		advance := 30 + float64(code-1)*25
		disc, err := buildDisc(ctx, doc, z+p.AxialFit, advance, p.GateLead, code)
		part, err = register(fmt.Sprintf("Disc %d", int(advance)), "Discs", disc, err)
		if err != nil {
			return nil, err
		}
		kit.Discs = append(kit.Discs, part)
	}

	topZ := firstZ + float64(p.Discs-1)*discPitch + height
	top, err := stopPlate(ctx, doc, topZ, topHeight, width)
	kit.Top, err = register("Top stop", "Stops", top, err)
	if err != nil {
		return nil, err
	}
	thrustZ := topZ + topHeight
	thrust, err := thrustWasher(ctx, doc, thrustZ)
	if _, err := register("Thrust washer", "Thrust washers", thrust, err); err != nil {
		return nil, err
	}
	dialZ := thrustZ + thrustHeight
	bar, err := guidedBar(ctx, doc, dialZ+dialHeight+6)
	kit.Sidebar, err = register("Sidebar", "Sidebars", bar, err)
	if err != nil {
		return nil, err
	}
	dial, err := timingDial(ctx, doc, dialZ, 0, width, 1)
	kit.Dial, err = register("Right dial", "Timing dials", dial, err)
	if err != nil {
		return nil, err
	}
	wrong, err := timingDial(ctx, doc, dialZ, 25, width, 2)
	if err != nil {
		return nil, fmt.Errorf("wrong dial: %w", err)
	}
	offset, err := r3.Translation(r3.Vec{X: 55})
	if err != nil {
		return nil, err
	}
	wrong, err = decad.Transform(wrong, offset).Do(ctx)
	kit.WrongDial, err = register("Wrong dial", "Timing dials", wrong, err)
	if err != nil {
		return nil, err
	}
	pilot, err := fixtureCylinder(ctx, doc, r3.Vec{Z: baseHeight - 3}, 2.5, 0, dialZ+dialHeight+5-(baseHeight-3))
	kit.Pilot, err = register("Steel pilot", "Steel pins", pilot, err)
	if err != nil {
		return nil, err
	}
	drive, err := fixtureCylinder(ctx, doc, r3.Vec{X: driveRadius, Z: firstZ + 0.1}, drivePinRadius, 0,
		dialZ+dialHeight+5-(firstZ+0.1))
	kit.DrivePin, err = register("Steel drive pin", "Steel pins", drive, err)
	if err != nil {
		return nil, err
	}
	return kit, nil
}

func stopPlate(ctx context.Context, doc *decad.Document, z, height, width float64) (*decad.Body, error) {
	body, err := fixturePlate(ctx, doc, z, height, 9.2, 0)
	if err != nil {
		return nil, err
	}
	return cutSlot(ctx, body, z, height, 0, barStart-barStroke-stopRelief, barStart+barLength+stopRelief, width)
}

func thrustWasher(ctx context.Context, doc *decad.Document, z float64) (*decad.Body, error) {
	s, err := sketchAt(r3.Vec{Z: z}, 0)
	if err != nil {
		return nil, err
	}
	circle(s, s.Origin(), 10.8)
	circle(s, s.Origin(), 2.7)
	holeAt(s, r3.Vec{X: driveRadius}, 1.7)
	return extrude(ctx, doc, s, 2, thrustHeight)
}

func driveSlot(s *sketch.Sketch, span float64) {
	o := s.Origin()
	axis := direction(span)
	onRay := func(v r3.Vec, distance float64) *sketch.Point {
		return s.CreatePoint(v.X*distance, v.Y*distance)
	}
	u := r3.Vec{X: 1}
	start, end := onRay(u, driveRadius), onRay(axis, driveRadius)
	startRay, endRay := s.CreateLine(o, start), s.CreateLine(o, end)
	startRay.SetConstruction(true)
	endRay.SetConstruction(true)

	outerStart, outerEnd := onRay(u, driveRadius+slotRadius), onRay(axis, driveRadius+slotRadius)
	innerStart, innerEnd := onRay(u, driveRadius-slotRadius), onRay(axis, driveRadius-slotRadius)
	s.CreateArc(o, outerStart, outerEnd)
	s.CreateArc(o, innerStart, innerEnd)
	startCap := s.CreateArc(start, innerStart, outerStart)
	s.CreateArc(end, outerEnd, innerEnd)
	s.AddConstraint(
		sketch.NewHorizontal(startRay), sketch.NewDistance(o, start, driveRadius),
		sketch.NewAngle(startRay, endRay, span), sketch.NewRadius(startCap, slotRadius),
		sketch.NewPointOnLine(outerStart, startRay), sketch.NewPointOnLine(innerStart, startRay),
		sketch.NewPointOnLine(outerEnd, endRay), sketch.NewPointOnLine(innerEnd, endRay),
	)
}

func fixturePlate(ctx context.Context, doc *decad.Document, z, height, bore, width float64) (*decad.Body, error) {
	s, err := sketchAt(r3.Vec{Z: z}, 0)
	if err != nil {
		return nil, err
	}
	circle(s, s.Origin(), fixtureRadius)
	holeAt(s, r3.Vec{X: -23, Y: -8}, 2.2)
	holeAt(s, r3.Vec{X: -23, Y: 8}, 2.2)
	holes := 2
	if bore > 0 {
		circle(s, s.Origin(), bore)
		holes++
	}
	body, err := extrude(ctx, doc, s, holes, height)
	if err != nil {
		return nil, err
	}
	body, err = finishRim(ctx, body, z, height)
	if err != nil {
		return nil, err
	}
	if width > 0 {
		return cutSlot(ctx, body, z, height, 0, 14.5, fixtureRadius+2, width)
	}
	if bore > 0 {
		return body, nil
	}
	body, err = cutCircularPocket(ctx, body, baseHeight-3, pilotSeat, 4)
	if err != nil {
		return nil, fmt.Errorf("cut pilot seat: %w", err)
	}
	return body, nil
}

func cutCircularPocket(ctx context.Context, body *decad.Body, z, radius, height float64) (*decad.Body, error) {
	pocket, err := sketchAt(r3.Vec{Z: z}, 0)
	if err != nil {
		return nil, err
	}
	circle(pocket, pocket.Origin(), radius)
	pr, err := verifiedProfile(ctx, pocket, 0)
	if err != nil {
		return nil, err
	}
	return decad.CutExtrude(body, pocket, []*sketch.Profile{pr}, distance(height)).Do(ctx)
}

func fixtureCylinder(ctx context.Context, doc *decad.Document, at r3.Vec, radius, bore, height float64) (*decad.Body, error) {
	s, err := sketchAt(at, 0)
	if err != nil {
		return nil, err
	}
	circle(s, s.Origin(), radius)
	holes := 0
	if bore > 0 {
		circle(s, s.Origin(), bore)
		holes++
	}
	return extrude(ctx, doc, s, holes, height)
}

func timingDial(ctx context.Context, doc *decad.Document, z, pinAngle, width float64, marks int) (*decad.Body, error) {
	s, err := sketchAt(r3.Vec{Z: z}, 0)
	if err != nil {
		return nil, err
	}
	circle(s, s.Origin(), dialRadius)
	circle(s, s.Origin(), 2.7)
	holeAt(s, direction(pinAngle).Scale(driveRadius), 1.7)
	for i := range marks {
		holeAt(s, direction(125+25*float64(i)).Scale(12), 0.75)
	}
	body, err := extrude(ctx, doc, s, 2+marks, dialHeight)
	if err != nil {
		return nil, err
	}
	body, err = finishRim(ctx, body, z, dialHeight)
	if err != nil {
		return nil, err
	}
	return cutSlot(ctx, body, z, dialHeight, -settingAngle, 14.5, dialRadius+2, width)
}
