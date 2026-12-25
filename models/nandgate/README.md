# Mechanical NAND gate

**Build status:** Not built yet.

![Three NAND gate modules joined in a tree, with four press-again buttons on the left: two gates side by side feed the third through turquoise links](images/hero.png)

A NAND gate that computes with sliding parts. Push both inputs in and the output slides back; let either one out and
the output slides forward again. Each gate is a separate module on its own base. Modules snap together without tools,
so the output of one gate pushes and pulls an input of the next. Up to two gates work in a row.

The picture shows three gates and four buttons. The third gate computes `NOT ((NOT (A AND B)) AND (NOT (C AND D)))`,
which is the same as `(A AND B) OR (C AND D)`.

| A | B | Output |
| --- | --- | --- |
| out | out | forward (1) |
| in | out | forward (1) |
| out | in | forward (1) |
| in | in | back (0) |

One module is 51.8 mm wide, and each further gate in a row adds 156.55 mm of length. It stands 23 mm high. The whole
assembly in the picture is 475 mm long and 104 mm wide. The longest printed part is 170 mm.

**Clearance adjustment:** Adjustable. The fits are named constants in `base.go`, such as `gap` (0.35 mm per side).

## Views

![The three gates and four buttons seen from behind](images/back.png)

![The three gates and four buttons seen from above: A, B, C and D enter on the left and the output leaves on the right](images/top.png)

## How a gate works

![One gate with both inputs out: the violet output carriage stands forward](images/module-out.png)

- The two blue **input sliders** push the ends of the green **bar**. The bar's middle moves half as far as each input,
  so one input alone moves it only halfway.
- The bar carries the yellow **carrier** with it. Over the first half of its travel the carrier touches nothing. Over
  the second half it turns the red **lever**.
- The long arm of the lever multiplies that travel by 3.4 and pulls the orange **shuttle** back.
- A rubber band pulls the violet **output carriage** after the shuttle until the carriage meets its stop.
- Let an input out, and a second band, the return band, pulls the shuttle and the output forward and turns the lever
  back. Nothing pushes the bar and the carrier through the first half of their travel. They stay loose there until an
  input moves them again, and the output is already forward by then.

![The same gate with both inputs in: the lever has turned, and the shuttle and the output carriage stand back](images/module-in.png)

Small grey pins hold the sliders down from below, so they cannot lift out of their lanes. Use the gates lying flat on a
table.

![The underside of one gate, with the pins that hold the sliders down in their grooves](images/module-below.png)

## Moving the output

The output can leave in line with input A or with input B. The same parts serve both: turn the lever half round on its
post, turn the shuttle over, and move the carriage, the two band pegs and the bands to the other lane. Two gates side by
side, one of each kind, then feed both inputs of a third gate.

![One gate from above with its output in line with input A](images/output-a.png)

![The same gate from above with its output in line with input B](images/output-b.png)

## Joining modules

Lower the next module onto the end of the one before it. Two T-shaped tongues drop into sockets, and two sprung clips
snap in under the plate. Then press the turquoise **link** into the output carriage and the next input. The link pulls
as well as pushes, so the next input follows the output both ways.

To part two modules, take out the link first: pull it up firmly. The link holds both sliders, so the modules do not
come apart while it is in place. Then pull one module up, firmly, until its clips let go.

## The press-again button

The button is a module of its own that joins any input the way another gate does. Press it once and the input goes in
and stays in. Press it again and the input comes out. It is 26 mm wide, so each input of a gate can have one.

In these pictures the top of the button is cut away to show its two slots.

