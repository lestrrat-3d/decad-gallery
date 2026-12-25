# Mechanical NAND gate

The model in `models/nandgate` constructs a mechanical NAND gate as a module, the snap link that joins modules, and a
press-again latch for an input: 15 kinds of printed part and no hardware.

## Construction and API

- `AssembleLatched(ctx, doc, Latched)` builds three joined gates with four latches: 79 bodies.
- `Assemble(ctx, doc, Tree)` builds the three gates and their two links: 47 bodies.
- `AssembleModule(ctx, doc, Gate, Lane)` builds one gate: 15 bodies.

Each returns its `Part`s and files every body in a container by kind: `Bases`, `Input Sliders`, `Bars`, `Carriers`,
`Levers`, `Output Sliders`, `Links`, `Keys`, `Foot Pins`, `Band Pins`, `Latch Bases`, `Latch Sliders`,
`Cranks`, `Fingers` and `Buttons`.

Poses come from `Solve`, `SolveTree`, `SolveLatched`, `Tree.Move`, `Latched.Move`, `Rest` and `LatchCycle`; see
[instructions.md](../../models/nandgate/instructions.md). `Placements`, `LatchedPlacements`, `ModulePlacements`,
`LatchPlacements` and `LatchLink` list which part stands where without building anything, and `BuildPart` builds one part
in its own frame. A sweep or a renderer builds each kind once and moves it.

## Items used

None.

## Build and images

```sh
go test ./models/nandgate
go test ./models/nandgate/render
go -C tools/render run . -model nandgate -shot readme -out ../../models/nandgate/images
```

The readme shot writes `hero.png`, `index.png`, `back.png`, `top.png`, `exploded.png`, `module-out.png`, `module-in.png`,
`module-below.png`, `output-a.png`, `output-b.png`, `latch-out.png`, `latch-pressed.png`, `latch-held.png`, the
`band-*.png` pictures of the rubber bands and one image per kind of part in `parts/`. `ReturnBand` and `ButtonBand` give
the bands' places for these pictures only; no assembly holds a band.

## Verification

`go test ./models/nandgate` checks:

- `TestGatesFollowNAND` and `TestLatchesDriveGates`: the logic in all 16 states, from every other state;
- `TestOutputsMoveFully`: every output makes its whole stroke, also behind another gate;
- `TestPartsStayClear` and `TestPartsStayClearAtStops`: every pair of parts of three gates through 256 positions, and in
  the 16 states with the inputs against their stops. The bar and its inputs push each other, so where they part they
  must stand as far apart as the gate's positions say, up to the 0.35 clearance;
- `TestInputInsideBarIsFound` and `TestInputsNeverOverlapBar`: an input 0.1 mm into the bar is found, and the solids of
  the two never overlap;
- `TestPartsAreDriven`: driven parts touch their drivers;
- `TestBasesJoin`, `TestLinkSnapsOntoBothSliders`, `TestLeverIsKeyedOnItsPost`, `TestBarIsKeyedOnItsPost` and
  `TestSlidersAreHeldDown`: each joint blocks the movements it is there to block;
- `TestBandPinsSitInTheBases`: a seated band pin cannot shift, sink or tip, and it lifts out;
- `TestHookWindowHasThickWalls`: the finished output slider keeps 1.9 mm or more beside the hook's window and its slope;
- `TestTwoReturnBandsFitOnBothPins`: the straight shafts at both ends take two bands one above the other;
- `TestBaseStopsBothPresses`: on both presses the base stops the button, not a pin;
- `TestLatchHoldsAndReleases`, `TestLatchStaysClear`, `TestLatchBlocks` and `TestLatchesFitGates`: the latch's cycle, its
  clearances, its stops and clips, and four latches side by side on two gates;
- `TestAssemblies`: the bodies and containers of each assembly;
- `TestCorners`: every part's sections against [Corners and roots](../model-pipeline.md#corners-and-roots).
