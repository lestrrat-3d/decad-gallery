package disclock

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/decad-gallery/internal/edgefinish"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/decad-gallery/internal/m5fastener"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// ruleContact reads mesh-held bodies at the document's 0.01 mm chain tolerance.
var ruleContact = decad.ContactRequest{PointResolution: units.Millimeters(0.05), NormalResolution: units.Radians(0.01),
	HeldChord: units.Millimeters(0.01)}

// buildKit builds the default lock in a document of its own.
func buildKit(t *testing.T) (*decad.Document, *Kit) {
	t.Helper()
	doc := NewDocument()
	kit, err := Build(t.Context(), doc, DefaultParams())
	require.NoError(t, err)
	return doc, kit
}

// printedParts are the kit's printed parts: every part but the bought bolts and nuts.
func printedParts(kit *Kit) []Part {
	var out []Part
	for _, p := range kit.Parts {
		if p.PrintUp != (r3.Vec{}) {
			out = append(out, p)
		}
	}
	return out
}

// bounds returns body's bounding box.
func bounds(t *testing.T, body *decad.Body) decad.Box {
	t.Helper()
	box, err := body.Bounds()
	require.NoError(t, err)
	return box
}

// pocketExempts lists a housing half's hex pocket corners, which match the corners of the M5 heads and nuts
// (Retained sharp corners and edges in instructions.md): the front half's head pockets and the back half's nut
// pockets, each a band round its bolt's axis.
func pocketExempts(part Part) []cornercheck.Exempt {
	var radius float64
	var reason string
	switch part.Name {
	case "Front housing half":
		radius, reason = m5fastener.HeadPocketRadius, "head pocket corners"
	case "Back housing half":
		radius, reason = m5fastener.NutPocketRadius, "nut pocket corners"
	default:
		return nil
	}
	const band = 0.3
	// A print layer near the bore's edge cuts the bore's 0.6 end rounds at a slant, so in that layer's section the
	// round reads as a tighter corner than the round itself. Which layers come close enough depends on the mesh.
	out := []cornercheck.Exempt{{
		Reason: "bore end rounds cut at a slant",
		Near: func(p r3.Vec) bool {
			r := math.Hypot(p.X, p.Y)
			return r > housingBore-1 && r < housingBore+0.1 && (math.Abs(p.Z-frontWall) < 1 || math.Abs(p.Z-ceilingZ) < 1)
		},
		Optional: true,
	}}
	for i, site := range boltSites() {
		out = append(out, cornercheck.Exempt{
			Reason: fmt.Sprintf("%s %d", reason, i+1),
			Near:   cornercheck.Annulus(site.Head, r3.Vec{Y: 1}, radius-band, radius+band),
		})
	}
	return out
}

// sharpByDesign reports whether edge e of part is one Retained sharp corners and edges in instructions.md keeps
// sharp: the disc bores' and the carrier notch's faces, on which the key drives, and the leg holes' inner seam
// edges beside the column bore.
func sharpByDesign(part Part, e *decad.Edge) bool {
	a, b := e.Start().Position().Value, e.End().Position().Value
	radial := func(p r3.Vec) float64 { return math.Hypot(p.X, p.Y) }
	switch part.Name {
	case "Disc 1", "Disc 2", "Disc 3":
		return radial(a) <= driveBore+0.05 && radial(b) <= driveBore+0.05
	case "Carrier":
		return radial(a) <= driveBore+0.05 && radial(b) <= driveBore+0.05 && math.Max(a.Z, b.Z) <= carrierWallZ1+1e-6
	case "Front housing half", "Back housing half":
		inner := legX - legHole
		return math.Abs(a.Y) < 1e-6 && math.Abs(b.Y) < 1e-6 &&
			math.Abs(math.Abs(a.X)-inner) < 0.05 && math.Abs(math.Abs(b.X)-inner) < 0.05
	}
	return false
}

