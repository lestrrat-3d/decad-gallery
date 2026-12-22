# Seven-segment display

**Build status:** Not built yet.

![The display showing the digit 2: seven rotors turn in windows of the top plate, a yellow face toward the viewer where a segment is lit and black where it is off, on an open frame with a push button on the front](images/hero.png)

A printed, mechanical digit counter that shows 0 to 9. Press the button and it moves to the next digit. Seven small
rotors turn in windows of a top plate, one for each segment of the digit. A lit segment tips its yellow face toward you,
and an unlit one shows black. Every part keeps one filament color, so only the angle of a rotor changes what you see.

The display stands on its back wall, with the face toward you and the button at the top. The tip shows best from above.
From the button side at 30 degrees elevation, the yellow fills only 50 to 54 % of a horizontal segment's window (a, g,
d) across it.

Nobody has printed and tried this model, so everything here about how it moves and feels is calculated, not measured.

**Clearance adjustment:** Mixed. The custom fits are fixed; the bearings, bolts and nuts keep their nominal size.

## Using it

A press moves the button 10.0 mm. The head stands 31.9 mm above the front wall at rest and ends flush with the housing's
bezel, 21.9 mm above the wall, at the bottom of the stroke. Expect a firm press: about 20 to 22 N on ideal ramps and up
to about 35 N with friction.

Press the button all the way down each time. If you let go early, friction can hold the rotor part way instead of letting
it slide back to the old digit. The shaft cannot turn backward.

The teeth of the button mechanism have 0.02 mm gaps between tip and root. The print must hold that, or the teeth will
bind. Keep the display standing on its back wall: lying down, the cams rest on the slider pins. If it is turned over, the
plates still hold the rotors and sliders in place, but their angles shift. Do not turn it over with the button in motion.

## Views

The face seen from above, and at 45 and 30 degrees above the face, with the four top-plate bolts sunk flush in its corners. The lit rotors show yellow; the unlit ones show black.
Rotors b, c, e and f stand on the sides and a, g and d lie across.

![The face from above: the top plate with seven windows, each holding a rotor](images/top.png)

![The face from 45 degrees above the front: yellow faces tipped up on the lit segments, black bodies on the others](images/oblique45.png)

![The face from 30 degrees above the front](images/oblique30.png)

![The display from the button side: the button in its housing on the front wall, with the open frame and the top plate above it; the plate hides the rotors from this angle](images/front.png)

![The display from the side: the seven cams stacked on the shaft under the face, with the sliders above them](images/side.png)

## How it works

A camshaft runs under the face and carries seven cams, one for each segment, stacked 16.5 mm apart. Each cam has a
closed groove in its face. A pin on the segment's slider rides in that groove, so the cam both pushes the slider up and
pulls it down without a spring. The groove is 24.75 mm from the shaft where the segment is unlit and 29.25 mm where it is
lit, with a smooth ramp between. A cone on the slider's tongue sits in a slot in the rotor above, so the slider's 4.5 mm
rise turns the rotor by about 90 degrees.

The button works like the one on a click pen. A hub is pressed on the end of the shaft, and a rotor slides on the hub,
held up by a spring inside a fixed ring of ten notches, the crown. The first 2.0 mm of a press pushes that rotor clear of
the crown. The next 8.0 mm turn it, the hub and the shaft 32.1 degrees on matching spiral ramps. Every cam has finished
moving its segment by 29.55 degrees, so the new digit shows on the way down. When you let go, the spring lifts the rotor
onto the crown's short ramp, which turns it the last 3.9 degrees into the next notch, where it locks.

![The display cut through the middle: the camshaft, the cams and the sliders, each part in its own color, the cut faces in the same colors](images/cutaway.png)

### How a slider drives its rotor

The next images are close-ups of one slider and its rotor, cut through the slider's drive cone so the plates in front do not
hide it. The cone stands 2.1 mm off the rotor's axis. In these images the slider (blue) and the groove pin (red) are
colored so they read against the black rotor; in the model both are black. The rotor's yellow face shows as a strip, or as
the wall behind the cut, as the rotor turns. The cradle plate and the top plate are the pale parts at the edges.

Segment a stands for a, g and d. At rest (digit 1, segment off) the slider is low and the rotor lies on its side. The
cone, the thin tapered tip of the slider's tongue, reaches into the stadium-shaped pocket in the rotor's notch wall:

![Segment a at rest, cut through the drive cone: the blue slider's tongue ends in a thin cone that enters the dark cone pocket of the rotor's notch, with the rotor lying on its side and the yellow wall behind the cut](images/engage-a-rest.png)

