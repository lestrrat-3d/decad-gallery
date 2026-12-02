package cubepuzzle

import (
	"context"
	"errors"
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

const (
	sleeveBoreRadius = 1.3  // sleeve bore: M2 clearance 2.6 across
	sleeveRound      = 0.5  // journal and flange round
	sleevePocketDeep = 2.0  // head pocket depth
	trimTolerance    = 1e-9 // permissive tolerance of trim
	minTrim          = -0.4 // smallest trim
)

// drawSleeve draws the sleeve profile in (rho, a). A nonzero trim shifts every vertex with a > 22.0 along the axis.
func drawSleeve(sk *sketch.Sketch, trim float64) error {
	under := SleeveFlangeStart + trim
	top := SleeveTop + trim
	floor := SleeveTop - sleevePocketDeep + trim
	s := []*sketch.Point{
		sk.CreatePoint(sleeveBoreRadius, Seat),
		sk.CreatePoint(SleeveJournalRadius, Seat),
		sk.CreatePoint(SleeveJournalRadius, under),
		sk.CreatePoint(SleeveFlangeRadius, under),
		sk.CreatePoint(SleeveFlangeRadius, top),
		sk.CreatePoint(SleeveJournalRadius, top),
		sk.CreatePoint(SleeveJournalRadius, floor),
		sk.CreatePoint(sleeveBoreRadius, floor),
	}
	var l [8]*sketch.Line
	for i := range l {
		l[i] = sk.CreateLine(s[i], s[(i+1)%len(s)])
	}
	sk.AddConstraint(
		sketch.NewHorizontal(l[0]), sketch.NewVertical(l[1]), sketch.NewHorizontal(l[2]), sketch.NewVertical(l[3]),
		sketch.NewHorizontal(l[4]), sketch.NewVertical(l[5]), sketch.NewHorizontal(l[6]), sketch.NewVertical(l[7]),
		lineAtDistance(sk, l[0], Seat), lineAtDistance(sk, l[1], SleeveJournalRadius),
		lineAtDistance(sk, l[2], under), lineAtDistance(sk, l[3], SleeveFlangeRadius),
		lineAtDistance(sk, l[4], top), lineAtDistance(sk, l[5], SleeveJournalRadius),
		lineAtDistance(sk, l[6], floor), lineAtDistance(sk, l[7], sleeveBoreRadius),
	)
	// Round the corner between the journal wall and the flange underside. The corner point carries no constraint.
	_, err := sketch.CreateFillet(sk, l[1], l[2], s[2], sleeveRound)
	return err
}

// sleeveBody revolves the sleeve profile about the line through the origin along axis.
func sleeveBody(ctx context.Context, doc *decad.Document, axis r3.Vec, trim float64) (*decad.Body, *sketch.Sketch,
	error) {
	return revolveRho(ctx, doc, r3.Vec{}, axis, func(sk *sketch.Sketch) error {
		return drawSleeve(sk, trim)
	})
}

// stackFor builds stack i: the sleeve on the axis of center i and its bolt and nut.
func stackFor(ctx context.Context, doc *decad.Document, dm Dimensions, i int) (Stack, []*sketch.Sketch, error) {
	if i < 0 || i >= len(dm.CenterSites) {
		return Stack{}, nil, fmt.Errorf("cubepuzzle: stack index %d is out of range", i)
	}
	site := dm.CenterSites[i]
	sleeve, sk, err := sleeveBody(ctx, doc, dm.CenterAxes[i], 0)
	if err != nil {
		return Stack{}, nil, err
	}
	sketches := []*sketch.Sketch{sk}
	if err := checkCtx(ctx, "center bolt"); err != nil {
		return Stack{}, nil, err
	}
	bolt, err := m2fastener.PlaceBolt(ctx, doc, site)
	if err != nil {
		return Stack{}, nil, wrap("center bolt", err)
	}
	sketches = append(sketches, bolt.Sketches()...)
	if err := checkCtx(ctx, "center nut"); err != nil {
		return Stack{}, nil, err
	}
	nut, err := m2fastener.PlaceNut(ctx, doc, site)
	if err != nil {
		return Stack{}, nil, wrap("center nut", err)
	}
	sketches = append(sketches, nut.Sketches()...)
	return Stack{Sleeve: sleeve, Bolt: bolt, Nut: nut, Site: site}, sketches, nil
}

// BuildSleeve builds one standalone sleeve on the +Z axis for printing. A negative trim shortens the center's axial
// play by -trim; trim is from -0.4 to 0.
func BuildSleeve(ctx context.Context, doc *decad.Document, p Params, trim float64) (*decad.Body, error) {
	if ctx == nil {
		return nil, errors.New("cubepuzzle: context must not be nil")
	}
	if doc == nil {
		return nil, errors.New("cubepuzzle: document must not be nil")
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if !(trim >= minTrim-trimTolerance && trim <= trimTolerance) {
		return nil, fmt.Errorf("cubepuzzle: trim must be from -0.4 to 0 mm, got %g", trim)
	}
	if err := checkCtx(ctx, "before creating geometry"); err != nil {
		return nil, err
	}
	body, _, err := sleeveBody(ctx, doc, r3.NewVec(0, 0, 1), trim)
	if err != nil {
		return nil, err
	}
	return body, nil
}
