package cubepuzzle

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/r3"
)

// Fixed dimensions in millimeters.
const (
	Pitch               = 19.0 // layer pitch
	HalfSize            = 28.5 // cube half-width (57.0 overall)
	CornerInner         = 10.0 // corner block inner faces at |x|, |y|, |z| = 10.0
	EdgeHalfLength      = 9.25 // edge and center blocks span +-9.25 across their layer
	LayerInner          = 9.75 // edge and center block inner faces
	Rin                 = 21.0 // inner face of feet and tongues
	Ru                  = 23.5 // underside of every block
	FootPlane           = 5.0  // corner foot boundary planes, all three
	FootRound           = 2.0  // round of the foot octant's three meeting edges
	TongueTip           = 5.0  // tongue tip plane distance from the face axis
	CenterTubeRadius    = 4.5  // center tube outer radius
	CenterCut           = 22.0 // center block kept only at a >= 22.0
	Seat                = 15.0 // axial position of each core seat face
	KBoreRadius         = 4.95 // K bore radius
	SleeveJournalRadius = 2.2  // sleeve journal radius
	SleeveFlangeRadius  = 3.2  // sleeve flange radius
	SleeveFlangeStart   = 22.6 // flange underside, axial
	SleeveTop           = 25.8 // flange top = bolt head top, axial
	TileThickness       = 2.0  // tile thickness
	TileHalf            = 5.65 // tile half-width
	TileCornerRadius    = 2.4  // tile plan corner radius
	TileTopChamfer      = 0.3  // chamfer of the tile's visible-face loop
	PocketHalf          = 5.70 // pocket half-width
	PocketCornerRadius  = 2.45 // pocket corner radius
	PocketDepth         = 2.05 // pocket depth
	BeadLevel           = 0.6  // bead and groove center height above the tile's floor-facing face
	CounterboreRadius   = 3.65 // center counterbore radius
	ChainTolerance      = 0.01 // document chain tolerance
	CenterBoltLength    = 18.0 // M2 x 18
	JointBoltLength     = 25.0 // M2 x 25 (K only)
)

// Limits and fixed placement values that the derivation and the sites use.
const (
	rangeTolerance    = 1e-9  // permissive tolerance of every range and derivation check
	rotationTolerance = 1e-12 // how far a rotation may miss its target direction
	junctionMarginMin = 0.15  // least JunctionMargin
	pocketMarginMin   = 0.5   // least margin of a pocket inside the flat region
	jointOffset       = 7.5   // joint axes lie at (+-7.5, +-7.5)
	jointHeadHeight   = 13.5  // joint head top, axial
	jointCavity       = 25.1  // joint nut cavity near face, from the head
	centerCavityAxial = 13.0  // center nut cavity near face, axial
	clearanceMin      = 0.45  // least RadialClearance and SideClearance
	clearanceMax      = 0.60  // greatest RadialClearance and SideClearance
	gapMin            = 0.25  // least CenterRadialGap and CenterAxialGap
	gapMax            = 0.40  // greatest CenterRadialGap and CenterAxialGap
	tileBeadMax       = 0.20  // greatest TileBead
	faceRoundMin      = 2.5   // least FaceRound
	faceRoundMax      = 3.0   // greatest FaceRound
	innerRoundMin     = 5.0   // least InnerRound
	innerRoundCap     = 6.0   // greatest InnerRound before FaceRound limits it
	boreTopChamfer    = 0.4   // leg of the center bore-top chamfer
	flangeOverlapMin  = 0.2   // least overlap of the shoulder on the flange
	jointTiltReach    = 7.5   // joint axis offset used by JointTilt
	bluntClearance    = 0.6   // BluntRadius allowance past the counterbore reach
	bluntCounterbore  = 3.2   // counterbore radius used by BluntRadius
)

// CoreKind selects the core architecture.
type CoreKind int

const (
	// CoreSphere is the sphere bearing core "K" (the default).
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

// Params are the model's inputs.
type Params struct {
	Core                                      CoreKind
	RadialClearance, SideClearance            float64
	FaceRound, InnerRound, CenterInnerRound   float64
	CenterRadialGap, CenterAxialGap, TileBead float64
}

// DefaultParams returns the default inputs: the K core and the nominal clearances.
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
	return v >= lo-rangeTolerance && v <= hi+rangeTolerance
}

