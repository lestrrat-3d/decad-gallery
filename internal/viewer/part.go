// Package viewer defines the body inventory used by viewer tools.
package viewer

import "github.com/lestrrat-3d/decad"

// Part identifies a body in its assembled position.
type Part struct {
	Name  string
	Group []string
	Body  *decad.Body
}
