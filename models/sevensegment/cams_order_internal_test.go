package sevensegment

// CI: isolated-tests

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSevenSegmentCamLetteringOrder builds every cam twice in one process. The lettering loops start at fixed
// corners, so both builds match each other mesh for mesh and volume for volume, and the pinned counts; ranging over a
// map would give each build its own triangulation of the engraving.
func TestSevenSegmentCamLetteringOrder(t *testing.T) {
	t.Parallel()
	want := map[Segment]camPrint{
		SegA: {Vertices: 8858, Triangles: 17732, Faces: 90},
		SegB: {Vertices: 8327, Triangles: 16662, Faces: 102},
		SegC: {Vertices: 8507, Triangles: 17026, Faces: 68},
		SegD: {Vertices: 8619, Triangles: 17242, Faces: 69},
		SegE: {Vertices: 8333, Triangles: 16674, Faces: 55},
		SegF: {Vertices: 8602, Triangles: 17216, Faces: 54},
		SegG: {Vertices: 8634, Triangles: 17272, Faces: 68},
	}
	for _, seg := range []Segment{SegA, SegB, SegC, SegD, SegE, SegF, SegG} {
		t.Run(seg.String(), func(t *testing.T) {
			first, second := freshCamPrint(t, seg), freshCamPrint(t, seg)
			require.Equal(t, first, second, "the same cam, built twice, has one mesh")
			first.Mesh, first.VolumeBits = [len(first.Mesh)]byte{}, 0
			require.Equal(t, want[seg], first)
		})
	}
}

// TestSevenSegmentCamBoreVolume compares Decad's volume of a cam's blank with its D bore cut against the closed form,
// within the bound Decad states, and caps that bound. The later cuts have no closed form.
func TestSevenSegmentCamBoreVolume(t *testing.T) {
	t.Parallel()
	body, truth := boredCamBlank(t)
	vol, err := body.Volume()
	require.NoError(t, err)
	require.LessOrEqual(t, vol.Bound.Base(), 0.5, "bound")
	require.InDelta(t, truth, vol.Value.Base(), vol.Bound.Base(), "volume")
}

// TestSevenSegmentLetterLoopsOrder checks that letterLoops lists the same loops from the same corners on every call.
func TestSevenSegmentLetterLoopsOrder(t *testing.T) {
	t.Parallel()
	for _, seg := range []Segment{SegA, SegB, SegC, SegD, SegE, SegF, SegG} {
		t.Run(seg.String(), func(t *testing.T) {
			want := letterLoops(seg)
			require.NotEmpty(t, want)
			for range 50 {
				require.Equal(t, want, letterLoops(seg))
			}
		})
	}
}
