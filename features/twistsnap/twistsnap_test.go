package twistsnap_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/features/twistsnap"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestParams(t *testing.T) {
	d := twistsnap.DefaultParams()
	require.Equal(t, twistsnap.Params{EndFlank: 45, BumpHeight: 0.7}, d)
	require.NoError(t, d.Validate())
	require.InDelta(t, 0.1, d.Squeeze(), 1e-12)
	p := twistsnap.PermanentParams()
	require.Equal(t, twistsnap.Params{EndFlank: 90, BumpHeight: 0.8}, p)
	require.NoError(t, p.Validate())
	require.InDelta(t, 0.2, p.Squeeze(), 1e-12)
	for name, bad := range map[string]twistsnap.Params{
		"flank too shallow":   {EndFlank: 44.9, BumpHeight: 0.7},
		"flank past vertical": {EndFlank: 90.1, BumpHeight: 0.7},
		"bump too low":        {EndFlank: 45, BumpHeight: 0.64},
		"bump too tall":       {EndFlank: 45, BumpHeight: 0.91},
		"flank not finite":    {EndFlank: math.NaN(), BumpHeight: 0.7},
		"bump not finite":     {EndFlank: 45, BumpHeight: math.Inf(1)},
	} {
		require.Error(t, bad.Validate(), name)
	}
	for _, ok := range []twistsnap.Params{{EndFlank: 45, BumpHeight: 0.65}, {EndFlank: 90, BumpHeight: 0.9},
		{EndFlank: 60, BumpHeight: 0.75}} {
		require.NoError(t, ok.Validate())
		require.Greater(t, ok.Squeeze(), 0.0)
	}
}

// TestApplyRefusesMisfitHosts checks that Apply names the failed host check before it builds anything.
func TestApplyRefusesMisfitHosts(t *testing.T) {
	doc := twistsnap.NewDocument()
	f := twistsnap.DemoFrame()
	female := square(t, doc, 56, -22, 0)
	male := square(t, doc, 56, 0, 8)
	small := square(t, doc, 30, -22, 0)
	shallow := square(t, doc, 56, -10, 0)
	thin := square(t, doc, 56, 0, 1)
	for name, c := range map[string][2]*decad.Body{
		"female too narrow": {small, male}, "female too shallow": {shallow, male}, "male too thin": {female, thin},
		"hosts swapped": {male, female},
	} {
		_, err := twistsnap.Apply(t.Context(), doc, twistsnap.DefaultParams(), f, c[0], c[1])
		require.Error(t, err, name)
	}
	_, err := twistsnap.Apply(t.Context(), doc, twistsnap.Params{EndFlank: 30, BumpHeight: 0.7}, f, female, male)
	require.Error(t, err)
	_, err = twistsnap.Apply(t.Context(), doc, twistsnap.DefaultParams(), r3.Frame{}, female, male)
	require.Error(t, err)
}

func TestApplyRefusesTiltedFrame(t *testing.T) {
	doc := twistsnap.NewDocument()
	s, c := math.Sin(math.Pi/4), math.Cos(math.Pi/4)
	f, err := r3.NewFrame(r3.Vec{}, r3.Vec{X: c, Z: -s}, r3.Vec{Y: 1})
	require.NoError(t, err)
	female := square(t, doc, 56, -22, 0)
	male := square(t, doc, 56, 0, 8)
	_, err = twistsnap.Apply(t.Context(), doc, twistsnap.DefaultParams(), f, female, male)
	require.ErrorContains(t, err, "world axes")
}

func TestSketchesFullyConstrained(t *testing.T) {
	for name, p := range presets() {
		t.Run(name, func(t *testing.T) {
			_, d := demo(t, p)
			// Two demo blocks, the bore, two slots, two groove plans and chambers, two bumps, the plug, two lug plans and
			// cones, and two hollows.
			require.Len(t, d.Sketches, 18)
			for i, s := range d.Sketches {
				requireFullyConstrained(t, name, s)
				require.NotNil(t, s, i)
			}
		})
	}
}

