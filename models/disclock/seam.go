package disclock

import (
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// Each housing half's cavities meet the seam face Y = 0 in edges that Surface edge finishing chamfers. Decad's
// chamfer reads only a prism, a revolve or a one-line sweep, and these edges come from the cavity cuts, so each cavity
// is followed by a tool that bevels its own seam edges: the cavity's section on the seam, grown, cut into the half
// with a 45 degree taper.

const (
	// seamLead starts a seam tool this far outside the half, so its cap clears the seam plane.
	seamLead = 0.5
	// seamPast runs a seam tool this far past the chamfer depth, so its far cap ends inside the cavity, clear of
	// every wall.
	seamPast = 0.5
	// seamCorner is the radius of the bore tool's corner arcs at the seam: the bore's cornerRound grown by the chamfer,
	// rounded to a value whose sums float64 holds exactly, as a tapered extrude takes only arcs whose ends lie on
	// their circles.
	seamCorner = 1.125
)

// seamSection is one cavity's section on the seam plane, in world (X, Z), counter-clockwise seen from -Y.
type seamSection struct {
	xz      [][2]float64
	rounded bool // the bore: a rectangle with round corners
}

// rect is the rectangle from (x0, z0) to (x1, z1), counter-clockwise.
func rect(x0, z0, x1, z1 float64) [][2]float64 {
	return [][2]float64{{x0, z0}, {x1, z0}, {x1, z1}, {x0, z1}}
}

// seamSections are the sections of the cavities whose seam edges take the chamfer, by name.
func seamSections(name string) seamSection {
	inner, outer, top := chamberSection()
	switch name {
	case "bore":
		return seamSection{xz: rect(-housingBore, frontWall, housingBore, ceilingZ), rounded: true}
	case "keyway":
		return seamSection{xz: rect(-(neckRadius + 0.35), -1, boreRadius, frontWall+1)}
	case "column":
		return seamSection{xz: rect(-columnBore, ceilingZ-1, columnBore, columnTop), rounded: true}
	case "short leg":
		return seamSection{xz: rect(legX-legHole, shortLegZ0-legHoleGap, legX+legHole, bodyTop+1), rounded: true}
	case "long leg":
		return seamSection{xz: rect(-legX-legHole, ceilingZ-1, -legX+legHole, bodyTop+1)}
	case "short chamber":
		return seamSection{xz: rect(inner, chamberFloor, outer, top), rounded: true}
	case "wide chamber":
		return seamSection{xz: rect(-outer, chamberFloor, -inner, top), rounded: true}
	}
	panic("disclock: no seam section " + name)
}

// seamChamfer bevels the seam edges of the named cavity in the half on side by MinChamfer at 45 degrees.
func (b *builder) seamChamfer(body *decad.Body, side float64, name string) (*decad.Body, error) {
	tool, err := b.seamTool(side, seamSections(name), edgefinish.MinChamfer)
	if err != nil {
		return nil, fmt.Errorf("seam chamfer %s: %w", name, err)
	}
	if body, err = decad.Cut(body, tool).Do(b.ctx); err != nil {
		return nil, fmt.Errorf("seam chamfer cut %s (side %+.0f): %w", name, side, err)
	}
	return body, nil
}

// seamTool builds the tool for sec: its section grown by c + seamLead on the plane seamLead outside the half on
// side, extruded into the half with a 45 degree taper. At the seam it is the section grown by c, at depth c the
// section itself, and it ends seamPast further on, inside the cavity.
func (b *builder) seamTool(side float64, sec seamSection, c float64) (*decad.Body, error) {
	// The sketch normal points into the half: U x V = side * Y.
	u := r3.Vec{X: 1}
	if side > 0 {
		u = r3.Vec{X: -1}
	}
	s, err := sketchOn(r3.Vec{Y: -side * seamLead}, u, r3.Vec{Z: 1})
	if err != nil {
		return nil, err
	}
	grown := grow(sec.xz, c+seamLead)
	pts := make([][2]float64, len(grown))
	for i, p := range grown {
		pts[i] = [2]float64{p[0], p[1]}
		if side > 0 {
			pts[i][0] = -p[0]
		}
	}
	if side > 0 {
		// Mirroring X reverses the loop; walk it backward to keep it counter-clockwise.
		for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
			pts[i], pts[j] = pts[j], pts[i]
		}
	}
	if sec.rounded {
		const r = seamCorner + seamLead
		x0, z0 := math.Min(pts[0][0], pts[2][0]), math.Min(pts[0][1], pts[2][1])
		x1, z1 := math.Max(pts[0][0], pts[2][0]), math.Max(pts[0][1], pts[2][1])
		outline(s, []vertex{pt(x0+r, z0), arcFrom(x1-r, z0, x1-r, z0+r), pt(x1, z0+r), arcFrom(x1, z1-r, x1-r, z1-r),
			pt(x1-r, z1), arcFrom(x0+r, z1, x0+r, z1-r), pt(x0, z1-r), arcFrom(x0, z0+r, x0+r, z0+r)})
	} else {
		polygon(s, pts...)
	}
	profile, err := verifiedProfile(b.ctx, s, 0)
	if err != nil {
		return nil, err
	}
	return decad.Extrude(b.doc, s, profile, distance(c+seamLead+seamPast)).Taper(units.Degrees(45)).Do(b.ctx)
}

// grow offsets a convex counter-clockwise polygon outward by d, mitring its corners.
func grow(xz [][2]float64, d float64) [][2]float64 {
	n := len(xz)
	type line struct{ nx, nz, off float64 }
	lines := make([]line, n)
	for i := range xz {
		a, b := xz[i], xz[(i+1)%n]
		dx, dz := b[0]-a[0], b[1]-a[1]
		l := math.Hypot(dx, dz)
		nx, nz := dz/l, -dx/l // outward normal of a counter-clockwise loop
		lines[i] = line{nx, nz, nx*a[0] + nz*a[1] + d}
	}
	out := make([][2]float64, n)
	for i := range xz {
		p, q := lines[(i+n-1)%n], lines[i]
		det := p.nx*q.nz - p.nz*q.nx
		out[i] = [2]float64{(p.off*q.nz - p.nz*q.off) / det, (p.nx*q.off - p.off*q.nx) / det}
	}
	return out
}
