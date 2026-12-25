package render

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/nandgate"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// The pictures that show where the rubber bands go draw the parts pale and each kind of band in its own colour, with the
// number it has in the README's table at both its ends.

var (
	paleBase = solidlens.RGB(.86, .88, .91)
	pale     = solidlens.RGB(.74, .77, .82)
)

// bandKind is a row of the README's table: its number and its colour.
type bandKind struct {
	number string
	color  color.NRGBA
}

var (
	returnKind = bandKind{"1", color.NRGBA{R: 214, G: 20, B: 110, A: 255}}
	buttonKind = bandKind{"2", color.NRGBA{R: 0, G: 125, B: 120, A: 255}}
)

func (k bandKind) solid() solidlens.Color {
	return solidlens.RGB(float64(k.color.R)/255, float64(k.color.G)/255, float64(k.color.B)/255)
}

// bandView is one picture of a band's place, before or after the band is on.
type bandView struct {
	view
	kind bandKind
	ends [2]r3.Vec
	on   bool
	near []solidlens.Model // what the picture is framed on, or nil for all of it
}

// raised lifts the button off its base, as it is held while its band goes on.
const raised = 26

func (m meshes) bandViews(ctx context.Context) ([]bandView, error) {
	gate := nandgate.Solve(nandgate.Released, nandgate.Released)
	rest := nandgate.Rest(false)
	var out []bandView
	for _, c := range []struct {
		file   string
		kind   bandKind
		band   nandgate.Band
		places []nandgate.Placement
		shift  func(nandgate.Placement) r3.Vec
		from   r3.Vec
		on     bool
	}{
		{"band-1-before", returnKind, nandgate.ReturnBand(gate, nandgate.WithA), nandgate.ModulePlacements(gate, nandgate.WithA), nil, r3.Vec{X: -.25, Y: -1, Z: .55}, false},
		{"band-1-on", returnKind, nandgate.ReturnBand(gate, nandgate.WithA), nandgate.ModulePlacements(gate, nandgate.WithA), nil, r3.Vec{X: -.25, Y: -1, Z: .55}, true},
		{"band-1-other-lane", returnKind, nandgate.ReturnBand(gate, nandgate.WithB), nandgate.ModulePlacements(gate, nandgate.WithB), nil, r3.Vec{X: -.25, Y: 1, Z: .55}, true},
		{"band-2-before", buttonKind, nandgate.ButtonBand(rest), nandgate.LatchPlacements(rest), liftButton, r3.Vec{X: -.45, Y: -1, Z: .3}, false},
		{"band-2-on", buttonKind, nandgate.ButtonBand(rest), nandgate.LatchPlacements(rest), nil, r3.Vec{X: -1, Y: -.55, Z: 1.1}, true},
	} {
		models, err := m.models(c.places, c.shift)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", c.file, err)
		}
		for i, p := range c.places {
			models[i].Material = solidlens.Matte(pale)
			if p.Source == "base" || p.Source == "latch base" {
				models[i].Material = solidlens.Matte(paleBase)
			}
			if p.Source == "button" && c.on { // cut just under the button, so that its post is left
				models[i].Clip = &solidlens.ClipPlane{Origin: r3.Vec{Z: nandgate.ButtonUnderside - 1}, Normal: r3.Vec{Z: 1},
					Cap: &solidlens.Material{Color: solidlens.RGB(.98, .72, .35), Unlit: true}}
			}
		}
		v := bandView{view{c.file, models, c.from, upZ, 1200, 675}, c.kind, [2]r3.Vec{c.band.From, c.band.To}, c.on, nil}
		if c.on {
			body, err := c.band.Build(ctx, decad.New())
			if err != nil {
				return nil, fmt.Errorf("%s: band: %w", c.file, err)
			}
			mesh, err := body.Tessellate(ctx, units.Millimeters(0.02), decad.WithVerification(decad.VerifyNone))
			if err != nil {
				return nil, fmt.Errorf("%s: band: %w", c.file, err)
			}
			band := renderkit.PartModel(mesh, c.kind.solid())
			v.models = append(v.models, band)
			if c.kind == buttonKind { // the far half of the button is of no interest here
				v.near = []solidlens.Model{band}
				for i, p := range c.places {
					if p.Source == "finger" {
						v.near = append(v.near, models[i])
					}
				}
			}
		} else if c.shift != nil {
			v.ends[0] = v.ends[0].Add(r3.Vec{Z: raised})
		}
		out = append(out, v)
	}
	return out, nil
}

