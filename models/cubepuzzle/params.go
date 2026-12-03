package cubepuzzle

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/r3"
)

// Fixed dimensions in millimeters.
const (
	Pitch                = 19.0  // layer pitch
	HalfSize             = 28.5  // cube half-width
	CornerInner          = 10.0  // corner block inner faces
	EdgeHalfLength       = 9.25  // edge and center blocks span +-9.25 across their layer
	LayerInner           = 9.75  // edge and center block inner faces
	Rin                  = 21.0  // inner face of feet and tongues
	Ru                   = 23.5  // underside of every block
	FootPlane            = 5.0   // corner foot boundary planes
	FootRound            = 2.0   // round of the foot octant's three meeting edges
	TongueTip            = 5.0   // tongue tip plane distance from the face axis
	CenterTubeRadius     = 4.5   // center tube outer radius
	CenterCut            = 22.0  // center block kept only at a >= 22.0
	Seat                 = 15.0  // axial position of each core seat face
	KBoreRadius          = 4.95  // K bore radius
	SleeveJournalRadius  = 2.2   // sleeve journal radius
	SleeveFlangeRadius   = 3.2   // sleeve flange radius
	SleeveFlangeStart    = 22.6  // flange underside, axial
	SleeveTop            = 25.8  // flange top and bolt head top, axial
	TileThickness        = 2.0   // tile thickness
	TileHalf             = 5.65  // tile half-width
	TileCornerRadius     = 2.4   // tile plan corner radius
	TileTopChamfer       = 0.3   // chamfer of the tile's visible-face loop
	PocketHalf           = 5.70  // pocket half-width
	PocketCornerRadius   = 2.45  // pocket corner radius
	PocketDepth          = 2.05  // pocket depth
	BeadLevel            = 0.6   // bead and groove center height
	CounterboreRadius    = 3.65  // center counterbore radius
	ChainTolerance       = 0.01  // document chain tolerance
	CenterBoltLength     = 18.0  // M2 x 18
	JointBoltLength      = 25.0  // M2 x 25, K core only
	CornerRootRound      = 0.5   // J1 blend radius: corner column root on Rout
	J1MaxInnerRound      = 5.08  // J1 round box: largest InnerRound; above it J1 stays sharp
	J1MaxRadialClearance = 0.54  // J1 round box: largest RadialClearance; above it J1 stays sharp
	LobeRootRound        = 0.5   // J2 blend radius: edge slab face to the Ru lobe underside
	LobeRootRoundWide    = 0.55  // J2 blend radius where LobeRootRound would end at the arm corner (MAX)
	ArmRootRound         = 0.8   // J3 blend radius: edge neck face to the Rout arm top
	lobeTieMargin        = 0.05  // least distance the J2 round ends past the arm corner
	rangeTolerance       = 1e-9  // permissive tolerance of every inequality
	minJunctionMargin    = 0.15  // smallest JunctionMargin
	minPocketMargin      = 0.5   // smallest margin of a pocket inside the flat region
	centerCavityOffset   = 13.0  // SleeveTop less this is a center site's Cavity
	jointCavity          = 25.1  // joint site Cavity
	jointHeadHeight      = 13.5  // joint head top z
	jointOffset          = 7.5   // joint axis x and y
	boreTopLeg           = 0.4   // CenterBoreTop less CenterBoreRadius
	directionTolerance   = 1e-12 // rotation check
)

// CoreKind selects the core architecture.
type CoreKind int

const (
	// CoreSphere is the sphere bearing core K.
	CoreSphere CoreKind = iota
	// CoreSpider is the printed spider core S.
	CoreSpider
)

// String returns "sphere" or "spider".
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

// DefaultParams returns the default parameters: the sphere core.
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

// inRange reports lo <= v <= hi with the permissive tolerance. NaN and infinities fail.
func inRange(v, lo, hi float64) bool {
	return v >= lo-rangeTolerance && v <= hi+rangeTolerance
}

// Validate checks every field against its range.
func (p Params) Validate() error {
	if p.Core != CoreSphere && p.Core != CoreSpider {
		return fmt.Errorf("cubepuzzle: Core must be CoreSphere or CoreSpider, got %d", int(p.Core))
	}
	fields := []struct {
		name      string
		v, lo, hi float64
	}{
		{"RadialClearance", p.RadialClearance, 0.45, 0.60},
		{"SideClearance", p.SideClearance, 0.45, 0.60},
		{"FaceRound", p.FaceRound, 2.5, 3.0},
		{"InnerRound", p.InnerRound, 5.0, math.Min(6.0, p.FaceRound+3.0)},
		{"CenterInnerRound", p.CenterInnerRound, p.FaceRound + 1.0, p.FaceRound + 3.0},
		{"CenterRadialGap", p.CenterRadialGap, 0.25, 0.40},
		{"CenterAxialGap", p.CenterAxialGap, 0.25, 0.40},
		{"TileBead", p.TileBead, 0, 0.20},
	}
	for _, f := range fields {
		if !inRange(f.v, f.lo, f.hi) {
			return fmt.Errorf("cubepuzzle: %s must be from %g to %g mm, got %g", f.name, f.lo, f.hi, f.v)
		}
	}
	return nil
}

