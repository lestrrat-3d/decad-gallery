package cubepuzzle

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

// R1 to R3: every piece is retained outward. Each witness is a point that the displaced piece would hold while another
// part also holds it, so the straight move outward would overlap that part.
func TestCubePuzzleRetentionOutward(t *testing.T) {
	for _, p := range retentionCases() {
		t.Run(caseName(p), func(t *testing.T) {
			f := retentionFor(t, p)
			dm := f.dm

			// R1: the corner moved by (-1,-1,-1)/sqrt(3) overlaps the edge (0,-,-) at q.
			step := r3.Vec{X: -1, Y: -1, Z: -1}.Scale(1 / math.Sqrt(3))
			u := r3.Vec{X: -7, Y: -14, Z: -16}
			u = u.Scale(1 / u.Len())
			q := u.Scale(dm.Rout - 0.1).Add(step)
			f.requireCornerHolds(t, q, step)
			requireInside(t, "edge (0,-,-)", f.Edge(t), q, chordEdge)
			require.InDelta(t, 7.8, math.Abs(q.X), 0.1, "R1 witness lies in the lobe, |x| about 7.8")

			// R2: the edge (0,-,-) moved by (0,-1,-1)/sqrt(2) overlaps the -Z center at q.
			step = r3.Vec{Y: -1, Z: -1}.Scale(1 / math.Sqrt(2))
			p0 := r3.Vec{Y: -7, Z: -math.Sqrt((dm.Rout-0.1)*(dm.Rout-0.1) - 49)}
			q = p0.Add(step)
			require.InDelta(t, -21.85, p0.Z, 1e-2, "R2 witness height")
			movedBody{name: "edge (0,-,-)", body: f.Edge(t), chord: chordEdge, offset: step}.requireHolds(t, q)
			requireInside(t, "-Z center", f.Center(t), q, chordFit)

			// R3: the -Z center moved by CenterAxialGap + 0.3 along -Z overlaps the sleeve flange at q, with the
			// sleeve fixed.
			rhoW := (dm.CenterBoreTop + SleeveFlangeRadius) / 2
			a0 := dm.CenterShoulder - 0.1
			step = r3.Vec{Z: -(p.CenterAxialGap + 0.3)}
			p0 = r3.Vec{X: rhoW, Z: -a0}
			q = p0.Add(step)
			require.InDelta(t, 22.80, -q.Z, 1e-9, "R3 witness axial position")
			movedBody{name: "-Z center", body: f.Center(t), chord: chordFit, offset: step}.requireHolds(t, q)
			requireInside(t, "-Z sleeve", f.Sleeve(t), q, chordFit)
		})
	}
}

// R4: the core stops every foot and tongue inward. The corner and the edge moved inward by RadialClearance + 0.05
// overlap the hemisphere at a point 0.02 inside their Rin face. Only the K core has a sphere.
func TestCubePuzzleRetentionInward(t *testing.T) {
	f := retentionFor(t, DefaultParams())
	for _, tc := range []struct {
		name string
		dir  r3.Vec
	}{
		{"corner", r3.Vec{X: -1, Y: -1, Z: -1}.Scale(1 / math.Sqrt(3))},
		{"edge", r3.Vec{Y: -1, Z: -1}.Scale(1 / math.Sqrt(2))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			move := tc.dir.Scale(-(f.p.RadialClearance + 0.05)) // inward: dir points out
			w := tc.dir.Scale(Rin + 0.02)
			q := w.Add(move)
			if tc.name == "corner" {
				f.requireCornerHolds(t, q, move)
			} else {
				movedBody{name: "edge (0,-,-)", body: f.Edge(t), chord: chordEdge, offset: move}.requireHolds(t, q)
			}
			requireInside(t, "lower hemisphere", f.Lower(t), q, chordHemisphere)
		})
	}
}

