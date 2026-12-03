package main

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/renderkit"
	"github.com/lestrrat-3d/decad-gallery/models/swisslever"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/solidlens"
	"github.com/lestrrat-3d/units"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Swiss lever animation: one whole turn of the crank and the escape wheel, which is 15 balance periods, at 24 frames
// a period and 960 × 540 pixels. Each period's balance and lever repeat, and the wheel and the crank move on one
// tooth, so after 15 periods every part is back where it started and the loop has no jump.
const (
	swissMotionPeriods   = 15
	swissMotionPerPeriod = 24
	swissMotionFrames    = swissMotionPeriods * swissMotionPerPeriod
	swissMotionWidth     = 960
	swissMotionHeight    = 540
	// swissMotionDelay is the time of one frame in hundredths of a second.
	swissMotionDelay = 4
)

// The drive cue: a clockwise arrow outside the crank's sweep, swissArrowRadius mm from the escape arbor, from
// swissArrowFrom to swissArrowTo (math angles), with the word "turn" beside it.
const (
	swissArrowRadius = 46.0
	swissArrowFrom   = -12 * math.Pi / 180
	swissArrowTo     = -78 * math.Pi / 180
)

var (
	swissArrowInk = color.NRGBA{R: 20, G: 82, B: 216, A: 255}
	swissHaloInk  = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	swissNoteInk  = color.NRGBA{R: 26, G: 38, B: 46, A: 255}
)

// swissMotionState returns the state of frame k of the animation: period k / swissMotionPerPeriod at phase
// (k mod swissMotionPerPeriod) / swissMotionPerPeriod, with the wheel angle carried on by one tooth for each whole
// period before it.
func swissMotionState(g swisslever.Geometry, k int) (swisslever.State, error) {
	period, frame := k/swissMotionPerPeriod, k%swissMotionPerPeriod
	s, err := g.StateAt(float64(frame) / swissMotionPerPeriod)
	if err != nil {
		return swisslever.State{}, err
	}
	s.WheelAngle += float64(period) * g.Pitch
	return s, nil
}

// swissMotionHidden lists the bodies the animation leaves out so the mechanism shows: the front plate (drawn apart as
// its stud), the front bearings and the bolts. The crank, its collar and the hairspring stay in.
var swissMotionHidden = swissFrontParts

// swissMover turns one body about a vertical axis by the math angle (counter-clockwise from +Z) that angle gives it.
type swissMover struct {
	name  string
	about r3.Vec
	angle func(now swisslever.State) float64
}

// swissMovers lists the moving bodies. The built bodies stand at the build pose of the movement's own State, which
// swisslever.Build backs off the last contact by swisslever.BuildBackoff; each mover turns a body from that pose to
// the state of the frame. The wheel, its arbor, the crank and its collar turn clockwise by φ, the lever by ψ, and
// the balance counter-clockwise by θ. A clockwise turn by a is a rotation by -a. The hairspring is not a rigid mover:
// swissHairspringMesh flexes it.
func (b *swissBuild) swissMovers() ([]swissMover, error) {
	g := b.geometry
	built := b.movement.State
	sign := 1.0
	if built.Phase > 0.5 {
		sign = -1
	}
	psi := built.LeverAngle
	switch built.LeverStage {
	case swisslever.LeverBanking:
		if psi > 0 {
			psi -= swisslever.BuildBackoff
		} else {
			psi += swisslever.BuildBackoff
		}
	case swisslever.LeverUnlock:
		psi += swisslever.BuildBackoff * sign
	case swisslever.LeverImpulse:
		psi -= swisslever.BuildBackoff * sign
	default:
		return nil, fmt.Errorf("unknown lever stage %q", built.LeverStage)
	}
	phi, _, err := g.WheelAt(psi, built.Phase <= 0.5)
	if err != nil {
		return nil, fmt.Errorf("wheel angle at the build pose: %w", err)
	}
	wheelBuilt := phi - swisslever.BuildBackoff
	wheel := func(now swisslever.State) float64 { return -(now.WheelAngle - wheelBuilt) }
	lever := func(now swisslever.State) float64 { return -(now.LeverAngle - psi) }
	balance := func(now swisslever.State) float64 { return now.BalanceAngle - built.BalanceAngle }
	o, p, s := r3.NewVec(g.O.X, g.O.Y, 0), r3.NewVec(g.P.X, g.P.Y, 0), r3.NewVec(g.B.X, g.B.Y, 0)
	return []swissMover{
		{swisslever.EscapeWheelName, o, wheel}, {swisslever.EscapeArborName, o, wheel},
		{swisslever.WindingCrankName, o, wheel}, {swisslever.CrankCollarName, o, wheel},
		{swisslever.LeverName, p, lever}, {swisslever.PalletArborName, p, lever},
		{swisslever.EntryStoneName, p, lever}, {swisslever.ExitStoneName, p, lever},
		{swisslever.BalanceStaffName, s, balance}, {swisslever.SafetyRollerName, s, balance},
		{swisslever.RollerTableName, s, balance}, {swisslever.BalanceWheelName, s, balance},
		{swisslever.HairspringRetainerName, s, balance},
	}, nil
}

