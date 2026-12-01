package cubepuzzle_test

// CI: isolated-tests

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// T1: sampled turns. For each outer layer the nine pieces with their tiles turn about the layer axis; at 15 to 90
// degrees every turning part keeps its fit clearance to every stationary part, including the layer's own stack.
func TestCubePuzzleTurnSampled(t *testing.T) {
	for _, c := range []paramCase{caseDEF(), caseSPIDER()} {
		t.Run(c.name, func(t *testing.T) {
			a := buildAssembly(t, c.params)
			for _, l := range turnLayers {
				t.Run(l.name, func(t *testing.T) {
					start := time.Now()
					s := splitLayer(t, a, l)
					others := append(append([]assemblyPart{}, s.stationary...), s.ownStack...)
					var failures []string
					nFail, pairs := 0, 0
					for _, deg := range turnAngles {
						for _, tp := range s.turning {
							m := turned(t, tp, l.axis, radians(deg))
							for _, other := range others {
								if !boxesNear(m.checkedPart, other.checkedPart) {
									continue
								}
								required := turnRequired(l, tp, other)
								clear, err := m.mesh.ExceedsClearance(other.mesh, required)
								require.NoError(t, err, "%s and %s", tp.name, other.name)
								pairs++
								if clear {
									continue
								}
								nFail++
								if len(failures) < 10 {
									// The proven lower bound is for the message only; the verdict is the clearance query's.
									lower, _, err := m.mesh.Exceeds(other.mesh, required)
									require.NoError(t, err, "%s and %s", tp.name, other.name)
									failures = append(failures, fmt.Sprintf("%s turned %g and %s: need %.2f, proven %.6f",
										tp.name, deg, other.name, required, lower))
								}
							}
						}
					}
					require.Positive(t, pairs, "layer %s", l.name)
					require.Zero(t, nFail, "layer %s: %d of %d pairs fail; first %d: %s", l.name, nFail, pairs, len(failures),
						strings.Join(failures, "; "))
					t.Logf("T1 %s layer %s: %d pairs checked in %v", c.name, l.name, pairs, time.Since(start))
				})
			}
		})
	}
}

// T2: continuous turn, one test per parameter case and outer layer so that each stays under the five-minute cap on one
// core: every test builds the whole cube (about 100 s for the K core) and then sweeps one layer (about 60 s).
// requireContinuousTurn states the check.
func TestCubePuzzleTurnContinuousDEFX(t *testing.T) {
	requireContinuousTurn(t, caseDEF(), turnLayers[0])
}
func TestCubePuzzleTurnContinuousDEFY(t *testing.T) {
	requireContinuousTurn(t, caseDEF(), turnLayers[1])
}
func TestCubePuzzleTurnContinuousDEFZ(t *testing.T) {
	requireContinuousTurn(t, caseDEF(), turnLayers[2])
}
func TestCubePuzzleTurnContinuousMINX(t *testing.T) {
	requireContinuousTurn(t, caseMIN(), turnLayers[0])
}
func TestCubePuzzleTurnContinuousMINY(t *testing.T) {
	requireContinuousTurn(t, caseMIN(), turnLayers[1])
}
func TestCubePuzzleTurnContinuousMINZ(t *testing.T) {
	requireContinuousTurn(t, caseMIN(), turnLayers[2])
}
func TestCubePuzzleTurnContinuousSPIDERX(t *testing.T) {
	requireContinuousTurn(t, caseSPIDER(), turnLayers[0])
}
func TestCubePuzzleTurnContinuousSPIDERY(t *testing.T) {
	requireContinuousTurn(t, caseSPIDER(), turnLayers[1])
}
func TestCubePuzzleTurnContinuousSPIDERZ(t *testing.T) {
	requireContinuousTurn(t, caseSPIDER(), turnLayers[2])
}

// T3: the turning center against its own sleeve, bolt, nut and the core, at 0, 15, ..., 90 degrees, 0.20 or more
// (Tight). Both sides are surfaces of revolution about the axis within 2 mm of each other (instructions.md "Assembly
// and disassembly"), so the clearance is the same at every angle; the samples confirm it.
func TestCubePuzzleTurnOwnStack(t *testing.T) {
	for _, c := range []paramCase{caseDEF(), caseSPIDER()} {
		t.Run(c.name, func(t *testing.T) {
			a := buildAssemblyAt(t, c.params, ownStackChords)
			for _, l := range turnLayers {
				t.Run(l.name, func(t *testing.T) {
					start := time.Now()
					center := a.find(t, kindCenter, l.centerIndex)
					var partners []assemblyPart
					partners = append(partners, a.find(t, kindSleeve, l.centerIndex), a.find(t, kindCenterBolt, l.centerIndex),
						a.find(t, kindCenterNut, l.centerIndex))
					partners = append(partners, a.coreParts()...)
					for _, deg := range append([]float64{0}, turnAngles...) {
						m := turned(t, center, l.axis, radians(deg))
						for _, p := range partners {
							lower, ok, err := m.mesh.Exceeds(p.mesh, tightRequired)
							require.NoError(t, err)
							require.True(t, ok, "layer %s center turned %g and %s: need %.2f, proven %.6f", l.name, deg, p.name,
								tightRequired, lower)
						}
					}
					t.Logf("T3 %s layer %s in %v", c.name, l.name, time.Since(start))
				})
			}
		})
	}
}
