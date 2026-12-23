package cubepuzzle_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

type slidingPrintPart struct {
	name   string
	body   *decad.Body
	volume float64
	lo, hi r3.Vec
}

func requireSlidingPrintParts(t *testing.T, doc *decad.Document, parts []slidingPrintPart) {
	t.Helper()
	require.NoError(t, doc.VerifyContainers().Err())
	require.Len(t, doc.Root().Children(), len(parts))
	for _, part := range parts {
		t.Run(part.name, func(t *testing.T) {
			ctx := t.Context()
			container, err := doc.Root().ChildNamed(part.name)
			require.NoError(t, err)
			bodies := container.Bodies()
			require.Len(t, bodies, 1)
			require.True(t, bodies[0] == part.body, "container holds the wrong body")

			require.True(t, part.body.IsSolid())
			require.Len(t, part.body.Shells(), 1)
			require.NoError(t, heldcheck.Run(ctx, part.body))
			mesh, err := part.body.Tessellate(ctx, units.Millimeters(.04), decad.WithVerification(decad.VerifyAll))
			require.NoError(t, err)
			require.True(t, mesh.BoundaryVerified())
			printMesh, err := decad.NewMeshBody(ctx, mesh.Vertices(), mesh.Triangles())
			require.NoError(t, err)
			volume, err := printMesh.Volume()
			require.NoError(t, err)
			require.InDelta(t, part.volume, volume.Value.Mag(), .001, "print volume")
			bounds := printMesh.Bounds()
			require.Less(t, bounds.Min.Sub(part.lo).Len(), .00001, "min print bounds")
			require.Less(t, bounds.Max.Sub(part.hi).Len(), .00001, "max print bounds")
		})
	}
}

// Mesh chords of instructions.md "Part fits": corner pieces use 0.025 (Decad refuses 0.01 there), K hemispheres 0.02,
// edge pieces 0.015 (the faceted end of the J3 round holds a mesh bound of 0.010 to 0.012, and Decad refuses a finer
// chord), every other body 0.01.
const (
	chordCorner     = 0.025
	chordHemisphere = 0.02
	chordEdge       = 0.015
	chordFit        = 0.01
	// chordTile is finer than chordFit: a plain tile (TileBead 0) is a brep body whose mesh bound at 0.01 is 0.0099,
	// which leaves only 0.018 of the 0.05 press fit proven against a corner pocket. At 0.003 the bound is about 0.003.
	chordTile = 0.003
)

// namedBody is a body of the model with its label and the chord its checks use.
type namedBody struct {
	name  string
	body  *decad.Body
	chord float64
}

// modelBodies lists every body of the model with its label and chord, in container order.
func modelBodies(m *cubepuzzle.Model, core cubepuzzle.CoreKind) []namedBody {
	var out []namedBody
	add := func(prefix string, i int, b *decad.Body, chord float64) {
		out = append(out, namedBody{name: fmt.Sprintf("%s %d", prefix, i), body: b, chord: chord})
	}
	for i, pc := range m.Corners {
		add("corner", i, pc.Body, chordCorner)
	}
	for i, pc := range m.Edges {
		add("edge", i, pc.Body, chordEdge)
	}
	for i, pc := range m.Centers {
		add("center", i, pc.Body, chordFit)
	}
	for _, group := range []struct {
		prefix string
		pieces []cubepuzzle.Piece
	}{{"corner", m.Corners[:]}, {"edge", m.Edges[:]}, {"center", m.Centers[:]}} {
		for i, pc := range group.pieces {
			for j, tile := range pc.Tiles {
				add(fmt.Sprintf("%s %d tile", group.prefix, i), j, tile, chordFit)
			}
		}
	}
	for i, st := range m.Stacks {
		add("sleeve", i, st.Sleeve, chordFit)
		add("bolt", i, st.Bolt.Body, chordFit)
		add("nut", i, st.Nut.Body, chordFit)
	}
	if core == cubepuzzle.CoreSpider {
		add("spider", 0, m.Spider, chordFit)
		return out
	}
	for i := range m.CoreHalves {
		add("half", i, m.CoreHalves[i], chordHemisphere)
		add("key", i, m.Keys[i], chordFit)
		add("joint bolt", i, m.JointBolts[i].Body, chordFit)
		add("joint nut", i, m.JointNuts[i].Body, chordFit)
	}
	return out
}

// requireVerifiedBody requires a solid body of one shell and returns its mesh bound at the chord, with the boundary and
// volume of the tessellation verified.
func requireVerifiedBody(t *testing.T, ctx context.Context, name string, b *decad.Body, chord float64) float64 {
	t.Helper()
	require.True(t, b.IsSolid(), "%s is not solid", name)
	require.Len(t, b.Shells(), 1, "%s", name)
	require.NoError(t, heldcheck.Run(ctx, b))
	m, err := b.Tessellate(ctx, units.Millimeters(chord), decad.WithVerification(decad.VerifyAll))
	require.NoError(t, err, "%s mesh at chord %g", name, chord)
	require.True(t, m.BoundaryVerified(), "%s boundary is not verified", name)
	require.True(t, m.VolumeVerified(), "%s volume is not verified", name)
	return m.Bound().Base()
}

// containerCounts returns the body count of every child container of the document root, keyed by name.
func containerCounts(doc *decad.Document) map[string]int {
	counts := map[string]int{}
	for _, c := range doc.Root().Children() {
		counts[c.Name()] = len(c.Bodies())
	}
	return counts
}

// sortedKeys returns the map's keys in order, for bounded failure messages.
func sortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
