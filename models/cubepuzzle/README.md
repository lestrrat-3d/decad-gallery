# Cube puzzle

**Build status:** Not built yet.

![A 3 x 3 twisty cube puzzle with its top layer turned 30 degrees](images/hero.png)

A 3 × 3 twisty cube puzzle, 57 mm across (19 mm per layer), printed in PLA. Eight corner pieces, twelve edge pieces and
six center pieces turn on a concentric spherical shell around one printed core. Fifty-four colored tiles press into
pockets in the faces. The only metal is M2 bolts and nuts from [`models/fastener`](../fastener/): six M2 × 18 bolts and
six nuts hold the centers, and a sphere core adds two M2 × 25 bolts and two nuts. There are no springs and no glue.

The model keeps the proportions of an existing printed cube: flat-sided blocks, R3 rounds on the visible faces,
R5 inner rounds on corners and edges, R6 on centers, and concentric spherical bearing shells. It fixes what that cube
got wrong: an asymmetric corner foot that hit a center stem in a layer turn, a mushroom center head that could not
pass the tongue opening, about 1.4 mm of radial slop with no inward stop, no assembly order, and loose tiles.

**Clearance adjustment:** Mixed. Radial and side clearances are parameters (0.45 mm by default, a Regular fit). The
center fits use 0.25 mm by default (a Tight fit). The tiles press into their pockets with 0.05 mm per side. The bolts and nuts keep
their nominal size.

## Viewer

The viewer push command lists the default sphere-core assembly as `cubepuzzle`. Use `--list` to see its part names
and groups. The whole cube exceeds the viewer's scene triangle limit. For one scene, load `Corners` with
`--replace`, then append `Tiles`. For the other, replace with `Edges` and append `Centers`, `Sleeves`,
`Core Halves`, `Keys`, `Bolts`, and `Nuts` one group at a time. The command uses a 0.05 mm display chord.

## How it works

![The cube from the front](images/assembled-front.png)

Every piece is a block with a spherical underside. The corner has a foot that reaches in under the layer, and the edge
has a tongue arm. The feet and arms form a shell from 21.0 to 23.05 mm radius. Its inner face runs 0.45 mm above the core's
20.55 mm bearing sphere, and the block undersides, at 23.5 mm, run 0.45 mm above its outer face. So the neighbouring pieces
hold each piece outward (a corner is held by the edges' lobes, an edge by the center's cap), and with the K core the
sphere stops every foot and tongue inward. The centers sit on sleeves that bolt to the core, and each center turns on its
sleeve. The moves X, Y and Z each turn one outer layer, and a middle slice is the same as turning the whole cube and then
both outer layers back.

![The cube from above](images/assembled-top.png)

![The cube from below](images/assembled-bottom.png)

The top layer turned 30° (the hero image above) and the right layer turned 45° show the feet and tongues passing the
neighbouring pieces. The tests turn each layer through a full quarter and check that no two pieces come closer than 0.30 mm at any
angle, and that a turning center keeps 0.20 mm from its own stack and the core.

![The right layer turned 45 degrees](images/turn.png)

A cut through the Z and X axes shows the core, the sleeves, bolts and nuts, and the feet and tongues on the shell.

![The cube cut through the Z and X axes](images/section.png)

## Exploded

From the core outward: the two core halves, split along the seam; along each of the six axes the M2 nut, the sleeve, the
center, the center's tile and the M2 × 18 bolt; the 8 corners and the 12 edges, each with its tiles pushed further out;
the two location keys; and the two M2 × 25 joint bolts and their nuts. The picture shows the parts apart, not the order of
assembly; the assembly steps below give the order.

![The cube pulled apart, in assembly order: the lower and upper core halves, the two keys, the two M2 × 25 joint nuts and bolts, along each of the six axes an M2 nut, a sleeve, a center and an M2 × 18 bolt, then the 8 corners and 12 edges, and last the 54 tiles](images/exploded.png)

Some parts hide behind the core and the pieces from this side, so the same layout from the opposite octant shows them: the
bottom stack, the left and rear centers with their tiles and bolts, the lower key and the first joint nut.

