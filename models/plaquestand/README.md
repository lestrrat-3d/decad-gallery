# Plaque stand

**Build status:** Built and tested.

![A flat plaque leaning back in two blue brackets joined by a rail](images/hero.png)

A desk or shelf stand for a flat, heavy rectangular plaque, built from separate printed parts to save plastic: two
identical brackets joined by a printed rail, with two M2 bolts and nuts. The plaque rests on a rounded slot floor in
both brackets, leans back against each slot's back wall, and a low lip on each bracket's front stops it sliding
forward. At the default width the brackets sit 10% in from each end of the plaque; the span rule under
[Parameters](#parameters) limits how far apart they go on a wide plaque. The rail drops into a channel in the rear of
each bracket's base, and one M2 × 6 bolt per bracket, driven down through the rail into a nut under the bracket, fixes
it, so the brackets cannot spread apart, slide along the plaque's edge or twist. The assembly tips over only after you
tilt it 15° or more, forward, backward or sideways.

The default plaque size is 250 × 305 × 12.8 mm. Set your plaque's width, height and thickness; the brackets' depth and
back rest and the rail's length follow from them. At the defaults the printed parts use 61.9 cm³ of plastic, against
210.5 cm³ for a single 150 mm wide prism with the same profile. The plaque shown in the images is there to check the fit
and is not printed.

**Clearance adjustment:** Mixed. The slot's clearance around the plaque is a parameter, 0.55 mm on each side by default
(a Loose fit). The rail takes a Regular 0.40 mm gap in its channels. The plaque and the M2 bolts and nuts keep their
nominal size.

## How it works

The plaque's weight holds it against the back wall of each slot. The rail keeps the two brackets the right distance apart
and square to each other. Nothing clamps the plaque, so it lifts straight out.

## Views

The brackets, rail and hardware without the plaque show the channel in each bracket's rear base, the rail lying in
both, and the bolt heads sunk in the rail.

![The two brackets, the rail and its two bolts, without the plaque, from the front right](images/frame.png)

A cut through a bracket's middle and its bolt shows the joint. The M2 × 6 bolt passes through the rail and the channel
floor into a nut in a hex pocket open to the bracket's bottom face. The rail stands 0.4 mm proud of the base top here;
tightening the bolt pulls it down onto the channel floor, flush with the base top, with the bolt's tip flush with the
bottom face.

![The cut through bracket 1 and its bolt, from the side: the rail in the channel, the bolt through it, and the nut under the bracket](images/joint.png)

From the side, the plaque leans 15° back from vertical, resting on the slot's round floor against the back wall.

![The plaque in its brackets, from the side](images/side.png)

From behind, the rail ties the two brackets' rear bases together.

![The plaque in its brackets, from behind](images/back.png)

## Exploded

![The stand pulled apart: the two brackets, the rail above their channels, the two M2 nuts below and outside the brackets, the two M2 × 6 bolts above the rail, and the plaque lifted out of the slots](images/exploded.png)

From the bottom: the two M2 nuts, below and outside the brackets they belong to; the two brackets; the rail above their
channels; the two M2 × 6 bolts above the rail; and the plaque lifted out of the slots.

## Parts

| Image | Name |
| --- | --- |
| ![The bracket](images/parts/bracket.png) | Bracket (printed, 2) |
| ![The rail](images/parts/rail.png) | Rail (printed, 1) |
| ![The M2 bolt](images/parts/bolt.png) | M2 × 6 socket head cap screw ([`models/fastener`](../fastener/)), 2 |
| ![The M2 nut](images/parts/nut.png) | M2 hex nut ([`models/fastener`](../fastener/)), 2 |
| ![The plaque](images/parts/plaque.png) | Plaque (not printed), shown at the default size |

## Sizes

The stand takes the plaque's width, height and thickness. The picture shows the smallest allowed plaque (150 × 120 × 2 mm),
the default and the largest (400 × 350 × 15 mm), each in its own stand.

![The smallest, the default and the largest plaque, each in its brackets with the rail](images/sizes.png)

## Parameters

| Parameter | Default | Limit | Meaning |
| --- | ---: | --- | --- |
| `PlaqueWidth` | 250 mm | 150 to 400 mm | The plaque's width. |
| `PlaqueHeight` | 305 mm | 120 to 350 mm | The plaque's height, measured along the slot. |
| `PlaqueThickness` | 12.8 mm | 2 to 15 mm | The plaque's thickness. |
| `Recline` | 15° | 10° to 25° | How far the plaque leans back from vertical. |
| `LipHeight` | 10 mm | 6 to 20 mm | The lip's top above the slot floor, measured along the slot. |
| `SlotClearance` | 0.55 mm | 0.55 to 1.5 mm | The gap on each side of the plaque in the slot. |

The stand's size follows from these:

- Span (outer face to outer face of the brackets, and the rail's length) is 0.8 times the plaque width, held between 120
  and 246 mm.
- Each bracket is 20 mm wide.
- Back rest height is 0.2 times the plaque height, held between 30 and 60 mm.
- Depth is the smallest whole number of millimeters that keeps the backward tip angle at 15° or more and leaves the
  channel's lands: 2 mm of flat in front of the channel and 8 mm behind it. It is 112 mm by default and reaches 160 mm at
  the largest plaque.

A value outside its limit is rejected with an error that names it.

**Plaque weight limit: 3 kg.** The limit is calculated for PLA, not load-tested. A heavy steel plaque at the largest size
can weigh about 16 kg, which is too much for the back rests.

## Stability

The stand is sized so that it tips only after a tilt of 15° or more. At the default size the calculated tipping angles
are 19.9° forward, 15.0° backward and 31.4° sideways, counting the plaque's weight only. The rail never touches the desk.

## Printing

![The two brackets lying on a side face and the rail lying flat, as they print](images/print.png)

Print the bracket twice, each on a side face, and the rail once, flat on its bottom face with the head pockets up. Every
load then runs along the layers, and no part needs support or a pause. The brackets are 20 mm tall on the bed and cover
at most 160 × 75 mm; the rail is at most 246 mm long, so every part fits a 256 mm bed.

To assemble:

1. Lay the rail in both brackets' channels, its ends flush with the brackets' outer faces.
2. Hold an M2 nut in the hex pocket under each bracket.
3. Drive an M2 × 6 bolt down through each rail head pocket and tighten it, which pulls the rail down onto the channel
   floor.
4. Set the plaque in the slots.

The [construction instructions](instructions.md) give the dimensions, fits and calculations.
See the [Go API and build commands](../../docs/models/plaquestand.md) to change or export the model.
