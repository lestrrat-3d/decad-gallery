package main

import (
	"context"
	"fmt"
	"math"
	"path/filepath"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
)

// Cube puzzle colour scheme (assumption A14): +Z white, -Z yellow, +X red, -X orange, +Y blue, -Y green; the body
// plastic is black.
var (
	cubePlastic = solidlens.RGB(.10, .11, .13)
	cubeCore    = solidlens.RGB(.42, .44, .48)
	cubeSleeve  = solidlens.RGB(.20, .45, .62)
	cubeKey     = solidlens.RGB(.78, .62, .20)
	cubeHard    = solidlens.RGB(.55, .57, .60)
)

// cubeTileColor returns the face colour of a tile whose face normal is n.
func cubeTileColor(n r3.Vec) solidlens.Color {
	switch {
	case n.Z > .5:
		return solidlens.RGB(.95, .95, .95)
	case n.Z < -.5:
		return solidlens.RGB(.98, .82, .08)
	case n.X > .5:
		return solidlens.RGB(.80, .08, .08)
	case n.X < -.5:
		return solidlens.RGB(.95, .45, .05)
	case n.Y > .5:
		return solidlens.RGB(.10, .25, .80)
	}
	return solidlens.RGB(.08, .60, .20)
}

// cubePart is one body of a built cube with its mesh, colour and the direction the exploded view moves it along.
type cubePart struct {
	name  string
	role  string // corner, edge, center, tile, sleeve, bolt, nut, upper, lower, key, jointbolt, jointnut, spider
	mesh  *decad.Mesh
	color solidlens.Color
	dir   r3.Vec  // unit direction of the exploded move
	push  float64 // length of the exploded move
	// layer is the piece direction used to pick the turning layer; zero for the parts that never turn.
	layer r3.Vec
}

// cubeMeshes is one built cube's meshes by part.
type cubeMeshes struct {
	parts []cubePart
	core  cubepuzzle.CoreKind
	// extra holds parts of the other core that the print view adds: the spider of the S cube.
	extra []cubePart
}

// withSpider adds the spider of the S cube s to the print view of the K cube c.
func (c *cubeMeshes) withSpider(s *cubeMeshes) {
	for _, p := range s.parts {
		if p.role == "spider" {
			c.extra = append(c.extra, p)
		}
	}
}

func cubeMesh(ctx context.Context, name string, b *decad.Body, tol float64) (*decad.Mesh, error) {
	mesh, err := b.Tessellate(ctx, units.Millimeters(tol), decad.WithVerification(decad.VerifyNone))
	if err != nil {
		return nil, fmt.Errorf("mesh cube puzzle %s: %w", name, err)
	}
	return mesh, nil
}

func unit(v r3.Vec) r3.Vec { return v.Scale(1 / v.Len()) }

// cubePushes are the exploded moves along each axis, from the core outward: the nut leaves the core cavity, then the
// sleeve, the center, the center's tile and last the bolt, whose length spans the whole stack. Each is the distance
// that keeps the parts' extents along the axis apart, with the K core halves split 8 mm.
var cubePushes = struct{ nut, sleeve, center, tile, bolt, half float64 }{nut: 21, sleeve: 25, center: 41, tile: 47, bolt: 80, half: 8}

