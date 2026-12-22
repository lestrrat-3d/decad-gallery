# Torsion spring

**Build status:** Not built yet.

![Round-wire torsion spring with a close-wound coil and two long, straight legs](images/hero.png)

A stainless round-wire torsion spring with a close-wound coil and two straight legs. The model shows its shape with no
load on it. It is a formed wire part, not a printed one: use it as a stand-in in an assembly or to specify a spring to
buy or wind.

## How it works

Turning one leg about the coil's axis, with the other held, winds the coil tighter or looser, and the wire pushes back.

## Views

| Side view | Axial view |
| --- | --- |
| ![Side view of the coil and flat-cut ends](images/side.png) | ![Axial view of the spring's bore and included leg angle](images/top.png) |

## Parts and assembly

The spring is one piece of wire with nothing to print or assemble.

## Options

| Parameter | Default | Range |
| --- | ---: | --- |
| `WireDiameter` | 1 mm | 0.01 to 3 mm |
| `OuterDiameter` | 10 mm | 4 to 120 times the wire diameter, up to 100 mm |
| `BodyTurns` | 6 | 1 to 10 whole turns |
| `LowerLegLength` | 28 mm | Any length above zero |
| `UpperLegLength` | 28 mm | Any length above zero |
| `LegAngleDegrees` | 150° | Above -180° up to 180°, measured looking along the coil axis |
| `LeftHand` | `true` | `true` for left-hand winding, `false` for right-hand |

The leg angle adds up to half a turn to the whole-turn count. A negative angle puts the upper leg on the other side of
the lower leg and adds between half a turn and one turn. The total may not exceed 10.5 turns. The default coil has
6 1/12 turns and a 1.001 mm pitch, which leaves a very small gap between turns. Some combinations of sizes inside these
ranges cannot be built, and the build then reports an error.

The [construction instructions](instructions.md) give the dimensions and limits.
See the [Go API and build commands](../../docs/models/torsionspring.md) to change or export the model.
