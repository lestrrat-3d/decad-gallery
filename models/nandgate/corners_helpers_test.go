package nandgate

import (
	"math"

	"github.com/lestrrat-3d/decad-gallery/internal/cornercheck"
	"github.com/lestrrat-3d/r3"
)

// printed is how a part is read for corners: its print axis and the corners it keeps sharp, as instructions.md lists.
type printed struct {
	axis r3.Vec
	kept []cornercheck.Exempt
}

// kept is one listed corner group: everything inside the box about (x, y).
func kept(reason string, x, y, halfX, halfY float64) cornercheck.Exempt {
	return cornercheck.Exempt{Reason: reason, Near: func(p r3.Vec) bool {
		return math.Abs(p.X-x) <= halfX && math.Abs(p.Y-y) <= halfY
	}}
}

func pinHole(x float64) cornercheck.Exempt {
	return kept("foot pin hole", x, 0, footSlotX+0.2, footPocket+0.2)
}

// windows are the link's two windows, beyond the hook's edge toward +X or -X.
func windows(hook, side float64) []cornercheck.Exempt {
	return []cornercheck.Exempt{
		kept("link hook window", hook+side*0.7, 0, 2.9, 3.1),
		kept("link tongue window", hook+side*(tongueX0+tongueX1)/2, 0, 2.1, 3.1),
	}
}

func keySlot(x float64) cornercheck.Exempt { return kept("key slot", x-3, 0, 0.5, 1.5) }

func jointEnd(y float64) []cornercheck.Exempt {
	return []cornercheck.Exempt{
		kept("clip ridge", clipEnd-2.2, y, 2, 1),
	}
}

func keptEnds(name string, y, from, to float64) []cornercheck.Exempt {
	const end = footT/2 + trackEase
	return []cornercheck.Exempt{
		kept(name+" start", from-end, y, 0.3, grooveY+0.3), kept(name+" end", to+end, y, 0.3, grooveY+0.3),
	}
}

func printedParts() map[string]printed {
	up := r3.Vec{Z: 1}
	out := map[string]printed{
		"bar": {axis: up}, "crank": {axis: up}, "finger": {axis: up}, "band pin": {axis: up}, "lever": {axis: up},
		"button": {axis: r3.Vec{Z: -1}}, "link": {axis: r3.Vec{Y: 1}},
		"foot pin": {r3.Vec{X: 1}, []cornercheck.Exempt{kept("barbs", 0, 0, 0.5, footBarb+0.1)}},
		"key":      {up, []cornercheck.Exempt{kept("barbs", barbX, 0, 0.6, barbY+0.1)}},
		"carrier":  {up, []cornercheck.Exempt{pinHole(carrierFootX), keySlot(0)}},
		"input":    {up, append(windows(inputHook, -1), pinHole(inputFootX))}, "carriage": {up, append(windows(carriageHook, 1), pinHole(carriageFootX))},
		"latch slider": {up, append(windows(latchHook, 1), pinHole(latchFootX))},
	}
	base := []cornercheck.Exempt{keySlot(pivotX)}
	for _, side := range []float64{1, -1} {
		base = append(base, jointEnd(side*clipOut)...)
		for _, y := range []float64{clipOut - 1, 2*laneA - clipOut + 1} {
			base = append(base, kept("clip pocket", plateX0+clipReach+0.5, side*y, 0.3, 2.6))
		}
	}
	for _, t := range footTrackEnds() {
		for _, y := range t.lanes {
			base = append(base, keptEnds(t.name, y, t.from, t.to)...)
		}
	}
	out["base"] = printed{up, base}
	latch := append(jointEnd(clipOut), jointEnd(2*laneA-clipOut)...)
	latch = append(latch, keptEnds("slider track", laneA, latchLug+latchFootX, latchLug+latchFootX+stroke)...)
	for _, side := range []float64{1, -1} {
		latch = append(latch, kept("side bevel's end", clipRoot-1, laneA+side*latchHalf, 0.1, edgeCut+0.1))
	}
	out["latch base"] = printed{up, latch}
	return out
}
