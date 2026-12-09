package beartrap

import (
	"context"
	"math"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
)

// The trigger follows the owner's parts with one redrawn carrier. The pan is the owner's, and the carrier that hangs
// under it is one printed part with it. The carrier turns about P, a pivot along X directly under the pan's +Y rim,
// on a printed axle in two ears of the base. The owner's arm lies in a slot in the base's underside and holds the dog's
// pivot outside the +Y jaw. The owner's dog, its end cut back 7.6 mm, reaches over that jaw, and the rim's outer
// bottom corner rests on its sloping top face. P lies on that face's normal through the corner, so the jaw's push on
// the dog passes through P and does not turn the pan. Every point of the pan lies on the -Y side of P, so a step
// anywhere on it turns the pan -Y side down: the corner slides down the dog's face and leaves it past the dog's end.
// A detent holds the pan level until a press of about 93 g: a nose under the carrier sits on a ridge at the tip of a
// leaf spring cut free in the base plate.
//
// Heights here are the model's (base underside Z = 0); the owner's file has the base top at Z = 0.
var (
	// TriggerPivot is P, the carrier's pivot axis along X, in (Y, Z).
	TriggerPivot = [2]float64{41.45, 20}
	// DogPivot is the dog's pivot axis along X, in (Y, Z), the owner's.
	DogPivot = [2]float64{95, 43.22}
)

// SetLift is the +Y jaw's lift, in degrees from lying flat, at which it meets the dog set under the rim: a tooth tip
// touches the dog's underside. The spring holds the jaw up against the dog there. TestDogHoldsJaw proves the touch.
const SetLift = 2.4604

const (
	// dogEnd is the Y the dog's end is cut back to: 7.6 mm off the owner's, 1.5 mm in from the rim's outside.
	dogEnd    = 31.8
	dogHalfW  = 2.0 // the dog's bar is 4 mm wide along X
	dogAxleR  = 2.5 // the dog's axle, along X
	dogAxleX1 = 5.0 // the axle stands from the bar's +X face to X = 5
)

// chainSketch draws the closed polygon pts in (u, v) on the plane through origin spanned by u and v. The first corner
// is placed from the sketch origin and each next corner from the one before it; an edge along u or v is constrained
// horizontal or vertical. The closing edge takes no constraint.
func chainSketch(origin, u, v r3.Vec, pts [][2]float64) *sketch.Sketch {
	s := newSketch(origin, u, v)
	o := s.Origin()
	ps := make([]*sketch.Point, len(pts))
	for i, p := range pts {
		ps[i] = s.CreatePoint(p[0], p[1])
	}
	s.AddConstraint(sketch.NewHorizontalDistance(o, ps[0], pts[0][0]), sketch.NewVerticalDistance(o, ps[0], pts[0][1]))
	for i := range ps {
		j := (i + 1) % len(ps)
		line := s.CreateLine(ps[i], ps[j])
		if j == 0 {
			continue
		}
		dx, dy := pts[j][0]-pts[i][0], pts[j][1]-pts[i][1]
		switch {
		case dy == 0:
			s.AddConstraint(sketch.NewHorizontal(line), sketch.NewHorizontalDistance(ps[i], ps[j], dx))
		case dx == 0:
			s.AddConstraint(sketch.NewVertical(line), sketch.NewVerticalDistance(ps[i], ps[j], dy))
		default:
			s.AddConstraint(sketch.NewHorizontalDistance(ps[i], ps[j], dx), sketch.NewVerticalDistance(ps[i], ps[j], dy))
		}
	}
	return s
}

// yzPrism extrudes the (Y, Z) polygon pts from X = x0 to X = x1.
func yzPrism(ctx context.Context, doc *decad.Document, pts [][2]float64, x0, x1 float64, name string) *decad.Body {
	return extrudeSketch(ctx, doc, chainSketch(r3.Vec{X: x0}, r3.Vec{Y: 1}, r3.Vec{Z: 1}, pts), 0, x1-x0, name)
}

// xzPrism extrudes the (X, Z) polygon pts from Y = y1 down to Y = y0.
func xzPrism(ctx context.Context, doc *decad.Document, pts [][2]float64, y0, y1 float64, name string) *decad.Body {
	return extrudeSketch(ctx, doc, chainSketch(r3.Vec{Y: y1}, r3.Vec{X: 1}, r3.Vec{Z: 1}, pts), 0, y1-y0, name)
}

// xyPrism extrudes the (X, Y) polygon pts from Z = z0 to Z = z1.
func xyPrism(ctx context.Context, doc *decad.Document, pts [][2]float64, z0, z1 float64, name string) *decad.Body {
	return extrudeSketch(ctx, doc, chainSketch(r3.Vec{Z: z0}, r3.Vec{X: 1}, r3.Vec{Y: 1}, pts), 0, z1-z0, name)
}

// dogOutline is the owner's dog in (Y, Z), its end cut back to dogEnd, lying as the owner's file has it. The points
// are the owner's measured outline: the bar, the bend and the round end about the pivot.
var dogOutline = [][2]float64{
	{dogEnd, 37.42}, {76.88, 55.0}, {91.82, 40.04}, {93.02, 39.18}, {94.45, 38.76}, {95.93, 38.82}, {97.32, 39.36},
	{98.45, 40.33}, {99.20, 41.61}, {99.50, 43.06}, {99.30, 44.54}, {98.64, 45.87}, {97.58, 46.91}, {78.80, 60.06},
	{dogEnd, 41.73},
}

