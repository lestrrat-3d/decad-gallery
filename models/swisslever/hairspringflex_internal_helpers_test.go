package swisslever

import "math"

// springMidline samples the hairspring coil's midline in the model frame, built from the spring's dimensions alone:
// half-turn k is a half circle of radius FirstInnerRadius + k·CenterOffset + t/2, above the spring's local X axis about
// the staff for odd k, below it about the second centre for even k. It returns the points and their unwrapped coil
// angles, perHalf samples to each half-turn plus the coil's outer end.
func springMidline(g *Geometry, perHalf int) ([]Pt, []float64) {
	dm := g.Spring
	t := dm.SpokeWidth / 2
	var pts []Pt
	var phis []float64
	for k := 0; k < 2*dm.Turns; k++ {
		r := dm.FirstInnerRadius + float64(k)*dm.CenterOffset + t/2
		for i := 0; i < perHalf; i++ {
			u := math.Pi * float64(i) / float64(perHalf)
			local := Polar(r, u)
			if k%2 == 0 {
				local = Pt{dm.CenterOffset, 0}.Add(Polar(r, math.Pi+u))
			}
			pts = append(pts, g.B.Add(local.Rot(g.GammaS)))
			phis = append(phis, float64(k)*math.Pi+u)
		}
	}
	end := dm.FirstInnerRadius + float64(2*dm.Turns-1)*dm.CenterOffset + t/2
	pts = append(pts, g.B.Add(Pt{-end, 0}.Rot(g.GammaS)))
	phis = append(phis, float64(2*dm.Turns)*math.Pi)
	return pts, phis
}

// springLocal returns the model-frame point of the spring's local point q.
func springLocal(g *Geometry, q Pt) Pt { return g.B.Add(q.Rot(g.GammaS)) }

// flexTurn returns the angle by which HairspringFlex turns p about the staff at theta.
func flexTurn(g *Geometry, p Pt, theta float64) float64 {
	return normAngle(g.HairspringFlex(p, theta).Sub(g.B).Angle() - p.Sub(g.B).Angle())
}
