# Bearing dispenser Decad steps

Follow instructions.md for the dimensions and fits. The package has `params.go` (`Params`, `Dimensions`), `sketch.go`
(outlines of lines, arcs, circles and rounded corners; `draw` puts outlines that lie apart in one verified, fully
constrained sketch), `body.go`, `floor.go`, `lever.go`, `adapter.go`, `bearing.go` (a bearing ring for images and
checks), `build.go` and `bodies.go`.

Every cut runs straight from its sketch. Cuts of equal depth share one sketch and one cut, and the left and right side
are always cut together. All flat outlines are drawn at Z 0, the floor's top. A cut or an extrude that begins at another
height starts at an offset from its sketch.

1. **Housing plan** (`body.go`): draw one sketch at Z 0 with the two lanes, the band bay, the back slot with its two
   rail rebates, and the two screw holes. Draw a second one with the square bridge layer round each screw hole. The body
   and the floor are both cut from these two.
2. **Body** (`body.go`): extrude the outline. Cut the lanes, the outlets, the lever slot, the band bay, the back slot,
   the nut slots, their two layers of bridge steps, and the screw holes.
3. **Floor** (`floor.go`): extrude the plate. Extrude the left bump (a profile in the YZ plane), revolve the left collar
   with its rounded foot, mirror both, and union all five bodies at once. Cut the finger notches, the band bay, the two
   layers of bridge steps, the head pockets, and last the back slot together with the screw holes.
4. **Edges** (`build.go`): chamfer 0.5 the long rims of the body's top and back and of the floor's underside.
5. **Levers** (`lever.go`): extrude the outline, cut the revolved bore with a chamfer at both ends, and mirror the lever
   for the right side.
6. **Wall plate** (`adapter.go`): extrude one profile holding tongue, rails and plate, then `hsw.Apply` four knobs,
   dropping the middle one of each column.
7. **Hardware** (`build.go`): place the left M2 bolt and nut, copy both to the right pivot, and add every body to its
   container (`Housing`, `Levers`, `Wall Adapters`, `Bolts`, `Nuts`).
