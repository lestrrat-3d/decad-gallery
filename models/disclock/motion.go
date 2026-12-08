package disclock

import (
	"math"

	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// Motion constants. gateSlack is how far, in degrees, a disc may sit from its setting and still let the sidebar
// drop: the gate is 1.0 mm wider than the bar on each side at radius 16.5.
const (
	gateSlack   = 3.4
	barRadius   = 24.3 // where the bar's outer chamfers meet the groove flanks
	grooveSlack = 0.65 // tangential clearance between the bar's outer chamfer and the groove flank
	rimGap      = 0.6  // radial gap from the locked bar to a disc's solid rim
	openBarIn   = 1.9  // how far in the bar rides while the carrier turns: its outer face 0.3 inside the bore
	// driveLead is how far, in degrees, a pushed part runs ahead of the face that pushes it: 0.04 mm at the 2.4 mm
	// relief where the key's drive faces start, enough for an overlap check to tell the faces apart.
	driveLead = 1.0
	barLead   = 0.05 // how far the bar runs ahead of the groove flank that pushes it in
)

// Pose is the state of the lock's moving parts for one key angle, all in degrees and millimetres.
type Pose struct {
	Key     float64    // key turn from home
	Discs   [3]float64 // each disc's turn from home
	Carrier float64    // carrier and rear cap turn from home
	BarIn   float64    // sidebar travel toward the axis from its locked position
	Blocked bool       // a disc's solid rim stopped the sidebar
	Lift    float64    // shackle lift
}

// Stop returns the key angle where turning toward opening ends: the cam's stop for the right key, or the point a
// wrong disc's solid rim meets the sidebar.
func (k *Kit) Stop() float64 {
	for i, cut := range k.Cuts {
		if math.Abs(cut-codes[i]) > gateSlack {
			return pickup + (grooveSlack+rimGap)/barRadius*180/math.Pi - 2*driveLead
		}
	}
	return pickup + camTravel - 2*driveLead
}

// PoseAt returns the pose after turning the key toward opening by angle degrees, or as far as the lock allows. A
// wrong key stops a few degrees after it picks up the carrier, when the bar meets a disc's solid rim. When open is
// set and the carrier has turned far enough to free the short leg, the shackle is shown lifted.
func (k *Kit) PoseAt(angle float64, open bool) Pose {
	stop := k.Stop()
	blocked := stop < pickup+camTravel-2*driveLead
	p := k.turned(math.Min(angle, stop))
	p.Blocked = blocked && angle >= stop
	p.BarIn = math.Min(barPush(p.Carrier), openBarIn)
	if blocked {
		p.BarIn = math.Min(p.BarIn, rimGap)
	}
	if open && p.Carrier >= camTravel-1 {
		p.Lift = lift
	}
	return p
}

// PastStop returns the pose of a key forced beyond degrees past its stop, the discs and the carrier turned with it
// as the key drives them, and the bar barIn in. Only a broken part allows it; a test reads which parts would have
// to give way.
func (k *Kit) PastStop(beyond, barIn float64) Pose {
	p := k.turned(k.Stop() + beyond)
	p.BarIn = barIn
	return p
}

// turned returns the key, disc and carrier turns once the key has turned by key degrees, whatever stops it.
func (k *Kit) turned(key float64) Pose {
	p := Pose{Key: key}
	driven := key + driveLead
	for i, cut := range k.Cuts {
		p.Discs[i] = math.Max(0, driven-(keySector-cut)-faceGap)
	}
	p.Carrier = math.Max(0, math.Min(driven-pickup, camTravel-driveLead))
	return p
}

// ReturnPose returns the pose after a full opening turn with the right key and a turn back to angle degrees,
// between -faceGap and the stop. The key's reset face meets the third disc first. The sidebar still sits in every
// gate, so the discs, sidebar and carrier turn back together until the carrier reaches home. The third disc's gate
// then pushes the bar out into the housing groove, and the reset face picks up the other discs in turn. At -faceGap
// the key's front band also meets the carrier's notch, and every disc and the carrier sit driveLead short of home.
func (k *Kit) ReturnPose(angle float64) Pose {
	angle = math.Max(-faceGap, math.Min(angle, k.Stop()))
	reset := angle + faceGap - driveLead
	p := Pose{Key: angle}
	p.Carrier = math.Min(math.Max(0, math.Min(camTravel-driveLead, reset-Advance(codes[2]))), reset)
	for i := range k.Discs {
		p.Discs[i] = math.Min(p.Carrier+Advance(codes[i]), reset)
	}
	if p.Carrier > 0 || p.Discs[2] >= Advance(codes[2])-gateSlack {
		p.BarIn = openBarIn
	}
	return p
}

// barPush returns how far the housing groove's flank has pushed the bar in once the carrier has turned by angle.
func barPush(angle float64) float64 {
	return math.Max(0, angle*math.Pi/180*barRadius-grooveSlack+barLead)
}

// Transform returns where part sits in pose p.
func (k *Kit) Transform(part Part, p Pose) (r3.Transform, error) {
	switch part.Body {
	case k.Key.Body:
		return turn(p.Key)
	case k.Discs[0].Body, k.Discs[1].Body, k.Discs[2].Body:
		for i := range k.Discs {
			if part.Body == k.Discs[i].Body {
				return turn(p.Discs[i])
			}
		}
	case k.Carrier.Body, k.RearCap.Body, k.Separators[0].Body, k.Separators[1].Body:
		return turn(p.Carrier)
	case k.Sidebar.Body:
		in, err := r3.Translation(direction(sidebarAngle).Scale(-p.BarIn))
		if err != nil {
			return r3.Transform{}, err
		}
		t, err := turn(p.Carrier)
		if err != nil {
			return r3.Transform{}, err
		}
		return in.Then(t)
	case k.Shackle.Body:
		return r3.Translation(r3.Vec{Z: p.Lift})
	}
	return r3.Identity(), nil
}

func turn(angle float64) (r3.Transform, error) {
	return r3.Rotation(r3.Vec{Z: 1}, units.Degrees(angle))
}
