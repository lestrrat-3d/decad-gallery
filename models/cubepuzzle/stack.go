package cubepuzzle

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// sleeveRound is the round between the sleeve journal and the flange underside.
const sleeveRound = 0.5

// sleeveSketch draws the sleeve profile in (rho, a) on sk. Every vertex above a = 22.0 is shifted by trim along the
// axis; the vertices at a = 15.0 stay.
func sleeveSketch(sk *sketch.Sketch, trim float64) error {
	const (
		boreR = 1.3
		head  = SleeveTop - 2.0
	)
	vs := []pvert{
		{u: boreR, v: Seat},
		{u: SleeveJournalRadius, v: Seat},
		{u: SleeveJournalRadius, v: SleeveFlangeStart + trim, free: true, round: sleeveRound},
		{u: SleeveFlangeRadius, v: SleeveFlangeStart + trim},
		{u: SleeveFlangeRadius, v: SleeveTop + trim},
		{u: SleeveJournalRadius, v: SleeveTop + trim},
		{u: SleeveJournalRadius, v: head + trim},
		{u: boreR, v: head + trim},
	}
	pts, lines := polyLoop(sk, vs)
	// The corner of the journal and the flange underside is placed by its two lines.
	sk.AddConstraint(sketch.NewVertical(lines[1]), sketch.NewHorizontal(lines[2]))
	return roundCorners(sk, vs, pts, lines)
}

// sleeveBody revolves the sleeve profile about the line through the origin along axis.
func sleeveBody(ctx context.Context, doc *decad.Document, axis r3.Vec, trim float64) (*decad.Body, *sketch.Sketch,
	error) {
	return revolveRho(ctx, doc, r3.Vec{}, axis, func(sk *sketch.Sketch) error {
		return sleeveSketch(sk, trim)
	})
}

// stackFor builds center stack i: the sleeve on axis dm.CenterAxes[i], and the bolt and nut of dm.CenterSites[i].
func stackFor(ctx context.Context, doc *decad.Document, dm Dimensions, i int) (Stack, []*sketch.Sketch, error) {
	var st Stack
	site := dm.CenterSites[i]
	sleeve, sk, err := sleeveBody(ctx, doc, dm.CenterAxes[i], 0)
	if err != nil {
		return st, nil, wrap(fmt.Sprintf("sleeve %d", i), err)
	}
	bolt, err := m2fastener.PlaceBolt(ctx, doc, site)
	if err != nil {
		return st, nil, wrap(fmt.Sprintf("center bolt %d", i), err)
	}
	nut, err := m2fastener.PlaceNut(ctx, doc, site)
	if err != nil {
		return st, nil, wrap(fmt.Sprintf("center nut %d", i), err)
	}
	st = Stack{Sleeve: sleeve, Bolt: bolt, Nut: nut, Site: site}
	return st, []*sketch.Sketch{sk}, nil
}

// BuildSleeve builds one standalone center sleeve on the +Z axis, ready to print. A negative trim shortens the
// sleeve above the journal by -trim, which reduces the center's axial play. trim must be from -0.4 to 0 mm. The
// sleeve's geometry does not depend on p, which is only validated. No body is added when an error is returned.
func BuildSleeve(ctx context.Context, doc *decad.Document, p Params, trim float64) (*decad.Body, error) {
	if ctx == nil {
		return nil, fmt.Errorf("cubepuzzle: context must not be nil")
	}
	if doc == nil {
		return nil, fmt.Errorf("cubepuzzle: document must not be nil")
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if !(trim >= -0.4-limitTol && trim <= limitTol) || math.IsNaN(trim) {
		return nil, fmt.Errorf("cubepuzzle: trim must be from -0.4 to 0 mm, got %g", trim)
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("cubepuzzle: before creating geometry: %w", err)
	}
	body, _, err := sleeveBody(ctx, doc, r3.Vec{Z: 1}, trim)
	if err != nil {
		return nil, wrap("sleeve", err)
	}
	return body, nil
}
