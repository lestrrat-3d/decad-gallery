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

From the repository root, export each printed part as a separate 3MF file.

```sh
go run ./tools/disclock-coupons -out .tmp/disc-one
go run ./tools/disclock-coupons -discs 3 -out .tmp/disc-three
```

Use a 0.4 mm nozzle, 0.20 mm layers and four perimeters. The files lie flat
in their print orientation. The sidebar lies on its wide face. Remove any
first-layer lip from the running faces and bores before measuring.

Bring two Ø4 alignment dowels and two small spring clamps. Use a Ø5 steel
pilot about 20 mm long and a Ø3 steel drive pin about 17 mm long for the
one-disc coupon. Use about 35 and 32 mm respectively for the three-disc
coupon. Set the drive pin's bottom just above the base. Tape or clip the
protruding end of the drive pin to the dial so it moves with the dial and
does not fall out when the fixture is turned over.

## Assemble and measure

1. Put the pilot in the base. Slide the guide onto the two Ø4 alignment
   dowels at the back. Put the disc on the pilot, with the gate 55°
   clockwise from the sidebar channel. For the three-disc version,
   alternate guides and separators. From the base up, put the one-, two-
   and three-hole discs at 30°, 55° and 80° clockwise from the channel.
2. Install the top stop and clamp the stack at opposite sides. Drop the
   sidebar through the stop and pull it to the outer end of travel. Put
   the thrust washer and the single-hole dial on the pilot. Start with
   the dial notch 95° clockwise from the sidebar channel. Insert the
   drive pin through the dial and all disc slots.
3. Turn the dial 95° counter-clockwise until its notch lines up with the
   channel. Try the sidebar before and after alignment. At alignment it
   should move 4.0 mm from stop to stop. Record actual travel and peak
   push and pull force, if you have a force gauge. Repeat with the channel
   up, down and sideways.
4. Pull the sidebar outward, then return the dial clockwise to its start.
   The drive pin should push each disc back. Lift the pin and try to
   reinsert it without turning a disc. With one disc, try the two-hole
   dial and confirm that the sidebar cannot seat at the dial notch.
   Use 50 single-disc cycles before printing the three-disc stack.
   Run the three-disc stack for 100 cycles, including interrupted turns.

Record the radial and axial play, lock and release readings, and the
number of missed settings or resets. Start with the default 0.60 mm
radial, 0.50 mm axial and 0.60 mm guide gaps per side.

| Dimension | Values to compare | Export flag |
| --- | --- | --- |
| Disc running gap per side | 0.40, 0.50, 0.60, 0.70 mm | `-radial` |
| Disc face gap per side | 0.40, 0.50, 0.60 mm | `-axial` |
| Sidebar guide gap per side | 0.45, 0.60, 0.75 mm | `-sidebar` |
| Gate entry lead | 0.40 or 0.60 mm | `-lead` |

For a fit-only comparison, `-part "Guide 1"` exports a single ring.
Use a new output directory for each set so the files stay identifiable.

## Parts

![Base, guides, 30, 55 and 80 degree discs, separators, top stop, thrust washer, sidebar, two timing dials and steel pins separated for assembly](images/exploded.png)

| Part | Image |
| --- | --- |
| Base | ![Base](images/parts/base.png) |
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
