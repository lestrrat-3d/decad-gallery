package swisslever

import (
	"math"
	"sync"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/heldcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
	"github.com/stretchr/testify/require"
)

// localMovement holds the default movement's bodies in their local frames (before any pose), their meshes and surfaces.
type localMovement struct {
	g      Geometry
	m      *Movement
	meshes map[string]*decad.Mesh
	// surfaces holds each mesh's surface, which posedMesh moves.
	surfaces map[string]*decad.MeshSurface
	err      error
}

var (
	localOnce sync.Once
	local     localMovement
)

// localParts builds every body in its local frame once, leaving out only what decad refuses today.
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
		local = localMovement{g: g, m: m, meshes: map[string]*decad.Mesh{}, surfaces: map[string]*decad.MeshSurface{}}
		for _, s := range m.slots() {
			mesh, err := tessellate(t, *s.dst)
			if err != nil {
				local.err = fmtErr(s.name, err)
				return
			}
			local.meshes[s.name] = mesh
			surface, err := decad.NewMeshSurface(t.Context(), mesh)
			if err != nil {
				local.err = fmtErr(s.name, err)
				return
			}
			local.surfaces[s.name] = surface
		}
	})
	require.NoError(t, local.err)
	return &local
}

type namedErr struct {
	name string
	err  error
}

func (e namedErr) Error() string { return e.name + ": " + e.err.Error() }

func (e namedErr) Unwrap() error { return e.err }

func fmtErr(name string, err error) error { return namedErr{name, err} }

// tessellate meshes body, verified, at the finest chord tolerance the body allows.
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

// turnPt applies a body pose to the XY point p.
func (pose bodyPose) turnPt(p Pt) Pt {
	if pose.local {
		return p.Rot(pose.angle).Add(pose.about)
	}
	return pose.about.Add(p.Sub(pose.about).Rot(pose.angle))
}

// posedMesh returns the surface of body name at pose.
func (l *localMovement) posedMesh(t *testing.T, name string, pose bodyPose) *decad.MeshSurface {
	t.Helper()
	surface := l.surfaces[name]
	if !pose.local && pose.angle == 0 {
		return surface
	}
	axis := r3.NewVec(0, 0, 1)
	about := r3.NewVec(pose.about.X, pose.about.Y, 0)
	var transform r3.Transform
	if pose.local {
		turn, err := r3.Rotation(axis, units.Radians(pose.angle))
		require.NoError(t, err)
		move, err := r3.Translation(about)
		require.NoError(t, err)
		transform, err = turn.Then(move)
		require.NoError(t, err)
	} else {
		var err error
		transform, err = r3.RotationAround(about, axis, units.Radians(pose.angle))
		require.NoError(t, err)
	}
	out, err := surface.Transformed(t.Context(), transform)
	require.NoError(t, err)
	return out
}

// flexedSpringMesh returns the surface of the hairspring flexed for balance angle theta (HairspringFlex).
func (l *localMovement) flexedSpringMesh(t *testing.T, theta float64) *decad.MeshSurface {
	t.Helper()
	mesh := l.meshes[HairspringName]
	vs := mesh.Vertices()
	out := make([]r3.Vec, len(vs))
	for i, v := range vs {
		p := l.g.HairspringFlex(Pt{v.X, v.Y}, theta)
		out[i] = r3.NewVec(p.X, p.Y, v.Z)
	}
	body, err := decad.NewMeshBody(t.Context(), out, mesh.Triangles())
	require.NoError(t, err)
	surface, err := decad.NewMeshBodySurface(t.Context(), body, mesh.Bound())
	require.NoError(t, err)
	return surface
}

// proveApart reports whether a and b are proven more than need mm apart. When they are not, it also returns the gap's
// lower bound for the failure message.
func proveApart(t *testing.T, a, b *decad.MeshSurface, need float64) (float64, bool) {
	t.Helper()
	apart, err := a.ProveFartherThan(t.Context(), b, units.Millimeters(need))
	require.NoError(t, err)
	if apart {
		return 0, true
	}
	d, err := a.Distance(t.Context(), b)
	require.NoError(t, err)
	return d.Lower().Base(), false
}

// flexedSpringLoops returns the hairspring's section loops at height z, flexed for balance angle theta.
func (l *localMovement) flexedSpringLoops(t *testing.T, z, theta float64) []outline {
	t.Helper()
	loops, _ := l.posedLoops(t, HairspringName, z, bodyPose{})
	for _, lp := range loops {
		for j, v := range lp {
			lp[j] = l.g.HairspringFlex(v, theta)
		}
	}
	return loops
}

