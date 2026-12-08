# Torsion spring

**Build status:** Not built yet.

![Round-wire torsion spring with a close-wound coil and two long, straight legs](images/hero.png)

A stainless round-wire torsion spring with a close-wound coil and two straight tangent legs. The model shows
the unloaded shape of a formed wire spring.

| Side view | Axial view |
| --- | --- |
| ![Side view of the coil and flat-cut ends](images/side.png) | ![Axial view of the spring's bore and included leg angle](images/top.png) |

Start with `torsionspring.DefaultParams()`, set any of the exported fields below, then pass the result to
`torsionspring.Build`. The same `Params` fields can be set for creation or changed before rebuilding.

| Parameter | Default | Range |
| --- | ---: | --- |
| `WireDiameter` | 1 mm | 0.01 to 3 mm |
| `OuterDiameter` | 10 mm | 4 to 120 times the wire diameter, up to 100 mm |
| `BodyTurns` | 6 | 1 to 10 whole turns |
| `LowerLegLength` | 28 mm | Positive and finite |
| `UpperLegLength` | 28 mm | Positive and finite |
| `LegAngleDegrees` | 150° | Above -180° to 180°, measured in the plane perpendicular to the coil axis |
| `LeftHand` | `true` | `false` for right-hand winding or `true` for left-hand winding |

The leg angle adds up to half a turn to the whole-turn count. A negative angle puts the upper leg on the other
side of the lower leg and adds between half a turn and one turn. The total may not exceed 10.5 turns. The default coil has 6 1/12 turns and a
1.001 mm pitch. The pitch formula leaves a small gap between turns so Decad can build one solid. The diameter
limits cover tessellation at a 0.04 mm chord tolerance. The gallery renderer uses 0.02 mm for the default model.
Decad reports an error when it cannot certify the sweep for a combination of dimensions.

[Go build and checks](../../docs/models/torsionspring.md) · [Construction](instructions.md) · [Decad steps](steps.md)
