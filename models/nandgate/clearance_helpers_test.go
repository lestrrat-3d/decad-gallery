package nandgate

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/units"
)

// partMeshes meshes each different part once. A pose moves the meshes, so a sweep builds nothing.
var partMeshes = sync.OnceValues(func() (map[string]*decad.MeshSurface, error) {
	out := map[string]*decad.MeshSurface{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	var errs []error
	for name, build := range sources {
		wg.Go(func() {
			surface, err := meshPart(context.Background(), build)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", name, err))
			}
			out[name] = surface
		})
	}
	wg.Wait()
	return out, errors.Join(errs...)
})

func meshPart(ctx context.Context, build func(context.Context, *decad.Document) (*decad.Body, error)) (*decad.MeshSurface, error) {
	body, err := build(ctx, decad.New())
	if err != nil {
		return nil, err
	}
	for _, tol := range []float64{0.005, 0.01, 0.02, 0.03, 0.04} {
		var mesh *decad.Mesh
		if mesh, err = body.Tessellate(ctx, units.Millimeters(tol), decad.WithVerification(decad.VerifyNone)); err == nil {
			return decad.NewMeshSurface(ctx, mesh)
		}
	}
	return nil, err
}

// backOff is more than two parts' mesh bounds together.
const backOff = 0.08

// kindOf is a part's name without its gate's number, and with every link alike.
func kindOf(name string) string {
	if strings.HasPrefix(name, "link") {
		return "link"
	}
	return strings.TrimRight(name, " 123")
}

// fit is the clearance two parts of the tree must keep. The keys and foot pins sit still in one part (tight) and run
// clear of the rest. Parts that drive each other only must not overlap. The carriage meets its stop post, so its own
// clearance counts only between the stops.
func fit(pose Tree, a, b string) float64 {
	const tight, regular, atStop = 0.2, 0.35, 0.35
	switch kindOf(a) + " / " + kindOf(b) {
	case "input A / input A pin", "input B / input B pin", "carrier / carrier pin", "carriage / carriage pin",
		"shuttle / shuttle pin", "shuttle / bias peg", "shuttle / output peg",
		"base / lever key", "carrier / bar key", "base / base":
		return tight
	case "carrier / lever", "shuttle / carriage", "carriage / link", "input A / link", "input B / link":
		return 0 // they come together and part as the gate moves
	case "base / carriage":
		travel := map[byte]Gate{'1': pose.First, '2': pose.Second, '3': pose.Third}[b[len(b)-1]].Carriage
		if travel < atStop || travel > stroke-atStop {
			return math.Min(travel, stroke-travel)
		}
	}
	return regular
}

// tooClose names every pair of parts in the pose that is not farther apart than its fit asks, less twice their mesh
// bounds. A driven part is first moved backOff away from its driver, which must leave the two proven apart.
func tooClose(ctx context.Context, pose Tree) ([]string, error) {
	meshes, err := partMeshes()
	if err != nil {
		return nil, err
	}
	type placed struct {
		name    string
		surface *decad.MeshSurface
		at      r3.Transform
		source  string
	}
	var parts []placed
	for _, p := range Placements(pose) {
		s, err := meshes[p.Source].Transformed(ctx, p.At)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.Name, err)
		}
		parts = append(parts, placed{p.Name, s, p.At, p.Source})
	}
	off := map[[2]string]r3.Vec{}
	for _, d := range drives(pose) {
		off[[2]string{d.driven, d.driver}] = d.by.Scale(-backOff / d.by.Len())
	}
	var out []string
	for i, a := range parts {
		for _, b := range parts[i+1:] {
			want := fit(pose, a.name, b.name)
			left, right := a.surface, b.surface
			for _, pair := range [][2]placed{{a, b}, {b, a}} {
				by, ok := off[[2]string{pair[0].name, pair[1].name}]
				if !ok {
					continue
				}
				move, err := r3.Translation(by)
				if err != nil {
					return nil, err
				}
				if move, err = pair[0].at.Then(move); err != nil {
					return nil, err
				}
				if left, err = meshes[pair[0].source].Transformed(ctx, move); err != nil {
					return nil, err
				}
				right, want = pair[1].surface, 0
			}
			slack := 2 * (left.Bound().Base() + right.Bound().Base())
			apart, err := left.ProveFartherThan(ctx, right, units.Millimeters(math.Max(want-slack, 0)))
			if err != nil {
				return nil, fmt.Errorf("%s / %s: %w", a.name, b.name, err)
			}
			if !apart {
				out = append(out, fmt.Sprintf("%s / %s: not proven %.2f mm apart", a.name, b.name, want))
			}
		}
	}
	return out, nil
}
