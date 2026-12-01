package cubepuzzle

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/r3"
)

// Fixed dimensions in millimeters.
const (
	// Pitch is the layer pitch.
	Pitch = 19.0
	// HalfSize is the cube half-width (57.0 overall).
	HalfSize = 28.5
	// CornerInner is the distance of the corner block's inner faces from each axis plane.
	CornerInner = 10.0
	// EdgeHalfLength is the half span of edge and center blocks across their layer.
	EdgeHalfLength = 9.25
	// LayerInner is the distance of the edge and center blocks' inner faces.
	LayerInner = 9.75
	// Rin is the radius of the inner face of feet and tongues.
	Rin = 21.0
	// Ru is the radius of the underside of every block.
	Ru = 23.5
	// FootPlane is the distance of the corner foot's three boundary planes.
	FootPlane = 5.0
	// FootRound is the round of the foot octant's three meeting edges.
	FootRound = 2.0
	// TongueTip is the distance of the tongue tip plane from the face axis.
	TongueTip = 5.0
	// CenterTubeRadius is the center tube's outer radius.
	CenterTubeRadius = 4.5
	// CenterCut is the axial position below which a center block is cut away.
	CenterCut = 22.0
	// Seat is the axial position of each core seat face.
	Seat = 15.0
	// KBoreRadius is the K core's bore radius.
	KBoreRadius = 4.95
	// SleeveJournalRadius is the sleeve journal radius.
	SleeveJournalRadius = 2.2
	// SleeveFlangeRadius is the sleeve flange radius.
	SleeveFlangeRadius = 3.2
	// SleeveFlangeStart is the axial position of the flange underside.
	SleeveFlangeStart = 22.6
	// SleeveTop is the axial position of the flange top and the bolt head top.
	SleeveTop = 25.8
	// TileThickness is the tile thickness.
	TileThickness = 2.0
	// TileHalf is the tile half-width.
	TileHalf = 5.65
	// TileCornerRadius is the tile's plan corner radius.
	TileCornerRadius = 2.4
	// TileTopChamfer is the chamfer of the tile's visible-face loop.
	TileTopChamfer = 0.3
	// PocketHalf is the pocket half-width: the tile plus the 0.05 press-fit gap.
	PocketHalf = 5.70
	// PocketCornerRadius is the pocket corner radius.
	PocketCornerRadius = 2.45
	// PocketDepth is the pocket depth: the tile plus the 0.05 floor gap.
	PocketDepth = 2.05
	// BeadLevel is the bead and groove center height above the tile's floor-facing face.
	BeadLevel = 0.6
	// CounterboreRadius is the center counterbore radius: the flange plus 0.45.
	CounterboreRadius = 3.65
	// ChainTolerance is the document chain tolerance.
	ChainTolerance = 0.01
	// CenterBoltLength is the length of a center bolt (M2 x 18).
	CenterBoltLength = 18.0
	// JointBoltLength is the length of a K core joint bolt (M2 x 25).
	JointBoltLength = 25.0
)

// limitTol is the permissive tolerance of every range and inequality check.
const limitTol = 1e-9

// CoreKind selects the core architecture.
type CoreKind int

const (
	// CoreSphere is the sphere bearing core "K".
	CoreSphere CoreKind = iota
	// CoreSpider is the printed spider "S".
	CoreSpider
)

// String returns "sphere" or "spider", and "CoreKind(n)" for any other value.
func (k CoreKind) String() string {
	switch k {
	case CoreSphere:
		return "sphere"
	case CoreSpider:
		return "spider"
	default:
		return fmt.Sprintf("CoreKind(%d)", int(k))
	}
}

// Params are the model's inputs. Every length is in millimeters.
type Params struct {
	// Core selects the K sphere core or the S spider.
	Core CoreKind
	// RadialClearance is Ru - Rout and Rin - RK. Valid from 0.45 to 0.60.
	RadialClearance float64
	// SideClearance is FootPlane - TongueHalfWidth. Valid from 0.45 to 0.60.
	SideClearance float64
	// FaceRound is the visible-face loop round. Valid from 2.5 to 3.0.
	FaceRound float64
	// InnerRound is the corner and edge inner round. Valid from 5.0 to min(6.0, FaceRound+3.0).
	InnerRound float64
	// CenterInnerRound is the center plan round. Valid from FaceRound+1.0 to FaceRound+3.0.
	CenterInnerRound float64
	// CenterRadialGap is the radial gap from center bore to sleeve journal. Valid from 0.25 to 0.40.
	CenterRadialGap float64
	// CenterAxialGap is the axial gap at the tube end and at the shoulder. Valid from 0.25 to 0.40.
	CenterAxialGap float64
	// TileBead is the snap bead height. Valid from 0 to 0.20; 0 builds a plain press fit.
	TileBead float64
}