// DogSetTurn is the turn, in degrees about the dog's pivot (+Y toward +Z), from the owner's pose to the set pose:
// turned up until it first meets the rim. The dog's top edge rises toward +Y from its end, so it meets the rim's
// outer bottom corner (the chamfer's foot at R panR - panEdge) with its end 0.37 mm below the rim's bottom face.
func DogSetTurn() float64 {
	corner := [2]float64{panR - panEdge, rimBottom}
	end := dogOutline[len(dogOutline)-1] // the end's top corner
	return bisect(-10, 10, func(turn float64) bool {
		// Turn the rim's corner back into the dog's own pose; a positive turn here lowers the dog.
		q := TurnAboutX(DogPivot, -turn).Apply(r3.Vec{Y: corner[0], Z: corner[1]})
		e := TurnAboutX(DogPivot, turn).Apply(r3.Vec{Y: end[0], Z: end[1]})
		return !insidePolygon(dogOutline, [2]float64{q.Y, q.Z}) && e.Z <= rimBottom
	})
}

// DogPose places the dog built by BuildDog turned turn degrees about its pivot past its set pose (+Y toward +Z;
// firing turns it negative, its end rising).
func DogPose(turn float64) r3.Transform {
	return TurnAboutX(DogPivot, DogSetTurn()+turn)
}

// BuildDog builds the dog in the owner's pose: the owner's bar, its end cut back, and its axle along X. The axle
// stands from the bar's +X face into the arm's clip; the bar's round end covers its circle. Nothing stands past the
// bar's -X face, so the dog prints on that face.
func BuildDog(ctx context.Context, doc *decad.Document) *decad.Body {
	bar := yzPrism(ctx, doc, dogOutline, -dogHalfW, dogHalfW, "dog")
	axle := rod(ctx, doc, r3.Vec{X: dogHalfW, Y: DogPivot[0], Z: DogPivot[1]}, r3.Vec{X: 1}, dogAxleX1-dogHalfW, dogAxleR,
		"dog axle")
	return verified(ctx, mustPair(decad.Union(bar, axle).Do(ctx)), "dog")
}

// DogFiredTurn is the dog's turn past its set pose once the trap has sprung. The jaw throws the dog up against the
// arm's upright, short of upright, and it falls back end down past the tilted pan's rim until its underside rests on
// the carrier's axle between the cheeks.
func DogFiredTurn() float64 {
	return bisect(0, 30, func(a float64) bool {
		// Turn the axle's centre back into the dog's own pose rather than the dog forward.
		q := TurnAboutX(DogPivot, -(DogSetTurn() + a)).Apply(r3.Vec{Y: TriggerPivot[0], Z: TriggerPivot[1]})
		return polygonDistance(dogOutline, [2]float64{q.Y, q.Z}) <= panAxleR
	})
}

// polygonDistance is how far p lies from the closed polygon pts, zero inside it.
func polygonDistance(pts [][2]float64, p [2]float64) float64 {
	if insidePolygon(pts, p) {
		return 0
	}
	d := math.Inf(1)
	for i := range pts {
		a, b := pts[i], pts[(i+1)%len(pts)]
		ab := [2]float64{b[0] - a[0], b[1] - a[1]}
		t := max(0, min(1, ((p[0]-a[0])*ab[0]+(p[1]-a[1])*ab[1])/(ab[0]*ab[0]+ab[1]*ab[1])))
		d = min(d, math.Hypot(a[0]+t*ab[0]-p[0], a[1]+t*ab[1]-p[1]))
	}
	return d
}

// insidePolygon reports whether p lies inside the closed polygon pts.
func insidePolygon(pts [][2]float64, p [2]float64) bool {
	in := false
	for i := range pts {
		a, b := pts[i], pts[(i+1)%len(pts)]
		if (a[1] > p[1]) != (b[1] > p[1]) && p[0] < a[0]+(p[1]-a[1])*(b[0]-a[0])/(b[1]-a[1]) {
			in = !in
		}
	}
	return in
}

// PanStopTilt is the pan's tilt when the nose's tip lands on the pocket's floor, which stops it.
func PanStopTilt() float64 {
	return bisect(0, 20, func(tilt float64) bool {
		m := PanPose(tilt)
		low := math.Inf(1)
		for _, y := range []float64{-noseHalfY, noseHalfY} {
			low = min(low, m.Apply(r3.Vec{Y: y, Z: noseTip}).Z)
		}
		return low <= pocketFloor
	})
}

// PanPose turns the pan built by BuildPan tilt degrees about P, -Y side down for a positive tilt.
func PanPose(tilt float64) r3.Transform {
	return TurnAboutX(TriggerPivot, tilt)
}

// TurnAboutX turns about the line along X through (y, z) by deg degrees, +Y toward +Z.
func TurnAboutX(yz [2]float64, deg float64) r3.Transform {
	return turnX(r3.Vec{Y: yz[0], Z: yz[1]}, deg)
}