![The cube pulled apart as above, seen from below, behind and to the left: the bottom stack of nut, sleeve, center, tile and M2 × 18 bolt, the left and rear centers with their tiles, sleeves and bolts, the lower key, the joint nuts, and the corners and edges with their tiles](images/exploded-back.png)

## Parts

| Image | Name | Count | Print orientation | Supports |
| --- | --- | ---: | --- | --- |
| ![Corner](images/parts/corner.png) | Corner piece | 8 | One visible face on the bed | Build plate only, under the foot's outer sphere |
| ![Edge](images/parts/edge.png) | Edge piece | 12 | One visible face on the bed | Build plate only, under the arm's outer sphere |
| ![Center](images/parts/center.png) | Center piece | 6 | Visible face on the bed | None |
| ![Tile](images/parts/tile.png) | Tile | 54 | Visible face on the bed | None |
| ![Sleeve](images/parts/sleeve.png) | Center sleeve | 6 | Flange top on the bed | None |
| ![Upper half](images/parts/upper-hemisphere.png) | Core half, upper (K core) | 1 | Seam face on the bed | None |
| ![Lower half](images/parts/lower-hemisphere.png) | Core half, lower (K core) | 1 | Seam face on the bed | None |
| ![Key](images/parts/key.png) | Location key (K core) | 2 | Standing on its 6 × 3 face | None |
| ![Spider](images/parts/spider.png) | Spider (S core, instead of the halves and keys) | 1 | Lower seat on the bed | None |
| ![M2 × 18 bolt](images/parts/m2x18.png) | M2 × 18 socket head cap screw ([`models/fastener`](../fastener/)) | 6 | Bought | |
| ![M2 × 25 bolt](images/parts/m2x25.png) | M2 × 25 socket head cap screw (K core) | 2 | Bought | |
| ![M2 nut](images/parts/m2-nut.png) | M2 hex nut | 8 (K) or 6 (S) | Bought | |

![One of each printed part in its print orientation](images/print.png)

## Sliding edge cap

The optional revision 5 edge uses a carrier and a cap that holds both stock tile pockets. The cap slides along the
carrier's dovetail. A ramp on the rail snaps into a socket under the cap. Use one carrier, one cap and two tiles for
each sliding edge. Use the stock build for the other cube pieces.

![The assembled sliding edge with both tiles seated](images/sliding-edge.png)

![The assembled sliding edge from the opposite end](images/sliding-edge-back.png)

![Sliding edge assembly with the carrier, sliding cap and both tiles pulled apart](images/sliding-edge-exploded.png)

The original converter parts fit in the print trial. The gallery bodies passed Decad's mesh verification and the
exported edge cleared all 12 continuous quarter-turn cases with 103 stock neighbours. Parts from the gallery
generator still need a physical print and fit check.

Use PLA, a 0.4 mm nozzle, 0.42 mm lines, three Arachne walls, 15% infill and a 0.12 mm first layer.
Keep the exported bed poses.

| Image | Part | Copies per edge | Bed pose | Layers and supports |
| --- | --- | ---: | --- | --- |
| ![Carrier](images/parts/sliding-edge-carrier.png) | Carrier | 1 | Flat end down, rail rising from the bed | 0.20 mm, build-plate supports, 45° threshold, 0.20 mm top gap, 4 mm outer brim |
| ![Cap](images/parts/sliding-edge-cap.png) | Cap | 1 | Split face down, pocket mouths tilted up | 0.06 mm, supports off, Orca bridge angle 90° |
| ![Tile](images/parts/tile.png) | Tile | 2 | Flat face down | 0.06 mm, supports off |

Peel the carrier supports from the exposed shoulder. Check the cap track and tile grooves for sag or strings.
Start the cap on the tapered rail and slide it by hand until the rail end is flush. Stop if the parts bind, whiten
or crack. Lift and pull together to check that the cap stays captured. Press in both tiles and check that they sit
flush without rocking.

### Sliding corner cap

