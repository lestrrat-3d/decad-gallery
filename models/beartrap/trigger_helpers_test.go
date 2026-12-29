package beartrap

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// overhangs counts the body's mesh triangles that face down more than 45° from vertical, printed with up pointing
// away from the bed, and do not lie on the bed. A part with none prints without support or bridges.
func overhangs(t *testing.T, body *decad.Body, up r3.Vec) int {
	t.Helper()
	require.NoError(t, heldcheck.Run(t.Context(), body))
	mesh, err := body.Tessellate(t.Context(), units.Millimeters(.05), decad.WithVerification(decad.VerifyBoundary))
	require.NoError(t, err)
	vertices := mesh.Vertices()
	bed := math.Inf(1)
	for _, v := range vertices {
		bed = math.Min(bed, v.Dot(up))
	}
	onBed := mesh.Bound().Base() + 1e-6
	n := 0
	for _, tr := range mesh.Triangles() {
		a, b, c := vertices[tr[0]], vertices[tr[1]], vertices[tr[2]]
		normal, ok := b.Sub(a).Cross(c.Sub(a)).Normalize()
		if !ok || -normal.Dot(up) <= math.Sin(math.Pi/4)+1e-6 {
			continue
		}
		if math.Max(a.Dot(up), math.Max(b.Dot(up), c.Dot(up)))-bed >= onBed {
			n++
		}
	}
	return n
}

// releaseTilt is the least pan tilt, to within 0.01°, at which the set dog no longer reaches the rim. The set dog
// and the level pan touch, so the search starts there.
func releaseTilt(t *testing.T, doc *decad.Document, pan, dog *decad.Body) float64 {
	t.Helper()
	free := func(tilt float64) bool {
		require.NoError(t, heldcheck.Run(t.Context(), pan, dog))
		// The dog's round axle is read at the request's HeldChord, so the tilt needs roundRequest's fine chord.
		r, err := doc.ContactPair(t.Context(), pan, dog, PanPose(tilt), DogPose(0), roundRequest())
		require.NoError(t, err, "pan at %g°", tilt)
		return r.Relation == decad.ContactSeparated
	}
	lo, hi := 0.0, PanStopTilt()
	require.True(t, free(hi), "the dog still reaches the rim with the pan on its stop")
	for hi-lo > .01 {
		m := (lo + hi) / 2
		if free(m) {
			hi = m
		} else {
			lo = m
		}
	}
	return hi
}

// panWeight is the pan's weight in N, printed solid, and its centroid's Y as it lies level.
func panWeight(t *testing.T, pan *decad.Body) (float64, float64) {
	t.Helper()
	v, err := pan.Volume()
	require.NoError(t, err)
	c, err := pan.Centroid()
	require.NoError(t, err)
	return v.Value.Base() * plaDensity * gravity, c.Value.Y
}

// requireTouchOrNear requires a and b, posed, touching or apart by under limit.
func requireTouchOrNear(t *testing.T, doc *decad.Document, a, b *decad.Body, poseA, poseB r3.Transform, limit float64,
	name string) {
	t.Helper()
	require.NoError(t, heldcheck.Run(t.Context(), a, b))
	r, err := doc.ContactPair(t.Context(), a, b, poseA, poseB, contactRequest())
	require.NoError(t, err, name)
	if r.Relation == decad.ContactTouching || r.Relation == decad.ContactBand {
		return
	}
	require.Equal(t, decad.ContactSeparated, r.Relation, "%s: reason %v", name, r.Reason)
	require.NotNil(t, r.Gap, name)
	require.Less(t, r.Gap.Value.Base(), limit, "%s: gap %g", name, r.Gap.Value.Base())
}

// requireOverlap requires a and b, posed, to share material. It reads them with roundRequest: the overlaps it proves
// are about 0.05 mm deep, and a round face read at contactRequest's chord leaves a band as wide as that.
func requireOverlap(t *testing.T, doc *decad.Document, a, b *decad.Body, poseA, poseB r3.Transform, name string) {
	t.Helper()
	require.NoError(t, heldcheck.Run(t.Context(), a, b))
	r, err := doc.ContactPair(t.Context(), a, b, poseA, poseB, roundRequest())
	require.NoError(t, err, name)
	require.Equal(t, decad.ContactOverlapping, r.Relation, name)
}