// TestRepresentativeCasesBuild builds the other documented cases: the lowest bump, the tallest permanent bump and a
// flank between the presets, and checks their sketches and the solidity of both blocks.
func TestRepresentativeCasesBuild(t *testing.T) {
	for name, p := range map[string]twistsnap.Params{
		"lowest bump":       {EndFlank: 45, BumpHeight: 0.65},
		"steepest, tallest": {EndFlank: 90, BumpHeight: 0.9},
		"between":           {EndFlank: 60, BumpHeight: 0.75},
	} {
		t.Run(name, func(t *testing.T) {
			d, err := twistsnap.BuildDemo(t.Context(), twistsnap.NewDocument(), p)
			require.NoError(t, err)
			require.True(t, d.Female.IsSolid())
			require.True(t, d.Male.IsSolid())
			for _, s := range d.Sketches {
				requireFullyConstrained(t, name, s)
			}
		})
	}
}

func TestBoundsAndContainers(t *testing.T) {
	for name, p := range presets() {
		t.Run(name, func(t *testing.T) {
			doc, d := demo(t, p)
			require.True(t, d.Female.IsSolid())
			require.True(t, d.Male.IsSolid())
			half := twistsnap.DemoSize / 2
			for _, c := range []struct {
				what   string
				body   *decad.Body
				lo, hi r3.Vec
			}{
				{"female", d.Female, r3.Vec{X: -half, Y: -half, Z: -twistsnap.DemoFemaleDepth}, r3.Vec{X: half, Y: half}},
				{"male", d.Male, r3.Vec{X: -half, Y: -half, Z: twistsnap.PlugEnd},
					r3.Vec{X: half, Y: half, Z: twistsnap.DemoFlangeThickness}},
			} {
				b, err := c.body.Bounds()
				require.NoError(t, err)
				tol := b.Bound.Base() + 1e-6
				require.InDelta(t, c.lo.X, b.Min.X, tol, c.what)
				require.InDelta(t, c.lo.Y, b.Min.Y, tol, c.what)
				require.InDelta(t, c.lo.Z, b.Min.Z, tol, c.what)
				require.InDelta(t, c.hi.X, b.Max.X, tol, c.what)
				require.InDelta(t, c.hi.Y, b.Max.Y, tol, c.what)
				require.InDelta(t, c.hi.Z, b.Max.Z, tol, c.what)
			}
			sockets, err := doc.ContainerOf(d.Female)
			require.NoError(t, err)
			require.Equal(t, twistsnap.SocketBlocksContainerName, sockets.Name())
			plugs, err := doc.ContainerOf(d.Male)
			require.NoError(t, err)
			require.Equal(t, twistsnap.PlugBlocksContainerName, plugs.Name())
			require.NoError(t, doc.VerifyContainers().Err())
		})
	}
}

// TestClearanceLocked proves every gap between the parts at the locked pose. The male block is cut off above
// N = -0.25 so the faces resting on each other at N = 0 are left out. The smallest nominal gap is 0.212 mm, square
// to the lug and ledge cones; the meshes' held bounds leave about 0.12 mm of it provable, so the proof asks for 0.1.
func TestClearanceLocked(t *testing.T) {
	for name, p := range presets() {
		t.Run(name, func(t *testing.T) {
			doc, d := demo(t, p)
			female := surface(t, d.Female)
			male := surface(t, croppedMale(t, doc, d))
			ok, err := female.ProveFartherThan(t.Context(), male, units.Millimeters(0.1))
			require.NoError(t, err)
			if !ok {
				dist, err := female.Distance(t.Context(), male)
				require.NoError(t, err)
				t.Fatalf("locked gap not proven: mesh %.4f mm, lower %.4f mm, at %v and %v",
					dist.MeshDistance.Value.Base(), dist.Lower().Base(), dist.A, dist.B)
			}
		})
	}
}

// TestClearanceEntry proves every gap with the male block turned back to the entry pose, its lugs in the slots.
func TestClearanceEntry(t *testing.T) {
	for name, p := range presets() {
		t.Run(name, func(t *testing.T) {
			doc, d := demo(t, p)
			female := surface(t, d.Female)
			male := surface(t, croppedMale(t, doc, d))
			entry, err := twistsnap.EntryTransform(d.Frame)
			require.NoError(t, err)
			atEntry, err := male.Transformed(t.Context(), entry)
			require.NoError(t, err)
			ok, err := female.ProveFartherThan(t.Context(), atEntry, units.Millimeters(0.1))
			require.NoError(t, err)
			if !ok {
				dist, err := female.Distance(t.Context(), atEntry)
				require.NoError(t, err)
				t.Fatalf("entry gap not proven: mesh %.4f mm, lower %.4f mm, at %v and %v",
					dist.MeshDistance.Value.Base(), dist.Lower().Base(), dist.A, dist.B)
			}
		})
	}
}