// finishSlack is how much a 0.5 mm chamfer can take off what Surface edge finishing measures before it: up to 0.5
// mm off each end of a run, and a band round a face's outline. A face or run within that of the rule's size is read
// too, so a chamfered face still counts.
const (
	finishAreaSlack = 100.0
	finishRunSlack  = 2 * edgefinish.MinChamfer
)

// unfinishedEdges lists the edges of body that Surface edge finishing chamfers and that carry no chamfer: each
// salient edge of a long run on a large planar face whose face beside it is neither a 45 degree plane nor a cone.
// sharp names the edges kept sharp by design. An edge whose material wedge Decad cannot decide, such as a tangent
// edge or one beside a faceted face, is not read.
func unfinishedEdges(t *testing.T, body *decad.Body, sharp func(*decad.Edge) bool) []string {
	t.Helper()
	var out []string
	for _, f := range body.Faces() {
		plane, ok := f.Surface().(decad.Plane)
		if !ok {
			continue
		}
		area, err := f.Area()
		require.NoError(t, err)
		if area.Value.Base() < edgefinish.LargeFaceArea-finishAreaSlack {
			continue
		}
		n := plane.Frame.N()
		for _, loop := range f.Loops() {
			for _, run := range edgefinish.Runs(loop) {
				if run.Length < edgefinish.LongEdgeRun-finishRunSlack {
					continue
				}
				for _, e := range run.Edges {
					if e.Wedge() != decad.WedgeSalient || sharp(e) || bevelBeside(f, e, n) {
						continue
					}
					a, b := e.Start().Position().Value, e.End().Position().Value
					out = append(out, fmt.Sprintf("face normal %.2v: edge %.2f,%.2f,%.2f to %.2f,%.2f,%.2f", n,
						a.X, a.Y, a.Z, b.X, b.Y, b.Z))
				}
			}
		}
	}
	return out
}

// bevelBeside reports whether the face across edge e from f, whose normal is n, is a chamfer: a plane at 45 degrees
// to f or a cone.
func bevelBeside(f *decad.Face, e *decad.Edge, n r3.Vec) bool {
	for _, g := range e.Faces() {
		if g == f {
			continue
		}
		switch s := g.Surface().(type) {
		case decad.Cone:
			return true
		case decad.Plane:
			d := math.Abs(s.Frame.N().Dot(n))
			if d > 0.1 && d < 0.9 {
				return true
			}
		}
	}
	return false
}

// maxSeatBand is the widest contact band in mm that overlaps still reads as a touch.
const maxSeatBand = 0.05

// overlaps reports whether bodies a and b of doc share volume. IntersectionVolume's BooleanEmpty, in either operand
// order, proves them apart; when both orders refuse or answer 0 with a bound, ContactPair decides, and a touch or a
// band up to maxSeatBand counts as apart.
func overlaps(t *testing.T, doc *decad.Document, a, b *decad.Body) bool {
	t.Helper()
	for _, pair := range [][2]*decad.Body{{a, b}, {b, a}} {
		v, err := doc.IntersectionVolume(t.Context(), pair[0], pair[1])
		if err == nil && v.Value.Base() == 0 {
			continue // Decad could not prove the bodies apart; ContactPair decides below
		}
		if err == nil {
			return true
		}
		var be *decad.BooleanError
		if errors.As(err, &be) && be.Code == decad.BooleanEmpty {
			return false
		}
	}
	require.NoError(t, heldcheck.Run(t.Context(), a, b))
	report, err := doc.ContactPair(t.Context(), a, b, r3.Identity(), r3.Identity(), ruleContact)
	require.NoError(t, err)
	switch report.Relation {
	case decad.ContactOverlapping:
		return true
	case decad.ContactTouching, decad.ContactSeparated:
		return false
	case decad.ContactBand:
		// A seat on a face broken by a bridge slot reads as a band at most the held chord wide: a touch.
		require.NotNil(t, report.Gap)
		return report.Gap.Bound.Base() > maxSeatBand
	}
	require.Failf(t, "contact undecided", "relation %v, reason %v", report.Relation, report.Reason)
	return false
}

