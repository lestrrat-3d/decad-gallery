package disclock

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// cellZ returns the front face of disc cell i: the disc with its axial gap on each side.
func cellZ(i int) float64 { return firstDiscZ - discGap + float64(i)*discPitch }

// gateAngle returns the home angle of the gate of the disc that a station cut of cut sets.
func gateAngle(cut float64) float64 { return sidebarAngle - Advance(cut) }

// disc builds code disc i in its home pose: the Ø36 blank, the key bore, its gate and its mark holes.
func (b *builder) disc(i int, cut float64) (*decad.Body, error) {
	z := firstDiscZ + float64(i)*discPitch
	s, err := sketchAt(r3.Vec{Z: z}, 0)
	if err != nil {
		return nil, err
	}
	circle(s, s.Origin(), discRadius)
	if err := roundedSector(s, reliefRadius, driveBore, -faceGap, keySector+faceGap, cornerRound); err != nil {
		return nil, err
	}
	body, err := b.extrude(s, 1, discThickness)
	if err != nil {
		return nil, fmt.Errorf("disc blank: %w", err)
	}
	// The rim takes the chamfer; the bore's radial faces stay sharp, as the key turns and resets the disc on them.
	if body, err = b.finish(body, r3.Vec{Z: 1}, []float64{z, z + discThickness}, edgefinish.Long(edgefinish.Outer)); err != nil {
		return nil, fmt.Errorf("disc rim chamfer: %w", err)
	}
	// Look-alike marks: disc i has i+1 through holes, each cut from its own sketch on the disc's axis.
	for k := range i + 1 {
		m, err := sketchAt(r3.Vec{Z: z - 1}, 0)
		if err != nil {
			return nil, err
		}
		x, y := polar(markRadius, markFrom+markStep*float64(k))
		holeAt(m, x, y, markHole/2)
		if body, err = b.cut(body, m, 0, discThickness+2); err != nil {
			return nil, fmt.Errorf("disc mark %d: %w", k+1, err)
		}
	}
	g, err := sketchAt(r3.Vec{Z: z - 1}, gateAngle(cut))
	if err != nil {
		return nil, err
	}
	half := gateWidth / 2
	reach := 4.0
	polygon(g, [2]float64{gateFloor, -half}, [2]float64{gateFloor + reach, -half - reach},
		[2]float64{gateFloor + reach, half + reach}, [2]float64{gateFloor, half})
	return b.cut(body, g, 0, discThickness+2)
}

