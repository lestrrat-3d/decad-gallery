package disclock

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/decad-gallery/internal/m5fastener"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// boltSites returns the four M5 bolts that clamp the housing halves, heads on the +Y face.
func boltSites() []m5fastener.Site {
	var sites []m5fastener.Site
	for _, z := range boltZ {
		for _, x := range []float64{-boltX, boltX} {
			sites = append(sites, m5fastener.Site{
				Head: r3.Vec{X: x, Y: frontHalfY, Z: z}, Dir: r3.Vec{Y: -1}, Corner: r3.Vec{Z: 1}, Length: boltLength,
			})
		}
	}
	return sites
}

// halfY returns how far the half on side reaches from the seam.
func halfY(side float64) float64 {
	if side > 0 {
		return frontHalfY
	}
	return backHalfY
}

// housing builds the two halves of the body, split on Y = 0, each with its share of every cavity. Index 0 is the -Y
// half with the nut pockets; index 1 is the +Y half with the bolt heads and the sidebar groove.
func (b *builder) housing() ([2]*decad.Body, error) {
	var halves [2]*decad.Body
	for i, side := range []float64{-1, 1} {
		half, err := b.housingHalf(side)
		if err != nil {
			return halves, err
		}
		halves[i] = half
	}
	return halves, nil
}

