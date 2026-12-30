# Model renderer

This page documents `tools/render`.

This package of the repository's Go module builds gallery models with Decad and renders their
tessellated meshes with SolidLens. Each image preset names a model and a shot.
Each model is a `renderkit.Model` that `registry()` in `models.go` returns: its single-image presets, its custom shots
(such as `readme`), whether it accepts `-kit`, and the committed outputs (`Jobs`) that `-all` regenerates. The shared
dispatch, scene and PNG helpers live in `internal/renderkit`. Add a scene builder and a preset entry in the model's
function in `models.go` for another model or shot.

Two flags work on the whole registry. `-list` prints one tab-separated line per committed output (model, shot,
kit or `-`, and the path relative to the repository root). `-all` regenerates every committed output, or those of an
explicitly given `-model`, and `-root DIR` sets the repository root (default: the nearest ancestor holding `go.mod`).
`-all` keeps going after a failed job and exits non-zero with the failed jobs listed. Both reject `-shot`, `-out`,
`-width`, `-height`, `-kit` and `-frames`.

```sh
go -C tools/render run . -list
go -C tools/render run . -all -model ballbearing
```

## Rendering on GitHub Actions

`go -C tools/render run -p 1 . -all` builds every model in one process and has run past a 3 GB memory limit. The `Render images` workflow (`.github/workflows/render-images.yml`) runs `-all` on GitHub runners
instead, with one job per model. Start it from the Actions tab or with `gh`, on `main` or on a branch, with
`model` set to `all`, to one model name that `-list` prints, or to several names separated by spaces:

```sh
gh workflow run render-images.yml --ref <branch> -f model=all
gh workflow run render-images.yml --ref <branch> -f model="clamparm fastener"
```

The `plan` job builds the renderer once, reads `-list`, and starts one `render-<model>` job per selected model.
An unknown name fails the `plan` job. Each `render-<model>` job runs `render -all -model <model>` and keeps every
file it wrote that differs from the ref, even when one of the model's jobs fails. The run summary lists those
files under each model's heading. The run commits nothing. The `collect` job merges the files of every model into
one artifact, `images`, with paths relative to the repository root, and no artifact when no image changed.
`gh run download` stops with `file exists` rather than overwrite a file, so download the artifact into `.tmp/` and
copy it over the checkout. From the root of a checkout of the same ref:

```sh
gh run download <run-id> -n images -D .tmp/images
cp -r .tmp/images/. .
git status --short
```

Check each changed model's README against its new images before committing them.

The spinning wheel also has an explicit work-in-progress mode:

```sh
go -C tools/render run . -model spinningwheel-preview -shot readme -out ../../models/spinningwheel/images
```

It draws completed native parts using the same constructors and pose as the strict model.
It records failed construction or meshing in `preview-status.json`, leaves assembly-wide joint cuts pending,
and labels every static image. Failed tools are excluded. It writes the hero, index, and five paired views.
The `spinningwheel/exploded` preset pulls the full wheel apart by sub-assembly (frame, wheel, treadle, footman and
gimbal, head, flyer, brake and drive band). The `readme` shot writes it as `exploded.png`, and writes one image per
distinct body (identical bodies share one) into `parts/` for the README's parts table.
The ordinary `spinningwheel` preset still requires the complete assembly. Preview mode does not regenerate
the animation or establish retention, clearance or interference checks.

The `ballbearing/hero` preset renders the 608-2RS nominal mounting envelope from its Decad body.
The `readme` shot writes a 1600 × 900 hero and 480 × 270 index:

```sh
go -C tools/render run . -model ballbearing -shot readme -out ../../models/ballbearing/images
```

`ballbearing/605zz` renders the 5 × 14 × 5 mm 605ZZ envelope through the same builder.
The readme shot also writes `605zz.png` at 1600 × 900, plus `top.png` (looking down the bore)
and `side.png` (looking at the outer surface) of the 608-2RS at the same size.

`fastener/<shot>` renders the bolts and nuts of `models/fastener`. The shots are `hero` (the default M2x10 bolt lying on
its side with its head toward the camera), `m2-bolt-head`, `m2-bolt-side`, `m2-bolt-underside`, `m2-bolt-lengths`,
`m2-nut-hero`, `m2-nut-top`, `m2-nut-side`, `m2-nut-low`, `m2-nut-withbolt`, `m5-bolt-hero`, `m5-bolt-head`,
`m5-bolt-side`, `m5-bolt-lengths`, `m5-nut-hero`, `m5-nut-top`, `m5-nut-side` and `m5-nut-withbolt`. The `lengths`
shots show every standard length and the `withbolt` shots show the nut on an M2x10 or M5x25 bolt. The `readme` shot
writes all of them and the index image.

`disclock/readme` renders the locked padlock from the front and back, the inside with the front half hidden, the
opened shackle, the exploded view, two sections through disc 2 (the right key turning the carrier, and a wrong key
held), each part and the index image. The `readme` shot also lays every printed part on the bed in its print
orientation (`print-bed.png`) and shows the shackle alone on its flat. The `print` shot writes one STL file per
printed part, each standing on the bed in its print orientation. Pass an output directory with `-out`.

`nandgate/readme` renders three joined gates with four press-again buttons from the front, the back and above, one gate
with its inputs out and in and from below, the output on either lane, the button cut open in its three rests, the
exploded view, each part and the index image.

`spiralspring/hero` renders the default spring lying flat with its axis up. The `top`, `low`, `root` and `sizes`
presets show the spiral from above, the underside, a close-up of the hub and spoke, and three springs of
different sizes. The `readme` shot writes all of them and the index image:
`go -C tools/render run . -model spiralspring -shot readme -out ../../models/spiralspring/images`.