// Dimensions are the values Derive computes from Params.
type Dimensions struct {
	Rout, RK, TongueHalfWidth, CenterBoreRadius, CenterBoreTop, CenterTubeEnd, CenterShoulder float64
	PocketFloor, TileUnderside, HeadToTileGap                                                 float64
	JointTilt, BluntRadius                                                                    float64 // degrees, mm; 0 for CoreSpider
	JunctionMargin                                                                            float64
	J1Rounded                                                                                 bool               // J1 is the six-edge loop inside the J1 round box: the model rounds it
	LobeRound                                                                                 float64            // J2 round radius: LobeRootRound, or LobeRootRoundWide where that would end at the arm corner
	CenterSites                                                                               [6]m2fastener.Site // order -Z, +Z, -X, +X, -Y, +Y
	JointSites                                                                                [2]m2fastener.Site // zero for CoreSpider
	CornerSigns                                                                               [8]r3.Vec
	EdgeDirs                                                                                  [12]r3.Vec
	CenterAxes                                                                                [6]r3.Vec // placement order
}

// Derive validates the parameters and computes the derived dimensions. It makes no geometry call.
func (p Params) Derive() (Dimensions, error) {
	if err := p.Validate(); err != nil {
		return Dimensions{}, err
	}
	var dm Dimensions
	dm.Rout = Ru - p.RadialClearance
	dm.RK = Rin - p.RadialClearance
	dm.TongueHalfWidth = FootPlane - p.SideClearance
	dm.CenterBoreRadius = SleeveJournalRadius + p.CenterRadialGap
	dm.CenterBoreTop = dm.CenterBoreRadius + boreTopLeg
	dm.CenterTubeEnd = Seat + p.CenterAxialGap
	dm.CenterShoulder = SleeveFlangeStart - p.CenterAxialGap
	dm.PocketFloor = HalfSize - PocketDepth
	dm.TileUnderside = HalfSize - TileThickness
	dm.HeadToTileGap = dm.TileUnderside - SleeveTop
	dm.JunctionMargin = dm.TongueHalfWidth - (EdgeHalfLength - p.InnerRound)
	dm.J1Rounded = p.InnerRound <= J1MaxInnerRound+rangeTolerance &&
		p.RadialClearance <= J1MaxRadialClearance+rangeTolerance && j1Loop(p, dm) != nil
	if p.Core == CoreSphere {
		tilt := math.Asin(jointOffset * math.Sqrt2 / dm.RK)
		dm.JointTilt = tilt * 180 / math.Pi
		dm.BluntRadius = 3.2/math.Cos(tilt) + 0.6
	}
	dm.CornerSigns = cornerTargets
	dm.EdgeDirs = edgeTargets
	dm.CenterAxes = centerTargets
	for i, u := range dm.CenterAxes {
		dm.CenterSites[i] = centerSite(p.Core, u)
	}
	if p.Core == CoreSphere {
		dm.JointSites = jointSites()
	}

	if !(dm.JunctionMargin >= minJunctionMargin-rangeTolerance) {
		return Dimensions{}, fmt.Errorf("cubepuzzle: JunctionMargin must be at least %g mm, got %g",
			minJunctionMargin, dm.JunctionMargin)
	}
	lobe, err := lobeRound(p, dm)
	if err != nil {
		return Dimensions{}, err
	}
	dm.LobeRound = lobe
	if !(dm.CenterBoreTop <= SleeveFlangeRadius-0.2+rangeTolerance) {
		return Dimensions{}, fmt.Errorf("cubepuzzle: CenterBoreTop must be at most %g mm, got %g",
			SleeveFlangeRadius-0.2, dm.CenterBoreTop)
	}
	if margin := pocketMargin(p); !(margin >= minPocketMargin-rangeTolerance) {
		return Dimensions{}, fmt.Errorf("cubepuzzle: pocket margin must be at least %g mm, got %g",
			minPocketMargin, margin)
	}
	if err := checkRotations(); err != nil {
		return Dimensions{}, err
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

// pocketMargin is the smaller of the side margin and the corner margin of the pocket inside the center face's flat
// region.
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

// centerSite returns the bolt site of the center whose outward axis is u.
func centerSite(core CoreKind, u r3.Vec) m2fastener.Site {
	var corner r3.Vec
	switch {
	case u.Z != 0 && core == CoreSphere:
		corner = r3.NewVec(1, 0, 0)
	case u.Z != 0:
		corner = r3.NewVec(1/math.Sqrt2, 1/math.Sqrt2, 0)
	case u.X != 0 && core == CoreSphere:
		corner = r3.NewVec(0, 1, 0)
	case u.X != 0:
		corner = r3.NewVec(0, 0, 1)
	case core == CoreSphere:
		corner = r3.NewVec(1, 0, 0)
	default:
		corner = r3.NewVec(0, 0, 1)
	}
	return m2fastener.Site{
		Head:   u.Scale(SleeveTop),
		Dir:    u.Scale(-1),
		Corner: corner,
		Length: CenterBoltLength,
		Cavity: SleeveTop - centerCavityOffset,
	}
}

// jointSites returns the two joint bolt sites of the K core.
func jointSites() [2]m2fastener.Site {
	site := func(x, y float64) m2fastener.Site {
		return m2fastener.Site{
			Head:   r3.NewVec(x, y, jointHeadHeight),
			Dir:    r3.NewVec(0, 0, -1),
			Corner: r3.NewVec(1, 0, 0),
			Length: JointBoltLength,
			Cavity: jointCavity,
		}
	}
	return [2]m2fastener.Site{site(jointOffset, jointOffset), site(-jointOffset, -jointOffset)}
}
