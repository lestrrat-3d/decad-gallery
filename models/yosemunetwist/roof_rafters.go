package yosemunetwist

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/yosemune"
	"github.com/lestrrat-3d/r3"
)

type roofRafterFit struct {
	innerPostFit
	rafters [6]*decad.Body
}

type verticalRafterAxes struct {
	frame     r3.Frame
	tailCoord float64
	axis      int
}

func (b *builder) verticalStopRafter(station, stop, tailRun, drop, gap float64, risesX, expanded bool) (*decad.Body, error) {
	if !finiteRafterValues(station, stop, tailRun, drop, gap) || tailRun <= 0 || gap < 0 {
		return nil, fmt.Errorf("invalid vertical-stop rafter dimensions")
	}

	axes, err := rafterAxes(station, tailRun, drop, risesX)
	if err != nil {
		return nil, err
	}
	sectionGap := 0.0
	stopOffset := 0.0
	tailOffset := 0.0
	if expanded {
		sectionGap = gap
		stopOffset = gap
		tailOffset = 1
	}

	frameOrigin := axes.frame.Origin().Sub(axes.frame.N().Scale(tailOffset))
	frame, err := r3.NewFrame(frameOrigin, axes.frame.U(), axes.frame.V())
	if err != nil {
		return nil, fmt.Errorf("make rafter section frame: %w", err)
	}
	head := stop + stopOffset
	planTail := axes.tailCoord - tailOffset*2/math.Sqrt(5)
	length := (head - planTail + 40 + 2*gap) * math.Sqrt(5) / 2
	if length <= 0 || !finiteRafterValues(length) {
		return nil, fmt.Errorf("rafter head does not pass its tail")
	}
	stock, err := b.prism(frame, -22.5-sectionGap, -sectionGap, 45+2*sectionGap,
		55+2*sectionGap, length)
	if err != nil {
		return nil, fmt.Errorf("build rafter stock: %w", err)
	}

	low := math.Min(axes.tailCoord, head) - 101
	span := head - low
	const zMargin = 1000.0
	var clip *decad.Body
	if axes.axis == 0 {
		clip, err = b.box(low, station-101, -zMargin, span, 202, 2*zMargin)
	} else {
		clip, err = b.box(station-101, low, -zMargin, 202, span, 2*zMargin)
	}
	if err != nil {
		return nil, fmt.Errorf("build vertical head clip: %w", err)
	}
	return decad.Intersect(stock, clip).Do(b.ctx)
}

func rafterAxes(station, tailRun, drop float64, risesX bool) (verticalRafterAxes, error) {
	const invRoot5 = 1 / 2.2360679774997896964
	var along, across, origin r3.Vec
	axis := 1
	if risesX {
		along = r3.NewVec(2*invRoot5, 0, invRoot5)
		across = r3.NewVec(0, 1, 0)
		origin = r3.NewVec(-60, station, 160-drop)
		axis = 0
	} else {
		along = r3.NewVec(0, 2*invRoot5, invRoot5)
		across = r3.NewVec(-1, 0, 0)
		origin = r3.NewVec(station, -60, 160-drop)
	}
	up := along.Cross(across)
	tailCoord := -60 - tailRun*2/math.Sqrt(5)
	tailOrigin := origin.Sub(along.Scale(tailRun))
	tailFrame, err := r3.NewFrame(tailOrigin, across, up)
	if err != nil {
		return verticalRafterAxes{}, fmt.Errorf("make rafter tail frame: %w", err)
	}
	return verticalRafterAxes{frame: tailFrame, tailCoord: tailCoord, axis: axis}, nil
}

func finiteRafterValues(values ...float64) bool {
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return true
}

