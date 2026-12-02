package cubepuzzle_test

// CI: isolated-tests

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/lestrrat-3d/decad-gallery/internal/meshgap"
	"github.com/lestrrat-3d/r3"
)

func TestSweepParallelMatchesSerial(t *testing.T) {
	face := [][3]int{{0, 0, 0}}
	makePart := func(name string, p r3.Vec) assemblyPart {
		vertices := []r3.Vec{p}
		m, err := meshgap.New(vertices, face, 0)
		if err != nil {
			t.Fatal(err)
		}
		lo, hi := m.Bounds()
		return assemblyPart{checkedPart: checkedPart{name: name, mesh: m, vertices: vertices, triangles: face, lo: lo, hi: hi}}
	}
	s := sweep{name: "synthetic", movers: []assemblyPart{makePart("mover", r3.Vec{})}, stays: []assemblyPart{makePart("a", r3.Vec{X: .2}), makePart("b", r3.Vec{X: .4})}, dir: r3.Vec{X: 1}, start: .5, step: .1, rule: plainRule}
	n := 5
	step := s.start / float64(n)
	base := pathClearance + step/2
	serial := checkSweepPoses(s, n, step, base, 1)
	parallel := checkSweepPoses(s, n, step, base, 2)
	totalFailures := 0
	for j := 0; j <= n; j++ {
		offset := s.start * float64(j) / float64(n)
		d := s.dir.Scale(offset)
		var checks, built, fail int
		var messages []string
		for _, m := range s.movers {
			box := shiftedBox(m, d)
			var near []assemblyPart
			for _, f := range s.stays {
				if s.rule(m, f) != ruleSkip && boxesNear(box, f.checkedPart) {
					near = append(near, f)
				}
			}
			if len(near) == 0 {
				continue
			}
			sm := shiftPart(t, m, d)
			built++
			for _, f := range near {
				required := base
				if s.rule(m, f) == ruleClamped {
					if j == 0 {
						continue
					}
					required = math.Min(base, math.Max(0, offset-step))
				}
				clear, err := sm.mesh.ExceedsClearance(f.mesh, required)
				if err != nil {
					t.Fatal(err)
				}
				checks++
				if !clear {
					fail++
					lower, _, _ := sm.mesh.Exceeds(f.mesh, required)
					messages = append(messages, fmt.Sprintf("%s and %s at offset %.3f: need %.3f, proven %.6f", m.name, f.name, offset, required, lower))
				}
			}
		}
		for _, got := range []sweepPoseResult{serial[j], parallel[j]} {
			if got.err != nil || got.checks != checks || got.built != built || got.nFail != fail || len(got.failures) != len(messages) {
				t.Fatalf("pose %d differs from serial", j)
			}
			for i := range messages {
				if got.failures[i] != messages[i] {
					t.Fatalf("pose %d failure %d differs", j, i)
				}
			}
		}
		totalFailures += fail
	}
	if totalFailures == 0 {
		t.Fatal("synthetic sweep produced no failures")
	}
	bad := s
	bad.stays = []assemblyPart{{checkedPart: checkedPart{name: "first"}}, {checkedPart: checkedPart{name: "second"}}}
	for _, workers := range []int{1, 2} {
		results := checkSweepPoses(bad, n, step, base, workers)
		if results[0].err == nil || results[0].errContext != "synthetic: mover and first at offset 0.000" {
			t.Fatalf("workers %d: first pair error context = %q", workers, results[0].errContext)
		}
	}
	bad = s
	bad.movers = []assemblyPart{{checkedPart: checkedPart{name: "invalid"}}}
	for _, workers := range []int{1, 2} {
		results := checkSweepPoses(bad, n, step, base, workers)
		if results[0].err == nil || results[0].errContext != "invalid" {
			t.Fatalf("workers %d: mesh error context = %q", workers, results[0].errContext)
		}
	}
}

func TestReduceSweepResultsUsesSerialOrder(t *testing.T) {
	results := []sweepPoseResult{{checks: 2, nFail: 1, failures: []string{"pose 0 pair b"}}, {checks: 2, nFail: 2, failures: []string{"pose 1 pair a", "pose 1 pair b"}}}
	got := reduceSweepResults(results)
	want := []string{"pose 0 pair b", "pose 1 pair a", "pose 1 pair b"}
	if got.checks != 4 || got.nFail != 3 || len(got.failures) != len(want) {
		t.Fatalf("wrong reduction: checks=%d failures=%d", got.checks, got.nFail)
	}
	for i := range want {
		if got.failures[i] != want[i] {
			t.Fatalf("failure %d = %q, want %q", i, got.failures[i], want[i])
		}
	}
	results[0].err = errors.New("first")
	results[0].errContext = "pose 0"
	results[1].err = errors.New("second")
	results[1].errContext = "pose 1"
	got = reduceSweepResults(results)
	if got.err == nil || got.err.Error() != "first" || got.errContext != "pose 0" {
		t.Fatal("the first pose error did not win")
	}
}
