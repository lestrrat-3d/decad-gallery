package yosemunetwist

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/sketch"
)

// Params sets the demonstrator's beam lengths, post height and fit clearance.
type Params struct {
	BeamAInboard float64
	BeamBInboard float64
	PostHeight   float64
	FitClearance float64
}

// Assembly holds the placed timber bodies and verified construction sketches.
type Assembly struct {
	BeamA       *decad.Body
	BeamB       *decad.Body
	CornerPost  *decad.Body
	OuterPostA  *decad.Body
	OuterPostB  *decad.Body
	Brace       *decad.Body
	HipSupport  *decad.Body
	Hip         *decad.Body
	InnerPost   *decad.Body
	Key         *decad.Body
	ShortArms   [2]*decad.Body
	Rafters     [6]*decad.Body
	FaceBoards  [4]*decad.Body
	EavesBoards [2]*decad.Body
	Sketches    []*sketch.Sketch
}

// DefaultParams returns the measured gallery demonstrator dimensions.
func DefaultParams() Params {
	return Params{
		BeamAInboard: 690,
		BeamBInboard: 700,
		PostHeight:   105,
		FitClearance: 0.25,
	}
}

// Build constructs the step 10 twisted-lap corner assembly with its eaves boards in doc.
func Build(ctx context.Context, doc *decad.Document, p Params) (*Assembly, error) {
	if ctx == nil {
		return nil, fmt.Errorf("yosemunetwist: nil context")
	}
	if doc == nil {
		return nil, fmt.Errorf("yosemunetwist: nil document")
	}
	if !isFiniteTwist(p.BeamAInboard) || !isFiniteTwist(p.BeamBInboard) || !isFiniteTwist(p.PostHeight) || !isFiniteTwist(p.FitClearance) {
		return nil, fmt.Errorf("yosemunetwist: parameters must be finite")
	}
	if p.PostHeight <= 0 {
		return nil, fmt.Errorf("yosemunetwist: post height must be positive")
	}
	if p.FitClearance < 0.2 || p.FitClearance >= 1 {
		return nil, fmt.Errorf("yosemunetwist: fit clearance must be in [0.2, 1)")
	}
	minimumRun := 590 + 15 + p.FitClearance + (52.5+p.FitClearance)*math.Sqrt2
	if p.BeamAInboard <= minimumRun || p.BeamBInboard <= minimumRun {
		return nil, fmt.Errorf("yosemunetwist: inboard beam lengths must exceed %g", minimumRun)
	}

	b := &builder{ctx: ctx, doc: doc}
	lap := lapParams{
		beamAOutboard: 180,
		beamAInboard:  p.BeamAInboard,
		beamBInboard:  p.BeamBInboard,
		postBelow:     p.PostHeight,
		postAbove:     100,
		clearance:     p.FitClearance,
	}
	hip := hipParams{
		depth:       105,
		backingDrop: 9,
		outboard:    720,
		inboard:     720,
		rafterDrop:  20,
	}
	outer := outerPostParams{
		endSetback:  60,
		tenonHeight: 25,
		firstSeat:   207,
		secondSeat:  2 * 207,
		rafterDrop:  hip.rafterDrop,
	}

	initial, err := b.buildFrameWithHip(lap, hip)
	if err != nil {
		return nil, fmt.Errorf("yosemunetwist: build hip fit: %w", err)
	}
	posts, err := b.fitOuterPosts(initial.frameMembers, lap, outer)
	if err != nil {
		return nil, fmt.Errorf("yosemunetwist: fit outer posts: %w", err)
	}
	braced, err := b.fitBrace(posts, lap, 590)
	if err != nil {
		return nil, fmt.Errorf("yosemunetwist: fit diagonal brace: %w", err)
	}
	currentFrame := initial
	currentFrame.frameMembers = braced.frameMembers
	support, err := b.fitHipSupport(currentFrame, hip, 590, p.FitClearance)
	if err != nil {
		return nil, fmt.Errorf("yosemunetwist: fit hip support: %w", err)
	}
	tongue, err := b.shapeHipTongue(support.hip, initial.hipUnderside, hip, 415, p.FitClearance)
	if err != nil {
		return nil, fmt.Errorf("yosemunetwist: shape hip tongue: %w", err)
	}
	tongue, err = b.relieveInnerHipCheeks(tongue, outer, p.FitClearance, false)
	if err != nil {
		return nil, fmt.Errorf("yosemunetwist: relieve hip cheeks at the inner post: %w", err)
	}
	arms, err := b.fitHipArms(tongue, hip.rafterDrop, p.FitClearance, -outer.firstSeat, 410)
	if err != nil {
		return nil, fmt.Errorf("yosemunetwist: fit hip arms: %w", err)
	}
	inner, err := b.fitInnerPost(arms.hip, initial.hipUnderside, hip, outer, 415, p.FitClearance)
	if err != nil {
		return nil, fmt.Errorf("yosemunetwist: fit interior post and key: %w", err)
	}
	innerPost, err := b.cutInnerPostRafterSeats(inner.post, outer, p.FitClearance, 415, 410)
	if err != nil {
		return nil, fmt.Errorf("yosemunetwist: cut interior post rafter seats: %w", err)
	}
	inner.post = innerPost
	rafters, err := b.fitRoofRafters(inner, lap, outer, 415, 410)
	if err != nil {
		return nil, fmt.Errorf("yosemunetwist: fit loose rafters: %w", err)
	}
	boards, err := b.buildFaceBoards(outer, p.FitClearance)
	if err != nil {
		return nil, fmt.Errorf("yosemunetwist: build face boards: %w", err)
	}
	eavesBoards, err := b.buildEavesBoards(hip.rafterDrop, 410, p.FitClearance)
	if err != nil {
		return nil, fmt.Errorf("yosemunetwist: build eaves boards: %w", err)
	}

	assembly := &Assembly{
		BeamA:       braced.beamA,
		BeamB:       braced.beamB,
		CornerPost:  braced.cornerPost,
		OuterPostA:  braced.outerA,
		OuterPostB:  braced.outerB,
		Brace:       braced.brace,
		HipSupport:  support.support,
		Hip:         rafters.hip,
		InnerPost:   rafters.post,
		Key:         rafters.key,
		ShortArms:   arms.arms,
		Rafters:     rafters.rafters,
		FaceBoards:  boards,
		EavesBoards: eavesBoards,
		Sketches:    b.sketches,
	}

	containers := []struct {
		name  string
		parts []*decad.Body
	}{
		{name: "Eaves Beams", parts: []*decad.Body{assembly.BeamA, assembly.BeamB}},
		{name: "Base Posts", parts: []*decad.Body{assembly.CornerPost, assembly.OuterPostA, assembly.OuterPostB}},
		{name: "Diagonal Brace", parts: []*decad.Body{assembly.Brace}},
		{name: "Hip Supports", parts: []*decad.Body{assembly.HipSupport, assembly.InnerPost}},
		{name: "Hip Rafter", parts: []*decad.Body{assembly.Hip}},
		{name: "Hip Key", parts: []*decad.Body{assembly.Key}},
		{name: "Common Rafters", parts: []*decad.Body{
			assembly.ShortArms[0], assembly.ShortArms[1],
			assembly.Rafters[0], assembly.Rafters[1], assembly.Rafters[2],
			assembly.Rafters[3], assembly.Rafters[4], assembly.Rafters[5],
		}},
		{name: "Face Boards", parts: []*decad.Body{
			assembly.FaceBoards[0], assembly.FaceBoards[1],
			assembly.FaceBoards[2], assembly.FaceBoards[3],
		}},
		{name: "Eaves Boards", parts: []*decad.Body{assembly.EavesBoards[0], assembly.EavesBoards[1]}},
	}
	for _, group := range containers {
		container, err := doc.Root().ChildNamed(group.name)
		if err != nil {
			return nil, fmt.Errorf("yosemunetwist: get %q container: %w", group.name, err)
		}
		for _, body := range group.parts {
			if err := container.AddBody(body); err != nil {
				return nil, fmt.Errorf("yosemunetwist: add body to %q: %w", group.name, err)
			}
		}
	}
	return assembly, nil
}

func isFiniteTwist(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
