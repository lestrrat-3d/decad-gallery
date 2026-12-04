package yosemunetwist

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

func (b *builder) shapeHipTongue(hip *decad.Body, underside r3.Frame, p hipParams, center, gap float64) (*decad.Body, error) {
	if hip == nil {
		return nil, fmt.Errorf("shape hip tongue: hip is nil")
	}
	if !(gap > 0) || math.IsNaN(gap) || math.IsInf(gap, 0) ||
		!(p.depth > 0 && p.outboard > 0 && p.inboard > 0) || math.IsNaN(center) || math.IsInf(center, 0) {
		return nil, fmt.Errorf("shape hip tongue: invalid hip dimensions, center, or gap")
	}
	if p.depth < 80 || p.depth <= 20 {
		return nil, fmt.Errorf("shape hip tongue: 20–80 mm tongue does not fit hip depth %.3f", p.depth)
	}
	box, err := hip.Bounds()
	if err != nil {
		return nil, fmt.Errorf("measure hip for tongue cut: %w", err)
	}
	pad := p.depth + p.outboard + p.inboard + 110
	min := box.Min.Sub(r3.Vec{X: pad, Y: pad, Z: pad})
	max := box.Max.Add(r3.Vec{X: pad, Y: pad, Z: pad})
	entry := center - 52.5 + 15
	quadrant, err := b.box(entry, entry, min.Z, max.X-entry, max.Y-entry, max.Z-min.Z)
	if err != nil {
		return nil, fmt.Errorf("build post-corner quadrant cutter: %w", err)
	}
	// The far post corner is tested at the tongue's upper normal height.
	u, v, n := underside.U(), underside.V(), underside.N()
	origin := underside.Origin()
	linePoint := origin.Add(v.Scale(80))
	tEntry := (entry - linePoint.X) / n.X
	tFar := (center + 52.5 - linePoint.X) / n.X
	if !(tEntry > -p.outboard && tEntry < p.inboard) || math.IsNaN(tEntry) || math.IsInf(tEntry, 0) {
		return nil, fmt.Errorf("shape hip tongue: post entry plane has no stock at axial station %.3f", tEntry)
	}
	if !(p.inboard > tFar+20) || math.IsNaN(tFar) || math.IsInf(tFar, 0) {
		return nil, fmt.Errorf("shape hip tongue: inboard stock %.3f does not extend 20 mm beyond far post corner at axial station %.3f", p.inboard, tFar)
	}
	// The local prism spans the continuous 30 mm tongue section and its full axial run.
	start := origin.Sub(n.Scale(p.outboard + 1))
	frame, err := r3.NewFrame(start, u, v)
	if err != nil {
		return nil, fmt.Errorf("place tongue protection prism: %w", err)
	}
	protect, err := b.prism(frame, -15, 20, 30, 60, p.outboard+p.inboard+2)
	if err != nil {
		return nil, fmt.Errorf("build tongue protection prism: %w", err)
	}
	quadrant, err = decad.Cut(quadrant, protect).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("remove protected tongue from quadrant cutter: %w", err)
	}
	cut, err := decad.Cut(hip, quadrant).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("cut hip post corners around tongue: %w", err)
	}
	cutBounds, err := cut.Bounds()
	if err != nil {
		return nil, fmt.Errorf("measure hip after tongue cut: %w", err)
	}
	if cutBounds.Max.Sub(cutBounds.Min).X <= 0 || cutBounds.Max.Sub(cutBounds.Min).Y <= 0 || cutBounds.Max.Sub(cutBounds.Min).Z <= 0 {
		return nil, fmt.Errorf("verify hip tongue cut: hip has nonpositive bounds")
	}
	return cut, nil
}

func (b *builder) relieveInnerHipCheeks(host *decad.Body, roof outerPostParams, gap float64, receiver bool) (*decad.Body, error) {
	if host == nil {
		return nil, fmt.Errorf("relieve inner hip cheeks: host is nil")
	}
	if !(gap > 0) || math.IsNaN(gap) || math.IsInf(gap, 0) {
		return nil, fmt.Errorf("relieve inner hip cheeks: gap must be finite and positive")
	}
	box, err := host.Bounds()
	if err != nil {
		return nil, fmt.Errorf("measure inner hip cheek host: %w", err)
	}
	// This reach comes from the actual host bounds, so the receiver cutter can
	// extend past the wider hip without leaving an uncut strip.
	reach := box.Max.Sub(box.Min).Len() + box.Min.Len() + box.Max.Len() + 1
	limit := float64(innerRafterCheek)
	lowerV, stationOffset := -gap, -gap
	if receiver {
		limit += gap
		lowerV, stationOffset = 0, gap
	}
	for _, risesX := range []bool{true, false} {
		seat := roof.secondSeat
		axes, err := rafterAxes(seat, 0, roof.rafterDrop, risesX)
		if err != nil {
			return nil, fmt.Errorf("place inner hip cheek cutter at seat %g: %w", seat, err)
		}
		origin := axes.frame.Origin().Sub(axes.frame.N().Scale(reach))
		frame, err := r3.NewFrame(origin, axes.frame.U(), axes.frame.V())
		if err != nil {
			return nil, fmt.Errorf("orient inner hip cheek cutter at seat %g: %w", seat, err)
		}
		tool, err := b.prism(frame, -reach, lowerV, 2*reach, 2*reach, 2*reach)
		if err != nil {
			return nil, fmt.Errorf("build inner hip cheek cutter at seat %g: %w", seat, err)
		}
		tool, err = b.cutCheekHalfspace(tool, rafterCheekNormal(risesX), limit, true)
		if err != nil {
			return nil, fmt.Errorf("limit inner hip cheek cutter at seat %g: %w", seat, err)
		}
		stationAxis := r3.Vec{X: 1}
		stationLimit := seat - 22.5 + stationOffset
		if risesX {
			stationAxis = r3.Vec{Y: 1}
		}
		tool, err = b.cutCheekHalfspace(tool, stationAxis, stationLimit, true)
		if err != nil {
			return nil, fmt.Errorf("limit inner hip cheek cutter station at seat %g: %w", seat, err)
		}
		host, err = decad.Cut(host, tool).Do(b.ctx)
		if err != nil {
			return nil, fmt.Errorf("relieve inner hip cheek at seat %g: %w", seat, err)
		}
	}
	return host, nil
}
