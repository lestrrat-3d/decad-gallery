package twistsnap_test

import (
	"context"
	"math"
	"sync"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/features/twistsnap"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// presets are the two documented presets. Every geometry test checks both.
func presets() map[string]twistsnap.Params {
	return map[string]twistsnap.Params{"releasable": twistsnap.DefaultParams(), "permanent": twistsnap.PermanentParams()}
}

type built struct {
	doc  *decad.Document
	demo *twistsnap.Demo
}

var (
	buildsMu sync.Mutex
	builds   = map[twistsnap.Params]func() (built, error){}
)

// demo builds the demo for p once per test process and shares it. Tests read the shared bodies and never pass them
// to a Boolean; one that needs a Boolean works on a copy.
func demo(t *testing.T, p twistsnap.Params) (*decad.Document, *twistsnap.Demo) {
	t.Helper()
	buildsMu.Lock()
	once, ok := builds[p]
	if !ok {
		once = sync.OnceValues(func() (built, error) {
			doc := twistsnap.NewDocument()
			// The build must outlive the test that first asks for it, so it does not use t.Context.
			d, err := twistsnap.BuildDemo(context.Background(), doc, p)
			return built{doc, d}, err
		})
		builds[p] = once
	}
	buildsMu.Unlock()
	b, err := once()
	require.NoError(t, err)
	return b.doc, b.demo
}

func requireFullyConstrained(t *testing.T, name string, s *sketch.Sketch) {
	t.Helper()
	report := s.Verify(t.Context())
	require.True(t, report.Status == sketch.FullyConstrained, "%s: status %s", name, report.Status)
	require.Zero(t, report.DOF, name)
	require.Empty(t, report.Redundant, name)
	require.Empty(t, report.Conflicts, name)
	require.NoError(t, report.Check(), name)
}

// maxBound returns the largest held vertex bound of body in mm.
func maxBound(body *decad.Body) float64 {
	worst := 0.0
	for _, v := range body.Vertices() {
		worst = math.Max(worst, v.Position().Bound.Base())
	}
	return worst
}

// surface meshes body at just above its held bound, verified, as a MeshSurface.
func surface(t *testing.T, body *decad.Body) *decad.MeshSurface {
	t.Helper()
	tol := math.Max(maxBound(body)*1.06, 0.002)
	mesh, err := body.Tessellate(t.Context(), units.Millimeters(tol), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err)
	s, err := decad.NewMeshSurface(t.Context(), mesh)
	require.NoError(t, err)
	return s
}

// square returns a centred square prism of side size, from z0 to z1, built on a fresh sketch.
func square(t *testing.T, doc *decad.Document, size, z0, z1 float64) *decad.Body {
	t.Helper()
	frame, err := r3.NewFrame(r3.Vec{Z: z0}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	require.NoError(t, err)
	return prism(t, doc, frame, z1-z0, [][2]float64{{-size / 2, -size / 2}, {size / 2, -size / 2}, {size / 2, size / 2},
		{-size / 2, size / 2}})
}

// prism extrudes a polygon drawn in frame along the frame's normal by length.
func prism(t *testing.T, doc *decad.Document, frame r3.Frame, length float64, outline [][2]float64) *decad.Body {
	t.Helper()
	w := sketch.NewWorld()
	plane, err := w.CreatePlaneFromFrame(frame)
	require.NoError(t, err)
	sk, err := w.CreateSketch(plane)
	require.NoError(t, err)
	pts := make([]*sketch.Point, len(outline))
	for i, p := range outline {
		pts[i] = sk.CreatePoint(p[0], p[1])
	}
	for i := range pts {
		sk.CreateLine(pts[i], pts[(i+1)%len(pts)])
	}
	_, err = sk.Solve(t.Context())
	require.NoError(t, err)
	profiles := sk.Profiles()
	require.Len(t, profiles, 1)
	body, err := decad.Extrude(doc, sk, profiles[0], decad.Distance{D: units.Millimeters(length), Dir: decad.Along}).
		Do(t.Context())
	require.NoError(t, err)
	return body
}

// combine copies body, then cuts or intersects the copy with tool. The shared body is left alone.
func combine(t *testing.T, doc *decad.Document, body, tool *decad.Body, intersect bool) *decad.Body {
	t.Helper()
	cp, err := decad.Copy(body).Do(t.Context())
	require.NoError(t, err)
	container, err := doc.ContainerOf(body)
	require.NoError(t, err)
	require.NoError(t, container.AddBody(cp))
	require.NoError(t, container.AddBody(tool))
	var out *decad.Body
	if intersect {
		out, err = decad.Intersect(cp, tool).Do(t.Context())
	} else {
		out, err = decad.Cut(cp, tool).Do(t.Context())
	}
	require.NoError(t, err)
	return out
}

// croppedMale returns a copy of the male block with everything above N = -0.25 cut away, so the faces where the two
// blocks rest on each other at N = 0 are left out of a gap measurement.
func croppedMale(t *testing.T, doc *decad.Document, d *twistsnap.Demo) *decad.Body {
	t.Helper()
	return combine(t, doc, d.Male, square(t, doc, 80, -0.25, 20), false)
}

// sectionAt cuts body with the plane through origin spanned by u and v and returns the outline's loops.
func sectionAt(t *testing.T, body *decad.Body, origin, u, v r3.Vec) ([][]r3.Vec, float64) {
	t.Helper()
	plane, err := r3.NewFrame(origin, u, v)
	require.NoError(t, err)
	tol := math.Max(maxBound(body)*1.06, 0.002)
	s, err := body.SectionOutline(t.Context(), plane, units.Millimeters(tol))
	require.NoError(t, err)
	require.NotEmpty(t, s.Loops)
	return s.Loops, s.OffSurface.Base()
}

// extent returns the largest of f over every loop point.
func extent(loops [][]r3.Vec, f func(r3.Vec) float64) float64 {
	m := math.Inf(-1)
	for _, loop := range loops {
		for _, p := range loop {
			m = math.Max(m, f(p))
		}
	}
	return m
}

// latchFrame returns the section plane across the locked lug at a = 90, at radius r: its u axis is t(90) = -X and its
// v axis is +Z, so a loop point's (t, N) is (-X, Z).
func latchFrame(r float64) (origin, u, v r3.Vec) {
	return r3.Vec{Y: r}, r3.Vec{X: -1}, r3.Vec{Z: 1}
}

// crossings returns, in the latch plane's (t, N) coordinates, the t of every point where a loop edge crosses the
// line N = n.
func crossings(loops [][]r3.Vec, n float64) []float64 {
	var out []float64
	for _, loop := range loops {
		for i, a := range loop {
			b := loop[(i+1)%len(loop)]
			if (a.Z-n)*(b.Z-n) > 0 || a.Z == b.Z {
				continue
			}
			k := (n - a.Z) / (b.Z - a.Z)
			out = append(out, -(a.X + k*(b.X-a.X)))
		}
	}
	return out
}

// firstAbove returns the smallest of ts above lo.
func firstAbove(ts []float64, lo float64) float64 {
	m := math.Inf(1)
	for _, v := range ts {
		if v > lo {
			m = math.Min(m, v)
		}
	}
	return m
}

// ridge returns the highest N of a loop point whose t lies in [lo, hi] and whose N lies below top.
func ridge(loops [][]r3.Vec, lo, hi, top float64) float64 {
	m := math.Inf(-1)
	for _, loop := range loops {
		for _, p := range loop {
			if -p.X >= lo && -p.X <= hi && p.Z < top {
				m = math.Max(m, p.Z)
			}
		}
	}
	return m
}

// femaleExempt lists the female block's retained sharp corners (instructions.md, "Retained sharp corners"), and the
// rounds and the seam that its mesh can read as sharp.
func femaleExempt(hs []float64) []cornercheck.Exempt {
	z := r3.Vec{Z: 1}
	var out []cornercheck.Exempt
	// Which of these reads over depends on where the mesh's chords fall, so each is optional.
	slotC := r3.Vec{X: twistsnap.SlotReach - twistsnap.SlotRound, Y: twistsnap.SlotHalfWidth - twistsnap.SlotRound}
	rc := twistsnap.GrooveRadius - twistsnap.SlotRound
	w := twistsnap.SlotHalfWidth - twistsnap.SlotRound
	gx := math.Sqrt(rc*rc - w*w)
	for _, s := range []float64{-1, 1} {
		for _, c := range []r3.Vec{{X: slotC.X, Y: slotC.Y}, {X: slotC.X, Y: -slotC.Y}} {
			out = append(out, cornercheck.Exempt{
				Reason: "slot outer round: 0.5 mm, can read just over 50 degrees on the 0.034 mm mesh",
				Near:   cornercheck.Disc(c.Scale(s), z, 1), Optional: true,
			})
		}
		for _, c := range []r3.Vec{{X: gx, Y: -w}, {X: -w, Y: gx}} {
			out = append(out, cornercheck.Exempt{
				Reason: "groove outer round: 0.5 mm, can read just over 50 degrees on the 0.034 mm mesh",
				Near:   cornercheck.Disc(c.Scale(s), z, 0.6), Optional: true,
			})
		}
		// At height z the seam sits where the ledge cone, r = LedgeCone - z, crosses the wall.
		for _, h := range hs {
			r := twistsnap.LedgeCone - h
			if r <= twistsnap.BoreRadius || r >= twistsnap.SlotReach {
				continue
			}
			e := math.Sqrt(r*r - twistsnap.SlotHalfWidth*twistsnap.SlotHalfWidth)
			out = append(out, cornercheck.Exempt{
				Reason: "seam where the slot's side wall and the groove's entry-side wall, both at t = -5.25, meet " +
					"under the ledge cone: their meshes sit up to 0.003 mm apart",
				Near: cornercheck.Disc(r3.Vec{X: s * e, Y: -s * twistsnap.SlotHalfWidth}, z, 0.6), Optional: true,
			})
		}
	}
	// The groove's end wall meets the ledge cone along a sharp edge that mates with the lug's sharp leading top edge.
	// At height z it sits where the ledge cone, r = LedgeCone - z, crosses the end wall.
	for _, s := range []float64{-1, 1} {
		for _, h := range hs {
			r := twistsnap.LedgeCone - h
			if r <= twistsnap.BoreRadius || r >= twistsnap.GrooveRadius-twistsnap.SlotRound {
				continue
			}
			e := math.Sqrt(r*r - twistsnap.SlotHalfWidth*twistsnap.SlotHalfWidth)
			out = append(out, cornercheck.Exempt{
				Reason: "end wall and ledge cone, a mating pair with the lug's leading top edge",
				Near:   cornercheck.Disc(r3.Vec{X: -s * twistsnap.SlotHalfWidth, Y: s * e}, z, 0.6),
			})
		}
	}
	// The bump's two radial ends, at r = 13 and r = 16.5, are engagement edges of the click.
	for _, s := range []float64{-1, 1} {
		for _, r := range []float64{twistsnap.BumpInner, twistsnap.BumpOuter} {
			out = append(out, cornercheck.Exempt{
				Reason: "bump end, an engagement edge of the click",
				Near:   cornercheck.Disc(r3.Vec{X: -s * twistsnap.BumpOffset, Y: s * r}, z, 0.8),
			})
		}
	}
	return out
}

// maleExempt lists the male block's retained sharp corners (instructions.md, "Retained sharp corners").
func maleExempt() []cornercheck.Exempt {
	z := r3.Vec{Z: 1}
	var out []cornercheck.Exempt
	for _, s := range []float64{-1, 1} {
		out = append(out, cornercheck.Exempt{
			Reason: "hollow's inner end, an engagement edge of the click",
			Near:   cornercheck.Disc(r3.Vec{X: -s * twistsnap.BumpOffset, Y: s * twistsnap.HollowInner}, z, 0.8),
		})
	}
	// Each lug root is a 0.5 mm round plus a 37.58 degree crease where its circle crosses the plug, which read as
	// one 65 degree turn. The owner chose the 0.5 mm root over the 5 mm the stressed-root rule asks for.
	for _, x := range []float64{-1, 1} {
		for _, y := range []float64{-1, 1} {
			out = append(out, cornercheck.Exempt{
				Reason: "lug root: 0.5 mm round by the owner's choice, below the stressed-root radius",
				Near:   cornercheck.Disc(r3.Vec{X: x * 5.06, Y: y * 10.88}, z, 0.8),
			})
		}
	}
	return out
}

// rootBox is the region around the two root rounds of the lug locked at a = 90 (y > 0) or a = 270 (y < 0): the
// lug's sides and the plug wall next to them, out to 11.6 from the axis, from below the plug tip up to z = -7.5. It
// stops below the lug's cone, whose 0.212 mm gap to the ledge would otherwise be the nearest pair.
func rootBox(t *testing.T, doc *decad.Document, y float64) *decad.Body {
	t.Helper()
	frame, err := r3.NewFrame(r3.Vec{Z: -15}, r3.Vec{X: 1}, r3.Vec{Y: 1})
	require.NoError(t, err)
	lo, hi := 10*y, 11.6*y
	if y < 0 {
		lo, hi = hi, lo
	}
	return prism(t, doc, frame, 7.5, [][2]float64{{-6, lo}, {6, lo}, {6, hi}, {-6, hi}})
}

// The socket's and the plug's outlines change inside one run of layers: the groove and the lugs end under 45 degree
// cones, and the bump and the hollow have sloped flanks. The middle of the run (z = -7.45 on the female, z = -7.3 on
// the male) misses all of them, so the corner tests also cut these heights, given as offsets along each block's print
// axis: through the bump and through the groove under the ledge cone on the female (z = -14.5 and z = -10), and
// through the hollow and the lugs under their cone on the male (z = -14 and z = -10).
var (
	femaleClickHeights = []float64{-14.5, -10}
	maleClickHeights   = []float64{14, 10}
)

// heights returns cornercheck.MidHeights of body along axis followed by extra.
func heights(t *testing.T, body *decad.Body, axis r3.Vec, extra []float64) []float64 {
	t.Helper()
	mid, err := cornercheck.MidHeights(body, axis)
	require.NoError(t, err)
	return append(mid, extra...)
}