// buildCubeMeshes builds the cube for the parameters and meshes every body once.
func buildCubeMeshes(ctx context.Context, p cubepuzzle.Params) (*cubeMeshes, error) {
	m, err := cubepuzzle.Build(ctx, cubepuzzle.NewDocument(), p)
	if err != nil {
		return nil, fmt.Errorf("build cube puzzle: %w", err)
	}
	out := &cubeMeshes{core: p.Core}
	add := func(name, role string, b *decad.Body, tol float64, color solidlens.Color, dir r3.Vec, push float64,
		layer r3.Vec) error {
		mesh, err := cubeMesh(ctx, name, b, tol)
		if err != nil {
			return err
		}
		out.parts = append(out.parts, cubePart{name: name, role: role, mesh: mesh, color: color, dir: dir, push: push,
			layer: layer})
		return nil
	}
	tiles := func(role string, pieces []cubepuzzle.Piece, pushPiece float64, dirOf func(cubepuzzle.Piece) r3.Vec) error {
		for i, pc := range pieces {
			d := dirOf(pc)
			if err := add(fmt.Sprintf("%s-%d", role, i), role, pc.Body, .05, cubePlastic, d, pushPiece, pc.Dir); err != nil {
				return err
			}
			for j, t := range pc.Tiles {
				box, err := t.Bounds()
				if err != nil {
					return fmt.Errorf("bound cube puzzle tile: %w", err)
				}
				normal := tileNormal(box.Min, box.Max)
				if err := add(fmt.Sprintf("%s-%d-tile-%d", role, i, j), "tile", t, .05, cubeTileColor(normal), d,
					pushPiece+12, pc.Dir); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := tiles("corner", m.Corners[:], 34, func(pc cubepuzzle.Piece) r3.Vec { return unit(pc.Dir) }); err != nil {
		return nil, err
	}
	if err := tiles("edge", m.Edges[:], 34, func(pc cubepuzzle.Piece) r3.Vec { return unit(pc.Dir) }); err != nil {
		return nil, err
	}
	// A center and its tile move with their stack along the axis; the tile's own push is set below.
	for i, pc := range m.Centers {
		axis := m.Dimensions.CenterAxes[i]
		if err := add(fmt.Sprintf("center-%d", i), "center", pc.Body, .05, cubePlastic, axis, cubePushes.center, pc.Dir); err != nil {
			return nil, err
		}
		for j, t := range pc.Tiles {
			if err := add(fmt.Sprintf("center-%d-tile-%d", i, j), "tile", t, .05, cubeTileColor(axis), axis, cubePushes.tile,
				pc.Dir); err != nil {
				return nil, err
			}
		}
	}
	for i, st := range m.Stacks {
		axis := m.Dimensions.CenterAxes[i]
		if err := add(fmt.Sprintf("sleeve-%d", i), "sleeve", st.Sleeve, .02, cubeSleeve, axis, cubePushes.sleeve, r3.Vec{}); err != nil {
			return nil, err
		}
		if err := add(fmt.Sprintf("bolt-%d", i), "bolt", st.Bolt.Body, .01, cubeHard, axis, cubePushes.bolt, r3.Vec{}); err != nil {
			return nil, err
		}
		if err := add(fmt.Sprintf("nut-%d", i), "nut", st.Nut.Body, .01, cubeHard, axis, cubePushes.nut, r3.Vec{}); err != nil {
			return nil, err
		}
	}
	if p.Core == cubepuzzle.CoreSpider {
		if err := add("spider", "spider", m.Spider, .05, cubeCore, r3.Vec{}, 0, r3.Vec{}); err != nil {
			return nil, err
		}
		return out, nil
	}
	z := r3.Vec{Z: 1}
	if err := add("upper-half", "upper", m.CoreHalves[0], .05, cubeCore, z, cubePushes.half, r3.Vec{}); err != nil {
		return nil, err
	}
	if err := add("lower-half", "lower", m.CoreHalves[1], .05, cubeCore, z.Scale(-1), cubePushes.half, r3.Vec{}); err != nil {
		return nil, err
	}
	for i := range m.Keys {
		// The keys go straight up and down, clear of the pieces that leave along the horizontal diagonals; the joint bolts
		// go up past the top of the +Z center (its tile and cap end 69.5 above the core's center after its move).
		if err := add(fmt.Sprintf("key-%d", i), "key", m.Keys[i], .05, cubeKey, z.Scale(1-2*float64(i)), 85, r3.Vec{}); err != nil {
			return nil, err
		}
		if err := add(fmt.Sprintf("joint-bolt-%d", i), "jointbolt", m.JointBolts[i].Body, .01, cubeHard, z, 92, r3.Vec{}); err != nil {
			return nil, err
		}
		if err := add(fmt.Sprintf("joint-nut-%d", i), "jointnut", m.JointNuts[i].Body, .01, cubeHard, z.Scale(-1), 40,
			r3.Vec{}); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func meshBoundsOf(mesh *decad.Mesh) (r3.Vec, r3.Vec) { return renderkit.MeshBounds(mesh) }

// tileNormal returns the outward face normal of a tile with the given bounds: the thin axis, signed by the side of the
// origin the tile lies on.
func tileNormal(low, high r3.Vec) r3.Vec {
	ext := [3]float64{high.X - low.X, high.Y - low.Y, high.Z - low.Z}
	mid := [3]float64{(high.X + low.X) / 2, (high.Y + low.Y) / 2, (high.Z + low.Z) / 2}
	axis := 0
	for i := 1; i < 3; i++ {
		if ext[i] < ext[axis] {
			axis = i
		}
	}
	var n [3]float64
	n[axis] = math.Copysign(1, mid[axis])
	return r3.Vec{X: n[0], Y: n[1], Z: n[2]}
}

func cubeModel(mesh solidlens.TriangleSource, color solidlens.Color) solidlens.Model {
	edge := solidlens.RGB(.04, .06, .08)
	if color == cubePlastic {
		edge = solidlens.RGB(.50, .52, .56)
	}
	return solidlens.Model{Mesh: mesh, Material: solidlens.Matte(color),
		Edges: solidlens.Edges{Enabled: true, Color: edge, Width: 1.1}}
}

func cubeMove(v r3.Vec) r3.Transform {
	t, _ := r3.Translation(v)
	return t
}

// models draws the parts that keep accepts, each turned by its layer's turn and moved by move.
func (c *cubeMeshes) models(keep func(cubePart) bool, move func(cubePart) r3.Transform) []solidlens.Model {
	var out []solidlens.Model
	for _, part := range c.parts {
		if !keep(part) {
			continue
		}
		var mesh solidlens.TriangleSource = part.mesh
		if move != nil {
			mesh = renderkit.TransformedMesh{TriangleSource: part.mesh, Transform: move(part)}
		}
		out = append(out, cubeModel(mesh, part.color))
	}
	return out
}

func every(cubePart) bool { return true }

// turned returns the move of a +axis layer turned by degrees: every piece and tile whose direction points along the
// axis turns about it, and the rest stay.
func turned(axis r3.Vec, degrees float64) func(cubePart) r3.Transform {
	turn, _ := r3.RotationAround(r3.Vec{}, axis, units.Degrees(degrees))
	return func(p cubePart) r3.Transform {
		if p.layer.Dot(axis) > .5 {
			return turn
		}
		return r3.Identity()
	}
}

// exploded returns the exploded move: each part along its own direction by its push.
func exploded(p cubePart) r3.Transform { return cubeMove(p.dir.Scale(p.push)) }

func cubeCamera(name string) (solidlens.Camera, error) {
	up := solidlens.Vec{Z: 1}
	switch name {
	case "hero", "turn", "section", "exploded":
		return solidlens.Camera{Position: solidlens.Vec{X: 150, Y: -190, Z: 130}, Target: solidlens.Vec{}, Up: up, FOV: 32}, nil
	case "exploded-back":
		// From the opposite octant (-X, +Y, -Z), where the parts that hide behind the core in the front view show.
		return solidlens.Camera{Position: solidlens.Vec{X: -150, Y: 190, Z: -130}, Target: solidlens.Vec{}, Up: up, FOV: 32}, nil
	case "front":
		return solidlens.Camera{Position: solidlens.Vec{Y: -260, Z: 20}, Target: solidlens.Vec{}, Up: up, FOV: 28}, nil
	case "top":
		return solidlens.Camera{Position: solidlens.Vec{Y: -20, Z: 260}, Target: solidlens.Vec{}, Up: solidlens.Vec{Y: 1}, FOV: 28}, nil
	case "bottom":
		return solidlens.Camera{Position: solidlens.Vec{Y: -20, Z: -260}, Target: solidlens.Vec{}, Up: solidlens.Vec{Y: 1}, FOV: 28}, nil
	case "print":
		return solidlens.Camera{Position: solidlens.Vec{X: 80, Y: -230, Z: 190}, Target: solidlens.Vec{X: 80}, Up: up, FOV: 30}, nil
	}
	return solidlens.Camera{}, fmt.Errorf("unknown cube puzzle view %q", name)
}

// view draws one named view of the cube.
func (c *cubeMeshes) view(name string) (solidlens.Scene, error) {
	camera, err := cubeCamera(name)
	if err != nil {
		return solidlens.Scene{}, err
	}
	var models []solidlens.Model
	switch name {
	case "hero":
		models = c.models(every, turned(r3.Vec{Z: 1}, 30))
	case "front", "top", "bottom":
		models = c.models(every, nil)
	case "turn":
		models = c.models(every, turned(r3.Vec{X: 1}, 45))
	case "section":
		return c.sectionView(camera), nil
	case "exploded", "exploded-back":
		models = c.models(every, exploded)
	case "print":
		models = c.printModels()
		camera, _ = cubeCamera("print")
	default:
		return solidlens.Scene{}, fmt.Errorf("unknown cube puzzle view %q", name)
	}
	return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, .06), models), nil
}

// sectionView cuts every part by the plane y = 0, through the Z and X axes, removes the -Y half and looks into the cut
// from the front: the core, sleeves, bolts, nuts, feet and tongues show in section.
func (c *cubeMeshes) sectionView(camera solidlens.Camera) solidlens.Scene {
	camera = solidlens.Camera{Position: solidlens.Vec{X: 30, Y: -250, Z: 60}, Target: solidlens.Vec{}, Up: camera.Up, FOV: 28}
	plane := solidlens.ClipPlane{Normal: solidlens.Vec{Y: -1}}
	var models []solidlens.Model
	for _, part := range c.parts {
		if renderkit.ClipRemovesAll(part.mesh, plane) {
			continue
		}
		m := cubeModel(part.mesh, part.color)
		pl := plane
		pl.Cap = &solidlens.Material{Color: solidlens.RGB(part.color.R+(1-part.color.R)*.4, part.color.G+(1-part.color.G)*.4,
			part.color.B+(1-part.color.B)*.4), Unlit: true}
		m.Clip = &pl
		models = append(models, m)
	}
	return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, .06), models)
}

// printModels lays one of each printed part in its print orientation on the bed z = 0, in a row along +X, 12 mm apart.
func (c *cubeMeshes) printModels() []solidlens.Model {
	flip, _ := r3.Rotation(r3.Vec{X: 1}, units.Radians(math.Pi))
	type item struct {
		role string
		flip bool
	}
	want := []item{{"corner", false}, {"edge", false}, {"center", false}, {"tile", false}, {"sleeve", false},
		{"upper", false}, {"lower", true}, {"key", false}, {"spider", false}}
	var out []solidlens.Model
	cursor := 0.0
	for _, w := range want {
		for _, part := range append(append([]cubePart{}, c.parts...), c.extra...) {
			if part.role != w.role {
				continue
			}
			if w.role == "tile" && part.name != "corner-0-tile-2" {
				continue
			}
			var src solidlens.TriangleSource = part.mesh
			low, high := meshBoundsOf(part.mesh)
			move := cubeMove(r3.Vec{X: -low.X, Y: -(low.Y + high.Y) / 2, Z: -low.Z})
			if w.flip {
				// Seam down: turn the lower half over, then drop it on the bed.
				move, _ = flip.Then(cubeMove(r3.Vec{X: -low.X, Y: (low.Y + high.Y) / 2, Z: high.Z}))
			}
			size := high.X - low.X
			t, _ := move.Then(cubeMove(r3.Vec{X: cursor}))
			out = append(out, cubeModel(renderkit.TransformedMesh{TriangleSource: src, Transform: t}, part.color))
			cursor += size + 12
			break
		}
	}
	return out
}

// partView draws one body alone from the bounds' centre plus a diagonal offset.
func (c *cubeMeshes) partView(match func(cubePart) bool) (solidlens.Scene, error) {
	for _, part := range c.parts {
		if !match(part) {
			continue
		}
		low, high := meshBoundsOf(part.mesh)
		center, span := low.Add(high).Scale(.5), high.Sub(low).Len()
		models := []solidlens.Model{cubeModel(part.mesh, part.color)}
		camera := solidlens.Camera{Position: solidlens.Vec(center.Add(r3.Vec{X: .9 * span, Y: -.9 * span, Z: .8 * span})),
			Target: solidlens.Vec(center), Up: solidlens.Vec{Z: 1}, FOV: 35}
		return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, .08), models), nil
	}
	return solidlens.Scene{}, fmt.Errorf("cube puzzle has no such part")
}

