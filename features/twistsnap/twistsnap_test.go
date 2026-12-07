package twistsnap_test

// CI: isolated-tests

import (
	"fmt"
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/features/twistsnap"
	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestDemo(t *testing.T) {
	doc := decad.New()
	demo, err := twistsnap.BuildDemo(t.Context(), doc, twistsnap.DefaultParams())
	require.NoError(t, err)
	require.Equal(t, 2, len(doc.Bodies()))
	require.NoError(t, doc.VerifyContainers().Err())
	require.Equal(t, 14, len(demo.Sketches))
	for i, sk := range demo.Sketches {
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), sk), "sketch %d", i)
	}
	for _, part := range []struct {
		body       *decad.Body
		name       string
		zLow, zTop float64
	}{
		{demo.Receiver, twistsnap.ReceiversContainerName, -4, 10.5},
		{demo.Rotor, twistsnap.RotorsContainerName, -2, 15},
	} {
		require.True(t, part.body.IsSolid(), "%s", part.name)
		require.Equal(t, 1, len(part.body.Lumps()), "%s", part.name)
		container, err := doc.ContainerOf(part.body)
		require.NoError(t, err)
		require.Equal(t, part.name, container.Name())
		bounds, err := part.body.Bounds()
		require.NoError(t, err)
		require.InDelta(t, part.zLow, bounds.Min.Z, bounds.Bound.Base()+1e-6, "%s minimum Z", part.name)
		require.InDelta(t, part.zTop, bounds.Max.Z, bounds.Bound.Base()+1e-6, "%s maximum Z", part.name)
	}
}

func TestParamsRejectInvalidDimensions(t *testing.T) {
	for _, p := range []twistsnap.Params{
		{}, {Scale: .99, SnapInterference: .35}, {Scale: 1.26, SnapInterference: .35},
		{Scale: 1, SnapInterference: .24}, {Scale: 1, SnapInterference: .41},
		{Scale: math.Inf(1), SnapInterference: .35}, {Scale: 1, SnapInterference: math.NaN()},
	} {
		require.Error(t, p.Validate(), "%+v", p)
	}
}

func TestPrintSections(t *testing.T) {
	for _, p := range []twistsnap.Params{
		twistsnap.DefaultParams(), {Scale: 1.25, SnapInterference: .40},
	} {
		t.Run(fmt.Sprintf("scale-%g", p.Scale), func(t *testing.T) {
			demo, err := twistsnap.BuildDemo(t.Context(), decad.New(), p)
			require.NoError(t, err)
			for _, part := range []struct {
				name string
				body *decad.Body
			}{{"receiver", demo.Receiver}, {"rotor", demo.Rotor}} {
				heights, err := cornercheck.MidHeights(part.body, jointAxis)
				require.NoError(t, err)
				require.NotEmpty(t, heights, "%s has no print sections", part.name)
				for _, height := range heights {
					findings, err := cornercheck.Section(t.Context(), part.body, jointAxis, height)
					require.NoError(t, err, "%s at Z=%g", part.name, height)
					if len(findings) != 0 {
						first := findings[0]
						t.Fatalf("%s at Z=%g has %d findings. First is %s at %v with %.1f° turn.",
							part.name, height, len(findings), first.Kind, first.At, first.Turn)
					}
				}
			}
		})
	}
}

