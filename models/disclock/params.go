// Package disclock builds a printable three-disc disc-detainer padlock. The key sets three code discs, a sidebar
// drops into their aligned gates as the carrier turns, and a two-lobe cam on the carrier frees the shackle.
package disclock

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/m5fastener"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// Dimensions in millimetres and degrees. The lock axis is +Z, from the key face toward the shackle. Angles turn
// counter-clockwise about +Z, which is clockwise for a user facing the key. See instructions.md.
const (
	// Discs and key.
	discRadius    = 18.0
	discThickness = 4.0
	markRadius    = 11.0  // circle of the discs' look-alike mark holes
	markFrom      = 200.0 // angle of a disc's first mark hole, clear of the bore and the gate
	markStep      = 25.0  // angle between mark holes
	markHole      = 1.5   // mark hole diameter
	discGap       = 0.5   // axial gap on each face of a disc
	discPitch     = 7.6
	firstDiscZ    = 6.85
	keyRadius     = 6.5
	bitCore       = 0.6 // the key bit's relief round the axis, inside the discs' 2.4 mm relief
	neckRadius    = 4.5
	boreRadius    = 6.85 // the housing keyway's outer radius
	// driveBore is the outer radius of the disc bores and the carrier's notch. Their corner rounds start past the
	// key's radius, so the key's driving faces meet only their flat faces.
	driveBore    = keyRadius + cornerRound + 0.05
	reliefRadius = 2.4 // relief at the centre of every key bore
	faceGap      = 5.0 // angular play of the key in every bore, on each side
	keySector    = 135.0
	frontBand    = 90.0 // the key's band in the carrier's front wall
	pickup       = 180.0 + faceGap - frontBand
	keyHeadGap   = 0.8                           // the head's top face to the housing's front face; the neck's foot fillet stays below the face
	neckTop      = 3.15                          // top of the half-round neck and foot of the front band, 0.2 below the carrier
	bandUnder    = 3.8                           // the front band's full radius starts here, above the neck's top fillet
	neckGroove   = 0.7                           // depth of the groove the neck cut leaves in the head's top face
	bitTipZ      = rearCapZ0 - 0.35              // the bit stops a Regular gap short of the rear cap
	keyTipZ      = rearCapZ0 + pilotDepth - 0.35 // the tip stub stops a Regular gap short of the pilot's floor
	// tipStub is the radius of the stub on the key's tip that runs in the rear cap's pilot. It keeps a Regular gap
	// inside the discs' relief, and the pilot it needs, 4.8 across, prints its roof as a bridge.
	tipStub       = reliefRadius - 0.35
	pilotRadius   = tipStub + 0.35
	stationReach  = 0.3 // a key station runs this far past each face of its disc cell
	bandOverlap   = 0.2 // how far a first key station keeping more than the front band reaches into it
	keyHeadLength = 20.0
	keyHeadWidth  = 24.0
	keyHeadThick  = 5.0

	// Gates and sidebar. The sidebar stands at carrier angle 90.
	sidebarAngle = 90.0
	gateFloor    = 15.5
	gateWidth    = 3.4 // at the floor; the flanks open at 45 degrees
	barInner     = 18.6
	barOuter     = 25.1
	barWidth     = 4.0
	barChamfer   = 1.0
	barZ0        = 6.7
	barZ1        = 26.2
	slotWidth    = 4.7
	grooveFloor  = 25.4
	grooveWidth  = 2.7

	// Carrier, separators and rear cap.
	carrierRadius = 23.0
	carrierBore   = 18.5
	carrierZ0     = 3.35
	carrierWallZ1 = 6.35
	carrierZ1     = 29.55
	ringRadius    = 18.15
	ringBore      = 7.2
	ringThickness = 2.6
	firstRingZ    = 11.35
	tabOuter      = 20.6
	tabWidth      = 4.0
	postInner     = 18.85
	postInset     = 0.6 // a post's sides and end inside its tab's outline, past the tab's 0.5 mm chamfer
	postSlotOuter = 20.95
	postSlotWidth = 4.4
	notchInner    = 15.3
	notchWidth    = 5.0
	rearCapZ0     = 26.55
	pilotDepth    = 1.0 // the pilot lies under the cam column, which backs the cap there
	columnRadius  = 4.0 // leaves 2.25 of wall between the column bore and each leg hole after both seam chamfers
	lobeOuter     = 9.65
	lobeHalf      = 1.5 // half the lobe's height
	camZ          = 49.25
	shortLobeFrom = -20.0
	shortLobeTo   = 20.0
	wideLobeFrom  = 118.0
	wideLobeTo    = 195.0
	camTravel     = 47.0

	// Housing.
	// The block reaches 2.0 past the M5 pockets' flats (4.26 from a bolt's axis) and its corner chamfers, and the
	// front half stands 2.0 past the sidebar groove's floor. The back half ends 0.1 past the bolts' tips, so each bolt
	// runs through its whole nut and stays inside the face.
	bodyHalfX    = boltX + 4.26 + 2.0 + bodyChamfer
	frontHalfY   = grooveFloor + 2.0
	backHalfY    = boltLength + 3.5 - frontHalfY + 0.1 // 3.5 is the M5 head pocket's depth
	bodyTop      = camZ + 5.0
	bodyChamfer  = 4.0 // leg of the 45 degree chamfer on each half's two bed edges
	frontWall    = 3.0
	housingBore  = 23.5
	ceilingZ     = 29.9
	columnBore   = columnRadius + 0.4
	chamberOuter = 10.0
	chamberGap   = 0.35
	// The chamber floor lies 0.9 under the lobe's lowest point on the column, so the column bore and the floor leave
	// it a Regular gap, and 1.8 under the short leg hole's floor.
	chamberFloor = camZ - lobeHalf - (lobeOuter - columnRadius) - 0.9
	columnTop    = camZ + lobeHalf + chamberGap + 0.5
	// The short chamber starts 5 degrees before its lobe: 0.38 at the column bore, where the lobe's side face comes
	// nearest the chamber's end.
	shortChamberFrom = shortLobeFrom - 5
	wideChamberFrom  = wideLobeFrom - 5
	// The groove's ends close in 45 degree ramps from half width grooveOpen, just past where the groove's sides meet the
	// bore (3.51), to a flat end of half width grooveFlat. Each ramp lies a Regular gap past the bar's end, so the bar's
	// sideways travel in the groove never meets a ramp. The flat end is 0.35 narrower than the groove's floor, so on
	// every print layer a ramp's two 45 degree turns lie at least 0.49 apart, never one square corner.
	grooveFlat = grooveWidth/2 - 0.35
	grooveOpen = grooveWidth/2 + grooveFloor - housingBore + 0.3
	grooveRun  = grooveOpen - grooveFlat
	grooveZ0   = barZ0 - barGap - grooveRun
	grooveZ1   = barZ1 + barGap + grooveRun
	barGap     = 0.35

	// Corners. cornerRound rounds inside corners and the tool corners that make them, above the 0.5 mm the corner rule
	// asks. tabRoot rounds the roots of the tabs that key the rings and rear cap to the carrier: the largest radius
	// that keeps the tabs' fit in the carrier's slots, whose mouths are chamfered by slotMouth to make room for it.
	cornerRound = 0.6
	tabRoot     = 1.0
	tabTip      = 1.0
	slotMouth   = 0.7

	// Shackle. A 9 mm section swept along the short leg, the bow and the long leg: round, but for a flat on its -Y
	// side that it prints on. The cam lobes reach 1.65 mm into each leg, leaving a 5 mm core in the captive groove.
	legX      = 12.5
	legRadius = 4.5
	// legFlat is the print flat's distance from the centre line: a chord 6.36 wide where the round leans 45 degrees,
	// so no part of the section stands outside the round.
	legFlat    = legRadius / math.Sqrt2
	legHole    = legRadius + 0.35
	shortLegZ0 = camZ - 5.65
	lift       = 12.0
	longLegZ0  = shortLegZ0 - lift
	bowZ       = bodyTop + 22.0
	grooveCore = 2.5 // legX less the groove's reach from the cam axis: the lobe's tip plus a Regular gap
	grooveTop  = camZ + 2.2
	// The short leg's hole floor lies a corner round below the leg's foot: its 0.6 round, centred 0.25 inside the
	// foot's edge, then keeps the Regular gap to that edge.
	legHoleGap  = cornerRound
	grooveBevel = 0.6 // the 45 degree bevel where a groove's top meets its core

	// Bridges. Each housing half prints on the face its head or nut pockets open to, so each pocket's floor is a roof
	// over the bed. A slot one bridgeLayer deep runs past both hex corners, bridgeSlot wide; above it a square
	// bridgeSquare across rounded by cornerRound, then the bolt hole. Each layer's roof is then strips no wider than 6
	// mm that the printer bridges between walls, instead of one ring round the hole. The slot is wide enough that the
	// head pocket's strips, cut off where its floor round turns steeper than 45 degrees, stay under 6 mm long. The
	// square stands 0.025 past the slot's sides, so its sides rest on the first layer's strips and leave no ledge over
	// the slot.
	bridgeLayer  = 0.4
	bridgeDip    = 0.1 // how far below the pocket's floor the slot starts, so its end cuts the floor's round at an angle
	bridgeSlot   = 2*m5fastener.HoleRadius + 0.3
	bridgeReach  = 5.2 // from the bolt's axis along the corners, 0.3 past the larger pocket's corners
	bridgeSquare = bridgeSlot + 0.05

	// Fasteners.
	boltX      = 28.9 // 2.1 of wall between the lower bolts' holes and the bore's seam chamfer
	boltLength = 50.0
)

