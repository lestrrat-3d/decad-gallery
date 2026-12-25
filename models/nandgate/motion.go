package nandgate

import "math"

// An input slider's two positions along X.
const (
	Released = 0.7
	Pressed  = 8.7
)

const (
	barArm    = 24.0 // from the bar's middle to each nose
	barRest   = 25.0 // carrier x with both inputs at 0: the input rib's face plus the nose radius
	leverArm  = armOut / armIn
	linkPlay  = gap    // the link's play in each slider's window, either way
	leverRest = 30.4   // above this carrier x the carrier's face turns the lever
	contact   = 0.0005 // left between driving faces, so a solid check reads them as apart
)

// Gate is where one gate's parts are, for given positions of its two inputs.
type Gate struct {
	A, B     float64 // the input sliders
	Carrier  float64 // the carrier and the bar's middle
	Bar      float64 // the bar's turn about Z, radians, positive toward B
	Lever    float64 // the X travel of the lever's upper pin
	Shuttle  float64
	Carriage float64 // the output, 0 to the full stroke
}

// Solve places a gate's parts for inputs a and b. Every part rests on its driver: the input bands hold the bar on both
// inputs, the bias band holds the shuttle against the lever's pin, and the output band holds the carriage against the
// shuttle or its low stop.
func Solve(a, b float64) Gate {
	g := Gate{A: a, B: b}
	// Each nose's x is the carrier's x less or plus barArm*sin(turn), whatever the turn does to its y.
	g.Carrier = (a+b)/2 + barRest + contact
	g.Bar = math.Asin((b - a) / (2 * barArm))
	g.Lever = math.Max(g.Carrier-leverRest+contact, 0)
	g.Shuttle = stroke - leverArm*g.Lever - 2*contact
	g.Carriage = math.Min(math.Max(g.Shuttle+contact, contact), stroke-contact)
	return g
}

// Output is the gate's logic output: true with the carriage out at the far end of its stroke.
func (g Gate) Output() bool { return g.Carriage > stroke/2 }

// Pair is two gates, the first driving the second's input A through the snap link.
type Pair struct {
	First, Second Gate
	Link          float64
}

// SolvePair places both gates for the first gate's inputs a and b and the second gate's input B. rising says which way
// the first gate's carriage last moved, which sets the side of the link's play the parts rest on.
func SolvePair(a, b, b2 float64, rising bool) Pair {
	first := Solve(a, b)
	side := -(linkPlay - contact)
	if !rising {
		side = -side
	}
	link := first.Carriage + side
	return Pair{First: first, Second: Solve(link+side, b2), Link: link}
}

// Move places both gates for new inputs, starting from p. The link and the second gate's input A stay where they are
// until the part that drives them has taken up the play.
func (p Pair) Move(a, b, b2 float64) Pair {
	const play = linkPlay - contact
	first := Solve(a, b)
	link := math.Min(math.Max(p.Link, first.Carriage-play), first.Carriage+play)
	in := math.Min(math.Max(p.Second.A, link-play), link+play)
	return Pair{First: first, Second: Solve(in, b2), Link: link}
}
