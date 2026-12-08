package disclock_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/disclock"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// heldContact reads mesh-held bodies at the document's 0.01 mm chain tolerance.
var heldContact = decad.ContactRequest{PointResolution: units.Millimeters(0.05), NormalResolution: units.Radians(0.01),
	HeldChord: units.Millimeters(0.01)}

// lock is a built kit and its document, with the parts moved to one pose.
type lock struct {
	t     *testing.T
	doc   *decad.Document
	kit   *disclock.Kit
	moved map[*decad.Body]*decad.Body
	poses map[*decad.Body]r3.Transform
	pose  disclock.Pose
	label string
}

func buildLock(t *testing.T, p disclock.Params) *lock {
	t.Helper()
	doc := disclock.NewDocument()
	kit, err := disclock.Build(t.Context(), doc, p)
	require.NoError(t, err)
	return &lock{t: t, doc: doc, kit: kit}
}

// at moves every part to pose p. Parts that do not move keep their built bodies.
func (l *lock) at(label string, p disclock.Pose) *lock {
	l.t.Helper()
	l.label, l.pose = label, p
	l.moved = map[*decad.Body]*decad.Body{}
	l.poses = map[*decad.Body]r3.Transform{}
	for _, part := range l.kit.Parts {
		pose, err := l.kit.Transform(part, p)
		require.NoError(l.t, err)
		l.poses[part.Body] = pose
		l.moved[part.Body] = l.place(part.Body, pose)
	}
	return l
}

// place returns body moved by pose, or body itself when pose leaves it in place.
func (l *lock) place(body *decad.Body, pose r3.Transform) *decad.Body {
	l.t.Helper()
	if same(pose, r3.Identity()) {
		return body
	}
	ctx := l.t.Context()
	copied, err := decad.Copy(body).Do(ctx)
	require.NoError(l.t, err)
	moved, err := decad.Transform(copied, pose).Do(ctx)
	require.NoError(l.t, err)
	return moved
}

// overlaps reports whether bodies a and b share volume. Decad refuses a pair whose surfaces come within its chord
// tolerance, so a non-empty intersection is a real overlap even when its volume is below the measurement's error
// bound, which is coarse.
func (l *lock) overlaps(a, b *decad.Body) (bool, error) {
	ba, err := a.Bounds()
	if err != nil {
		return false, err
	}
	bb, err := b.Bounds()
	if err != nil {
		return false, err
	}
	for axis := range 3 {
		if component(ba.Max, axis) < component(bb.Min, axis) || component(bb.Max, axis) < component(ba.Min, axis) {
			return false, nil
		}
	}
	_, err = l.doc.IntersectionVolume(l.t.Context(), a, b)
	var empty *decad.BooleanError
	switch {
	case errors.As(err, &empty) && empty.Code == decad.BooleanEmpty:
		return false, nil
	case err == nil:
		return true, nil
	}
	// The intersection refuses pairs it cannot evaluate exactly, such as bodies built from many cuts. ContactPair
	// reads their meshes with the mesh error charged, and decides only when the gap or depth exceeds that error.
	report, cerr := l.doc.ContactPair(l.t.Context(), a, b, r3.Identity(), r3.Identity(), heldContact)
	if cerr != nil {
		return false, errors.Join(err, cerr)
	}
	switch report.Relation {
	case decad.ContactOverlapping:
		return true, nil
	case decad.ContactSeparated, decad.ContactTouching:
		return false, nil
	}
	return false, fmt.Errorf("%w; contact relation %v, reason %v", err, report.Relation, report.Reason)
}

// seated reports whether parts a and b touch by design: the housing halves at their split face, the separators
// stacked on the carrier's slot floors under the rear cap, a bolt head on its pocket floor, and a bolt through its
// nut. The fit tests check those seats.
func seated(a, b string) bool {
	var n int
	switch a + "/" + b {
	case "Back housing half/Front housing half", "Carrier/Separator 1", "Separator 1/Separator 2",
		"Separator 2/Rear cap":
		return true
	}
	switch {
	case b == "Front housing half" && strings.HasPrefix(a, "Bolt"), a == "Front housing half" && strings.HasPrefix(b, "Bolt"):
		return true
	}
	if _, err := fmt.Sscanf(a, "Bolt %d", &n); err == nil {
		return b == fmt.Sprintf("Nut %d", n)
	}
	return false
}

// same reports whether transforms a and b place every point alike.
func same(a, b r3.Transform) bool {
	for _, p := range []r3.Vec{{}, {X: 10}, {Y: 10}, {Z: 10}} {
		if a.Apply(p).Sub(b.Apply(p)).Len() > 1e-9 {
			return false
		}
	}
	return true
}

func component(v r3.Vec, axis int) float64 {
	switch axis {
	case 0:
		return v.X
	case 1:
		return v.Y
	}
	return v.Z
}

// part returns the moved body of the named part.
func (l *lock) part(name string) *decad.Body {
	l.t.Helper()
	for _, part := range l.kit.Parts {
		if part.Name == name {
			return l.moved[part.Body]
		}
	}
	l.t.Fatalf("no part %q", name)
	return nil
}

// requireClear checks that no two parts overlap in the current pose. Pairs that keep their relative place from
// the built pose are skipped unless all is set.
func (l *lock) requireClear(all bool) {
	l.t.Helper()
	var failures []string
	parts := l.kit.Parts
	for i := range parts {
		for j := i + 1; j < len(parts); j++ {
			a, b := parts[i], parts[j]
			if seated(a.Name, b.Name) || !all && same(l.poses[a.Body], l.poses[b.Body]) {
				continue
			}
			hit, err := l.overlaps(l.moved[a.Body], l.moved[b.Body])
			switch {
			case err != nil:
				failures = append(failures, fmt.Sprintf("%s / %s: %v", a.Name, b.Name, err))
			case hit:
				failures = append(failures, fmt.Sprintf("%s / %s overlap", a.Name, b.Name))
			}
		}
	}
	require.Empty(l.t, failures, "%s: key %.1f°, carrier %.2f°, discs %.1f°, bar in %.2f mm, lift %.1f mm", l.label,
		l.pose.Key, l.pose.Carrier, l.pose.Discs, l.pose.BarIn, l.pose.Lift)
}

// requireOverlap checks that the named parts overlap in the current pose.
func (l *lock) requireOverlap(a, b string) {
	l.t.Helper()
	hit, err := l.overlaps(l.part(a), l.part(b))
	require.NoError(l.t, err, "%s: %s / %s", l.label, a, b)
	require.True(l.t, hit, "%s: %s and %s should overlap", l.label, a, b)
}