`compressionspring/hero` renders the Lee LC 024C 14 M at its default 43.8 mm installed length. `side` looks across the
spring axis. `pressed` renders the Lee LC 026D 16 S at its 18.94 mm fully pressed length. The `readme` shot writes
the hero, index, side and pressed images:
`go -C tools/render run . -model compressionspring -shot readme -out ../../models/compressionspring/images`.

`torsionspring/hero` frames the default close-wound coil upright with both tangent legs in view. The `side` and
`top` presets show the coil height and the projected angle between the legs. The `readme` shot writes those three
views and the index image. Run `go run ./tools/render -all -model torsionspring` from the repository root.

`crankhandle/hero` renders the default 605ZZ crank lying on the arm's back face with the handle standing up, in the
hand-crank siren's crank colour with a dark handle. The `side` and `back` presets show it from the side and from below.
`cutaway` clips every body by the plane through the shaft axis and the pin axis, removes the half toward +X, and looks
from that side. `exploded` pulls the parts along the pin axis: the bolt 18 mm down, the nut 16 mm, the handle 32 mm and
the pin 75 mm up; each of the two clamp bolts goes 30 mm out of the arm's +X side and each clamp nut 45 mm out of the
-X side, far enough to clear the arm's outline in the view. `sizes` puts the 608-2RS crank 15 mm beside the default one. The `readme` shot builds each crank once
and writes all of them, the index image and one 480 × 270 image of each part in `parts/`. The `clamp` and `clamp-nut` views show both clamp bolts and nuts, aimed at z = 8 between them and framed from z = -1
to the hub's top. `clamp-section` cuts the arm
across the clamp nuts' pockets at x = -7, and `cross-section` cuts the pin across the first cross nut's pocket at
y = Throw - 3; both look into the cut:
`go -C tools/render run . -model crankhandle -shot readme -out ../../models/crankhandle/images`.

`plaquestand/hero` renders the default stand, blue, with the default plaque, grey, leaning in its slots, seen from the front
left and above; the bolts and nuts use the crank handle's hardware colour. The `frame` preset shows the brackets, rail
and hardware without the plaque, and `side` and `back` show everything from +X and from behind and above. `joint` cuts
every body by the plane x = 10, through bracket 1's mid-plane and its bolt, removes the outer half and looks into the cut
from -X. `exploded` pulls the parts apart: each nut 25 mm down and 30 mm outward along X, the rail 25 mm up, the bolts
45 mm up and the plaque the back rest's height plus 80 mm along the slot axis. `print` lays bracket 1 twice on its x = 0
face, the second one 10 mm behind the first, with the rail flat 10 mm in front. `sizes` stands the smallest (150 × 120 × 2 mm),
the default and the largest (400 × 350 × 15 mm) plaque with their stands left to right, 40 mm between the plaques.
`part-bracket`, `part-rail`, `part-bolt`, `part-nut` and `part-plaque` show each part alone. The `readme` shot builds the
default stand once and the smallest and largest once each, and writes every image, the index image and the five 480 × 270
part images in `parts/`:
`go -C tools/render run . -model plaquestand -shot readme -out ../../models/plaquestand/images`.

`cubepuzzle/hero` renders the default cube (K core) from the front, right and above, with the top layer turned 30°: black pieces,
dark blue sleeves, grey core halves and hardware, and tiles in the standard colours (+Z white, -Z yellow, +X red, -X orange,
+Y blue, -Y green). `front`, `top` and `bottom` show the assembled cube from -Y, from above and from below. `turn` turns the
+X layer 45°. `section` cuts every body by the plane y = 0, through the Z and X axes, removes the -Y half and looks into the
cut. `exploded` moves each core half 8 mm from the seam and moves, along each axis from the core outward, the nut, sleeve, center, the
center's tile and bolt apart, pushes each corner and edge out along its diagonal or bisector with its tiles further out,
and sends the keys straight up and down and the joint bolts and nuts away from the core. `exploded-back` is the same
layout from the opposite octant, where the parts that hide behind the core in `exploded` show. `print` lays one of each printed part, including the
spider, in its print orientation on the bed in a row. `spider` shows the S core with its six stacks. The `readme` shot builds
the K cube and the S cube once each and writes all of them, the index image and one 480 × 270 image of each part in `parts/`:
`go -C tools/render run . -model cubepuzzle -shot readme -out ../../models/cubepuzzle/images`.
It also writes the "Parts and names" diagrams in `names/`: the corner, edge, center, K core, spider and stack, each in one
or more views with numbered callouts. Each callout points at a point computed from the model's dimensions, and the
render fails if that point is hidden from the camera or lies on no surface. The `names` shot writes only these
diagrams: `go -C tools/render run . -model cubepuzzle -shot names -out ../../models/cubepuzzle/images/names`.

