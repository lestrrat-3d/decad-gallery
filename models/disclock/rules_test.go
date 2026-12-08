package disclock

// CI: isolated-tests

import (
	"math"
	"strings"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/decad-gallery/internal/m5fastener"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// TestCorners runs the corner test on every printed part in its print orientation, and on the shackle as it prints.
// Only the housing halves' hex pocket corners read a finding, each exempt; the cradle is a print aid and exempt.
func TestCorners(t *testing.T) {
	_, kit := buildKit(t)
	for _, p := range printedParts(kit) {
		fs, err := cornercheck.Check(t.Context(), p.Body, p.PrintUp, pocketExempts(p))
		require.NoError(t, err, p.Name)
		require.Empty(t, fs, "%s: %s", p.Name, cornercheck.Report(fs, 8))
	}
}

// TestEdgeFinishing requires a chamfer on every salient edge of a long run on a large planar face of every printed
// part and the cradle, except the edges Retained sharp corners and edges lists.
func TestEdgeFinishing(t *testing.T) {
	_, kit := buildKit(t)
	doc := NewDocument()
	sp, err := BuildShacklePrint(t.Context(), doc)
	require.NoError(t, err)
	for _, p := range append(printedParts(kit), sp.Cradle) {
		got := unfinishedEdges(t, p.Body, func(e *decad.Edge) bool { return sharpByDesign(p, e) })
		require.Empty(t, got, "%s: unchamfered edges", p.Name)
	}
}

// TestContainers files every body in the container for its kind, in the lock and in the shackle's print document.
func TestContainers(t *testing.T) {
	doc, kit := buildKit(t)
	want := map[string]string{
		"Back housing half": "Housing", "Front housing half": "Housing", "Carrier": "Carrier", "Disc 1": "Discs",
		"Disc 2": "Discs", "Disc 3": "Discs", "Separator 1": "Separators", "Separator 2": "Separators",
		"Rear cap": "Rear cap", "Sidebar": "Sidebar", "Key": "Key", "Shackle": "Shackle",
	}
	require.Len(t, kit.Parts, 20)
	for _, p := range kit.Parts {
		container, ok := want[p.Name]
		switch {
		case strings.HasPrefix(p.Name, "Bolt "):
			container, ok = "Bolts", true
		case strings.HasPrefix(p.Name, "Nut "):
			container, ok = "Nuts", true
		}
		require.True(t, ok, p.Name)
		require.Equal(t, container, p.Container, p.Name)
		c, err := doc.Root().ChildNamed(container)
		require.NoError(t, err)
		require.Contains(t, c.Bodies(), p.Body, p.Name)
	}
	require.Len(t, doc.Root().Children(), 10)
	require.NoError(t, doc.VerifyContainers().Err())

	printDoc := NewDocument()
	sp, err := BuildShacklePrint(t.Context(), printDoc)
	require.NoError(t, err)
	aids, err := printDoc.Root().ChildNamed(PrintAidsContainer)
	require.NoError(t, err)
	require.Equal(t, []*decad.Body{sp.Cradle.Body}, aids.Bodies())
	require.NoError(t, printDoc.VerifyContainers().Err())
}

// TestDiscMarks requires disc i to carry i+1 look-alike mark holes, each a 1.5 mm hole through the whole disc on the
// mark circle.
func TestDiscMarks(t *testing.T) {
	_, kit := buildKit(t)
	for i, disc := range kit.Discs {
		z := firstDiscZ + float64(i)*discPitch
		holes := 0
		for _, f := range disc.Body.Faces() {
			c, ok := f.Surface().(decad.Cylinder)
			if !ok || math.Abs(c.Radius.Base()-markHole/2) > 1e-6 {
				continue
			}
			holes++
			require.InDelta(t, markRadius, math.Hypot(c.Origin.X, c.Origin.Y), 1e-6, "%s mark circle", disc.Name)
			lo, hi := math.Inf(1), math.Inf(-1)
			for _, e := range f.Edges() {
				for _, v := range []*decad.Vertex{e.Start(), e.End()} {
					lo, hi = math.Min(lo, v.Position().Value.Z), math.Max(hi, v.Position().Value.Z)
				}
			}
			require.InDelta(t, z, lo, 1e-6, "%s mark reaches the front face", disc.Name)
			require.InDelta(t, z+discThickness, hi, 1e-6, "%s mark reaches the back face", disc.Name)
		}
		require.Equal(t, i+1, holes, disc.Name)
	}
}

// TestFasteners requires each bolt head to end flush with the front half's face inside its pocket, each tip to stay
// inside the back half's face, each nut to sit inside its cavity below the face, and no fastener to overlap the
// halves it passes through.
func TestFasteners(t *testing.T) {
	doc, kit := buildKit(t)
	for i, site := range boltSites() {
		bolt, nut := bounds(t, kit.Bolts[i].Body), bounds(t, kit.Nuts[i].Body)
		tol := 1e-3 + bolt.Bound.Base()
		require.InDelta(t, frontHalfY, bolt.Max.Y, tol, "%s head flush", kit.Bolts[i].Name)
		require.GreaterOrEqual(t, bolt.Min.Y, -backHalfY-tol, "%s tip inside the face", kit.Bolts[i].Name)
		for _, v := range []float64{bolt.Min.X - site.Head.X, bolt.Max.X - site.Head.X, bolt.Min.Z - site.Head.Z,
			bolt.Max.Z - site.Head.Z} {
			require.LessOrEqual(t, math.Abs(v), m5fastener.HeadPocketRadius, "%s head inside its pocket",
				kit.Bolts[i].Name)
		}
		tol = 1e-3 + nut.Bound.Base()
		require.GreaterOrEqual(t, nut.Min.Y, -backHalfY+0.2-tol, "%s nut below the face", kit.Nuts[i].Name)
		require.LessOrEqual(t, nut.Max.Y, -backHalfY+m5fastener.NutCavityHeight+tol, "%s nut in its cavity",
			kit.Nuts[i].Name)
		for _, v := range []float64{nut.Min.X - site.Head.X, nut.Max.X - site.Head.X, nut.Min.Z - site.Head.Z,
			nut.Max.Z - site.Head.Z} {
			require.LessOrEqual(t, math.Abs(v), m5fastener.NutPocketRadius, "%s nut inside its pocket", kit.Nuts[i].Name)
		}
		for _, pair := range []struct{ a, b Part }{
			{kit.Bolts[i], kit.Housing[0]}, {kit.Bolts[i], kit.Housing[1]}, {kit.Nuts[i], kit.Housing[0]},
		} {
			require.False(t, overlaps(t, doc, pair.a.Body, pair.b.Body), "%s overlaps %s", pair.a.Name, pair.b.Name)
		}
	}
}

// TestPartClearances measures, in the locked lock, the gap between every two parts that do not touch by design. Each
// gap must be apart, and its measured value must reach the fit's class within the measurement's bound, as Part
// clearances in instructions.md lists it; any other pair takes the Tight 0.2 mm.
func TestPartClearances(t *testing.T) {
	doc, kit := buildKit(t)
	fits := map[string]float64{}
	for _, half := range []string{"Back housing half", "Front housing half"} {
		for _, other := range []string{"Carrier", "Rear cap", "Key", "Shackle"} {
			fits[half+"/"+other] = 0.35
		}
	}
	for _, disc := range []string{"Disc 1", "Disc 2", "Disc 3"} {
		fits["Carrier/"+disc] = 0.5
	}
	for pair, gap := range map[string]float64{
		"Disc 1/Separator 1": 0.5, "Disc 2/Separator 1": 0.5, "Disc 2/Separator 2": 0.5, "Disc 3/Separator 2": 0.5,
		"Carrier/Sidebar": 0.35, "Rear cap/Key": 0.35, "Rear cap/Shackle": 0.35,
	} {
		fits[pair] = gap
	}
	parts := kit.Parts
	for i := range parts {
		for j := i + 1; j < len(parts); j++ {
			a, b := parts[i], parts[j]
			if designedContact(a.Name, b.Name) || designedContact(b.Name, a.Name) {
				continue
			}
			// A nut's fit in its hex pocket is the M5 preset's (0.2 on the corners, 0.17 across the flats), which
			// TestFasteners checks.
			if a.Name == kit.Housing[0].Name && strings.HasPrefix(b.Name, "Nut ") {
				continue
			}
			want := 0.2
			if w, ok := fits[a.Name+"/"+b.Name]; ok {
				want = w
			}
			if boxGap(bounds(t, a.Body), bounds(t, b.Body)) >= want {
				continue
			}
			gap, bound := gapBetween(t, doc, a.Body, b.Body)
			t.Logf("%s / %s: gap %.3f ± %.3f (want %.2f)", a.Name, b.Name, gap, bound, want)
			require.Greater(t, gap-bound, 0.0, "%s touches %s", a.Name, b.Name)
			require.GreaterOrEqual(t, gap+bound+1e-3, want, "%s / %s", a.Name, b.Name)
			require.Less(t, bound, want/2, "%s / %s: the mesh is too coarse to show the fit", a.Name, b.Name)
		}
	}
}

// TestWalls pins the thinnest walls of the printed parts on their finished sections at 2.0 or more: the front half
// behind the sidebar groove, the webs between the column bore and the leg holes just under the seam, the rear cap's
// floor under the cam column, each head pocket's outboard wall at the face, and each lower bolt's wall to the bore.
func TestWalls(t *testing.T) {
	_, kit := buildKit(t)
	back, front := kit.Housing[0].Body, kit.Housing[1].Body
	x, y, z := r3.Vec{X: 1}, r3.Vec{Y: 1}, r3.Vec{Z: 1}
	type wall struct {
		name           string
		body           *decad.Body
		p, dir, across r3.Vec
	}
	webX := (columnBore + legX - legHole) / 2
	walls := []wall{
		{"groove wall", front, r3.Vec{Y: (grooveFloor + frontHalfY) / 2, Z: 15}, y, x},
		{"cap floor", kit.RearCap.Body, r3.Vec{Y: 5.5, Z: rearCapZ0 + pilotDepth + 1}, z, y},
	}
	for _, side := range []float64{-1, 1} {
		body := map[float64]*decad.Body{-1: back, 1: front}[side]
		// The long leg's hole runs down into the bore; the short leg's stops at its floor, under the column's top.
		walls = append(walls,
			wall{"long leg web", body, r3.Vec{X: -webX, Y: side * 0.05, Z: 40}, x, y},
			wall{"short leg web", body, r3.Vec{X: webX, Y: side * 0.05, Z: (shortLegZ0 + columnTop) / 2}, x, y})
	}
	for _, site := range boltSites() {
		sx := math.Copysign(1, site.Head.X)
		walls = append(walls, wall{"head pocket wall", front,
			r3.Vec{X: site.Head.X + sx*(4.26+1.0), Y: frontHalfY - 0.05, Z: site.Head.Z}, x, y})
		if site.Head.Z < ceilingZ {
			walls = append(walls, wall{"bolt to bore", back, r3.Vec{X: sx * (boltX - 3.8), Y: -0.05, Z: site.Head.Z}, x, y})
		}
	}
	for _, w := range walls {
		length, bound := wallAlong(t, w.body, w.p, w.dir, w.across)
		t.Logf("%s at %.2v: %.3f ± %.3f", w.name, w.p, length, 2*bound)
		require.GreaterOrEqual(t, length+2*bound+1e-3, 2.0, "%s at %v", w.name, w.p)
	}
}
