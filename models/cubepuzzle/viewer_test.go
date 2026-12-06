package cubepuzzle_test

// CI: isolated-tests

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/decad/bodywire"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

func TestViewerBodies(t *testing.T) {
	for _, tc := range []struct {
		name        string
		core        cubepuzzle.CoreKind
		total, rest int
	}{{"sphere", cubepuzzle.CoreSphere, 106, 44}, {"spider", cubepuzzle.CoreSpider, 99, 37}} {
		t.Run(tc.name, func(t *testing.T) {
			p := cubepuzzle.DefaultParams()
			p.Core = tc.core
			doc := cubepuzzle.NewDocument()
			m, err := cubepuzzle.Build(t.Context(), doc, p)
			require.NoError(t, err)
			parts := cubepuzzle.Bodies(m)
			require.Len(t, parts, tc.total)
			filed := map[*decad.Body]string{}
			for _, container := range doc.Root().Children() {
				for _, body := range container.Bodies() {
					filed[body] = container.Name()
				}
			}
			require.Len(t, filed, tc.total)
			names := map[string]struct{}{}
			seen := map[*decad.Body]struct{}{}
			groups := map[string]int{}
			var split [2]int
			for _, part := range parts {
				require.NotEmpty(t, part.Name)
				_, duplicate := names[part.Name]
				require.False(t, duplicate, "duplicate name %s", part.Name)
				names[part.Name] = struct{}{}
				require.NotNil(t, part.Body, "%s", part.Name)
				_, duplicate = seen[part.Body]
				require.False(t, duplicate, "duplicate body %s", part.Name)
				seen[part.Body] = struct{}{}
				require.Len(t, part.Group, 1, "%s", part.Name)
				require.Equal(t, filed[part.Body], part.Group[0], "%s", part.Name)
				groups[part.Group[0]]++
				if part.Group[0] == "Corners" || part.Group[0] == "Tiles" {
					split[0]++
				} else {
					split[1]++
				}
				var frame bytes.Buffer
				err := bodywire.WriteDisplay(t.Context(), &frame, part.Body, units.Millimeters(.05), bodywire.WithUnverifiedDisplay())
				require.NoError(t, err, "%s", part.Name)
				require.LessOrEqual(t, frame.Len(), 32<<20, "%s", part.Name)
				require.GreaterOrEqual(t, frame.Len(), 12, "%s", part.Name)
				require.Equal(t, "DCS6", string(frame.Bytes()[:4]), "%s", part.Name)
				require.LessOrEqual(t, binary.LittleEndian.Uint32(frame.Bytes()[8:12]), uint32(128<<20), "%s", part.Name)
				body, err := bodywire.Read(t.Context(), &frame)
				require.NoError(t, err, "%s", part.Name)
				require.True(t, body.IsUnverified(), "%s", part.Name)
				bound, ok := body.SourceBoundaryBound()
				require.True(t, ok, "%s", part.Name)
				boundMM, err := bound.In(units.Millimeter)
				require.NoError(t, err, "%s", part.Name)
				_, err = body.Tessellate(t.Context(), units.Millimeters(max(.1, boundMM)), decad.WithMaxMeshTriangles(200000))
				require.NoError(t, err, "%s", part.Name)
			}
			require.Equal(t, [2]int{62, tc.rest}, split)
			for _, family := range []struct {
				stem          string
				pieces, tiles int
			}{{"corner", 8, 3}, {"edge", 12, 2}, {"center", 6, 1}} {
				for i := range family.pieces {
					name := fmt.Sprintf("%s-%d", family.stem, i)
					require.Contains(t, names, name)
					for j := range family.tiles {
						require.Contains(t, names, fmt.Sprintf("%s-tile-%d", name, j))
					}
				}
			}
			for i := range 6 {
				for _, stem := range []string{"sleeve", "bolt", "nut"} {
					require.Contains(t, names, fmt.Sprintf("%s-%d", stem, i))
				}
			}
			if tc.core == cubepuzzle.CoreSphere {
				for _, name := range []string{"upper-half", "lower-half", "key-0", "key-1", "joint-bolt-0", "joint-bolt-1", "joint-nut-0", "joint-nut-1"} {
					require.Contains(t, names, name)
				}
			} else {
				require.Contains(t, names, "spider")
			}
			want := map[string]int{"Corners": 8, "Edges": 12, "Centers": 6, "Tiles": 54, "Sleeves": 6, "Bolts": 6, "Nuts": 6}
			if tc.core == cubepuzzle.CoreSphere {
				want["Core Halves"] = 2
				want["Keys"] = 2
				want["Bolts"] = 8
				want["Nuts"] = 8
			} else {
				want["Core"] = 1
			}
			require.Equal(t, want, groups)
		})
	}
}