// DefaultParams returns the default parameters: K core, 0.45 clearances, R3 face round, R5 inner round, R6 center
// round, 0.25 center gaps and a 0.12 tile bead.
func DefaultParams() Params {
	return Params{
		Core:             CoreSphere,
		RadialClearance:  0.45,
		SideClearance:    0.45,
		FaceRound:        3.0,
		InnerRound:       5.0,
		CenterInnerRound: 6.0,
		CenterRadialGap:  0.25,
		CenterAxialGap:   0.25,
		TileBead:         0.12,
	}
}

// inRange reports whether v lies in [lo, hi] with the permissive tolerance. NaN and infinities fail.
func inRange(v, lo, hi float64) bool {
	return v >= lo-limitTol && v <= hi+limitTol
}

// rangeError returns the error of a field that is outside [lo, hi].
func rangeError(field string, lo, hi, got float64) error {
	return fmt.Errorf("cubepuzzle: %s must be from %g to %g mm, got %g", field, lo, hi, got)
}

// Validate checks every field against its range, in field order.
func (p Params) Validate() error {
	if p.Core != CoreSphere && p.Core != CoreSpider {
		return fmt.Errorf("cubepuzzle: Core must be CoreSphere or CoreSpider, got %d", int(p.Core))
	}
	if !inRange(p.RadialClearance, 0.45, 0.60) {
		return rangeError("RadialClearance", 0.45, 0.60, p.RadialClearance)
	}
	if !inRange(p.SideClearance, 0.45, 0.60) {
		return rangeError("SideClearance", 0.45, 0.60, p.SideClearance)
	}
	if !inRange(p.FaceRound, 2.5, 3.0) {
		return rangeError("FaceRound", 2.5, 3.0, p.FaceRound)
	}
	if hi := math.Min(6.0, p.FaceRound+3.0); !inRange(p.InnerRound, 5.0, hi) {
		return rangeError("InnerRound", 5.0, hi, p.InnerRound)
	}
	if lo, hi := p.FaceRound+1.0, p.FaceRound+3.0; !inRange(p.CenterInnerRound, lo, hi) {
		return rangeError("CenterInnerRound", lo, hi, p.CenterInnerRound)
	}
	if !inRange(p.CenterRadialGap, 0.25, 0.40) {
		return rangeError("CenterRadialGap", 0.25, 0.40, p.CenterRadialGap)
	}
	if !inRange(p.CenterAxialGap, 0.25, 0.40) {
		return rangeError("CenterAxialGap", 0.25, 0.40, p.CenterAxialGap)
	}
	if !inRange(p.TileBead, 0, 0.20) {
		return rangeError("TileBead", 0, 0.20, p.TileBead)
	}
	return nil
}

// Dimensions are the values derived from Params, with the fastener sites and the placement vectors.
type Dimensions struct {
	Rout, RK, TongueHalfWidth, CenterBoreRadius, CenterBoreTop, CenterTubeEnd, CenterShoulder float64
	PocketFloor, TileUnderside, HeadToTileGap                                                 float64
	// JointTilt is in degrees and BluntRadius in millimeters; both are 0 for CoreSpider.
	JointTilt, BluntRadius float64
	JunctionMargin         float64
	// CenterSites are the six center bolt sites, in the order -Z, +Z, -X, +X, -Y, +Y.
	CenterSites [6]m2fastener.Site
	// JointSites are the two K joint bolt sites. They are zero for CoreSpider.
	JointSites [2]m2fastener.Site
	// CornerSigns, EdgeDirs and CenterAxes are the placement targets, in placement order.
	CornerSigns [8]r3.Vec
	EdgeDirs    [12]r3.Vec
	CenterAxes  [6]r3.Vec
}