func TestTwistSnapMotion(t *testing.T) {
	for _, p := range []twistsnap.Params{
		twistsnap.DefaultParams(), {Scale: 1, SnapInterference: .25}, {Scale: 1.25, SnapInterference: .40},
	} {
		t.Run(fmt.Sprintf("scale-%g-interference-%g", p.Scale, p.SnapInterference), func(t *testing.T) {
			doc := decad.New()
			demo, err := twistsnap.BuildDemo(t.Context(), doc, p)
			require.NoError(t, err)
			receiver := gapMesh(t, checkedMesh(t, demo.Receiver), 0)
			rotorMesh := checkedMesh(t, demo.Rotor)
			locked := gapMesh(t, rotorMesh, 0)
			var rotated meshgap.RotationBuffer
			requireGap(t, locked, receiver, .35, "locked")
			requireGap(t, turnMesh(t, locked, &rotated, -twistsnap.LockAngle), receiver, .35, "seated entry")

			// The final lift clears the receiver's top. Each sample's gap exceeds half the spacing,
			// so the translated rotor cannot touch between the samples.
			for step := 1; step <= 26; step++ {
				lift := float64(step) * .5 * p.Scale
				entry := turnMesh(t, gapMesh(t, rotorMesh, lift), &rotated, -twistsnap.LockAngle)
				requireGap(t, entry, receiver, .25*p.Scale, fmt.Sprintf("entry lifted %.3f mm", lift))
			}

			history := doc.OperationHistory()
			receiverWithoutCam, cam := unionInputs(t, history, demo.Receiver)
			lock, err := history.Producer(demo.Rotor)
			require.NoError(t, err)
			require.Equal(t, decad.OperationTransform, lock.Kind())
			lockInputs := lock.Inputs()
			require.Equal(t, 1, len(lockInputs))
			rotorWithoutSpring, _ := unionInputs(t, history, lockInputs[0].Body)
			fixedWithoutCam := gapMesh(t, checkedMesh(t, receiverWithoutCam), 0)
			camOnly := gapMesh(t, checkedMesh(t, cam), 0)
			rigidRotor := gapMesh(t, checkedMesh(t, rotorWithoutSpring), 0)
			var rigidRotation meshgap.RotationBuffer

			// A radius below 32 mm times half a degree is under 0.28 mm before scaling. The
			// certified gaps below cover the intervals between samples as well as the poses.
			for angle := 0; angle <= twistsnap.LockAngle; angle++ {
				turned := turnMesh(t, locked, &rotated, float64(angle-twistsnap.LockAngle))
				pose := fmt.Sprintf("turn at %d degrees", angle)
				if angle <= 68 || angle >= 88 {
					requireGap(t, turned, receiver, .30*p.Scale, pose)
					continue
				}
				requireGap(t, turned, fixedWithoutCam, .30*p.Scale, pose+" against receiver without cam")
				rigid := turnMesh(t, rigidRotor, &rigidRotation, float64(angle))
				requireGap(t, rigid, camOnly, .30*p.Scale, pose+" against cam without spring")
			}

			// The claims below are proven overlaps, not points located inside both parts. LocatePoint
			// cannot decide such points here: the cam's Union takes a gap-shifted retry, so the receiver
			// reads only through its mesh; the demo rotor is a Transform result, which reads the same way;
			// and the exact prism route does not read the flange's sketch-solved arcs. ContactPair proves
			// each overlap, and gaps to every other receiver piece pin it to its feature.
			//
			// The spring pad is inside the cam at peak interference in the rigid CAD pose. The gaps above at
			// 78 degrees clear the receiver without the cam and the rotor without the spring from the cam, so
			// this overlap is the spring's with the cam. Elastic deflection removes it during actual turning.
			requireOverlap(t, doc, demo.Receiver, demo.Rotor, p.Scale, 78, 0, "peak snap")

			pieces := readReceiverPieces(t, history, demo.Receiver)
			margin := .05 * p.Scale
			var posed meshgap.RotationBuffer
			requireOnly := func(angle, lift float64, pose string, others ...meshgap.Mesh) {
				t.Helper()
				rotor := turnMesh(t, gapMesh(t, rotorMesh, lift*p.Scale), &posed, angle-twistsnap.LockAngle)
				requireGap(t, rotor, pieces.base, margin, pose+" against the seat-cut base")
				requireGap(t, rotor, pieces.cam, margin, pose+" against the cam")
				for i, other := range others {
					requireGap(t, rotor, other, margin, fmt.Sprintf("%s against other feature %d", pose, i))
				}
			}
			requireOnly(90, .75, "locked axial withdrawal", append(pieces.entryStops[:], pieces.lockStops[:]...)...)
			requireOnly(-3, 0, "entry overtravel", append(pieces.keepers[:], pieces.lockStops[:]...)...)
			requireOnly(93, 0, "lock overtravel", append(pieces.keepers[:], pieces.entryStops[:]...)...)
			// Each half receiver holds only its own side's keeper, entry stop and lock stop, so an overlap
			// with it is that side's feature.
			for _, side := range []float64{1, -1} {
				alongY := halfReceiver(t, doc, demo.Receiver, r3.Vec{Y: side})
				alongX := halfReceiver(t, doc, demo.Receiver, r3.Vec{X: side})
				name := fmt.Sprintf(" on the %+g side", side)
				requireOverlap(t, doc, alongY, demo.Rotor, p.Scale, 90, .75, "locked axial withdrawal"+name)
				requireOverlap(t, doc, alongX, demo.Rotor, p.Scale, -3, 0, "entry overtravel"+name)
				requireOverlap(t, doc, alongY, demo.Rotor, p.Scale, 93, 0, "lock overtravel"+name)
			}
		})
	}
}
