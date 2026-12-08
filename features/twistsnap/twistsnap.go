// Package twistsnap builds a push-and-turn latch between two caller-owned parts.
//
// The female part gets a round socket with two entry slots and two turning
// grooves with a click bump each. The male part gets a round plug with two lugs
// and two matching hollows. All dimensions are in millimeters and angles in
// degrees.
package twistsnap

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// Fixed sizes of the joint. N is measured from the socket mouth and is
// negative into the socket.
const (
	// BoreRadius is the socket bore radius.
	BoreRadius = 12.25
	// BoreDepth is the socket floor below the socket mouth.
	BoreDepth = 15.5
	// PlugRadius is the plug radius.
	PlugRadius = 12.0
	// PlugLength is the plug tip below the male host's face.
	PlugLength = 14.6
	// LugRadius is the lug outer radius.
	LugRadius = 17.0
	// LugHalfWidth is half the lug width.
	LugHalfWidth = 5.0
	// LugTipHeight is the height of the lug's straight outer face.
	LugTipHeight = 3.0
	// Play is the axial room between the lug and the ledge, and between the lug and the groove floor.
	Play = 0.3
	// GrooveRadius is the groove outer wall radius.
	GrooveRadius = 18.0
	// SlotHalfWidth is half the entry slot width.
	SlotHalfWidth = 5.25
	// SlotReach is the entry slot outer face, from the axis.
	SlotReach = 17.25
	// SlotDepth is the entry slot floor below the socket mouth.
	SlotDepth = 13.0
	// BumpOffset is the bump ridge, measured from the locked lug's centre plane toward the end wall.
	BumpOffset = 3.0
	// BumpInner is the inner radial extent of the bump.
	BumpInner = 13.0
	// BumpOuter is the outer radial extent of the bump.
	BumpOuter = 16.5
	// HollowInner is the inner radial extent of the hollow tool.
	HollowInner = 12.75
	// HollowOuter is the outer radial extent of the hollow tool.
	HollowOuter = 18.0
	// ClickGap is the gap between each hollow flank and the matching bump flank, square to the flank.
	ClickGap = 0.25
	// LugRootRadius is the lug root round radius.
	LugRootRadius = 5.0
	// RootOverlap is how far the lug root round's circle reaches inside the plug circle.
	RootOverlap = 0.3
	// PlugRootRadius is the round where the plug meets the male host's face.
	PlugRootRadius = 0.75
	// MouthChamfer is the 45 degree lead-in chamfer at the socket mouth.
	MouthChamfer = 1.0
	// FloorRound is the round at the socket floor's rim.
	FloorRound = 0.5
	// SlotRound is the round at the slot's and the groove's outer corners.
	SlotRound = 0.5
	// EdgeChamfer is the 45 degree chamfer on the plug tip and the lug bottom edges.
	EdgeChamfer = 0.5
	// FreeAxialRoom is twice Play.
	FreeAxialRoom = 0.6
	// PlugEnd is the plug tip, N = -PlugLength.
	PlugEnd = -14.6
	// GrooveFloor is the groove floor, PlugEnd - Play.
	GrooveFloor = -14.9
	// LugCone is the constant of the lug's top cone N = LugCone - r.
	LugCone = 5.4
	// LedgeCone is the constant of the ledge cone N = LedgeCone - r.
	LedgeCone = 5.7
	// RootCentre is the distance from the axis to a lug root round's centre.
	RootCentre = PlugRadius + LugRootRadius - RootOverlap
	// ChainTolerance is the held facet bound NewDocument admits.
	ChainTolerance = 0.05
)

// Range limits of the Params inputs.
const (
	// MinEndFlank is the smallest end flank slope in degrees.
	MinEndFlank = 45.0
	// MaxEndFlank is the largest end flank slope in degrees.
	MaxEndFlank = 90.0
	// MinBumpHeight is the smallest bump height.
	MinBumpHeight = 0.65
	// MaxBumpHeight is the largest bump height.
	MaxBumpHeight = 0.9
)

// RootAlong is the position of a lug root round's centre along the lug.
var RootAlong = math.Sqrt(RootCentre*RootCentre - (LugHalfWidth+LugRootRadius)*(LugHalfWidth+LugRootRadius))