var boltZ = [2]float64{8, 46}

// Params selects the key's three station cuts: the angle of each station's driving face, front to back.
type Params struct {
	KeyCuts [3]float64
}

// codes are the station cuts a key may carry. Each sets its disc 25 degrees apart from the next.
var codes = [3]float64{75, 100, 125}

// DefaultParams returns the key that opens the lock.
func DefaultParams() Params {
	return Params{KeyCuts: [3]float64{codes[0], codes[1], codes[2]}}
}

// Validate requires every cut to be one of the three codes.
func (p Params) Validate() error {
	for i, cut := range p.KeyCuts {
		if cut != codes[0] && cut != codes[1] && cut != codes[2] {
			return fmt.Errorf("key cut %d is %g degrees; want one of %v", i+1, cut, codes)
		}
	}
	return nil
}

// Advance returns how far the key turns a disc driven by a station cut to cut, by the time it picks up the carrier.
func Advance(cut float64) float64 { return cut - 45 }

// NewDocument gives the lock's curved cuts a certified chain budget.
func NewDocument() *decad.Document {
	return decad.New(decad.WithChainTolerance(units.Millimeters(0.01)))
}

// Part is one body of the lock.
type Part struct {
	Name      string
	Container string // the body container the part is filed in
	Body      *decad.Body
	// PrintUp points away from the print bed in the part's print orientation; zero for bought hardware.
	PrintUp r3.Vec
}

// Kit holds every body of the lock in its locked pose with the key inserted.
type Kit struct {
	Parts      []Part
	Housing    [2]Part
	Carrier    Part
	RearCap    Part
	Discs      [3]Part
	Separators [2]Part
	Sidebar    Part
	Key        Part
	Shackle    Part
	Bolts      [4]Part
	Nuts       [4]Part
	// Cuts are the station cuts of Key.
	Cuts [3]float64
}
