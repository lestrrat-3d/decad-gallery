package handcrankfan

import (
	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/bevelgear"
	"github.com/lestrrat-3d/r3"
)

// Bevel pair: Module 2, 28 driving teeth and 14 pinion teeth. The heel distances are the pair's:
// the driving heel is Module*14/2 + Module*28/8 and the pinion heel is Module*28/2 + Module*14/8.
const (
	gearModule  = 2
	drivingHeel = 21
	pinionHeel  = 31.5
	// bevelBacklash thins each bevel gear's teeth, so the printed pair has play.
	bevelBacklash = 0.2
)

// bevelParams are the bevel pair's parameters, without its placement. The spline bores are cut after the build.
func bevelParams() bevelgear.Params {
	p := bevelgear.DefaultParams()
	p.Module, p.Teeth, p.MateTeeth, p.SpiralAngle = gearModule, 28, 14, 0
	p.EnableBore = false
	p.Backlash = bevelBacklash
	return p
}

// drive builds the bevel pair, the crank parts and the pinion. The gears sit against the gearbox walls: each wall's
// inner face is 0.4 mm from its gear's back face.
func (b *builder) drive() {
	if b.err != nil {
		return
	}
	b.name = "bevel pair"
	gp := bevelParams()
	placement := frame(r3.Vec{X: drivingHeel, Z: axisHeight}, r3.Vec{Y: -1}, r3.Vec{Z: 1})
	gp.Placement = &placement
	pair, err := bevelgear.BuildPair(b.ctx, b.doc, gp)
	b.fail("build bevel pair", err)
	if b.err != nil {
		return
	}

	drivingBox, err := b.doc.ContainerOf(pair.Driving)
	b.fail("find the driving gear's container", err)
	pinionBox, err := b.doc.ContainerOf(pair.Pinion)
	b.fail("find the pinion's container", err)
	if b.err != nil {
		return
	}
	b.bevel = map[string]*decad.Container{"driving-gear": drivingBox, "pinion": pinionBox}

	// The pair's bodies sit in the pair's own containers, and Decad cuts only within one container, so they move to the root.
	b.fail("move the gears to the root", b.doc.Root().AddBody(pair.Driving))
	b.fail("move the gears to the root", b.doc.Root().AddBody(pair.Pinion))
	b.part("driving-gear", "gear", "drive", func() *decad.Body { return b.splineCut(pair.Driving, driveSpline, -5, 30, pressFit+bevelBound) })
	b.part("drive-gear", "gear", "drive", func() *decad.Body { return b.spurGear(axisHeight, true) })
	b.part("drive-shaft", "shaft", "drive", func() *decad.Body {
		return b.shaftWithCollar(driveSpline, -10, driveShaftEnd)
	})
	b.crank()

	b.part("pinion", "gear", "fan", func() *decad.Body { return b.splineCut(pair.Pinion, fanSpline, -2, 40, pressFit+bevelBound) })
}
