package main

import (
	"context"
	"fmt"
	"math"
	"path/filepath"

	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
)

// The "Parts and names" diagrams of the cube puzzle README. Each callout points at a closed-form point of the canonical
// part (corner at (-,-,-), edge along X at y, z < 0, center on -Z, the +Z stack) computed from the model's own
// constants and Dimensions, so the points move with the parameters. The numbers and names must match the README tables.

func byName(name string) func(cubePart) bool { return func(p cubePart) bool { return p.name == name } }

func byRole(role string) func(cubePart) bool { return func(p cubePart) bool { return p.role == role } }

// cubeNamesDiagrams returns the diagrams for the default parameters' dimensions dm.
func cubeNamesDiagrams(p cubepuzzle.Params, dm cubepuzzle.Dimensions) []cubeDiagram {
	return []cubeDiagram{cornerNames(p, dm), edgeNames(p, dm), centerNames(p, dm), coreNames(dm), spiderNames(), stackNames()}
}

var c45 = math.Sqrt2 / 2

func cornerNames(p cubepuzzle.Params, dm cubepuzzle.Dimensions) cubeDiagram {
	fr, ri := p.FaceRound, p.InnerRound
	mid := (cubepuzzle.Rin + dm.Rout) / 2
	in := -cubepuzzle.CornerInner
	// The pocket centre, -19.25, and a point on the 45 degree line of an R5 inner round.
	pocket := -(cubepuzzle.HalfSize - cubepuzzle.Pitch/2 + 0.25)
	round := in - ri + ri*c45
	rin6 := cubepuzzle.Rin + .15 // just outside the foot inner face, so the point lies in the cut face
	footRound := -cubepuzzle.FootPlane - cubepuzzle.FootRound + cubepuzzle.FootRound*c45
	shown := []cubeShown{{match: byName("corner-0")}}
	return cubeDiagram{
		file: "corner.png", width: 1600, height: 820,
		names: []cubeName{
			{1, "Face round", false}, {2, "Tile pocket", false}, {3, "Block inner face", false},
			{4, "Column", false}, {5, "Foot", false}, {6, "Foot inner face", false}, {7, "Foot plane", false},
			{8, "Foot round", false}, {9, "J1 junction", false}, {10, "Inner round", false},
		},
		panels: []cubePanel{
			{
				title: "Corner piece, from outside", shown: shown, eye: r3.Vec{X: .9, Y: -.9, Z: .8},
				callouts: []cubeCallout{
					{n: 1, at: r3.Vec{X: in - fr + fr*c45, Y: -cubepuzzle.HalfSize + fr - fr*c45, Z: pocket}},
					{n: 2, at: r3.Vec{X: pocket, Y: -dm.PocketFloor, Z: pocket}},
					{n: 3, at: r3.Vec{X: in, Y: -20, Z: -20}},
					{n: 10, at: r3.Vec{X: round, Y: -22, Z: round}, angle: 150, length: 170},
					{n: 6, at: r3.Vec{X: -8, Y: -8, Z: -math.Sqrt(cubepuzzle.Rin*cubepuzzle.Rin - 128)}},
				},
			},
			{
				// The plane x = y holds the corner's three-fold axis, so the cut shows the foot's profile from the
				// column to the foot round at one end and the foot plane z = -5 at the other.
				title: "Cut through the diagonal (x = y)", shown: shown, eye: r3.Vec{X: 1, Y: -1, Z: .45},
				clip: &solidlens.ClipPlane{Normal: r3.Vec{X: 1, Y: -1}},
				callouts: []cubeCallout{
					{n: 4, at: r3.Vec{X: -13, Y: -13, Z: -20}, angle: -60, length: 140},
					{n: 5, at: r3.Vec{X: -9.5, Y: -9.5, Z: -math.Sqrt(mid*mid - 2*9.5*9.5)}, angle: 25, length: 135},
					{n: 6, at: r3.Vec{X: -7, Y: -7, Z: -math.Sqrt(rin6*rin6 - 98)}, angle: -60, length: 80},
					{n: 7, at: diagAt(mid, -cubepuzzle.FootPlane-.15)},
					{n: 8, at: r3.Vec{X: footRound - .15, Y: footRound - .15, Z: -math.Sqrt(mid*mid - 2*footRound*footRound)},
						angle: -10, length: 70},
					{n: 9, at: r3.Vec{X: round - .15, Y: round - .15, Z: -math.Sqrt(dm.Rout*dm.Rout - 2*round*round)},
						angle: 60, length: 120},
				},
			},
		},
	}
}