// checkRange returns the field's range error when v is outside [lo, hi].
func checkRange(field string, v, lo, hi float64) error {
	if inRange(v, lo, hi) {
		return nil
	}
	return fmt.Errorf("cubepuzzle: %s must be from %g to %g mm, got %g", field, lo, hi, v)
}

// Validate checks every field against its range, in the order of the field table.
func (p Params) Validate() error {
	if p.Core != CoreSphere && p.Core != CoreSpider {
		return fmt.Errorf("cubepuzzle: Core must be CoreSphere or CoreSpider, got %d", int(p.Core))
	}
	if err := checkRange("RadialClearance", p.RadialClearance, clearanceMin, clearanceMax); err != nil {
		return err
	}
	if err := checkRange("SideClearance", p.SideClearance, clearanceMin, clearanceMax); err != nil {
		return err
	}
	if err := checkRange("FaceRound", p.FaceRound, faceRoundMin, faceRoundMax); err != nil {
		return err
	}
	if err := checkRange("InnerRound", p.InnerRound, innerRoundMin, math.Min(innerRoundCap, p.FaceRound+3.0)); err != nil {
		return err
	}
	if err := checkRange("CenterInnerRound", p.CenterInnerRound, p.FaceRound+1.0, p.FaceRound+3.0); err != nil {
		return err
	}
	if err := checkRange("CenterRadialGap", p.CenterRadialGap, gapMin, gapMax); err != nil {
		return err
	}
	if err := checkRange("CenterAxialGap", p.CenterAxialGap, gapMin, gapMax); err != nil {
		return err
	}
	return checkRange("TileBead", p.TileBead, 0, tileBeadMax)
}

// Dimensions are the values derived from Params, with the placement tables and the fastener sites.
type Dimensions struct {
	Rout, RK, TongueHalfWidth, CenterBoreRadius, CenterBoreTop, CenterTubeEnd, CenterShoulder float64

	PocketFloor, TileUnderside, HeadToTileGap float64

	// JointTilt is in degrees and BluntRadius in mm; both are 0 for CoreSpider.
	JointTilt, BluntRadius float64

	JunctionMargin float64

	// CenterSites are in the order -Z, +Z, -X, +X, -Y, +Y.
	CenterSites [6]m2fastener.Site
	// JointSites are the zero value for CoreSpider.
	JointSites [2]m2fastener.Site

	// CornerSigns, EdgeDirs and CenterAxes are the targets of the placement tables.
	CornerSigns [8]r3.Vec
	EdgeDirs    [12]r3.Vec
	CenterAxes  [6]r3.Vec
}

// Derive validates the inputs and computes the derived values. It makes no geometry call.
func (p Params) Derive() (Dimensions, error) {
	if err := p.Validate(); err != nil {
		return Dimensions{}, err
	}
	var dm Dimensions
	dm.Rout = Ru - p.RadialClearance
	dm.RK = Rin - p.RadialClearance
	dm.TongueHalfWidth = FootPlane - p.SideClearance
	dm.CenterBoreRadius = SleeveJournalRadius + p.CenterRadialGap
	dm.CenterBoreTop = dm.CenterBoreRadius + boreTopChamfer
	dm.CenterTubeEnd = Seat + p.CenterAxialGap
	dm.CenterShoulder = SleeveFlangeStart - p.CenterAxialGap
	dm.PocketFloor = HalfSize - PocketDepth
	dm.TileUnderside = HalfSize - TileThickness
	dm.HeadToTileGap = dm.TileUnderside - SleeveTop
	dm.JunctionMargin = dm.TongueHalfWidth - (EdgeHalfLength - p.InnerRound)
	if p.Core == CoreSphere {
		tilt := math.Asin(jointTiltReach * math.Sqrt2 / dm.RK)
		dm.JointTilt = tilt * 180 / math.Pi
		dm.BluntRadius = bluntCounterbore/math.Cos(tilt) + bluntClearance
	}

	dm.CornerSigns = cornerTargets
	dm.EdgeDirs = edgeTargets
	dm.CenterAxes = centerTargets
	dm.CenterSites = centerSites(p.Core)
	if p.Core == CoreSphere {
		dm.JointSites = jointSites()
	}

	if err := p.checkDerived(dm); err != nil {
		return Dimensions{}, err
	}
	return dm, nil
}

