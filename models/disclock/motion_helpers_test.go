package disclock_test

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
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
// bound, which is coarse. A volume of 0 with a bound says only that Decad could not prove them apart, and ContactPair
// decides that pair.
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
	volume, err := l.doc.IntersectionVolume(l.t.Context(), a, b)
	var empty *decad.BooleanError
	switch {
	case errors.As(err, &empty) && empty.Code == decad.BooleanEmpty:
		return false, nil
	case err == nil && volume.Value.Base() != 0:
		return true, nil
	case err == nil:
		err = fmt.Errorf("shared volume 0 with bound %v", volume.Bound)
	}
	// The intersection refuses pairs it cannot evaluate exactly, such as bodies built from many cuts. ContactPair
	// reads their meshes with the mesh error charged, and decides only when the gap or depth exceeds that error.
	require.NoError(l.t, heldcheck.Run(l.t.Context(), a, b))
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

// motion returns how far part p has turned about the lock's axis in pose, in degrees, and how far it has shifted:
// the bar toward the axis, the shackle up.
func (l *lock) motion(p disclock.Part, pose disclock.Pose) (angle, shift float64) {
	k := l.kit
	switch p.Body {
	case k.Key.Body:
		return pose.Key, 0
	case k.Carrier.Body, k.RearCap.Body, k.Separators[0].Body, k.Separators[1].Body:
		return pose.Carrier, 0
	case k.Sidebar.Body:
		return pose.Carrier, pose.BarIn
	case k.Shackle.Body:
		return 0, pose.Lift
	}
	for i := range k.Discs {
		if p.Body == k.Discs[i].Body {
			return pose.Discs[i], 0
		}
	}
	return 0, 0
}

// sweepSample is the lower bound on each pair's gap, and the farthest each part reaches from the axis, at one pose
// of a sweep.
type sweepSample struct {
	s      float64
	pose   disclock.Pose
	gaps   map[[2]int]float64
	radius map[int]float64
}

// sample moves the lock to pose and measures the given pairs: the distance between their boxes when the boxes are
// apart, or the gap Decad measures less its bound.
func (l *lock) sample(label string, s float64, pose disclock.Pose, pairs [][2]int) sweepSample {
	l.t.Helper()
	l.at(fmt.Sprintf("%s %.4g", label, s), pose)
	out := sweepSample{s: s, pose: pose, gaps: map[[2]int]float64{}, radius: map[int]float64{}}
	parts := l.kit.Parts
	for _, p := range pairs {
		a, b := l.moved[parts[p[0]].Body], l.moved[parts[p[1]].Body]
		for _, i := range p {
			bb, err := l.moved[parts[i].Body].Bounds()
			require.NoError(l.t, err)
			out.radius[i] = math.Max(math.Hypot(math.Max(-bb.Min.X, bb.Max.X), math.Max(-bb.Min.Y, bb.Max.Y)), out.radius[i])
		}
		ba, err := a.Bounds()
		require.NoError(l.t, err)
		bb, err := b.Bounds()
		require.NoError(l.t, err)
		var d r3.Vec
		for axis, set := range []func(float64){func(v float64) { d.X = v }, func(v float64) { d.Y = v }, func(v float64) { d.Z = v }} {
			set(math.Max(0, math.Max(component(ba.Min, axis)-component(bb.Max, axis), component(bb.Min, axis)-component(ba.Max, axis))))
		}
		if gap := d.Len(); gap > 0 {
			out.gaps[p] = gap
			continue
		}
		require.NoError(l.t, heldcheck.Run(l.t.Context(), a, b))
		report, err := l.doc.ContactPair(l.t.Context(), a, b, r3.Identity(), r3.Identity(), heldContact)
		require.NoError(l.t, err, "%s %.4g: %s / %s", label, s, parts[p[0]].Name, parts[p[1]].Name)
		require.Equal(l.t, decad.ContactSeparated, report.Relation, "%s %.4g: %s / %s must be apart, reason %v", label, s,
			parts[p[0]].Name, parts[p[1]].Name, report.Reason)
		out.gaps[p] = report.Gap.Value.Base() - report.Gap.Bound.Base()
	}
	return out
}

// requireSweepClear checks that no two parts meet anywhere on the path from pose(s0) to pose(s1), where every part
// turns about the lock's axis and shifts in a straight line, each by an amount that does not reverse along the path.
// Between two poses a point of one part then moves against another by at most the change in their turns times the
// farthest either reaches from the axis, plus both shifts. Two poses whose gap bounds add up to more than that leave
// the pair apart everywhere between them; where they do not, the step is halved, at most depth times. skip names
// pairs another check covers.
func (l *lock) requireSweepClear(label string, pose func(float64) disclock.Pose, s0, s1 float64, steps, depth int,
	skip func(a, b string) bool) {
	l.t.Helper()
	parts := l.kit.Parts
	first, last := pose(s0), pose(s1)
	var pairs [][2]int
	for i := range parts {
		for j := i + 1; j < len(parts); j++ {
			if seated(parts[i].Name, parts[j].Name) || skip(parts[i].Name, parts[j].Name) {
				continue
			}
			ai0, si0 := l.motion(parts[i], first)
			aj0, sj0 := l.motion(parts[j], first)
			ai1, si1 := l.motion(parts[i], last)
			aj1, sj1 := l.motion(parts[j], last)
			if ai1-aj1 != ai0-aj0 || si1 != si0 || sj1 != sj0 {
				pairs = append(pairs, [2]int{i, j})
			}
		}
	}
	samples := make([]sweepSample, steps+1)
	for i := range samples {
		s := s0 + (s1-s0)*float64(i)/float64(steps)
		samples[i] = l.sample(label, s, pose(s), pairs)
	}
	for i := 1; i < len(samples); i++ {
		l.requireStepClear(label, pose, samples[i-1], samples[i], pairs, depth)
	}
}