// posedLoops returns the section loops of body name at height z, posed, and the section's mesh bound.
func (l *localMovement) posedLoops(t *testing.T, name string, z float64, pose bodyPose) ([]outline, float64) {
	t.Helper()
	var body *decad.Body
	for _, s := range l.m.slots() {
		if s.name == name {
			body = *s.dst
		}
	}
	require.NotNil(t, body, name)
	loops, off := sectionLoops(t, body, z)
	out := make([]outline, len(loops))
	for i, lp := range loops {
		out[i] = make(outline, len(lp))
		for j, v := range lp {
			out[i][j] = pose.turnPt(v)
		}
	}
	return out, off
}

func pairIs(a, b, x, y string) bool { return (a == x && b == y) || (a == y && b == x) }

// byDesign lists the pairs that meet by design, with a gap no mesh proves apart: a shaft in a bearing bore (no
// clearance), the pillar tops on the front plate, a bolt head on its pocket floor, a bolt in its nut, a 605ZZ in its 0.05
// seat and each press fit with 0.05 round. TestFits measures those by section, with the bound.
func byDesign(a, b string) bool {
	for _, pr := range [][2]string{
		{EscapeArborName, BackEscapeBearingName}, {EscapeArborName, FrontEscapeBearingName},
		{PalletArborName, BackPalletBearingName}, {PalletArborName, FrontPalletBearingName},
		{BalanceStaffName, BackBalanceBearingName}, {BalanceStaffName, FrontBalanceBearingName},
		{BackPlateName, FrontPlateName},
		{EscapeWheelName, EscapeArborName}, {LeverName, PalletArborName},
		{EntryStoneName, LeverName}, {ExitStoneName, LeverName},
		{SafetyRollerName, BalanceStaffName}, {RollerTableName, BalanceStaffName},
		{BalanceWheelName, BalanceStaffName}, {HairspringRetainerName, BalanceStaffName},
		{SafetyRollerName, RollerTableName}, {RollerTableName, BalanceWheelName},
		{WindingCrankName, EscapeArborName}, {CrankCollarName, EscapeArborName}, {CrankCollarName, WindingCrankName},
		{BackEscapeBearingName, BackPlateName}, {BackPalletBearingName, BackPlateName},
		{BackBalanceBearingName, BackPlateName}, {FrontEscapeBearingName, FrontPlateName},
		{FrontPalletBearingName, FrontPlateName}, {FrontBalanceBearingName, FrontPlateName},
	} {
		if pairIs(a, b, pr[0], pr[1]) {
			return true
		}
	}
	for i := 0; i < pillarCount; i++ {
		if pairIs(a, b, BoltName(i), FrontPlateName) || pairIs(a, b, BoltName(i), NutName(i)) {
			return true
		}
	}
	return bySpring(a, b)
}

// bySpring lists the hairspring's close neighbours. Its mesh bound is wide (about 0.8 mm: the section reads Approximate),
// so a mesh cannot prove a gap of a few tenths; TestFits and TestPoseNoOverlap measure these pairs by the outline's
// vertices and by height.
func bySpring(a, b string) bool {
	for _, n := range []string{FrontPlateName, BalanceStaffName, BalanceWheelName, HairspringRetainerName} {
		if pairIs(a, b, HairspringName, n) {
			return true
		}
	}
	return false
}

// springGap returns the least distance from the vertices of loops that lie between rMin and rMax from centre to the
// polygons of other. The hairspring's outline is one long loop whose Clearance bound is wide, so its fits are measured
// from its vertices, which lie on the surface; the callers add the other outline's bound to their tolerance.
func springGap(loops []outline, centre Pt, rMin, rMax float64, other []outline) float64 {
	best := math.Inf(1)
	for _, l := range loops {
		for _, v := range l {
			if d := v.Sub(centre).Len(); d < rMin || d > rMax {
				continue
			}
			for _, o := range other {
				for j := range o {
					best = math.Min(best, segDist(v, o[j], o[(j+1)%len(o)]))
				}
			}
		}
	}
	return best
}

// pillarCount is the number of pillars, each with one bolt and one nut.
const pillarCount = 4

// byOutline lists the pairs that work against one another closely enough that the checks use their outlines.
func byOutline(a, b string) bool {
	return pairIs(a, b, EscapeWheelName, EntryStoneName) || pairIs(a, b, EscapeWheelName, ExitStoneName) ||
		pairIs(a, b, RollerTableName, LeverName)
}

// nearBanking is how close to the banking angle the lever must be for its arm to read as resting on a post.
const nearBanking = 1 * deg