// key builds the key at home: a sector bit printed on its reset face, a narrow neck through the housing's keyway and
// a flat head outside it.
func (b *builder) key(cuts [3]float64) (*decad.Body, error) {
	neckZ := -keyHeadGap - 0.5
	s, err := sketchAt(r3.Vec{Z: neckZ}, 0)
	if err != nil {
		return nil, err
	}
	// The bit keeps clear of the axis, so the band cuts can run past it without meeting an edge there.
	bitLoop(s)
	body, err := b.extrude(s, 0, keyTipZ-neckZ)
	if err != nil {
		return nil, fmt.Errorf("key bit: %w", err)
	}
	// A half-round blank fills out the neck: it lies on the print bed like the bit, so its only flat side is the bed.
	d, err := sketchAt(r3.Vec{Z: neckZ}, 0)
	if err != nil {
		return nil, err
	}
	outline(d, []vertex{arcFrom(neckRadius+1, 0, 0, 0), pt(-neckRadius-1, 0)})
	blank, err := b.extrude(d, 0, neckTop+0.15-neckZ)
	if err != nil {
		return nil, fmt.Errorf("key neck blank: %w", err)
	}
	h, err := sketchOn(r3.Vec{}, r3.Vec{Z: 1}, r3.Vec{X: 1})
	if err != nil {
		return nil, err
	}
	z0, z1, w := -keyHeadGap-keyHeadLength, -keyHeadGap, keyHeadWidth/2
	polygon(h, [2]float64{z0, -w}, [2]float64{z1, -w}, [2]float64{z1, w}, [2]float64{z0, w})
	holeAt(h, z0+6, 0, 3.5)
	head, err := b.extrude(h, 1, keyHeadThick)
	if err != nil {
		return nil, fmt.Errorf("key head: %w", err)
	}
	// The head's sides, bottom and finger hole take the chamfer. Its top edge stays sharp: the neck's groove leaves
	// only two short runs of it, and a chamfer there would meet the neck cut's rims.
	headTop := func(e *decad.Edge) bool {
		return math.Abs(e.Start().Position().Value.Z-z1) < 1e-6 && math.Abs(e.End().Position().Value.Z-z1) < 1e-6
	}
	faces := []float64{0, keyHeadThick}
	if head, _, err = edgefinish.ChamferExcept(b.ctx, head, r3.Vec{Y: 1}, faces, edgefinish.Outer, headTop,
		edgefinish.MinChamfer); err != nil {
		return nil, fmt.Errorf("key head chamfer: %w", err)
	}
	if head, err = b.finish(head, r3.Vec{Y: 1}, faces, edgefinish.Inner); err != nil {
		return nil, fmt.Errorf("key finger hole chamfer: %w", err)
	}
	if body, err = b.union(body, blank, head); err != nil {
		return nil, fmt.Errorf("join key head: %w", err)
	}
	// The neck cut turns the key down to a half-round neck from a shallow groove in the head up to the front band.
	// It sweeps the half of the turn above the bed and a little more, so its ends never meet the key. Its rounded
	// corners leave fillets where the neck meets the groove's floor and the front band's underside, and round the
	// groove's outer corner.
	n, err := meridianAt(-faceGap)
	if err != nil {
		return nil, err
	}
	low := -keyHeadGap - neckGroove
	if err := roundedOutline(n, []vertex{rounded(pt(neckRadius, low), cornerRound),
		rounded(pt(keyRadius+1, low), cornerRound), pt(keyRadius+1, bandUnder),
		rounded(pt(neckRadius, bandUnder), cornerRound)}); err != nil {
		return nil, err
	}
	if body, err = b.cutRevolve(body, n, 0, r3.Vec{}, r3.Vec{Z: 1},
		decad.AngleExtent{A: units.Degrees(180 + 2*faceGap), Dir: decad.Along}); err != nil {
		return nil, fmt.Errorf("key neck: %w", err)
	}
	// The front band picks up the carrier's front wall. Station 1 starts just above that wall, so no wide land can
	// reach the wall's notch. A first station that keeps more of the key than the front band would end its cut on
	// the band's top face, which Decad refuses, so it reaches bandOverlap down into the band, where the band's cut has
	// already removed everything. The band's cut starts nearer the axis and reaches further, so the two cuts share no
	// face. A band rounds the inside corners its cut face makes with the key's lands.
	firstStation := carrierWallZ1 + 0.1
	// The disc and carrier faces the key drives lie close above and below these corners, so the front band and
	// station 1 round their inside corners there with undercuts, which leave nothing beyond a driving face. The band
	// undercuts its foot into the neck, and its top into station 1 when station 1 keeps more of the key; otherwise
	// station 1 undercuts its foot into the band.
	top, foot := 0.0, 0.0
	if cuts[0] > frontBand {
		top = -cornerRound
	} else {
		foot = -cornerRound
	}
	if body, err = b.bandCut(body, frontBand, neckTop, firstStation, -1.2, keyRadius+1.2, -cornerRound, top); err != nil {
		return nil, fmt.Errorf("key front band: %w", err)
	}
	for i, cut := range cuts {
		z0 := cellZ(i) - stationReach
		if i == 0 {
			z0 = firstStation
			if cut > frontBand {
				z0 -= bandOverlap
			}
		}
		z1 := cellZ(i) + discThickness + 2*discGap + stationReach
		if i == len(cuts)-1 {
			// The last station runs out through the tip, which lies too close above disc 3's cell to keep a land.
			z1 = keyTipZ + 1
		}
		low := cornerRound
		if i == 0 {
			low = foot
		}
		if body, err = b.bandCut(body, cut, z0, z1, -1, keyRadius+1, low, cornerRound); err != nil {
			return nil, fmt.Errorf("key station %d: %w", i+1, err)
		}
	}
	// The bit stops at bitTipZ, short of the rear cap. Only a stub of its last station's section, cut down to
	// tipStub, runs on into the cap's pilot. A 45 degree chamfer joins the stub to the bit's tip face, so the inside
	// corner there turns 45 degrees on every print layer.
	m, err := meridianAt(0)
	if err != nil {
		return nil, err
	}
	polygon(m, [2]float64{tipStub, keyTipZ + 1}, [2]float64{tipStub, bitTipZ + 0.35},
		[2]float64{tipStub + 0.35, bitTipZ}, [2]float64{keyRadius + 1, bitTipZ}, [2]float64{keyRadius + 1, keyTipZ + 1})
	if body, err = b.cutRevolve(body, m, 0, r3.Vec{}, r3.Vec{Z: 1}, decad.FullRevolution{}); err != nil {
		return nil, fmt.Errorf("key tip stub: %w", err)
	}
	return body, nil
}