// cubePartShots are the part images of the README: file name, size and the part drawn.
var cubePartShots = []struct {
	file  string
	match func(cubePart) bool
}{
	{"corner", func(p cubePart) bool { return p.name == "corner-0" }},
	{"edge", func(p cubePart) bool { return p.name == "edge-0" }},
	{"center", func(p cubePart) bool { return p.name == "center-0" }},
	{"tile", func(p cubePart) bool { return p.name == "corner-0-tile-2" }},
	{"sleeve", func(p cubePart) bool { return p.name == "sleeve-0" }},
	{"upper-hemisphere", func(p cubePart) bool { return p.role == "upper" }},
	{"lower-hemisphere", func(p cubePart) bool { return p.role == "lower" }},
	{"key", func(p cubePart) bool { return p.name == "key-0" }},
	{"m2x18", func(p cubePart) bool { return p.name == "bolt-0" }},
	{"m2x25", func(p cubePart) bool { return p.name == "joint-bolt-0" }},
	{"m2-nut", func(p cubePart) bool { return p.name == "nut-0" }},
}

// cubeShots are the README views of the K cube: file name, view name and size.
var cubeShots = []struct {
	file, view    string
	width, height int
}{
	{"hero.png", "hero", 1600, 900}, {"index.png", "hero", 480, 270},
	{"assembled-front.png", "front", 1600, 900}, {"assembled-top.png", "top", 1600, 900},
	{"assembled-bottom.png", "bottom", 1600, 900}, {"turn.png", "turn", 1600, 900},
	{"section.png", "section", 1600, 900}, {"exploded.png", "exploded", 1600, 900},
	{"exploded-back.png", "exploded-back", 1600, 900}, {"print.png", "print", 1600, 900},
}

