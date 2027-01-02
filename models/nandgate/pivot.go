package nandgate

import "math"

// run10 is where a root round of radius R, 10 degrees short of flat, meets its straight run-out: across and up.
func run10(R float64) (float64, float64) {
	return R * (1 - math.Sin(runAngle)), R * (1 - math.Cos(runAngle))
}

func footOf(R float64) float64 { return R * (1 - math.Tan(runAngle/2)) }

// pivot is the grooved thrust seat with the post the lever turns on. keySlots slots the post's top
// for the retaining key.
func pivot() turned {
	ox, oz := run10(outRoot)
	tx, tz := run10(topRoot)
	return turned{"pivot", pivotX, 0, []step{
		line(0, -sunk),
		line(ringOut+footOf(outRoot), -sunk),
		line(ringOut+footOf(outRoot), 0),
		{r: ringOut + ox, z: oz, arc: true, cr: ringOut + outRoot, cz: outRoot, cw: true},
		line(ringOut, outRoot),
		line(ringOut, ringZ),
		line(ringIn, ringZ),
		{r: ringIn, z: floorZ + lipR, arc: true, cr: ringIn - lipR, cz: floorZ + lipR, cw: true},
		line(ringIn-lipR, floorZ),
		line(pivotR+footOf(topRoot), floorZ),
		{r: pivotR + tx, z: floorZ + tz, arc: true, cr: pivotR + topRoot, cz: floorZ + topRoot, cw: true},
		line(pivotR, floorZ+topRoot),
		line(pivotR, leverHi+postOver),
		line(0, leverHi+postOver),
	}}
}