// bandCut removes the key beyond its cut face at face degrees from z0 to z1: a box that starts u0 along the face
// from the axis, behind it when negative, and runs out along the face, reaching reach past the face.
//
// low and high treat the inside corners the cut face makes with a land below z0 or above z1. A positive value rounds
// the box's corner, which leaves a fillet of that radius on the key. A negative value cuts an undercut instead: a
// half round of that radius into the land, tangent to the face, which rounds the corner without leaving any key
// beyond the face plane. Zero leaves the corner square, where no land stands beyond the face.
func (b *builder) bandCut(body *decad.Body, face, z0, z1, u0, reach, low, high float64) (*decad.Body, error) {
	s, err := sketchOn(direction(face).Scale(u0), direction(face+90), r3.Vec{Z: 1})
	if err != nil {
		return nil, err
	}
	var vs []vertex
	switch {
	case low < 0:
		vs = append(vs, arcFrom(0, z0, -low, z0), pt(-2*low, z0))
	default:
		vs = append(vs, rounded(pt(0, z0), low))
	}
	vs = append(vs, pt(reach, z0), pt(reach, z1))
	switch {
	case high < 0:
		vs = append(vs, arcFrom(-2*high, z1, -high, z1), pt(0, z1))
	default:
		vs = append(vs, rounded(pt(0, z1), high))
	}
	if err := roundedOutline(s, vs); err != nil {
		return nil, err
	}
	return b.cut(body, s, 0, keyRadius+2-u0)
}

// bitLoop draws the key bit's section: the sector from 0 to keySector out to keyRadius, clear of the axis by bitCore.
// The key prints on its side with the sector's 0 degree face on the bed, so the relief's roof is a teardrop: two 45
// degree lines from the relief round's 45 and 135 degree points meet over the axis, and nothing over the relief
// leans past 45 degrees.
func bitLoop(s *sketch.Sketch) {
	ax, ay := polar(keyRadius, 0)
	bx, by := polar(keyRadius, keySector)
	cx, cy := polar(bitCore, keySector)
	dx, dy := polar(bitCore, 45)
	outline(s, []vertex{pt(bitCore, 0), arcFrom(ax, ay, 0, 0), pt(bx, by), pt(cx, cy), pt(0, bitCore*math.Sqrt2),
		cwArcFrom(dx, dy, 0, 0)})
}

