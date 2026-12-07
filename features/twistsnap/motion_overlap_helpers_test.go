package twistsnap_test

import (
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/features/twistsnap"
	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// receiverPieces are the receiver's seat-cut base and each feature its Unions added, read from the history.
// Index 0 of a pair is the feature in the original layout, and index 1 its half-turn repeat.
type receiverPieces struct {
	base, cam                      meshgap.Mesh
	keepers, entryStops, lockStops [2]meshgap.Mesh
}

func readReceiverPieces(t *testing.T, history *decad.OperationHistory, receiver *decad.Body) receiverPieces {
	t.Helper()
	var tools []*decad.Body
	body := receiver
	for range 7 {
		prev, tool := unionInputs(t, history, body)
		tools, body = append(tools, tool), prev
	}
	cut, err := history.Producer(body)
	require.NoError(t, err)
	require.Equal(t, decad.OperationCut, cut.Kind(), "the receiver's first feature is the pilot seat cut")
	mesh := func(b *decad.Body) meshgap.Mesh { return gapMesh(t, checkedMesh(t, b), 0) }
	// Apply unites the keeper, entry stop and lock stop of each layout in turn, then the cam.
	return receiverPieces{
		base: mesh(body), cam: mesh(tools[0]),
		lockStops:  [2]meshgap.Mesh{mesh(tools[4]), mesh(tools[1])},
		entryStops: [2]meshgap.Mesh{mesh(tools[5]), mesh(tools[2])},
		keepers:    [2]meshgap.Mesh{mesh(tools[6]), mesh(tools[3])},
	}
}

// halfReceiver is a live copy of the receiver with the half on the negative side of dir (+X, −X, +Y or −Y)
// cut away, so a pair query against it reads one side of the joint.
func halfReceiver(t *testing.T, doc *decad.Document, receiver *decad.Body, dir r3.Vec) *decad.Body {
	t.Helper()
	half, err := decad.Copy(receiver).Do(t.Context())
	require.NoError(t, err)
	frame, err := r3.NewFrame(r3.Vec{Z: -10}, dir.Scale(-1), jointAxis.Cross(dir.Scale(-1)))
	require.NoError(t, err)
	world := sketch.NewWorld()
	plane, err := world.CreatePlaneFromFrame(frame)
	require.NoError(t, err)
	sk, err := world.CreateSketch(plane)
	require.NoError(t, err)
	corner := sk.CreateRectangle(0, -60, 60, 60)
	sk.Fix(corner.A)
	_, err = sk.Solve(t.Context())
	require.NoError(t, err)
	box, err := decad.Extrude(doc, sk, sk.Profiles()[0], decad.Distance{D: units.Millimeters(40), Dir: decad.Along}).Do(t.Context())
	require.NoError(t, err)
	container, err := doc.ContainerOf(half)
	require.NoError(t, err)
	require.NoError(t, container.AddBody(box))
	half, err = decad.Cut(half, box).Do(t.Context())
	require.NoError(t, err)
	return half
}

// requireOverlap proves that the receiver part and the rotor share interior with the rotor turned to angle and
// lifted by lift, both before scaling. ContactPair charges each held mesh's boundary bound and reports overlap only
// beyond it.
func requireOverlap(t *testing.T, doc *decad.Document, receiver, lockedRotor *decad.Body, scale, angle, lift float64, pose string) {
	t.Helper()
	turn, err := r3.Rotation(jointAxis, units.Degrees(angle-twistsnap.LockAngle))
	require.NoError(t, err)
	up, err := r3.Translation(jointAxis.Scale(lift * scale))
	require.NoError(t, err)
	at, err := turn.Then(up)
	require.NoError(t, err)
	report, err := doc.ContactPair(t.Context(), receiver, lockedRotor, r3.Identity(), at, decad.ContactRequest{
		PointResolution: units.Millimeters(.05), NormalResolution: units.Degrees(5), HeldChord: units.Millimeters(.02),
	})
	require.NoError(t, err, "%s", pose)
	require.Equal(t, decad.ContactOverlapping, report.Relation, "%s: reason %v", pose, report.Reason)
}