func edgeNames(p cubepuzzle.Params, dm cubepuzzle.Dimensions) cubeDiagram {
	fr, ri, w := p.FaceRound, p.InnerRound, dm.TongueHalfWidth
	rin, rout, ru := cubepuzzle.Rin, dm.Rout, cubepuzzle.Ru
	mid := (rin + rout) / 2
	half, inner := cubepuzzle.EdgeHalfLength, -cubepuzzle.LayerInner
	pocket := -(cubepuzzle.HalfSize - (cubepuzzle.HalfSize-cubepuzzle.LayerInner)/2) // -19.125
	// arc is the point at x on the sphere r, deg degrees round the X axis from -Y toward -Z.
	arc := func(x, r, deg float64) r3.Vec {
		rho, t := math.Sqrt(r*r-x*x), deg*math.Pi/180
		return r3.Vec{X: x, Y: -rho * math.Cos(t), Z: -rho * math.Sin(t)}
	}
	arm := -(cubepuzzle.LayerInner + cubepuzzle.TongueTip) / 2 // -7.5, the middle of an arm across its length
	onArm := func(x, r float64) float64 { return -math.Sqrt(r*r - x*x - arm*arm) }
	// The barrel's cone line passes (half, rhoE + 1) with slope 1, in (x, distance from the X axis).
	rhoE := math.Sqrt(ru*ru - half*half)
	cone := rhoE + 1 + (9.0 - half)
	coneAt := func(deg float64) r3.Vec {
		t := deg * math.Pi / 180
		return r3.Vec{X: 9.0, Y: -cone * math.Cos(t), Z: -cone * math.Sin(t)}
	}
	// j3 is the J3 junction on the z neck face. The model rounds it (R = ArmRootRound), so the sharp corner lies in
	// the void, and the callout takes the round's surface point nearest that corner: on the circle of radius R about
	// the round's tube centre (-sqrt((Rout + R)^2 - (LayerInner - R)^2), inner + R) in the plane x = 0.
	corner := r3.Vec{Y: -math.Sqrt(rout*rout - inner*inner), Z: inner}
	r := cubepuzzle.ArmRootRound
	cy, cz := -math.Sqrt((rout+r)*(rout+r)-(cubepuzzle.LayerInner-r)*(cubepuzzle.LayerInner-r)), inner+r
	d := math.Hypot(corner.Y-cy, corner.Z-cz)
	j3 := r3.Vec{Y: cy + r*(corner.Y-cy)/d, Z: cz + r*(corner.Z-cz)/d}
	shown := []cubeShown{{match: byName("edge-0")}}
	return cubeDiagram{
		file: "edge.png", width: 1600, height: 1640, columns: 2,
		names: []cubeName{
			{1, "Face round", false}, {2, "Tile pocket", false}, {3, "Block side face", false}, {4, "Inner round", false},
			{5, "Block inner face", false}, {6, "Lobe, +X side", false}, {7, "Lobe, -X side", false}, {8, "Barrel cone", false},
			{9, "Tongue", false}, {10, "Neck", false}, {11, "Arm under the -Z center", false},
			{12, "Arm under the -Y center", false}, {13, "Tongue tip", false}, {14, "Arm top", false}, {15, "J2 junction", false},
			{16, "J3 junction", false},
		},
		panels: []cubePanel{
			{
				title: "Edge piece, from outside", shown: shown, eye: r3.Vec{X: .9, Y: -.9, Z: .8},
				callouts: []cubeCallout{
					{n: 1, at: r3.Vec{X: half - fr + fr*c45, Y: -cubepuzzle.HalfSize + fr - fr*c45, Z: pocket}},
					{n: 2, at: r3.Vec{Y: -dm.PocketFloor, Z: pocket}},
					{n: 3, at: r3.Vec{X: half, Y: -20, Z: -20}},
					{n: 4, at: r3.Vec{X: half - ri + ri*c45, Y: -21, Z: inner - ri + ri*c45}},
					{n: 5, at: r3.Vec{Y: -25, Z: inner}},
					{n: 11, at: r3.Vec{X: w, Y: arm, Z: onArm(w, mid)}},
					{n: 12, at: r3.Vec{X: w, Y: onArm(w, mid), Z: arm}},
					{n: 14, at: r3.Vec{Y: onArm(0, rout), Z: arm}},
					{n: 16, at: j3},
				},
			},
			{
				title: "From the core side", shown: shown, eye: r3.Vec{X: 1, Y: .55, Z: .75},
				callouts: []cubeCallout{
					{n: 6, at: arc(7, ru, 33)},
					{n: 7, at: arc(-7, ru, 45)},
					{n: 8, at: coneAt(57)},
					{n: 9, at: arc(w, (rin+ru)/2, 37)},
					{n: 10, at: arc(0, rin, 45)},
					{n: 11, at: r3.Vec{Y: arm, Z: onArm(0, rin)}},
					{n: 12, at: r3.Vec{Y: onArm(0, rin), Z: arm}},
					{n: 13, at: r3.Vec{Y: -cubepuzzle.TongueTip, Z: -math.Sqrt(mid*mid - cubepuzzle.TongueTip*cubepuzzle.TongueTip)}},
					{n: 15, at: arc(w, ru, 51)},
				},
			},
			{
				title: "Cut at x = 0, through the tongue", shown: shown, eye: r3.Vec{X: 1, Y: .3, Z: .25},
				clip: &solidlens.ClipPlane{Normal: r3.Vec{X: 1}},
				callouts: []cubeCallout{
					{n: 10, at: arc(0, (rin+ru)/2, 45)},
					{n: 11, at: r3.Vec{Y: arm, Z: onArm(0, mid)}},
					{n: 12, at: r3.Vec{Y: onArm(0, mid), Z: arm}},
					{n: 13, at: r3.Vec{Y: -cubepuzzle.TongueTip - .15, Z: -math.Sqrt(mid*mid - 26.5)}},
					{n: 16, at: r3.Vec{Y: -math.Sqrt(rout*rout-inner*inner) - .15, Z: inner - .15}},
				},
			},
			{
				title: "Cut at x = 7, through the +X lobe", shown: shown, eye: r3.Vec{X: 1, Y: .3, Z: .25},
				clip: &solidlens.ClipPlane{Origin: r3.Vec{X: 7}, Normal: r3.Vec{X: 1}},
				callouts: []cubeCallout{
					{n: 6, at: r3.Vec{X: 7, Y: -20, Z: -20}},
				},
			},
		},
	}
}