func (b *builder) fitRoofRafters(fit innerPostFit, lap lapParams, roof outerPostParams, center, tailRun float64) (roofRafterFit, error) {
	result := roofRafterFit{innerPostFit: fit}
	gap := lap.clearance
	for _, value := range []float64{lap.beamAOutboard, lap.beamAInboard, lap.beamBInboard,
		roof.firstSeat, roof.secondSeat, roof.rafterDrop, center, tailRun, gap} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return result, fmt.Errorf("fit loose rafters: inputs must be finite")
		}
	}
	if fit.hip == nil || fit.post == nil || fit.key == nil || gap < yosemune.TightGap ||
		roof.rafterDrop <= 0 || tailRun <= 0 {
		return result, fmt.Errorf("fit loose rafters: fitted hip, post, key, and positive dimensions are required")
	}
	for pair, station := range []float64{0, roof.firstSeat, roof.secondSeat} {
		for side, risesX := range []bool{true, false} {
			var rafter *decad.Body
			var err error
			switch pair {
			case 0:
				stop := float64(-beamBOutboard + 18)
				if !risesX {
					stop = -lap.beamAOutboard + 18
				}
				rafter, err = b.verticalStopRafter(station, stop, tailRun, roof.rafterDrop, gap, risesX, false)
			case 1:
				jack := yosemune.JackRafter{Station: station, Drop: roof.rafterDrop,
					Outboard: tailRun, Clearance: gap, RisesX: risesX}
				result.hip, rafter, err = b.fitMiddleRafter(result.hip, jack)
			case 2:
				stop := center - 52.5 + 12
				rafter, err = b.verticalStopRafter(station, stop, tailRun, roof.rafterDrop, gap, risesX, false)
				if err == nil {
					d := rafterCheekNormal(risesX)
					rafter, err = b.cutCheekHalfspace(rafter, d, 45+gap, true)
				}
			}
			if err != nil {
				return result, fmt.Errorf("fit rafter pair %d side %d: %w", pair, side, err)
			}
			result.rafters[pair*2+side] = rafter
		}
	}
	return result, nil
}

func (b *builder) cutInnerPostRafterSeats(post *decad.Body, roof outerPostParams, gap, center, tailRun float64) (*decad.Body, error) {
	if post == nil {
		return nil, fmt.Errorf("cut inner post rafter seats: post is nil")
	}
	for _, value := range []float64{roof.secondSeat, roof.rafterDrop, gap, center, tailRun} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, fmt.Errorf("cut inner post rafter seats: inputs must be finite")
		}
	}
	if gap <= 0 || roof.rafterDrop <= 0 || tailRun <= 0 {
		return nil, fmt.Errorf("cut inner post rafter seats: dimensions must be positive")
	}
	stop := center - 52.5 + 12
	outsideWall := 52.5 + center - (roof.secondSeat + 22.5 + gap)
	tipWidth := roof.secondSeat + 22.5 - stop - (45+gap)*math.Sqrt2
	if outsideWall < 2 || tipWidth < 2 {
		return nil, fmt.Errorf("inner post seat needs a 2 mm wall and tip: wall %.3f mm, tip %.3f mm", outsideWall, tipWidth)
	}
	for _, risesX := range []bool{true, false} {
		tool, err := b.verticalStopRafter(roof.secondSeat, stop, tailRun, roof.rafterDrop,
			gap, risesX, true)
		if err != nil {
			return nil, fmt.Errorf("build expanded rear rafter seat: %w", err)
		}
		tool, err = b.cutCheekHalfspace(tool, rafterCheekNormal(risesX), 45, true)
		if err != nil {
			return nil, fmt.Errorf("limit rear seat to cheek side: %w", err)
		}
		post, err = decad.Cut(post, tool).Do(b.ctx)
		if err != nil {
			return nil, fmt.Errorf("cut rear post rafter seat: %w", err)
		}
	}
	return post, nil
}

func rafterCheekNormal(risesX bool) r3.Vec {
	if risesX {
		return r3.Vec{X: -1, Y: 1}
	}
	return r3.Vec{X: 1, Y: -1}
}