// Params are the joint's two inputs.
type Params struct {
	// EndFlank is the slope of the bump's end flank from the groove floor, in degrees.
	EndFlank float64
	// BumpHeight is how far the bump's ridge stands above the groove floor.
	BumpHeight float64
}

// DefaultParams returns the releasable preset.
func DefaultParams() Params { return Params{EndFlank: 45, BumpHeight: 0.7} }

// PermanentParams returns the preset that does not come apart.
func PermanentParams() Params { return Params{EndFlank: 90, BumpHeight: 0.8} }

// Validate reports an error naming any input that is not finite or is outside its range.
func (p Params) Validate() error {
	if math.IsNaN(p.EndFlank) || math.IsInf(p.EndFlank, 0) || p.EndFlank < MinEndFlank || p.EndFlank > MaxEndFlank {
		return fmt.Errorf("twistsnap: EndFlank %v outside %v to %v degrees", p.EndFlank, MinEndFlank, MaxEndFlank)
	}
	if math.IsNaN(p.BumpHeight) || math.IsInf(p.BumpHeight, 0) ||
		p.BumpHeight < MinBumpHeight || p.BumpHeight > MaxBumpHeight {
		return fmt.Errorf("twistsnap: BumpHeight %v outside %v to %v mm", p.BumpHeight, MinBumpHeight, MaxBumpHeight)
	}
	return nil
}

// Squeeze is how far the plastic must give as a lug passes over a bump.
func (p Params) Squeeze() float64 { return p.BumpHeight - FreeAxialRoom }

// sinCosDeg returns sin and cos of an angle in degrees, exact at 90.
func sinCosDeg(deg float64) (sin, cos float64) {
	if deg == 90 {
		return 1, 0
	}
	return math.Sincos(deg * math.Pi / 180) //nolint:gocritic // Sincos returns (sin, cos)
}

// BumpOutline returns the (t, N) corners of the bump: the base corner toward -t,
// the base corner toward +t, and the ridge.
func (p Params) BumpOutline() [3][2]float64 {
	h := p.BumpHeight
	second := BumpOffset
	if p.EndFlank < 90 {
		second = BumpOffset + (h+Play)/math.Tan(p.EndFlank*math.Pi/180)
	}
	return [3][2]float64{
		{BumpOffset - (h + Play), GrooveFloor - Play},
		{second, GrooveFloor - Play},
		{BumpOffset, GrooveFloor + h},
	}
}

// HollowOutline returns the (t, N) corners of the hollow tool: the base corner
// toward -t, the base corner toward +t, and the apex.
func (p Params) HollowOutline() [3][2]float64 {
	s, c := sinCosDeg(p.EndFlank)
	ntip := GrooveFloor + p.BumpHeight
	k1 := ntip - BumpOffset + ClickGap*math.Sqrt2
	k2 := BumpOffset*s + ntip*c + ClickGap
	at := (k2 - k1*c) / (s + c)
	return [3][2]float64{
		{GrooveFloor - k1, GrooveFloor},
		{(k2 - GrooveFloor*c) / s, GrooveFloor},
		{at, at + k1},
	}
}

// NewDocument returns a document that admits held facets up to ChainTolerance.
func NewDocument(opts ...decad.DocumentOption) *decad.Document {
	all := append([]decad.DocumentOption{decad.WithChainTolerance(units.Millimeters(ChainTolerance))}, opts...)
	return decad.New(all...)
}

// Joint is the result of Apply.
type Joint struct {
	// Female is the finished female host.
	Female *decad.Body
	// Male is the finished male host, at its locked pose.
	Male *decad.Body
	// Sketches are every sketch Apply made, in build order.
	Sketches []*sketch.Sketch
}

// EntryTransform returns the rigid motion that takes the male part from its
// locked pose to the entry pose: a -90 degree turn about the joint's axis.
func EntryTransform(f r3.Frame) (r3.Transform, error) {
	t, err := r3.RotationAround(f.Origin(), f.N(), units.Degrees(-90))
	if err != nil {
		return r3.Transform{}, fmt.Errorf("twistsnap: entry transform: %w", err)
	}
	return t, nil
}