func centerNames(p cubepuzzle.Params, dm cubepuzzle.Dimensions) cubeDiagram {
	fr, rc := p.FaceRound, p.CenterInnerRound
	half, ru := cubepuzzle.EdgeHalfLength, cubepuzzle.Ru
	plan := half - rc + rc*c45 // a point on the 45 degree line of an R6 plan round
	// The root round: centre F in (rho, a), radius 0.5, from the tube wall (180 degrees) to the Ru sphere.
	f := [2]float64{5.0, math.Sqrt((ru-.5)*(ru-.5) - 25)}
	root := [2]float64{f[0] + .5*math.Cos(128*math.Pi/180), f[1] + .5*math.Sin(128*math.Pi/180)}
	// out is the point at distance rho from the axis, azimuth deg from +x, and a along the -Z axis.
	out := func(deg, rho, a float64) r3.Vec {
		t := deg * math.Pi / 180
		return r3.Vec{X: rho * math.Cos(t), Y: rho * math.Sin(t), Z: -a}
	}
	shown := []cubeShown{{match: byName("center-0")}}
	section := &solidlens.ClipPlane{Normal: r3.Vec{Y: -1}}
	return cubeDiagram{
		file: "center.png", width: 1600, height: 820,
		names: []cubeName{
			{1, "Face round", false}, {2, "Plan round", false}, {3, "Tile pocket", false}, {4, "Cap", false},
			{5, "Cap cut face", false}, {6, "Underside", false}, {7, "Root round", false}, {8, "Tube", false},
			{9, "Tube end", false}, {10, "Bore", false}, {11, "Bore-top chamfer", false}, {12, "Shoulder", false},
			{13, "Counterbore", false},
		},
		panels: []cubePanel{
			{
				title: "Center piece, from the core side", shown: shown, eye: r3.Vec{X: .9, Y: -.9, Z: .8},
				callouts: []cubeCallout{
					{n: 2, at: r3.Vec{X: plan, Y: -plan, Z: -24}},
					{n: 4, at: r3.Vec{X: half, Y: 1, Z: -24.5}},
					{n: 5, at: out(-80, 9, cubepuzzle.CenterCut)},
					{n: 6, at: out(-20, 6.5, math.Sqrt(ru*ru-6.5*6.5))},
					{n: 7, at: out(-110, root[0], root[1])},
					{n: 8, at: out(10, cubepuzzle.CenterTubeRadius, 19)},
					{n: 9, at: out(-100, 3.1, dm.CenterTubeEnd)},
				},
			},
			{
				title: "Cut through the axis", shown: shown, eye: r3.Vec{X: .35, Y: -1, Z: -.45}, clip: section,
				callouts: []cubeCallout{
					{n: 1, at: r3.Vec{X: half - fr + fr*c45, Y: 4, Z: -cubepuzzle.HalfSize + fr - fr*c45}, angle: 20, length: 80},
					{n: 3, at: r3.Vec{X: 4.6, Y: 1.2, Z: -dm.PocketFloor}, angle: -30, length: 150},
					{n: 10, at: r3.Vec{Y: dm.CenterBoreRadius, Z: -18}},
					{n: 11, at: r3.Vec{Y: (dm.CenterBoreRadius + dm.CenterBoreTop) / 2, Z: -(dm.CenterShoulder - .2)},
						angle: -55, length: 220},
					{n: 12, at: r3.Vec{X: .6, Y: (dm.CenterBoreTop + cubepuzzle.CounterboreRadius) / 2, Z: -dm.CenterShoulder},
						angle: 0, length: 280},
					{n: 13, at: r3.Vec{Y: cubepuzzle.CounterboreRadius, Z: -24.5}},
				},
			},
		},
	}
}

