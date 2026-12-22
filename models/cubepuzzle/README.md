# Cube puzzle

**Build status:** Not built yet.

![A 3 x 3 twisty cube puzzle with its top layer turned 30 degrees](images/hero.png)

A 3 × 3 twisty cube puzzle, 57 mm across (19 mm per layer), printed in PLA. Eight corner pieces, twelve edge pieces and
six center pieces turn on a concentric spherical shell around one printed core. Fifty-four colored tiles press into
pockets in the faces. The only metal is M2 bolts and nuts from [`models/fastener`](../fastener/): six M2 × 18 bolts and
six nuts hold the centers, and a sphere core adds two M2 × 25 bolts and two nuts. There are no springs and no glue.

**Clearance adjustment:** Mixed. Radial and side clearances are parameters (0.45 mm by default, a Regular fit). The
center fits use 0.25 mm by default (a Tight fit). The tiles press into their pockets with 0.05 mm per side. The bolts and nuts keep
their nominal size.

## How it works

![The cube from the front](images/assembled-front.png)

Every piece is a block with a spherical underside. The corner has a foot that reaches in under the layer, and the edge
has a tongue arm. The feet and arms form a shell from 21.0 to 23.05 mm radius. Its inner face runs 0.45 mm above the core's
20.55 mm bearing sphere, and the block undersides, at 23.5 mm, run 0.45 mm above its outer face. So the neighbouring pieces
hold each piece outward (a corner is held by the edges' lobes, an edge by the center's cap), and with the default K core the
sphere stops every foot and tongue inward. The centers sit on sleeves that bolt to the core, and each center turns on its
sleeve. The moves X, Y and Z each turn one outer layer, and a middle slice is the same as turning the whole cube and then
both outer layers back.

![The cube from above](images/assembled-top.png)

![The cube from below](images/assembled-bottom.png)

The top layer turned 30° (the hero image above) and the right layer turned 45° show the feet and tongues passing the
neighbouring pieces. During a quarter turn of a layer, the modeled parts stay at least 0.30 mm apart at every angle, and
a turning center keeps 0.20 mm from its own stack and the core.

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

An optional two-piece edge uses a carrier and a cap that holds both stock tile pockets. The cap slides along the
carrier's dovetail. A ramp on the rail snaps into a socket under the cap. Use one carrier, one cap and two tiles for
each sliding edge. Use the stock build for the other cube pieces.

![The assembled sliding edge with both tiles seated](images/sliding-edge.png)

![The assembled sliding edge from the opposite end](images/sliding-edge-back.png)

![Sliding edge assembly with the carrier, sliding cap and both tiles pulled apart](images/sliding-edge-exploded.png)

An earlier export of these parts fit in a print trial. The files exported from this model have not been printed, so
their fit is unproven.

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

An optional two-piece corner uses the same ramp and socket. One carrier and one cap make up each corner, and the cap
holds all three stock tiles. An earlier export of these parts printed successfully. The files exported from this model
have not been printed, so their fit is unproven.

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

These diagrams give each feature of the printed parts a number and a name. A cut face shows in beige.

### Corner piece

![The corner piece from outside, and cut through its diagonal x = y, with numbered callouts](images/names/corner.png)

| # | Name | What it is |
| --- | --- | --- |
| 1 | Face round | The round along every edge of the three visible faces, the outer faces that carry tiles. |
| 2 | Tile pocket | The rounded-square pocket a tile presses into, with its snap groove. |
| 3 | Block inner face | One of the three flat faces 10 mm from the cube's middle planes, facing the next edges. |
| 4 | Column | The corner block between the visible faces and the foot. |
| 5 | Foot | The part that reaches in under the layer: a box with a rounded corner, cut to the shell between the inner and outer spheres. |
| 6 | Foot inner face | The foot's inner sphere, which slides over the core. |
| 7 | Foot plane | One of the three flat sides of the foot, 5 mm from a face axis. |
| 8 | Foot round | The round where the foot planes meet. |
| 9 | J1 junction | Where the column's R5 rounds rise from the foot's top sphere. |
| 10 | Inner round | The round where two block inner faces meet. |

The foot's top face is a sphere of radius 23.05 mm at the defaults.

### Edge piece

![The edge piece from outside, from the core side, and cut at x = 0 and x = 7, with numbered callouts. The lobes and arms have blue numbers](images/names/edge.png)

| # | Name | What it is |
| --- | --- | --- |
| 1 | Face round | The round along every edge of the two visible faces. |
| 2 | Tile pocket | One of the two tile pockets, as on the corner. |
| 3 | Block side face | One of the two flat ends of the block, at x = ±9.25, facing the next corners. |
| 4 | Inner round | The round where a side face meets an inner face. |
| 5 | Block inner face | One of the two flat faces at y, z = -9.75, facing the centers. Inside the underside sphere (radius 23.5) they go on as the neck's faces. |
| 6 | Lobe, +X side | The block outside the underside sphere on the +X side of the tongue. The lobes hold the corners outward. |
| 7 | Lobe, -X side | The same on the -X side. |
| 8 | Barrel cone | The 45° cone where the underside sphere's cut meets a side face. It blunts the tip there. |
| 9 | Tongue | The slab, 4.55 mm either side of x = 0, that reaches in from the block: the neck and both arms. |
| 10 | Neck | The tongue between the lobes and the arms, inside the underside sphere. Its faces are the block inner faces. |
| 11 | Arm under the -Z center | The arm in the shell between the inner and outer spheres, under the -Z center's cap. |
| 12 | Arm under the -Y center | The other arm, under the -Y center's cap. |
| 13 | Tongue tip | The flat end of an arm, 5 mm from a face axis. |
| 14 | Arm top | The arm's outer face on the outer sphere. The center's cap slides over it. |
| 15 | J2 junction | Where a tongue side face meets a lobe underside. |
| 16 | J3 junction | Where a neck face meets an arm top. |

