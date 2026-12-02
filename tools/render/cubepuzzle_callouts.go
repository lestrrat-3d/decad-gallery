package main

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// The names diagrams draw the cube's parts in light plastic, so that faces and edges read under the callouts, and
// number every named feature. A callout is a numbered circle with a leader line to a point on the real part.

var (
	namesPlastic = solidlens.RGB(.62, .64, .68)
	namesEdge    = solidlens.RGB(.08, .09, .11)
	namesInk     = color.NRGBA{R: 178, G: 24, B: 24, A: 255}
	namesWingInk = color.NRGBA{R: 18, G: 82, B: 200, A: 255}
	namesText    = color.NRGBA{R: 26, G: 38, B: 46, A: 255}
	namesCut     = color.NRGBA{R: 240, G: 228, B: 200, A: 255}
)

const (
	namesTitleBand   = 44  // pixels above the panels for the panel titles
	namesCaptionBand = 40  // pixels below the panels for a caption, when the diagram has one
	namesColumn      = 120 // pixels kept free of the part at each side of a panel for labels
	namesRadius      = 15  // callout circle radius in pixels
	namesHiddenSlack = 0.5 // mm: a hit this much nearer than the anchor hides the anchor
)

// cubeCallout is one numbered label in a panel. at is the point on the part that its leader line touches, in the cube
// frame of the shown parts. angle and length place the label: with length 0 the label goes outward from the part's
// projected centre; otherwise it goes length pixels from the anchor in the direction angle, in degrees
// counterclockwise from the image's +x.
type cubeCallout struct {
	n             int
	at            r3.Vec
	angle, length float64
}

// cubeShown is one part a panel draws, matched by name or role and moved by move.
type cubeShown struct {
	match func(cubePart) bool
	move  r3.Vec
}

// cubePanel is one view of a diagram: the parts, the viewing direction from the parts toward the camera, an optional
// section plane and the callouts.
type cubePanel struct {
	title    string
	shown    []cubeShown
	eye, up  r3.Vec
	clip     *solidlens.ClipPlane
	callouts []cubeCallout
}

// cubeName is one numbered row of a diagram's table. wing marks a candidate for what the owner calls "wings": its
// callout uses the second ink.
type cubeName struct {
	n    int
	name string
	wing bool
}

// cubeDiagram is one names image: its file, size, panels, numbered names and an optional caption. The panels fill
// rows of columns panels each; 0 puts them all in one row.
type cubeDiagram struct {
	file          string
	width, height int
	columns       int
	panels        []cubePanel
	names         []cubeName
	caption       string
}

// namesFaces holds the fonts of the diagrams.
type namesFaces struct{ title, number font.Face }

