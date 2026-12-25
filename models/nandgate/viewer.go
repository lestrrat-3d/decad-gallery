package nandgate

import (
	"strings"

	"github.com/lestrrat-3d/decad-gallery/internal/viewer"
)

// Bodies lists every part of an assembled pair, named in lower case and grouped by its body container.
func Bodies(parts []Part) []viewer.Part {
	out := make([]viewer.Part, 0, len(parts))
	for _, p := range parts {
		name := strings.ReplaceAll(strings.ToLower(p.Name), " ", "-")
		out = append(out, viewer.Part{Name: name, Group: []string{p.Container}, Body: p.Body})
	}
	return out
}
