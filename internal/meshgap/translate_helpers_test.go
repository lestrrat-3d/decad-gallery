package meshgap_test

import (
	"testing"

	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func translateVertices(vertices []r3.Vec, offset r3.Vec) []r3.Vec {
	shifted := make([]r3.Vec, len(vertices))
	for i, vertex := range vertices {
		shifted[i] = vertex.Add(offset)
	}
	return shifted
}

func BenchmarkMeshTranslation(b *testing.B) {
	vertices, faces := cubeSurface(r3.Vec{X: 1, Y: 1, Z: 1}, 2, 48)
	base, err := meshgap.New(vertices, faces, .01)
	require.NoError(b, err)
	offset := r3.Vec{X: .5, Y: -.25, Z: 1}
	b.Run("Rebuild", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, err := meshgap.New(translateVertices(vertices, offset), faces, .01)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Reuse", func(b *testing.B) {
		var buffer meshgap.TranslationBuffer
		_, ok := base.TranslatedUsing(offset, &buffer)
		require.True(b, ok)
		b.ReportAllocs()
		for b.Loop() {
			if _, ok := base.TranslatedUsing(offset, &buffer); !ok {
				b.Fatal("translation refused")
			}
		}
	})
}