![The button out: the crank's pin is at the top of the curved slot and the input slider stands back](images/latch-out.png)

The first part of a press turns the red **crank**, which moves the blue slider and the gate's input forward. The rest of
the press moves only the button.

![The button pressed all the way: the slider has moved forward](images/latch-pressed.png)

Let go, and a pin on the green **finger** catches in the notch of the heart-shaped island. The crank's pin now stands in
the straight part of its slot, so the gate cannot push the input back. The next press frees the finger, and the button
comes all the way out.

![The button let go: the finger holds it, and the crank's pin locks the slider forward](images/latch-held.png)

## Exploded

![One gate with one button and one link, pulled apart from bottom to top: six foot pins, the button's base and the gate's base, two band pegs, the button's slider, two input sliders, the shuttle, the output carriage, the carrier, the finger, the crank, the lever, the bar, the button, the link and two keys](images/exploded.png)

## Parts

The counts are for one gate, for one button, and for the assembly of three gates, four buttons and six links.

| Image | Part | Gate | Button | Assembly |
| --- | --- | --- | --- | --- |
| <img src="images/parts/base.png" alt="Gate base" width="240"> | Gate base | 1 | | 3 |
| <img src="images/parts/input.png" alt="Input slider" width="240"> | Input slider | 2 | | 6 |
| <img src="images/parts/bar.png" alt="Bar" width="240"> | Bar, which adds the two inputs | 1 | | 3 |
| <img src="images/parts/carrier.png" alt="Carrier" width="240"> | Carrier, which turns the lever | 1 | | 3 |
| <img src="images/parts/lever.png" alt="Lever" width="240"> | Lever | 1 | | 3 |
| <img src="images/parts/shuttle.png" alt="Shuttle" width="240"> | Shuttle, alike on both faces | 1 | | 3 |
| <img src="images/parts/carriage.png" alt="Output carriage" width="240"> | Output carriage | 1 | | 3 |
| <img src="images/parts/peg.png" alt="Band peg" width="240"> | Band peg | 2 | | 6 |
| <img src="images/parts/key.png" alt="Key" width="240"> | Key, which holds the lever or the bar on its post | 2 | | 6 |
| <img src="images/parts/foot-pin.png" alt="Foot pin" width="240"> | Foot pin, which holds a slider down | 5 | 1 | 19 |
| <img src="images/parts/link.png" alt="Link" width="240"> | Link, one for each joint | | | 6 |
| <img src="images/parts/latch-base.png" alt="Button base" width="240"> | Button base | | 1 | 4 |
| <img src="images/parts/latch-slider.png" alt="Button slider" width="240"> | Button slider, which moves the gate's input | | 1 | 4 |
| <img src="images/parts/crank.png" alt="Crank" width="240"> | Crank | | 1 | 4 |
| <img src="images/parts/finger.png" alt="Finger" width="240"> | Finger, which holds the button in | | 1 | 4 |
| <img src="images/parts/button.png" alt="Button from below" width="240"> | Button, seen from below | | 1 | 4 |

There are no bolts, nuts or metal pins. The model does not include the rubber bands.

## Rubber bands

You need two bands for each gate and one for each button. The forces below are calculated and nobody has measured them.

| Band | From | To | Length at rest | Force at rest |
| --- | --- | --- | --- | --- |
| Return band of a gate that drives another gate | the shuttle's outer peg | the post at the base's far corner | 57 mm | about 5.4 N |
| Return band of the last gate | the same | the same | 57 mm | about 0.6 N |
| Output band of every gate | the shuttle's inner peg | the carriage's post | 14 mm | 0.5 N or a little less |
| Button band | the post under the button | the post on the button's base | 22 mm | about 1 N |

A gate that drives another gate needs a strong return band, because that band pushes the next gate's input. 5.4 N is
just enough by this calculation, so the next input stops short of its full travel if the band is weaker or the parts
rub more than assumed. A strong output band in the next gate has the same effect: at 1 N, the return band would need
7.1 N. If the next gate does not switch fully, first fit a weaker output band there, then a stronger return band here.

These forces to push an input in are calculated too, not measured:

| Gate | At its input | At its button | Range at its button |
| --- | --- | --- | --- |
| A gate that drives another gate | about 22 N | about 39 N | 25 to 51 N |
| The last gate | about 4.8 N | about 10 N | 8 to 11 N |

39 N is a firm push with the thumb. The range covers more or less friction than assumed.

**Join at most two gates in a row**, as in the picture, where each of the first two gates drives the third. A gate needs
four to five times the force of the gate it drives, so a third gate in a row would be too stiff to push. The lever's
ratio of 3.4 sets this limit. It will be reviewed once a printed gate shows the real friction.

## Printing and assembly

Print every part without supports. The gate base is the largest, at 170 × 51.8 mm.

| Part | On the bed |
| --- | --- |
| Gate base, button base | the plate's underside |
| Input slider, button slider, shuttle, output carriage, carrier, bar, crank, finger | the underside |
| Lever | the top face, pins up |
| Button | the top face, slots up |
| Link | one long side |
| Foot pin | one flat side |
| Key | flat |
| Band peg | the wide foot |

Use PETG for the parts that bend: the bases, the links, the foot pins and the keys. PLA does for the rest.

To assemble a gate:

1. Push the two band pegs into the shuttle from below. Pick the lane for the output, and turn the shuttle so that its
   open slot points away from the middle of the base.
2. Lay the input sliders, the carrier, the shuttle and the output carriage in their lanes.
3. Press a foot pin up through the slot under each slider until it clicks.
4. Set the bar on the carrier's post and the lever on the base's post, with its long arm over the shuttle.
5. Slide a key through each post until it clicks.
6. Fit the output band and the return band.

To assemble a button:

1. Lay the slider in its lane and press in its foot pin.
2. Set the crank and the finger on their posts, with the slider's pin in the crank's window.
3. Hook the band on the post under the button and on the base's post. Set the two pins in the button's slots, and press
   the button down until the four clips snap over its edges.

Join the modules from left to right: put down the buttons, lower the gate onto their ends, lower the next gate onto that
one, and press in the links.