// R5: below the gap the moves overlap nothing. The same inward moves scaled to RadialClearance - 0.05 keep the proven
// clearance to the hemisphere positive.
func TestCubePuzzleRetentionBelowGap(t *testing.T) {
	f := retentionFor(t, DefaultParams())
	half := f.Lower(t)
	for _, tc := range []struct {
		name  string
		body  *decad.Body
		chord float64
		dir   r3.Vec
	}{
		{"corner", f.Corner(t), chordCorner, r3.Vec{X: -1, Y: -1, Z: -1}.Scale(1 / math.Sqrt(3))},
		{"edge", f.Edge(t), chordEdge, r3.Vec{Y: -1, Z: -1}.Scale(1 / math.Sqrt(2))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scale := f.p.RadialClearance - 0.05
			moved := gapMesh(t, tc.name, tc.body, tc.chord, tc.dir.Scale(-scale))
			still := gapMesh(t, "lower hemisphere", half, chordHemisphere, r3.Vec{})
			gap, err := moved.Distance(t.Context(), still)
			require.NoError(t, err)
			lower := gap.Lower().Base()
			require.Positive(t, lower, "%s moved inward by %.2f: proven lower bound %.6f is not above zero", tc.name, scale,
				lower)
			// The unmoved piece keeps its designed clearance, so the bound is the move that eats it.
			home := gapMesh(t, tc.name, tc.body, tc.chord, r3.Vec{})
			homeGap, err := home.Distance(t.Context(), still)
			require.NoError(t, err)
			atHome := homeGap.Lower().Base()
			require.Positive(t, atHome)
			require.Greater(t, atHome, lower, "%s: moving inward must shrink the proven clearance", tc.name)
			t.Logf("R5 %s: proven lower bound %.6f at home, %.6f moved inward by %.2f", tc.name, atHome, lower, scale)
		})
	}
}

// R6: a corner pulled along a tilted diagonal still hits an edge. The diagonal (-1,-1,-1)/sqrt(3) tilted by +-30
// degrees about Z moves the corner 1.0; the witness lies inside the moved foot and inside the neighbouring edge's lobe.
func TestCubePuzzleTiltedExtraction(t *testing.T) {
	for _, p := range retentionCases() {
		t.Run(caseName(p), func(t *testing.T) {
			f := retentionFor(t, p)
			base := r3.Vec{X: -1, Y: -1, Z: -1}.Scale(1 / math.Sqrt(3))
			for _, tc := range []struct {
				name    string
				degrees float64
				want    r3.Vec
				u       r3.Vec
				edge    func(*testing.T) *decad.Body
			}{
				{"d+", 30, r3.Vec{X: -0.2113, Y: -0.7887, Z: -0.5774}, r3.Vec{X: -7, Y: -14, Z: -16}, f.Edge},
				{"d-", -30, r3.Vec{X: -0.7887, Y: -0.2113, Z: -0.5774}, r3.Vec{X: -14, Y: -7, Z: -16}, f.EdgeW},
			} {
				t.Run(tc.name, func(t *testing.T) {
					c, s := math.Cos(tc.degrees*math.Pi/180), math.Sin(tc.degrees*math.Pi/180)
					d := r3.Vec{X: base.X*c - base.Y*s, Y: base.X*s + base.Y*c, Z: base.Z}
					require.InDelta(t, 0, d.Sub(tc.want).Len(), 1e-4, "tilted diagonal")
					u := tc.u.Scale(1 / tc.u.Len())
					q := u.Scale(f.dm.Rout - 0.1).Add(d)
					f.requireCornerHolds(t, q, d)
					requireInside(t, "edge", tc.edge(t), q, chordEdge)
					// The witness is in the edge's lobe: 0.43 outside Ru.
					require.InDelta(t, 23.93, q.Len(), 0.01, "witness radius")
					require.InDelta(t, 0.43, q.Len()-Ru, 0.01, "witness is outside Ru")
				})
			}
		})
	}
}
