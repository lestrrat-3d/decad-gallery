package render

// CI: isolated-tests

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The exploded view and the parts table show every kind of part.
func TestImagesShowEveryPart(t *testing.T) {
	kinds := map[string]struct{}{}
	for _, p := range kit() {
		kinds[p.Source] = struct{}{}
		_, ok := lifts[p.Source]
		require.True(t, ok, "%s has a place in the exploded view", p.Source)
	}
	require.Len(t, kinds, len(partColors))

	m, err := newMeshes(t.Context())
	require.NoError(t, err)
	views, err := m.readmeViews()
	require.NoError(t, err)
	files := map[string]view{}
	for _, v := range views {
		require.NotContains(t, files, v.file)
		files[v.file] = v
	}
	require.Len(t, files, 13+len(kinds))
	require.Equal(t, [2]int{1600, 900}, [2]int{files["hero"].width, files["hero"].height})
	require.Equal(t, [2]int{480, 270}, [2]int{files["index"].width, files["index"].height})
	require.Len(t, files["exploded"].models, len(kit()))
	require.GreaterOrEqual(t, files["exploded"].width, 1600)
}

// Every kind of band is shown before and after it is on, and only the pictures after have it.
func TestBandPictures(t *testing.T) {
	m, err := newMeshes(t.Context())
	require.NoError(t, err)
	views, err := m.bandViews(t.Context())
	require.NoError(t, err)
	shown := map[string][]bool{}
	for _, v := range views {
		shown[v.kind.number] = append(shown[v.kind.number], v.on)
		_, err := v.draw(t.Context())
		require.NoError(t, err, v.file)
	}
	require.Equal(t, map[string][]bool{"1": {false, true, true}, "2": {false, true}}, shown)
}