// gapBetween measures the gap between bodies a and b of doc with ContactPair: its value and bound, zero for a touch.
// It fails when they overlap or the answer is undecided.
func gapBetween(t *testing.T, doc *decad.Document, a, b *decad.Body) (gap, bound float64) {
	t.Helper()
	require.NoError(t, heldcheck.Run(t.Context(), a, b))
	report, err := doc.ContactPair(t.Context(), a, b, r3.Identity(), r3.Identity(), ruleContact)
	require.NoError(t, err)
	switch report.Relation {
	case decad.ContactTouching:
		return 0, 0
	case decad.ContactSeparated:
		require.NotNil(t, report.Gap)
		return report.Gap.Value.Base(), report.Gap.Bound.Base()
	}
	require.Failf(t, "not apart", "relation %v, reason %v", report.Relation, report.Reason)
	return 0, 0
}

// designedContact reports whether parts a and b touch by design in the locked lock: the housing halves at their
// split face, the separators stacked on the carrier's slot floors under the rear cap, each bolt head on its pocket
// floor and each bolt in its nut.
func designedContact(a, b string) bool {
	switch a + "/" + b {
	case "Back housing half/Front housing half", "Carrier/Separator 1", "Separator 1/Separator 2",
		"Separator 2/Rear cap":
		return true
	}
	var n, m int
	if _, err := fmt.Sscanf(a, "Bolt %d", &n); err == nil {
		if b == "Front housing half" {
			return true
		}
		_, err := fmt.Sscanf(b, "Nut %d", &m)
		return err == nil && m == n
	}
	return false
}

// boxGap is the least distance between boxes a and b along any axis, or 0 when they overlap on every axis.
func boxGap(a, b decad.Box) float64 {
	gap := 0.0
	for _, d := range []float64{b.Min.X - a.Max.X, a.Min.X - b.Max.X, b.Min.Y - a.Max.Y, a.Min.Y - b.Max.Y,
		b.Min.Z - a.Max.Z, a.Min.Z - b.Max.Z} {
		gap = math.Max(gap, d)
	}
	return gap
}

// wallAlong cuts body with the plane through p spanned by dir and across, and returns the length of the material
// chord through p along dir in that section, and the section's off-surface bound. p must lie inside the material.
func wallAlong(t *testing.T, body *decad.Body, p, dir, across r3.Vec) (length, bound float64) {
	t.Helper()
	plane, err := r3.NewFrame(p, dir, across)
	require.NoError(t, err)
	require.NoError(t, heldcheck.Run(t.Context(), body))
	sec, err := body.SectionOutline(t.Context(), plane, units.Millimeters(0.02))
	require.NoError(t, err)
	// Each loop edge the line p + s·dir crosses gives one parameter s; p lies between the nearest on each side.
	lo, hi := math.Inf(-1), math.Inf(1)
	u, _ := dir.Normalize()
	n, _ := u.Cross(across).Cross(u).Normalize() // in-plane normal to the line
	for _, loop := range sec.Loops {
		for i := range loop {
			a, b := loop[i], loop[(i+1)%len(loop)]
			da, db := a.Sub(p).Dot(n), b.Sub(p).Dot(n)
			if (da > 0) == (db > 0) || da == db {
				continue
			}
			x := a.Add(b.Sub(a).Scale(da / (da - db)))
			s := x.Sub(p).Dot(u)
			if s < 0 {
				lo = math.Max(lo, s)
			} else {
				hi = math.Min(hi, s)
			}
		}
	}
	require.False(t, math.IsInf(lo, 0) || math.IsInf(hi, 0), "the probe at %v lies outside the section", p)
	return hi - lo, sec.OffSurface.Base()
}