`clamparm/hero` renders the default pose of the clamp arm from the front, to the right and above, with the frame in orange,
the swivel in teal, the links in blue, the head in purple, the adapter in yellow and the knobs in green, the screw knobs in red and the pad in dark grey. The `side`,
`back` and `top` presets show it from +Y, from behind and above, and from above. `poses` puts the default, a raised
(`Shoulder` 90, `Elbow` -30, `Wrist` -60) and a folded (`Shoulder` 100, `Elbow` -115, `Wrist` 15) arm side by side along
X, 40 mm apart. `exploded` pulls the bolts of J2 to J4 45 mm out of their -Y faces and their nuts and knobs out of the +Y faces, moves the J1 bolt out to -Y and the jaw nut out to +Y, lifts the J1 nut and knob along +Z,
lifts the swivel off the frame, moves link B, the head and the adapter apart along the chain, and sends the pad, the clamp
screw and its knob down, with no two exploded bounding boxes intersecting. `clamp-section` clips the frame, pad, screw,
jaw nut and J1 parts at y = 0 and looks from -Y; `joint-section` clips link A, link B and the J3 bolt, nut and knob by
the plane through J3's axis, normal to link A; `interface-section` clips the head, adapter and stud parts at y = 0.
`interface` shows the head, the stud bolt and the stud knob without an adapter, close up. `part-<name>` renders one body
alone in its print orientation, for `frame`, `pad`, `swivel`, `link`, `head`, `adapter`, `knob`, `screw-knob`, `bolt-25`,
`bolt-35`, `bolt-40`, `bolt-70` and `nut`. The `readme` shot writes all of them, the 480 × 270 index image and the parts in `parts/`:
`go -C tools/render run . -model clamparm -shot readme -out ../../models/clamparm/images`.

`onewayclutch/hero` renders the default clutch with every body cut by the plane z = 9.25, the hub's mid-height, and the
+Z side removed, seen from the front and above, so the pawl heads in the ring's teeth, the arms and the back plate show, with the ring's
three ears outside them. The `front`, `back` and `side` presets show the whole clutch. `section` looks straight down the shaft axis onto
the same cut, and `cutaway` cuts every body by the plane x = 0 and looks from +X. `exploded` pulls the parts apart along
the shaft axis, with the axis running left to right on the screen: the nuts 30 mm below the back plate's hex pockets, then the hub 30 mm,
the ring 60 mm, the cover 90 mm and the bolts 120 mm above it. `adapter` draws the default clutch with the standard adapter
ring (`BuildAdapter`) bolted to its front, from the front, right and above; `adapter-exploded` pulls that assembly apart the
same way and adds the adapter 120 mm and the clutch's bolts and the adapter's bolts 150 mm above the back plate, with the
adapter's nuts 30 mm below it, like the clutch's own. `directions` puts the clockwise and counter-clockwise
sections side by side, and `sizes` puts the sections of the three shaft presets side by side. The `readme` shot builds each
clutch once, writes all of them, the index image and one 480 x 270 image of each distinct part in `parts/`, including `adapter` and `mount-bolt`:
`go -C tools/render run . -model onewayclutch -shot readme -out ../../models/onewayclutch/images`.

`turbinefan/hero` renders the default right-hand fan (192 mm rotor) from the front, right and above, with blade 1 up, in the
hand-crank fan's hub and blade colours. Every offset below scales with the rotor: s is the blade scale (rotor diameter
/ 128) and j the hub scale (hub radius / 14, at most 1.35), and the numbers in brackets are for 128 mm. The `front`, `back` and `side` presets show other angles. `setscrew` clips the hub, the blade
bolts and nuts and the set screw and its nut by the plane z = 4 and looks from the front; `joint` clips the hub, blade 1, its
bolt and nut and the set screw and its nut by the plane x = 0 and looks from +X. `exploded` pulls each blade 35 s mm out along
its radial line (52.5 mm at 192), each blade bolt its length + 14 mm out of the front face (39 mm; 30 mm at 128), each blade nut
18 j mm along its radial line (24.3 mm), the set screw 32 j mm along -Y (43.2 mm) and its nut 14 mm out of the back face; `exploded-back` shows the same offsets from behind, where the nuts are
visible. `sizes` puts the 608ZZ hub beside the 605ZZ hub, 2 hub radii + 12 mm apart (49.8 mm; 40 mm at 128), from behind. `setscrew`
clips to a box of hub radius + 6 mm, and `joint` frames the hub from hub radius + 11 mm behind blade 1's line to hub radius +
16 mm in front of it. `turbinefan/clutch`, `clutch-back`,
`clutch-cutaway` and `clutch-exploded` draw the clutch-mount fan (`ParamsForClutch` of the default clutch) on the real default
one-way clutch with its adapter ring, both in the clutch frame: `clutch` from the front, right and above, `clutch-back` from behind, `clutch-cutaway`
cuts every body by the plane through the axis and the 330 degree direction, which holds ear 3, adapter bolt 2 and the
clutch's 150 degree bolt, removes the half toward 60 degrees and looks from there. `clutch-exploded` runs the shaft axis left to right and pulls the parts apart along it: the ear nuts
30 mm behind the clutch (also 14 mm out along their ear), the clutch in place, the adapter 20 mm ahead, the adapter bolts 6 mm
ahead (between the clutch and the adapter), the hub and blades 40 s mm ahead (60 mm at 192; each blade 35 s mm and each blade nut
18 j mm out along its radial line, each adapter nut 18 mm out along its line), the blade bolts 40 s + their length + 14 mm
(99 mm at 192; 70 mm at 128) and the ear bolts the larger of 110 mm and that + 40 mm ahead (139 mm at 192). The
`turbinefan/print`, `print-side` and `print-end` draw the default blade lying beside its nose rib (`BuildBladePrint`), +Z
up, toward the bodies' bounds centre: `print` from the stud end, the pressure side and above, `print-side` from the
suction side a little from above (tip on the left), `print-end` from the tip end along the radial line. `print-bed`
looks straight down on the bed, tip on the right, with both bodies cut at z = 0.15 (`turbinePrintBedClip`), just over
the middle of the first layer, so it shows the blade's two bed spots and the rib's footprint. The rib is meshed at
0.2 mm, the blade at 0.05. The
`readme` shot writes all of them, the index image and one 480 × 270 image of each part in `parts/`, including `adapter-bolt`,
`ear-bolt` and `harness`:
`go -C tools/render run . -model turbinefan -shot readme -out ../../models/turbinefan/images`.

