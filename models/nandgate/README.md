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

One module is 51.8 mm wide, and each further gate in a row adds 72.8 mm of length. It stands 23 mm high. The whole
assembly in the picture is 263 mm long and 104 mm wide. The longest printed part is 117 mm.

**Clearance adjustment:** Adjustable. The fits are named constants in `base.go`, such as `gap` (0.35 mm per side).

## Views

![The three gates and four buttons seen from behind](images/back.png)

![The three gates and four buttons seen from above: A, B, C and D enter on the left and the output leaves on the right](images/top.png)

## How a gate works

![One gate with both inputs out: the violet output slider stands forward](images/module-out.png)

- The two blue **input sliders** push the ends of the green **bar**. The bar's middle moves half as far as each input,
  so one input alone moves it only halfway.
- The bar carries the yellow **carrier** with it. Over the first half of its travel the carrier touches nothing. Over
  the second half it turns the red **lever**.
- The long arm of the lever multiplies that travel by 2.9. Its pin stands in a slot in the violet **output slider** and
  pulls the slider back.
- Let an input out, and a rubber band, the return band, turns the lever back and pushes the output forward against its
  stop. Nothing pushes the bar and the carrier through the first half of their travel. They stay loose there until an
  input moves them again, and the output is already forward by then.

![The same gate with both inputs in: the lever has turned, and the output slider stands back](images/module-in.png)

Small grey pins hold the sliders down from below, so they cannot lift out of their lanes. Use the gates lying flat on a
table.

![The underside of one gate, with the pins that hold the sliders down in their grooves](images/module-below.png)

## Moving the output

The output can leave in line with input A or with input B. The same parts serve both: turn the lever half round on its
post, turn the output slider over into the other lane, and move the band to the band pin on the other side. Two gates side by
side, one of each kind, then feed both inputs of a third gate.

![One gate from above with its output in line with input A](images/output-a.png)

![The same gate from above with its output in line with input B](images/output-b.png)

## Joining modules

Lower the next module onto the end of the one before it. Two T-shaped tongues drop into sockets, and two sprung clips
snap in under the plate. Then press the turquoise **link** into the output slider and the next input. The link pulls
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