// flexedMesh draws a hairspring mesh flexed for the balance angle theta: each vertex moves as
// swisslever.Geometry.HairspringFlex moves its XY point, and keeps its height.
type flexedMesh struct {
	solidlens.TriangleSource
	geometry *swisslever.Geometry
	theta    float64
}

func (m flexedMesh) Vertices() []r3.Vec {
	source := m.TriangleSource.Vertices()
	out := make([]r3.Vec, len(source))
	for i, v := range source {
		p := m.geometry.HairspringFlex(swisslever.Pt{X: v.X, Y: v.Y}, m.theta)
		out[i] = r3.NewVec(p.X, p.Y, v.Z)
	}
	return out
}

// swissHairspringMesh returns the hairspring, built relaxed with the balance at rest, flexed for the balance angle of
// now: its hub turns with the balance and its eye stays on the stud.
func (b *swissBuild) swissHairspringMesh(now swisslever.State) solidlens.TriangleSource {
	return flexedMesh{TriangleSource: b.meshes[swisslever.HairspringName], geometry: &b.geometry,
		theta: now.BalanceAngle}
}

// motionModels returns the models of the bodies f keeps, moved to state now.
func (b *swissBuild) motionModels(f bodyFilter, movers []swissMover, now swisslever.State) ([]solidlens.Model, error) {
	turn := map[string]swissMover{}
	for _, m := range movers {
		turn[m.name] = m
	}
	var out []solidlens.Model
	for _, nb := range b.named {
		if !f(nb.Name) {
			continue
		}
		if nb.Name == swisslever.HairspringName {
			model := b.swissModel(nb.Name, r3.Identity())
			model.Mesh = b.swissHairspringMesh(now)
			// Thin edges let the strip's colour show between its 1.2 mm gaps at the animation's scale.
			model.Edges.Width = 0.6
			out = append(out, model)
			continue
		}
		move := r3.Identity()
		if m, ok := turn[nb.Name]; ok {
			t, err := r3.RotationAround(m.about, r3.NewVec(0, 0, 1), units.Radians(m.angle(now)))
			if err != nil {
				return nil, fmt.Errorf("rotate %s: %w", nb.Name, err)
			}
			move = t
		}
		out = append(out, b.swissModel(nb.Name, move))
	}
	return out, nil
}

// swissStudModel returns the front plate cut just behind its inner face, which leaves the hairspring stud standing on
// its own, so the animation shows what holds the eye while the plate itself is left out.
func (b *swissBuild) swissStudModel() solidlens.Model {
	model := b.swissModel(swisslever.FrontPlateName, r3.Identity())
	inside := solidlens.Matte(swissColor(swisslever.FrontPlateName))
	model.Clip = &solidlens.ClipPlane{Origin: solidlens.Vec{Z: swisslever.FrontPlateInner - 0.05},
		Normal: solidlens.Vec{Z: 1}, Cap: &inside}
	return model
}