`dovetail/hero` renders the default dovetail demo (two blocks joined by the dovetail, the tail block orange and the
socket block blue) from the front, right and above. The `end` preset looks along the slide direction at the profile,
`rear` looks from behind and the left, and `low` from below. `exploded` pulls the first block 15 mm toward -Y and the second
15 mm toward +Y, along the slide direction. `tail-block` and `socket-block` show one block each at 480 × 270. The
`readme` shot writes all of them, the index image and the two block images in `parts/`:
`go -C tools/render run . -model dovetail -shot readme -out ../../features/dovetail/images`.

`hsw/hero` renders the default Honeycomb Storage Wall knob plate from the front and above, in orange. `top` and `side`
look straight at it, `knob` shows one knob, `seated` adds the grey wall patch and `exploded` pulls that patch 40 mm off
the knobs. `single-row`, `row-gap`, `single-column`, `l-shape`, `one-knob`, `area-gap` and `dropped` show constrained
and thinned layouts from the front. The `readme` shot writes all of them and the index image: `go run ./tools/render -all -model hsw`.

`pinring/hero` renders the default pin ring. The `top`, `side` and `low` presets show other angles.
The `readme` shot writes all of them and the index image.

From the repository root, regenerate the spur gear hero image with:

```sh
go -C tools/render run . -model spurgear -shot hero -out ../../models/spurgear/images/hero.png
```

Regenerate the helical gear hero from the verified 17-tooth model with:

```sh
go -C tools/render run . -model helicalgear -shot hero -out ../../models/helicalgear/images/hero.png
```

Regenerate the herringbone gear hero from its verified 17-tooth model with a
3 mm bore and 0.1 mm outer-cap chamfers:

```sh
go -C tools/render run . -model herringbonegear -shot hero -out ../../models/herringbonegear/images/hero.png
```

`-width` and `-height` override the preset's 1600 × 900 pixel size. Paths given
to `-out` are relative to `tools/render`. The renderer writes a temporary PNG
in the output directory and renames it after rendering succeeds.
For other spur gear angles, use `-shot top` or `-shot low` with the matching
filename in `models/spurgear/images`.

Animation output can use the same model scene builders when an animation preset is added.

The `bevelgear/hero` preset renders the 31/31 spiral pair at 35°, with a
post-join 7.75 mm bore in each member, beside a bored 32/16 straight-tooth pair at
Module 4. The preset enlarges the spiral pair fourfold so both pairs have the same
pitch diameter, and it moves the straight pair along X until the two bounding boxes
are 30 mm apart. Regenerate that image from
the repository root with:

```sh
go -C tools/render run . -model bevelgear -shot hero -out ../../models/bevelgear/images/hero.png
```

The `top`, `high`, and `low` presets show only the source-default spiral pair, at
its own size, from three more angles. The `straight-top`, `straight-high`, and
`straight-low` presets show only the 32/16 straight pair. Regenerate the README
images with:

```sh
go -C tools/render run . -model bevelgear -shot top -out ../../models/bevelgear/images/top.png
go -C tools/render run . -model bevelgear -shot high -out ../../models/bevelgear/images/high.png
go -C tools/render run . -model bevelgear -shot low -out ../../models/bevelgear/images/low.png
go -C tools/render run . -model bevelgear -shot straight-top -out ../../models/bevelgear/images/straight-top.png
go -C tools/render run . -model bevelgear -shot straight-high -out ../../models/bevelgear/images/straight-high.png
go -C tools/render run . -model bevelgear -shot straight-low -out ../../models/bevelgear/images/straight-low.png
```

The `bevelgear/exploded-spiral` and `bevelgear/exploded-straight` presets pull each pair apart along its
shafts, the driving gear along +X and the pinion along +Y, each by 0.4 of the pair's bounding box diagonal. The
`readme` shot writes them as 1200 × 1000 pixel `exploded-spiral.png` and `exploded-straight.png`, and writes
480 × 270 pixel `parts/spiral-gear.png`, `parts/straight-driving.png` and `parts/straight-pinion.png` for the
parts table.

The `readme` shot builds each model once and writes a 480 × 270 pixel
`index.png` for `models/README.md`. For helical and herringbone gears it also
writes 1600 × 900 pixel `top.png` and `low.png` views. For bevel gears it
writes a 1600 × 900 pixel `hero.png` and eight 1200 × 1000 pixel views (the two exploded views and `top.png`, `low.png`,
`high.png`, `straight-top.png`, `straight-low.png`, and `straight-high.png`) with outlines
enabled. The hero camera is shifted sideways until the left and right margins match. The hero
scene sets the edge tolerance to 0.12 mm for every image size, so the 480 × 270 pixel index
draws the same outlines as the hero. Each view's camera is shifted and its field of view is set
so the gears sit in the middle of the image with a 6% margin on every side:

```sh
go -C tools/render run . -model spurgear -shot readme -out ../../models/spurgear/images
go -C tools/render run . -model helicalgear -shot readme -out ../../models/helicalgear/images
go -C tools/render run . -model herringbonegear -shot readme -out ../../models/herringbonegear/images
go -C tools/render run . -model bevelgear -shot readme -out ../../models/bevelgear/images
```

The `cycloidal/hero` preset renders the assembled two-disc drive. The `cycloidal/exploded` preset pulls the
housing, both rotor discs, cam, plate and pins apart along the drive axis in Decad's derived explode mode (`parts.Set.Explode`, with the
housing as ground). The `readme` shot writes the
480 × 270 pixel `index.png`, the 1600 × 900 pixel `hero.png` and `exploded.png`, three 1200 × 675 pixel
assembled views (`assembled-output.png`, `assembled-input.png`, `assembled-side.png`), and a 480 × 270 pixel
image in `parts/` for every named body:

