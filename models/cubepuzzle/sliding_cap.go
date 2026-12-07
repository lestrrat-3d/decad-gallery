package cubepuzzle

import (
	"context"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// The sliding joint comes from the accepted cube edge study in decad-converter.
// Required Notice: Copyright Daisuke Maki (https://github.com/lestrrat-3d/decad-gallery)
const (
	lockNeck       = 2.40 // half-width
	lockHead       = 3.90 // half-width
	lockRailHeight = 2.70
	lockFlankGap   = 0.10
	lockRoofGap    = 0.15
	lockCrest      = 3.13
	lockSocketRoof = 3.29
	lockSlope      = 40 * math.Pi / 180
)

// SlidingEdge is one revision 5 edge in print orientation. Print two copies of Tile.
type SlidingEdge struct {
	Carrier, Cap, Tile *decad.Body
	// CarrierPose and TilePoses move the print bodies into their seated poses in the cap's frame.
	CarrierPose r3.Transform
	TilePoses   [2]r3.Transform
}

// BuildSlidingEdge makes the accepted edge design with the default cube dimensions.
func BuildSlidingEdge(ctx context.Context, doc *decad.Document) (*SlidingEdge, error) {
	p := DefaultParams()
	dm, err := p.Derive()
	if err != nil {
		return nil, err
	}
	stock, _, err := edgePiece(ctx, doc, p, dm)
	if err != nil {
		return nil, err
	}
	normal := r3.NewVec(0, -1/math.Sqrt2, -1/math.Sqrt2)
	span := r3.NewVec(0, -1/math.Sqrt2, 1/math.Sqrt2)
	seat, err := inverseBasis(r3.Basis{EX: dirX, EY: span, EZ: normal}, normal.Scale(25.50))
	if err != nil {
		return nil, wrap("edge split frame", err)
	}
	stock, err = transformBody(ctx, "place edge in split frame", stock, seat)
	if err != nil {
		return nil, err
	}

	cap, err := makeSlidingCap(ctx, stock, 12, 19, 11)
	if err != nil {
		return nil, err
	}
	carrier, err := makeSlidingCarrier(ctx, stock, 12, 20, 11)
	if err != nil {
		return nil, err
	}
	carrierPose, err := r3.FromBasis(r3.Basis{EX: dirY, EY: dirZ, EZ: dirX}, dirX.Scale(-EdgeHalfLength))
	if err != nil {
		return nil, wrap("edge carrier print frame", err)
	}
	bed, err := carrierPose.Inverse()
	if err != nil {
		return nil, wrap("edge carrier print frame", err)
	}
	carrier, err = transformBody(ctx, "place edge carrier on bed", carrier, bed)
	if err != nil {
		return nil, err
	}
	var tilePoses [2]r3.Transform
	for i, pocket := range edgePoses {
		pose, err := pocketPoseTransform(pocket)
		if err != nil {
			return nil, wrap("edge tile pose", err)
		}
		tilePoses[i], err = pose.Then(seat)
		if err != nil {
			return nil, wrap("edge tile pose in cap frame", err)
		}
	}
	tile, _, err := tileBody(ctx, doc, p)
	if err != nil {
		return nil, err
	}
	for _, part := range []struct {
		name string
		body *decad.Body
	}{{"Edge Carriers", carrier}, {"Edge Caps", cap}, {"Tiles", tile}} {
		if err := requireSolid(part.body, part.name); err != nil {
			return nil, err
		}
		c, err := doc.Root().NewChild(part.name)
		if err != nil {
			return nil, wrap("create container "+part.name, err)
		}
		if err := c.AddBody(part.body); err != nil {
			return nil, wrap("file body in "+part.name, err)
		}
	}
	if err := doc.VerifyContainers().Err(); err != nil {
		return nil, wrap("verify sliding edge containers", err)
	}
	return &SlidingEdge{Carrier: carrier, Cap: cap, Tile: tile, CarrierPose: carrierPose, TilePoses: tilePoses}, nil
}

func inverseBasis(basis r3.Basis, origin r3.Vec) (r3.Transform, error) {
	pose, err := r3.FromBasis(basis, origin)
	if err != nil {
		return r3.Transform{}, err
	}
	return pose.Inverse()
}

func makeSlidingCap(ctx context.Context, stock *decad.Body, halfWidth, height, end float64) (*decad.Body, error) {
	doc := stock.Document()
	mask, _, err := box(ctx, doc, -halfWidth, halfWidth, -25, 25, 0, height)
	if err != nil {
		return nil, err
	}
	copy, err := decad.Copy(stock).Do(ctx)
	if err != nil {
		return nil, wrap("copy edge for cap", err)
	}
	blank, err := intersectBodies(ctx, "split off cap blank", copy, mask)
	if err != nil {
		return nil, err
	}
	track, err := slidingTrack(ctx, doc, end)
	if err != nil {
		return nil, err
	}
	return cutBody(ctx, "cut cap track and socket", blank, track)
}

func makeSlidingCarrier(ctx context.Context, stock *decad.Body, halfWidth, depth, end float64) (*decad.Body, error) {
	doc := stock.Document()
	mask, _, err := box(ctx, doc, -halfWidth, halfWidth, -25, 25, -depth, 0)
	if err != nil {
		return nil, err
	}
	carrierStock, err := decad.Copy(stock).Do(ctx)
	if err != nil {
		return nil, wrap("copy stock for carrier", err)
	}
	blank, err := intersectBodies(ctx, "split off carrier blank", carrierStock, mask)
	if err != nil {
		return nil, err
	}
	rail, err := slidingRail(ctx, doc, end)
	if err != nil {
		return nil, err
	}
	rail, err = intersectBodies(ctx, "trim rail to stock", stock, rail)
	if err != nil {
		return nil, err
	}
	return unionBodies(ctx, "join rail to carrier", blank, rail)
}

func slidingRail(ctx context.Context, doc *decad.Document, end float64) (*decad.Body, error) {
	rail, err := lockProfile(ctx, doc, -7.25, end, lockNeck, lockHead, lockRailHeight)
	if err != nil {
		return nil, err
	}
	const lead, clipHeight = -6.50, 3.50
	rise := math.Tan(lockSlope)
	leadTool, err := slidingPrism(ctx, doc, "rail lead-in", dirY.Scale(4.50), dirX, dirZ, 9,
		[][2]float64{{lead, -.50}, {end, -.50}, {end, clipHeight}, {lead + clipHeight/rise, clipHeight}, {lead, 0}})
	if err != nil {
		return nil, err
	}
	rail, err = intersectBodies(ctx, "cut rail lead-in", rail, leadTool)
	if err != nil {
		return nil, err
	}
	latch, err := slidingPrism(ctx, doc, "rail latch", dirY.Scale(1.25), dirX, dirZ, 2.50,
		[][2]float64{{-.20, 2.60}, {5.55, 2.60}, {5.55, lockCrest}, {5.20, lockCrest}, {-.20, lockRailHeight}})
	if err != nil {
		return nil, err
	}
	rail, err = unionBodies(ctx, "join latch to rail", rail, latch)
	if err != nil {
		return nil, err
	}
	const fillStart, fillTop = 8.85, 3.17
	fillLow := fillStart - (fillTop-lockRailHeight)/rise
	fill, err := slidingPrism(ctx, doc, "rail end fill", dirY.Scale(1.25), dirX, dirZ, 2.50,
		[][2]float64{{fillLow, 2.60}, {end, 2.60}, {end, fillTop}, {fillStart, fillTop}, {fillLow, lockRailHeight}})
	if err != nil {
		return nil, err
	}
	return unionBodies(ctx, "join end fill to rail", rail, fill)
}

func slidingTrack(ctx context.Context, doc *decad.Document, end float64) (*decad.Body, error) {
	flank := (lockHead - lockNeck) / lockRailHeight
	track, err := lockProfile(ctx, doc, -6.65, end, lockNeck+lockFlankGap,
		lockHead+lockFlankGap+flank*lockRoofGap, lockRailHeight+lockRoofGap)
	if err != nil {
		return nil, err
	}
	socket, _, err := box(ctx, doc, 1.30, 5.69, -1.40, 1.40, 2.75, lockSocketRoof)
	if err != nil {
		return nil, err
	}
	track, err = unionBodies(ctx, "join socket to track tool", track, socket)
	if err != nil {
		return nil, err
	}
	mouth, _, err := box(ctx, doc, 6.62, end, -1.45, 1.45, 2.75, lockSocketRoof)
	if err != nil {
		return nil, err
	}
	return unionBodies(ctx, "join mouth to track tool", track, mouth)
}

func lockProfile(ctx context.Context, doc *decad.Document, start, end, neck, head, height float64) (*decad.Body, error) {
	return slidingPrism(ctx, doc, "dovetail profile", dirX.Scale(start), dirY, dirZ, end-start,
		[][2]float64{{-neck, -.25}, {neck, -.25}, {neck, 0}, {head, height}, {-head, height}, {-neck, 0}})
}

// slidingPrism anchors the first vertex to the sketch origin and dimensions each successive edge from its predecessor.
func slidingPrism(ctx context.Context, doc *decad.Document, name string, origin, u, v r3.Vec,
	depth float64, profile [][2]float64) (*decad.Body, error) {
	a := profile[0]
	f, err := r3.NewFrame(origin.Add(u.Scale(a[0])).Add(v.Scale(a[1])), u, v)
	if err != nil {
		return nil, wrap(name+" frame", err)
	}
	sk, err := newSketch(f)
	if err != nil {
		return nil, wrap(name, err)
	}
	previous := sk.Origin()
	for i := 1; i < len(profile); i++ {
		p, before := profile[i], profile[i-1]
		next := sk.CreatePoint(p[0]-a[0], p[1]-a[1])
		line := sk.CreateLine(previous, next)
		if p[0] == before[0] {
			sk.AddConstraint(sketch.NewVertical(line))
		} else {
			sk.AddConstraint(sketch.NewHorizontalDistance(previous, next, p[0]-before[0]))
		}
		if p[1] == before[1] {
			sk.AddConstraint(sketch.NewHorizontal(line))
		} else {
			sk.AddConstraint(sketch.NewVerticalDistance(previous, next, p[1]-before[1]))
		}
		previous = next
	}
	sk.CreateLine(previous, sk.Origin())
	section, err := finishSketch(ctx, sk)
	if err != nil {
		return nil, wrap(name, err)
	}
	return extrudeAlong(ctx, name, doc, sk, section, depth)
}
