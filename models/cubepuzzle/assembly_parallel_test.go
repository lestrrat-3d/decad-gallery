package cubepuzzle_test

// CI: isolated-tests

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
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
	s.rule = func(_, stay assemblyPart) pairRule {
		if stay.name == "a" {
			return ruleClamped
		}
		if stay.name == "b" {
			return ruleSkip
		}
		return rulePlain
	}
	s.stays = append(s.stays, makePart("c", r3.Vec{X: .2}))
	serial := checkSweepPoses(s, n, step, base, 1)
	var parallels [][]sweepPoseResult
	for _, workers := range []int{2, 4} {
		done := make(chan struct{})
		var once sync.Once
		before := func(j int) {
			if j == 0 {
				<-done
			}
		}
		after := func(j int) {
			if j == 1 {
				once.Do(func() { close(done) })
			}
		}
		parallels = append(parallels, checkSweepPosesWithHooks(s, n, step, base, workers, before, after))
	}
	if serial[0].checks != 1 {
		t.Fatalf("clamped/skip home checks = %d, want 1", serial[0].checks)
	}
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
		for _, got := range []sweepPoseResult{serial[j], parallels[0][j], parallels[1][j]} {
			reduced := reduceSweepResults(s, []sweepPoseResult{got})
			if got.err != nil || reduced.err != nil || got.checks != checks || got.built != built || got.nFail != fail || len(reduced.failures) != len(messages) {
				t.Fatalf("pose %d differs from serial", j)
			}
			for i := range messages {
				if reduced.failures[i] != messages[i] {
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
	vertices := []r3.Vec{{}}
	faces := [][3]int{{0, 0, 0}}
	mesh, err := meshgap.New(vertices, faces, 0)
	if err != nil {
		t.Fatal(err)
	}
	mover := assemblyPart{checkedPart: checkedPart{name: "m", mesh: mesh, vertices: vertices, triangles: faces}}
	stays := make([]assemblyPart, 12)
	for i := range stays {
		stays[i] = assemblyPart{checkedPart: checkedPart{name: fmt.Sprintf("p%d", i), mesh: mesh}}
	}
	s := sweep{movers: []assemblyPart{mover}, stays: stays, dir: r3.Vec{X: 1}}
	results := []sweepPoseResult{{checks: 6, nFail: 6}, {checks: 6, nFail: 6}}
	for i := 0; i < 12; i++ {
		results[i/6].failures = append(results[i/6].failures, sweepFailure{mover: 0, stay: i, offset: float64(i / 6), required: .25})
	}
	got := reduceSweepResults(s, results)
	if got.err != nil || got.checks != 12 || got.nFail != 12 || len(got.failures) != 10 {
		t.Fatalf("wrong reduction: checks=%d failures=%d messages=%d", got.checks, got.nFail, len(got.failures))
	}
	for i := 0; i < 10; i++ {
		want := fmt.Sprintf("m and p%d at offset %.3f: need 0.250", i, float64(i/6))
		if !strings.Contains(got.failures[i], want) {
			t.Fatalf("failure %d = %q, want %q", i, got.failures[i], want)
		}
	}
	results[0].err = errors.New("first")
	results[0].errContext = "pose 0"
	results[1].err = errors.New("second")
	results[1].errContext = "pose 1"
	got = reduceSweepResults(s, results)
	if got.err == nil || got.err.Error() != "first" || got.errContext != "pose 0" {
		t.Fatal("the first pose error did not win")
	}
}