func newNamesFaces() (namesFaces, error) {
	regular, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return namesFaces{}, err
	}
	bold, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return namesFaces{}, err
	}
	title, err := opentype.NewFace(regular, &opentype.FaceOptions{Size: 22, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return namesFaces{}, err
	}
	number, err := opentype.NewFace(bold, &opentype.FaceOptions{Size: 17, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		_ = title.Close()
		return namesFaces{}, err
	}
	return namesFaces{title: title, number: number}, nil
}

func (f namesFaces) Close() {
	_ = f.title.Close()
	_ = f.number.Close()
}

// namesModel draws one mesh in the diagrams' light plastic with dark edges.
func namesModel(mesh solidlens.TriangleSource) solidlens.Model {
	return solidlens.Model{Mesh: mesh, Material: solidlens.Matte(namesPlastic),
		Edges: solidlens.Edges{Enabled: true, Color: namesEdge, Width: 1.2}}
}

// panelMeshes returns the shown parts of c moved into place, and the same meshes with the section plane applied. The
// panel draws the kept meshes, fits the camera to them and tests the anchors against them.
func (c *cubeMeshes) panelMeshes(p cubePanel) ([]solidlens.TriangleSource, []solidlens.TriangleSource, error) {
	var drawn, kept []solidlens.TriangleSource
	for _, s := range p.shown {
		found := false
		for _, part := range append(append([]cubePart{}, c.parts...), c.extra...) {
			if !s.match(part) {
				continue
			}
			found = true
			var mesh solidlens.TriangleSource = part.mesh
			if s.move != (r3.Vec{}) {
				mesh = renderkit.TransformedMesh{TriangleSource: part.mesh, Transform: cubeMove(s.move)}
			}
			drawn = append(drawn, mesh)
			if p.clip == nil {
				kept = append(kept, mesh)
				continue
			}
			clipped, err := solidlens.ClipMesh(mesh, *p.clip)
			if err != nil {
				return nil, nil, fmt.Errorf("clip %s for panel %q: %w", part.name, p.title, err)
			}
			kept = append(kept, clipped)
		}
		if !found {
			return nil, nil, fmt.Errorf("panel %q shows a part the cube does not have", p.title)
		}
	}
	return drawn, kept, nil
}

// panelCamera looks at the kept meshes from direction eye and fits them in a panel of pw x ph pixels, leaving the
// label columns free at both sides.
func panelCamera(p cubePanel, kept []solidlens.TriangleSource, pw, ph int) solidlens.Camera {
	low, high := sourceBounds(kept)
	center, span := low.Add(high).Scale(.5), high.Sub(low).Len()
	up := p.up
	if up == (r3.Vec{}) {
		up = r3.Vec{Z: 1}
	}
	eye, _ := p.eye.Normalize()
	camera := solidlens.Camera{Position: center.Add(eye.Scale(4 * span)), Target: center, Up: up, FOV: 30}
	var models []solidlens.Model
	for _, m := range kept {
		models = append(models, solidlens.Model{Mesh: m})
	}
	inner := float64(pw-2*namesColumn) / float64(ph)
	return renderkit.FitCamera(camera, models, inner, .07)
}

func sourceBounds(meshes []solidlens.TriangleSource) (r3.Vec, r3.Vec) {
	low := r3.Vec{X: math.Inf(1), Y: math.Inf(1), Z: math.Inf(1)}
	high := low.Scale(-1)
	for _, m := range meshes {
		for _, v := range m.Vertices() {
			low = r3.Vec{X: math.Min(low.X, v.X), Y: math.Min(low.Y, v.Y), Z: math.Min(low.Z, v.Z)}
			high = r3.Vec{X: math.Max(high.X, v.X), Y: math.Max(high.Y, v.Y), Z: math.Max(high.Z, v.Z)}
		}
	}
	return low, high
}

// anchorHidden reports whether a triangle of the kept meshes lies between the camera and the anchor, more than
// namesHiddenSlack in front of it. The meshes stand for the surface within their chord tolerance, so the slack keeps
// the anchor's own face from hiding it.
func anchorHidden(eye, at r3.Vec, kept []solidlens.TriangleSource) bool {
	dir := at.Sub(eye)
	length := dir.Len()
	limit := 1 - namesHiddenSlack/length
	for _, m := range kept {
		vertices := m.Vertices()
		for _, t := range m.Triangles() {
			if s, ok := rayTriangle(eye, dir, vertices[t[0]], vertices[t[1]], vertices[t[2]]); ok && s > 1e-9 && s < limit {
				return true
			}
		}
	}
	return false
}

// anchorOnPart reports whether the anchor lies on what the camera sees there: within namesHiddenSlack of a kept
// triangle along the line of sight, or on the section plane inside the cut face's loops.
func anchorOnPart(eye, at r3.Vec, kept []solidlens.TriangleSource, clip *solidlens.ClipPlane, loops [][]r3.Vec) bool {
	if clip != nil {
		n, _ := clip.Normal.Normalize()
		if math.Abs(at.Sub(clip.Origin).Dot(n)) < 1e-6 {
			return insideLoops(at, n, loops)
		}
	}
	dir := at.Sub(eye)
	length := dir.Len()
	for _, m := range kept {
		vertices := m.Vertices()
		for _, t := range m.Triangles() {
			s, ok := rayTriangle(eye, dir, vertices[t[0]], vertices[t[1]], vertices[t[2]])
			if ok && math.Abs(s-1)*length <= namesHiddenSlack {
				return true
			}
		}
	}
	return false
}

// insideLoops reports whether p, a point on the plane with normal n, has a non-zero winding number about the loops.
func insideLoops(p, n r3.Vec, loops [][]r3.Vec) bool {
	u, _ := n.Cross(r3.Vec{Z: 1}).Normalize()
	if u.Len() < .5 {
		u, _ = n.Cross(r3.Vec{X: 1}).Normalize()
	}
	v := n.Cross(u)
	winding := 0
	for _, loop := range loops {
		for i := range loop {
			a, b := loop[i].Sub(p), loop[(i+1)%len(loop)].Sub(p)
			ay, by := a.Dot(v), b.Dot(v)
			cross := a.Dot(u)*by - b.Dot(u)*ay
			switch {
			case ay <= 0 && by > 0 && cross > 0:
				winding++
			case ay > 0 && by <= 0 && cross < 0:
				winding--
			}
		}
	}
	return winding != 0
}

// rayTriangle returns the parameter s of the point eye + s dir where the line meets triangle abc (Moller-Trumbore).
// The barycentric bounds take a small tolerance, so a line through the edge two triangles share meets both.
func rayTriangle(eye, dir, a, b, c r3.Vec) (float64, bool) {
	const edge = 1e-7
	e1, e2 := b.Sub(a), c.Sub(a)
	p := dir.Cross(e2)
	det := e1.Dot(p)
	if math.Abs(det) < 1e-12 {
		return 0, false
	}
	inv := 1 / det
	tv := eye.Sub(a)
	u := tv.Dot(p) * inv
	if u < -edge || u > 1+edge {
		return 0, false
	}
	q := tv.Cross(e1)
	v := dir.Dot(q) * inv
	if v < -edge || u+v > 1+edge {
		return 0, false
	}
	return e2.Dot(q) * inv, true
}

// namesLabel is one placed callout: the anchor and the label centre in canvas pixels.
type namesLabel struct {
	n         int
	at, label [2]float64
	wing      bool
}

// placeLabels puts each callout's label in a panel whose top-left canvas corner is origin. A label with no fixed
// direction goes outward from centre to an ellipse round the part's projected box; then each label in turn swings
// round its anchor in 8 degree steps, up to 96 degrees either way, until it keeps clear of the labels before it and of
// the panel's edges.
func placeLabels(anchors [][2]float64, callouts []cubeCallout, box [4]float64, origin [2]float64, pw, ph int) [][2]float64 {
	cx, cy := (box[0]+box[2])/2, (box[1]+box[3])/2
	ax, ay := (box[2]-box[0])/2*1.15+40, (box[3]-box[1])/2*1.15+40
	var out [][2]float64
	for i, a := range anchors {
		c := callouts[i]
		var base float64
		var length float64
		if c.length > 0 {
			base, length = c.angle*math.Pi/180, c.length
		} else {
			dx, dy := a[0]-cx, -(a[1] - cy)
			if math.Hypot(dx, dy) < 1 {
				dy = 1
			}
			base = math.Atan2(dy, dx)
			// The distance from the anchor to the ellipse along the outward ray from the centre.
			ux, uy := math.Cos(base), math.Sin(base)
			r := 1 / math.Sqrt(ux*ux/(ax*ax)+uy*uy/(ay*ay))
			length = math.Max(r-math.Hypot(dx, dy), 50)
		}
		var chosen [2]float64
		for step := 0; step <= 24; step++ {
			delta := float64((step+1)/2) * 8 * math.Pi / 180
			if step%2 == 1 {
				delta = -delta
			}
			p := [2]float64{a[0] + length*math.Cos(base+delta), a[1] - length*math.Sin(base+delta)}
			chosen = p
			if labelFits(p, out, origin, pw, ph) {
				break
			}
		}
		out = append(out, chosen)
	}
	return out
}

func labelFits(p [2]float64, placed [][2]float64, origin [2]float64, pw, ph int) bool {
	m := float64(namesRadius + 4)
	if p[0] < origin[0]+m || p[0] > origin[0]+float64(pw)-m || p[1] < origin[1]+m || p[1] > origin[1]+float64(ph)-m {
		return false
	}
	for _, q := range placed {
		if math.Hypot(p[0]-q[0], p[1]-q[1]) < 2*namesRadius+6 {
			return false
		}
	}
	return true
}

// renderDiagram draws d from the meshes of c into an image.
func (c *cubeMeshes) renderDiagram(ctx context.Context, d cubeDiagram, faces namesFaces) (*image.RGBA, error) {
	wings := map[int]bool{}
	for _, n := range d.names {
		wings[n.n] = n.wing
	}
	caption := 0
	if d.caption != "" {
		caption = namesCaptionBand
	}
	cols := d.columns
	if cols == 0 {
		cols = len(d.panels)
	}
	rows := (len(d.panels) + cols - 1) / cols
	rowHeight := (d.height - caption) / rows
	pw, ph := d.width/cols, rowHeight-namesTitleBand
	canvas := image.NewRGBA(image.Rect(0, 0, d.width, d.height))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(solidlens.RGB(.88, .92, .95).NRGBA()), image.Point{}, draw.Src)
	var labels []namesLabel
	for i, p := range d.panels {
		drawn, kept, err := c.panelMeshes(p)
		if err != nil {
			return nil, err
		}
		camera := panelCamera(p, kept, pw, ph)
		var models []solidlens.Model
		for _, m := range kept {
			models = append(models, namesModel(m))
		}
		img, err := solidlens.Render(ctx, renderkit.Scene(camera, models), solidlens.Settings{Width: pw, Height: ph})
		if err != nil {
			return nil, fmt.Errorf("render panel %q: %w", p.title, err)
		}
		var loops [][]r3.Vec
		if p.clip != nil {
			if p.eye.Dot(p.clip.Normal) <= 0 {
				return nil, fmt.Errorf("%s, panel %q: the camera must look at the cut from the removed side", d.file, p.title)
			}
			for _, m := range drawn {
				l := sectionLoops(m, *p.clip)
				drawSection(img, camera, l)
				loops = append(loops, l...)
			}
		}
		x0, y0 := (i%cols)*pw, (i/cols)*rowHeight
		origin := [2]float64{float64(x0), float64(y0 + namesTitleBand)}
		draw.Draw(canvas, image.Rect(x0, y0+namesTitleBand, x0+pw, y0+namesTitleBand+ph), img, image.Point{}, draw.Src)
		drawer := font.Drawer{Dst: canvas, Src: image.NewUniform(namesText), Face: faces.title, Dot: fixed.P(x0+16, y0+30)}
		drawer.DrawString(p.title)

		box := [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
		for _, m := range kept {
			for _, v := range m.Vertices() {
				q := projectAnimationPoint(camera, v, pw, ph)
				box = [4]float64{math.Min(box[0], float64(q.X)), math.Min(box[1], float64(q.Y)),
					math.Max(box[2], float64(q.X)), math.Max(box[3], float64(q.Y))}
			}
		}
		box = [4]float64{box[0] + origin[0], box[1] + origin[1], box[2] + origin[0], box[3] + origin[1]}
		anchors := make([][2]float64, len(p.callouts))
		for j, co := range p.callouts {
			if anchorHidden(camera.Position, co.at, kept) {
				return nil, fmt.Errorf("%s, panel %q: callout %d at %v is hidden from the camera", d.file, p.title, co.n, co.at)
			}
			if !anchorOnPart(camera.Position, co.at, kept, p.clip, loops) {
				return nil, fmt.Errorf("%s, panel %q: callout %d at %v lies on no surface and no cut face", d.file, p.title, co.n, co.at)
			}
			q := projectPoint(camera, co.at, pw, ph)
			anchors[j] = [2]float64{q[0] + origin[0], q[1] + origin[1]}
		}
		for j, l := range placeLabels(anchors, p.callouts, box, origin, pw, ph) {
			labels = append(labels, namesLabel{n: p.callouts[j].n, at: anchors[j], label: l, wing: wings[p.callouts[j].n]})
		}
	}
	// Leaders first, then the circles over them, so that no leader crosses a number.
	for _, l := range labels {
		ink := namesInk
		if l.wing {
			ink = namesWingInk
		}
		dx, dy := l.label[0]-l.at[0], l.label[1]-l.at[1]
		dist := math.Hypot(dx, dy)
		end := [2]float64{l.label[0] - dx/dist*namesRadius, l.label[1] - dy/dist*namesRadius}
		fillLine(canvas, l.at, end, 3.4, color.NRGBA{R: 255, G: 255, B: 255, A: 200})
		fillLine(canvas, l.at, end, 1.8, ink)
		fillDisc(canvas, l.at, 5.5, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		fillDisc(canvas, l.at, 4, ink)
	}
	for _, l := range labels {
		ink := namesInk
		if l.wing {
			ink = namesWingInk
		}
		fillDisc(canvas, l.label, namesRadius, ink)
		fillDisc(canvas, l.label, namesRadius-2.5, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		text := fmt.Sprint(l.n)
		w := font.MeasureString(faces.number, text).Round()
		drawer := font.Drawer{Dst: canvas, Src: image.NewUniform(ink), Face: faces.number,
			Dot: fixed.P(int(math.Round(l.label[0]))-w/2, int(math.Round(l.label[1]))+6)}
		drawer.DrawString(text)
	}
	if d.caption != "" {
		drawer := font.Drawer{Dst: canvas, Src: image.NewUniform(namesText), Face: faces.title,
			Dot: fixed.P(16, d.height-14)}
		drawer.DrawString(d.caption)
	}
	return canvas, nil
}

// sectionLoops returns the closed loops where plane cuts the closed mesh. A vertex on the plane counts as kept, as in
// solidlens.ClipMesh. Each crossing edge gives one point, and each triangle that the plane crosses links the point
// where its boundary leaves the kept side to the point where it comes back, so the loops follow the mesh's winding:
// holes run against their outer loop.
func sectionLoops(mesh solidlens.TriangleSource, plane solidlens.ClipPlane) [][]r3.Vec {
	vertices := mesh.Vertices()
	removed := make([]bool, len(vertices))
	dist := make([]float64, len(vertices))
	for i, v := range vertices {
		dist[i] = v.Sub(plane.Origin).Dot(plane.Normal)
		removed[i] = dist[i] > 0
	}
	type edge [2]int
	key := func(a, b int) edge {
		if a > b {
			a, b = b, a
		}
		return edge{a, b}
	}
	point := map[edge]r3.Vec{}
	next := map[edge]edge{}
	var starts []edge
	for _, t := range mesh.Triangles() {
		var leave, enter edge
		var crossings int
		for k := range 3 {
			a, b := t[k], t[(k+1)%3]
			if removed[a] == removed[b] {
				continue
			}
			crossings++
			e := key(a, b)
			s := dist[a] / (dist[a] - dist[b])
			point[e] = vertices[a].Add(vertices[b].Sub(vertices[a]).Scale(s))
			if removed[b] {
				leave = e
			} else {
				enter = e
			}
		}
		if crossings != 2 {
			continue
		}
		next[leave] = enter
		starts = append(starts, leave)
	}
	used := map[edge]struct{}{}
	var loops [][]r3.Vec
	for _, s := range starts {
		if _, ok := used[s]; ok {
			continue
		}
		var loop []r3.Vec
		for e, ok := s, true; ok; e, ok = next[e] {
			if _, seen := used[e]; seen {
				break
			}
			used[e] = struct{}{}
			loop = append(loop, point[e])
		}
		if len(loop) >= 3 {
			loops = append(loops, loop)
		}
	}
	return loops
}

// drawSection fills the section loops on the panel image in the cut colour and draws their outlines. The camera looks
// from the removed side, so the cut face lies in front of every kept surface inside its outline.
func drawSection(img *image.RGBA, camera solidlens.Camera, loops [][]r3.Vec) {
	if len(loops) == 0 {
		return
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	r := vector.NewRasterizer(w, h)
	projected := make([][][2]float64, len(loops))
	for i, loop := range loops {
		for _, v := range loop {
			projected[i] = append(projected[i], projectPoint(camera, v, w, h))
		}
		r.MoveTo(float32(projected[i][0][0]), float32(projected[i][0][1]))
		for _, q := range projected[i][1:] {
			r.LineTo(float32(q[0]), float32(q[1]))
		}
		r.ClosePath()
	}
	r.Draw(img, b, image.NewUniform(namesCut), image.Point{})
	for _, loop := range projected {
		for j := range loop {
			fillLine(img, loop[j], loop[(j+1)%len(loop)], 1.3, namesEdge.NRGBA())
		}
	}
}

// projectPoint maps p to panel pixels the way solidlens projects it, without rounding.
func projectPoint(camera solidlens.Camera, p r3.Vec, width, height int) [2]float64 {
	forward, _ := camera.Target.Sub(camera.Position).Normalize()
	right, _ := forward.Cross(camera.Up).Normalize()
	up := right.Cross(forward)
	d := p.Sub(camera.Position)
	focal := float64(height) / (2 * math.Tan(camera.FOV*math.Pi/360))
	return [2]float64{float64(width)/2 + focal*d.Dot(right)/d.Dot(forward), float64(height)/2 - focal*d.Dot(up)/d.Dot(forward)}
}

func fillPath(dst *image.RGBA, points [][2]float64, ink color.NRGBA) {
	b := dst.Bounds()
	r := vector.NewRasterizer(b.Dx(), b.Dy())
	r.MoveTo(float32(points[0][0]), float32(points[0][1]))
	for _, p := range points[1:] {
		r.LineTo(float32(p[0]), float32(p[1]))
	}
	r.ClosePath()
	r.Draw(dst, b, image.NewUniform(ink), image.Point{})
}

func fillDisc(dst *image.RGBA, c [2]float64, radius float64, ink color.NRGBA) {
	const sides = 48
	points := make([][2]float64, sides)
	for i := range sides {
		a := 2 * math.Pi * float64(i) / sides
		points[i] = [2]float64{c[0] + radius*math.Cos(a), c[1] + radius*math.Sin(a)}
	}
	fillPath(dst, points, ink)
}

func fillLine(dst *image.RGBA, a, b [2]float64, width float64, ink color.NRGBA) {
	dx, dy := b[0]-a[0], b[1]-a[1]
	l := math.Hypot(dx, dy)
	if l == 0 {
		return
	}
	nx, ny := -dy/l*width/2, dx/l*width/2
	fillPath(dst, [][2]float64{{a[0] + nx, a[1] + ny}, {b[0] + nx, b[1] + ny}, {b[0] - nx, b[1] - ny}, {a[0] - nx, a[1] - ny}}, ink)
}