func (b *builder) housingHalf(side float64) (*decad.Body, error) {
	s, err := sketchAt(r3.Vec{}, 0)
	if err != nil {
		return nil, err
	}
	// The outline bevels its two seam corners by MinChamfer, which chamfers the block's side edges on the seam. The
	// half prints on its outer face, so its two outer corners are the bed's edges: each takes a 45 degree chamfer,
	// because a round there would start as a flat overhang off the bed. The chamfer of the end faces' outlines below
	// then finishes every outer edge before the cavities are cut.
	x, y, e, c := bodyHalfX, side*halfY(side), side*bodyChamfer, edgefinish.MinChamfer
	vs := []vertex{pt(x-c, 0), pt(x, c), pt(x, y-e), pt(x-bodyChamfer, y), pt(-x+bodyChamfer, y), pt(-x, y-e),
		pt(-x, c), pt(-x+c, 0)}
	if side < 0 {
		// Keep the loop counter-clockwise: walk the -Y half from -X to +X.
		vs = []vertex{pt(-x+c, 0), pt(-x, -c), pt(-x, y-e), pt(-x+bodyChamfer, y), pt(x-bodyChamfer, y), pt(x, y-e),
			pt(x, -c), pt(x-c, 0)}
	}
	outline(s, vs)
	body, err := b.extrude(s, 0, bodyTop)
	if err != nil {
		return nil, fmt.Errorf("housing block: %w", err)
	}
	if body, err = b.finish(body, r3.Vec{Z: 1}, []float64{0, bodyTop}, edgefinish.All); err != nil {
		return nil, fmt.Errorf("housing chamfer: %w", err)
	}
	k, err := sketchAt(r3.Vec{Z: -1}, 0)
	if err != nil {
		return nil, err
	}
	keywayLoop(k)
	if body, err = b.cut(body, k, 0, frontWall+2); err != nil {
		return nil, fmt.Errorf("keyway: %w", err)
	}
	if body, err = b.seamChamfer(body, side, "keyway"); err != nil {
		return nil, err
	}
	bore, err := meridianAt(0)
	if err != nil {
		return nil, err
	}
	if err := roundedOutline(bore, []vertex{pt(0, frontWall), rounded(pt(housingBore, frontWall), cornerRound),
		rounded(pt(housingBore, ceilingZ), cornerRound), pt(0, ceilingZ)}); err != nil {
		return nil, err
	}
	if body, err = b.cutRevolve(body, bore, 0, r3.Vec{}, r3.Vec{Z: 1}, decad.FullRevolution{}); err != nil {
		return nil, fmt.Errorf("housing bore: %w", err)
	}
	if body, err = b.seamChamfer(body, side, "bore"); err != nil {
		return nil, err
	}
	if side > 0 {
		if body, err = b.cutGroove(body); err != nil {
			return nil, fmt.Errorf("sidebar groove: %w", err)
		}
	}
	// The column bore's top corners are rounded; its foot opens into the bore.
	col, err := meridianAt(0)
	if err != nil {
		return nil, err
	}
	if err := roundedOutline(col, []vertex{pt(0, ceilingZ-1), pt(columnBore, ceilingZ-1),
		rounded(pt(columnBore, columnTop), cornerRound), pt(0, columnTop)}); err != nil {
		return nil, err
	}
	if body, err = b.cutRevolve(body, col, 0, r3.Vec{}, r3.Vec{Z: 1}, decad.FullRevolution{}); err != nil {
		return nil, fmt.Errorf("column bore: %w", err)
	}
	if body, err = b.seamChamfer(body, side, "column"); err != nil {
		return nil, err
	}
	// The short leg's hole stops the shackle: its floor is rounded, so no section parallel to the seam meets a square
	// corner there.
	leg, err := sketchOn(r3.Vec{X: legX}, r3.Vec{X: 1}, r3.Vec{Z: 1})
	if err != nil {
		return nil, err
	}
	floor := shortLegZ0 - legHoleGap
	if err := roundedOutline(leg, []vertex{pt(0, floor), rounded(pt(legHole, floor), cornerRound),
		pt(legHole, bodyTop+1), pt(0, bodyTop+1)}); err != nil {
		return nil, err
	}
	if body, err = b.cutRevolve(body, leg, 0, r3.Vec{X: legX}, r3.Vec{Z: 1}, decad.FullRevolution{}); err != nil {
		return nil, fmt.Errorf("short leg hole: %w", err)
	}
	if body, err = b.seamChamfer(body, side, "short leg"); err != nil {
		return nil, err
	}
	// The long leg's hole opens into the bore: its leg never reaches the floor, and a floor there would leave a 1 mm
	// strip over the bore ceiling.
	if body, err = b.cutCylinder(body, -legX, 0, legHole, ceilingZ-1, bodyTop+1); err != nil {
		return nil, fmt.Errorf("long leg hole: %w", err)
	}
	if body, err = b.seamChamfer(body, side, "long leg"); err != nil {
		return nil, err
	}
	// Each chamber and its seam chamfer cut as one tool, so the half takes one boolean per chamber and each tool's
	// chain stays within Decad's depth limit.
	for _, c := range []struct {
		name     string
		from, to float64
	}{
		{"short chamber", shortChamberFrom, shortLobeTo + camTravel},
		{"wide chamber", wideChamberFrom, wideLobeTo + camTravel + 2},
	} {
		chamber, err := b.chamber(c.from, c.to)
		if err != nil {
			return nil, fmt.Errorf("cam chamber: %w", err)
		}
		seam, err := b.seamTool(side, seamSections(c.name), edgefinish.MinChamfer)
		if err != nil {
			return nil, fmt.Errorf("seam chamfer %s: %w", c.name, err)
		}
		tool, err := decad.Union(chamber, seam).Do(b.ctx)
		if err != nil {
			return nil, fmt.Errorf("%s tool: %w", c.name, err)
		}
		if body, err = decad.Cut(body, tool).Do(b.ctx); err != nil {
			return nil, fmt.Errorf("cut %s: %w", c.name, err)
		}
	}
	for _, site := range boltSites() {
		if body, err = b.cutFastener(body, site, side); err != nil {
			return nil, err
		}
	}
	return body, nil
}

