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

func (b *builder) verticalStopRafter(station, stop, tailRun, drop, gap, topRelief float64, risesX, expanded bool) (*decad.Body, error) {
	if !finiteRafterValues(station, stop, tailRun, drop, gap, topRelief) || tailRun <= 0 || gap < 0 || topRelief < 0 {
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
		55+2*sectionGap+topRelief, length)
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
	gap := lap.clearance
	aOutboard := lap.beamAOutboard
	if !finiteRafterValues(gap, aOutboard, roof.firstSeat, roof.secondSeat, roof.rafterDrop, center, tailRun) ||
		gap <= 0 || aOutboard <= 0 || roof.firstSeat <= 0 || roof.secondSeat <= roof.firstSeat || tailRun <= 0 {
		return roofRafterFit{}, fmt.Errorf("invalid roof rafter dimensions")
	}
	if roof.secondSeat-roof.firstSeat < 45+2*gap {
		return roofRafterFit{}, fmt.Errorf("inboard rafter seats do not have a positive gap")
	}
	stopShortX := float64(-beamBOutboard + 18)
	stopShortY := -aOutboard + 18
	stopRear := center - 52.5 + 12
	tailCoord := -60 - tailRun*2/math.Sqrt(5)
	if stopShortX-tailCoord <= gap || stopShortY-tailCoord <= gap || stopRear-tailCoord <= gap {
		return roofRafterFit{}, fmt.Errorf("rafter head does not pass its tail")
	}
	if math.Abs(roof.secondSeat-center)+22.5 >= 52.5-gap {
		return roofRafterFit{}, fmt.Errorf("rear rafter head falls outside the tall post width")
	}
	if roof.secondSeat-22.5-stopRear <= gap {
		return roofRafterFit{}, fmt.Errorf("rear rafter heads do not clear the opposite slope")
	}
	if stopRear <= center-52.5 || stopRear >= center+52.5 {
		return roofRafterFit{}, fmt.Errorf("rear rafter head is outside the tall post face")
	}

	result := roofRafterFit{innerPostFit: fit}
	shortX, err := b.verticalStopRafter(0, stopShortX, tailRun, roof.rafterDrop, gap, 0, true, false)
	if err != nil {
		return roofRafterFit{}, fmt.Errorf("build short X-rising rafter: %w", err)
	}
	shortY, err := b.verticalStopRafter(0, stopShortY, tailRun, roof.rafterDrop, gap, 0, false, false)
	if err != nil {
		return roofRafterFit{}, fmt.Errorf("build short Y-rising rafter: %w", err)
	}
	result.rafters[0], result.rafters[1] = shortX, shortY

	jackX := yosemune.JackRafter{Station: roof.firstSeat, Drop: roof.rafterDrop, Outboard: tailRun, Clearance: gap, RisesX: true}
	jackY := yosemune.JackRafter{Station: roof.firstSeat, Drop: roof.rafterDrop, Outboard: tailRun, Clearance: gap, RisesX: false}
	result.hip, result.rafters[2], err = b.fitHipArmBands(fit.hip, jackX, 10, 15)
	if err != nil {
		return roofRafterFit{}, fmt.Errorf("fit middle X-rising rafter: %w", err)
	}
	result.hip, result.rafters[3], err = b.fitHipArmBands(result.hip, jackY, 10, 15)
	if err != nil {
		return roofRafterFit{}, fmt.Errorf("fit middle Y-rising rafter: %w", err)
	}

	rearX, err := b.verticalStopRafter(roof.secondSeat, stopRear, tailRun, roof.rafterDrop, gap, 0, true, true)
	if err != nil {
		return roofRafterFit{}, fmt.Errorf("build rear X-rising tool: %w", err)
	}
	result.hip, err = decad.Cut(result.hip, rearX).Do(b.ctx)
	if err != nil {
		return roofRafterFit{}, fmt.Errorf("cut rear X-rising hip seat: %w", err)
	}
	rearY, err := b.verticalStopRafter(roof.secondSeat, stopRear, tailRun, roof.rafterDrop, gap, 0, false, true)
	if err != nil {
		return roofRafterFit{}, fmt.Errorf("build rear Y-rising tool: %w", err)
	}
	result.hip, err = decad.Cut(result.hip, rearY).Do(b.ctx)
	if err != nil {
		return roofRafterFit{}, fmt.Errorf("cut rear Y-rising hip seat: %w", err)
	}
	rearRafterX, err := b.verticalStopRafter(roof.secondSeat, stopRear, tailRun, roof.rafterDrop, gap, 0, true, false)
	if err != nil {
		return roofRafterFit{}, fmt.Errorf("build rear X-rising rafter: %w", err)
	}
	rearRafterY, err := b.verticalStopRafter(roof.secondSeat, stopRear, tailRun, roof.rafterDrop, gap, 0, false, false)
	if err != nil {
		return roofRafterFit{}, fmt.Errorf("build rear Y-rising rafter: %w", err)
	}
	result.rafters[4], result.rafters[5] = rearRafterX, rearRafterY
	return result, nil
}

func (b *builder) cutInnerPostRafterSeats(post *decad.Body, roof outerPostParams, gap, center, tailRun float64) (*decad.Body, error) {
	if !finiteRafterValues(gap, center, tailRun, roof.rafterDrop, roof.secondSeat) ||
		gap <= 0 || tailRun <= 0 || roof.secondSeat <= 0 {
		return nil, fmt.Errorf("invalid inner-post rafter-seat dimensions")
	}
	stop := center - 52.5 + 12
	if roof.secondSeat-22.5-stop <= gap || math.Abs(roof.secondSeat-center)+22.5 >= 52.5-gap {
		return nil, fmt.Errorf("rear rafter seats do not clear the other slope inside the post width")
	}
	for _, risesX := range []bool{true, false} {
		tool, err := b.verticalStopRafter(roof.secondSeat, stop, tailRun, roof.rafterDrop, gap, 5, risesX, true)
		if err != nil {
			return nil, fmt.Errorf("build rear rafter seat tool: %w", err)
		}
		post, err = decad.Cut(post, tool).Do(b.ctx)
		if err != nil {
			return nil, fmt.Errorf("cut rear rafter seat: %w", err)
		}
	}
	return post, nil
}