// shift is the translation by d.
func shift(d r3.Vec) r3.Transform { return mustPair(r3.Translation(d)) }

// rimCorners exempts the four inside corners where the carrier's cheeks run into the rim's inside round. Decad
// fillets only straight prisms, sweeps, revolves and lofts, and these edges lie on the rim round after the cheeks'
// union, so they stay sharp; the README lists them.
func rimCorners() []cornercheck.Exempt {
	var out []cornercheck.Exempt
	for _, x := range []float64{-cheekX1, -cheekX0, cheekX0, cheekX1} {
		out = append(out, cornercheck.Exempt{Reason: "cheek in the rim round",
			Near: cornercheck.Disc(r3.Vec{X: x, Y: 30.6}, r3.Vec{Z: 1}, 1)})
	}
	return out
}

// requireHeld requires a and b, posed, touching with no shared material, read with roundRequest: Touching, or a Band
// no wider than band either side of zero.
func requireHeld(t *testing.T, doc *decad.Document, a, b *decad.Body, poseA, poseB r3.Transform, band float64,
	name string) {
	t.Helper()
	require.NoError(t, heldcheck.Run(t.Context(), a, b))
	r, err := doc.ContactPair(t.Context(), a, b, poseA, poseB, roundRequest())
	require.NoError(t, err, name)
	if r.Relation == decad.ContactTouching {
		return
	}
	require.Equal(t, decad.ContactBand, r.Relation, "%s: reason %v", name, r.Reason)
	require.NotNil(t, r.Gap, name)
	require.LessOrEqual(t, math.Abs(r.Gap.Value.Base())+r.Gap.Bound.Base(), band, "%s: gap %g ± %g", name,
		r.Gap.Value.Base(), r.Gap.Bound.Base())
}

// triggerStandIn is a stand-in for the base round the carrier's ears, for quick clearance checks against the
// faceted base: the tab and both ears with square edges, and a 2 mm block at each ear's -Y root where the base has
// its R2 round. It leaves out the base's R2 rounds at the tab's corners, X 16 to 18 either side, which lie farther
// from the jaw than the checks' 5 mm margin.
func triggerStandIn(t *testing.T, doc *decad.Document) *decad.Body {
	ctx := t.Context()
	py, pz := TriggerPivot[0], TriggerPivot[1]
	out := box(ctx, doc, r3.Vec{X: -tabX, Y: plateY/2 - 1}, r3.Vec{X: tabX, Y: tabY, Z: plateT}, "tab")
	for _, x := range earXs {
		ear := extrudeSketch(ctx, doc, roundTopSketch(x, py, pz, hubR, plateT-1), 0, earX1-earX0, "ear")
		root := box(ctx, doc, r3.Vec{X: x - .05, Y: py - hubR - rootR, Z: plateT - 1.5}, r3.Vec{X: x + earX1 - earX0 + .05, Y: py - hubR + 1, Z: plateT + rootR}, "root")
		out = mustPair(decad.Union(out, mustPair(decad.Union(ear, root).Do(ctx))).Do(ctx))
	}
	return out
}

// dogTopFace is the set dog's sloping top face, which the rim's corner rests on: a point on it (the end's top
// corner), its direction toward the bend, and its normal, which points down into the dog.
func dogTopFace(t *testing.T) (point, along, normal r3.Vec) {
	t.Helper()
	set := DogPose(0)
	end, bend := dogOutline[len(dogOutline)-1], dogOutline[len(dogOutline)-2]
	a, b := set.Apply(r3.Vec{Y: end[0], Z: end[1]}), set.Apply(r3.Vec{Y: bend[0], Z: bend[1]})
	along, ok := b.Sub(a).Normalize()
	require.True(t, ok)
	return a, along, r3.Vec{Y: along.Z, Z: -along.Y}
}