// Apply shapes the female and male hosts into a twist-snap joint at frame f.
// The male host is built at its locked pose.
func Apply(ctx context.Context, doc *decad.Document, p Params, f r3.Frame, female, male *decad.Body) (*Joint, error) {
	if ctx == nil {
		return nil, errors.New("twistsnap: nil context")
	}
	if doc == nil {
		return nil, errors.New("twistsnap: nil document")
	}
	if female == nil || male == nil {
		return nil, errors.New("twistsnap: nil host")
	}
	if !f.IsValid() {
		return nil, errors.New("twistsnap: invalid frame")
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := checkHost("female", female, f, hostLimits{
		minU: -18.8, maxU: 18.8, minV: -18.8, maxV: 18.8, minN: -16.3, hasMinN: true, maxN: 0, topFlush: true,
	}); err != nil {
		return nil, err
	}
	if err := checkHost("male", male, f, hostLimits{
		minU: -13.55, maxU: 13.55, minV: -13.55, maxV: 13.55, minN: 0, bottomFlush: true, maxN: 1.8, hasMaxN: true,
	}); err != nil {
		return nil, err
	}

	b := &builder{ctx: ctx, doc: doc, f: f, p: p}
	var err error
	if female, err = b.buildFemale(female); err != nil {
		return nil, err
	}
	if male, err = b.buildMale(male); err != nil {
		return nil, err
	}
	if !female.IsSolid() || !male.IsSolid() {
		return nil, errors.New("twistsnap: result is not solid")
	}
	return &Joint{Female: female, Male: male, Sketches: b.sketches}, nil
}

type hostLimits struct {
	minU, maxU, minV, maxV float64
	minN, maxN             float64
	hasMinN, hasMaxN       bool
	topFlush, bottomFlush  bool
}

// checkHost reads the host's bounding box in the frame and checks it against lim.
func checkHost(name string, body *decad.Body, f r3.Frame, lim hostLimits) error {
	box, err := body.Bounds()
	if err != nil {
		return fmt.Errorf("twistsnap: %s host bounds: %w", name, err)
	}
	tol := box.Bound.Base() + 1e-6
	lo := r3.NewVec(math.Inf(1), math.Inf(1), math.Inf(1))
	hi := r3.NewVec(math.Inf(-1), math.Inf(-1), math.Inf(-1))
	for i := range 8 {
		c := r3.NewVec(box.Min.X, box.Min.Y, box.Min.Z)
		if i&1 != 0 {
			c.X = box.Max.X
		}
		if i&2 != 0 {
			c.Y = box.Max.Y
		}
		if i&4 != 0 {
			c.Z = box.Max.Z
		}
		l := f.ToLocal(c)
		lo = r3.NewVec(math.Min(lo.X, l.X), math.Min(lo.Y, l.Y), math.Min(lo.Z, l.Z))
		hi = r3.NewVec(math.Max(hi.X, l.X), math.Max(hi.Y, l.Y), math.Max(hi.Z, l.Z))
	}
	fail := func(what string, got, want float64) error {
		return fmt.Errorf("twistsnap: %s host does not fit the joint: %s is %v, need %v (tolerance %v)",
			name, what, got, want, tol)
	}
	if lo.X > lim.minU+tol {
		return fail("min U", lo.X, lim.minU)
	}
	if lo.Y > lim.minV+tol {
		return fail("min V", lo.Y, lim.minV)
	}
	if hi.X < lim.maxU-tol {
		return fail("max U", hi.X, lim.maxU)
	}
	if hi.Y < lim.maxV-tol {
		return fail("max V", hi.Y, lim.maxV)
	}
	if lim.hasMinN && lo.Z > lim.minN+tol {
		return fail("min N", lo.Z, lim.minN)
	}
	if lim.topFlush && math.Abs(hi.Z) > tol {
		return fail("max N", hi.Z, 0)
	}
	if lim.bottomFlush && math.Abs(lo.Z) > tol {
		return fail("min N", lo.Z, 0)
	}
	if lim.hasMaxN && hi.Z < lim.maxN-tol {
		return fail("max N", hi.Z, lim.maxN)
	}
	return nil
}
