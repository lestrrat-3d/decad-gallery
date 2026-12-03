package yosemunet

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/stretchr/testify/require"
)

func TestEavesJoineryVolume(t *testing.T) {
	for _, gap := range []float64{.25, .5} {
		p := DefaultParams()
		p.FitClearance = gap
		b := builder{ctx: t.Context(), doc: decad.New()}
		a, err := b.beamA(p)
		require.NoError(t, err)
		volumeA, err := a.Volume()
		require.NoError(t, err)
		wantA := p.BeamALength*120*160 + 30*(15*105+100*75)
		require.InDelta(t, wantA, volumeA.Value.Base(), 1e-6)

		through, err := b.beamB(p)
		require.NoError(t, err)
		volumeB, err := through.Volume()
		require.NoError(t, err)
		housing := (120 + 2*gap) * p.BeamHousingInset * 160
		socket := (75 + 2*gap) * (120 - p.BeamHousingInset) * (30 + 2*gap)
		recess := 30 * 15 * (30 + 2*gap)
		post := 80 * 30 * p.PostMortiseDepth
		wantB := (180+p.BeamBInboard)*120*160 - housing - socket - recess - post
		require.InDelta(t, wantB, volumeB.Value.Base(), 1e-6)
	}
}
