package yosemunetwist

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
)

type hipSupportFit struct {
	support *decad.Body
	hip     *decad.Body
}

func (b *builder) fitHipSupport(frame frameWithHip, params hipParams, station, gap float64) (hipSupportFit, error) {
	values := []float64{params.depth, params.backingDrop, params.outboard, params.inboard, params.rafterDrop, station, gap}
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return hipSupportFit{}, fmt.Errorf("fit short hip support: input must be finite")
		}
	}
	if frame.hip == nil || !frame.hipUnderside.IsValid() {
		return hipSupportFit{}, fmt.Errorf("fit short hip support: fitted hip and underside frame are required")
	}
	if params.depth <= 0 || params.backingDrop < 0 || params.outboard <= 0 || params.inboard <= 0 || gap <= 0 || station <= 0 {
		return hipSupportFit{}, fmt.Errorf("fit short hip support: depth, runs, station, and gap must be positive")
	}
	if params.backingDrop >= params.depth {
		return hipSupportFit{}, fmt.Errorf("fit short hip support: backing drop must be less than hip depth")
	}

	seat := frame.hipUnderside
	u, v, n, origin := seat.U(), seat.V(), seat.N(), seat.Origin()
	if v.Z <= 0 {
		return hipSupportFit{}, fmt.Errorf("fit short hip support: underside normal has nonpositive vertical component")
	}
	center := (station + 60) / 2
	x, y := center, center
	z0 := origin.Z - (v.X*(x-origin.X)+v.Y*(y-origin.Y))/v.Z
	baseZ := 160 + gap
	if !hipSupportFinite(z0) || z0+40 <= baseZ {
		return hipSupportFit{}, fmt.Errorf("fit short hip support: shoulder height %.6g does not clear base %.6g", z0, baseZ)
	}
	// The four corners must remain above the brace top after the normal offset.
	for _, dx := range []float64{-35, 35} {
		for _, dy := range []float64{-35, 35} {
			cornerZ := z0 - (v.X*dx+v.Y*dy+gap)/v.Z
			if cornerZ <= baseZ {
				return hipSupportFit{}, fmt.Errorf("fit short hip support: shoulder corner reaches %.6g below post base %.6g", cornerZ, baseZ)
			}
		}
	}

	pegBottom, pegTop := z0-20, z0-gap/v.Z+20
	if pegTop <= pegBottom {
		return hipSupportFit{}, fmt.Errorf("fit short hip support: peg height %.6g is not positive", pegTop-pegBottom)
	}
	socketHalf := 12.5 + gap
	socketTop := pegTop + gap
	socketBottom := pegBottom
	if socketTop <= socketBottom || socketHalf <= 0 {
		return hipSupportFit{}, fmt.Errorf("fit short hip support: socket dimensions must be positive")
	}
	for _, sx := range []float64{-socketHalf, socketHalf} {
		for _, sy := range []float64{-socketHalf, socketHalf} {
			for _, sz := range []float64{socketBottom, socketTop} {
				point := r3.NewVec(x+sx, y+sy, sz).Sub(origin)
				alongU := point.Dot(u)
				alongN := point.Dot(n)
				if math.Abs(alongU) > 45-gap || alongN < -params.outboard+gap || alongN > params.inboard-gap {
					return hipSupportFit{}, fmt.Errorf("fit short hip support: socket corner exceeds hip limits (U %.6g, N %.6g)", alongU, alongN)
				}
				if sz == socketTop {
					alongV := point.Dot(v)
					if alongV > params.depth-params.backingDrop-gap {
						return hipSupportFit{}, fmt.Errorf("fit short hip support: socket roof corner reaches normal height %.6g", alongV)
					}
				}
			}
		}
	}

	stock, err := b.box(x-35, y-35, baseZ, 70, 70, z0+40-baseZ)
	if err != nil {
		return hipSupportFit{}, fmt.Errorf("fit short hip support: build shoulder stock: %w", err)
	}
	cutOrigin := origin.Sub(v.Scale(gap))
	cutFrame, err := r3.NewFrame(cutOrigin, n, v.Cross(n))
	if err != nil {
		return hipSupportFit{}, fmt.Errorf("fit short hip support: make shoulder half-space frame: %w", err)
	}
	reach := station + 400
	toolHeight := 2 * reach
	shoulderTool, err := b.prism(cutFrame, -reach, -reach, 2*reach, 2*reach, toolHeight)
	if err != nil {
		return hipSupportFit{}, fmt.Errorf("fit short hip support: build shoulder half-space: %w", err)
	}
	support, err := decad.Cut(stock, shoulderTool).Do(b.ctx)
	if err != nil {
		return hipSupportFit{}, fmt.Errorf("fit short hip support: trim shoulder: %w", err)
	}

	peg, err := b.box(x-12.5, y-12.5, pegBottom, 25, 25, pegTop-pegBottom)
	if err != nil {
		return hipSupportFit{}, fmt.Errorf("fit short hip support: build peg: %w", err)
	}
	support, err = decad.Union(support, peg).Do(b.ctx)
	if err != nil {
		return hipSupportFit{}, fmt.Errorf("fit short hip support: join peg: %w", err)
	}

	socket, err := b.box(x-socketHalf, y-socketHalf, socketBottom, 2*socketHalf, 2*socketHalf, socketTop-socketBottom)
	if err != nil {
		return hipSupportFit{}, fmt.Errorf("fit short hip support: build hip socket: %w", err)
	}
	fittedHip, err := decad.Cut(frame.hip, socket).Do(b.ctx)
	if err != nil {
		return hipSupportFit{}, fmt.Errorf("fit short hip support: cut hip socket: %w", err)
	}
	return hipSupportFit{support: support, hip: fittedHip}, nil
}

func hipSupportFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
