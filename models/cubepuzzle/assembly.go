package cubepuzzle

import (
	"context"
	"errors"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/decad-gallery/models/fastener"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// tileCount is the number of tiles: 3 per corner, 2 per edge and 1 per center.
const tileCount = 8*3 + 12*2 + 6*1

// Piece is a corner, edge or center body with its tiles. Axis and Angle (radians) are the rotation of the canonical
// piece that produced it, zero for the canonical piece.
type Piece struct {
	Body  *decad.Body
	Tiles []*decad.Body
	Dir   r3.Vec
	Axis  r3.Vec
	Angle float64
}

// Stack is the sleeve, bolt and nut of one center.
type Stack struct {
	Sleeve *decad.Body
	Bolt   *fastener.Bolt
	Nut    *fastener.Nut
	Site   m2fastener.Site
}

// Model is the built cube. CoreHalves, Keys, JointBolts and JointNuts are nil for CoreSpider and Spider is nil for
// CoreSphere.
type Model struct {
	Corners [8]Piece
	Edges   [12]Piece
	Centers [6]Piece
	Stacks  [6]Stack

	CoreHalves [2]*decad.Body
	Keys       [2]*decad.Body
	Spider     *decad.Body
	JointBolts [2]*fastener.Bolt
	JointNuts  [2]*fastener.Nut

	Sketches   []*sketch.Sketch
	Dimensions Dimensions
}

// placer places the pieces of the cube and their tiles.
type placer struct {
	ctx    context.Context
	tile   *decad.Body
	placed int
}

// family places one kind of piece: the canonical body in position 0 and rotated copies elsewhere, each with its tiles.
func (pl *placer) family(canonical *decad.Body, rotations []rotation, dirs []r3.Vec, poses []pocketPose,
	out []Piece) error {
	for i, r := range rotations {
		body := canonical
		if i > 0 {
			var err error
			if body, err = copyRotated(pl.ctx, canonical, r); err != nil {
				return err
			}
		}
		piece := Piece{Body: body, Dir: dirs[i]}
		if r.degrees != 0 {
			piece.Axis = r.axis
			piece.Angle = r.degrees * math.Pi / 180
		}
		for _, pose := range poses {
			pl.placed++
			t, err := copyTile(pl.ctx, pl.tile, pose, r, pl.placed == tileCount)
			if err != nil {
				return err
			}
			piece.Tiles = append(piece.Tiles, t)
		}
		out[i] = piece
	}
	return nil
}

// Build builds the cube in doc and files every body in its container.
func Build(ctx context.Context, doc *decad.Document, p Params) (*Model, error) {
	if ctx == nil {
		return nil, errors.New("cubepuzzle: context must not be nil")
	}
	if doc == nil {
		return nil, errors.New("cubepuzzle: document must not be nil")
	}
	dm, err := p.Derive()
	if err != nil {
		return nil, err
	}
	if err := checkCtx(ctx, "before creating geometry"); err != nil {
		return nil, err
	}
	m := &Model{Dimensions: dm}

	tile, sks, err := tileBody(ctx, doc, p)
	if err != nil {
		return nil, err
	}
	m.Sketches = append(m.Sketches, sks...)
	corner, sks, err := cornerPiece(ctx, doc, p, dm)
	if err != nil {
		return nil, err
	}
	m.Sketches = append(m.Sketches, sks...)
	edge, sks, err := edgePiece(ctx, doc, p, dm)
	if err != nil {
		return nil, err
	}
	m.Sketches = append(m.Sketches, sks...)
	center, sks, err := centerPiece(ctx, doc, p, dm)
	if err != nil {
		return nil, err
	}
	m.Sketches = append(m.Sketches, sks...)

	pl := &placer{ctx: ctx, tile: tile}
	if err := pl.family(corner, cornerRotations[:], dm.CornerSigns[:], cornerPoses, m.Corners[:]); err != nil {
		return nil, err
	}
	if err := pl.family(edge, edgeRotations[:], dm.EdgeDirs[:], edgePoses, m.Edges[:]); err != nil {
		return nil, err
	}
	if err := pl.family(center, centerRotations[:], dm.CenterAxes[:], centerPoses, m.Centers[:]); err != nil {
		return nil, err
	}

	for i := range m.Stacks {
		stack, sks, err := stackFor(ctx, doc, dm, i)
		if err != nil {
			return nil, err
		}
		m.Stacks[i] = stack
		m.Sketches = append(m.Sketches, sks...)
	}
	if p.Core == CoreSphere {
		k, sks, err := coreK(ctx, doc, p, dm)
		if err != nil {
			return nil, err
		}
		m.CoreHalves, m.Keys, m.JointBolts, m.JointNuts = k.Halves, k.Keys, k.JointBolts, k.JointNuts
		m.Sketches = append(m.Sketches, sks...)
	} else {
		spider, sks, err := coreS(ctx, doc, p, dm)
		if err != nil {
			return nil, err
		}
		m.Spider = spider
		m.Sketches = append(m.Sketches, sks...)
	}

	if err := checkCtx(ctx, "before filing bodies"); err != nil {
		return nil, err
	}
	if err := m.file(doc, p.Core); err != nil {
		return nil, err
	}
	if err := doc.VerifyContainers().Err(); err != nil {
		return nil, wrap("verify containers", err)
	}
	return m, nil
}

// file puts each body of the model in its container, a child of the document root.
func (m *Model) file(doc *decad.Document, core CoreKind) error {
	root := doc.Root()
	add := func(name string, bodies []*decad.Body) error {
		c, err := root.NewChild(name)
		if err != nil {
			return wrap("create container "+name, err)
		}
		for _, b := range bodies {
			if err := c.AddBody(b); err != nil {
				return wrap("file body in "+name, err)
			}
		}
		return nil
	}
	var corners, edges, centers, tiles, sleeves, bolts, nuts []*decad.Body
	for _, pc := range m.Corners {
		corners = append(corners, pc.Body)
		tiles = append(tiles, pc.Tiles...)
	}
	for _, pc := range m.Edges {
		edges = append(edges, pc.Body)
		tiles = append(tiles, pc.Tiles...)
	}
	for _, pc := range m.Centers {
		centers = append(centers, pc.Body)
		tiles = append(tiles, pc.Tiles...)
	}
	for _, s := range m.Stacks {
		sleeves = append(sleeves, s.Sleeve)
		bolts = append(bolts, s.Bolt.Body)
		nuts = append(nuts, s.Nut.Body)
	}
	groups := []struct {
		name   string
		bodies []*decad.Body
	}{
		{"Corners", corners}, {"Edges", edges}, {"Centers", centers}, {"Tiles", tiles}, {"Sleeves", sleeves},
	}
	for _, g := range groups {
		if err := add(g.name, g.bodies); err != nil {
			return err
		}
	}
	if core == CoreSphere {
		if err := add("Core Halves", m.CoreHalves[:]); err != nil {
			return err
		}
		if err := add("Keys", m.Keys[:]); err != nil {
			return err
		}
		for i := range m.JointBolts {
			bolts = append(bolts, m.JointBolts[i].Body)
			nuts = append(nuts, m.JointNuts[i].Body)
		}
	} else if err := add("Core", []*decad.Body{m.Spider}); err != nil {
		return err
	}
	if err := add("Bolts", bolts); err != nil {
		return err
	}
	return add("Nuts", nuts)
}