Half way up the cam ramp the slider has risen and the cone, still in its pocket, has begun to turn the rotor:

![Segment a half way through its lift: the cone is still in the rotor's pocket, the slider is part way up and the rotor has started to turn](images/engage-a-mid.png)

At the top (digit 2, segment lit) the slider has risen 4.5 mm and the rotor has turned about 90 degrees, its yellow face on
top under the top plate. The cone is still in the pocket, higher in it:

![Segment a lit, cut through the drive cone: the slider is 4.5 mm higher, the cone is in the rotor's pocket and the rotor stands with its thin yellow face on top](images/engage-a-lit.png)

The same lift as an animation, one digit step with the first and last poses held, with the shaft angle and the slider's
rise printed on each frame:

![Segment a over one digit step: the cam lifts the slider, the cone in the pocket carries the rotor from lying on its side to yellow face up](images/engage-a-motion.gif)

On a, g and d the groove pin is a separate part. This is the same slider cut through the middle of its stem, seen from the
side with the cam behind it: the red pin sits in the keyed hole in the stem's face and its tip enters the groove of the cam
(teal). The pale bars at the top are the guide plate and the cradle plate:

![Slider a's stem cut through the groove pin: the red pin seated in the stem's keyed hole, its tip in the teal cam's groove](images/engage-a-pin.png)

Segments b, c, e and f have two notches in their rotor and the pin is part of the slider. Segment b is shown from the side,
cut through its drive cone. Here the segment is off (digit 5), with the rotor on its side and the cone in the first notch's
pocket. The second notch, empty here, is the one that c and f use:

![Segment b at rest, cut through the drive cone: the blue slider's tongue with its cone in the pocket of the rotor's first notch, the second notch empty, the rotor on its side](images/engage-b-rest.png)

And lit (digit 2), the slider 4.5 mm higher and the rotor's yellow face on top:

![Segment b lit: the slider is higher, the cone is in the pocket of the first notch, and the rotor has its yellow face on top](images/engage-b-lit.png)

### Rotor pivots

Each rotor turns on two printed pivot blocks, one at each end, held in pockets split between the two plates under the
face. A small stepped cone on each block sits in a hole in the rotor's end, with room to turn and a little play along the
axis.

![Rotor a's +x end cut through its axis: the orange pivot block in its pocket between the cradle plate and the top plate, its stepped cone in the rotor's end bore with a 0.23 mm gap round it at the bore's rim and a 0.20 mm gap between its tip and the bore's floor](images/pivot-section.png)

### Button and digits

![The click indexer cut through the axis: the button, the rotor with the spring below it, the housing and the hub on the shaft's stub](images/indexer.png)

The ten digits, each posed from one build and seen from the front at an angle. Every part keeps its color; only the rotor
angles differ:

![Digits 0 to 9 in two rows of five seen at an angle: lit segments show a yellow face, the others a black body](images/digits.png)

Ten presses, digit 0 up to 9 and back to 0, with the face on the left and the whole display cut through the axis on the
right. The button drops 10 mm and the display changes during the downstroke; the release finishes the step. In the cut the
cams turn with the shaft and each slider rises or drops as its cam's groove moves its pin. The
colors never change:

![Ten presses of the button: the digit changes from 0 up to 9 and back to 0 while the head drops 10 mm and returns, with the cams turning and the sliders moving in the cut through the axis on the right](images/motion.gif)

## Parts

Each cam has its segment's letter (A, b, C, d, E, F or G) engraved in its back face, the face without the groove. Read it
before the cam goes on the shaft. Cams and walls also carry round holes so that look-alike parts can be told apart: the
front cams d, e, c have 1, 2, 3 holes, the rear cams g, b, f, a have 1, 2, 3, 4, the front wall has 1 and the rear wall
2. Sliders and rotors have no mark. The parts table lists three kinds of slider and two kinds of rotor, and the copies of
each kind are identical. Rotor A serves segments a, g and d, and rotor B serves b, c, e and f.

The seven cams from behind, a to d on the top row and e to g below, each with its letter in its back face:

![The seven cams in two rows seen from behind, with the letters A, b, C, d, E, F and G engraved in their back faces](images/cams.png)

![The display taken apart. In the middle the camshaft with its seven cams between the open walls; the front wall, the housing, the button, the rotor, the spring and the hub slid out toward the front along the shaft, and the front bearing dropped below the shaft; the rear wall and its bearing to the back. Above the shaft the guide plate with its two columns, the cradle plate, the seven rotors spread out around the face with their yellow faces up, each with two small orange pivot blocks slid out past its ends along its axis, and the top plate with its four bolts highest. The seven black sliders stand clear on both sides: e and f, one above the other, on the left, and a, g and d on the right, each with its black groove pin drawn out of the hole in its stem, with b and c near the rear wall. Nuts and the remaining bolts beside the parts they hold](images/exploded.png)

The pivot of rotor a taken apart: the rotor in the middle, an orange pivot block 4.5 mm out of each end along its axis, so
each cone is free of its end bore and each block stands level with its own pocket. The cradle plate is pulled down and the
top plate up, so the lower and upper halves of the pockets face the blocks. The plates are cut to a block round the
rotor; the sliders and the other rotors are left out:

![The pivot of rotor a: the black rotor with a yellow tip in the middle, its end bore facing the orange pivot block on the right; an orange pivot block on each side with its cone toward the rotor, the top plate above with the upper halves of the pockets facing down, the cradle plate below with the lower halves facing up](images/exploded-pivot.png)

The camshaft alone, with the frame left out, its parts pulled off the front end along the shaft. From the rear: the shaft, cam a, f, b, g, c, e and d, the hub, the spring and the rotor:

![The camshaft taken apart along its axis: the shaft, the seven cams in order a, f, b, g, c, e, d, the hub, the spring and the rotor, no frame](images/exploded-camshaft.png)

| Image | Part | Count | Look-alike holes | Notes |
| --- | --- | ---: | ---: | --- |
| <img src="images/parts/front-wall.png" alt="Front wall" width="240"> | Front wall | 1 | 1 | Holds the front bearing and the button housing. |
| <img src="images/parts/rear-wall.png" alt="Rear wall" width="240"> | Rear wall | 1 | 2 | Holds the rear bearing. |
| <img src="images/parts/guide-plate.png" alt="Guide plate" width="240"> | Guide plate | 1 | - | Seven slots that guide the sliders, and posts that locate the cradle plate. |
| <img src="images/parts/cradle-plate.png" alt="Cradle plate" width="240"> | Cradle plate | 1 | - | Lower halves of the 14 pivot pockets. |
| <img src="images/parts/top-plate.png" alt="Top plate" width="240"> | Top plate | 1 | - | The display face, with seven pointed windows. |
| <img src="images/parts/shaft.png" alt="Shaft" width="240"> | Shaft | 1 | - | Camshaft with two flats, printed as two halves. |
| <img src="images/parts/hub.png" alt="Keyed hub" width="240"> | Keyed hub | 1 | - | Pressed on the end of the shaft; drives the button rotor. |
| <img src="images/parts/rotor.png" alt="Rotor" width="240"> | Rotor | 1 | - | Slides on the hub, with teeth for the button and the crown. |
| <img src="images/parts/housing.png" alt="Housing" width="240"> | Housing | 1 | - | Bolted to the front wall; holds the crown and guides the button. |
| <img src="images/parts/button.png" alt="Button" width="240"> | Button | 1 | - | 22 mm head with teeth underneath. |
| <img src="images/parts/spring.png" alt="Spring" width="240"> | Spring | 1 | - | Bought: KSSC K series 1087, stainless, 7.0 mm across and 14.0 mm long (MonotaRO order code 01353223). Its pressed length is 0.4 mm past the supplier's load limit, and its fatigue life is not published. |
| <img src="images/parts/cam-d.png" alt="Cam d" width="240"> | Cam d | 1 | 1 | Front cam, the letter d engraved on its back face. |
| <img src="images/parts/cam-e.png" alt="Cam e" width="240"> | Cam e | 1 | 2 | Front cam, the letter E engraved on its back face. |
| <img src="images/parts/cam-c.png" alt="Cam c" width="240"> | Cam c | 1 | 3 | Front cam, the letter C engraved on its back face. |
| <img src="images/parts/cam-g.png" alt="Cam g" width="240"> | Cam g | 1 | 1 | Rear cam, the letter G engraved on its back face. |
| <img src="images/parts/cam-b.png" alt="Cam b" width="240"> | Cam b | 1 | 2 | Rear cam, the letter b engraved on its back face. |
| <img src="images/parts/cam-f.png" alt="Cam f" width="240"> | Cam f | 1 | 3 | Rear cam, the letter F engraved on its back face. |
| <img src="images/parts/cam-a.png" alt="Cam a" width="240"> | Cam a | 1 | 4 | Rear cam, the letter A engraved on its back face. |
| <img src="images/parts/slider-a-g-d.png" alt="Sliders a, g, d" width="240"> | Sliders a, g, d | 3 | - | Identical; each takes a groove pin. |
| <img src="images/parts/groove-pin.png" alt="Groove pin of sliders a, g, d" width="240"> | Groove pins a, g, d | 3 | - | Each is printed as two identical halves. |
| <img src="images/parts/slider-b-c.png" alt="Sliders b, c" width="240"> | Sliders b, c | 2 | - | Identical. |
| <img src="images/parts/slider-e-f.png" alt="Sliders e, f" width="240"> | Sliders e, f | 2 | - | Identical. |
| <img src="images/parts/rotor-a.png" alt="Rotor A" width="240"> | Rotor A | 3 | - | For segments a, g, d. A yellow body and a black body. |
| <img src="images/parts/rotor-a-yellow.png" alt="Rotor A yellow face and tips" width="240"> | Rotor A yellow face and tips | 3 | - | Yellow filament. |
| <img src="images/parts/rotor-a-black.png" alt="Rotor A black body" width="240"> | Rotor A black body | 3 | - | Black filament. |
| <img src="images/parts/rotor-b.png" alt="Rotor B" width="240"> | Rotor B | 4 | - | For segments b, c, e, f. A yellow body and a black body. |
| <img src="images/parts/rotor-b-yellow.png" alt="Rotor B yellow face and tips" width="240"> | Rotor B yellow face and tips | 4 | - | Yellow filament. |
| <img src="images/parts/rotor-b-black.png" alt="Rotor B black body" width="240"> | Rotor B black body | 4 | - | Black filament. |
| <img src="images/parts/pivot-block.png" alt="Pivot block" width="240"> | Pivot block | 14 | - | Two per rotor, all identical. |
| <img src="images/parts/bearing.png" alt="608ZZ bearing" width="240"> | 608ZZ bearing | 2 | - | Bought. |
| <img src="images/parts/bolt-m2x16.png" alt="M2 x 16 bolt" width="240"> | M2 x 16 bolt | 6 | - | Bought. The top plate's four bolts, heads sunk flush, and the housing's two. |
| <img src="images/parts/bolt-m2x10.png" alt="M2 x 10 bolt" width="240"> | M2 x 10 bolt | 4 | - | Bought. |
| <img src="images/parts/nut.png" alt="M2 nut" width="240"> | M2 nut | 10 | - | Bought. |

## Printing

| Part | On the bed |
| --- | --- |
| Walls | Outer face down |
| Guide plate, cradle plate | Bottom face down |
| Top plate | Display face down |
| Cams | Back face (the lettered one) down, groove up |
| Shaft | Two halves split along its axis, each on its cut face |
| Sliders | Broad flat side down, drive cone pointing straight up |
| Groove pins of a, g, d | Two identical halves each, on their flat faces (six halves) |
| Hub, button rotor | Flat, teeth up |
| Button | Head down, teeth up |
| Housing | Bezel face down, teeth up |
| Display rotors | Yellow face down |
| Pivot blocks | Outer face down, cone up |

The teeth, rotor bores, slider cones and pivot blocks need no supports. Print the button rotor, button and housing at 0.1 mm layers or finer.

Each display rotor is two bodies, yellow and black, printed in one job on a printer that changes between two filaments of
one polymer (for example PETG), so that they bond. A pause for a filament change does not work, because both colors share
the first 16 layers. A plate of seven rotors needs about 32 filament changes (about 8 without the tips); check the time
in your slicer. Check the first layer of the first print, because a very thin black rim there may be dropped.

Each slider has one correct bed face: the broad flat side that the tongue and drive cone grow from. Stood upright, or laid
on the opposite face, the print fails. Check in the slicer preview that the cone points up.

The pivot blocks are small, so test the first one in its pocket before printing the rest.

These images show each slider on the bed the way it prints, the bed drawn as the grey plate.

![Sliders a, g and d on the bed: the -X face down, the thin tongue flat on the plate and its cone pointing up](images/print-slider-a-g-d.png)

![Sliders b and c on the bed: the -Y face down, the tongue flat on the plate and its cone pointing up](images/print-slider-b-c.png)

![Sliders e and f on the bed: the -Y face down, the tongue flat on the plate and its cone pointing up](images/print-slider-e-f.png)

## Bill of materials

- 2 x 608ZZ ball bearing
- 6 x M2 x 16 bolt
- 4 x M2 x 10 bolt
- 10 x M2 nut
- 1 x KSSC K series 1087 compression spring, MonotaRO order code 01353223
- Yellow and black filament for the rotors

## Assembly

Positions below are in millimetres in the model's frame: the origin is under the middle of the digit, 4.5 mm below the walls' lower edges, x runs to
the right seen from the button side, y runs away from the button toward segment a, and z runs up. The exploded view above shows every
part in its place. A rotor's axis `u` runs along x for the horizontal segments (a, g, d) and along y for the vertical ones
(b, c, e, f); `+u` is to the right for a, g and d and toward the back (away from the button) for the others. Nothing on the printed
parts is marked with these numbers: the plates carry their own holes, and the steps say which hole is which.

1. Lay the two printed halves of the shaft together along their cut faces. No glue and no cross bolt hold them: the
   cams and the two bearings clamp them. Press the cams onto the shaft from the front end, groove
   faces toward the front, in order a, f, b, g, c, e, d. Push them all toward the rear until cam a stops on the end of the shaft's
   flats. Nothing else holds them along the shaft: the stack can slide forward until a groove floor touches its
   slider's pin tip, which costs nothing while the display stands level.
2. Slide the front bearing onto the front journal and the front wall over it. Slide the rear bearing on and press the
   rear wall onto it.
3. Press the hub onto the stub until it stops on the end of the stub's flat. Drop the spring over the stub, into the hub's
   cup, then the rotor, its skirt's slots over the hub's keys and its teeth up.
4. Bolt the housing to the front wall's outer face with two M2 x 16 bolts, the heads in the base's pockets and a nut
   dropped into each hex pocket on the wall's inner face before its bolt. The rotor's outer teeth must sit in the crown's
   notches. Slide the button in, its three lugs in the housing's slots and its teeth down.
5. Bolt the guide plate to the ledge ribs from below with four M2 x 10 bolts, the nuts dropped into its top pockets. The two
   front bolts go in just in front of cam d. The two rear bolts, at y 48, go in between cams f and a, with no cam
   under their heads: use a 1.5 mm hex key and let its long arm point out sideways (the sides of the frame are open).
   This follows from the dimensions and has not been tried on a
   print. Press the button until all seven entry channels face up (digit 8).
6. Press the cradle plate onto the guide plate's column pegs through its two registration holes at (18, -67.5), near the front
   edge on the right, and (-20.3, 58.5), near the back edge on the left (the other two holes are for the top plate's pegs).
7. On the bench, join each rotor to its slider: yellow face up, 3.0 mm along +u from its place (+u as defined above), notch over the tongue, then
   slide it -u so the cone enters the pocket. Any shift from 2.85 to 3.15 mm works: the cone's tip clears the notch's end wall from 2.85 mm,
   and the notch's far wall clears the tongue up to 3.15 mm. Rotor A (one notch) goes to a, g and d; rotor B (two notches) to b, c, e and f.
   Turn each rotor so that the cone pocket runs from its notch toward `+u`. On rotor B, b and e then use the notch on
   the `-u` half, and c and f the notch on the `+u` half.
8. Push a pivot block onto each end of every rotor, its cone into the end bore until the tip rests in the bore (the block's face then stands 1.2 mm or more off the rotor's end). Keep the unit level, lower it through its cradle
   passage and guide slot, the groove pin first, into its cam's entry channel (on a, g and d, first lay the two halves of the groove pin
   in the slider's hole, flat faces together, and keep the slider level until the pin is in the channel, because nothing grips the halves before that), and let the blocks drop into the cradle's open
   half-pockets. Press each block down with a finger until it seats. A block can slip off its cone if the unit tilts before it
   is seated.
9. Lower the top plate over the cradle's pegs at (-18, -67.5), near the front edge on the left, and (21.75, 58.5), near the back edge on the
   right. The a, g and d blades stand upright. Each b to f
   arm sags by up to about 1.5 mm at its blade: reach in from the open side and lift the arm's outer end until its blade
   enters its tube, then let the plate down. The four top-plate nuts sit in hex pockets that open downward under the top
   flange ribs: drop a nut into each pocket from the open side and hold it there while the four M2 x 16 bolts go in from the top.
10. Press through 0 to 9 and check each digit. Each press must turn the display one digit forward.

The [construction instructions](instructions.md) give the dimensions, fits, calculations and limits.
See the [Go API and build commands](../../docs/models/sevensegment.md) to change or export the model. You choose the digit
the model is built showing.
