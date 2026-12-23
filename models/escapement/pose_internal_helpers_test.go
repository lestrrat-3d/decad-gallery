package escapement

import (
	"sync"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// localMovement holds the default movement's bodies in their local frames (before any pose) and their meshes.
type localMovement struct {
	g      Geometry
	m      *Movement
	meshes map[string]*decad.Mesh
	err    error
}

var (
	localOnce sync.Once
	local     localMovement
)

func localParts(t *testing.T) *localMovement {
	t.Helper()
	localOnce.Do(func() {
		g, err := Layout(DefaultParams())
		if err != nil {
			local.err = err
			return
		}
		b := newBuilder(t.Context(), NewDocument(), g)
		m := &Movement{}
		if err := b.buildAll(m); err != nil {
			local.err = err
			return
		}
		m.Sketches = b.sketches
		local = localMovement{g: g, m: m, meshes: map[string]*decad.Mesh{}}
		for _, s := range m.slots() {
			mesh, err := tessellate(t, *s.dst)
			if err != nil {
				local.err = err
				return
			}
			local.meshes[s.name] = mesh
		}
	})
	require.NoError(t, local.err)
	return &local
}

func tessellate(t *testing.T, body *decad.Body) (*decad.Mesh, error) {
	t.Helper()
	var mesh *decad.Mesh
	var err error
	require.NoError(t, heldcheck.Run(t.Context(), body))
	for _, tol := range []float64{0.02, 0.03, 0.05} {
		mesh, err = body.Tessellate(t.Context(), units.Millimeters(tol), decad.WithVerification(decad.VerifyAll))
		if err == nil {
			return mesh, nil
		}
	}
	return nil, err
}

// posedSurface applies the movement's pose to the prepared local surface.
func posedSurface(t *testing.T, surface *decad.MeshSurface, pose bodyPose) (*decad.MeshSurface, error) {
	t.Helper()
	about := r3.NewVec(pose.about.X, pose.about.Y, 0)
	angle := units.Radians(pose.angle)
	if !pose.local {
		if pose.angle == 0 {
			return surface, nil
		}
		turn, err := r3.RotationAround(about, zAxis, angle)
		if err != nil {
			return nil, err
		}
		return surface.Transformed(t.Context(), turn)
	}
	turn, err := r3.Rotation(zAxis, angle)
	if err != nil {
		return nil, err
	}
	move, err := r3.Translation(about)
	if err != nil {
		return nil, err
	}
	transform, err := turn.Then(move)
	if err != nil {
		return nil, err
	}
	return surface.Transformed(t.Context(), transform)
}

// posedLoops returns the outline loops of body name at height z, posed.
func (l *localMovement) posedLoops(t *testing.T, name string, z float64, pose bodyPose) [][]Pt {
	t.Helper()
	body := *l.slotByName(name)
	o := sectionAt(t, body, z)
	var out [][]Pt
	for _, lp := range loopsBy(o) {
		poly := make([]Pt, len(lp))
		for i, p := range lp {
			if pose.local {
				poly[i] = p.Rot(pose.angle).Add(pose.about)
			} else {
				poly[i] = pose.about.Add(p.Sub(pose.about).Rot(pose.angle))
			}
		}
		out = append(out, poly)
	}
	return out
}

func (l *localMovement) slotByName(name string) **decad.Body {
	for _, s := range l.m.slots() {
		if s.name == name {
			return s.dst
		}
	}
	panic("unknown body " + name)
}

// touching lists the pairs of bodies that touch by design: a shaft turning in a bearing bore (no clearance), the
// pillar tops on the front plate, a bolt head on its pocket floor, a bolt in its nut, and the suspension pin's shoulder
// on the front plate.
func touching(a, b string) bool {
	pairs := [][2]string{
		{EscapeArborName, BackEscapeBearingName}, {EscapeArborName, FrontEscapeBearingName},
		{PalletArborName, BackPalletBearingName}, {PalletArborName, FrontPalletBearingName},
		{GreatWheelArborName, BackGreatWheelBearingName}, {GreatWheelArborName, FrontGreatWheelBearingName},
		{SuspensionPinName, PendulumBearingName}, {SuspensionPinName, FrontPlateName},
		{BackPlateName, FrontPlateName},
		{CrutchCollarName, PalletArborName}, {CrutchCollarName, CrutchName},
		{KnobCollarName, GreatWheelArborName}, {KnobCollarName, WindingKnobName},
	}
	// A 605ZZ in its 0.05 mm seat and a press-fit part on its arbor leave a gap below what a 0.02 mm mesh can prove, so
	// TestFits measures those by section. The mainspring's mesh bound is wide, so its 0.25 mm fits are measured in TestSpringFits.
	for _, bearing := range []string{BackEscapeBearingName, BackPalletBearingName, BackGreatWheelBearingName} {
		pairs = append(pairs, [2]string{bearing, BackPlateName})
	}
	for _, bearing := range []string{FrontEscapeBearingName, FrontPalletBearingName, FrontGreatWheelBearingName} {
		pairs = append(pairs, [2]string{bearing, FrontPlateName})
	}
	pairs = append(pairs, [2]string{PendulumBearingName, PendulumName}, [2]string{EscapeWheelName, EscapeArborName},
		[2]string{AnchorName, PalletArborName}, [2]string{CrutchName, PalletArborName},
		[2]string{PawlCarrierName, GreatWheelArborName}, [2]string{SpringRetainerName, GreatWheelArborName},
		[2]string{WindingKnobName, GreatWheelArborName},
		[2]string{SuspensionCapName, SuspensionPinName}, [2]string{SpringAnchorPinName, FrontPlateName},
		[2]string{MainspringName, GreatWheelArborName}, [2]string{MainspringName, PawlCarrierName},
		[2]string{MainspringName, SpringRetainerName}, [2]string{MainspringName, SpringAnchorPinName})
	for i := 0; i < 4; i++ {
		pairs = append(pairs, [2]string{BoltName(i), FrontPlateName}, [2]string{BoltName(i), NutName(i)})
	}
	for _, p := range pairs {
		if (a == p[0] && b == p[1]) || (a == p[1] && b == p[0]) {
			return true
		}
	}
	return false
}

// byOutline lists the pairs that move against one another closely enough that the checks use their outlines.
func byOutline(a, b string) bool {
	set := map[[2]string]struct{}{
		{EscapeWheelName, AnchorName}: {}, {EscapeWheelName, GreatWheelName}: {}, {GreatWheelName, PawlCarrierName}: {},
	}
	_, ok := set[[2]string{a, b}]
	_, ok2 := set[[2]string{b, a}]
	return ok || ok2
}