// carrier builds the turning cartridge: a cup with the key's front wall, the sidebar slot and the slots that key the
// separators and the rear cap.
func (b *builder) carrier() (*decad.Body, error) {
	body, err := b.cylinder(0, 0, carrierRadius, carrierZ0, carrierZ1)
	if err != nil {
		return nil, err
	}
	if body, err = b.cutCylinder(body, 0, 0, carrierBore, carrierWallZ1, carrierZ1+1); err != nil {
		return nil, fmt.Errorf("carrier bore: %w", err)
	}
	// Both rims take the chamfer before the key notch is cut: the key's front band drives the carrier on the notch's
	// radial faces, so they stay sharp.
	if body, err = b.finish(body, r3.Vec{Z: 1}, []float64{carrierZ0, carrierZ1}, edgefinish.Long(edgefinish.All)); err != nil {
		return nil, fmt.Errorf("carrier rim chamfer: %w", err)
	}
	s, err := sketchAt(r3.Vec{Z: carrierZ0 - 1}, 0)
	if err != nil {
		return nil, err
	}
	if err := roundedSector(s, reliefRadius, driveBore, -faceGap, 180+faceGap, cornerRound); err != nil {
		return nil, err
	}
	if body, err = b.cut(body, s, 0, carrierWallZ1-carrierZ0+2); err != nil {
		return nil, fmt.Errorf("carrier key notch: %w", err)
	}
	if body, err = b.cutRadialBox(body, sidebarAngle, carrierBore-0.5, carrierRadius+1, slotWidth, carrierWallZ1,
		rearCapZ0, 0, 0); err != nil {
		return nil, fmt.Errorf("sidebar slot: %w", err)
	}
	for _, a := range []float64{0, 180} {
		if body, err = b.postSlot(body, a); err != nil {
			return nil, fmt.Errorf("post slot: %w", err)
		}
	}
	return body, nil
}

// postSlot cuts the slot at angle a that keys a ring's tab: rounded at its floor, with a 45 degree mouth chamfer of
// slotMouth on the bore that clears the tab's root fillets.
func (b *builder) postSlot(body *decad.Body, a float64) (*decad.Body, error) {
	s, err := sketchAt(r3.Vec{Z: firstRingZ}, a)
	if err != nil {
		return nil, err
	}
	h, m, w := postSlotWidth/2, carrierBore-0.1, postSlotWidth/2+slotMouth+0.1
	if err := roundedOutline(s, []vertex{
		pt(carrierBore-0.5, -w), pt(m, -w), pt(m+slotMouth+0.1, -h), rounded(pt(postSlotOuter, -h), cornerRound),
		rounded(pt(postSlotOuter, h), cornerRound), pt(m+slotMouth+0.1, h), pt(m, w), pt(carrierBore-0.5, w),
	}); err != nil {
		return nil, err
	}
	return b.cut(body, s, 0, carrierZ1+1-firstRingZ)
}

// plate builds a ring or plate of radius ringRadius from z0 to z1 with the two tabs that key it to the carrier, drawn
// as one outline.
func (b *builder) plate(z0, z1, bore float64) (*decad.Body, error) {
	s, err := sketchAt(r3.Vec{Z: z0}, 0)
	if err != nil {
		return nil, err
	}
	h := tabWidth / 2
	x0 := math.Sqrt(ringRadius*ringRadius - h*h)
	if err := roundedOutline(s, []vertex{
		rounded(pt(x0, -h), tabRoot), rounded(pt(tabOuter, -h), tabTip), rounded(pt(tabOuter, h), tabTip),
		rounded(arcFrom(x0, h, 0, 0), tabRoot), rounded(pt(-x0, h), tabRoot), rounded(pt(-tabOuter, h), tabTip),
		rounded(pt(-tabOuter, -h), tabTip), rounded(arcFrom(-x0, -h, 0, 0), tabRoot),
	}); err != nil {
		return nil, err
	}
	holes := 0
	if bore > 0 {
		circle(s, s.Origin(), bore)
		holes = 1
	}
	return b.extrude(s, holes, z1-z0)
}

// separator builds ring k with its two posts, which carry the next ring at one disc pitch.
func (b *builder) separator(k int) (*decad.Body, error) {
	z := firstRingZ + float64(k)*discPitch
	ring, err := b.plate(z, z+ringThickness, ringBore)
	if err != nil {
		return nil, fmt.Errorf("separator ring: %w", err)
	}
	if ring, err = b.finish(ring, r3.Vec{Z: 1}, []float64{z, z + ringThickness}, edgefinish.Long(edgefinish.All)); err != nil {
		return nil, fmt.Errorf("separator chamfer: %w", err)
	}
	parts := []*decad.Body{ring}
	top := z + ringThickness
	for _, a := range []float64{0, 180} {
		s, err := sketchAt(r3.Vec{Z: top - 0.5}, a)
		if err != nil {
			return nil, err
		}
		// The post stands postInset inside the tab's outline, clear of the tab's chamfer.
		radialBox(s, postInner, tabOuter-postInset, tabWidth-2*postInset)
		post, err := b.extrude(s, 0, discPitch-ringThickness+0.5)
		if err != nil {
			return nil, fmt.Errorf("separator post: %w", err)
		}
		parts = append(parts, post)
	}
	body, err := b.union(parts...)
	if err != nil {
		return nil, err
	}
	return b.cutRadialBox(body, sidebarAngle, notchInner, ringRadius+1, notchWidth, z-1, z+ringThickness+1, cornerRound,
		0)
}

