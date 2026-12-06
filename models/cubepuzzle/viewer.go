package cubepuzzle

import (
	"fmt"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/viewer"
)

// Bodies lists the assembled cube's bodies. result must not be nil.
func Bodies(result *Model) []viewer.Part {
	var parts []viewer.Part
	add := func(group, name string, body *decad.Body) {
		parts = append(parts, viewer.Part{Name: name, Group: []string{group}, Body: body})
	}
	for _, family := range []struct {
		group, stem string
		pieces      []Piece
	}{{"Corners", "corner", result.Corners[:]}, {"Edges", "edge", result.Edges[:]}, {"Centers", "center", result.Centers[:]}} {
		for i, piece := range family.pieces {
			name := fmt.Sprintf("%s-%d", family.stem, i)
			add(family.group, name, piece.Body)
			for j, tile := range piece.Tiles {
				add("Tiles", fmt.Sprintf("%s-tile-%d", name, j), tile)
			}
		}
	}
	for i, stack := range result.Stacks {
		add("Sleeves", fmt.Sprintf("sleeve-%d", i), stack.Sleeve)
		add("Bolts", fmt.Sprintf("bolt-%d", i), stack.Bolt.Body)
		add("Nuts", fmt.Sprintf("nut-%d", i), stack.Nut.Body)
	}
	if result.Spider != nil {
		add("Core", "spider", result.Spider)
	} else {
		add("Core Halves", "upper-half", result.CoreHalves[0])
		add("Core Halves", "lower-half", result.CoreHalves[1])
		for i, key := range result.Keys {
			add("Keys", fmt.Sprintf("key-%d", i), key)
			add("Bolts", fmt.Sprintf("joint-bolt-%d", i), result.JointBolts[i].Body)
			add("Nuts", fmt.Sprintf("joint-nut-%d", i), result.JointNuts[i].Body)
		}
	}
	return parts
}
