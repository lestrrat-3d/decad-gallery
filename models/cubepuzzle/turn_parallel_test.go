package cubepuzzle_test

// CI: isolated-tests

import (
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

func TestTurnParallelMatchesSerial(t *testing.T) {
	mover := pointSurface(t, r3.Vec{X: 1})
	box := mover.Bounds()
	moving := checkedPart{name: "mover", mesh: mover, lo: box.Min, hi: box.Max}
	var fixed []assemblyPart
	for i, angle := range []float64{0.01, 0.7, 1.4} {
		m := pointSurface(t, r3.Vec{X: math.Cos(angle), Y: math.Sin(angle)})
		box := m.Bounds()
		fixed = append(fixed, assemblyPart{checkedPart: checkedPart{name: string(rune('a' + i)), mesh: m, lo: box.Min, hi: box.Max}})
	}
	const clearance = 0.05
	axis := r3.Vec{Z: 1}
	one := checkTurnIntervals(moving, fixed, axis, clearance, 1)
	two := checkTurnIntervals(moving, fixed, axis, clearance, 2)
	many := checkTurnIntervals(moving, fixed, axis, clearance, 4)
	first := -1
	for i := range turnIntervals {
		angle := (float64(i) + 0.5) * math.Pi / (2 * turnIntervals)
		turn, err := r3.Rotation(axis, units.Radians(angle))
		if err != nil {
			t.Fatal(err)
		}
		posed, err := mover.Transformed(t.Context(), turn)
		if err != nil {
			t.Fatal(err)
		}
		box := posed.Bounds()
		moved := checkedPart{mesh: posed, lo: box.Min, hi: box.Max}
		if one[i].err != nil || two[i].err != nil || many[i].err != nil {
			t.Fatalf("rotation error at interval %d", i)
		}
		for j, f := range fixed {
			checked := boxesNear(moved, f.checkedPart)
			clear := false
			if checked {
				clear, err = posed.ProveFartherThan(t.Context(), f.mesh, units.Millimeters(clearance))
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
			if (tc.value == "3" || tc.value == "4") && runtime.GOMAXPROCS(0) < tc.want {
				t.Skip("GOMAXPROCS is below the requested worker count")
			}
			t.Setenv("CUBEPUZZLE_TEST_WORKERS", tc.value)
			if got := cubeTestWorkers(); got != min(tc.want, runtime.GOMAXPROCS(0)) {
				t.Fatalf("workers = %d", got)
			}
		})
	}
}

func TestReduceTurnResultsUsesSerialOrder(t *testing.T) {
	fixed := []assemblyPart{{checkedPart: checkedPart{name: "a"}}, {checkedPart: checkedPart{name: "b"}}, {checkedPart: checkedPart{name: "c"}}}
	results := []turnIntervalResult{
		{pairs: []turnPairResult{{checked: true, clear: true}, {checked: true}, {checked: true}}},
		{pairs: []turnPairResult{{checked: true}, {checked: true, clear: true}, {checked: true, clear: true}}},
	}
	got := reduceTurnResults("m", fixed, results)
	want := []string{"m and b, interval 0", "m and c, interval 0", "m and a, interval 1"}
	if got.err != nil || got.checks != 6 || got.nFail != 3 || len(got.failures) != len(want) {
		t.Fatalf("wrong reduction: checks=%d failures=%d", got.checks, got.nFail)
	}
	for i := range want {
		if got.failures[i] != want[i] {
			t.Fatalf("failure %d = %q, want %q", i, got.failures[i], want[i])
		}
	}
}

func TestTurnIntervalIsolation(t *testing.T) {
	mover := pointSurface(t, r3.Vec{X: 1})
	angle := math.Pi / (4 * turnIntervals)
	fixed := pointSurface(t, r3.Vec{X: math.Cos(angle), Y: math.Sin(angle)})
	box := fixed.Bounds()
	stays := []assemblyPart{{checkedPart: checkedPart{name: "fixed", mesh: fixed, lo: box.Min, hi: box.Max}}}
	ready := make(chan struct{})
	used := make(chan struct{})
	var once sync.Once
	var timedOut atomic.Bool
	wait := func(ch <-chan struct{}) {
		timer := time.NewTimer(5 * time.Second)
		defer timer.Stop()
		select {
		case <-ch:
		case <-timer.C:
			timedOut.Store(true)
		}
	}
	before := func(i int) {
		if i == 0 {
			wait(ready)
		}
		if i == 1 {
			once.Do(func() { close(ready) })
			wait(used)
		}
	}
	after := func(i int) {
		if i == 0 {
			close(used)
		}
	}
	results := checkTurnIntervalsWithHooks(checkedPart{name: "mover", mesh: mover}, stays, r3.Vec{Z: 1}, .001, 2, before, after)
	if timedOut.Load() {
		t.Fatal("workers did not reach the rotation hooks before the timeout")
	}
	if results[0].err != nil || !results[0].pairs[0].checked || results[0].pairs[0].clear {
		t.Fatal("first interval lost its own rotated mesh")
	}
	if results[1].err != nil || !results[1].pairs[0].checked || !results[1].pairs[0].clear {
		t.Fatal("second interval lost its own rotated mesh")
	}
}
