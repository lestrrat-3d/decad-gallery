package nandgate

import "math"

// An input slider's two positions along X.
const (
	Released = 0.7
	Pressed  = 8.7
)

const (
	barArm    = laneA // from the bar's middle to each nose
	barRest   = 25.0  // carrier x with both inputs at 0: the input rib's face plus the nose radius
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

// Tree is three gates: the first two drive the third's inputs A and B, each through a snap link. The first has
// its output in line with its input B and the second with its input A, so they fit side by side.
type Tree struct {
	First, Second, Third Gate
	LinkA, LinkB         float64
}

// Inputs are the four inputs people press: A and B of the first gate, then A and B of the second.
type Inputs [4]float64

// SolveTree places all three gates as they stand once inputs that were all released have moved to in.
func SolveTree(in Inputs) Tree {
	return Tree{LinkA: -linkPlay, LinkB: -linkPlay, Third: Gate{A: -2 * linkPlay, B: -2 * linkPlay}}.
		Move(Inputs{Released, Released, Released, Released}).Move(in)
}

// follow is where a part at at ends up once its driver has moved: it stays put until the driver has taken up the play.
func follow(at, driver float64) float64 {
	const play = linkPlay - contact
	return math.Min(math.Max(at, driver-play), driver+play)
}

// Move places the gates for new inputs, starting from t.
func (t Tree) Move(in Inputs) Tree {
	out := Tree{First: Solve(in[0], in[1]), Second: Solve(in[2], in[3])}
	out.LinkA = follow(t.LinkA, out.First.Carriage)
	out.LinkB = follow(t.LinkB, out.Second.Carriage)
	out.Third = Solve(follow(t.Third.A, out.LinkA), follow(t.Third.B, out.LinkB))
	return out
}
