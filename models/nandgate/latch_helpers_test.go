package nandgate

import (
	"context"
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// latchFit is the clearance two parts of a latch, or of a latch and the gate it is joined to, must keep. The button's
// slots drive the two pins and its end stops touch it, so those pairs only must not overlap.
func latchFit(a, b string) float64 {
	const tight, regular = 0.2, 0.35
	kind := func(s string) string { return strings.TrimRight(s, " 1234") }
	switch kind(a) + " / " + kind(b) {
	case "latch base / button", "crank / button", "finger / button", "latch slider / crank", "latch slider / latch link",
		"input A / latch link", "input B / latch link":
		return 0
	case "latch base / latch band pin":
		return pressGap
	case "latch slider / latch slider pin", "base / latch base", "input A / input A pin", "input B / input B pin":
		return tight
	}
	return regular
}

// latchTooClose names every pair, with at least one part of a latch in it, that is not as far apart as its fit asks,
// less twice the mesh bounds. A touching pair may overlap by no more than those bounds.
func latchTooClose(ctx context.Context, places []Placement) ([]string, error) {
	meshes, err := partMeshes()
	if err != nil {
		return nil, err
	}
	surfaces := make([]*decad.MeshSurface, len(places))
	for i, p := range places {
		if surfaces[i], err = meshes[p.Source].Transformed(ctx, p.At); err != nil {
			return nil, fmt.Errorf("%s: %w", p.Name, err)
		}
	}
	ofLatch := func(p Placement) bool {
		return strings.HasPrefix(p.Name, "latch") || p.Source == "crank" || p.Source == "finger" || p.Source == "button"
	}
	var out []string
	for i, a := range places {
		for j := i + 1; j < len(places); j++ {
			b := places[j]
			if !ofLatch(a) && !ofLatch(b) {
				continue
			}
			want := latchFit(a.Name, b.Name)
			if want == 0 {
				continue // TestLatchDrives measures these on the solids
			}
			slack := 2 * (surfaces[i].Bound().Base() + surfaces[j].Bound().Base())
			apart, err := surfaces[i].ProveFartherThan(ctx, surfaces[j], units.Millimeters(math.Max(want-slack, 0)))
			if err != nil {
				return nil, fmt.Errorf("%s / %s: %w", a.Name, b.Name, err)
			}
			if !apart {
				out = append(out, fmt.Sprintf("%s / %s: not proven %.2f mm apart", a.Name, b.Name, want))
			}
		}
	}
	return out, nil
}

// everyPose runs check on each of n poses, a few at a time, and returns the first error or finding with its pose.
func everyPose(n int, check func(i int) ([]string, error)) error {
	var wg sync.WaitGroup
	errs := make([]error, n)
	slots := make(chan struct{}, 4)
	for i := range n {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			hits, err := check(i)
			if err == nil && len(hits) > 0 {
				err = fmt.Errorf("%s", strings.Join(hits, "; "))
			}
			if err != nil {
				errs[i] = fmt.Errorf("pose %d: %w", i, err)
			}
		})
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// latchSteps is every nth step of the press-again cycle, with the end of each stroke.
func latchSteps(n int) []Latch {
	var out []Latch
	for _, stroke := range LatchCycle() {
		for i, l := range stroke {
			if i%n == 0 || i == len(stroke)-1 {
				out = append(out, l)
			}
		}
	}
	return out
}

// latchPose is one latch as solids.
func latchPose(ctx context.Context, l Latch) (posed, error) {
	p := posed{doc: decad.New(), parts: map[string]*decad.Body{}}
	parts, err := assemble(ctx, p.doc, latchParts(l, 1, r3.Vec{}, laneA))
	for _, part := range parts {
		p.parts[part.Name] = part.Body
	}
	return p, err
}

// pushedPast is the latch with its button pushed further in and its finger where the track lets it be.
func (l Latch) pushedPast(by float64) Latch {
	steps := l.push(l.Press + by)
	return steps[len(steps)-1]
}
