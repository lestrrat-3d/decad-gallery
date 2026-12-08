# Disc lock

**Build status:** Not built yet.

![Disc-detainer padlock, 78 mm wide, with its shackle and the key in its keyway](images/hero.png)

A printed three-disc detainer padlock. The right key turns three code discs until their gates line up, then turns
the carrier: the housing pushes a sidebar into the gates, and a cam on the carrier frees the shackle. Turning
the key back closes the lock and resets every disc. The lock has no springs. The key comes out only at home.

![Back of the lock, showing the two housing halves and the bolt heads](images/back.png)

![The lock open, with the shackle lifted 12 mm](images/open.png)

![The lock with its front half and bolts hidden, showing the carrier, discs, sidebar, cam and shackle legs](images/inside.png)

## How it works

The key sets disc 1 to 30°, disc 2 to 55° and disc 3 to 80° in its first 95°. Then its front band picks up the
carrier. With every gate in line, the housing's groove pushes the sidebar into the gates and the carrier turns
47° more. Its cam lobes leave the shackle legs' grooves, and the shackle lifts 12 mm.

A disc set wrong keeps its solid rim under the sidebar. The bar then stays in the housing's groove and holds the
carrier about 3° after the key picks it up, so the cam never frees the shackle.

| Right key, carrier turning | Wrong second disc, carrier held |
| --- | --- |
| ![Section through disc 2 with the sidebar in the gates](images/section-open.png) | ![Section through disc 2 with the sidebar on a solid rim](images/section-held.png) |

## Parts

![Exploded lock, in assembly order: bolts, front housing half, sidebar, key, carrier, disc 1, separator 1, disc 2, separator 2, disc 3, rear cap, shackle, back housing half and nuts](images/exploded.png)

The holes column gives the number of 1.5 mm mark holes in a part, which tells the discs apart.

| Part | Quantity | Holes | View |
| --- | ---: | ---: | --- |
| Front housing half | 1 | | ![Front housing half](images/parts/front-housing-half.png) |
| Back housing half | 1 | | ![Back housing half](images/parts/back-housing-half.png) |
| Carrier | 1 | | ![Carrier](images/parts/carrier.png) |
| Disc 1 | 1 | 1 | ![Disc 1](images/parts/disc-1.png) |
| Disc 2 | 1 | 2 | ![Disc 2](images/parts/disc-2.png) |
| Disc 3 | 1 | 3 | ![Disc 3](images/parts/disc-3.png) |
| Separator | 2 | | ![Separator](images/parts/separator.png) |
| Rear cap with cam | 1 | | ![Rear cap](images/parts/rear-cap.png) |
| Sidebar | 1 | | ![Sidebar](images/parts/sidebar.png) |
| Key | 1 | | ![Key](images/parts/key.png) |
| Shackle, 9 mm with a flat underside | 1 | | ![Shackle](images/parts/shackle.png) |
| Purchased M5 x 50 hex bolt | 4 | | ![Bolt](images/parts/bolt.png) |
| Purchased M5 hex nut | 4 | | ![Nut](images/parts/nut.png) |

## Print

From the repository root, write one STL file per printed part, each turned to its print orientation:

```sh
go -C tools/render run . -model disclock -shot print -out ../../.tmp/disclock-print
```

Every part prints flat on the bed with no support and no print aid:

- The housing halves print on their outer faces, so every cavity is an open trough. Their bed edges are 45°
  chamfers. Over each bolt head and nut pocket, a 0.4 mm slot and then a 0.4 mm square step the roof up to the bolt
  hole, so the printer bridges each layer in short strips.
- The discs, separators, carrier and rear cap print on their key-side faces.
- The key prints on its flat side, and the sidebar on one side.
- The shackle prints on the 6.4 mm flat along its underside, a chord where its round leans 45°.

![Every printed part laid on the bed in its print orientation](images/print-bed.png)

![The shackle on its flat, seen along its legs](images/shackle-print.png)

## Assemble

1. Stack the carrier, disc 1, separator 1, disc 2, separator 2 and disc 3, each separator's tabs in the carrier's
   slots. Turn each disc so its bore lines up with the carrier's key notch.
2. Close the carrier with the rear cap, its tabs in the same slots.
3. Lay the sidebar in the carrier's slot and the cartridge in the back housing half, the sidebar facing the groove
   side. Drop the four nuts into their hex pockets.
4. Lay the shackle's legs in their half holes, with the cam lobes in the legs' grooves.
5. Close the front half and tighten the four bolts. The heads end flush with the face.

See [instructions](instructions.md) for the dimensions and [steps](steps.md) for the construction.
