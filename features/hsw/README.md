# Honeycomb Storage Wall knobs

**Build status:** Not built yet.

The wall and the knob design come from RostaP's
[Honeycomb Storage Wall](https://www.printables.com/model/152592-honeycomb-storage-wall), licensed
[CC BY-NC 4.0](https://creativecommons.org/licenses/by-nc/4.0/). The sizes here were measured from its published
insert and wall files. Use these knobs for noncommercial purposes only.

![A plate with hexagonal snap-in knobs](images/hero.png)

Give this a rectangle or any outline, and it places hexagonal snap-in knobs at the wall's exact spacing wherever they
fit. You get a flat plate with the knobs on it, or the knobs alone to join to the back of your own part.

## Make your own

Run these from the repository root. Sizes are in millimeters, and the height of a rectangle runs up the wall.

```sh
# A 100 x 90 plate with every knob that fits
go run ./features/hsw/cmd/hsw-knobs -rect 100x90 -o plate.stl

# Any outline, using four knobs
go run ./features/hsw/cmd/hsw-knobs -outline shape.txt -count 4 -o plate.3mf

# Knobs only, to join to your own part in the slicer
go run ./features/hsw/cmd/hsw-knobs -rect 100x90 -knobs-only -o knobs.3mf
```

An outline file holds one corner per line as two numbers, going round the shape. A blank line starts a hole.

| Option | Meaning |
| --- | --- |
| `-count` | Number of knobs, spread as far apart as they can be. Without it, every knob that fits is used. |
| `-margin` | Least distance from a knob to the edge. A plate always keeps 0.5 mm or more. |
| `-pointed` | Use this when your wall hangs with a corner of each cell at the top instead of a flat face. |
| `-thickness` | Plate thickness, 3 mm by default and 2 mm at least. |
| `-knobs-only` | Write the knobs without a plate. The file is a `.3mf`. |

## Printing

Print the plate flat, knobs up. It needs no supports. Each knob stands 7.5 mm out, is 19.7 mm across the flats and has
six snap strips that catch in the wall's groove.

## Views

![The knobs seen from the front](images/top.png)

![The knobs seen from the side](images/side.png)

One knob, with the snap strips and their catches:

![One knob](images/knob.png)

The plate seated in a patch of wall:

![The plate seated in the wall](images/seated.png)

## Exploded view

![The wall pulled off the knobs](images/exploded.png)

| Body | Image | Name |
| --- | --- | --- |
| The part with the knobs | ![Plate with knobs](images/index.png) | Knob plate, orange in the images |

The grey wall patch is shown for fit and is not part of the print.

For the Go API and the geometry checks, see the [developer notes](../../docs/features/hsw.md).
