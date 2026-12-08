package disclock

import (
	"strings"

	"github.com/lestrrat-3d/decad-gallery/internal/viewer"
)

// Bodies lists every body of kit in its locked pose, named in lower case and grouped by its body container.
func Bodies(kit *Kit) []viewer.Part {
	parts := make([]viewer.Part, 0, len(kit.Parts))
	for _, part := range kit.Parts {
		name := strings.ReplaceAll(strings.ToLower(part.Name), " ", "-")
		parts = append(parts, viewer.Part{Name: name, Group: []string{part.Container}, Body: part.Body})
	}
	return parts
}
