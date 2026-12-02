package cubepuzzle_test

// CI: isolated-tests

import (
	"math"
	"runtime"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/r3"
)

func TestTurnParallelMatchesSerial(t *testing.T) {
	face := [][3]int{{0, 0, 0}}
	mover, err := meshgap.New([]r3.Vec{{X: 1}}, face, 0)
	if err != nil {
		t.Fatal(err)
	}
	lo, hi := mover.Bounds()
	moving := checkedPart{name: "mover", mesh: mover, lo: lo, hi: hi}
	var fixed []assemblyPart
	for i, angle := range []float64{0.01, 0.7, 1.4} {
		m, err := meshgap.New([]r3.Vec{{X: math.Cos(angle), Y: math.Sin(angle)}}, face, 0)
		if err != nil {
			t.Fatal(err)
		}
		lo, hi := m.Bounds()
		fixed = append(fixed, assemblyPart{checkedPart: checkedPart{name: string(rune('a' + i)), mesh: m, lo: lo, hi: hi}})
	}
	const clearance = 0.05
	axis := r3.Vec{Z: 1}
	one := checkTurnIntervals(moving, fixed, axis, clearance, 1)
	two := checkTurnIntervals(moving, fixed, axis, clearance, 2)
	many := checkTurnIntervals(moving, fixed, axis, clearance, 4)
	first := -1
	for i := range turnIntervals {
		angle := (float64(i) + 0.5) * math.Pi / (2 * turnIntervals)
		rotated, err := mover.Rotated(axis, angle)
		if err != nil {
			t.Fatal(err)
		}
		lo, hi := rotated.Bounds()
		moved := checkedPart{mesh: rotated, lo: lo, hi: hi}
		if one[i].err != nil || two[i].err != nil || many[i].err != nil {
			t.Fatalf("rotation error at interval %d", i)
		}
		for j, f := range fixed {
			checked := boxesNear(moved, f.checkedPart)
			clear := false
			if checked {
				clear, err = rotated.ExceedsClearance(f.mesh, clearance)
				if err != nil {
					t.Fatal(err)
				}
			}
			for _, result := range []turnPairResult{one[i].pairs[j], two[i].pairs[j], many[i].pairs[j]} {
				if result.err != nil || result.checked != checked || (checked && result.clear != clear) {
					t.Fatalf("interval %d pair %d differs from serial", i, j)
				}
			}
			if checked && !clear && first < 0 {
				first = i
			}
		}
	}
	if first < 0 {
		t.Fatal("synthetic inputs did not produce a failing interval")
	}
	invalidRotation := checkTurnIntervals(moving, fixed, r3.Vec{}, clearance, 4)
	if invalidRotation[0].err == nil {
		t.Fatal("invalid axis did not return a rotation error")
	}
	invalidFixed := []assemblyPart{{checkedPart: checkedPart{name: "empty"}}}
	invalidPairs := checkTurnIntervals(moving, invalidFixed, axis, clearance, 4)
	if !invalidPairs[0].pairs[0].checked || invalidPairs[0].pairs[0].err == nil {
		t.Fatal("empty fixed mesh did not return an error")
	}
}

func TestCubeTestWorkers(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  int
	}{{"", 2}, {"0", 2}, {"-1", 2}, {"5", 2}, {"garbage", 2}, {"1", 1}, {"2", 2}, {"3", 3}, {"4", 4}} {
		t.Run(tc.value, func(t *testing.T) {
			t.Setenv("CUBEPUZZLE_TEST_WORKERS", tc.value)
			if got := cubeTestWorkers(); got != min(tc.want, runtime.GOMAXPROCS(0)) {
				t.Fatalf("workers = %d", got)
			}
		})
	}
}
