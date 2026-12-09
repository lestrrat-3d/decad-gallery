package planetarygearbox_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/planetarygearbox"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

var helicalBuild, helicalTwoStageBuild, steepHelicalBuild sharedBuild

// helicalAngle is the helix angle of the helical test gearboxes, 15°.
const helicalAngle = 15 * math.Pi / 180

// helicalParams are the default parameters with 15° helical teeth: a right-hand sun, left-hand planets and ring.
func helicalParams() planetarygearbox.Params {
	p := planetarygearbox.DefaultParams()
	p.HelixAngle = helicalAngle
	return p
}

func helicalGearbox(t *testing.T) (*decad.Document, planetarygearbox.Gearbox) {
	t.Helper()
	return helicalBuild.get(t, helicalParams())
}

func helicalTwoStageParams() planetarygearbox.Params {
	p := helicalParams()
	p.Stages = 2
	return p
}

func helicalTwoStageGearbox(t *testing.T) (*decad.Document, planetarygearbox.Gearbox) {
	t.Helper()
	return helicalTwoStageBuild.get(t, helicalTwoStageParams())
}

// moved returns a copy of body moved as name moves for the carrier angle, with the gearbox driven by its last carrier.
func moved(t *testing.T, m *planetarygearbox.Motion, name string, body *decad.Body, carrier float64) *decad.Body {
	t.Helper()
	xf, _, err := m.Transform(name, carrier)
	require.NoError(t, err, name)
	out, err := decad.Copy(body).Place(decad.CopyTransform{Transform: xf}).Do(t.Context())
	require.NoError(t, err, name)
	return out
}

// requireHelicalMesh turns the carrier of box (built with p) through samples equal steps of a full turn and checks
// that every planet of stage k keeps clear of its sun and of the ring in sections near both faces and at mid-height.
// A helical tooth leans along the axis, so one section alone would not show an overlap away from it.
func requireHelicalMesh(t *testing.T, box planetarygearbox.Gearbox, p planetarygearbox.Params, k, samples int) {
	t.Helper()
	m, err := planetarygearbox.NewMotion(p, planetarygearbox.CarrierDriven)
	require.NoError(t, err)
	base := float64(k) * (p.GearThickness + p.CarrierThickness + 2*p.StageGap)
	heights := []float64{base + 0.5, base + p.GearThickness/2, base + p.GearThickness - 0.5}
	stage := box.Stages[k]
	section := func(body *decad.Body, z float64) decad.SectionOutline {
		plane, err := r3.NewFrame(r3.NewVec(0, 0, z), r3.NewVec(1, 0, 0), r3.NewVec(0, 1, 0))
		require.NoError(t, err)
		return sectionOutline(t, body, plane)
	}
	ring := make([]decad.SectionOutline, len(heights))
	for h, z := range heights {
		ring[h] = section(box.Ring, z)
	}
	clear := func(a, b decad.SectionOutline, what string) {
		c, err := a.Clearance(b)
		require.NoError(t, err, what)
		require.False(t, c.Overlaps, what)
		require.GreaterOrEqual(t, c.Lower().Base(), 0.0, "%s: gap %v mm", what, c.Distance.Value.Base())
	}
	for s := range samples {
		carrier := 2 * math.Pi * float64(s) / float64(samples)
		sun := moved(t, m, planetarygearbox.SunName(k), stage.Sun, carrier)
		planets := make([]*decad.Body, len(stage.Planets))
		for i, planet := range stage.Planets {
			planets[i] = moved(t, m, planetarygearbox.PlanetName(k, i), planet, carrier)
		}
		for h, z := range heights {
			sunSection := section(sun, z)
			for i, planet := range planets {
				planetSection := section(planet, z)
				clear(planetSection, sunSection, fmt.Sprintf("carrier %.3f rad, z %v: planet %d and sun", carrier, z, i))
				clear(planetSection, ring[h], fmt.Sprintf("carrier %.3f rad, z %v: planet %d and ring", carrier, z, i))
			}
		}
	}
}

// steepHelicalParams are the default parameters at the largest helix angle, 30°.
func steepHelicalParams() planetarygearbox.Params {
	p := planetarygearbox.DefaultParams()
	p.HelixAngle = math.Pi / 6
	return p
}

func steepHelicalGearbox(t *testing.T) (*decad.Document, planetarygearbox.Gearbox) {
	t.Helper()
	return steepHelicalBuild.get(t, steepHelicalParams())
}

// requireFaceTipRootClearance checks the ring root to planet tip clearance of the first planet, as built, in sections
// just inside both faces of the first stage, where the lofted ring roots sink most below the spur root circle.
func requireFaceTipRootClearance(t *testing.T, box planetarygearbox.Gearbox, p planetarygearbox.Params) {
	t.Helper()
	orbit := p.Module * float64(p.SunTeeth+p.PlanetTeeth) / 2
	minimum := minimumGearRootClearance(p.Module)
	for _, z := range []float64{0.05, p.GearThickness - 0.05} {
		ring := sectionRadialSpan(t, box.Ring, r3.Vec{}, z, p.Module*float64(p.RingTeeth)/2)
		planet := sectionRadialSpan(t, box.Stages[0].Planets[0], r3.NewVec(orbit, 0, 0), z, 0)
		measured := (ring.max - ring.bound) - orbit - (planet.max + planet.bound)
		t.Logf("z %v: ring root %.4f, planet tip %.4f, bounds %.4f and %.4f, clearance %.4f", z, ring.max,
			planet.max, ring.bound, planet.bound, measured)
		require.GreaterOrEqual(t, measured, minimum, "ring root to planet tip at z %v", z)
	}
}
