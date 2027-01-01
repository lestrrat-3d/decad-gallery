# Hand-crank fan

**Build status:** Not built yet. No physical copy of this model has been made and tested, so its dimensions and fits are unproven.

A handheld fan. You hold the grip in your left hand and turn the crank on the right with your right hand. The fan
faces you and blows air toward you.

![Hand-crank fan seen from the operator's side](images/hero.png)

![One crank turn: the crank side on the left and the gears, with the crank arm removed, on the right](images/motion.gif)

The finished fan from three more angles: the crank side, from behind and above, and from below.

| | | |
| --- | --- | --- |
| <img src="images/view-crank.png" alt="Hand-crank fan seen from the crank side, with the crank arm and handle on the gearbox and the grip below" width="320"> | <img src="images/view-rear.png" alt="Hand-crank fan seen from behind and above: the open back of the gearbox with the bevel gears, the two shaft collars on its left face with small flush bolt heads at the corners, and the grip below" width="320"> | <img src="images/view-below.png" alt="Hand-crank fan seen from below: the grip, the gearbox's underside with its bolt heads, the crank handle and the three-blade rotor" width="320"> |

![The fan pulled apart along its joints: grip and its bolts, gearbox, spur and bevel gears, shafts, arm, handle and pin, and the fan shaft, hub, blades, set screw, bolts and nuts](images/exploded.png)

The crank shaft sits 40 mm below the fan's axis, so the crank handle swings clear of the blades. A pair of
equal spur gears inside the gearbox carries its turn up to the drive shaft, and a straight-tooth bevel gear pair turns that through 90°
and doubles its speed: one forward crank turn (clockwise, seen from the right) turns the three-blade turbine fan rotor
twice, clockwise as the operator sees it. The spur pair reverses the turn, so the blades are mirrored to push air
toward the operator. Each blade is shaped like a small wind turbine blade: a thick round root, a widest section near
the hub, and a taper to a thin tip, with the angle falling from the root to the tip. Its concave face leads the
motion and faces the operator.

The rotor is the [turbine fan](../turbinefan/), at its 128 mm size, on the 8 mm fan shaft. The hub grips a flat on the shaft, and one M2 x 6
set screw in the hub's round face holds it there. Each blade is a separate part with a round stud that slides into a
socket in the hub. One M2 x 16 bolt and nut hold it, so a damaged blade comes off and is replaced. Everything else is meant to be 3D-printed, except the M2 bolts
and nuts and seven 608-2RS ball bearings, one wherever a shaft crosses a wall.

The grip hangs under the gearbox. It is an oval of about 35 to 38 mm, raked like a pistol grip, with a flared base
and a palm swell, and two M2 x 10 bolts hold it. The grip starts below the lowered floor, and the crank sits at the
height of the gearbox's lower half, 40 mm below the fan. The crank handle is a small 50 mm barrel, 16 mm thick, for the
thumb, index and middle fingers. It spins on a headed pin, so it neither slides off nor wobbles. The arm sits on the
shaft's splines in a press-fit bore, and one more M2 x 10 bolt and nut hold the pin. Outside corners are rounded. The
rotor has no guard.

The gears are the [bevel gear pair](../bevelgear/) and two [spur gears](../spurgear/). Each shaft is 8 mm
across with three grooves, and each gear and the crank arm have a bore with three teeth that sit in them, so six
faces carry the torque and the round shaft still slides through every bore. The fan shaft is grooved only where the pinion sits, and the hub sits on a flat further along it. The gearbox is one flat-walled tray with a post across its left end and a back wall, 51 mm
wide, 89 mm tall and 81 mm deep, not counting the bearing blocks. The spur gears sit in it left of the bevel gear, and
both shafts slide in through the post and carry a collar outside it. A bearing sits in a seat in the post, in the crank-side wall,
in the crank block and in the fan wall and block, so there is no boss or sleeve. The tray prints as four pieces cut at its walls: the base, which is the floor and the back wall, the post, the
crank-side wall with its block, and the fan-side wall with its block, which holds the fan shaft. Each piece prints with
its shaft axes vertical, so no bore lies on its side: the post on its inner face, and the two walls on the face that meets
the base with their blocks pointing up. The seats that open onto the bed have a 45° cone for a ceiling. Four M2 x 16 bolts go
through the post and the crank-side wall into nuts in the base's back wall, and four M2 x 10 bolts and nuts, in ears on
the outside, join the fan-side wall to the post and the crank-side wall. The hub's blade sockets are plain 6.8 mm
holes, small enough to print on their side.

## Bolts, nuts and fits

Every bolt head sinks into a pocket in the part it joins and ends flush with that part's face, so nothing stands
proud. Every nut in the gearbox, the grip and the crank pin sits in a cavity that the part closes on all sides except the bolt
hole, so the nut cannot fall out. The printer cannot make a closed cavity around a nut, so you drop each of those nuts in
during a print pause. The fan hub needs no pause: its nuts sit in slots open to a face, and you put them in after printing.

1. Slice the piece in the orientation below and add a pause at the layer where the cavity's roof starts.
2. When the printer pauses, drop the nut into the open cavity. It lies flat.
3. Resume the print. The printer bridges the roof over the nut.

| Piece | Prints with | Nuts to drop in |
| --- | --- | --- |
| Gearbox post | inner face down | two, for the ear bolts |
| Gearbox crank-side wall | the face that meets the base down | two, for the ear bolts |
| Gearbox base | back wall down | four, for the wall bolts |
| Grip | upright, base down | two, for the grip bolts |
| Crank pin | upright, head down | one, for the pin bolt |

The other printed parts print as follows. A part pressed on a shaft prints with its axis vertical.

| Part | Prints with |
| --- | --- |
| Gearbox fan-side wall | the face that meets the base down, block up |
| Crank arm, crank gear, drive gear | either face down |
| Bevel gears | back face down |
| Crank shaft, drive shaft | standing on the collar end |
| Fan hub | front face down, axis vertical |
| Fan shaft | standing on its front tip |
| Crank handle | standing on its inner end |
| Fan blade | standing on the stud end |

A fan takes 15 bolts (7 of M2 x 10, 7 of M2 x 16 and 1 of M2 x 6) and 15 nuts.

Every pair of printed parts has a gap of at least 0.2 mm where the parts are not meant to come apart (Tight), 0.35 mm
where they move or come apart for service (Regular), and 0.5 mm where they only sit near each other (Loose). The spur gears sit 40 mm apart, half the sum of their pitch diameters,
with a deeper tooth root and a small backlash, so each tooth tip clears the other gear's root by more than 0.5 mm. The bevel gears' teeth are
thinned by 0.2 mm each, so that pair has some play too.

## Parts

A fan has one of each part except
the gearbox bolts and nuts, the grip bolts and nuts, the bearings, and the blades with their bolts and nuts, which are
repeated as the names say. The bought parts are the bolts, the nuts and the bearings. Everything else is printed.

| Image | Name |
| --- | --- |
| <img src="images/parts/gearbox-base.png" alt="Gearbox base" width="240"> | Gearbox base |
| <img src="images/parts/gearbox-post.png" alt="Gearbox post" width="240"> | Gearbox post |
| <img src="images/parts/gearbox-crank-wall.png" alt="Gearbox crank-side wall" width="240"> | Gearbox crank-side wall |
| <img src="images/parts/gearbox-fan-wall.png" alt="Gearbox fan-side wall" width="240"> | Gearbox fan-side wall, which holds the fan shaft |
| <img src="images/parts/gearbox-bolt.png" alt="Gearbox ear bolt and nut, M2 x 10 (four)" width="240"> | Gearbox ear bolt and nut, M2 x 10 (four) |
| <img src="images/parts/gearbox-screw.png" alt="Gearbox wall bolt and nut, M2 x 16 (four)" width="240"> | Gearbox wall bolt and nut, M2 x 16 (four) |
| <img src="images/parts/grip.png" alt="Grip" width="240"> | Grip |
| <img src="images/parts/grip-screw.png" alt="Grip bolt and nut, M2 x 10 (two)" width="240"> | Grip bolt and nut, M2 x 10 (two) |
| <img src="images/parts/crank-gear.png" alt="Crank gear" width="240"> | Crank gear |
| <img src="images/parts/drive-gear.png" alt="Drive gear" width="240"> | Drive gear |
| <img src="images/parts/driving-gear.png" alt="Driving bevel gear" width="240"> | Driving bevel gear |
| <img src="images/parts/pinion.png" alt="Pinion bevel gear" width="240"> | Pinion bevel gear |
| <img src="images/parts/crank-shaft.png" alt="Crank shaft" width="240"> | Crank shaft |
| <img src="images/parts/drive-shaft.png" alt="Drive shaft" width="240"> | Drive shaft |
| <img src="images/parts/fan-shaft.png" alt="Fan shaft" width="240"> | Fan shaft |
| <img src="images/parts/bearing.png" alt="Ball bearing, 608-2RS (seven)" width="240"> | Ball bearing, 608-2RS (seven) |
| <img src="images/parts/crank-arm.png" alt="Crank arm" width="240"> | Crank arm |
| <img src="images/parts/crank-pin.png" alt="Crank pin" width="240"> | Crank pin |
| <img src="images/parts/crank-pin-screw.png" alt="Crank pin bolt and nut, M2 x 10" width="240"> | Crank pin bolt and nut, M2 x 10 |
| <img src="images/parts/crank-handle.png" alt="Crank handle" width="240"> | Crank handle |
| <img src="images/parts/fan-hub.png" alt="Fan hub" width="240"> | Fan hub |
| <img src="images/parts/fan-blade.png" alt="Fan blade (three)" width="240"> | Fan blade (three) |
| <img src="images/parts/fan-bolt.png" alt="Blade bolt and nut, M2 x 16 (three)" width="240"> | Blade bolt and nut, M2 x 16 (three) |
| <img src="images/parts/fan-set-screw.png" alt="Set screw and nut, M2 x 6" width="240"> | Set screw and nut, M2 x 6, which holds the hub on the fan shaft's flat |

You can vary:

- The crank angle, which also sets the fan angle at twice that value.
- The blade pitch, from 10° to 40°, which turns each whole blade; it is the blade angle at three quarters of the radius.

For how to build it from Go, see the [developer notes](../../docs/models/handcrankfan.md).