func (l *lock) requireStepClear(label string, pose func(float64) disclock.Pose, a, b sweepSample, pairs [][2]int,
	depth int) {
	l.t.Helper()
	parts := l.kit.Parts
	var tight [][2]int
	for _, p := range pairs {
		ai, si := l.motion(parts[p[0]], a.pose)
		aj, sj := l.motion(parts[p[1]], a.pose)
		bi, ti := l.motion(parts[p[0]], b.pose)
		bj, tj := l.motion(parts[p[1]], b.pose)
		r := math.Max(math.Max(a.radius[p[0]], a.radius[p[1]]), math.Max(b.radius[p[0]], b.radius[p[1]]))
		travel := math.Abs((bi-bj)-(ai-aj))*math.Pi/180*r + math.Abs(ti-si) + math.Abs(tj-sj)
		if a.gaps[p]+b.gaps[p] <= travel {
			require.Positive(l.t, depth, "%s %.4g to %.4g: %s / %s gaps %.3f and %.3f cannot cover %.3f of travel", label,
				a.s, b.s, parts[p[0]].Name, parts[p[1]].Name, a.gaps[p], b.gaps[p], travel)
			tight = append(tight, p)
		}
	}
	if len(tight) == 0 {
		return
	}
	s := (a.s + b.s) / 2
	mid := l.sample(label, s, pose(s), tight)
	l.requireStepClear(label, pose, a, mid, tight, depth-1)
	l.requireStepClear(label, pose, mid, b, tight, depth-1)
}

// requireSectionClear checks moving against fixed, both cut by the plane at height z, on the path from s0 to s1 in
// n steps. place returns where moving sits at s, and its turn about the axis in degrees and its shift; both must
// not reverse along the path. Both parts must be prisms along the axis wherever they come near each other, so the
// section shows their nearest approach.
func requireSectionClear(t *testing.T, moving, fixed *decad.Body, z float64,
	place func(s float64) (r3.Transform, float64, float64), s0, s1 float64, n int) {
	t.Helper()
	plane, err := r3.NewFrame(r3.Vec{Z: z}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	require.NoError(t, err)
	require.NoError(t, heldcheck.Run(t.Context(), moving))
	ms, err := moving.SectionOutline(t.Context(), plane, units.Millimeters(0.02))
	require.NoError(t, err)
	require.NoError(t, heldcheck.Run(t.Context(), fixed))
	fs, err := fixed.SectionOutline(t.Context(), plane, units.Millimeters(0.02))
	require.NoError(t, err)
	bound := ms.OffSurface.Base() + fs.OffSurface.Base()
	var mv []r3.Vec
	var radius float64
	for _, loop := range ms.Loops {
		mv = append(mv, loop...)
	}
	for _, v := range mv {
		radius = math.Max(radius, math.Hypot(v.X, v.Y))
	}
	type segment struct{ a, b r3.Vec }
	segments := func(loops [][]r3.Vec) []segment {
		var out []segment
		for _, loop := range loops {
			for i := range loop {
				out = append(out, segment{loop[i], loop[(i+1)%len(loop)]})
			}
		}
		return out
	}
	mseg, fseg := segments(ms.Loops), segments(fs.Loops)
	toSegment := func(p r3.Vec, s segment) float64 {
		d := s.b.Sub(s.a)
		u := 0.0
		if l2 := d.Dot(d); l2 > 0 {
			u = math.Max(0, math.Min(1, p.Sub(s.a).Dot(d)/l2))
		}
		return p.Sub(s.a.Add(d.Scale(u))).Len()
	}
	// Only the fixed outline near the moving part's swept region matters.
	var near []segment
	for _, s := range fseg {
		if toSegment(r3.Vec{Z: z}, s) < radius+1 {
			near = append(near, s)
		}
	}
	gapAt := func(s float64) (float64, float64, float64) {
		tr, angle, shift := place(s)
		moved := make([]r3.Vec, len(mv))
		for i, v := range mv {
			moved[i] = tr.Apply(v)
		}
		movedSeg := make([]segment, len(mseg))
		for i, sg := range mseg {
			movedSeg[i] = segment{tr.Apply(sg.a), tr.Apply(sg.b)}
		}
		gap := math.Inf(1)
		for _, p := range moved {
			for _, sg := range near {
				gap = math.Min(gap, toSegment(p, sg))
			}
		}
		for _, sg := range near {
			for _, p := range []r3.Vec{sg.a, sg.b} {
				for _, msg := range movedSeg {
					gap = math.Min(gap, toSegment(p, msg))
				}
			}
		}
		return gap - bound, angle, shift
	}
	require.NotEmpty(t, near, "the fixed section has no outline near the moving part")
	least := math.Inf(1)
	prev, pa, ps := gapAt(s0)
	for i := 1; i <= n; i++ {
		s := s0 + (s1-s0)*float64(i)/float64(n)
		gap, angle, shift := gapAt(s)
		travel := math.Abs(angle-pa)*math.Pi/180*(radius+math.Abs(shift)) + math.Abs(shift-ps)
		require.Greater(t, prev+gap, travel, "section at %.2f: gaps %.4f at %.4g and %.4f at %.4g", z, prev, s-(s1-s0)/float64(n),
			gap, s)
		least = math.Min(least, gap)
		prev, pa, ps = gap, angle, shift
	}
	t.Logf("section at %.2f: least gap %.4f, bound %.4f, over %d steps", z, least, bound, n)
}
