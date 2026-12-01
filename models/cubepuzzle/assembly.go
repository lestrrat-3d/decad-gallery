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

// Piece is a corner, edge or center body with its tiles.
type Piece struct {
	// Body is the piece with its tile pockets cut.
	Body *decad.Body
	// Tiles are the piece's tiles, in the pocket order of its canonical pose list.
	Tiles []*decad.Body
	// Dir is the piece's direction: the corner sign vector, the edge direction or the center axis.
	Dir r3.Vec
	// Axis is the rotation axis from the canonical piece, and the zero vector for the canonical piece.
	Axis r3.Vec
	// Angle is the rotation angle in radians, and 0 for the canonical piece.
	Angle float64
}

// Stack is the sleeve, bolt and nut of one center.
type Stack struct {
	Sleeve *decad.Body
	Bolt   *fastener.Bolt
	Nut    *fastener.Nut
	Site   m2fastener.Site
}

// Model is a built cube puzzle. CoreHalves, Keys, JointBolts and JointNuts are nil for CoreSpider, and Spider is nil
// for CoreSphere.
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

	// Sketches holds every verified sketch of the model's own geometry.
	Sketches   []*sketch.Sketch
	Dimensions Dimensions
}

// Build builds the cube puzzle into doc and files every body in its container.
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
	if err := buildPieces(ctx, doc, p, dm, m); err != nil {
		return nil, err
	}
	if err := checkCtx(ctx, "before stacks"); err != nil {
		return nil, err
	}
	for i := range m.Stacks {
		if err := checkCtx(ctx, "before stack"); err != nil {
			return nil, err
		}
		st, sks, err := stackFor(ctx, doc, dm, i)
		if err != nil {
			return nil, err
		}
		m.Stacks[i] = st
		m.Sketches = append(m.Sketches, sks...)
	}
	if err := checkCtx(ctx, "before core"); err != nil {
		return nil, err
	}
	switch p.Core {
	case CoreSphere:
		core, sks, err := coreK(ctx, doc, p, dm)
		if err != nil {
			return nil, err
		}
		m.CoreHalves, m.Keys, m.JointBolts, m.JointNuts = core.Halves, core.Keys, core.JointBolts, core.JointNuts
		m.Sketches = append(m.Sketches, sks...)
	case CoreSpider:
		spider, sks, err := coreS(ctx, doc, p, dm)
		if err != nil {
			return nil, err
		}
		m.Spider = spider
		m.Sketches = append(m.Sketches, sks...)
	}
	if err := checkCtx(ctx, "before containers"); err != nil {
		return nil, err
	}
	if err := fileBodies(doc, m, p.Core); err != nil {
		return nil, err
	}
	if err := doc.VerifyContainers().Err(); err != nil {
		return nil, wrap("verify containers", err)
	}
	return m, nil
}

// pieceSpec describes one family of pieces for placement.
type pieceSpec struct {
	name      string
	canonical *decad.Body
	poses     []pocketPose
	rotations []rotation
	targets   []r3.Vec
}

// buildPieces builds the canonical tile, corner, edge and center, then the 26 pieces with their 54 tiles.
func buildPieces(ctx context.Context, doc *decad.Document, p Params, dm Dimensions, m *Model) error {
	tile, sks, err := tileBody(ctx, doc, p)
	if err != nil {
		return err
	}
	m.Sketches = append(m.Sketches, sks...)
	if err := checkCtx(ctx, "before corner"); err != nil {
		return err
	}
	corner, sks, err := cornerPiece(ctx, doc, p, dm)
	if err != nil {
		return err
	}
	m.Sketches = append(m.Sketches, sks...)
	if err := checkCtx(ctx, "before edge"); err != nil {
		return err
	}
	edge, sks, err := edgePiece(ctx, doc, p, dm)
	if err != nil {
		return err
	}
	m.Sketches = append(m.Sketches, sks...)
	if err := checkCtx(ctx, "before center"); err != nil {
		return err
	}
	center, sks, err := centerPiece(ctx, doc, p, dm)
	if err != nil {
		return err
	}
	m.Sketches = append(m.Sketches, sks...)

	specs := []pieceSpec{
		{"corner", corner, cornerPoses, cornerRotations[:], dm.CornerSigns[:]},
		{"edge", edge, edgePoses, edgeRotations[:], dm.EdgeDirs[:]},
		{"center", center, centerPoses, centerRotations[:], dm.CenterAxes[:]},
	}
	total := len(cornerRotations)*len(cornerPoses) + len(edgeRotations)*len(edgePoses) +
		len(centerRotations)*len(centerPoses)
	placed := 0
	for _, spec := range specs {
		for i, r := range spec.rotations {
			if err := checkCtx(ctx, "before "+spec.name+" placement"); err != nil {
				return err
			}
			body := spec.canonical
			if i > 0 {
				if body, err = copyRotated(ctx, spec.canonical, r); err != nil {
					return wrap(fmt.Sprintf("%s %d", spec.name, i), err)
				}
			}
			piece := Piece{Body: body, Dir: spec.targets[i], Axis: r3.Vec{}}
			if r.degrees != 0 {
				piece.Axis, piece.Angle = r.axis, r.degrees*math.Pi/180
			}
			for j, pose := range spec.poses {
				placed++
				t, err := copyTile(ctx, tile, pose, r, placed == total)
				if err != nil {
					return wrap(fmt.Sprintf("%s %d tile %d", spec.name, i, j), err)
				}
				piece.Tiles = append(piece.Tiles, t)
			}
			switch spec.name {
			case "corner":
				m.Corners[i] = piece
			case "edge":
				m.Edges[i] = piece
			default:
				m.Centers[i] = piece
			}
		}
	}
	return nil
}

// container is a named group of bodies in the document root.
type container struct {
	name   string
	bodies []*decad.Body
}

// fileBodies files every body of m in its container, a child of the document root.
func fileBodies(doc *decad.Document, m *Model, core CoreKind) error {
	var corners, edges, centers, tiles, sleeves, bolts, nuts []*decad.Body
	add := func(dst *[]*decad.Body, pieces []Piece, tiled bool) {
		for _, pc := range pieces {
			*dst = append(*dst, pc.Body)
			if tiled {
				tiles = append(tiles, pc.Tiles...)
			}
		}
	}
	add(&corners, m.Corners[:], true)
	add(&edges, m.Edges[:], true)
	add(&centers, m.Centers[:], true)
	for _, st := range m.Stacks {
		sleeves = append(sleeves, st.Sleeve)
		bolts = append(bolts, st.Bolt.Body)
		nuts = append(nuts, st.Nut.Body)
	}
	groups := []container{
		{"Corners", corners}, {"Edges", edges}, {"Centers", centers}, {"Tiles", tiles}, {"Sleeves", sleeves},
	}
	switch core {
	case CoreSphere:
		for i := range m.JointBolts {
			bolts = append(bolts, m.JointBolts[i].Body)
			nuts = append(nuts, m.JointNuts[i].Body)
		}
		groups = append(groups,
			container{"Core Halves", m.CoreHalves[:]}, container{"Keys", m.Keys[:]})
	default:
		groups = append(groups, container{"Core", []*decad.Body{m.Spider}})
	}
	groups = append(groups, container{"Bolts", bolts}, container{"Nuts", nuts})
	root := doc.Root()
	for _, g := range groups {
		c, err := root.NewChild(g.name)
		if err != nil {
			return wrap("create container "+g.name, err)
		}
		for _, b := range g.bodies {
			if err := c.AddBody(b); err != nil {
				return wrap("file body in "+g.name, err)
			}
		}
	}
	return nil
}