![One gate with one button and one link, pulled apart from bottom to top: five foot pins, the button's base and the gate's base, the button's slider, two input sliders, the output slider, three band pins, the carrier, the finger, the crank, the lever, the bar, the button, the link and two keys](images/exploded.png)

## Parts

The counts are for one gate, for one button, and for the assembly of three gates, four buttons and six links.

| Image | Part | Gate | Button | Assembly |
| --- | --- | --- | --- | --- |
| <img src="images/parts/base.png" alt="Gate base" width="240"> | Gate base | 1 | | 3 |
| <img src="images/parts/input.png" alt="Input slider" width="240"> | Input slider | 2 | | 6 |
| <img src="images/parts/bar.png" alt="Bar" width="240"> | Bar, which adds the two inputs | 1 | | 3 |
| <img src="images/parts/carrier.png" alt="Carrier" width="240"> | Carrier, which turns the lever | 1 | | 3 |
| <img src="images/parts/lever.png" alt="Lever" width="240"> | Lever | 1 | | 3 |
| <img src="images/parts/carriage.png" alt="Output slider" width="240"> | Output slider, alike on both faces | 1 | | 3 |
| <img src="images/parts/key.png" alt="Key" width="240"> | Key, which holds the lever or the bar on its post | 2 | | 6 |
| <img src="images/parts/foot-pin.png" alt="Foot pin" width="240"> | Foot pin, which holds a slider down | 4 | 1 | 16 |
| <img src="images/parts/band-pin.png" alt="Band pin" width="240"> | Band pin, which holds one end of a rubber band | 2 | 1 | 10 |
| <img src="images/parts/link.png" alt="Link" width="240"> | Link, one for each joint | | | 6 |
| <img src="images/parts/latch-base.png" alt="Button base" width="240"> | Button base | | 1 | 4 |
| <img src="images/parts/latch-slider.png" alt="Button slider" width="240"> | Button slider, which moves the gate's input | | 1 | 4 |
| <img src="images/parts/crank.png" alt="Crank" width="240"> | Crank | | 1 | 4 |
| <img src="images/parts/finger.png" alt="Finger" width="240"> | Finger, which holds the button in | | 1 | 4 |
| <img src="images/parts/button.png" alt="Button from below" width="240"> | Button, seen from below | | 1 | 4 |

There are no bolts, nuts or metal pins. The model does not include the rubber bands.

## Rubber bands

Use thin rubber bands, 1.1 mm wide and 1.1 mm thick. The length to buy is that of the band laid flat and
not stretched. The size number is the one such bands are often sold under.

| No. | Band | Size to buy | For each | In the assembly of the picture |
| --- | --- | --- | --- | --- |
| 1 | Return band of a gate that drives another gate | 17.5 × 1.1 mm (No. 7) | 2, one above the other | 4 |
| 1 | Return band of the last gate, or of a gate on its own | 35 × 1.1 mm (No. 10) | 1 | 1 |
| 2 | Button band | 17.5 × 1.1 mm (No. 7) | 1 | 4 |

A band is seated right when it lies flat under the pins' heads, touches nothing between them, and pushes the
output, or the button, all the way out again after you press and let go.

These sizes come from a calculation with typical rubber, and nobody has tried them. The forces below are calculated too.
They assume parts that rub with a friction of 0.3, and rougher ones with 0.5.

| No. | Band | From | To | Distance at rest | Force it needs at rest |
| --- | --- | --- | --- | --- | --- |
| 1 | Return band of a gate that drives another gate | the pin under the lever's free end | the band pin on the base, on the same side | 38 mm | about 4.9 N, or 8 N if the parts are rough |
| 1 | Return band of the last gate | the same | the same | 38 mm | about 0.8 N, or 1 N if the parts are rough |
| 2 | Button band | the post under the button | the band pin on the button's base | 20 mm | about 1 N |

### Band 1: the return band

Hook it on last, when the gate is complete. A dashed line shows its place:

![A complete gate without its return band: a dashed line runs from the pin under the lever's free end to the band pin at the front corner](images/band-1-before.png)

![The same gate with the return band round both pins](images/band-1-on.png)

The picture shows one band. On a gate that drives another gate, put the second one on top of the first.

On a gate with its output in line with input B, the band runs on the other side:

![A gate with its output in line with input B, seen from that side, with the return band round both pins](images/band-1-other-lane.png)

### Band 2: the button band

Hook it on while you hold the button above its base. Use a band no thicker than 1.3 mm, because it runs close beside
the finger's post.

![The button held above its base: a dashed line runs from the post under the button to the band pin on the base](images/band-2-before.png)

This picture cuts the button away just above its post:

![The button band round the post and the band pin, beside the finger's post](images/band-2-on.png)

### Strength

A gate that drives another gate needs a strong return band, because that band pushes the next gate's input. If the next
gate does not switch fully, fit stronger return bands to the gate that drives it.

These forces to push an input in are calculated too, not measured:

| Gate | At its input | At its button | At its button if the parts are rough |
| --- | --- | --- | --- |
| A gate that drives another gate | about 16 N | about 28 N | about 73 N |
| The last gate | about 3.1 N | about 7 N | about 12 N |

28 N is a firm push with the thumb. If it is too firm for you, a longer return band is an option: its pull grows less
over the stroke. This base has no pin for one.

**Join at most two gates in a row**, as in the picture, where each of the first two gates drives the third. A gate needs
about five times the force of the gate it drives, so a third gate in a row would be too stiff to push. The lever's
ratio of 2.9 sets this limit. It will be reviewed once a printed gate shows the real friction.

## Printing and assembly

Print every part without supports. The gate base is 86 × 52 mm and the button base 117 × 26 mm.

| Part | On the bed |
| --- | --- |
| Gate base, button base | the plate's underside |
| Input slider, button slider, output slider, carrier, bar, crank, finger | the underside |
| Lever | the top face, pins up |
| Button | the top face, slots up |
| Link | one long side |
| Foot pin | one flat side |
| Key | flat |
| Band pin | the head's flat top, blade up |

Use PETG for the parts that bend: the bases, the links, the foot pins and the keys. PLA does for the rest.

The band pins are pressed into slots in the bases, 0.05 mm smaller than the slot on every side. How well they hold there
is calculated: the band pulls each pin sideways and so clamps it in its slot. Nobody has tried the fit in a print yet. If
a pin is loose in yours, raise `bladeGrow` in `post.go` to 0.05 and print the pins again. The bases stay as they are.

To assemble a gate:

1. Press a band pin into the slot at each front corner of the base until its shoulder touches.
2. Pick the lane for the output. Lay the output slider in it with its open slot towards the plate's edge, then lay in the
   input sliders and the carrier.
3. Press a foot pin up through the slot under each slider until it clicks.
4. Set the bar on the carrier's post and the lever on the base's post, with the pin of its long arm in the output
   slider's slot.
5. Slide a key through each post until it clicks.
6. Hook the return band on the pin under the lever's free end and on the band pin on that side, as shown in
   [Band 1](#band-1-the-return-band).

To assemble a button:

1. Press a band pin into the slot in the base.
2. Lay the slider in its lane and press in its foot pin.
3. Set the crank and the finger on their posts, with the slider's pin in the crank's window.
4. Hook the band on the band pin and then on the post under the button, as shown in
   [Band 2](#band-2-the-button-band). Set the two pins in the button's slots, and press
   the button down until the four clips snap over its edges.

Join the modules from left to right: put down the buttons, lower the gate onto their ends, lower the next gate onto that
one, and press in the links.