func coreNames(dm cubepuzzle.Dimensions) cubeDiagram {
	rk := dm.RK
	// The joint axes pass (7.5, 7.5) and (-7.5, -7.5). across is the point r from joint 1's axis toward (-x, +y), at
	// height z; inward is the point r from it toward the origin, on the section plane x = y.
	j := 7.5
	across := func(r, z float64) r3.Vec { return r3.Vec{X: j - r*c45, Y: j + r*c45, Z: z} }
	inward := func(r, z float64) r3.Vec { return r3.Vec{X: j - r*c45, Y: j - r*c45, Z: z} }
	dome, _ := r3.Vec{X: -.3, Y: .3, Z: .9}.Normalize()
	// Rim blunting: the 45 degree cone about n meets the sphere at distance BluntRadius from the n line; a point on the
	// cone at distance 3.9 from the line, across the slope.
	pj := r3.Vec{X: j, Y: j, Z: math.Sqrt(rk*rk - 2*j*j)}
	n := pj.Scale(1 / rk)
	ts := math.Sqrt(rk*rk - dm.BluntRadius*dm.BluntRadius)
	blunt := n.Scale(3.9 - dm.BluntRadius + ts).Add(r3.Vec{X: -c45, Y: c45}.Scale(3.9))
	rim, _ := r3.Vec{X: .530, Y: -.848}.Normalize()
	section := &solidlens.ClipPlane{Normal: r3.Vec{X: 1, Y: -1}}
	lift := r3.Vec{X: 13, Y: -13, Z: 8}
	return cubeDiagram{
		file: "core.png", width: 1600, height: 820,
		names: []cubeName{
			{1, "Upper core half", false}, {2, "Lower core half", false}, {3, "Bearing sphere", false}, {4, "Seam face", false},
			{5, "Seam rim chamfer", false}, {6, "±Z bore", false}, {7, "Seat", false}, {8, "Center bolt hole", false},
			{9, "±Z nut cavity", false}, {10, "±X and ±Y bore", false}, {11, "Bolt half groove", false},
			{12, "Seam nut cavity", false}, {13, "Joint head counterbore", false}, {14, "Joint head pocket", false},
			{15, "Joint bolt hole", false}, {16, "Joint nut counterbore", false}, {17, "Joint nut pocket", false},
			{18, "Counterbore rim blunting", false}, {19, "Key pocket", false}, {20, "Location key", false},
		},
		panels: []cubePanel{
			{
				title: "K core, cut through both joint bolts (x = y)", eye: r3.Vec{X: 1, Y: -1, Z: 1}, clip: section,
				shown: []cubeShown{{match: byRole("upper")}, {match: byRole("lower")}},
				callouts: []cubeCallout{
					{n: 1, at: r3.Vec{X: -12, Y: -12, Z: 6}},
					{n: 2, at: r3.Vec{X: -12, Y: -12, Z: -6}},
					{n: 3, at: dome.Scale(rk)},
					{n: 6, at: r3.Vec{X: -4.95 * c45, Y: 4.95 * c45, Z: 18}},
					{n: 7, at: r3.Vec{X: -2.1, Y: 2.1, Z: cubepuzzle.Seat}},
					{n: 8, at: r3.Vec{X: -1.3 * c45, Y: 1.3 * c45, Z: 9}},
					{n: 9, at: r3.Vec{X: -2.4 * c45, Y: -2.4 * c45, Z: 12}},
					{n: 13, at: across(3.2, 14.3)},
					{n: 14, at: across(2.2, 12.5)},
					{n: 15, at: across(1.3, 4)},
					{n: 16, at: inward(3.25, -15.2)},
					{n: 17, at: inward(2.4, -12.6)},
					{n: 18, at: blunt},
				},
			},
			{
				title: "Lower half, seam face up, one location key beside it", eye: r3.Vec{X: .5, Y: -.8, Z: 1.2},
				shown: []cubeShown{{match: byRole("lower")}, {match: keyAt(1, -1), move: lift}},
				callouts: []cubeCallout{
					{n: 4, at: r3.Vec{X: -12, Y: -12}},
					{n: 5, at: r3.Vec{X: rim.X * (rk - .25), Y: rim.Y * (rk - .25), Z: -.25}},
					{n: 10, at: r3.Vec{Y: -18, Z: -6.425}},
					{n: 11, at: r3.Vec{Y: -9, Z: -1.25}},
					{n: 12, at: r3.Vec{Y: -11.25, Z: -2.1}},
					{n: 15, at: across(1.3, -1.5)},
					{n: 19, at: r3.Vec{X: -j, Y: j, Z: -2.2}},
					{n: 20, at: r3.Vec{X: j, Y: -j, Z: 2.0}.Add(lift)},
				},
			},
		},
	}
}