// TestCornersFemale reads the female block, printed on its bottom face, at the middle of each run of layers and at
// the extra heights femaleClickHeights names.
// TestClearanceLugRoot proves the gap at each lug's root rounds, at both poses, more tightly than the whole-part proofs:
// the nominal gap there is 0.2459 mm, to the edge where a slot's side wall or the groove's end wall meets the bore,
// and the meshes' held bounds cost about 0.05 mm of it.
func TestClearanceLugRoot(t *testing.T) {
	const want = 0.18
	for name, p := range presets() {
		t.Run(name, func(t *testing.T) {
			doc, d := demo(t, p)
			female := surface(t, d.Female)
			entry, err := twistsnap.EntryTransform(d.Frame)
			require.NoError(t, err)
			for _, y := range []float64{1, -1} {
				root := surface(t, combine(t, doc, d.Male, rootBox(t, doc, y), true))
				atEntry, err := root.Transformed(t.Context(), entry)
				require.NoError(t, err)
				for pose, m := range map[string]*decad.MeshSurface{"locked": root, "entry": atEntry} {
					ok, err := female.ProveFartherThan(t.Context(), m, units.Millimeters(want))
					require.NoError(t, err)
					dist, err := female.Distance(t.Context(), m)
					require.NoError(t, err)
					t.Logf("%s root y=%+.0f: mesh %.4f mm, lower %.4f mm, at %v and %v", pose, y,
						dist.MeshDistance.Value.Base(), dist.Lower().Base(), dist.A, dist.B)
					require.Truef(t, ok, "%s root gap not proven to %.2f mm: mesh %.4f mm, lower %.4f mm, at %v and %v",
						pose, want, dist.MeshDistance.Value.Base(), dist.Lower().Base(), dist.A, dist.B)
				}
			}
		})
	}
}

func TestCornersFemale(t *testing.T) {
	for name, p := range presets() {
		t.Run(name, func(t *testing.T) {
			_, d := demo(t, p)
			hs := heights(t, d.Female, r3.Vec{Z: 1}, femaleClickHeights)
			found, err := cornercheck.CheckAt(t.Context(), d.Female, r3.Vec{Z: 1}, hs, femaleExempt(hs))
			require.NoError(t, err)
			require.Empty(t, found, cornercheck.Report(found, 10))
		})
	}
}

// TestCornersMale reads the male block, printed on its flange's top face with the plug up, at the middle of each run
// of layers and at the extra heights maleClickHeights names.
func TestCornersMale(t *testing.T) {
	for name, p := range presets() {
		t.Run(name, func(t *testing.T) {
			_, d := demo(t, p)
			found, err := cornercheck.CheckAt(t.Context(), d.Male, r3.Vec{Z: -1}, heights(t, d.Male, r3.Vec{Z: -1},
				maleClickHeights), maleExempt())
			require.NoError(t, err)
			require.Empty(t, found, cornercheck.Report(found, 10))
		})
	}
}

