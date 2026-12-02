package swisslever

import "math"

// HairspringFlex returns where the point p of the relaxed hairspring (model frame, in the XY plane) is drawn when the
// balance stands at theta from rest. It draws the spring flexed concentrically: each section of the strip turns about
// the balance staff by theta times its share of the strip length from the eye, so the hub turns with the
// balance, the eye and its tail stay on the stud, and every coil section in between turns by
// theta·(1 - s/ActiveLength), where s is the strip length from the coil's inner end. That is the turn of each section
// of a uniform strip bent by a moment at its ends. Every point keeps its distance from the staff, so the drawing leaves
// out the coils' radial breathing: a bent coil of radius ρ would change radius by about ρ²|θ|/ActiveLength, and the
// drawn strip is stretched or shortened along its length by up to ρ|θ|/ActiveLength. It changes no body: Build and the
// pose checks keep the relaxed spring, and only drawings of a pose use the flexed shape.
func (g *Geometry) HairspringFlex(p Pt, theta float64) Pt {
	share := g.hairspringShare(p)
	if share == 0 {
		return p
	}
	return g.B.Add(p.Sub(g.B).Rot(theta * share))
}

// hairspringShare returns the share of the balance angle by which the hairspring's point p turns: 1 on the hub, 1 - s/L
// on the coil, 0 on the tail and the eye. The spoke's outer part lies in the first half-turn's band and reads as the
// coil's first 3.4 mm, a share of 0.996 or more. A point of the coil is found by its distance from the centre
// of its half-turn: the half-turns above the spring's local X axis are centred on the staff, those below on the second
// centre, CenterOffset along local X.
func (g *Geometry) hairspringShare(p Pt) float64 {
	dm := g.Spring
	t := dm.SpokeWidth / 2
	q := p.Sub(g.B).Rot(-g.GammaS)
	// The tail runs down from the coil's outer end at y = 0 to the eye, outside every half-turn below the axis.
	if q.Y < 0 && q.X < dm.EyeCenterX+t/2+dm.Gap/2 {
		return 0
	}
	n := dm.Turns
	var phi float64
	var found bool
	if q.Y >= 0 {
		phi, found = g.coilAngle(q.Len(), q.Angle(), 1, 2*n-1)
	}
	if !found && q.Y <= 0 {
		b := q.Sub(Pt{dm.CenterOffset, 0})
		a := b.Angle()
		if a <= 0 {
			a += 2 * math.Pi
		}
		phi, found = g.coilAngle(b.Len(), a-math.Pi, 0, 2*n-2)
	}
	if !found {
		// The hub and the spoke lie inside the second half-turn; the tail and the eye outside the last.
		if q.Len() < dm.FirstInnerRadius+dm.CenterOffset {
			return 1
		}
		return 0
	}
	return math.Min(1, math.Max(0, 1-g.coilLength(phi)/dm.ActiveLength))
}

// coilAngle returns the unwrapped coil angle Φ (0 at the coil's inner end, π more each half-turn) of a point at
// distance r from the centre of its half-turns and at angle a (0 to π) along its half-turn, for the half-turns of the
// parity of first, from first to last. It reports false when the point lies on none of them.
func (g *Geometry) coilAngle(r, a float64, first, last int) (float64, bool) {
	dm := g.Spring
	t := dm.SpokeWidth / 2
	k := first + 2*int(math.Round((r-t/2-dm.FirstInnerRadius-float64(first)*dm.CenterOffset)/(2*dm.CenterOffset)))
	k = max(first, min(last, k))
	mid := dm.FirstInnerRadius + float64(k)*dm.CenterOffset + t/2
	if math.Abs(r-mid) > t/2+dm.Gap/2 {
		return 0, false
	}
	return float64(k)*math.Pi + math.Min(math.Pi, math.Max(0, a)), true
}

// coilLength returns the strip length along the coil's midline from its inner end to the unwrapped coil angle phi.
// Half-turn k has midline radius FirstInnerRadius + k·CenterOffset + t/2, so the whole coil is ActiveLength long.
func (g *Geometry) coilLength(phi float64) float64 {
	dm := g.Spring
	t := dm.SpokeWidth / 2
	k := max(0, min(2*dm.Turns-1, int(math.Floor(phi/math.Pi))))
	kf := float64(k)
	whole := math.Pi * (kf*(dm.FirstInnerRadius+t/2) + dm.CenterOffset*kf*(kf-1)/2)
	return whole + (phi-kf*math.Pi)*(dm.FirstInnerRadius+kf*dm.CenterOffset+t/2)
}