// cubePuzzleViewScene builds the default cube and draws one view, for the single-image presets. The print view also
// builds the S cube for its spider.
func cubePuzzleViewScene(name string) func(context.Context) (solidlens.Scene, error) {
	return func(ctx context.Context) (solidlens.Scene, error) {
		c, err := buildCubeMeshes(ctx, cubepuzzle.DefaultParams())
		if err != nil {
			return solidlens.Scene{}, err
		}
		if name == "print" {
			sp := cubepuzzle.DefaultParams()
			sp.Core = cubepuzzle.CoreSpider
			s, err := buildCubeMeshes(ctx, sp)
			if err != nil {
				return solidlens.Scene{}, err
			}
			c.withSpider(s)
		}
		return c.view(name)
	}
}

// cubePuzzleSpiderScene draws the S core with its stacks: the spider, the six centers, sleeves, bolts and nuts.
func cubePuzzleSpiderScene(ctx context.Context) (solidlens.Scene, error) {
	p := cubepuzzle.DefaultParams()
	p.Core = cubepuzzle.CoreSpider
	c, err := buildCubeMeshes(ctx, p)
	if err != nil {
		return solidlens.Scene{}, err
	}
	return c.spiderView()
}

func (c *cubeMeshes) spiderView() (solidlens.Scene, error) {
	models := c.models(func(p cubePart) bool {
		switch p.role {
		case "spider", "sleeve", "bolt", "nut":
			return true
		}
		return false
	}, nil)
	camera, err := cubeCamera("hero")
	if err != nil {
		return solidlens.Scene{}, err
	}
	return renderkit.Scene(renderkit.FitCamera(camera, models, 16.0/9, .06), models), nil
}