// Derive validates p and computes the derived dimensions. It makes no geometry call.
func (p Params) Derive() (Dimensions, error) {
	if err := p.Validate(); err != nil {
		return Dimensions{}, err
	}
	var dm Dimensions
	dm.Rout = Ru - p.RadialClearance
	dm.RK = Rin - p.RadialClearance
	dm.TongueHalfWidth = FootPlane - p.SideClearance
	dm.CenterBoreRadius = SleeveJournalRadius + p.CenterRadialGap
	dm.CenterBoreTop = dm.CenterBoreRadius + 0.4
	dm.CenterTubeEnd = Seat + p.CenterAxialGap
	dm.CenterShoulder = SleeveFlangeStart - p.CenterAxialGap
	dm.PocketFloor = HalfSize - PocketDepth
	dm.TileUnderside = HalfSize - TileThickness
	dm.HeadToTileGap = dm.TileUnderside - SleeveTop
	dm.JunctionMargin = dm.TongueHalfWidth - (EdgeHalfLength - p.InnerRound)
	if p.Core == CoreSphere {
		tilt := math.Asin(7.5 * math.Sqrt2 / dm.RK)
		dm.JointTilt = tilt * 180 / math.Pi
		dm.BluntRadius = 3.2/math.Cos(tilt) + 0.6
	}
	dm.CornerSigns = cornerTargets
	dm.EdgeDirs = edgeTargets
	dm.CenterAxes = centerTargets

	if !(dm.JunctionMargin >= 0.15-limitTol) {
		return Dimensions{}, fmt.Errorf("cubepuzzle: JunctionMargin must be at least 0.15 mm, got %g", dm.JunctionMargin)
	}
	if !(dm.CenterBoreTop <= SleeveFlangeRadius-0.2+limitTol) {
		return Dimensions{}, fmt.Errorf("cubepuzzle: CenterBoreTop must be at most %g mm, got %g",
			SleeveFlangeRadius-0.2, dm.CenterBoreTop)
	}
	if m := pocketMargin(p); !(m >= 0.5-limitTol) {
		return Dimensions{}, fmt.Errorf("cubepuzzle: pocket margin must be at least 0.5 mm, got %g", m)
	}
	if err := checkRotations(); err != nil {
		return Dimensions{}, err
	}
	dm.CenterSites = centerSites(p.Core, dm.CenterAxes)
	if p.Core == CoreSphere {
		dm.JointSites = jointSites()
	}
	for i, s := range dm.CenterSites {
		if err := s.Validate(); err != nil {
			return Dimensions{}, fmt.Errorf("cubepuzzle: center site %d: %w", i, err)
		}
	}
	if p.Core == CoreSphere {
		for i, s := range dm.JointSites {
			if err := s.Validate(); err != nil {
				return Dimensions{}, fmt.Errorf("cubepuzzle: joint site %d: %w", i, err)
			}
		}
	}
	return dm, nil
}

// pocketMargin returns the smaller of the side and corner margins of a tile pocket inside the center face's flat
// region, the tightest of the three piece kinds.
func pocketMargin(p Params) float64 {
	a := EdgeHalfLength - p.FaceRound
	rr := p.CenterInnerRound - p.FaceRound
	cf := a - rr
	cp := PocketHalf - PocketCornerRadius
	margin := a - PocketHalf
	if cp > cf {
		margin = math.Min(margin, rr-(PocketCornerRadius+math.Sqrt2*(cp-cf)))
	}
	return margin
}

// centerSites returns the six center bolt sites for the axes u in placement order.
func centerSites(core CoreKind, axes [6]r3.Vec) [6]m2fastener.Site {
	var out [6]m2fastener.Site
	for i, u := range axes {
		out[i] = m2fastener.Site{
			Head:   u.Scale(SleeveTop),
			Dir:    u.Scale(-1),
			Corner: centerCorner(core, i),
			Length: CenterBoltLength,
			Cavity: SleeveTop - 13.0,
		}
	}
	return out
}

// centerCorner returns the nut corner direction of center site i (order -Z, +Z, -X, +X, -Y, +Y).
func centerCorner(core CoreKind, i int) r3.Vec {
	switch {
	case core == CoreSphere && i < 2:
		return r3.Vec{X: 1}
	case core == CoreSphere && i < 4:
		return r3.Vec{Y: 1}
	case core == CoreSphere:
		return r3.Vec{X: 1}
	case i < 2:
		return r3.Vec{X: 1 / math.Sqrt2, Y: 1 / math.Sqrt2}
	default:
		return r3.Vec{Z: 1}
	}
}

// jointSites returns the two K joint bolt sites.
func jointSites() [2]m2fastener.Site {
	var out [2]m2fastener.Site
	for i, sign := range []float64{1, -1} {
		out[i] = m2fastener.Site{
			Head:   r3.Vec{X: 7.5 * sign, Y: 7.5 * sign, Z: 13.5},
			Dir:    r3.Vec{Z: -1},
			Corner: r3.Vec{X: 1},
			Length: JointBoltLength,
			Cavity: 25.1,
		}
	}
	return out
}
