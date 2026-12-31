# Bearing dispenser Decad steps

Follow instructions.md for the dimensions and fits. The package has `params.go` (`Params`, `Dimensions`), `sketch.go`
(outlines of lines, arcs and rounded corners; each extrusion uses one verified, fully constrained sketch), `body.go`,
`floor.go`, `lever.go`, `adapter.go`, `bearing.go` (a bearing ring for images and checks), `build.go` and `bodies.go`.

1. **Body** (`body.go`): extrude the outline, then cut one prism per pocket: two lanes, two outlets, the lever slot, the
   band bay, the three pieces of the back slot and its rail rebates, and per pivot a nut slot and two bridge steps.
2. **Floor** (`floor.go`): extrude the plate, union each bump (a profile in the YZ plane), cut the finger notches, band
   bay and back slot, then union the two collars, each a revolved profile with a rounded foot.
3. **Screws** (`build.go`): cut a clearance hole through body and floor, a head pocket in the floor and its two bridge
   steps.
4. **Edges**: chamfer 0.5 the long rims of the body's top and back and of the floor's underside.
5. **Levers** (`lever.go`): extrude the outline, cut the revolved bore with a chamfer at both ends, and mirror the copy
   for the right side.
6. **Wall plate** (`adapter.go`): extrude one profile holding tongue, rails and plate, then `hsw.Apply` four knobs, dropping the middle one of each column.
7. **Hardware**: place the M2 bolts and nuts, and add every body to its container (`Housing`, `Levers`,
   `Wall Adapters`, `Bolts`, `Nuts`).
