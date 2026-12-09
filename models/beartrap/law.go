package beartrap

import (
	"math"
)

// The closing law: how far the loop's frame lifts each jaw at a given loop angle.
//
// Each jaw turns about the pivot axis (X, Z = 32). A jaw's lift is its turn up from lying flat; the teeth of the two
// jaws meet when their lifts add up to 2 * TeethLift. Gravity turns a jaw open, so each jaw rests on the frame's inner
// top edge, and its lift is the least lift at which no section of the jaw holds that edge.
//
// The law works in the section square to the pivot axis. A jaw section is drawn in (u, w): u along the jaw's local Z
// (the ring's top face, which the frame bears on, lies at u = 15), w along its local Y measured from the pivot. The
// section through local X = x holds the barrel (for 60 <= |x| <= 68, inset where the barrel's 1 mm end chamfers cut
// it) and the ring (for |x| < 68).

const (
	// FlatLift is the jaw turn from lying flat to standing upright, square to the base.
	FlatLift = 80.6
	// TeethLift is the lift of each jaw when the two stand mirrored with their teeth meeting.
	TeethLift = 75.5
)

// barrelSection is the barrel's outline in (u, w), counterclockwise: the R8 round about the pivot, the low face, the
// R5 transition, the 45 degree face, the outer wall at u = 15, and the face it joins the ring along at w = 8.
var barrelSection = func() [][2]float64 {
	var out [][2]float64
	for a := 90.0; a <= 270; a += 2 {
		out = append(out, [2]float64{8 * math.Cos(a*math.Pi/180), 8 * math.Sin(a*math.Pi/180)})
	}
	x := 15 - 5*math.Sqrt2
	for a := -90.0; a <= -45; a += 2 {
		out = append(out, [2]float64{x + 5*math.Cos(a*math.Pi/180), -3 + 5*math.Sin(a*math.Pi/180)})
	}
	return append(out, [2]float64{x + 5*math.Cos(math.Pi/4), -3 - 5*math.Sin(math.Pi/4)}, [2]float64{15, -3},
		[2]float64{15, 8})
}()

func inPolygon(poly [][2]float64, p [2]float64) bool {
	in := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		a, b := poly[i], poly[j]
		if (a[1] > p[1]) != (b[1] > p[1]) && p[0] < (b[0]-a[0])*(p[1]-a[1])/(b[1]-a[1])+a[0] {
			in = !in
		}
	}
	return in
}

// edgeDistance is the distance from p to the polygon's boundary.
func edgeDistance(poly [][2]float64, p [2]float64) float64 {
	d := math.Inf(1)
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		a, b := poly[j], poly[i]
		ab := [2]float64{b[0] - a[0], b[1] - a[1]}
		t := ((p[0]-a[0])*ab[0] + (p[1]-a[1])*ab[1]) / (ab[0]*ab[0] + ab[1]*ab[1])
		t = math.Max(0, math.Min(1, t))
		d = math.Min(d, math.Hypot(p[0]-a[0]-t*ab[0], p[1]-a[1]-t*ab[1]))
	}
	return d
}

// inJawSection reports whether (u, w) lies inside the jaw's section at local X = x.
func inJawSection(x float64, p [2]float64) bool {
	x = math.Abs(x)
	if x >= 68 {
		return false
	}
	if x >= 60 {
		inset := math.Max(0, jawChamfer-math.Min(x-60, 68-x))
		if inPolygon(barrelSection, p) && edgeDistance(barrelSection, p) >= inset {
			return true
		}
	}
	lo := 0.0
	if x < 60 {
		lo = math.Sqrt(60*60 - x*x)
	}
	hi := math.Sqrt(68*68 - x*x)
	return p[0] >= 5 && p[0] <= 15 && p[1] >= lo+8 && p[1] <= hi+8
}

// jawLocalX is the jaw's local X at world X for side (0: the -Y jaw, 1: the +Y jaw).
func jawLocalX(side int, x float64) float64 {
	if side == 0 {
		return x + jawShift
	}
	return jawShift - x
}

// frameEdge returns the two corners of the frame's chamfered inner top edge at world X = x, the loop turned th
// degrees, in the jaw's (u, w) with the jaw open phi degrees from upright.
func frameEdge(th, phi, x float64) [2][2]float64 {
	t := th * math.Pi / 180
	c, s := math.Cos(phi*math.Pi/180), math.Sin(phi*math.Pi/180)
	var out [2][2]float64
	for i, q := range [2][2]float64{{windowHalf, frameTop - frameChamfer}, {windowHalf + frameChamfer, frameTop}} {
		z := LoopHinge.Z + (LoopHinge.X-x)*math.Tan(t) + (q[1]-LoopHinge.Z)/math.Cos(t) - PivotZ
		out[i] = [2]float64{q[0]*c - z*s, q[0]*s + z*c}
	}
	return out
}

// sectionOpen is the widest the jaw can stand open (degrees from upright) in the section at world X = x.
func sectionOpen(side int, th, x float64) float64 {
	lx := jawLocalX(side, x)
	hit := func(phi float64) bool {
		e := frameEdge(th, phi, x)
		return inJawSection(lx, e[0]) || inJawSection(lx, e[1])
	}
	prev := -10.0
	for phi := -10.0; prev < FlatLift; phi = math.Min(phi+.5, FlatLift) {
		if !hit(phi) {
			prev = phi
			continue
		}
		lo, hi := prev, phi
		for range 40 {
			m := (lo + hi) / 2
			if hit(m) {
				hi = m
			} else {
				lo = m
			}
		}
		return lo
	}
	return FlatLift
}

// JawLift is the lift the frame forces on side's jaw with the loop turned th degrees, counted from lying flat and not
// limited by the other jaw.
func JawLift(side int, th float64) float64 {
	open := FlatLift
	for x := windowX0; x <= windowX1; x += .25 {
		if math.Abs(jawLocalX(side, x)) < 68 {
			open = math.Min(open, sectionOpen(side, th, x))
		}
	}
	return FlatLift - open
}

func bisect(lo, hi float64, done func(float64) bool) float64 {
	for range 50 {
		m := (lo + hi) / 2
		if done(m) {
			hi = m
		} else {
			lo = m
		}
	}
	return hi
}

// SetAngle is the loop angle at which the frame has lifted the +Y jaw SetLift, where it meets the set dog: the dog
// holds that jaw, so the loop rests there when the trap is set.
func SetAngle() float64 {
	return bisect(0, 10, func(th float64) bool { return JawLift(1, th) >= SetLift })
}

// ClosedAngle is the angle at which the two loops, turned alike, have pushed the jaws until their teeth meet. The -X
// loop is the +X loop turned a half turn about Z, and so is the jaw pair, so the -X loop lifts the +Y jaw as the +X
// loop lifts the -Y jaw: both reach TeethLift together.
func ClosedAngle() float64 {
	return bisect(0, 60, func(th float64) bool { return JawLift(0, th) >= TeethLift })
}

// LoopAngles are the +X and -X loops' angles with the +X loop at th. Set, the dog holds the +Y jaw and each loop rests
// on it: the -X loop lifts the +Y jaw as the +X loop lifts the -Y jaw, so it stands where that lift reaches the +Y
// jaw's. Sprung, both stand at ClosedAngle.
func LoopAngles(th float64) [2]float64 {
	if th >= ClosedAngle()-1e-9 {
		return [2]float64{ClosedAngle(), ClosedAngle()}
	}
	return [2]float64{th, bisect(0, th, func(a float64) bool { return JawLift(0, a) >= JawLift(1, th) })}
}