// swissDriveFaces holds the fonts of the drive cue.
type swissDriveFaces struct{ label, note font.Face }

func newSwissDriveFaces() (swissDriveFaces, error) {
	regular, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return swissDriveFaces{}, err
	}
	bold, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return swissDriveFaces{}, err
	}
	label, err := opentype.NewFace(bold, &opentype.FaceOptions{Size: 22, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return swissDriveFaces{}, err
	}
	note, err := opentype.NewFace(regular, &opentype.FaceOptions{Size: 16, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		_ = label.Close()
		return swissDriveFaces{}, err
	}
	return swissDriveFaces{label: label, note: note}, nil
}

func (f swissDriveFaces) Close() {
	_ = f.label.Close()
	_ = f.note.Close()
}

// drawSwissDrive draws the drive cue over a frame: the clockwise arrow with the word "turn" outside the crank's sweep
// at height z, 37.25 mm (the Crank Collar's top plus 1), just under the arm's front face. It stays put, because the
// hand keeps the crank turning all the time.
func drawSwissDrive(canvas *image.RGBA, camera solidlens.Camera, g swisslever.Geometry, z float64,
	faces swissDriveFaces) {
	w, h := canvas.Bounds().Dx(), canvas.Bounds().Dy()
	at := func(r, a float64) [2]float64 {
		return projectPoint(camera, r3.NewVec(g.O.X+r*math.Cos(a), g.O.Y+r*math.Sin(a), z), w, h)
	}
	const steps = 48
	var arc [][2]float64
	for i := 0; i <= steps; i++ {
		arc = append(arc, at(swissArrowRadius, swissArrowFrom+(swissArrowTo-swissArrowFrom)*float64(i)/steps))
	}
	// The head points along the clockwise tangent at the arc's end.
	tip := at(swissArrowRadius, swissArrowTo-0.16)
	wing1 := at(swissArrowRadius+3.5, swissArrowTo+0.01)
	wing2 := at(swissArrowRadius-3.5, swissArrowTo+0.01)
	for _, pass := range []struct {
		width float64
		ink   color.NRGBA
		grow  float64
	}{{8, swissHaloInk, 2.5}, {4, swissArrowInk, 0}} {
		for i := 1; i < len(arc); i++ {
			fillLine(canvas, arc[i-1], arc[i], pass.width, pass.ink)
		}
		fillPath(canvas, grownTriangle(tip, wing1, wing2, pass.grow), pass.ink)
	}

	label := "turn"
	mid := at(swissArrowRadius+9, (swissArrowFrom+swissArrowTo)/2)
	x, y := int(math.Round(mid[0])), int(math.Round(mid[1]))+8
	for _, d := range [][2]int{{-2, 0}, {2, 0}, {0, -2}, {0, 2}, {-1, -1}, {1, 1}, {-1, 1}, {1, -1}} {
		drawer := font.Drawer{Dst: canvas, Src: image.NewUniform(swissHaloInk), Face: faces.label,
			Dot: fixed.P(x+d[0], y+d[1])}
		drawer.DrawString(label)
	}
	drawer := font.Drawer{Dst: canvas, Src: image.NewUniform(swissArrowInk), Face: faces.label, Dot: fixed.P(x, y)}
	drawer.DrawString(label)

	for i, line := range swissDriveNotes {
		note := font.Drawer{Dst: canvas, Src: image.NewUniform(swissNoteInk), Face: faces.note,
			Dot: fixed.P(14, 30+21*i)}
		note.DrawString(line)
	}
}

// swissDriveNotes is the text in the left margin of every frame, each line short enough to stay clear of the plate.
var swissDriveNotes = []string{
	"The power comes only from your",
	"hand: turn the crank clockwise,",
	"about one turn in 8.7 s.",
	"",
	"The escape wheel and the crank",
	"move only when the lever lets",
	"a tooth pass, twice a swing.",
	"",
	"The hairspring winds and",
	"unwinds and brings the",
	"balance back on each swing.",
	"The model does not run",
	"by itself.",
}

// grownTriangle returns triangle a, b, c pushed out from its centre by grow pixels at each corner.
func grownTriangle(a, b, c [2]float64, grow float64) [][2]float64 {
	cx, cy := (a[0]+b[0]+c[0])/3, (a[1]+b[1]+c[1])/3
	out := make([][2]float64, 3)
	for i, p := range [][2]float64{a, b, c} {
		dx, dy := p[0]-cx, p[1]-cy
		l := math.Hypot(dx, dy)
		out[i] = [2]float64{p[0] + dx/l*grow, p[1] + dy/l*grow}
	}
	return out
}

// renderSwissMotion writes the animation: frames frames of swissMotionState, seen from the front with the bodies of
// swissMotionHidden left out. The crank and its collar turn with the wheel, the hairspring flexes with the balance
// about its eye on the stud, and the drive cue marks the crank.
func renderSwissMotion(ctx context.Context, output string, width, height, frames int) error {
	b, err := buildSwiss(ctx)
	if err != nil {
		return err
	}
	faces, err := newSwissDriveFaces()
	if err != nil {
		return err
	}
	defer faces.Close()
	keep := without(swissMotionHidden...)
	movers, err := b.swissMovers()
	if err != nil {
		return err
	}
	// The camera frames the swing's two ends, with the crank at four quarters of its turn, so nothing leaves the image.
	var framing []solidlens.Model
	for _, k := range []int{0, swissMotionPerPeriod / 2, 4 * swissMotionPerPeriod, 8 * swissMotionPerPeriod,
		11 * swissMotionPerPeriod} {
		s, err := swissMotionState(b.geometry, k)
		if err != nil {
			return err
		}
		models, err := b.motionModels(keep, movers, s)
		if err != nil {
			return err
		}
		framing = append(framing, models...)
	}
	camera := swissCamera(framing, swissFrontDir, float64(width)/float64(height))
	_, collarTop := meshBounds(b.meshes[swisslever.CrankCollarName])
	stud := b.swissStudModel()
	background := solidlens.RGB(.94, .96, .98).NRGBA()
	var rendered []image.Image
	for frame := range frames {
		if err := ctx.Err(); err != nil {
			return err
		}
		state, err := swissMotionState(b.geometry, frame)
		if err != nil {
			return err
		}
		models, err := b.motionModels(keep, movers, state)
		if err != nil {
			return err
		}
		models = append(models, stud)
		img, err := solidlens.Render(ctx, renderkit.Scene(camera, models), solidlens.Settings{Width: width, Height: height})
		if err != nil {
			return fmt.Errorf("render frame %d: %w", frame, err)
		}
		canvas := image.NewRGBA(img.Bounds())
		draw.Draw(canvas, canvas.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)
		draw.Draw(canvas, canvas.Bounds(), img, image.Point{}, draw.Over)
		drawSwissDrive(canvas, camera, b.geometry, collarTop.Z+1, faces)
		const toDegrees = 180 / math.Pi
		caption(canvas, basicfont.Face7x13, fmt.Sprintf(
			"Balance %6.1f deg    Lever %5.1f deg    Wheel and crank %6.2f deg (clockwise)",
			state.BalanceAngle*toDegrees, state.LeverAngle*toDegrees, state.WheelAngle*toDegrees), 8, height-8)
		rendered = append(rendered, canvas)
	}
	return writeWheelGIF(output, encodeMotionGIF(rendered, width, height, swissMotionDelay))
}