// cutGroove cuts the sidebar groove: a V-sided trough along the bore, whose ends close in 45 degree ramps to
// grooveFlat either side of its middle, narrower than the trough's floor, so no section the half prints in has a
// square inside corner.
func (b *builder) cutGroove(body *decad.Body) (*decad.Body, error) {
	g, err := sketchAt(r3.Vec{Z: grooveZ0 - 0.5}, sidebarAngle)
	if err != nil {
		return nil, err
	}
	gh := grooveWidth / 2
	open := gh + grooveFloor - (housingBore - 0.5)
	polygon(g, [2]float64{housingBore - 0.5, -open}, [2]float64{grooveFloor, -gh},
		[2]float64{grooveFloor, gh}, [2]float64{housingBore - 0.5, open})
	trough, err := b.extrude(g, 0, grooveZ1-grooveZ0+1)
	if err != nil {
		return nil, err
	}
	e, err := sketchOn(r3.Vec{Y: housingBore - 1}, r3.Vec{Z: 1}, r3.Vec{X: 1})
	if err != nil {
		return nil, err
	}
	w, run := grooveOpen, grooveRun
	polygon(e, [2]float64{grooveZ0, -grooveFlat}, [2]float64{grooveZ0 + run, -w}, [2]float64{grooveZ1 - run, -w},
		[2]float64{grooveZ1, -grooveFlat}, [2]float64{grooveZ1, grooveFlat}, [2]float64{grooveZ1 - run, w},
		[2]float64{grooveZ0 + run, w}, [2]float64{grooveZ0, grooveFlat})
	ends, err := b.extrude(e, 0, grooveFloor-housingBore+2)
	if err != nil {
		return nil, err
	}
	tool, err := decad.Intersect(trough, ends).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("groove tool: %w", err)
	}
	return decad.Cut(body, tool).Do(b.ctx)
}

// cutFastener cuts one bolt's hole and, in the half on side, its head pocket in the +Y face or its nut pocket open
// to the -Y face.
func (b *builder) cutFastener(body *decad.Body, site m5fastener.Site, side float64) (*decad.Body, error) {
	hole, _, err := m5fastener.HoleTool(b.ctx, b.doc, site)
	if err != nil {
		return nil, err
	}
	if body, err = decad.Cut(body, hole).Do(b.ctx); err != nil {
		return nil, fmt.Errorf("bolt hole: %w", err)
	}
	if side < 0 {
		if body, err = b.cutNutPocket(body, site); err != nil {
			return nil, err
		}
		floor := r3.Vec{X: site.Head.X, Y: -backHalfY + m5fastener.NutCavityHeight, Z: site.Head.Z}
		return b.cutBridges(body, floor, r3.Vec{Y: -1}, site.Corner)
	}
	headFrame, err := r3.NewFrame(site.At(m5fastener.HeadPocketDepth), r3.Vec{Z: 1}, r3.Vec{X: 1})
	if err != nil {
		return nil, err
	}
	head, _, err := m5fastener.HeadPocketTool(b.ctx, b.doc, headFrame)
	if err != nil {
		return nil, err
	}
	if body, err = decad.Cut(body, head).Do(b.ctx); err != nil {
		return nil, fmt.Errorf("head pocket: %w", err)
	}
	return b.cutBridges(body, site.At(m5fastener.HeadPocketDepth), r3.Vec{Y: 1}, site.Corner)
}

// cutBridges cuts the layered bridges over a pocket whose floor centre is floor and which opens along open, with its
// hex corners along corner. The slot, one bridgeLayer past the floor, runs past both corners, so the floor's roof is
// two strips between the pocket's walls; the rounded square, one layer further, leaves the slot's roof as two short
// strips; the bolt hole goes on from there. Each tool reaches back into the void below it. Past the pocket's corners the
// slot starts bridgeDip below the floor: starting at the floor, it would touch the floor's round along a line and leave
// a wall edge of no thickness there.
func (b *builder) cutBridges(body *decad.Body, floor, open, corner r3.Vec) (*decad.Body, error) {
	across := open.Cross(corner)
	s, err := sketchOn(floor.Sub(open.Scale(bridgeLayer)), corner, across)
	if err != nil {
		return nil, err
	}
	h, u := bridgeSlot/2, bridgeReach-bridgeSlot/2
	outline(s, []vertex{pt(-u, -h), arcFrom(u, -h, u, 0), pt(u, h), arcFrom(-u, h, -u, 0)})
	if body, err = b.cut(body, s, 0, bridgeLayer+bridgeDip); err != nil {
		return nil, fmt.Errorf("bridge slot: %w", err)
	}
	q, err := sketchOn(floor.Sub(open.Scale(2*bridgeLayer)), corner, across)
	if err != nil {
		return nil, err
	}
	w := bridgeSquare / 2
	if err := roundedOutline(q, []vertex{rounded(pt(-w, -w), cornerRound), rounded(pt(w, -w), cornerRound),
		rounded(pt(w, w), cornerRound), rounded(pt(-w, w), cornerRound)}); err != nil {
		return nil, err
	}
	if body, err = b.cut(body, q, 0, 1.5*bridgeLayer); err != nil {
		return nil, fmt.Errorf("bridge square: %w", err)
	}
	return body, nil
}