func liftButton(p nandgate.Placement) r3.Vec {
	if p.Source == "button" {
		return r3.Vec{Z: raised}
	}
	return r3.Vec{}
}

// draw renders the view and puts the band's number at both its ends. Before the band is on, a line joins them.
func (v bandView) draw(ctx context.Context) (*image.RGBA, error) {
	scene := v.scene()
	if v.near != nil {
		scene.Camera = renderkit.FitCamera(scene.Camera, v.near, float64(v.width)/float64(v.height), .17)
	}
	img, err := solidlens.Render(ctx, scene, solidlens.Settings{Width: v.width, Height: v.height})
	if err != nil {
		return nil, err
	}
	bold, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return nil, err
	}
	face, err := opentype.NewFace(bold, &opentype.FaceOptions{Size: 26, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, err
	}
	defer func() { _ = face.Close() }()
	a, b := project(scene.Camera, v.ends[0], v.width, v.height), project(scene.Camera, v.ends[1], v.width, v.height)
	if !v.on {
		length := math.Hypot(b[0]-a[0], b[1]-a[1])
		for at := 0.0; at < length; at += 22 {
			stop := math.Min(at+13, length)
			line(img, along(a, b, at/length), along(a, b, stop/length), 5, v.kind.color)
		}
		disc(img, a, 6, v.kind.color)
		disc(img, b, 6, v.kind.color)
	}
	for _, p := range [][2]float64{a, b} {
		const down, radius = 74, 21
		label := [2]float64{p[0], p[1] + down}
		line(img, p, label, 3, v.kind.color)
		disc(img, label, radius+2, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		disc(img, label, radius, v.kind.color)
		d := font.Drawer{Dst: img, Src: image.White, Face: face}
		d.Dot = fixed.P(int(label[0])-d.MeasureString(v.kind.number).Round()/2, int(label[1])+9)
		d.DrawString(v.kind.number)
	}
	return img, nil
}

func (v bandView) write(ctx context.Context, dir string) error {
	img, err := v.draw(ctx)
	if err != nil {
		return err
	}
	file, err := os.Create(filepath.Join(dir, v.file+".png"))
	if err != nil {
		return err
	}
	if err := png.Encode(file, img); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func project(c solidlens.Camera, p r3.Vec, width, height int) [2]float64 {
	position := r3.Vec(c.Position)
	forward, _ := r3.Vec(c.Target).Sub(position).Normalize()
	right, _ := forward.Cross(r3.Vec(c.Up)).Normalize()
	up := right.Cross(forward)
	d := p.Sub(position)
	scale := float64(height) / 2 / math.Tan(c.FOV*math.Pi/360) / d.Dot(forward)
	return [2]float64{float64(width)/2 + d.Dot(right)*scale, float64(height)/2 - d.Dot(up)*scale}
}

func along(a, b [2]float64, t float64) [2]float64 {
	return [2]float64{a[0] + t*(b[0]-a[0]), a[1] + t*(b[1]-a[1])}
}

func fill(img *image.RGBA, ink color.NRGBA, points ...[2]float64) {
	r := vector.NewRasterizer(img.Rect.Dx(), img.Rect.Dy())
	r.MoveTo(float32(points[0][0]), float32(points[0][1]))
	for _, p := range points[1:] {
		r.LineTo(float32(p[0]), float32(p[1]))
	}
	r.ClosePath()
	r.Draw(img, img.Rect, image.NewUniform(ink), image.Point{})
}

func disc(img *image.RGBA, c [2]float64, radius float64, ink color.NRGBA) {
	points := make([][2]float64, 48)
	for i := range points {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(len(points)))
		points[i] = [2]float64{c[0] + radius*cos, c[1] + radius*sin}
	}
	fill(img, ink, points...)
}

func line(img *image.RGBA, a, b [2]float64, width float64, ink color.NRGBA) {
	length := math.Hypot(b[0]-a[0], b[1]-a[1])
	if length == 0 {
		return
	}
	x, y := -(b[1]-a[1])/length*width/2, (b[0]-a[0])/length*width/2
	fill(img, ink, [2]float64{a[0] + x, a[1] + y}, [2]float64{b[0] + x, b[1] + y}, [2]float64{b[0] - x, b[1] - y}, [2]float64{a[0] - x, a[1] - y})
}
