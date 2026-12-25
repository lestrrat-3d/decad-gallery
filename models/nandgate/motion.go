package nandgate

import "math"

// An input slider's two positions along X.
const (
	Released = 2 * linkPlay
	Pressed  = stroke - 2*linkPlay
)

const (
	barArm    = laneA          // from the bar's middle to each nose
	barRest   = ribX + noseR   // carrier x with both inputs at 0
	leverRest = barRest + 4.75 // above this carrier x the carrier's face turns the lever
	leverHalf = 1.65           // the short pin's travel to either side of the lever's square place
	linkPlay  = 0.2            // the link's play in each slider's window, either way
	overrun   = 3.7            // the most the output can run back past 0, where no stop holds it
	contact   = 0.0005         // left between driving faces, so a solid check reads them as apart
)

// Gate is where one gate's parts are, for given positions of its two inputs.
type Gate struct {
	A, B     float64 // the input sliders
	Carrier  float64 // the carrier and the bar's middle
	Bar      float64 // the bar's turn about Z, radians, positive toward B
	Lever    float64 // the X travel of the lever's short pin
	Carriage float64 // the output: stroke at its stop, and 0 or below when the lever has pulled it back
}

// leverTurn is the lever's turn from square, positive when its short pin is forward, for that pin's travel.
func leverTurn(travel float64) float64 { return math.Asin((travel - leverHalf) / armIn) }

// drivePin is where the lever's long pin stands along X.
func drivePin(travel float64) float64 { return pivotX - armOut*math.Sin(leverTurn(travel)) }

// Solve places a gate's parts for inputs a and b, as they stand once both inputs have moved there from rest.
func Solve(a, b float64) Gate { return Gate{Carriage: stroke}.Move(a, b) }

// Move places the gate's parts for new inputs, starting from g. Every part rests on its driver: the bar on both inputs,
// and the lever on the carrier or, held by the return band, on the output at its stop. The output keeps its place until
// the lever's pin has crossed the play in its slot.
func (g Gate) Move(a, b float64) Gate {
	out := Gate{A: a, B: b}
	// Each nose's x is the carrier's x less or plus barArm*sin(turn), whatever the turn does to its y.
	out.Carrier = math.Max((a+b)/2+barRest, carrierBack) + contact
	out.Bar = math.Asin((b - a) / (2 * barArm))
	out.Lever = math.Max(out.Carrier-leverRest, 0) + 2*contact
	pin := drivePin(out.Lever)
	out.Carriage = math.Min(math.Max(g.Carriage, pin+leverPin-slotFront+contact), pin-leverPin-slotRear-contact)
	out.Carriage = math.Min(out.Carriage, stroke-contact)
	return out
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
	rest := Solve(Released, Released)
	return Tree{First: rest, Second: rest, Third: rest}.Move(Inputs{Released, Released, Released, Released}).Move(in)
}

// follow is where a part at at ends up once its driver has moved: it stays put until the driver has taken up the play.
func follow(at, driver float64) float64 {
	const play = linkPlay - contact
	return math.Min(math.Max(at, driver-play), driver+play)
}

// Move places the gates for new inputs, starting from t.
func (t Tree) Move(in Inputs) Tree {
	out := Tree{First: t.First.Move(in[0], in[1]), Second: t.Second.Move(in[2], in[3])}
	out.LinkA = follow(t.LinkA, out.First.Carriage)
	out.LinkB = follow(t.LinkB, out.Second.Carriage)
	out.Third = t.Third.Move(follow(t.Third.A, out.LinkA), follow(t.Third.B, out.LinkB))
	return out
}