The optional revision 1 corner uses the same ramp and socket. One carrier and one cap make up each corner, and the
cap holds all three stock tiles. The original converter parts printed successfully. All three gallery tile seats
clear by more than 0.020 mm, and the gallery corner cleared 12 continuous quarter turns with 102 stock neighbours.
Parts from the gallery generator still need a physical print and fit check.

![The assembled sliding corner with all three tiles seated](images/sliding-corner.png)

![The assembled sliding corner from the opposite end](images/sliding-corner-back.png)

![Sliding corner assembly with the carrier, sliding cap and three tiles pulled apart](images/sliding-corner-exploded.png)

Use the same material, nozzle and first layer as the sliding edge. Keep the exported bed poses.

| Image | Part | Copies per corner | Bed pose | Layers and supports |
| --- | --- | ---: | --- | --- |
| ![Carrier](images/parts/sliding-corner-carrier.png) | Carrier | 1 | Flat foot down | 0.20 mm, build-plate supports, 45° threshold, 0.20 mm top gap, 4 mm outer brim |
| ![Cap](images/parts/sliding-corner-cap.png) | Cap | 1 | Split face down, pocket mouths tilted up | 0.06 mm, supports off, Orca bridge angle 90° at 25 mm/s |
| ![Tile](images/parts/tile.png) | Tile | 3 | Flat face down | 0.06 mm, supports off |

Peel support from the outside shoulders and remove any residue from the exposed rail mouth. Check the track roof
and retaining land for sag or strings. Slide the parts together by hand and check retention before fitting the
three tiles. Each tile should sit flush without rocking or cracking its rim.

## Parts and names

These diagrams give each feature of the printed parts a number and a name, so a change can name the feature it means.
The names come from [instructions.md](instructions.md) and the Go code. A name marked "(proposed)" is new, because
nothing in the docs or code names that feature yet. The last column says how each feature's edges are finished today.
Every diagram is drawn from the real model, and a cut face shows in beige.

### Corner piece

![The corner piece from outside, and cut through its diagonal x = y, with numbered callouts](images/names/corner.png)

