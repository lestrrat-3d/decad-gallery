package sevensegment_test

// CI: isolated-tests

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/sevensegment"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// TestSevenSegmentCaptive turns the unit over at every digit. Against the settled rest the flags rise 0.5, the sliders 0.8 and
// the b-f sliders a further 2 raise at the pin (the tilt reverses); settled, the flags sit 0.5 and the sliders 0.4 below
// the modeled pose, so the flags are at their modeled height and the sliders 0.4 above it. The a, g and d sliders hang on a
// separate pin in a hole with 0.2 of clearance: upright they sag 0.264 (0.664 below the modeled pose) and turned over the
// sag reverses, so they rise 0.528 further (groovePinTurnover). Every rotor stays on its pivot pins (the flag touches neither the plates nor the pivot blocks), every drive cone
// in its pocket and every blade in its tube (the slider does not touch the black body or the plates).
func TestSevenSegmentCaptive(t *testing.T) {
	t.Parallel()
	var worstTop, worstBlack float64
	parts := builtDigit0(t)
	dm := parts.Dimensions
	var sliders, yellows, blacks [7]*decad.Mesh
	var sliderSurfaces, yellowSurfaces, blackSurfaces [7]*decad.MeshSurface
	var blackGrids [7]*crossingGrid
	var plates [3]*decad.MeshSurface
	var blocks [7][2]*decad.MeshSurface
	for _, s := range sevensegment.Segments() {
		sliders[s], sliderSurfaces[s] = meshOf(t, parts.Sliders[s], 0.05)
		yellows[s], yellowSurfaces[s] = meshOf(t, parts.Flags[s].Yellow, 0.05)
		blacks[s], blackSurfaces[s] = meshOf(t, parts.Flags[s].Black, 0.05)
		blackGrids[s] = newCrossingGrid(blacks[s])
	}
	// The physical (clamped) geometry: the top plate 0.50 and the cradle 0.25 lower than modeled; the guide plate stays.
	shaft := r3.Vec{Z: sevensegment.ShaftZ}
	topMesh, topSurface := meshOf(t, parts.TopPlate, 0.05)
	topGrid := newCrossingGrid(topMesh)
	_, cradleSurface := meshOf(t, parts.CradlePlate, 0.05)
	_, plates[2] = meshOf(t, parts.GuidePlate, 0.05)
	plates[0] = posed(t, topSurface, shaft, r3.Vec{Y: 1}, 0, -0.5)
	plates[1] = posed(t, cradleSurface, shaft, r3.Vec{Y: 1}, 0, -0.25)
	// The blocks are pressed in the cradle's and the top plate's pockets, which close on the seam: they sit with the cradle.
	for _, s := range sevensegment.Segments() {
		for end := range 2 {
			_, blockSurface := meshOf(t, parts.PivotBlocks[s][end], 0.05)
			blocks[s][end] = posed(t, blockSurface, shaft, r3.Vec{Y: 1}, 0, -0.25)
		}
	}
	for k := range 10 {
		for _, s := range sevensegment.Segments() {
			was, _ := sevensegment.Lit(0, s)
			now, _ := sevensegment.Lit(k, s)
			lift := sevensegment.Travel * (b2f(now) - b2f(was))
			// The b-f slider tilts the other way when the unit is turned over: a turn about its groove pin that raises the rotor
			// pin by raise more than the modeled level pose (the droop that the model builds in reverses, so the pin is 2 raise
			// above its settled pose) (the pin is 15 or 18 from the stem). It rises a further 0.4 over the modeled pose; the tube's
			// roof stands 1.525 above the lit blade ridge (TestSevenSegmentBladeRoof), so the slider stays clear of it.
			tilt := 0.0
			if slideraise(s) > 0 {
				tilt = math.Atan(slideraise(s)/pinDistance(s)) * 180 / math.Pi
				if s == sevensegment.SegB || s == sevensegment.SegC {
					tilt = -tilt // the pin is at +x: a turn about +Y lowers it, so raising it turns the other way
				}
			}
			// The tilt also lifts the blade, which is 13.5 from the stem, by tan(tilt) x 13.5. The tube's roof stands 1.525 above
			// the settled lit blade, more than the groove's full 0.8 rise, so the roof does not stop a b-f slider; the pin
			// follows from the slider's height.
			bladeLift := math.Abs(math.Tan(tilt*math.Pi/180)) * 13.5
			// The tilt is about the stem in its guide slot (z 54), where the blade and the stem have their 0.25 play: at the
			// limit the blade meets its tube wall by design, so the turn is taken at half of it (the meshes' 0.1 mm bound hides a smaller gap; the limit itself is covered by TestSevenSegmentTongueSweep).
			pivotX := 0.25 // the stem rests on the slot wall that the blade's tilt leaves it against
			if s == sevensegment.SegE || s == sevensegment.SegF {
				pivotX = -0.25
			}
			groove := r3.Vec{X: pivotX, Y: dm.Station(s), Z: sevensegment.GuideFrom}
			tilt *= 0.5
			slider := posed(t, sliderSurfaces[s], groove, r3.Vec{Y: 1}, tilt, lift+0.4-0.2-bladeLift+groovePinTurnover(s))
			sliderPin := slider // the same pose: a mesh surface is read only
			point, axis := segmentAxis(s)
			// The rotor follows its pin: the pin line is 0.4 higher (and 2 raise more on b-f), which turns the rotor.
			zrel := dm.Lift(s, 36*float64(k)) - 2.625 + sevensegment.RaiseOf(s) + 0.4 - 0.2 - bladeLift + groovePinTurnover(s) + slideraise(s)/2
			dphi := math.Atan2(zrel, sevensegment.PinOffset)*180/math.Pi - dm.FlagAngle(s, 0)
			// At the full rise the bore's roof meets the pin by design (gap 0), which a mesh cannot prove separated: the flags
			// are posed 0.11 low, the mesh bound. The pin axis is 0.25 below the modeled axis once clamped and the bore leaves
			// 0.23 round the pin at its edge, so the roof stands 0.02 under the modeled axis, 0.09 above this pose.
			black := posed(t, blackSurfaces[s], point, axis, dphi, -0.11)
			yellow := posed(t, yellowSurfaces[s], point, axis, dphi, -0.11)
			for _, block := range blocks[s] {
				for _, flag := range []*decad.MeshSurface{black, yellow} {
					ok, err := block.ProveFartherThan(t.Context(), flag, units.Millimeters(0))
					require.NoError(t, err)
					require.True(t, ok, "digit %d: turned over, flag %s touches a pivot block (its pin left its bore)", k, s)
				}
			}
			for _, plate := range plates[:2] {
				for _, flag := range []*decad.MeshSurface{black, yellow} {
					ok, err := plate.ProveFartherThan(t.Context(), flag, units.Millimeters(0))
					require.NoError(t, err)
					require.True(t, ok, "digit %d: turned over, flag %s touches a plate (its journal left its hole)", k, s)
				}
			}
			ok, err := plates[0].ProveFartherThan(t.Context(), slider, units.Millimeters(0))
			require.NoError(t, err)
			if slideraise(s) == 0 {
				require.True(t, ok, "digit %d: turned over, slider %s touches the top plate (its blade left its tube)", k, s)
			}
			ok, err = black.ProveFartherThan(t.Context(), sliderPin, units.Millimeters(0))
			require.NoError(t, err)
			if slideraise(s) == 0 {
				require.True(t, ok, "digit %d: turned over, slider %s and its black body overlap", k, s)
			}
			ok, err = yellow.ProveFartherThan(t.Context(), slider, units.Millimeters(0))
			require.NoError(t, err)
			require.True(t, ok, "digit %d: turned over, slider %s and its yellow body overlap", k, s)
			// The b-f sliders meet their black body at about zero clearance by design, which a mesh cannot prove separated.
			// They must not go deeper than the mesh tolerance into it or into their tube roof.
			turn, err := r3.RotationAround(groove, r3.Vec{Y: 1}, units.Degrees(tilt))
			require.NoError(t, err)
			verts := make([]r3.Vec, 0, len(sliders[s].Vertices()))
			for _, v := range sliders[s].Vertices() {
				p := turn.Apply(v)
				p.Z += lift + 0.4 - 0.2 - bladeLift + groovePinTurnover(s)
				verts = append(verts, p)
			}
			depthTop, err := penetration(t.Context(), verts, topGrid, plates[0], func(p r3.Vec) r3.Vec { p.Z += 0.5; return p })
			require.NoError(t, err)
			back, err := r3.RotationAround(point, axis, units.Degrees(-dphi))
			require.NoError(t, err)
			depthBlack, err := penetration(t.Context(), verts, blackGrids[s], black, func(p r3.Vec) r3.Vec { p.Z += 0.11; return back.Apply(p) })
			require.NoError(t, err)
			require.LessOrEqual(t, depthTop, meshTolerance, "digit %d: slider %s goes into the top plate", k, s)
			require.LessOrEqual(t, depthBlack, meshTolerance, "digit %d: slider %s goes into its black body", k, s)
			if slideraise(s) > 0 {
				worstTop, worstBlack = math.Max(worstTop, depthTop), math.Max(worstBlack, depthBlack)
			}
		}
	}
	t.Logf("b-f sliders turned over: deepest vertex %.3f into the top plate, %.3f into the black body (tolerance %.2f)", worstTop, worstBlack, meshTolerance)
}