```sh
go -C tools/render run . -model cycloidal -shot readme -out ../../models/cycloidal/images
```

The `planetarygearbox/hero` preset renders the default two-stage gearbox fully assembled. The ring and both covers
are cut open with solidlens `Model.Clip` along the plane through the axis that holds the X axis, removing the half
toward negative Y, and the camera looks from that side; every other part is drawn whole. The `readme` shot writes
the 480 × 270 pixel `index.png` and 1600 × 900 pixel `hero.png` from one build. It also writes one 480 × 270 pixel
image of each unique part in `images/parts/`: the ring, one cover, the sun, one planet, one bearing, the input
shaft, the carrier, the carrier pin, the link shaft, the output shaft and one collar ring. It also writes three 1200 × 675 pixel views of the whole two-stage
gearbox with nothing cut, `assembled-output.png`, `assembled-input.png` and `assembled-side.png`, which the
`planetarygearbox/assembled-output`, `assembled-input` and `assembled-side` presets render alone. The `planetarygearbox/fasteners-section` and `fasteners-exploded` presets cut a one-stage housing along the plane through
the first bolt of each cover and draw its bolts, nuts, covers and ring in place and pulled apart along the bolt.
The `planetarygearbox/ear-section` preset cuts the one-stage ring along the plane through the axis and the first
mounting ear, on +Y, and draws the ear's bolt and nut in place, from +X. The `readme` shot writes all three, the last
as `ear-section.png`. The `planetarygearbox/part-ring`, `part-cover`, `part-sun`,
`part-planet`, `part-bearing`, `part-carrier`, `part-carrier-pin`, `part-input-shaft`, `part-link-shaft`,
`part-output-shaft` and `part-collar` presets
render one of them alone. The shafts are seen from almost level with them so the flat and the collar or step show, and the
carrier from below so its through sockets show. A 1600 × 900 pixel exploded view, `exploded.png`, pulls the
whole two-stage gearbox apart along its axis with nothing cut and without its bolts and nuts, the ears' included. The offsets come from
`parts.Set.Explode` over `Gearbox.Set` in Decad's derived mode, which `Gearbox.Explode` runs with the front cover held
in place. Both ends read bearing, cover, shaft from the outside in: each cover bearing sits outside its cover, beyond
its shaft's free end, and each shaft sits on the inner side of its cover. The ring and the front bearing sit 20 mm
from the parts below them. The render also moves each planet, its bearing and its carrier pin 45 mm outward from the axis,
along that planet's own direction, so the three planets of a stage show side by side. The camera looks from nearly
level, 50° round the axis from the first planet, so no planet lines up with the sun and the carriers show edge on. The
`planetarygearbox/exploded` preset renders it alone.

The `motion` shot writes `images/motion.gif`, 960 × 320 pixels and 78 frames, of the two-stage gearbox in three
panels: the hero's cutaway, the input end from below and the output end from above, with a caption strip that reads
the input and output shaft angles. Each frame moves the tessellated bodies rigidly: the input shaft and first sun
turn by the input angle, each carrier by Zs/(Zs+Zr) of its sun's angle, the next sun with the carrier before it, and
each planet is carried around with its carrier while turning by -Zr/Zp of the carrier's angle about its own axis.
Each frame turns the input by half the sun's tooth pitch, so the sun's teeth do not seem to run backward. The 40
input angles play forward and then back, so there is no jump where the animation repeats; a one-way loop would need
the input to turn 7,056 times. All frames share one 255-color palette made from the colors the frames
use most, and each frame after the first stores only the box around the pixels that changed. The `readme` shot
writes it too.

```sh
go -C tools/render run . -model planetarygearbox -shot readme -out ../../models/planetarygearbox/images
go -C tools/render run . -model planetarygearbox -shot motion -out ../../models/planetarygearbox/images/motion.gif
```

The `-kit` flag renders a bearing kit of `planetarygearbox.SupportedCombinations()` instead of the default. It applies
only to `-model planetarygearbox` and any other model with `-kit` is an error. The single-preset shots
(`planetarygearbox/hero`, `assembled-*`, `part-*` and `exploded`) honour it. With `-shot readme` it builds one two-stage
gearbox and writes `hero.png` (1600 × 900), `assembled-output.png`, `assembled-input.png` and `assembled-side.png`
(1200 × 675), `exploded.png` (1600 × 900) and `parts/<part>.png` (480 × 270). It writes
no `index.png`, fastener images or `motion.gif`, because they do not depend on the bearings. A kit whose planet and
shaft bearings differ writes `parts/planet-bearing.png` and `parts/cover-bearing.png` in place of `parts/bearing.png`.
The `part-bearing` preset of such a kit shows the planet bearing.

```sh
go -C tools/render run . -model planetarygearbox -kit planet605-shaft608 -shot readme -out ../../models/planetarygearbox/images/kit-planet605-shaft608
go -C tools/render run . -model planetarygearbox -kit planet608-shaft605 -shot readme -out ../../models/planetarygearbox/images/kit-planet608-shaft605
go -C tools/render run . -model planetarygearbox -kit planet608-shaft608 -shot readme -out ../../models/planetarygearbox/images/kit-planet608-shaft608
```