// TestEdgeFinishing checks the 0.5 mm chamfers on the demo blocks' large faces and on the plug end face. A section
// 0.25 mm inside a chamfered face is inset by 0.25 mm; a section across a chamfered vertical edge cuts its corner.
func TestEdgeFinishing(t *testing.T) {
	for name, p := range presets() {
		t.Run(name, func(t *testing.T) {
			_, d := demo(t, p)
			half := twistsnap.DemoSize / 2
			c := twistsnap.DemoChamfer
			x, y := r3.Vec{X: 1}, r3.Vec{Y: 1}
			absX := func(p r3.Vec) float64 { return math.Abs(p.X) }
			diag := func(p r3.Vec) float64 { return math.Abs(p.X) + math.Abs(p.Y) }
			radius := func(p r3.Vec) float64 { return math.Hypot(p.X, p.Y) }
			for _, s := range []struct {
				what string
				body *decad.Body
				z    float64
				f    func(r3.Vec) float64
				want float64
			}{
				{"female top rim", d.Female, -c / 2, absX, half - c/2},
				{"female bottom rim", d.Female, c/2 - twistsnap.DemoFemaleDepth, absX, half - c/2},
				{"female vertical edges", d.Female, -twistsnap.DemoFemaleDepth / 2, diag, 2*half - c},
				{"male bottom rim", d.Male, c / 2, absX, half - c/2},
				{"male top rim", d.Male, twistsnap.DemoFlangeThickness - c/2, absX, half - c/2},
				// The flange's 8 mm vertical edges are short and stay sharp.
				{"male vertical edges", d.Male, twistsnap.DemoFlangeThickness / 2, diag, 2 * half},
				// The lug bottoms' outer edges carry the lead-in chamfer.
				{"lug bottoms", d.Male, twistsnap.PlugEnd + twistsnap.EdgeChamfer/2, radius,
					twistsnap.LugRadius - twistsnap.EdgeChamfer/2},
			} {
				loops, off := sectionAt(t, s.body, r3.Vec{Z: s.z}, x, y)
				require.InDelta(t, s.want, extent(loops, s.f), off+1e-6, s.what)
			}
			// The plug tip: between the lugs, along +X, the plug end is inset by half the chamfer.
			loops, off := sectionAt(t, d.Male, r3.Vec{Z: twistsnap.PlugEnd + twistsnap.EdgeChamfer/2}, x, y)
			alongX := math.Inf(-1)
			for _, loop := range loops {
				for _, q := range loop {
					if math.Abs(q.Y) < 1 && q.X > 0 {
						alongX = math.Max(alongX, q.X)
					}
				}
			}
			require.InDelta(t, twistsnap.PlugRadius-twistsnap.EdgeChamfer/2, alongX, off+0.01, "plug tip")
		})
	}
}

// TestLatchGeometry cuts both blocks across the locked lug at a = 90, at r = 15, and reads the click there. The bump's
// ridge stands BumpHeight above the groove floor, so it reaches BumpHeight - Play above the lug bottom: that much of
// the end flank is engaged with the hollow's end flank. The end flank slopes at EndFlank (vertical at 90 degrees),
// and the hollow's end flank lies ClickGap beyond it, square to it.
func TestLatchGeometry(t *testing.T) {
	for name, p := range presets() {
		t.Run(name, func(t *testing.T) {
			_, d := demo(t, p)
			origin, u, v := latchFrame(15)
			female, offF := sectionAt(t, d.Female, origin, u, v)
			male, offM := sectionAt(t, d.Male, origin, u, v)
			sin, cos := math.Sincos(p.EndFlank * math.Pi / 180)
			cot := cos / sin
			ridgeN := twistsnap.GrooveFloor + p.BumpHeight
			// The ridge: the highest point of the female near t = BumpOffset, below the lug.
			top := ridge(female, twistsnap.BumpOffset-1, twistsnap.BumpOffset+1, twistsnap.PlugEnd+1)
			require.InDelta(t, ridgeN, top, offF+1e-6, "ridge height")
			require.InDelta(t, p.BumpHeight-twistsnap.Play, top-twistsnap.PlugEnd, offF+1e-6, "engaged depth")
			// The bump's end flank, crossed at two heights: its run between them gives its slope.
			lo, hi := twistsnap.GrooveFloor+0.1, ridgeN-0.1
			tLo := firstAbove(crossings(female, lo), twistsnap.BumpOffset-0.05)
			tHi := firstAbove(crossings(female, hi), twistsnap.BumpOffset-0.05)
			require.InDelta(t, twistsnap.BumpOffset+(ridgeN-lo)*cot, tLo, offF/sin+1e-6, "end flank, low")
			require.InDelta(t, twistsnap.BumpOffset+(ridgeN-hi)*cot, tHi, offF/sin+1e-6, "end flank, high")
			slope := math.Atan2(hi-lo, tLo-tHi) * 180 / math.Pi
			require.InDelta(t, p.EndFlank, slope, math.Atan(2*offF/(hi-lo))*180/math.Pi+1e-6, "end flank angle")
			// The hollow's end flank, crossed just above the lug bottom, lies ClickGap / sin(EndFlank) beyond the bump's
			// end flank at that height.
			n := twistsnap.PlugEnd + 0.1
			bumpT := twistsnap.BumpOffset + (ridgeN-n)*cot
			hollowT := firstAbove(crossings(male, n), twistsnap.BumpOffset-0.05)
			require.InDelta(t, bumpT+twistsnap.ClickGap/sin, hollowT, (offF+offM)/sin+1e-6, "hollow end flank")
		})
	}
}