// checkDerived runs the consistency checks that follow the formulas of Derive.
func (p Params) checkDerived(dm Dimensions) error {
	if !(dm.JunctionMargin >= junctionMarginMin-rangeTolerance) {
		return fmt.Errorf("cubepuzzle: JunctionMargin must be at least %g mm, got %g", junctionMarginMin,
			dm.JunctionMargin)
	}
	if !(dm.CenterBoreTop <= SleeveFlangeRadius-flangeOverlapMin+rangeTolerance) {
		return fmt.Errorf("cubepuzzle: CenterBoreTop must be at most %g mm, got %g",
			SleeveFlangeRadius-flangeOverlapMin, dm.CenterBoreTop)
	}
	if margin := p.pocketMargin(); !(margin >= pocketMarginMin-rangeTolerance) {
		return fmt.Errorf("cubepuzzle: pocket margin must be at least %g mm, got %g", pocketMarginMin, margin)
	}
	if err := checkRotations(); err != nil {
		return err
	}
	for i, s := range dm.CenterSites {
		if err := s.Validate(); err != nil {
			return fmt.Errorf("cubepuzzle: center site %d: %w", i, err)
		}
	}
	if p.Core == CoreSphere {
		for i, s := range dm.JointSites {
			if err := s.Validate(); err != nil {
				return fmt.Errorf("cubepuzzle: joint site %d: %w", i, err)
			}
		}
	}
	return nil
}

// pocketMargin is the least distance from a tile pocket to the edge of the center face's flat region.
func (p Params) pocketMargin() float64 {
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

// checkRotations requires every rotation of the placement tables to map the canonical direction onto its target.
func checkRotations() error {
	for i, r := range cornerRotations {
		if err := checkRotation("corner", i, r, r3.Vec{X: -1, Y: -1, Z: -1}, cornerTargets[i]); err != nil {
			return err
		}
	}
	for i, r := range edgeRotations {
		if err := checkRotation("edge", i, r, r3.Vec{Y: -1, Z: -1}, edgeTargets[i]); err != nil {
			return err
		}
	}
	for i, r := range centerRotations {
		if err := checkRotation("center", i, r, r3.Vec{Z: -1}, centerTargets[i]); err != nil {
			return err
		}
	}
	return nil
}

func checkRotation(kind string, i int, r rotation, canonical, target r3.Vec) error {
	t, err := rotationTransform(r)
	if err != nil {
		return fmt.Errorf("cubepuzzle: %s rotation %d: %w", kind, i, err)
	}
	if got := t.ApplyDir(canonical); !got.Equal(target, rotationTolerance) {
		return fmt.Errorf("cubepuzzle: %s rotation %d maps the canonical direction to %v, not %v", kind, i, got, target)
	}
	return nil
}

// centerSites returns the six center fastener sites in the order -Z, +Z, -X, +X, -Y, +Y.
func centerSites(core CoreKind) [6]m2fastener.Site {
	var sites [6]m2fastener.Site
	for i, u := range centerTargets {
		sites[i] = m2fastener.Site{
			Head:   u.Scale(SleeveTop),
			Dir:    u.Scale(-1),
			Corner: centerCorner(core, u),
			Length: CenterBoltLength,
			Cavity: SleeveTop - centerCavityAxial,
		}
	}
	return sites
}

// centerCorner is the direction on which a center nut's corners lie (the slot direction for the spider).
func centerCorner(core CoreKind, u r3.Vec) r3.Vec {
	if core == CoreSphere {
		if u.X != 0 {
			return r3.Vec{Y: 1}
		}
		return r3.Vec{X: 1}
	}
	if u.Z != 0 {
		return r3.Vec{X: math.Sqrt2 / 2, Y: math.Sqrt2 / 2}
	}
	return r3.Vec{Z: 1}
}

// jointSites returns the two K joint fastener sites.
func jointSites() [2]m2fastener.Site {
	var sites [2]m2fastener.Site
	for i, sign := range []float64{1, -1} {
		sites[i] = m2fastener.Site{
			Head:   r3.Vec{X: sign * jointOffset, Y: sign * jointOffset, Z: jointHeadHeight},
			Dir:    r3.Vec{Z: -1},
			Corner: r3.Vec{X: 1},
			Length: JointBoltLength,
			Cavity: jointCavity,
		}
	}
	return sites
}
