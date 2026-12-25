package nandgate

import "math"

// The latch is drawn about its slider's stop lug at rest, with X along the signal and Y across it. The button slides
// along X. A pin on the crank runs in the button's cam slot, and the crank's fork moves the slider. A pin on the finger
// runs round a heart in the button's track, which holds the button in after one press and lets it out after the next.
const (
	crankX, crankY = -10.5, -6.0 // the crank's post
	sliderPinX     = crankX - stroke/2
	sliderPinY     = 2.0
	forkY          = sliderPinY - crankY
	camR           = 12.5                 // the cam pin's distance from the crank's post
	camLead        = 35 * math.Pi / 180   // the cam pin's angle ahead of the fork
	camBend        = 3.5                  // the bend of the cam slot's middle line
	camEnd         = 12.6                 // the button's travel that brings the slider all the way
	pressFull      = 21.1                 // the button's whole travel
	camPast        = 0.3                  // the slot goes on past it, so that the base stops the button and not the pin
	fingerL        = 24.0                 // from the finger's post to its pin
	fingerPinX     = crankX - 17.65       // the finger's pin, straight on
	fingerX        = fingerPinX - fingerL // the finger's post
	trackR         = 0.5                  // the track's edges stand this far off its drawn lines
	trackShift     = 0.35                 // the finger\'s post and track, across, to even the walls left beside them
)

type point [2]float64

// heart and track are the drawn lines of the island and of the wall round it: the button's travel past the pin, less
// trackZero, and the distance across.
const trackZero = 3.3

var (
	heart = []point{{2.5, -0.1}, {6, 3.4}, {7.88, 3.4}, {6.83, 1.9}, {11.7, -4.3}}
	track = []point{{-7.1, -2.2}, {-5.9, -4.7}, {10, -9.7}, {13.94, -9.7}, {20.9, -3.34}, {20.9, 0.6}, {14.9, 0.3},
		{18.5, 3.9}, {22.1, 3.9}, {22.1, 9.0}, {4.1, 9.0}}
)

// Latch is where the latch's parts are.
type Latch struct {
	Press  float64 // the button's travel, 0 to pressFull
	Finger float64 // the finger pin's place across the button
	Slide  float64 // the slider's travel, 0 to stroke
}

// forkAngle is the crank's turn from straight, toward +X, with the slider at travel f.
func forkAngle(f float64) float64 { return math.Atan2(f-stroke/2, forkY) }

// camPin is the cam pin's place from the crank's post.
func camPin(f float64) point {
	s, c := math.Sincos(forkAngle(f) + camLead)
	return point{camR * s, camR * c}
}

// camPath is the middle line of the cam slot in the button, from the crank's post with the button out: a straight run
// from start to bend, a round about centre, and a straight run along X in which the slider stays put.
type camPath struct{ start, bend, corner, centre, end point }

func cam() camPath {
	a, b := camPin(0), camPin(stroke)
	c := point{b[0] - camEnd, b[1] + camBend}
	dx, dy := a[0]-c[0], a[1]-c[1]
	turn := math.Atan2(dy, dx) - math.Acos(camBend/math.Hypot(dx, dy))
	s, k := math.Sincos(turn)
	t := point{c[0] + camBend*k, c[1] + camBend*s}
	corner := t[0] + (t[0]-a[0])*(t[1]-b[1])/(a[1]-t[1])
	return camPath{start: a, bend: t, corner: point{corner, b[1]}, centre: c, end: point{b[0] - pressFull - camPast, b[1]}}
}

// pressAt is the button's travel that brings the slider to f.
func (p camPath) pressAt(f float64) float64 {
	q := camPin(f)
	if q[1] >= p.bend[1] {
		return q[0] - (p.start[0] + (p.bend[0]-p.start[0])*(p.start[1]-q[1])/(p.start[1]-p.bend[1]))
	}
	d := math.Min(p.centre[1]-q[1], camBend)
	return q[0] - (p.centre[0] + math.Sqrt(camBend*camBend-d*d))
}

