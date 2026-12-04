package yosemune_test

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/yosemunecross"
	"github.com/lestrrat-3d/decad-gallery/models/yosemunetwist"
	"github.com/stretchr/testify/require"
)

func TestYosemuneRafterJointMinimumWalls(t *testing.T) {
	ctx := t.Context()
	twist, err := yosemunetwist.Build(ctx, decad.New(), yosemunetwist.DefaultParams())
	require.NoError(t, err)
	cross, err := yosemunecross.Build(ctx, decad.New(), yosemunecross.DefaultParams())
	require.NoError(t, err)
	bodies := []struct {
		name string
		body *decad.Body
	}{
		{"twist hip", twist.Hip},
		{"twist inner post", twist.InnerPost},
		{"twist beam A", twist.BeamA},
		{"twist beam B", twist.BeamB},
		{"twist short arm A", twist.ShortArms[0]},
		{"twist short arm B", twist.ShortArms[1]},
		{"twist middle rafter A", twist.Rafters[2]},
		{"twist middle rafter B", twist.Rafters[3]},
		{"twist inner rafter A", twist.Rafters[4]},
		{"twist inner rafter B", twist.Rafters[5]},
		{"cross hip", cross.Hip},
		{"cross rafter A", cross.Rafters[0]},
		{"cross rafter B", cross.Rafters[1]},
	}
	for _, item := range bodies {
		result, err := minimumParallelWall(ctx, item.body)
		require.NoError(t, err, item.name)
		require.GreaterOrEqual(t, result.Minimum, 2.0,
			"%s minimum wall %.6f mm at (%.3f, %.3f, %.3f)", item.name,
			result.Minimum, result.Witness.X, result.Witness.Y, result.Witness.Z)
		t.Logf("%s minimum wall %.6f mm at (%.3f, %.3f, %.3f)", item.name,
			result.Minimum, result.Witness.X, result.Witness.Y, result.Witness.Z)
	}
}