func (b *builder) cutNutPocket(body *decad.Body, site m5fastener.Site) (*decad.Body, error) {
	nutFrame, err := r3.NewFrame(r3.Vec{X: site.Head.X, Y: -backHalfY + m5fastener.NutCavityHeight, Z: site.Head.Z},
		r3.Vec{Z: 1}, r3.Vec{X: -1})
	if err != nil {
		return nil, err
	}
	nut, _, err := m5fastener.NutPocketTool(b.ctx, b.doc, nutFrame, m5fastener.NutCavityHeight)
	if err != nil {
		return nil, err
	}
	if body, err = decad.Cut(body, nut).Do(b.ctx); err != nil {
		return nil, fmt.Errorf("nut pocket: %w", err)
	}
	return body, nil
}

func (b *builder) cutRevolve(body *decad.Body, s *sketch.Sketch, holes int, origin, dir r3.Vec,
	extent decad.AngularExtent) (*decad.Body, error) {
	profile, err := verifiedProfile(b.ctx, s, holes)
	if err != nil {
		return nil, err
	}
	return decad.CutRevolve(body, s, []*sketch.Profile{profile}, decad.ConstructionAxis{Origin: origin, Dir: dir},
		extent).Do(b.ctx)
}

// chamber builds the cam chamber that a lobe sweeps from angle from to angle to: a flat-floored box section under
// the whole lobe, with rounded outer corners. A floor that followed the lobe's 45 degree gusset would leave a sharp
// wedge of housing where it meets a leg hole's wall.
func (b *builder) chamber(from, to float64) (*decad.Body, error) {
	s, err := meridianAt(from)
	if err != nil {
		return nil, err
	}
	inner, outer, top := chamberSection()
	if err := roundedOutline(s, []vertex{pt(inner, chamberFloor), rounded(pt(outer, chamberFloor), cornerRound),
		rounded(pt(outer, top), cornerRound), pt(inner, top)}); err != nil {
		return nil, err
	}
	return b.revolveZ(s, to-from)
}

// chamberSection returns a cam chamber's inner and outer radius and its top.
func chamberSection() (inner, outer, top float64) {
	return columnRadius - 0.5, lobeOuter + chamberGap, camZ + lobeHalf + chamberGap
}

// keywayLoop draws the keyway: the neck's round, neckRadius plus a Regular gap, with the bit's sector out to
// boreRadius from -faceGap degrees. The front half prints with -Y up, so the sector's far flank would overhang the
// keyway at 50 degrees if it ran along the radius at keySector+faceGap. It runs instead from the round at that angle
// out at 45 degrees from vertical, which still clears the bit's corner by more than a Regular gap.
func keywayLoop(s *sketch.Sketch) {
	inner := neckRadius + 0.35
	ax, ay := polar(inner, -faceGap)
	bx, by := polar(boreRadius, -faceGap)
	dx, dy := polar(inner, keySector+faceGap)
	// Walk from (dx, dy) along (-1, 1)/sqrt2 to the bore radius.
	h := (dy - dx) / math.Sqrt2 // the start's offset along the walk
	t := -h + math.Sqrt(h*h-inner*inner+boreRadius*boreRadius)
	cx, cy := dx-t/math.Sqrt2, dy+t/math.Sqrt2
	outline(s, []vertex{pt(ax, ay), arcFrom(bx, by, 0, 0), pt(cx, cy), arcFrom(dx, dy, 0, 0)})
}
