// Package twistsnap builds a push-and-turn latch between two caller-owned host bodies.
//
// The female host gets a round socket with two entry slots, two turning grooves and two click bumps. The male host
// gets a round plug with two lugs and two click hollows. All dimensions are in millimeters and angles in degrees.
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

// Fixed sizes of the joint. See the instructions' "Fixed sizes" table.
const (
	// BoreRadius is the socket bore radius.
	BoreRadius = 12.25
	// BoreDepth is the socket floor depth below the socket mouth.
	BoreDepth = 15.5
	// PlugRadius is the plug radius.
	PlugRadius = 12.0
	// PlugLength is the plug tip depth below the male host's face.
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
	// SlotReach is the entry slot outer face distance from the axis.
	SlotReach = 17.25
	// SlotDepth is the entry slot floor depth below the socket mouth.
	SlotDepth = 13.0
	// BumpOffset is the bump ridge offset from the locked lug's centre plane toward the end wall.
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
	LugRootRadius = 0.5
	// RootOverlap is how far the lug root round's circle reaches inside the plug circle.
	RootOverlap = 0.1
	// SlotInner is where the slot's and the groove's outlines close, measured from the axis.
	SlotInner = 8.0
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
	// FreeAxialRoom is the free axial room, 2 * Play.
	FreeAxialRoom = 2 * Play

	// PlugEnd is the plug tip's N coordinate.
	PlugEnd = -PlugLength
	// GrooveFloor is the groove floor's N coordinate.
	GrooveFloor = PlugEnd - Play
	// LugCone is the constant of the lug's top cone, N = LugCone - r.
	LugCone = PlugEnd + LugTipHeight + LugRadius
	// LedgeCone is the constant of the groove's ceiling cone, N = LedgeCone - r.
	LedgeCone = LugCone + Play
	// RootCentre is the distance from the axis to the lug root round's centre.
	RootCentre = PlugRadius + LugRootRadius - RootOverlap

	// ChainTolerance is the held facet bound NewDocument admits where Booleans meet.
	ChainTolerance = 0.05
)

// Input ranges.
const (
	// MinEndFlank is the smallest valid EndFlank in degrees.
	MinEndFlank = 45.0
	// MaxEndFlank is the largest valid EndFlank in degrees.
	MaxEndFlank = 90.0
	// MinBumpHeight is the smallest valid BumpHeight.
	MinBumpHeight = 0.65
	// MaxBumpHeight is the largest valid BumpHeight.
	MaxBumpHeight = 0.9
)

// RootAlong is the position along the lug of the lug root round's centre.
var RootAlong = math.Sqrt(RootCentre*RootCentre - (LugHalfWidth+LugRootRadius)*(LugHalfWidth+LugRootRadius))

// Params are the joint's inputs.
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

// Validate rejects a value that is not finite or lies outside its range.
func (p Params) Validate() error {
	if math.IsNaN(p.EndFlank) || math.IsInf(p.EndFlank, 0) || p.EndFlank < MinEndFlank || p.EndFlank > MaxEndFlank {
		return fmt.Errorf("twistsnap: EndFlank %v is outside the range %v to %v degrees",
			p.EndFlank, MinEndFlank, MaxEndFlank)
	}
	if math.IsNaN(p.BumpHeight) || math.IsInf(p.BumpHeight, 0) ||
		p.BumpHeight < MinBumpHeight || p.BumpHeight > MaxBumpHeight {
		return fmt.Errorf("twistsnap: BumpHeight %v is outside the range %v to %v mm",
			p.BumpHeight, MinBumpHeight, MaxBumpHeight)
	}
	return nil
}

// Squeeze is how far the plastic must give as a lug passes over a bump.
func (p Params) Squeeze() float64 { return p.BumpHeight - FreeAxialRoom }

// flankTrig returns sin and cos of the end flank, exact at 90 degrees.
func (p Params) flankTrig() (sin, cos float64) {
	if p.EndFlank == 90 {
		return 1, 0
	}
	return math.Sincos(p.EndFlank * math.Pi / 180)
}

// BumpOutline returns the (t, N) corners of the bump: the base corner toward -t, the base corner toward +t and the
// ridge.
func (p Params) BumpOutline() [3][2]float64 {
	h := p.BumpHeight
	base := GrooveFloor - 0.3
	second := BumpOffset
	if p.EndFlank != 90 {
		second = BumpOffset + (h+0.3)/math.Tan(p.EndFlank*math.Pi/180)
	}
	return [3][2]float64{
		{BumpOffset - (h + 0.3), base},
		{second, base},
		{BumpOffset, GrooveFloor + h},
	}
}

// HollowOutline returns the (t, N) corners of the hollow tool: the base corner toward -t, the base corner toward +t
// and the apex.
func (p Params) HollowOutline() [3][2]float64 {
	sin, cos := p.flankTrig()
	tip := GrooveFloor + p.BumpHeight
	k1 := tip - BumpOffset + ClickGap*math.Sqrt2
	k2 := BumpOffset*sin + tip*cos + ClickGap
	apexT := (k2 - k1*cos) / (sin + cos)
	return [3][2]float64{
		{GrooveFloor - k1, GrooveFloor},
		{(k2 - GrooveFloor*cos) / sin, GrooveFloor},
		{apexT, apexT + k1},
	}
}

// NewDocument returns a document that admits held facets up to ChainTolerance where Booleans meet.
func NewDocument(opts ...decad.DocumentOption) *decad.Document {
	all := append([]decad.DocumentOption{decad.WithChainTolerance(units.Millimeters(ChainTolerance))}, opts...)
	return decad.New(all...)
}