| # | Name | What it is | Code or docs term | Rounded or sharp today |
| --- | --- | --- | --- | --- |
| 1 | Face round | The round along every edge of the three visible faces, the outer faces that carry tiles. | `FaceRound` (3.0) | Rounded R3. |
| 2 | Tile pocket | The rounded-square pocket a tile presses into, with its snap groove. | `TilePocketTools`, `PocketHalf`, `PocketDepth` | Plan corners R2.45. The floor and groove corners are sharp, to mate with the tile. |
| 3 | Block inner face | One of the three flat faces 10 mm from the cube's middle planes, facing the next edges. | `CornerInner` (10.0), "block inner faces" | Its edges to the visible faces are R3, and to the other inner faces R5 (#10). |
| 4 | Column | The corner block between the visible faces and the foot. | "corner column" (J1) | Its inner faces meet in R5 rounds (#10). |
| 5 | Foot | The part that reaches in under the layer: a box with a rounded corner, cut to the shell between `Rin` and `Rout`. | `FootOct`, `FootBlob` | See #6 to #9. |
| 6 | Foot inner face | The foot's inner sphere, which slides over the core. | `Rin` (21.0) | Its edges to the foot planes are sharp. |
| 7 | Foot plane | One of the three flat sides of the foot, 5 mm from a face axis. | `FootPlane` (5.0) | Sharp where it meets `Rin` and `Rout`. The `Rout` edges of the x and y planes are retained sharp corners. |
| 8 | Foot round | The round where the foot planes meet. | `FootRound` (2.0) | Rounded R2. |
| 9 | J1 junction | Where the column's R5 rounds rise from the foot's top sphere (`Rout`). | J1, `CornerRootRound` (0.5) | Rounded R0.5 for `InnerRound` up to 5.08 and `RadialClearance` up to 0.54 (`J1MaxInnerRound`, `J1MaxRadialClearance`). Sharp outside that box, where Decad refuses the round, and where J1 is one closed edge (`InnerRound` 6). |
| 10 | Inner round | The round where two block inner faces meet. | `InnerRound` (5.0) | Rounded R5. |

The foot's top face is the `Rout` sphere (23.05 mm at the defaults).

### Edge piece

![The edge piece from outside, from the core side, and cut at x = 0 and x = 7, with numbered callouts. The lobes and arms have blue numbers](images/names/edge.png)

| # | Name | What it is | Code or docs term | Rounded or sharp today |
| --- | --- | --- | --- | --- |
| 1 | Face round | The round along every edge of the two visible faces. | `FaceRound` (3.0) | Rounded R3. |
| 2 | Tile pocket | One of the two tile pockets, as on the corner. | `TilePocketTools` | As on the corner. |
| 3 | Block side face (proposed) | One of the two flat ends of the block, at x = ±9.25, facing the next corners. | `EdgeHalfLength` (9.25). instructions.md once calls these the block's "slab faces", the name it also gives the tongue faces (#9). | R3 to the visible faces and R5 to the inner faces (#4). The barrel cone (#8) blunts its edge with the lobe underside. |
| 4 | Inner round | The round where a side face meets an inner face. | `InnerRound` (5.0) | Rounded R5. |
| 5 | Block inner face | One of the two flat faces at y, z = -9.75, facing the centers. Inside `Ru` they go on as the neck's faces. | `LayerInner` (9.75), "block inner faces" | R3 to the visible faces. |
| 6 | Lobe, +X side | The block outside the `Ru` sphere on the +X side of the tongue. The lobes hold the corners outward. | "lobes", `Ru` (23.5) | Its underside meets the tongue at J2 (#15), rounded. |
| 7 | Lobe, -X side | The same on the -X side. | "lobes", `Ru` | As #6. |
| 8 | Barrel cone (proposed) | The 45° cone where the `Ru` cut meets a side face. It blunts the tip there. | cone lines of `BarrelX` | It is the blunting. Its own edges are sharp. |
| 9 | Tongue | The slab, `TongueHalfWidth` either side of x = 0, that reaches in from the block: the neck and both arms. | `TongueHalfWidth` (4.55), `SlabBox` | Its side faces meet the lobes at J2, rounded. Their edges with `Rin` and `Rout` are sharp. |
| 10 | Neck | The tongue between the lobes and the arms, inside `Ru`. Its faces are the block inner faces. | "neck" | It meets the arm tops at J3 (#16), rounded. |
| 11 | Arm under the -Z center | The arm in the shell between `Rin` and `Rout`, under the -Z center's cap. | "arms", `Rin`, `Rout` | Sharp edges. Its root, J3, is rounded. |
| 12 | Arm under the -Y center | The other arm, under the -Y center's cap. | "arms", `Rin`, `Rout` | As #11. |
| 13 | Tongue tip | The flat end of an arm, 5 mm from a face axis. The owner calls its rounded sides "wings". | `TongueTip` (5.0), "tongue tip plane" | Side edges rounded R0.75 on the slab primitive. The `Rin` and `Rout` edges stay sharp until Decad can fillet sphere ends. |
| 14 | Arm top | The arm's outer face on the `Rout` sphere. The center's cap slides over it. | `Rout` (23.05) | Sharp edges. |
| 15 | J2 junction | Where a tongue side face meets a lobe underside. | J2, `LobeRootRound` (0.5), `LobeRootRoundWide` (0.55) | Rounded R0.5; R0.55 where a 0.5 round would end less than 0.05 mm past the arm corner (`RadialClearance` above about 0.556) (MAX: 1.5 µm, and Decad refuses it). See "Junction rounds". |
| 16 | J3 junction | Where a neck face meets an arm top. | J3, `ArmRootRound` (0.8) | Rounded R0.8. See "Junction rounds". |

### Center piece

![The center piece from the core side, and cut through its axis, with numbered callouts](images/names/center.png)

| # | Name | What it is | Code or docs term | Rounded or sharp today |
| --- | --- | --- | --- | --- |
| 1 | Face round | The round along the edge of the visible face. | `FaceRound` (3.0) | Rounded R3. |
| 2 | Plan round | The round on each of the block's four vertical corners. | `CenterInnerRound` (6.0) | Rounded R6. |
| 3 | Tile pocket | The tile pocket, as on the corner. | `TilePocketTool` | As on the corner. |
| 4 | Cap | The square block under the visible face. It holds the edges outward. | "cap", `CenterCut` (22.0) | R3 to the visible face, R6 plan rounds. |
| 5 | Cap cut face (proposed) | The flat ring where the block is cut at a = 22, so the `Ru` sphere leaves no thin slivers at the corners. | `CenterCut` (22.0) | Its edges are sharp: 159° to the underside and 90° to the cap's side faces. |
| 6 | Underside | The cap's inner sphere, which slides over the edge arms. | `Ru` (23.5) | See #5 and #7. |
| 7 | Root round | The round where the tube meets the underside. | "root round" | Rounded R0.5. |
| 8 | Tube | The tube that runs in to the core around the sleeve. | `CenterTubeRadius` (4.5) | See #7 and #9. |
| 9 | Tube end | The inner end of the tube. | `CenterTubeEnd` (15.25) | Its outer edge is chamfered 0.6. |
| 10 | Bore | The bore that turns on the sleeve journal. | `CenterBoreRadius` (2.45) | See #11. |
| 11 | Bore-top chamfer | The 45° chamfer at the bore's outer end. | `CenterBoreTop`, "bore-top chamfer" | Chamfered 0.4. |
| 12 | Shoulder | The flat ring that bears on the sleeve flange. | `CenterShoulder` (22.35) | Its corner to the counterbore wall is a retained sharp corner. |
| 13 | Counterbore | The wider bore around the sleeve flange, out to the tile pocket. | `CounterboreRadius` (3.65) | See #12. |

### K core

![The K core cut through both joint bolts, and its lower half with one location key beside it, with numbered callouts](images/names/core.png)

| # | Name | What it is | Code or docs term | Rounded or sharp today |
| --- | --- | --- | --- | --- |
| 1 | Upper core half | The upper hemisphere of the K core (`CoreSphere`). | "upper hemisphere" | |
| 2 | Lower core half | The lower hemisphere. | "lower hemisphere" | |
| 3 | Bearing sphere | The dome that stops the feet and tongues inward. | `RK` (20.55) | |
| 4 | Seam face | The flat face where the halves meet. | "seam face" | Its rim is chamfered (#5). |
| 5 | Seam rim chamfer | The chamfer round the seam face's rim. | "seam rim" | Chamfered 0.5. |
| 6 | ±Z bore | The bore round the ±Z center's tube. | `KBoreRadius` (4.95) | Floor corner rounded R0.5. |
| 7 | Seat | The bore floor that a sleeve stands on. | `Seat` (15.0) | Floor corner rounded R0.5. |
| 8 | Center bolt hole | The M2 clearance hole of a center bolt. | `m2fastener.RoundedHoleTool` | Far end rounded R0.55. |
| 9 | ±Z nut cavity | The enclosed hex cavity of the ±Z center nut. The nut drops in at a print pause. | `m2fastener.HexPocketTool` | Cap rounds R0.5. Hex corners sharp, to mate with the nut. |
| 10 | ±X and ±Y bore | The bore round the ±X or ±Y center's tube, with a teardrop roof. | `KBoreRadius`, "teardrop roof" | Floor corner R0.5. The teardrop start cap is chamfered. |
| 11 | Bolt half groove | The ±X or ±Y bolt hole, split by the seam. | "half grooves" | Far end rounded R0.55. |
| 12 | Seam nut cavity | The ±X or ±Y nut cavity, split by the seam. | "seam-split nut cavity" | Roof rounds R0.5. Hex corners sharp. |
| 13 | Joint head counterbore | The upper half's counterbore for a joint bolt head. | "joint head counterbore" | Floor corner rounded R0.5. |
| 14 | Joint head pocket | The pocket the joint bolt head sits in. | `m2fastener.PocketTool` | Floor corner sharp, the head seat. |
| 15 | Joint bolt hole | The clearance hole of an M2 × 25 joint bolt through both halves. | `m2fastener.RoundedHoleTool`, `JointSites` | |
| 16 | Joint nut counterbore | The lower half's counterbore for a joint nut. | "joint nut counterbore" | Floor corner rounded R0.5. |
| 17 | Joint nut pocket | The hex pocket the joint nut sits in. | `m2fastener.RoundedHexPocketTool` | R0.5 rounds. Hex corners sharp, to mate with the nut. |
| 18 | Counterbore rim blunting | The 45° cone that blunts a counterbore's rim on the dome. | `BluntRadius` | Obtuse edges, sharp. |
| 19 | Key pocket | A pocket in each half for a location key. | "key pockets" | Corners R1.05, ceiling chamfered 0.5. |
| 20 | Location key | A printed key that lines up the halves. | "keys" | Corners R0.95, ends chamfered 0.55. |

### S core spider

![The S core spider with numbered callouts](images/names/spider.png)

| # | Name | What it is | Code or docs term | Rounded or sharp today |
| --- | --- | --- | --- | --- |
| 1 | Spider | The S core, one printed bicone. | `CoreSpider` | |
| 2 | ±Z seat | The flat disc at z = ±15 that a sleeve stands on. | `Seat` (15.0), "discs" | Sharp edges. |
| 3 | Flat seat | The flat at x or y = ±15 that a sleeve stands on. | `Seat`, "flats" | Sharp edges. |
| 4 | Bolt hole | The M2 clearance hole of a center bolt. | `m2fastener.RoundedHoleTool` | Far end rounded R0.55. |
| 5 | Keyhole slot | The nut cavity with its slot open to the outside. | "keyhole tool" | Cap loops rounded R0.5. Hex corners sharp. |

### Center stack

![The +Z center stack of sleeve, M2 × 18 bolt and M2 nut, and the sleeve cut through its axis, with numbered callouts](images/names/stack.png)

| # | Name | What it is | Code or docs term | Rounded or sharp today |
| --- | --- | --- | --- | --- |
| 1 | Inner end | The sleeve's inner end, which stands on the core's seat. | "inner end", `Seat` (15.0) | Sharp edges. |
| 2 | Journal | The sleeve's outer cylinder that the center turns on. | `SleeveJournalRadius` (2.2) | See #3. |
| 3 | Journal round | The round where the journal meets the flange. | "journal and flange round" | Rounded R0.5. |
| 4 | Flange | The wider outer end of the sleeve. | `SleeveFlangeRadius` (3.2), `SleeveFlangeStart` (22.6) | |
| 5 | Flange top | The sleeve's outer end, flush with the bolt head. | `SleeveTop` (25.8) | Sharp edges. |
| 6 | Head pocket | The pocket in the flange that the bolt head sits in. | "head pocket" | Floor corner sharp, the head seat. |
| 7 | Sleeve bore | The M2 clearance bore through the sleeve. | "bore" (radius 1.3) | |
| 8 | Bolt head | The head of the M2 × 18 socket head cap screw. | `models/fastener` M2 preset | Bought. |
| 9 | Bolt shank | The bolt's threaded shank. | `models/fastener` M2 preset | Bought. |
| 10 | Nut | The M2 hex nut. | `models/fastener` M2 preset | Bought. |

## Bill of materials

- 6 × M2 × 18 socket head cap screw and 6 × M2 hex nut for the centers.
- K core only: 2 × M2 × 25 socket head cap screw and 2 × M2 hex nut for the joint, so 8 of each nut in all.
- Printed: 8 corners, 12 edges, 6 centers, 54 tiles, 6 sleeves, and either 2 core halves with 2 keys (K) or 1 spider (S).

## Printing

- Material PLA, nozzle 0.4 mm. Print the core halves and every piece with a spherical face at 0.08 to 0.10 mm layers.
- Supports only on the foot and arm outer spheres of corners and edges, from the build plate; nothing else needs any.
  The sphere faces that slide against each other (the underside of every piece and the inner face of the feet and arms)
  face up and print without support.
- Core halves, K core: pause the print after the last layer whose top lies at 12.72 to 12.8 mm above the bed and drop the
  ±Z nut into its cavity, then resume. The cavity is enclosed on every side but the bolt hole, so the nut cannot be added
  later. The roof's R0.5 round narrows each hex flat by 0.10 mm at 12.8 mm (opening 4.147 mm across flats) and by 0.20 mm at
  12.9 mm (3.947 mm, under the nut's 4.0 mm), so the nut would no longer fit; that is why the pause is not at the 13.0 mm
  roof. The nut rests about 0.12 mm up on the floor round, so its top sits at about 12.72 mm, and a layer paused below
  12.72 mm would leave the nut standing proud of the print.
- The tiles are a press fit: each has a snap bead that clicks into a groove in its pocket. Pry a tile out at the small V
  groove between its chamfer and the pocket wall.

## Assembly

**K core (default).**

1. Print both halves. At each print pause, drop that half's ±Z nut into its cavity.
2. Drop the ±X and ±Y nuts into the lower half's seam grooves, and the two keys into the lower half's pockets.
3. Close the halves. Fit both joint nuts in the lower counterbore pockets, pass both M2 × 25 bolts from the upper side
   and tighten them snug. Do this before any stack, because the joint bolts' axis passes through the ±Z center's space.
4. Mount all six stacks backed out 5.5 mm: fit a center on its sleeve, pass an M2 × 18 through the sleeve and thread it
   about 4 turns into the nut.
5. Place all 8 corners, each straight in along its diagonal.
6. Place all 12 edges, each straight in along its bisector.
7. Drive each stack home, straight in by 5.5 mm, and tighten snug. The sleeve stops the bolt, and the center keeps 0.50 mm
   of axial play.
8. Press in the 54 tiles.

**S core.** Slide the six nuts into the spider's keyhole slots, then do steps 4 to 8.

![The spider core with its six stacks](images/spider.png)

## Disassembly

Disassembly is the reverse of steps 4 to 8.

1. Pry out the six center tiles at their chamfer grooves.
2. Back out all six stacks: unscrew each center bolt 5.5 mm (about 14 turns, with about 4 left in the nut) and pull its
   center out until the sleeve meets the bolt head.
3. Remove all 12 edges, each straight out along its bisector.
4. Remove all 8 corners, each straight out along its diagonal.
5. Unscrew the six bolts fully and lift off the stacks. With the K core, every nut stays captured in the closed core.

**S core nut shake-out.** Unscrew an S center bolt fully only after step 4 of the disassembly, with the spider held with
the slot up over a tray, so the freed nut stays in its slot or drops onto the tray. If a nut comes loose with the pieces
in place, lift out that face's stack, turn the open face down and shake the cube until the nut falls out through the
opening. Refit it in its slot by taking the cube apart as above.

## Tuning

- **Radial play.** `RadialClearance` sets both the gap between a piece's feet or arms and the core and the gap between a
  piece's underside and the shell below it. With the K core the radial play is twice that, 0.9 mm by default and 1.2 mm
  at most. Reprint the core and the pieces at a larger value to loosen the whole cube.
- **Center tension, one face.** Print that face's sleeve with `BuildSleeve` at a negative trim, from -0.1 to -0.4 mm. It
  shortens the center's axial play by that much and tightens the face. To change one face's sleeve, lift that stack out
  straight (single-face service). With the K core, unscrew its bolt fully and its nut stays captured. With the S core, back
  the bolt out 5.5 mm only, because unscrewing it fully frees the nut (see the shake-out step).
- **Center fits.** `CenterRadialGap` and `CenterAxialGap` set the center's gaps on its sleeve (0.25 to 0.40 mm).
- **Tile grip.** `TileBead` sets the height of the snap bead, 0.12 mm by default; 0 gives a plain press fit.

## Core choice

`Core` is `CoreSphere` (the K core, default) or `CoreSpider` (the S core). K is two printed halves joined by two bolts, a
bearing sphere that the feet and tongues slide over and that stops every piece inward; its nuts stay captured in the closed
core. S is one printed bicone with flats that seat the sleeves, printed on one face with no pause. It leaves 4.2 mm between
the spider and the pieces, so it does not stop them inward, and its nuts are loose in open slots, so take the care in the
shake-out step above. The pieces, the stacks and the tiles are the same for both.

## Junction rounds

The corner's column rises from its foot through a 0.5 mm round (J1) while `InnerRound` is at most 5.08
(`J1MaxInnerRound`) and `RadialClearance` at most 0.54 (`J1MaxRadialClearance`). Outside that box Decad refuses the
round at some settings, so J1 stays sharp there. From about `InnerRound` 5.8 the column's rounds clear the foot's top
sphere and J1 is one closed edge against the corner sphere, which Decad cannot round yet either.

The edge's tongue meets each lobe through a 0.5 mm round (J2). With `RadialClearance` above about 0.556 that round
would end less than 0.05 mm past the corner where the tongue's side meets the arm top (1.5 µm at 0.60), too close for
Decad to tell the two apart, so the model uses 0.55 there. The round brings the edge 0.420 mm from the corner's foot
edge at the default clearances, under the usual 0.45 but above the 0.35 the fit needs.

The tongue meets its arm (J3) through a 0.8 mm round, built after J2. Decad builds it in every test case and at every
other setting measured where the edge block and J2 build. Where Decad refuses it, the model reports Decad's refusal.
See "Junction rounds" in `instructions.md` for the settings measured.

J2 takes 0.5 mm unless a 0.5 mm round would end less than 0.05 mm past the arm corner; then it takes 0.55 mm. The test
cases build these rounds:

| Case | Settings | J1 | J2 | J3 |
| --- | --- | --- | --- | --- |
| DEF | Defaults | R0.5 | R0.5 (ends 0.175 mm past the arm corner) | R0.8 |
| SPIDER | Defaults, spider core | R0.5 | R0.5 (as DEF) | R0.8 |
| MIN | Every minimum | R0.5 | R0.5 (as DEF) | R0.8 |
| SIDE | Defaults, `SideClearance` 0.60 | R0.5 | R0.5 (ends 0.171 mm past the arm corner) | R0.8 |
| RI55 | Defaults, `InnerRound` 5.5 | Sharp: above `J1MaxInnerRound` 5.08, outside the J1 round box | R0.5 (ends 0.175 mm past the arm corner) | R0.8 |
| MAX | Every maximum | Sharp: one closed edge that Decad cannot round yet (and outside the J1 round box) | R0.55: a 0.5 round would end 1.5 µm past the arm corner, and Decad refuses it | R0.8 |

## Parameters

| Parameter | Default | Range | Meaning |
| --- | ---: | --- | --- |
| `Core` | `CoreSphere` | `CoreSphere`, `CoreSpider` | The core: sphere bearing core K or printed spider S. |
| `RadialClearance` | 0.45 mm | 0.45 to 0.60 | Gap between pieces and the core, and between a piece's underside and the shell below it. |
| `SideClearance` | 0.45 mm | 0.45 to 0.60 | Gap between a foot and a tongue at their sides. |
| `FaceRound` | 3.0 mm | 2.5 to 3.0 | R of the visible-face rounds. |
| `InnerRound` | 5.0 mm | 5.0 to 6.0, or `FaceRound` + 3 if smaller | R of the corner and edge inner rounds. |
| `CenterInnerRound` | 6.0 mm | `FaceRound` + 1 to `FaceRound` + 3 | R of the center's plan rounds. |
| `CenterRadialGap` | 0.25 mm | 0.25 to 0.40 | Radial gap between a center's bore and its sleeve. |
| `CenterAxialGap` | 0.25 mm | 0.25 to 0.40 | Axial gap at each end of a center on its sleeve. |
| `TileBead` | 0.12 mm | 0 to 0.20 | Height of the tile's snap bead; 0 is a plain press fit. |

Build fails with an error that names the parameter when a value is outside its range.

See [instructions.md](instructions.md) for the construction, [steps.md](steps.md) for the Decad steps and
[docs/models/cubepuzzle.md](../../docs/models/cubepuzzle.md) for the Go API and the checks.
