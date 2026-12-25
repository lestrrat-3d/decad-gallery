package nandgate

// CI: isolated-tests

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// A seated band pin is free of its base by the press fit only: it cannot shift, sink or tip, and it lifts out.
func TestBandPinsSitInTheBases(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name    string
		host    func(t *testing.T, doc *decad.Document) (*decad.Body, error)
		x, y, z float64
	}{
		{"gate", func(t *testing.T, doc *decad.Document) (*decad.Body, error) { return Base(t.Context(), doc) }, bandX, bandY, wallTop},
		{"button", func(t *testing.T, doc *decad.Document) (*decad.Body, error) { return LatchBase(t.Context(), doc) },
			latchLug + anchorX, laneA + returnY, anchorTop},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			p := posed{doc: decad.New()}
			host, err := c.host(t, p.doc)
			require.NoError(t, err)
			pin, err := BandPin(t.Context(), p.doc)
			require.NoError(t, err)
			tip, err := r3.Rotation(r3.Vec{Y: 1}, units.Degrees(3))
			require.NoError(t, err)
			for _, m := range []struct {
				name string
				turn r3.Transform
				by   r3.Vec
				hit  bool
			}{
				{"seated", r3.Identity(), r3.Vec{}, false}, {"pulled by the band", r3.Identity(), r3.Vec{X: 0.1}, true},
				{"pushed aside", r3.Identity(), r3.Vec{Y: 0.1}, true}, {"pushed down", r3.Identity(), r3.Vec{Z: -0.1}, true},
				{"tipped by the band", tip, r3.Vec{Z: 0.15}, true}, {"lifted out", r3.Identity(), r3.Vec{Z: bladeSlot + 0.1}, false},
			} {
				place, err := m.turn.Then(shiftBy(c.x+m.by.X, c.y+m.by.Y, c.z+pressGap+m.by.Z))
				require.NoError(t, err, m.name)
				moved, err := decad.Copy(pin).Place(decad.CopyTransform{Transform: place}).Do(t.Context())
				require.NoError(t, err, m.name)
				hit, err := p.overlaps(t.Context(), moved, host)
				require.NoError(t, err, m.name)
				require.Equal(t, m.hit, hit, m.name)
			}
		})
	}
}

// Two bands of 1.1 mm lie one above the other on the straight shafts of both pins.
func TestTwoReturnBandsFitOnBothPins(t *testing.T) {
	low, high := max(wallTop+pressGap+bandPinLow, leverShaft), min(wallTop+pressGap+bandPinHigh, leverZ-pinRoot)
	require.GreaterOrEqual(t, high-low, 2*1.1+0.3)
}