// renderCubePuzzleReadme builds the K cube and the S cube once each and writes every README image.
func renderCubePuzzleReadme(ctx context.Context, outputDir string) error {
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
	k.withSpider(s)
	for _, shot := range cubeShots {
		scene, err := k.view(shot.view)
		if err != nil {
			return err
		}
		if err := renderkit.RenderPNG(ctx, filepath.Join(outputDir, shot.file), scene, shot.width, shot.height); err != nil {
			return err
		}
	}
	for _, s := range cubePartShots {
		scene, err := k.partView(s.match)
		if err != nil {
			return err
		}
		if err := renderkit.RenderPNG(ctx, filepath.Join(outputDir, "parts", s.file+".png"), scene, 480, 270); err != nil {
			return err
		}
	}
	scene, err := s.spiderView()
	if err != nil {
		return err
	}
	if err := renderkit.RenderPNG(ctx, filepath.Join(outputDir, "spider.png"), scene, 1600, 900); err != nil {
		return err
	}
	scene, err = s.partView(func(p cubePart) bool { return p.role == "spider" })
	if err != nil {
		return err
	}
	if err := renderkit.RenderPNG(ctx, filepath.Join(outputDir, "parts", "spider.png"), scene, 480, 270); err != nil {
		return err
	}
	if err := renderCubeNames(ctx, filepath.Join(outputDir, "names"), k, s); err != nil {
		return err
	}
	if err := renderSlidingEdge(ctx, outputDir); err != nil {
		return err
	}
	return renderSlidingCorner(ctx, outputDir)
}

