# Swiss lever escapement

**Build status:** Not built yet. No physical copy of this model has been made and tested, so its dimensions and fits are unproven.

![A Swiss lever escapement movement from the front: a 15-tooth club-tooth escape wheel, a lever with two red pallet stones, a balance wheel with its hairspring and a winding crank on the escape arbor, in an open two-plate frame](images/hero.png)

A desk-scale Swiss lever escapement, the escapement of most mechanical watches. It has no spring drive: the only
power comes from your hand, which turns a crank on the escape wheel's arbor clockwise. The lever lets the escape wheel,
and the crank with it, advance one tooth at a time, while a balance wheel on a printed hairspring swings back and forth
and times the lever. Let go of the crank and the movement stops. The model has a 15-tooth club-tooth escape wheel, a
lever with a fork, a dart and two pallet stones, a balance with a roller table, an impulse pin and a safety roller, two
banking posts and a two-plate frame on six 605ZZ bearings. It has 30 bodies, six of them purchased bearings.

The movement is 112 mm wide, 196 mm tall and 63.30 mm deep, from the back of the back plate to the top of the crank's
handle. Every part fits a 220 × 220 mm print bed; the plates are the largest. Nothing stands out of the back plate's
rear face, so the movement lies on a desk with the crank on top and needs no stand.

## How the escapement works

The lever swings about its own arbor between two banking posts, 14° apart. A pallet stone is pressed into each arm of the
lever, and the escape wheel's teeth are between them. Because the stones span 2.5 tooth pitches, when one stone holds a
tooth the other stone's gap is half a tooth off, so each swing of the lever passes exactly one tooth.

- **Lock.** A tooth's locking corner (its toe) rests on a stone's locking face. The face is tilted 12° (the draw), so
  the wheel's push pulls the lever against its banking post and the balance cannot be disturbed by a jolt. The lock is
  about 1.0 mm along the face.
- **Unlock.** The balance's impulse pin enters the lever's fork and pushes one horn. The lever turns 2.5° and the tooth's
  toe leaves the locking face.
- **Impulse.** The wheel's push now goes into the lever in two steps, which is what a club tooth is for. First the
  stone's corner rides the tooth's own short impulse face for 4.0° of lever swing, then the tooth's heel rides the stone's
  impulse face for 4.5° more. The lever's other horn hands this push on to the pin and so to the balance.
- **Drop.** The tooth lets go of the stone. The wheel turns about 2.7° (1.9 mm at the heel circle) and the next tooth
  lands on the other stone's locking face. The lever then runs 1.5° on to its banking post.

