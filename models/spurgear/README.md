# Spur gear

**Build status:** Built and tested.

![The spur gear rendered at an angle](images/hero.png)

## More views

| From above | Low side angle |
| --- | --- |
| ![Top face, tooth outline, and centered bore](images/top.png) | ![Tooth flanks and gear thickness from a low angle](images/low.png) |

A printable straight-toothed involute gear: a flat cylinder whose teeth run parallel to its axis. Two gears with the
same module and pressure angle mesh on parallel shafts. The default
gear has 17 teeth at Module 1, a 20° pressure angle, and is 10 mm thick. The images show a 17-tooth gear
5 mm thick with a 3 mm bore and a 0.1 mm chamfer on its outer edges.

## Printing and assembly

The gear is a single part with nothing to assemble. Print it flat on either end face. The bore is off by default; set its
diameter to fit your shaft.

## Options

You can vary:

- Module, tooth count, pressure angle and thickness.
- A centered through-bore.
- A chamfer on the outer edge of both end faces.
- Backlash: how much each tooth is thinned at the pitch circle, 0.05 mm by default, so a meshing pair has 0.1 mm of play.
- The position and orientation of the gear in space.

Dimensions are in millimeters, and the pressure angle is in radians. The tooth roots are filleted where the size allows.

The [construction instructions](instructions.md) give the dimensions and limits.
See the [Go API and build commands](../../docs/models/spurgear.md) to change or export the model.
