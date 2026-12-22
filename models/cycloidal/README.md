# Cycloidal drive

**Build status:** Built and tested.

![The assembled two-disc cycloidal drive, with its housing, eccentric cam, output plate and pins](images/hero.png)

A printed cycloidal speed reducer. One or two lobed discs ride on an eccentric cam inside a housing whose curved inner
wall takes the place of ring pins. An output plate carries pins that pass through holes in the discs. The default drive
has one disc; the images show the two-disc option so both discs are visible.

The default drive has 16 pin positions on a 90 mm circle, 1.5 mm of eccentricity, an 8 mm thick disc and six output pins
on a 50 mm circle. You supply the 8 mm input shaft.

## How it works

The input shaft turns the eccentric cam, which moves the disc in a small circle. The disc's lobes roll against the
housing wall, so the disc also turns slowly the other way. The output pins sit in oversized holes in the disc, which
pass that slow turn to the output plate and leave the small circular motion behind. With the default 15 lobes, 15 turns
of the input give one turn of the output, in the opposite direction.

The drive has no bearings and no fasteners: the disc runs directly on the printed cam, and nothing in the model holds
the housing, cam and output plate together along the axis. Your mounting has to hold them.

## Assembled

The two-disc drive from the output end, input end and side.

| From the output end | From the input end | From the side |
| --- | --- | --- |
| <img src="images/assembled-output.png" alt="Two-disc cycloidal drive seen from the output end" width="320"> | <img src="images/assembled-input.png" alt="Two-disc cycloidal drive seen from the input end" width="320"> | <img src="images/assembled-side.png" alt="Two-disc cycloidal drive seen from the side" width="320"> |

## Exploded

![The two-disc cycloidal drive pulled apart along its axis: housing, rotor disc, output pins, cam, rotor disc and output plate](images/exploded.png)

## Parts

The images show the parts of the two-disc drive. The six output pins are identical.

| Image | Name |
| --- | --- |
| <img src="images/parts/disc-1.png" alt="Cycloidal Disk 1" width="240"> | Cycloidal Disk 1 |
| <img src="images/parts/disc-2.png" alt="Cycloidal Disk 2" width="240"> | Cycloidal Disk 2 |
| <img src="images/parts/housing.png" alt="Housing" width="240"> | Housing |
| <img src="images/parts/cam.png" alt="Eccentric Cam" width="240"> | Eccentric Cam |
| <img src="images/parts/output-plate.png" alt="Output Plate" width="240"> | Output Plate |
| <img src="images/parts/output-pin-1.png" alt="Output Pin 1" width="240"> | Output Pin 1 |
| <img src="images/parts/output-pin-2.png" alt="Output Pin 2" width="240"> | Output Pin 2 |
| <img src="images/parts/output-pin-3.png" alt="Output Pin 3" width="240"> | Output Pin 3 |
| <img src="images/parts/output-pin-4.png" alt="Output Pin 4" width="240"> | Output Pin 4 |
| <img src="images/parts/output-pin-5.png" alt="Output Pin 5" width="240"> | Output Pin 5 |
| <img src="images/parts/output-pin-6.png" alt="Output Pin 6" width="240"> | Output Pin 6 |

## Printing

Print each part in this orientation, axis vertical:

| Part | Orientation |
| --- | --- |
| Rotor discs | Flat, either face down. |
| Housing | Base down, the cavity open upward. |
| Eccentric cam | Standing on its lower end face. A two-disc cam's upper section overhangs the neck between the sections, so its underside outside the neck needs slicer support. |
| Output plate | Flat. |
| Output pins | Standing on end. |

The output pins are pressed into the plate, and the cam is pressed onto its input shaft. Each of those printed rings
keeps at least 1.6 mm of wall round its bore.

## Assembly

1. Press the output pins into the sockets in the output plate.
2. If the cam has a bore, press it onto the input shaft.
3. Put the disc on the cam and set both in the housing from its open side. With two discs, neither can slide past
   the middle of the cam, so each goes on from its own end. Slide the first onto one end of the cam and set them in
   the housing with the disc at the bottom. Then slide the second onto the other end, with the same face up as the
   first and turned 180° from it.
4. Fit the output plate so its pins pass through the holes in the discs.

## Options

You can vary:

- The number of pin positions and the pin circle diameter.
- The eccentricity, the pin diameters and the clearances. Moving custom parts have the Regular fit and pins in
  the plate have the press fit.
- One or two discs, their thickness and the gap between them (at least 1.4 mm for two discs, where the cam's neck
  takes its round and chamfer).
- The cam diameter and the input shaft it is pressed on, or a solid cam.
- The number and circle of the output pins.
- The housing wall, base and output plate thickness.
- The chamfer size; it defaults to the required 0.5 mm at 45° on long convex outer rims of the
  rotor discs, housing, cam and output plate, and on both ends of every output pin.
- The position and orientation of the drive in space.

Dimensions are in millimeters.

The [construction instructions](instructions.md) give the dimensions, fits and limits.
See the [Go API and build commands](../../docs/models/cycloidal.md) to change or export the model.