// diagAt is the point on the sphere r and the plane x = y at height z.
func diagAt(r, z float64) r3.Vec {
	s := -math.Sqrt((r*r - z*z) / 2)
	return r3.Vec{X: s, Y: s, Z: z}
}

// keyAt matches the location key whose centre lies on the (sx, sy) side.
func keyAt(sx, sy float64) func(cubePart) bool {
	return func(p cubePart) bool {
		if p.role != "key" {
			return false
		}
		low, high := meshBoundsOf(p.mesh)
		c := low.Add(high).Scale(.5)
		return c.X*sx > 0 && c.Y*sy > 0
	}
}

func spiderNames() cubeDiagram {
	return cubeDiagram{
		file: "spider.png", width: 1100, height: 820,
		names: []cubeName{{1, "Spider", false}, {2, "±Z seat", false}, {3, "Flat seat", false}, {4, "Bolt hole", false},
			{5, "Keyhole slot", false}},
		panels: []cubePanel{{
			title: "S core spider", shown: []cubeShown{{match: byRole("spider")}}, eye: r3.Vec{X: .8, Y: -1, Z: .9},
			callouts: []cubeCallout{
				{n: 1, at: r3.Vec{X: 11 * math.Cos(-50*math.Pi/180), Y: 11 * math.Sin(-50*math.Pi/180), Z: 10}},
				{n: 2, at: r3.Vec{X: -3, Y: 1.5, Z: cubepuzzle.Seat}},
				{n: 3, at: r3.Vec{X: cubepuzzle.Seat, Y: -3, Z: -2}},
				{n: 4, at: r3.Vec{X: -1.3 * c45, Y: 1.3 * c45, Z: 14}},
				{n: 5, at: r3.Vec{X: 12, Y: 2.17, Z: 8}},
			},
		}},
	}
}