### Center piece

![The center piece from the core side, and cut through its axis, with numbered callouts](images/names/center.png)

| # | Name | What it is |
| --- | --- | --- |
| 1 | Face round | The round along the edge of the visible face. |
| 2 | Plan round | The round on each of the block's four vertical corners. |
| 3 | Tile pocket | The tile pocket, as on the corner. |
| 4 | Cap | The square block under the visible face. It holds the edges outward. |
| 5 | Cap cut face | The flat ring where the block is cut 22 mm out, so the underside sphere leaves no thin slivers at the corners. |
| 6 | Underside | The cap's inner sphere, which slides over the edge arms. |
| 7 | Root round | The round where the tube meets the underside. |
| 8 | Tube | The tube that runs in to the core around the sleeve. |
| 9 | Tube end | The inner end of the tube. |
| 10 | Bore | The bore that turns on the sleeve journal. |
| 11 | Bore-top chamfer | The 45° chamfer at the bore's outer end. |
| 12 | Shoulder | The flat ring that bears on the sleeve flange. |
| 13 | Counterbore | The wider bore around the sleeve flange, out to the tile pocket. |

### K core

![The K core cut through both joint bolts, and its lower half with one location key beside it, with numbered callouts](images/names/core.png)

| # | Name | What it is |
| --- | --- | --- |
| 1 | Upper core half | The upper hemisphere of the K core. |
| 2 | Lower core half | The lower hemisphere. |
| 3 | Bearing sphere | The dome that stops the feet and tongues inward. |
| 4 | Seam face | The flat face where the halves meet. |
| 5 | Seam rim chamfer | The chamfer round the seam face's rim. |
| 6 | ±Z bore | The bore round the ±Z center's tube. |
| 7 | Seat | The bore floor that a sleeve stands on. |
| 8 | Center bolt hole | The M2 clearance hole of a center bolt. |
| 9 | ±Z nut cavity | The enclosed hex cavity of the ±Z center nut. The nut drops in at a print pause. |
| 10 | ±X and ±Y bore | The bore round the ±X or ±Y center's tube, with a teardrop roof. |
| 11 | Bolt half groove | The ±X or ±Y bolt hole, split by the seam. |
| 12 | Seam nut cavity | The ±X or ±Y nut cavity, split by the seam. |
| 13 | Joint head counterbore | The upper half's counterbore for a joint bolt head. |
| 14 | Joint head pocket | The pocket the joint bolt head sits in. |
| 15 | Joint bolt hole | The clearance hole of an M2 × 25 joint bolt through both halves. |
| 16 | Joint nut counterbore | The lower half's counterbore for a joint nut. |
| 17 | Joint nut pocket | The hex pocket the joint nut sits in. |
| 18 | Counterbore rim blunting | The 45° cone that blunts a counterbore's rim on the dome. |
| 19 | Key pocket | A pocket in each half for a location key. |
| 20 | Location key | A printed key that lines up the halves. |

### S core spider

![The S core spider with numbered callouts](images/names/spider.png)

| # | Name | What it is |
| --- | --- | --- |
| 1 | Spider | The S core, one printed bicone. |
| 2 | ±Z seat | The flat disc at z = ±15 that a sleeve stands on. |
| 3 | Flat seat | The flat at x or y = ±15 that a sleeve stands on. |
| 4 | Bolt hole | The M2 clearance hole of a center bolt. |
| 5 | Keyhole slot | The nut cavity with its slot open to the outside. |

### Center stack

![The +Z center stack of sleeve, M2 × 18 bolt and M2 nut, and the sleeve cut through its axis, with numbered callouts](images/names/stack.png)

| # | Name | What it is |
| --- | --- | --- |
| 1 | Inner end | The sleeve's inner end, which stands on the core's seat. |
| 2 | Journal | The sleeve's outer cylinder that the center turns on. |
| 3 | Journal round | The round where the journal meets the flange. |
| 4 | Flange | The wider outer end of the sleeve. |
| 5 | Flange top | The sleeve's outer end, flush with the bolt head. |
| 6 | Head pocket | The pocket in the flange that the bolt head sits in. |
| 7 | Sleeve bore | The M2 clearance bore through the sleeve. |
| 8 | Bolt head | The head of the M2 × 18 socket head cap screw. |
| 9 | Bolt shank | The bolt's threaded shank. |
| 10 | Nut | The M2 hex nut. |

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
- **Center tension, one face.** Build that face's sleeve with a negative trim, from -0.1 to -0.4 mm (see the
  [Go API](../../docs/models/cubepuzzle.md)). It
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

The build fails with an error that names the parameter when a value is outside its range.

See the [construction instructions](instructions.md) for the dimensions and fits, and the
[Go API and build commands](../../docs/models/cubepuzzle.md) to change or export the model.