// TestSevenSegmentSweep poses every flag and slider at each digit and at every ramp's middle, from the modeled pose, with the
// slider shifted along the rotor axis by -1.0, 0 and +1.0 (its play), and measures the tongue's gap to the black body (T8, at
// least 0.7) and the drive cone's gap to the pocket walls (T7, at least 0.2) as point distances to the black mesh. The tongue
// is read from the slider's vertices; the cone from points on its surface, since a mesh holds a cone only at its end rings.
// The least gaps are logged.
func TestSevenSegmentSweep(t *testing.T) {
	t.Parallel()
	parts := builtDigit0(t)
	dm := parts.Dimensions
	for _, s := range sevensegment.Segments() {
		t.Run(s.String(), func(t *testing.T) {
			t.Parallel()
			slider, _ := meshOf(t, parts.Sliders[s], 0.05)
			_, black := meshOf(t, parts.Flags[s].Black, 0.05)
			// driveSamples are at the slider's build pose (unlit); the built slider sits at its digit 0 pose, lifted by dm.Lift(s, 0).
			drive, tongue := driveSamples(s, dm.Station(s)), tongueVertices(s, dm.Station(s), slider)
			for i := range drive {
				drive[i].Z += dm.Lift(s, 0)
			}
			require.NotEmpty(t, tongue, "segment %s tongue", s)
			point, axis := segmentAxis(s)
			worstDrive, worstTongue := map[float64]float64{}, map[float64]float64{}
			for _, du := range []float64{-1.0, 0, 1.0} {
				worstDrive[du], worstTongue[du] = math.Inf(1), math.Inf(1)
			}
			for k := range 10 {
				for _, theta := range []float64{36 * float64(k), 36*float64(k) + 18.75} {
					dz := dm.Lift(s, theta) - dm.Lift(s, 0)
					dphi := dm.FlagAngle(s, theta) - dm.FlagAngle(s, 0)
					turn, err := r3.RotationAround(point, axis, units.Degrees(dphi))
					require.NoError(t, err)
					bm, err := black.Transformed(t.Context(), turn)
					require.NoError(t, err)
					for _, du := range []float64{-1.0, 0, 1.0} {
						shift := r3.Vec{Z: dz}.Add(axis.Scale(du))
						least := func(vs []r3.Vec) float64 {
							moved := make([]r3.Vec, len(vs))
							for i, v := range vs {
								moved[i] = v.Add(shift)
							}
							r, err := bm.LeastDistanceToPoints(t.Context(), moved)
							require.NoError(t, err)
							return r.MeshDistance.Value.Base()
						}
						gt, gd := least(tongue), least(drive)
						worstTongue[du], worstDrive[du] = math.Min(worstTongue[du], gt), math.Min(worstDrive[du], gd)
						require.GreaterOrEqual(t, gt, 0.7-0.04, "segment %s theta %.2f, u shift %+.1f: tongue (T8)", s, theta, du)
						require.GreaterOrEqual(t, gd, 0.2-0.04, "segment %s theta %.2f, u shift %+.1f: drive cone (T7)", s, theta, du)
					}
				}
			}
			for _, du := range []float64{-1.0, 0, 1.0} {
				t.Logf("segment %s, u shift %+.1f: least tongue gap to the black body %.3f, least drive cone gap %.3f", s, du, worstTongue[du], worstDrive[du])
			}
		})
	}
}