The `screwgear` presets build the default mechanism once (about 40 seconds and 1.3 GB) and render its three bodies
as separate meshes: ribbon A in blue, ribbon B in orange and the sleeve in grey, each with outlines. The camera frames
the sleeve and the 70 mm of ribbon around it, so the 178.5 mm ribbons run off the image edges. The `hero`, `top` and
`low` presets write one image each; the `readme` shot writes `index.png`, `hero.png`, `top.png`, `low.png`,
`exploded.png`, `cutaway.png` and the 480 × 270 pixel `parts/ribbon-a.png`, `ribbon-b.png` and `sleeve.png` from one
build. The `screwgear/exploded` preset pulls each ribbon 115 mm out along its own axis and lifts the two 40 mm apart
along the sleeve's axis, framed on every vertex, and renders alone. The ribbons are meshed at 0.1 mm and the sleeve at 0.2 mm, the finest chord
Decad accepts for it:

```sh
go -C tools/render run . -model screwgear -shot hero -out ../../models/screwgear/images/hero.png
go -C tools/render run . -model screwgear -shot readme -out ../../models/screwgear/images
```

The `cutaway` preset cuts all three bodies open along the world XZ plane, which holds the sleeve's axis and the
reference direction ê, and removes the half toward negative Y. The camera looks from that side, so the view shows the
inside of the sleeve and the two ribbons meshing in its hollow. It sets solidlens `Model.Clip` on each model, with a
lighter, unlit `Cap` material in each body's colour so the cut faces read as flat solid faces. The `readme` shot also
writes `cutaway.png`, and the preset can be rendered on its own:

```sh
go -C tools/render run . -model screwgear -shot cutaway -out ../../models/screwgear/images/cutaway.png
```