// rearCap builds the plate that closes the carrier, the column through the housing ceiling and the two cam lobes.
func (b *builder) rearCap() (*decad.Body, error) {
	body, err := b.plate(rearCapZ0, carrierZ1, 0)
	if err != nil {
		return nil, fmt.Errorf("rear cap plate: %w", err)
	}
	if body, err = b.finish(body, r3.Vec{Z: 1}, []float64{rearCapZ0, carrierZ1}, edgefinish.Long(edgefinish.All)); err != nil {
		return nil, fmt.Errorf("rear cap chamfer: %w", err)
	}
	// The key pilot's tool carries its own MinChamfer at the mouth, as the plate's chamfer leaves no second one.
	m, err := meridianAt(0)
	if err != nil {
		return nil, err
	}
	c := edgefinish.MinChamfer
	outline(m, []vertex{pt(0, rearCapZ0-1), pt(pilotRadius+c+1, rearCapZ0-1), pt(pilotRadius, rearCapZ0+c),
		pt(pilotRadius, rearCapZ0+pilotDepth), pt(0, rearCapZ0+pilotDepth)})
	if body, err = b.cutRevolve(body, m, 0, r3.Vec{}, r3.Vec{Z: 1}, decad.FullRevolution{}); err != nil {
		return nil, fmt.Errorf("key pilot: %w", err)
	}
	column, err := b.cylinder(0, 0, columnRadius, carrierZ1-0.5, camZ+lobeHalf)
	if err != nil {
		return nil, fmt.Errorf("cam column: %w", err)
	}
	parts := []*decad.Body{body, column}
	for _, span := range [][2]float64{{shortLobeFrom, shortLobeTo}, {wideLobeFrom, wideLobeTo}} {
		lobe, err := b.lobe(span[0], span[1])
		if err != nil {
			return nil, fmt.Errorf("cam lobe: %w", err)
		}
		parts = append(parts, lobe)
	}
	return b.union(parts...)
}

// lobe builds the cam lobe from angle from to angle to: a flat-topped lobe on a 45 degree gusset, so it prints on the
// column without support. Its top outer corner is rounded to the chamber's corner round less the chamber gap, so the
// two rounds share a centre and keep the gap.
func (b *builder) lobe(from, to float64) (*decad.Body, error) {
	s, err := meridianAt(from)
	if err != nil {
		return nil, err
	}
	inner, under, top := columnRadius-0.5, camZ-lobeHalf, camZ+lobeHalf
	if err := roundedOutline(s, []vertex{pt(inner, under-(lobeOuter-inner)), pt(lobeOuter, under),
		rounded(pt(lobeOuter, top), cornerRound-chamberGap), pt(inner, top)}); err != nil {
		return nil, err
	}
	return b.revolveZ(s, to-from)
}

// sidebar builds the bar in its locked pose: both ends chamfered at 45 degrees so the housing groove can push it in
// and the disc gates can push it out.
func (b *builder) sidebar() (*decad.Body, error) {
	s, err := sketchAt(r3.Vec{Z: barZ0}, sidebarAngle)
	if err != nil {
		return nil, err
	}
	h, c := barWidth/2, barChamfer
	polygon(s,
		[2]float64{barInner, -h + c}, [2]float64{barInner + c, -h}, [2]float64{barOuter - c, -h},
		[2]float64{barOuter, -h + c}, [2]float64{barOuter, h - c}, [2]float64{barOuter - c, h},
		[2]float64{barInner + c, h}, [2]float64{barInner, h - c})
	return b.extrude(s, 0, barZ1-barZ0)
}
