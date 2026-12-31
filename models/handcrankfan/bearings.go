package handcrankfan

import (
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/ballbearing"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// Shaft, bearing and spline dimensions in mm. Every shaft is 8 across, the 4.0 radius bore of a 608-2RS bearing (8 bore,
// 22 outside diameter, 7 wide) with no clearance. Each bearing sits in a round seat pressFit (0.05) larger than its
// outside radius, 7.4 deep, behind a relief bore that frees the inner ring. Three grooves along the shaft take three
// teeth in a gear's bore, so six faces carry the torque and the round shaft still slides through every bore.
const (
	shaftRadius  = 4.0 // the bearing's bore radius: a shaft in a purchased bearing has no clearance
	seatRadius   = 11 + pressFit
	seatDepth    = 7.4
	reliefRadius = 9.5
	reliefDepth  = 2.1
	shaftHole    = 4.4 // the plain hole between two bearings: the shaft's radius plus the Regular fit and its margin

	grooveFlor = 2.9 // radius of a groove's floor
	grooveHalf = 1.0 // half the width of a groove
)

// shaftAxis is one shaft's line. at(t) is the point t along it, and e1 and e2 span the plane across it.
type shaftAxis struct{ point, dir, e1, e2 r3.Vec }

func (a shaftAxis) at(t float64) r3.Vec { return a.point.Add(a.dir.Scale(t)) }

// The crank shaft and the drive shaft are measured by X, the fan shaft by the distance behind the apex (-Y).
var (
	crankSpline = shaftAxis{r3.Vec{Z: crankHeight}, r3.Vec{X: 1}, r3.Vec{Y: 1}, r3.Vec{Z: 1}}
	driveSpline = shaftAxis{r3.Vec{Z: axisHeight}, r3.Vec{X: 1}, r3.Vec{Y: 1}, r3.Vec{Z: 1}}
	fanSpline   = shaftAxis{r3.Vec{Z: axisHeight}, r3.Vec{Y: -1}, r3.Vec{X: 1}, r3.Vec{Z: 1}}
)

// spokeFrame is the plane at t whose U axis points out from the shaft's axis at three equal steps from the first spoke
// (angle k * 120 degrees plus 90) and whose normal is the shaft's direction.
func (a shaftAxis) spokeFrame(t float64, k int) r3.Frame {
	phi := math.Pi/2 + 2*math.Pi*float64(k)/3
	u := a.e1.Scale(math.Cos(phi)).Add(a.e2.Scale(math.Sin(phi)))
	return frame(a.at(t), u, a.dir.Cross(u))
}

// grooves cuts the three grooves into shaft from t = from to t = to, which must run past the shaft's end or sit inside it.
func (b *builder) grooves(shaft *decad.Body, a shaftAxis, from, to float64) *decad.Body {
	for k := range 3 {
		shaft = b.cut(shaft, b.panel(a.spokeFrame(from, k), grooveFlor, -grooveHalf, shaftRadius+1.5, grooveHalf, to-from))
	}
	return shaft
}

// plainLength is the round shaft running length back from the plane at t along a.
func (b *builder) plainLength(a shaftAxis, t, length float64) *decad.Body {
	s := b.section(a.spokeFrame(t, 0))
	circle(s, 0, 0, shaftRadius)
	selected := b.profile(s, 0)
	if selected == nil {
		return nil
	}
	body, err := decad.Extrude(b.doc, s, selected, decad.Distance{D: units.Millimeters(length), Dir: decad.Against}).Do(b.ctx)
	b.fail("extrude plain shaft", err)
	return body
}

// groovedLength is the shaft with its three grooves running length on from the plane at t along a.
func (b *builder) groovedLength(a shaftAxis, t, length float64) *decad.Body {
	s := b.section(a.spokeFrame(t, 0))
	if s == nil {
		return nil
	}
	circle(s, 0, 0, shaftRadius)
	for k := range 3 {
		sin, cos := math.Sincos(2 * math.Pi * float64(k) / 3)
		var corners [4]*sketch.Point
		for i, q := range [4][2]float64{
			{grooveFlor, -grooveHalf}, {shaftRadius + 1.5, -grooveHalf},
			{shaftRadius + 1.5, grooveHalf}, {grooveFlor, grooveHalf},
		} {
			u, v := q[0]*cos-q[1]*sin, q[0]*sin+q[1]*cos
			corners[i] = s.CreatePoint(u, v)
			s.AddConstraint(
				sketch.NewHorizontalDistance(s.Origin(), corners[i], u),
				sketch.NewVerticalDistance(s.Origin(), corners[i], v),
			)
		}
		for i := range corners {
			s.CreateLine(corners[i], corners[(i+1)%len(corners)])
		}
	}
	// The grooves' outer ends are regions of their own, all smaller than the grooved disc.
	selected := b.largestProfile(s)
	if selected == nil {
		return nil
	}
	body, err := decad.Extrude(b.doc, s, selected, decad.Distance{D: units.Millimeters(length), Dir: decad.Along}).Do(b.ctx)
	b.fail("extrude grooved shaft", err)
	return body
}

// splineCut cuts a spline bore, a round bore with three teeth, from host between t = from and t = from + length. The
// bore is clearance larger than the shaft, and each tooth clears its groove by clearance on the floor and on each side.
func (b *builder) splineCut(host *decad.Body, a shaftAxis, from, length, clearance float64) *decad.Body {
	bore := shaftRadius + clearance
	tool := b.cylinder(a.spokeFrame(from, 0), bore, length)
	for k := range 3 {
		tool = b.cut(tool, b.panel(a.spokeFrame(from-1, k), grooveFlor+clearance, -(grooveHalf-clearance), bore+1,
			grooveHalf-clearance, length+2))
	}
	return b.cut(host, tool)
}

// hole cuts a round hole of radius r about the shaft's axis from host between t0 and t1.
func (b *builder) hole(host *decad.Body, a shaftAxis, r, t0, t1 float64) *decad.Body {
	return b.cut(host, b.cylinder(a.spokeFrame(t0, 0), r, t1-t0))
}

// seat cuts a bearing seat into host: the round pocket between pocket0 and pocket1 and a relief bore between relief0
// and relief1 that frees the inner ring where the pocket's floor is.
func (b *builder) seat(host *decad.Body, a shaftAxis, pocket0, pocket1, relief0, relief1 float64) *decad.Body {
	host = b.hole(host, a, seatRadius, pocket0, pocket1)
	return b.hole(host, a, reliefRadius, relief0, relief1)
}

// funnelSeat cuts a bearing seat between floor and mouth whose relief is a 45° cone from the seat's floor down to the
// plain hole, away from the mouth. A piece that prints with the mouth on the bed has vertical pocket walls, a ledge
// 1.55 wide for the bearing and a cone no flatter than 45° for a ceiling, so the seat needs no support.
func (b *builder) funnelSeat(host *decad.Body, a shaftAxis, floor, mouth float64) *decad.Body {
	host = b.hole(host, a, seatRadius, math.Min(floor, mouth), math.Max(floor, mouth))
	depth := reliefRadius - shaftHole
	from, narrow := floor-0.1, decad.CapEnd
	if mouth > floor {
		// The cone narrows toward smaller t, so its narrow end is the start cap.
		from, narrow = floor-depth-0.1, decad.CapStart
	}
	cone := b.cylinder(a.spokeFrame(from, 0), reliefRadius, depth+0.2)
	if b.err != nil || cone == nil {
		return nil
	}
	chamfered, err := decad.Chamfer(cone, decad.Edges(decad.OuterLoopOf(narrow(cone))), units.Millimeters(depth)).Do(b.ctx)
	b.fail("chamfer relief cone", err)
	return b.cut(host, chamfered)
}

// bearing builds the 608-2RS envelope that sits on the shaft from t to t + 7.
func (b *builder) bearing(a shaftAxis, t float64) *decad.Body {
	if b.err != nil {
		return nil
	}
	f := a.spokeFrame(t, 0)
	m, err := ballbearing.Build(b.ctx, b.doc, ballbearing.Params{
		BoreDiameter: 8, OuterDiameter: 22, Width: 7, Placement: &f})
	b.fail("build bearing", err)
	if err != nil {
		return nil
	}
	b.a.Sketches = append(b.a.Sketches, m.Sketch)
	return m.Body
}

// bearingSite is one bearing: its part name, the shaft it carries and where it starts along that shaft.
type bearingSite struct {
	name   string
	axis   shaftAxis
	at     float64
	holder string // the gearbox piece whose seat holds it
}

// bearingSetback is how far a bearing's open-side face sits inside its seat's mouth: the seat is seatDepth deep, the
// bearing 7 wide and the floor gap tightFit.
const bearingSetback = seatDepth - 7 - tightFit

// bearingSites are the seven bearings: one in the post for each of the crank and drive shafts, one in the crank-side
// wall for each of them, one in the crank block, and two for the fan shaft.
var bearingSites = [...]bearingSite{
	{"bearing-crank-post", crankSpline, boxLeftX + bearingSetback, "gearbox-post"},
	{"bearing-drive-post", driveSpline, boxLeftX + bearingSetback, "gearbox-post"},
	{"bearing-crank-wall", crankSpline, crankWallX + bearingSetback, "gearbox-crank-wall"},
	{"bearing-drive-wall", driveSpline, crankWallX + bearingSetback, "gearbox-crank-wall"},
	{"bearing-crank-block", crankSpline, crankFace - 7 - bearingSetback, "gearbox-crank-wall"},
	{"bearing-fan-wall", fanSpline, -fanWallY + bearingSetback, "gearbox-fan-wall"},
	{"bearing-fan-block", fanSpline, fanBlockFace - 7 - bearingSetback, "gearbox-fan-wall"},
}

// bearings builds the purchased bearings.
func (b *builder) bearings() {
	for _, site := range bearingSites {
		b.part(site.name, "bearing", "fixed", func() *decad.Body { return b.bearing(site.axis, site.at) })
	}
}