The `escapement/hero` preset renders the default Graham escapement at its default Phase 0.25, with the pendulum at rest, from the
front and a little above and to the right. The front plate is in the picture, and the wheel, anchor and drive show
through its windows. The `readme` shot builds the movement once and writes the 480 × 270 pixel `index.png`, the 1600 × 900 pixel
`hero.png`, `exploded.png`, and the 1200 × 675 pixel `assembled-front.png`, `assembled-angle.png`,
`assembled-side.png`, `closeup.png` and the 1000 × 1000 pixel `assembled-back.png` (from behind, through the back plate's windows, with the lights turned to shine on its back faces), and a 480 × 270 pixel image in `parts/` for each of 20 kinds of body. The
`escapement/closeup` preset is a near-orthographic front view at Phase 0, where the entry pallet holds a tooth, of the pallets and the
teeth between them with the front plate, the crutch, the crutch collar, the knob collar, the pendulum and the other parts in front of the anchor left out. The `escapement/exploded` preset
renders the layout that `Movement.Explode` takes from Decad's derived explode mode (`parts.Set.Explode`), seen from
`(-1, 0, 1.2)`. Each part stays on its own axis, and a layer steps sideways only where a part it joins would hide it.
The preset draws a dotted line from each part of 13 mm or more that left its own line back to the part it joins, from
`Exploded.Guides`. `TestEscapementExploded` checks that no two parts overlap, that the layout stays under 150 × 250 ×
350 mm, and that a part joined to another and covered by it from that camera lies on the other part's axis. The `part-back-plate`, `part-front-plate`, `part-escape-wheel`, `part-anchor`, `part-crutch`,
`part-pendulum`, `part-suspension-pin`, `part-suspension-cap`, `part-great-wheel`, `part-pawl-carrier`, `part-mainspring`, `part-spring-retainer`, `part-spring-anchor-pin`, `part-winding-knob`,
`part-escape-arbor`, `part-pallet-arbor`, `part-great-wheel-arbor`, `part-end-collar`, `part-bearing` and `part-bolt` presets
render one of them alone, the bolt with its nut.

The `motion` shot writes `images/motion.gif`, 960 × 540 pixels and 36 frames, of one pendulum period. Frame `k` is Phase
`k/36`. The build is made once at the default phase and each frame turns the tessellated wheel and arbor, the anchor, pallet arbor, crutch and crutch collar, and the pendulum and its bearing by the change in the angle `Motion` gives, about their own axes. Both plates stay in, because they are fixed.
The front bearings, the bolts and the drive train are left out, because the drive does not repeat in one period. The wheel
advances one tooth in the loop, so the loop has no jump. A readout under the picture gives the pendulum, anchor and wheel
angles.

```sh
go -C tools/render run . -model escapement -shot readme -out ../../models/escapement/images
go -C tools/render run . -model escapement -shot motion -out ../../models/escapement/images/motion.gif
```

The `swisslever/hero` preset renders the default Swiss lever escapement at its default Phase 0.25, with the balance at
rest and the impulse pin on the line of centres, from the front and a little above and to the right. The front plate
is in the picture, and the wheel, lever and balance show through its windows. Every swisslever preset builds the
movement with `swisslever.Build`, the real build. The `readme` shot builds it once and writes the 480 × 270 pixel
`index.png`, the 1600 × 900 pixel `hero.png` and `exploded.png`, the 1200 × 675 pixel `assembled-front.png`,
`assembled-angle.png`, `assembled-side.png` and `closeup.png`, the 1000 × 1000 pixel `assembled-back.png` (from behind,
with the lights turned to shine on the back faces), and a 480 × 270 pixel image in `parts/` for each distinct body.

The `swisslever/closeup` preset is a near-orthographic view from behind, at Phase 0.25, of the pallets, the fork, the
dart, the safety roller and the impulse pin. The pin stands out of the rear face of the roller table, so only a view from
the rear shows it in the fork. The view leaves out the plates, the bearings, the nuts, the bolts, the balance wheel, the
hairspring, its retainer, the crank and the crank collar.

The `swisslever/exploded` preset pulls the movement apart along its depth by fixed offsets, seen from `(1, 0.3, 0.9)`.
The three arbors stay where they are. Every later layer moves forward until it lies in a slab of its own, 16 mm in front
of the layer behind it, and a dotted line joins each part of 13 mm or more back to the place it assembles. The layers,
from the back, are the three arbors; the three back bearings; the back plate; the four nuts; the entry stone with the
safety roller; the exit stone; the lever; the escape wheel with the roller table; the balance wheel; the hairspring;
the hairspring retainer; the three front bearings; the front plate; the four bolts; the crank collar; and the winding
crank. This order is the assembly order for the README's alt text. `TestSwissExploded` checks that every body has an
offset, that the layers keep their gap, that no two bodies overlap or touch, and that the exploded parts fill at least
80% of the image width or height. It skips while `swisslever.Build` is blocked by decad. `TestSwissPresets` checks the
image sizes and that the layers and the parts table name every body once, and `TestSwissMovers` checks the animation's
turn angles. Neither needs a build.

The `part-back-plate`, `part-front-plate`, `part-bearing`, `part-escape-arbor`, `part-pallet-arbor`,
`part-escape-wheel`, `part-lever`, `part-entry-stone`, `part-exit-stone`, `part-safety-roller`, `part-roller-table`,
`part-balance-wheel`, `part-hairspring`, `part-hairspring-retainer`, `part-winding-crank`, `part-crank-collar`,
`part-bolt` and `part-nut` presets render one of them alone. The six bearings, the four bolts and the four nuts are
identical, and the Balance Staff is the Pallet Arbor built twice, so `part-pallet-arbor` stands for both.

The `motion` shot writes `images/motion.gif`, 960 × 540 pixels and 360 frames: one whole turn of the crank, which is
15 balance periods of 24 frames. Frame `k` is Phase `(k mod 24)/24` of period `⌊k/24⌋`, with the wheel angle carried
on by one tooth for each whole period before it, so the last frame leads back into the first with no jump. The build
is made once at the default phase, and each frame turns the tessellated escape wheel, escape arbor, winding crank and
crank collar by the change in the wheel angle, the lever and pallet arbor and both stones by the change in the lever
angle, and the balance staff, safety roller, roller table, balance wheel and hairspring retainer by the change in the
balance angle, each about its own axis. The change is measured from the pose `swisslever.Build` backs off the last
contact (`BuildBackoff`). Each frame moves every hairspring vertex with `Geometry.HairspringFlex` for the frame's
balance angle, so the hub turns with the balance and the eye stays on the stud. The front plate, the front bearings
and the bolts (`swissMotionHidden`) are left out so the mechanism shows; the front plate is drawn clipped at 0.05 mm
behind its inner face, which leaves only the hairspring stud. Over each frame the shot draws a fixed clockwise blue
arrow with the word "turn" outside the crank's circle and notes in the left margin saying that the hand is the only
power. A readout under the picture gives the balance, lever, and wheel and crank angles. `TestSwissMotionDrive`
checks that the crank and its collar turn with the wheel in every frame, that the wheel never runs back by more than
its recoil, that one loop turns the crank once and returns the balance and the lever to their first angles, and that
the crank, its collar and the hairspring are not among the bodies left out.

Run these once `swisslever.Build` is accepted by decad. Each command builds the movement, which takes about a minute:

```sh
go -C tools/render run . -model swisslever -shot readme -out ../../models/swisslever/images
go -C tools/render run . -model swisslever -shot motion -out ../../models/swisslever/images/motion.gif
go -C tools/render test -count=1 -run 'TestSwiss' .
```

A single preset renders with `-model swisslever -shot <name> -out <file>`, for example
`-shot exploded -out ../../models/swisslever/images/exploded.png`.

The `gallery/hero` preset renders four ornamental spur gears in antique brass and dark bronze at 1600 × 900.
A centered DECAD GALLERY wordmark uses the bundled DejaVu Serif font.
The top view crops each gear against an image edge: gear 1 at the upper left, gear 2 at the lower right,
gear 3 at the lower left, and gear 4 at the upper right. Smaller spur gears of varied sizes, rotations and ornaments scatter along the remaining frame edges.
It builds each toothed wheel with `models/spurgear`. The largest wheel has a seven-petal rosette above
two rings of drilled openings. The other wheels have an eight-point compass rose with triangular openings,
six swept vanes, and a hexagonal grille with eighteen cells. Revolved profiles form the stepped hubs,
double ridges around the rims, and eyelets around the rosette.
Regenerate the image when the spur gear geometry or this scene changes.

```sh
go -C tools/render run . -model gallery -shot hero -out ../../docs/images/gallery.png
```

The `handcranksiren/hero` preset builds the default siren once and renders it from the front, left and above (camera at (-250, -650, 330)), with each
part coloured by its group. Operator forward is -X and the crank is on the right (+Y). The `handcranksiren/view-rear`,
`view-side` and `view-top` presets render the whole siren from behind the operator, from the right and from above, with
forward at the top (1200 × 675), and `TestHandCrankSirenView` renders one of them. The `handcranksiren/cutaway` preset
clips the drum, stator, collector and horn by the plane Z = 84 with the top half removed, so the rotor, vanes, ports,
collector cavity and horn bore show. The `handcranksiren/exploded` preset pulls the parts apart by fixed offsets, seen
from behind the operator, on the left and above (camera at (650, -450, 330)): the collector and its nuts and the throat bolts by -135 in Y, the horn and the throat
nuts by -135 in Y and -60 in X, the stator -95, the rotor -65, the grip and its bolts -45, the drum and its bolts and
the collector bolts -35, the front bearings +20, the plane-2 gears +40, the plane-1 gears +60, the frame and the gearbox nuts +85, the rear bearings +110,
the rear plate and its bolts +135 (the shafts lift 160 in Z and the front bolts move -25 in Y). The crank moves +230,
clear of the rear plate, and comes apart from there along the pin axis as the `crankhandle/exploded` preset pulls it:
the pin bolt 18 back, the pin nut 16 and the handle 32 out, and the pin 95 out, clear of the handle. The cross bolts go
with the pin and 14 further along the arm, their nuts 14 back toward the shaft. Each clamp bolt pulls 30 out of the
arm's side face and each clamp nut 25 the other way along its line, past the far jaw, where the arm does not hide it.
The `readme` shot builds the siren once and writes `hero.png`,
`index.png` (480 × 270), `exploded.png`, `cutaway.png`, `view-rear.png`, `view-side.png`, `view-top.png` and one
480 × 270 image per unique part (28) in `parts/`:

```sh
go -C tools/render run . -model handcranksiren -shot readme -out ../../models/handcranksiren/images
```

The `handcrankfan/hero` preset builds the default fan once and renders it from the operator's side, with each part
coloured by its group. The `handcrankfan/exploded` preset renders the same fan pulled apart by Decad's `parts.Set.Explode`, with the
offsets it computes from the model's joints. The `handcrankfan/view-crank`, `view-rear` and `view-below` presets render
the whole fan from the crank side, from behind and above, and from below (1200 × 675); `TestHandCrankFanView` renders
one of them. The `readme` shot builds the fan once and writes `hero.png` (1600 × 900),
`index.png` (480 × 270), `exploded.png` (1600 × 900) and the three views. It also writes one 480 × 270 pixel image of each unique part in
`images/parts/`, which the README's parts table shows: the gearbox, the grip, a grip screw, the three gears and the
pinion, the three shafts, a bearing, the crank arm, pin, pin bolt and handle, the hub, a blade, a blade bolt and the set
screw. The bolt images (`gearbox-bolt`, `gearbox-screw`, `grip-screw`, `crank-pin-screw`, `fan-bolt` and `fan-set-screw`) draw the bolt with its nut,
which the part row names in its `with` field. The
`handcrankfan/part-gearbox`, `part-grip`, `part-grip-screw`, `part-crank-gear`, `part-drive-gear`, `part-driving-gear`,
`part-pinion`, `part-crank-shaft`, `part-drive-shaft`, `part-fan-shaft`, `part-bearing`, `part-crank-arm`,
`part-crank-pin`, `part-crank-pin-screw`, `part-crank-handle`, `part-fan-hub`, `part-fan-blade`, `part-fan-bolt` and
`part-fan-set-screw` presets render one of them alone, each from its own side:

```sh
go -C tools/render run . -model handcrankfan -shot readme -out ../../models/handcrankfan/images
```

The `animation` shot writes `motion.gif`: 72 frames of one crank turn, 1000 × 560, in two panels. The left panel
shows the crank side and the right panel the spur and bevel gears from above and behind, with the crank arm left out. It builds the fan once and meshes each part
from its real body. Each frame turns the crank parts about the crank axis by the crank angle, the drive shaft and its gears the other
way round, and the fan parts about the fan axis by twice the crank angle, so the fan turns twice and the loop has no jump. The 5° step keeps the 32-tooth gear's
11.25° tooth pitch from seeming to run backward. `-frames` shortens it, which `TestHandCrankFanMotion` uses:

```sh
go -C tools/render run . -model handcrankfan -shot animation -out ../../models/handcrankfan/images/motion.gif
```

The `yosemunet` preset renders the T-shaped hip-roof corner from the
eaves side, the side and above. The exploded view pulls beam A along
its tenon, withdraws the wedge along the kerf and lifts the hip and jack rafters.
The `exploded-lock` and `exploded-rafters` views show the seated tenon's kerf
and the rafter seats beside the seated hip.
The `readme` shot builds the corner once and renders the hero,
index, three assembly views and six part images.

```sh
go run ./tools/render -all -model yosemunet
```

The `yosemunecross` preset renders the cross-shaped hip-roof corner.
Its exploded view lifts the dovetailed beams, hip and rafters.
The `exploded-rafters` view keeps the hip seated to show the two cheek housings.
The `readme` shot renders the hero, index, three assembly views and six
part images from one build.

```sh
go run ./tools/render -all -model yosemunecross
```

The `yosemunetwist` preset renders the framed roof with the keyed interior
post, fitted rafters and mitered eaves boards. The `readme` shot builds the hero,
index, rear, plan, exploded overview and 24 part images. It also writes
`exploded-frame`, `exploded-hip`, `exploded-key`, `exploded-rafters` and
`exploded-boards` with guides along the insertion paths.
The `exploded-rafters-near` and `exploded-rafters-opposite` views show the
blind mortise on each hip cheek.

```sh
go run ./tools/render -all -model yosemunetwist
```

## Checking output is unchanged

A refactor of the renderer must not change any image. `scripts/render_compare.py` renders every job (or the models
named by `--model`) with the renderer at a base revision and at the working tree, then compares the files byte for byte:

```sh
python3 scripts/render_compare.py --base origin/main
python3 scripts/render_compare.py --base origin/main --model ballbearing --model fastener
```

The jobs come from `go run ./tools/render -list`, so the head renderer must support `-list`. A job that fails on both
sides passes and prints both errors. A job that fails on one side, or writes different files or bytes, is a mismatch and
the script exits 1. When bytes differ, the script renders the base again. A file that also differs between the two base
runs is reported as `nondeterministic`: open both images and confirm they look the same. Never regenerate committed
images to make the check pass. Output goes to `.tmp/render-compare/`.