// slideAt is the slider's travel with the button at press.
func slideAt(press float64) float64 {
	p := cam()
	if press >= camEnd {
		return stroke
	}
	lo, hi := 0.0, stroke
	for range 50 {
		if mid := (lo + hi) / 2; p.pressAt(mid) < press {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2
}

// near is the distance from q to the closed line, and whether q lies inside it.
func near(q point, line []point) (float64, bool) {
	best, in := math.Inf(1), false
	for i, a := range line {
		b := line[(i+1)%len(line)]
		dx, dy := b[0]-a[0], b[1]-a[1]
		k := math.Max(0, math.Min(1, ((q[0]-a[0])*dx+(q[1]-a[1])*dy)/(dx*dx+dy*dy)))
		best = math.Min(best, math.Hypot(q[0]-a[0]-k*dx, q[1]-a[1]-k*dy))
		if (a[1] > q[1]) != (b[1] > q[1]) && q[0] < dx*(q[1]-a[1])/dy+a[0] {
			in = !in
		}
	}
	return best, in
}

// fingerFits reports whether the finger's pin has room at v across, with the button at press.
func fingerFits(press, v float64) bool {
	q := point{press - trackZero + fingerL - math.Sqrt(fingerL*fingerL-v*v), v}
	const room = pinR + trackR - 1e-6
	wall, in := near(q, track)
	island, on := near(q, heart)
	return in && !on && wall >= room && island >= room
}

// push moves the button from l toward press. The finger keeps its place until the track moves it, and the button stops
// where the track leaves the finger no way.
func (l Latch) push(press float64) []Latch {
	var out []Latch
	for l.Press != press {
		next := l.Press + math.Copysign(math.Min(0.05, math.Abs(press-l.Press)), press-l.Press)
		found := false
		for k := 0; k <= 40 && !found; k++ {
			for _, side := range []float64{1, -1} {
				if v := l.Finger + side*float64(k)*0.01; fingerFits(next, v) {
					l, found = Latch{Press: next, Finger: v, Slide: slideAt(next)}, true
					break
				}
			}
		}
		if !found {
			break
		}
		out = append(out, l)
	}
	return out
}

// LatchCycle is every step of press, let go, press, let go, from the button out.
func LatchCycle() [4][]Latch {
	var out [4][]Latch
	at := Latch{Finger: -1.9}
	for i := range out {
		to := pressFull
		if i%2 == 1 {
			to = 0
		}
		out[i] = at.push(to)
		at = out[i][len(out[i])-1]
	}
	return out
}

// Rest is the latch at rest, holding its input in or not.
func Rest(in bool) Latch {
	cycle := LatchCycle()
	last := cycle[3]
	if in {
		last = cycle[1]
	}
	return last[len(last)-1]
}

// Latched is three joined gates with a latch on each of the four inputs people press.
type Latched struct {
	Latches [4]Latch
	Links   [4]float64 // each joins a latch's slider to a gate's input
	Tree    Tree
}

// SolveLatched places the latches at rest, holding in the inputs that are set, and everything they drive.
func SolveLatched(set [4]bool) Latched {
	var out, in Latched
	for i, on := range set {
		out.Latches[i], in.Latches[i] = Rest(false), Rest(on)
		out.Links[i] = -linkPlay
	}
	out.Tree = SolveTree(Inputs{Released, Released, Released, Released})
	return out.Move(out.Latches).Move(in.Latches)
}

// Move places everything for new latch positions, starting from l.
func (l Latched) Move(latches [4]Latch) Latched {
	out := Latched{Latches: latches}
	var in Inputs
	for i, at := range [4]float64{l.Tree.First.A, l.Tree.First.B, l.Tree.Second.A, l.Tree.Second.B} {
		out.Links[i] = follow(l.Links[i], latches[i].Slide)
		in[i] = follow(at, out.Links[i])
	}
	out.Tree = l.Tree.Move(in)
	return out
}