![A close view of the fork, the impulse pin, the safety roller with its crescent and the lever's dart, with the balance at rest](images/closeup.png)

The safety action keeps a jolt from tripping the lever while the pin is away from the fork. The lever carries a thin dart
and the safety roller carries a crescent, a round notch in its edge. Away from the fork the dart's tip stands against the
roller's rim, so the lever cannot leave its banking post by more than 2.0°. When the pin returns, the crescent turns
into line with the dart and lets it through.

The balance turns 180° each way by default. The wheel advances one tooth, 24°, in each balance period. With the 156 g·cm²
balance and the 1.83 N·mm/rad printed hairspring the period is about 0.58 s, so the wheel turns once in about 8.7 s.
Checks in the model's tests measure one tooth per period and two drops of at least 1.70 mm per period on the real
wheel and stone outlines, and the pin in the fork touches a horn only while the balance is within 27.3° of rest on either side.

## How it moves

![The escapement from the front through one whole turn of the crank, with the front plate left out: a blue arrow marked "turn" beside the crank shows the hand's clockwise turn, the crank turns step by step with the escape wheel, the hairspring winds and unwinds as the balance swings, and the escape wheel advances one tooth each swing out and back](images/motion.gif)

The animation shows one whole turn of the crank, 15 balance periods of 24 frames each, with the front plate left out
except for the hairspring's stud. The blue arrow marked "turn" shows your hand turning the crank clockwise in every
frame; the hand is the only source of power. The crank is pressed on the escape wheel's arbor, so it turns with the
wheel by the same angle, and the readout gives one angle for both. The wheel and the crank move only twice a period,
when the pin on the roller table carries the lever from one banking post to the other and lets a tooth pass, and they
advance one tooth, 24°, each period. After 15 periods every part is back where it started, so the loop has no jump.
The hairspring's hub turns with the balance while its eye stays on
the stud, so the spring winds and unwinds as the balance swings and pulls the balance back each time.

The animation draws the hairspring flexed concentrically: each section of the strip turns about the balance staff by
the balance angle times its share of the strip's length from the eye, and keeps its distance from the staff. A real
spring's coils also move in and out as it bends, by up to about 2.8 mm on the outer coil at the 180° swing; the
drawing leaves that out. The built model and its other pictures show the spring relaxed, as it is with the balance at
rest.

## Assembled

| From the front | From above and the right | From behind |
| --- | --- | --- |
| <img src="images/assembled-front.png" alt="The complete movement from the front" width="320"> | <img src="images/assembled-angle.png" alt="The complete movement from above and to the right, showing the stack of parts between the plates" width="320"> | <img src="images/assembled-back.png" alt="The complete movement from behind, through the back plate's windows" width="320"> |

Both plates are open frames with horizontal bars at the three arbors and windows between them, so the escape wheel, the
lever and the balance show from the front and from behind. Four pillars on the back plate hold the front plate, and two
banking posts of the back plate stop the lever.

## Exploded

<img src="images/exploded.png" alt="The movement pulled apart along its axis, in assembly order: the back plate with its pillars, banking posts and three back bearings, the escape arbor with the escape wheel, the pallet arbor with the lever and its two stones, the balance staff with the safety roller, the roller table, the balance wheel, the hairspring and the hairspring retainer, the three front bearings, the front plate with the hairspring stud, the four bolts and four nuts around the plates, the crank collar and the winding crank">

The picture pulls the parts apart along the movement's axis, so each arbor, the parts pressed on it and its bearings
stay in one line. The two stones lift out of the lever's front face, and the hairspring's eye leaves its stud on the
front plate.

## Parts

The movement has 30 bodies and 18 distinct kinds. The table shows one of each kind; the counts are in the text.

| Image | Name |
| --- | --- |
| <img src="images/parts/back-plate.png" alt="Back plate" width="240"> | Back plate, an open frame with four pillars, two banking posts, three bearing seats and the four nut cavities |
| <img src="images/parts/front-plate.png" alt="Front plate" width="240"> | Front plate, an open frame with three bearing seats, four head pockets and the hairspring stud |
| <img src="images/parts/bearing.png" alt="605ZZ bearing" width="240"> | Bearing (605ZZ), six in all: three in each plate |
| <img src="images/parts/escape-arbor.png" alt="Escape arbor" width="240"> | Escape arbor, 42.25 mm long with its shoulder at the front, where the escape wheel stops; its front end is flat for the crank |
| <img src="images/parts/pallet-arbor.png" alt="Pallet arbor and balance staff" width="240"> | Pallet arbor, 37 mm long with its shoulder at the rear. The balance staff is the same part, built twice: the pallet arbor carries the lever and the staff carries the balance stack |
| <img src="images/parts/escape-wheel.png" alt="Escape wheel" width="240"> | Escape wheel, 15 club teeth, 80.3 mm across at the heels, pressed on the escape arbor |
| <img src="images/parts/lever.png" alt="Lever" width="240"> | Lever, with the fork and its two horns, the dart, two keyed slots for the stones and a D bore for the pallet arbor |
| <img src="images/parts/entry-stone.png" alt="Entry stone" width="240"> | Entry stone, the left pallet. Its trapezoid section has a 94° corner at the locking face and an area of 31.2 mm²; it enters only the lever's left slot. Print it in red if you can |
| <img src="images/parts/exit-stone.png" alt="Exit stone" width="240"> | Exit stone, the right pallet. Its section has a 109° corner at the locking face and an area of 31.8 mm²; it enters only the right slot. A stone turned over or end for end does not enter its slot |
| <img src="images/parts/safety-roller.png" alt="Safety roller" width="240"> | Safety roller, a 12.9 mm cylinder with the crescent cut through its length, pressed on the balance staff |
| <img src="images/parts/roller-table.png" alt="Roller table" width="240"> | Roller table, a 22 mm disc with the impulse pin, pressed on the balance staff in front of the safety roller |
| <img src="images/parts/balance-wheel.png" alt="Balance wheel" width="240"> | Balance wheel, an 84 mm rim on four arms, with a hub boss that the hairspring's hub stands against |
| <img src="images/parts/hairspring.png" alt="Hairspring" width="240"> | Hairspring, a flat spiral of eight turns in PETG, with its hub on the balance staff's flat and its eye on the front plate's stud |
| <img src="images/parts/hairspring-retainer.png" alt="Hairspring retainer" width="240"> | Hairspring retainer, a 3 mm thick, 10 mm wide disc pressed on the staff in front of the hairspring's hub |
| <img src="images/parts/winding-crank.png" alt="Winding crank" width="240"> | Winding crank, a 3 mm arm with a 12 mm round handle 20 mm tall at a 30 mm throw, and a keyed counterbore for the crank collar in its rear face |
| <img src="images/parts/crank-collar.png" alt="Crank collar" width="240"> | Crank collar, a keyed ring pressed on the escape arbor's front end, inside the crank's counterbore |
| <img src="images/parts/bolt.png" alt="M2 × 10 bolt" width="240"> | M2 × 10 bolt, four in all, each sunk in a pocket of the front plate |
| <img src="images/parts/nut.png" alt="M2 nut" width="240"> | M2 nut, four in all, each in a cavity of a pillar of the back plate |

The three arbors look alike and carry no marks, because a 1.5 mm mark hole with 1 mm of material on each side needs a
face wider than a 5 mm arbor offers. They differ in length and in where the shoulder is. The escape arbor is 42.25 mm long
with its shoulder at the front; the pallet arbor and the balance staff are 37 mm long with the shoulder at the rear, and
they are the same part. The two stones differ in section and each enters only its own slot, so a wrong one does not go in.

## How it is driven

Your hand is the only power source. The model has no mainspring, so it does not run by itself: it runs while you turn
the crank clockwise and stops when you let go.

The power takes this path:

1. Your hand turns the winding crank clockwise by its handle. The crank is the movement's front part: an arm 3 mm
   thick, 1.3 mm in front of the front plate, with a round handle 12 mm across and 20 mm tall at 30 mm from the escape
   arbor. Hold the movement down with one hand and turn the handle with the thumb and a finger of the other.
2. The crank's D socket fits the flat on the escape arbor's front end, and its keyed counterbore fits over the crank
   collar, whose D bore fits the same flat. So the crank, the arbor and the escape wheel, pressed on the arbor's body
   flat, turn as one part.
3. The escape wheel pushes a pallet stone. While a stone locks a tooth, the wheel cannot turn and the crank does not
   move. When the balance's impulse pin unlocks the lever, the tooth pushes the stone and the lever swings across; the
   lever's fork pushes the impulse pin, and that push keeps the balance swinging.
4. The hairspring stores the balance's swing and returns it. Its hub sits on the balance staff's flat and its eye on the
   front plate's stud, so the spring winds as the balance turns one way and unwinds as it turns back. A lever escapement
   has no restoring force of its own: the lever only unlocks and gives impulse, so a balance without a hairspring turns
   once and does not come back.

The crank turns once in 8.7 s, about 41° a second, so the handle moves at about 22 mm/s. It moves in two steps each
0.58 s and stands still between them, held by a locked tooth. The fingers stay on the handle the whole time, so the
turn needs no regrip. Every other part stands at or below the front plate's face, 1.3 mm under the arm, and the
handle's circle, 39 mm in radius, stays inside the plate's outline, so nothing is in the hand's way in any pose.

The action is designed for clockwise turning only. Estimated torque at the crank is 4 to 19 N·mm, a force of about
0.13 to 0.65 N on the handle; the torque and the losses are estimates, not measurements. The hairspring's rate is
1.83 N·mm/rad, so with the 156 g·cm² balance one swing out and back takes about 0.58 s.

The hub's flat sets the beat, so at rest the impulse pin lies on the line from the balance staff to the pallet arbor.
The hub's D bore lets the staff turn up to 7.45° either way before the spring takes up, and anywhere in that range the
wheel is unlocked: a tooth pushes a stone in one of the two impulse steps. So the movement starts by itself as soon as
you turn the crank; you do not have to swing the balance first.

A spring drive would add a click, a pawl carrier, a mainspring, a retainer, an anchor pin and a gear pair, and is left
for a later change.

## Printing and assembly

Print each part without supports in this orientation:

| Part | Material | Orientation |
| --- | --- | --- |
| Hairspring | PETG | flat, axis vertical |
| Entry stone, exit stone | PLA or PETG, red suggested | lying on the back face, length along the bed |
| Lever | PLA | rear face down |
| Escape wheel, balance wheel | PLA | rear face down |
| Roller table | PLA | front face down, pin up |
| Safety roller, retainer, crank collar | PLA | axis vertical |
| Winding crank | PLA | rear face down, handle up |
| Arbors | PLA | each can print as two halves cut lengthwise through the middle of its flat, each half lying on its cut face |
| Back plate | PLA | rear face down, with a print pause for the nuts |
| Front plate | PLA | front face down |

Use PETG for the hairspring: its strain at 270° of balance swing is 0.37 %, about a tenth of PETG's yield strain. The model keeps each arbor whole; the clamped bearings and the pressed parts
hold the halves together, and glue is never needed.

**Pause the back plate at 31 mm above the bed.** The nuts sit in enclosed cavities in the four pillars. At the pause,
drop one M2 nut into each cavity and resume. The next layers close the cavities and hold the nuts.

Assemble in this order:

1. Press each stone into its slot in the lever, flush with the lever's rear face. The entry stone goes in the left slot
   and the exit stone in the right slot; each fits one way only.
2. Press the lever on the pallet arbor from the front end until it stops at the shoulder.
3. Slide the escape wheel on the escape arbor from the rear end until it stops at the shoulder.
4. Build the balance stack on the balance staff from the front end, in this order: the safety roller, the roller table with its
   impulse pin, the balance wheel and the hairspring, then press the retainer on until the hairspring's hub turns freely.
5. Press the three back bearings into the back plate, drop the nuts in during the print pause, and push the three arbors
   into the bearings from the front.
6. Place the front bearings on the arbors' front ends, hook the hairspring's eye on the stud and set the front plate on.
   Tighten the four M2 × 10 bolts from the front; each head ends flush with the plate's face.
7. Press the crank collar on the escape arbor's front end, flat to flat, then press the crank on, its keyed
   counterbore over the collar.

Lay the movement on its back plate's rear face with the crank on top, hold it down with one hand, and turn the crank's
handle clockwise with the other.

## Fits and edge finishing

- **Shafts in bearings.** Every arbor is 5.0 mm across at a bearing, the same as the 605ZZ's bore, so the fit has no
  clearance.
- **Press fits.** The escape wheel, lever, safety roller, roller table, balance wheel, retainer, crank collar and crank have
  a D-shaped bore with 0.05 mm of radial clearance on the arbor's flat. Every separate part pressed on a shaft keeps a
  wall of 1.6 mm or more round its bore. The stones have 0.05 mm all round in their slots. Each bearing sits in a pocket
  with 0.05 mm of radial clearance.
- **Tight fits, 0.25 mm.** Collars and the arbors' own steps stand 0.25 mm from a bearing face. The impulse pin has 0.25
  mm of shake against each corner round of the fork when the balance is at rest, and the dart has 0.27 mm in the crescent
  at the closest. The hairspring's hub has 0.25 mm on the staff.
- **Loose fits.** The escape wheel stands 0.55 mm in front of the lever plate, the pin tip stands 0.55 mm above the dart,
  and the lever's horns stay 1.9 mm from the safety roller. The wheel's heel circle clears the pallet arbor by 1.1 mm and
  the least gap from any tooth that is not working to a stone is 1.0 mm.
- **Edges.** The plates, the escape wheel's window loops, the lever's outline and the balance wheel's rim and windows
  have their large faces chamfered 0.5 mm. The teeth, the stones, the slots and every face under 400 mm² keep sharp edges.

You can vary:

- The balance amplitude, from 45° to 270°.
- The pose, as a fraction of one balance period.
- The position and orientation of the movement in space.

Everything else is fixed. For how to build the movement from Go, see the [developer notes](../../docs/models/swisslever.md).