func stackNames() cubeDiagram {
	// at is the point at distance rho from the +Z axis, azimuth deg from +x, height z. The camera looks from azimuth
	// -51 degrees, so every azimuth used here faces it.
	at := func(deg, rho, z float64) r3.Vec {
		t := deg * math.Pi / 180
		return r3.Vec{X: rho * math.Cos(t), Y: rho * math.Sin(t), Z: z}
	}
	return cubeDiagram{
		file: "stack.png", width: 1600, height: 820,
		names: []cubeName{
			{1, "Inner end", false}, {2, "Journal", false}, {3, "Journal round", false}, {4, "Flange", false},
			{5, "Flange top", false}, {6, "Head pocket", false}, {7, "Sleeve bore", false}, {8, "Bolt head", false},
			{9, "Bolt shank", false}, {10, "Nut", false},
		},
		panels: []cubePanel{
			{
				title: "+Z center stack: sleeve, M2 x 18 bolt, M2 nut", eye: r3.Vec{X: .8, Y: -1, Z: .35},
				shown: []cubeShown{{match: byName("sleeve-1")}, {match: byName("bolt-1")}, {match: byName("nut-1")}},
				callouts: []cubeCallout{
					{n: 2, at: at(-10, cubepuzzle.SleeveJournalRadius, 18.5)},
					{n: 4, at: at(-90, cubepuzzle.SleeveFlangeRadius, 24.2), angle: 195, length: 160},
					{n: 5, at: at(60, 2.7, cubepuzzle.SleeveTop), angle: 30, length: 140},
					{n: 8, at: at(-140, 1.5, cubepuzzle.SleeveTop), angle: 150, length: 140},
					{n: 9, at: at(-20, .95, 14)},
					{n: 10, at: at(-100, 1.6, 12.8)},
				},
			},
			{
				title: "Sleeve, cut through the axis", eye: r3.Vec{X: .3, Y: -1, Z: -.25},
				shown: []cubeShown{{match: byName("sleeve-1")}}, clip: &solidlens.ClipPlane{Normal: r3.Vec{Y: -1}},
				callouts: []cubeCallout{
					{n: 1, at: r3.Vec{X: 1.75, Z: cubepuzzle.Seat + .15}},
					{n: 3, at: r3.Vec{X: 2.24, Z: 22.56}},
					{n: 6, at: r3.Vec{Y: 2.2, Z: 24.8}},
					{n: 7, at: r3.Vec{Y: 1.3, Z: 19}},
				},
			},
		},
	}
}

// renderCubeNames writes every names diagram into dir, from the K cube k and the S cube s.
func renderCubeNames(ctx context.Context, dir string, k, s *cubeMeshes) error {
	p := cubepuzzle.DefaultParams()
	dm, err := p.Derive()
	if err != nil {
		return err
	}
	faces, err := newNamesFaces()
	if err != nil {
		return err
	}
	defer faces.Close()
	for _, d := range cubeNamesDiagrams(p, dm) {
		src := k
		if d.file == "spider.png" {
			src = s
		}
		img, err := src.renderDiagram(ctx, d, faces)
		if err != nil {
			return err
		}
		if err := writePNG(filepath.Join(dir, d.file), img); err != nil {
			return fmt.Errorf("write cube puzzle names %s: %w", d.file, err)
		}
	}
	return nil
}

// renderCubeNamesShot builds the K and S cubes and writes only the names diagrams into outputDir.
func renderCubeNamesShot(ctx context.Context, outputDir string) error {
	k, err := buildCubeMeshes(ctx, cubepuzzle.DefaultParams())
	if err != nil {
		return err
	}
	sp := cubepuzzle.DefaultParams()
	sp.Core = cubepuzzle.CoreSpider
	s, err := buildCubeMeshes(ctx, sp)
	if err != nil {
		return err
	}
	return renderCubeNames(ctx, outputDir, k, s)
}
