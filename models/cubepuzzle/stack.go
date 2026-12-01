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

// Sleeve dimensions.
const (
	sleeveBoreRadius = 1.3  // bore radius: M2 clearance 2.6 across
	sleeveRound      = 0.5  // journal and flange inside corner round
	trimMin          = -0.4 // greatest shortening of the sleeve's outer end
)

// buildSleeve draws the closed sleeve profile in (rho, a), shifting every vertex above the journal by trim.
func buildSleeve(sk *sketch.Sketch, trim float64) error {
	start := SleeveFlangeStart + trim
	top := SleeveTop + trim
	floor := SleeveTop - m2fastener.HeadPocketDepth + trim

	s0 := sk.CreatePoint(sleeveBoreRadius, Seat)
	s1 := sk.CreatePoint(SleeveJournalRadius, Seat)
	corner := sk.CreatePoint(SleeveJournalRadius, start)
	s3 := sk.CreatePoint(SleeveFlangeRadius, start)
	s4 := sk.CreatePoint(SleeveFlangeRadius, top)
	s5 := sk.CreatePoint(SleeveJournalRadius, top)
	s6 := sk.CreatePoint(SleeveJournalRadius, floor)
	s7 := sk.CreatePoint(sleeveBoreRadius, floor)

	axisLine(sk, s0, s1, true, Seat)
	journal := axisLine(sk, s1, corner, false, SleeveJournalRadius)
	underside := axisLine(sk, corner, s3, true, start)
	axisLine(sk, s3, s4, false, SleeveFlangeRadius)
	axisLine(sk, s4, s5, true, top)
	axisLine(sk, s5, s6, false, SleeveJournalRadius)
	axisLine(sk, s6, s7, true, floor)
	axisLine(sk, s7, s0, false, sleeveBoreRadius)
	if _, err := sketch.CreateFillet(sk, journal, underside, corner, sleeveRound); err != nil {
		return fmt.Errorf("round sleeve corner: %w", err)
	}
	return nil
}

// sleeveBody revolves the sleeve profile about the line through the origin along axis. A nonzero trim shifts every
// vertex above the journal by trim along the axis.
func sleeveBody(ctx context.Context, doc *decad.Document, axis r3.Vec, trim float64) (*decad.Body, *sketch.Sketch,
	error) {
	return revolveRho(ctx, doc, r3.Vec{}, axis, func(sk *sketch.Sketch) error {
		return buildSleeve(sk, trim)
	})
}

// stackFor builds center stack i on axis dm.CenterAxes[i]: its sleeve, M2 bolt and M2 nut.
func stackFor(ctx context.Context, doc *decad.Document, dm Dimensions, i int) (Stack, []*sketch.Sketch, error) {
	if err := checkCtx(ctx, fmt.Sprintf("stack %d", i)); err != nil {
		return Stack{}, nil, err
	}
	site := dm.CenterSites[i]
	sleeve, ssk, err := sleeveBody(ctx, doc, dm.CenterAxes[i], 0)
	if err != nil {
		return Stack{}, nil, wrap(fmt.Sprintf("stack %d sleeve", i), err)
	}
	sks := []*sketch.Sketch{ssk}
	bolt, err := m2fastener.PlaceBolt(ctx, doc, site)
	if err != nil {
		return Stack{}, nil, wrap(fmt.Sprintf("stack %d bolt", i), err)
	}
	sks = append(sks, bolt.Sketches()...)
	nut, err := m2fastener.PlaceNut(ctx, doc, site)
	if err != nil {
		return Stack{}, nil, wrap(fmt.Sprintf("stack %d nut", i), err)
	}
	sks = append(sks, nut.Sketches()...)
	return Stack{Sleeve: sleeve, Bolt: bolt, Nut: nut, Site: site}, sks, nil
}

// BuildSleeve builds one standalone center sleeve on the +Z axis for printing. A negative trim shortens the sleeve's
// outer end by -trim, which reduces the center's axial play by the same amount. The sleeve does not depend on p, which
// is only validated.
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
	if math.IsNaN(trim) || !inRange(trim, trimMin, 0) {
		return nil, fmt.Errorf("cubepuzzle: trim must be from %g to 0 mm, got %g", trimMin, trim)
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
