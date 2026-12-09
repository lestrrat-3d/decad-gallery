package disclock

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// shacklePath is the shackle's centre line in its locked pose: up the short leg, round the bow, down the long leg.
func shacklePath() (*decad.Path, error) {
	return decad.NewPath(r3.Vec{X: legX, Z: shortLegZ0},
		decad.LineTo{End: r3.Vec{X: legX, Z: bowZ}},
		decad.ArcAround{Center: r3.Vec{Z: bowZ}, Axis: r3.Vec{Y: -1}, End: r3.Vec{X: -legX, Z: bowZ}},
		decad.LineTo{End: r3.Vec{X: -legX, Z: longLegZ0}},
	)
}

// sweepSection sweeps the section drawn by draw, in the plane normal to the short leg at its foot (U along +X, V
// along +Y), along the shackle's centre line.
func (b *builder) sweepSection(draw func(*sketch.Sketch)) (*decad.Body, error) {
	s, err := sketchOn(r3.Vec{X: legX, Z: shortLegZ0}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	if err != nil {
		return nil, err
	}
	draw(s)
	profile, err := verifiedProfile(b.ctx, s, 0)
	if err != nil {
		return nil, err
	}
	path, err := shacklePath()
	if err != nil {
		return nil, err
	}
	return decad.Sweep(b.doc, s, profile, path).Do(b.ctx)
}

// shackle builds the U shackle in its locked pose, then cuts the short leg's lock groove and the long leg's longer
// groove that keeps the opened shackle captive. Its section is round, of radius legRadius, except on the -Y side: a
// flat legFlat from the centre line, a chord where the round leans 45 degrees. The shackle prints on that flat, which
// runs unbroken under the legs and the bow, so no surface of it leans more than 45 degrees over the bed, and no part of
// the section stands outside the round.
// The legs keep their round fit in the housing's holes, and the cam lobes reach only the round part of each leg.
func (b *builder) shackle() (*decad.Body, error) {
	body, err := b.sweepSection(func(s *sketch.Sketch) {
		outline(s, []vertex{arcFrom(legFlat, -legFlat, 0, 0), pt(-legFlat, -legFlat)})
	})
	if err != nil {
		return nil, fmt.Errorf("shackle sweep: %w", err)
	}
	for _, leg := range []struct{ x, drop float64 }{{legX, 0}, {-legX, lift}} {
		if body, err = b.cutLegGroove(body, leg.x, leg.drop); err != nil {
			return nil, err
		}
	}
	return body, nil
}

// cutLegGroove cuts the cam groove in the leg at x, drop below the short leg's. The shackle only lifts and never
// swings, so the groove holds only what the lobe sweeps: the leg within legX-grooveCore of the cam axis, a Regular gap
// past the lobe's tip, revolved about the cam axis over the leg's width. The rest of the leg, its flat underside with
// it, stays whole, so no part of the leg hangs over the bed. In the cam's meridian the lower flank runs at 45 degrees,
// 0.35 normal to the lobe's gusset, and the top meets the inner face through a 45 degree bevel, so no corner turns
// more than 45 degrees.
func (b *builder) cutLegGroove(body *decad.Body, x, drop float64) (*decad.Body, error) {
	s, err := sketchOn(r3.Vec{}, r3.Vec{X: math.Copysign(1, x)}, r3.Vec{Z: 1})
	if err != nil {
		return nil, err
	}
	low := camZ - lobeHalf - chamberGap*1.4142 - (grooveCore - (legX - lobeOuter)) - drop
	r, in := legX-grooveCore, legX-legRadius-0.5
	polygon(s, [2]float64{r, low}, [2]float64{in, low - (r - in)}, [2]float64{in, grooveTop},
		[2]float64{r - grooveBevel, grooveTop}, [2]float64{r, grooveTop - grooveBevel})
	span := math.Asin((legRadius+0.5)/legX)*180/math.Pi + 5 // degrees each side of the leg's centre line
	cut, err := b.cutRevolve(body, s, 0, r3.Vec{}, r3.Vec{Z: 1}, decad.SymmetricAngle{A: units.Degrees(span)})
	if err != nil {
		return nil, fmt.Errorf("leg groove: %w", err)
	}
	return cut, nil
}