// Joint is the finished pair of hosts and every sketch Apply made, in build order.
type Joint struct {
	// Female is the finished female host.
	Female *decad.Body
	// Male is the finished male host at its locked pose.
	Male *decad.Body
	// Sketches are the sketches Apply made, in build order.
	Sketches []*sketch.Sketch
}

// EntryTransform returns the rigid motion that takes the male part from its locked pose to the entry pose, a -90
// degree turn about the joint's axis.
func EntryTransform(f r3.Frame) (r3.Transform, error) {
	if !f.IsValid() {
		return r3.Transform{}, errors.New("twistsnap: entry transform: invalid frame")
	}
	t, err := r3.RotationAround(f.Origin(), f.N(), units.Degrees(-90))
	if err != nil {
		return r3.Transform{}, fmt.Errorf("twistsnap: entry transform: %w", err)
	}
	return t, nil
}

// Apply cuts the female host and adds to the male host so the two latch, and returns both finished. The male part is
// built at its locked pose. doc should come from NewDocument.
//
// The frame's U, V and N must each lie along a world axis, in either direction. The host checks measure each host's
// world-axis bounding box in the frame, which is exact only for such frames, so Apply refuses a tilted frame.
func Apply(ctx context.Context, doc *decad.Document, p Params, f r3.Frame, female, male *decad.Body) (*Joint, error) {
	if ctx == nil {
		return nil, errors.New("twistsnap: nil context")
	}
	if doc == nil {
		return nil, errors.New("twistsnap: nil document")
	}
	if female == nil {
		return nil, errors.New("twistsnap: nil female host")
	}
	if male == nil {
		return nil, errors.New("twistsnap: nil male host")
	}
	if !f.IsValid() {
		return nil, errors.New("twistsnap: invalid frame")
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if !alignedToWorldAxes(f) {
		return nil, errors.New("twistsnap: frame axes must lie along world axes; tilted frames are not supported")
	}
	if err := checkHosts(f, female, male); err != nil {
		return nil, err
	}
	b := &builder{ctx: ctx, doc: doc, f: f, p: p}
	female, err := b.buildFemale(female)
	if err != nil {
		return nil, err
	}
	male, err = b.buildMale(male)
	if err != nil {
		return nil, err
	}
	if !female.IsSolid() {
		return nil, errors.New("twistsnap: finished female host is not a solid")
	}
	if !male.IsSolid() {
		return nil, errors.New("twistsnap: finished male host is not a solid")
	}
	return &Joint{Female: female, Male: male, Sketches: b.sketches}, nil
}

// alignedToWorldAxes reports whether each of the frame's axes lies along a world axis.
func alignedToWorldAxes(f r3.Frame) bool {
	const tol = 1e-9
	for _, v := range []r3.Vec{f.U(), f.V(), f.N()} {
		c := [3]float64{math.Abs(v.X), math.Abs(v.Y), math.Abs(v.Z)}
		if math.Max(c[0], math.Max(c[1], c[2])) < 1-tol {
			return false
		}
	}
	return true
}

// checkHosts verifies that both hosts fit the joint.
func checkHosts(f r3.Frame, female, male *decad.Body) error {
	fmin, fmax, ftol, err := localBounds(f, female)
	if err != nil {
		return fmt.Errorf("twistsnap: female host bounds: %w", err)
	}
	mmin, mmax, mtol, err := localBounds(f, male)
	if err != nil {
		return fmt.Errorf("twistsnap: male host bounds: %w", err)
	}
	const fw, mw = GrooveRadius + 0.8, PlugRadius + PlugRootRadius + 0.8
	checks := []struct {
		ok   bool
		name string
	}{
		{fmin.X <= -fw+ftol, "female host min U above -18.8"},
		{fmin.Y <= -fw+ftol, "female host min V above -18.8"},
		{fmax.X >= fw-ftol, "female host max U below 18.8"},
		{fmax.Y >= fw-ftol, "female host max V below 18.8"},
		{fmin.Z <= -16.3+ftol, "female host does not reach N = -16.3"},
		{math.Abs(fmax.Z) <= ftol, "female host top is not at N = 0"},
		{mmin.X <= -mw+mtol, "male host min U above -13.55"},
		{mmin.Y <= -mw+mtol, "male host min V above -13.55"},
		{mmax.X >= mw-mtol, "male host max U below 13.55"},
		{mmax.Y >= mw-mtol, "male host max V below 13.55"},
		{math.Abs(mmin.Z) <= mtol, "male host bottom is not at N = 0"},
		{mmax.Z >= 1.8-mtol, "male host does not reach N = 1.8"},
	}
	for _, c := range checks {
		if !c.ok {
			return fmt.Errorf("twistsnap: host does not fit the joint: %s", c.name)
		}
	}
	return nil
}

// localBounds returns a body's bounding box in the frame and the tolerance for checks against it.
func localBounds(f r3.Frame, body *decad.Body) (lo, hi r3.Vec, tol float64, err error) {
	box, err := body.Bounds()
	if err != nil {
		return lo, hi, 0, err
	}
	first := true
	for i := 0; i < 8; i++ {
		c := box.Min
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
		if first {
			lo, hi, first = l, l, false
			continue
		}
		lo = r3.Vec{X: math.Min(lo.X, l.X), Y: math.Min(lo.Y, l.Y), Z: math.Min(lo.Z, l.Z)}
		hi = r3.Vec{X: math.Max(hi.X, l.X), Y: math.Max(hi.Y, l.Y), Z: math.Max(hi.Z, l.Z)}
	}
	return lo, hi, box.Bound.Base() + 1e-6, nil
}
