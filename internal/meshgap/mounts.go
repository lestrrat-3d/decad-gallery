// Package meshgap checks declared assembly support paths against boundary distances read by
// decad.MeshSurface. It proves no retention, joint fit or absence of interference.
package meshgap

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/units"
)

// Mount records candidate support or fastener connections. Ground must already
// have been checked against the floor by the consuming assembly.
type Mount struct {
	Part       string
	Ground     bool
	References []string
	Clearance  float64
}

// Nearest records one candidate's boundary-gap lower bound for bounded diagnostics.
type Nearest struct {
	Part     string
	LowerGap float64
}

// Reachable filters declared connections by their boundary distances, then finds
// paths to Ground nodes. A reference that ProveFartherThan proves farther than the
// mount's clearance is no connection; any other reference is a connection with gap
// zero. Nearest names the reference with the least gap, reading Distance lower
// bounds only for a mount with no connection. A floating cycle cannot acquire
// support through a distant ground reference. Remaining paths are only a proximity
// screen; joint fit, retention and material interference need separate checks.
// Temporary timing counters for a CI measurement; not for merge.
var (
	TimingProve, TimingDistance time.Duration
	CountProve, CountDistance   int
	SlowPairs                   []string
)

func Reachable(ctx context.Context, mounts []Mount, meshes map[string]*decad.MeshSurface) (map[string]struct{}, map[string]Nearest, error) {
	known := make(map[string]struct{}, len(mounts))
	for _, mount := range mounts {
		if mount.Part == "" {
			return nil, nil, fmt.Errorf("meshgap: mount has no part name")
		}
		if _, duplicate := known[mount.Part]; duplicate {
			return nil, nil, fmt.Errorf("meshgap: duplicate mount %s", mount.Part)
		}
		known[mount.Part] = struct{}{}
		mesh, present := meshes[mount.Part]
		if !present || mesh == nil {
			return nil, nil, fmt.Errorf("meshgap: missing mesh for %s", mount.Part)
		}
		if !finite(mount.Clearance) || mount.Clearance < 0 {
			return nil, nil, fmt.Errorf("meshgap: invalid clearance for %s", mount.Part)
		}
	}
	dependents := make(map[string][]string, len(mounts))
	nearest := make(map[string]Nearest, len(mounts))
	reached := make(map[string]struct{}, len(mounts))
	var queue []string
	for _, mount := range mounts {
		if mount.Ground {
			reached[mount.Part] = struct{}{}
			queue = append(queue, mount.Part)
		}
		closest := Nearest{LowerGap: math.Inf(1)}
		connected := false
		var apart []string
		seen := make(map[string]struct{}, len(mount.References))
		for _, reference := range mount.References {
			if reference == mount.Part {
				return nil, nil, fmt.Errorf("meshgap: %s cannot support itself", mount.Part)
			}
			if _, present := known[reference]; !present {
				return nil, nil, fmt.Errorf("meshgap: %s references absent mount %s", mount.Part, reference)
			}
			if _, duplicate := seen[reference]; duplicate {
				continue
			}
			seen[reference] = struct{}{}
			began := time.Now()
			separated, err := meshes[mount.Part].ProveFartherThan(ctx, meshes[reference], units.Millimeters(mount.Clearance))
			took := time.Since(began)
			TimingProve += took
			CountProve++
			if took > 500*time.Millisecond {
				SlowPairs = append(SlowPairs, fmt.Sprintf("prove %s/%s c=%g sep=%v %v", mount.Part, reference, mount.Clearance, separated, took))
			}
			if err != nil {
				return nil, nil, fmt.Errorf("meshgap: %s / %s: %w", mount.Part, reference, err)
			}
			if separated {
				apart = append(apart, reference)
				continue
			}
			dependents[reference] = append(dependents[reference], mount.Part)
			if !connected {
				connected = true
				closest = Nearest{Part: reference}
			}
		}
		// A connection has gap zero, the least possible, so Distance runs only when every
		// reference is proven apart. Among connected references the first wins. A reference
		// proven apart whose lower bound rounds to zero never displaces a connection; this
		// changes only which part the Nearest diagnostic names, never reachability.
		if connected {
			apart = nil
		}
		for _, reference := range apart {
			began := time.Now()
			d, err := meshes[mount.Part].Distance(ctx, meshes[reference])
			took := time.Since(began)
			TimingDistance += took
			CountDistance++
			if took > 500*time.Millisecond {
				SlowPairs = append(SlowPairs, fmt.Sprintf("distance %s/%s %v", mount.Part, reference, took))
			}
			if err != nil {
				return nil, nil, fmt.Errorf("meshgap: %s / %s: %w", mount.Part, reference, err)
			}
			if gap := d.Lower().Base(); gap < closest.LowerGap {
				closest = Nearest{Part: reference, LowerGap: gap}
			}
		}
		nearest[mount.Part] = closest
	}
	for i := 0; i < len(queue); i++ {
		for _, part := range dependents[queue[i]] {
			if _, present := reached[part]; present {
				continue
			}
			reached[part] = struct{}{}
			queue = append(queue, part)
		}
	}
	return reached, nearest, nil
}

func finite(x float64) bool { return math.Float64bits(x)&(0x7ff<<52) != 0x7ff<<52 }
