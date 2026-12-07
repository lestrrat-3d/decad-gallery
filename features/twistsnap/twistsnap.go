// Package twistsnap adds a quarter-turn bayonet joint with a spring detent to two caller-owned solids.
package twistsnap

import (
	"context"
	"fmt"
	"slices"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// LockAngle is the rotation from entry to the nominal locked pose, in degrees.
const LockAngle = 90

const (
	springAngle = -30
	snapAngle   = 78
	camRadius   = 2.5
	padRadius   = 19
)

// Params sizes both halves of the joint.
type Params struct {
	// Scale multiplies all linear dimensions. It ranges from 1 to 1.25.
	Scale float64
	// SnapInterference is the maximum pad interference in millimeters before scaling. It ranges from 0.25 to 0.40.
	SnapInterference float64
}

// DefaultParams returns the full-size joint with a nominal 0.35 mm of detent interference.
func DefaultParams() Params { return Params{Scale: 1, SnapInterference: 0.35} }

// Validate rejects non-finite values and values outside the supported ranges.
func (p Params) Validate() error {
	if !(p.Scale >= 1 && p.Scale <= 1.25) {
		return fmt.Errorf("twistsnap: Scale must be in [1, 1.25], got %g", p.Scale)
	}
	if !(p.SnapInterference >= 0.25 && p.SnapInterference <= 0.40) {
		return fmt.Errorf("twistsnap: SnapInterference must be in [0.25, 0.40] mm, got %g", p.SnapInterference)
	}
	return nil
}

// Joint holds the two finished hosts and the verified sketches that formed the feature.
type Joint struct {
	Receiver, Rotor *decad.Body
	Sketches        []*sketch.Sketch
}

// Apply shapes the two supplied solids and returns them at the insertion pose. The frame's origin lies
// on the receiver face, N points toward the rotor, and the entry lugs lie on the U axis. Turn the rotor
// by LockAngle about N to reach the locked pose.
//
// The receiver must supply solid stock of radius 26 from Z=-4 to 0. The rotor must supply stock of radius 13
// from Z=11 to 12. These dimensions scale with p.Scale. The rest of each host must stay behind its mounting
// face and clear the other host throughout the motion. See instructions.md for the assembly and print contract.
// Both hosts must be live solids in doc. The feature consumes them as the underlying Decad operations do.
func Apply(ctx context.Context, doc *decad.Document, p Params, f r3.Frame, receiver, rotor *decad.Body) (*Joint, error) {
	if ctx == nil || doc == nil || receiver == nil || rotor == nil || receiver == rotor {
		return nil, fmt.Errorf("twistsnap: a context, document and two distinct hosts are required")
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if !f.IsValid() {
		return nil, fmt.Errorf("twistsnap: frame must be valid")
	}
	live := doc.Bodies()
	if !slices.Contains(live, receiver) || !slices.Contains(live, rotor) || !receiver.IsSolid() || !rotor.IsSolid() {
		return nil, fmt.Errorf("twistsnap: both hosts must be live solids of the document")
	}

	b := builder{ctx: ctx, doc: doc, p: p, f: f}
	lower, err := b.receiver(receiver)
	if err != nil {
		return nil, err
	}
	upper, err := b.rotor(rotor)
	if err != nil {
		return nil, err
	}
	return &Joint{Receiver: lower, Rotor: upper, Sketches: b.sketches}, nil
}

type builder struct {
	ctx      context.Context
	doc      *decad.Document
	p        Params
	f        r3.Frame
	sketches []*sketch.Sketch
}

func (b *builder) receiver(host *decad.Body) (*decad.Body, error) {
	seat, err := b.revolve("pilot seat", r3.Vec{}, []vertex{
		{0, -2.5, 0}, {9.5, -2.5, 0.5}, {9.5, -0.5, 0}, {10, 0, 0}, {10, 0.5, 0}, {0, 0.5, 0},
	})
	if err != nil {
		return nil, err
	}
	if err := b.placeTool(host, seat); err != nil {
		return nil, fmt.Errorf("twistsnap: place pilot seat cutter: %w", err)
	}
	host, err = decad.Cut(host, seat).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: cut pilot seat: %w", err)
	}
	for _, sign := range []float64{1, -1} {
		keeper, err := b.polygonPrism("keeper", r3.Vec{X: -5 * sign}, b.f.V().Scale(sign), b.f.N(), 12.5, []vertex{
			{21, -0.5, 0}, {24, -0.5, 0}, {24, 7, 0}, {13, 7, 0}, {13, 4, 0},
			{20.125, 4, 0}, {20.5, 3.625, 0}, {20.5, 0.5, 0}, {21, 0, 0},
		})
		if err != nil {
			return nil, err
		}
		host, err = b.join("keeper", host, keeper)
		if err != nil {
			return nil, err
		}
		stop := []vertex{{-7.5, -0.5, 0}, {-3.125, -0.5, 0}, {-3.125, 0, 0}, {-3.5, 0.375, 0}, {-3.5, 3.5, 0}, {-7.5, 3.5, 0}}
		entryStop, err := b.polygonPrism("entry stop", r3.Vec{X: 14 * sign}, b.f.V().Scale(sign), b.f.N(), 8, stop)
		if err != nil {
			return nil, err
		}
		host, err = b.join("entry stop", host, entryStop)
		if err != nil {
			return nil, err
		}
		lockStop, err := b.polygonPrism("lock stop", r3.Vec{Y: 20 * sign}, b.f.U().Scale(sign), b.f.N(), 6, stop)
		if err != nil {
			return nil, err
		}
		host, err = b.join("lock stop", host, lockStop)
		if err != nil {
			return nil, err
		}
	}
	camCenter := polar(padRadius-camRadius+b.p.SnapInterference, 90+springAngle+snapAngle)
	cam, err := b.revolve("detent cam", camCenter, []vertex{
		{0, -0.5, 0}, {5, -0.5, 0}, {5, 0, 0}, {camRadius, 0, 2}, {camRadius, 10.5, 0}, {0, 10.5, 0},
	})
	if err != nil {
		return nil, err
	}
	return b.join("detent cam", host, cam)
}

func (b *builder) rotor(host *decad.Body) (*decad.Body, error) {
	neck, err := b.revolve("neck", r3.Vec{}, []vertex{
		{0, 3, 0}, {12.5, 3, 0}, {12.5, 3.5, 0}, {12, 4, 0}, {12, 11.5, 0}, {0, 11.5, 0},
	})
	if err != nil {
		return nil, err
	}
	host, err = b.join("neck", host, neck)
	if err != nil {
		return nil, err
	}
	flange, err := b.prism("lug flange", r3.Vec{Z: 0.5}, b.f.U(), b.f.V(), 3, func(sk *sketch.Sketch) {
		drawFlange(sk, b.p.Scale)
	})
	if err != nil {
		return nil, err
	}
	host, err = b.join("lug flange", host, flange)
	if err != nil {
		return nil, err
	}
	pilot, err := b.revolve("pilot", r3.Vec{}, []vertex{
		{0, -2, 0}, {8.5, -2, 0}, {9, -1.5, 0}, {9, 0, 0}, {9.5, 0.5, 0}, {9.5, 0.75, 0}, {0, 0.75, 0},
	})
	if err != nil {
		return nil, err
	}
	host, err = b.join("pilot", host, pilot)
	if err != nil {
		return nil, err
	}
	spring, err := b.spring()
	if err != nil {
		return nil, err
	}
	return b.join("spring mount", host, spring)
}

func (b *builder) spring() (*decad.Body, error) {
	dir := polar(1, springAngle)
	u := b.f.U().Scale(dir.X).Add(b.f.V().Scale(dir.Y))
	v := b.f.N().Cross(u)
	return b.polygonPrism("spring", r3.Vec{Z: 8}, u, v, 3.5, []vertex{
		{-3, 22.6, 0}, {-3, 21, 0}, {-1, padRadius, 0}, {1, padRadius, 0}, {3, 21, 0},
		{17, 21, 0.8}, {17, 11, 1.75}, {4, 11, 0}, {4, -11, 0}, {22, 3, 0}, {22, 22.6, 0},
	})
}

func (b *builder) join(name string, host, tool *decad.Body) (*decad.Body, error) {
	if err := b.placeTool(host, tool); err != nil {
		return nil, fmt.Errorf("twistsnap: place %s: %w", name, err)
	}
	body, err := decad.Union(host, tool).Do(b.ctx)
	if err != nil {
		return nil, fmt.Errorf("twistsnap: add %s: %w", name, err)
	}
	return body, nil
}

func (b *builder) placeTool(host, tool *decad.Body) error {
	container, err := b.doc.ContainerOf(host)
	if err != nil {
		return err
	}
	return container.AddBody(tool)
}
