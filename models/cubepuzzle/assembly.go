package cubepuzzle

import (
	"context"
	"fmt"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/decad-gallery/models/fastener"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// tileCount is the number of tiles of the cube: three per corner, two per edge and one per center.
const tileCount = 54

// Piece is one corner, edge or center with its tiles. Dir is the corner sign vector, the edge direction or the
// center axis. Axis is the rotation axis of the placement table row and Angle its angle in radians; both are zero for
// the canonical piece.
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

// Model is the built cube puzzle. CoreHalves, Keys, JointBolts and JointNuts are nil for CoreSpider, and Spider is
// nil for CoreSphere.
type Model struct {
	Corners    [8]Piece
	Edges      [12]Piece
	Centers    [6]Piece
	Stacks     [6]Stack
	CoreHalves [2]*decad.Body
	Keys       [2]*decad.Body
	Spider     *decad.Body
	JointBolts [2]*fastener.Bolt
	JointNuts  [2]*fastener.Nut
	Sketches   []*sketch.Sketch
	Dimensions Dimensions
}

// placer copies canonical pieces and tiles into their table positions.
type placer struct {
	ctx    context.Context
	tile   *decad.Body
	placed int
}

// table places one canonical piece at every row of a placement table and its tiles in the pockets of each copy.
func (pl *placer) table(kind string, canonical *decad.Body, poses []pocketPose, rots []rotation,
	targets []r3.Vec, out []Piece) error {
	for i, r := range rots {
		if err := checkCtx(pl.ctx, kind+" placement"); err != nil {
			return err
		}
		body := canonical
		if i > 0 {
			var err error
			if body, err = copyRotated(pl.ctx, canonical, r); err != nil {
				return wrap(fmt.Sprintf("copy %s %d", kind, i), err)
			}
		}
		piece := Piece{Body: body, Dir: targets[i]}
		if r.degrees != 0 {
			piece.Axis = r.axis
			piece.Angle = r.degrees * math.Pi / 180
		}
		for j, pose := range poses {
			tile, err := copyTile(pl.ctx, pl.tile, pose, r, pl.placed == tileCount-1)
			if err != nil {
				return wrap(fmt.Sprintf("place tile %d of %s %d", j, kind, i), err)
			}
			pl.placed++
			piece.Tiles = append(piece.Tiles, tile)
		}
		out[i] = piece
	}
	return nil
}

// Build builds the cube puzzle in doc: the 26 pieces with their 54 tiles, the six center stacks and the core, each
// body filed in its container.
func Build(ctx context.Context, doc *decad.Document, p Params) (*Model, error) {
	if ctx == nil {
		return nil, fmt.Errorf("cubepuzzle: context must not be nil")
	}
	if doc == nil {
		return nil, fmt.Errorf("cubepuzzle: document must not be nil")
	}
	dm, err := p.Derive()
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("cubepuzzle: before creating geometry: %w", err)
	}
	m := &Model{Dimensions: dm}

	tile, sks, err := tileBody(ctx, doc, p)
	if err != nil {
		return nil, err
	}
	corner, csks, err := cornerPiece(ctx, doc, p, dm)
	if err != nil {
		return nil, err
	}
	sks = append(sks, csks...)
	edge, esks, err := edgePiece(ctx, doc, p, dm)
	if err != nil {
		return nil, err
	}
	sks = append(sks, esks...)
	center, nsks, err := centerPiece(ctx, doc, p, dm)
	if err != nil {
		return nil, err
	}
	sks = append(sks, nsks...)

	pl := &placer{ctx: ctx, tile: tile}
	if err := pl.table("corner", corner, cornerPoses, cornerRotations[:], cornerTargets[:], m.Corners[:]); err != nil {
		return nil, err
	}
	if err := pl.table("edge", edge, edgePoses, edgeRotations[:], edgeTargets[:], m.Edges[:]); err != nil {
		return nil, err
	}
	if err := pl.table("center", center, centerPoses, centerRotations[:], centerTargets[:], m.Centers[:]); err != nil {
		return nil, err
	}

	for i := range m.Stacks {
		stack, ssks, err := stackFor(ctx, doc, dm, i)
		if err != nil {
			return nil, err
		}
		m.Stacks[i] = stack
		sks = append(sks, ssks...)
	}
	if p.Core == CoreSphere {
		k, ksks, err := coreK(ctx, doc, p, dm)
		if err != nil {
			return nil, err
		}
		m.CoreHalves, m.Keys, m.JointBolts, m.JointNuts = k.Halves, k.Keys, k.JointBolts, k.JointNuts
		sks = append(sks, ksks...)
	} else {
		spider, ssks, err := coreS(ctx, doc, p, dm)
		if err != nil {
			return nil, err
		}
		m.Spider = spider
		sks = append(sks, ssks...)
	}
	m.Sketches = sks

	if err := fileBodies(doc, m, p.Core); err != nil {
		return nil, wrap("containers", err)
	}
	if err := doc.VerifyContainers().Err(); err != nil {
		return nil, wrap("verify containers", err)
	}
	return m, nil
}

// bodyGroup is a container name and the bodies filed in it.
type bodyGroup struct {
	name   string
	bodies []*decad.Body
}

// fileBodies files every body of the model in its container, each a child of the document root.
func fileBodies(doc *decad.Document, m *Model, core CoreKind) error {
	root := doc.Root()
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
	for _, st := range m.Stacks {
		sleeves = append(sleeves, st.Sleeve)
		bolts = append(bolts, st.Bolt.Body)
		nuts = append(nuts, st.Nut.Body)
	}
	groups := []bodyGroup{
		{"Corners", corners}, {"Edges", edges}, {"Centers", centers}, {"Tiles", tiles}, {"Sleeves", sleeves},
	}
	if core == CoreSphere {
		for i := range m.JointBolts {
			bolts = append(bolts, m.JointBolts[i].Body)
			nuts = append(nuts, m.JointNuts[i].Body)
		}
		groups = append(groups, bodyGroup{"Core Halves", m.CoreHalves[:]}, bodyGroup{"Keys", m.Keys[:]})
	} else {
		groups = append(groups, bodyGroup{"Core", []*decad.Body{m.Spider}})
	}
	groups = append(groups, bodyGroup{"Bolts", bolts}, bodyGroup{"Nuts", nuts})
	for _, g := range groups {
		c, err := root.NewChild(g.name)
		if err != nil {
			return fmt.Errorf("create container %s: %w", g.name, err)
		}
		for _, b := range g.bodies {
			if err := c.AddBody(b); err != nil {
				return fmt.Errorf("file body in %s: %w", g.name, err)
			}
		}
	}
	return nil
}