func cubepuzzleModel() renderkit.Model {
	presets := map[string]renderkit.Preset{
		"hero":          {Width: 1600, Height: 900, Scene: cubePuzzleViewScene("hero")},
		"front":         {Width: 1600, Height: 900, Scene: cubePuzzleViewScene("front")},
		"top":           {Width: 1600, Height: 900, Scene: cubePuzzleViewScene("top")},
		"bottom":        {Width: 1600, Height: 900, Scene: cubePuzzleViewScene("bottom")},
		"turn":          {Width: 1600, Height: 900, Scene: cubePuzzleViewScene("turn")},
		"section":       {Width: 1600, Height: 900, Scene: cubePuzzleViewScene("section")},
		"exploded":      {Width: 1600, Height: 900, Scene: cubePuzzleViewScene("exploded")},
		"exploded-back": {Width: 1600, Height: 900, Scene: cubePuzzleViewScene("exploded-back")},
		"print":         {Width: 1600, Height: 900, Scene: cubePuzzleViewScene("print")},
		"spider":        {Width: 1600, Height: 900, Scene: cubePuzzleSpiderScene},
	}
	return renderkit.Model{
		Name:    "cubepuzzle",
		Dir:     "models/cubepuzzle",
		Presets: presets,
		Shots: map[string]renderkit.ShotFunc{"readme": readmeShot(renderCubePuzzleReadme),
			"names": readmeShot(renderCubeNamesShot), "sliding-edge": readmeShot(renderSlidingEdge),
			"sliding-corner": readmeShot(renderSlidingCorner)},
		Jobs: []renderkit.Job{{Shot: "readme", Out: "images"}},
	}
}
