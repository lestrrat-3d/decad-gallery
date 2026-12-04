# Disc lock test coupons

**Build status:** Not built yet.

![Three-disc coupon with the blue timing dial and orange sidebar](images/hero.png)

The coupons measure the fits and timing of a disc-detainer mechanism at Ø36 mm.
The single-disc stack isolates the gate and bar. The three-disc stack adds
independent axial cells and a shared reset. Push the sidebar by hand while
measuring travel and drag. The steel drive pin and open fixture make the
setting and reset motions easy to inspect.

![Rear of the coupon showing the two alignment-dowel bores](images/back.png)

## Print

From the repository root, export each printed part as a separate STL file.

```sh
go -C tools/render run . -model disclockcoupon -shot print -out ../../.tmp/disc-one
go -C tools/render run . -model disclockcoupon -shot print-three -out ../../.tmp/disc-three
```

Use a 0.4 mm nozzle, 0.20 mm layers and four perimeters. The files lie flat
in their print orientation. The sidebar lies on its wide face. Remove any
first-layer lip from the running faces and bores before measuring.

Use two Ø4 × 20 mm alignment dowels, a Ø5 × 24 mm steel pilot and a Ø3 × 17 mm
steel drive pin for the one-disc coupon. For the three-disc coupon use
Ø4 × 35 mm, Ø5 × 40 mm and Ø3 × 32 mm respectively. Bring two small spring
clamps and a 4 mm length of silicone tube, Ø4 mm inside and Ø7 mm outside.
The pilot should seat snugly in the base. Set the drive pin's bottom
just above the runner cover and clip or tape its upper end to the dial.

## Assemble and measure

1. Seat the pilot in the base. Lay the sidebar runner in the base groove,
   stand its stem upright and add the runner cover. Slide the cover and
   guides over the two Ø4 dowels. Put the disc on the pilot, with the gate
   55° clockwise from the sidebar channel. For the three-disc version,
   alternate guides and separators. From the base up, put the one-, two-
   and three-hole discs at 30°, 55° and 80° clockwise from the channel.
   With the gates in these positions, each drive slot should extend
   counter-clockwise from the pin's starting position. Flip a disc that
   has its slot running the other way.
2. Slide the top stop over the bar. Use a straightedge across the ring
   rims at the back and side to line up the stack before clamping it
   on opposite sides. Pull the sidebar to its outer stop. Put
   the thrust washer and the single-hole dial on the pilot. Start with
   the dial notch 95° clockwise from the sidebar channel. Insert the
   drive pin through the dial, washer and disc slots. Turn the washer to
   align its drive hole with the dial. Push the silicone sleeve onto the
   pilot 0.2 mm above the dial. Check that its fitted diameter is at most
   8.5 mm and that the dial spins without lifting past the sleeve.
3. Turn the dial 95° counter-clockwise until its notch lines up with the
   channel. Try the sidebar before and after alignment. At alignment it
   should move about 4.0 mm from stop to stop with the bar centered in
   the slot. Record actual travel and peak
   push and pull force, if you have a force gauge. Repeat with the channel
   up, down and sideways.
4. Pull the sidebar outward, then return the dial clockwise to its start.
   The drive pin should push each disc back. Lift the pin and try to
   reinsert it without turning a disc. With one disc, try the two-hole
   dial and confirm that the sidebar stops short of 4.0 mm at the dial notch.
   It may still travel partway before it hits the disc.
   After the wrong-dial trial, pull the sidebar out, lift the drive pin
   and set the 55° disc's gate back to its 55° clockwise home angle by hand.
   Install the right dial only after the pin passes through at home.
   Use 50 single-disc cycles before printing the three-disc stack.
   Run the three-disc stack for 100 cycles, including interrupted turns.

Record the radial and axial play, lock and release readings, and the
number of missed settings or resets. Start with the default 0.60 mm
radial, 0.50 mm axial and 0.60 mm guide gaps per side.

| Dimension | Default | Alternate values and shot |
| --- | --- | --- |
| Disc running gap per side | 0.60 mm | `print-radial-0.40`, `print-radial-0.50`, `print-radial-0.70` |
| Disc face gap per side | 0.50 mm | `print-axial-0.40`, `print-axial-0.60` |
| Sidebar guide gap per side | 0.60 mm | `print-sidebar-0.45`, `print-sidebar-0.75` |
| Gate entry lead | 0.60 mm | `print-lead-0.40` |

Use one alternate `-shot` and a new output directory to compare a fit
on the single-disc coupon. Print `guide-1.stl` first for a running-fit check.

## Parts

![Base, steel pilot, sidebar with runner, runner cover, first guide, 30 degree disc, first separator, second guide, 55 degree disc, second separator, third guide, 80 degree disc, top stop, thrust washer, right dial, wrong dial and steel drive pin](images/exploded.png)

| Part | Image |
| --- | --- |
| Base | ![Base](images/parts/base.png) |
| Runner cover | ![Runner cover](images/parts/runner-cover.png) |
| Guide | ![Guide ring](images/parts/guide-1.png) |
| 30° disc, one hole | ![30 degree disc](images/parts/disc-30.png) |
| 55° disc, two holes | ![55 degree disc](images/parts/disc-55.png) |
| 80° disc, three holes | ![80 degree disc](images/parts/disc-80.png) |
| Separator | ![Separator](images/parts/separator-1.png) |
| Top stop | ![Top stop](images/parts/top-stop.png) |
| Thrust washer | ![Thrust washer](images/parts/thrust-washer.png) |
| Sidebar | ![Sidebar](images/parts/sidebar.png) |
| Right timing dial, one hole | ![Right timing dial](images/parts/right-dial.png) |
| Wrong timing dial, two holes | ![Wrong timing dial](images/parts/wrong-dial.png) |
| Steel pilot | ![Steel pilot](images/parts/steel-pilot.png) |
| Steel drive pin | ![Steel drive pin](images/parts/steel-drive-pin.png) |

See the [construction and checks](../../docs/models/disclockcoupon.md).
