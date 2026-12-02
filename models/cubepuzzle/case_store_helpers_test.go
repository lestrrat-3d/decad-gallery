package cubepuzzle_test

import (
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/models/cubepuzzle"
	"github.com/stretchr/testify/require"
)

// builtCase is one built cube: the document that holds its bodies and the model.
type builtCase struct {
	doc   *decad.Document
	model *cubepuzzle.Model
}

// caseHolder keeps the cube of one parameter case for the checks that read it, so that every check of a case shares one
// build (about 45 to 105 s) instead of repeating it. It holds one case at a time, because two built cubes with their
// checked meshes do not fit the 3 GiB test limit: asking for another case drops the held one first, and with it the
// assembly checked from the held cube. Turn checks default to two workers; CUBEPUZZLE_TEST_WORKERS can select 1–4
// on a machine with sufficient memory. Four workers exceeded 3 GiB on the J2 turn probe. The checks only read a cube (they tessellate it, section it and displace or
// rotate copies of its meshes), so one cube can be shared. A check asks for its case on first use, so each check also
// runs alone: a holder that is empty or holds another case builds the case it is asked for. Decad keeps one mesh for
// each body, so the held cube carries the meshes of the chords it was last checked at.
type caseHolder struct {
	sync.Mutex
	params cubepuzzle.Params
	held   bool // params names the held case: built, or failed with err
	built  *builtCase
	err    error

	asmChords assemblyChords // the chords of asm
	asm       *assembly      // the held cube checked at asmChords, or nil
}

var caseStore caseHolder

// builtCaseFor returns the built cube for the parameters, building it on first use.
func builtCaseFor(t *testing.T, p cubepuzzle.Params) *builtCase {
	t.Helper()
	caseStore.Lock()
	defer caseStore.Unlock()
	return caseStore.caseLocked(t, p)
}

// builtModel returns the model of the built cube for the parameters.
func builtModel(t *testing.T, p cubepuzzle.Params) *cubepuzzle.Model {
	t.Helper()
	return builtCaseFor(t, p).model
}

// caseLocked returns the held case when it is the one asked for and builds it otherwise, dropping the held case and its
// assembly before the build starts. A failed build is kept, so the other checks of the case fail at once and do not
// each repeat the build.
func (h *caseHolder) caseLocked(t *testing.T, p cubepuzzle.Params) *builtCase {
	t.Helper()
	if !h.held || h.params != p {
		h.built, h.asm, h.held = nil, nil, false
		runtime.GC()
		start := time.Now()
		doc := cubepuzzle.NewDocument()
		m, err := cubepuzzle.Build(t.Context(), doc, p)
		h.params, h.held, h.err = p, true, err
		if err == nil {
			h.built = &builtCase{doc: doc, model: m}
		}
		t.Logf("built the cube in %v", time.Since(start))
	}
	require.NoError(t, h.err)
	return h.built
}

// buildAssemblyAt returns the cube for the parameters with every body checked at the chords, building it on first use.
// The last assembly stays held for the next call, and its cube is the held case's: checks that run one after another on
// the same case and chords share one meshing of the bodies. Only one assembly is kept, and it is dropped before the next
// meshing starts, because two assemblies do not fit the 3 GiB test limit. An assembly is read-only: the checks displace
// and rotate copies of its meshes and never change a part.
//
// An assembly that holds the tiles also serves the same chords without tiles (the path sweeps and T3), since the other
// bodies are meshed alike. The held assembly then becomes itself less its tiles, so that their meshes are freed: the
// sweeps allocate many meshes, and the tiles' fine meshes would push the heap over the limit. Checks that need the tiles
// therefore run before the checks that do not (caseChecks).
func buildAssemblyAt(t *testing.T, p cubepuzzle.Params, ch assemblyChords) *assembly {
	t.Helper()
	caseStore.Lock()
	defer caseStore.Unlock()
	h := &caseStore
	c := h.caseLocked(t, p)
	if h.asm != nil {
		if h.asmChords == ch {
			return h.asm
		}
		if ch.tile == 0 && h.asmChords.tile != 0 && h.asmChords.withoutTiles() == ch {
			h.asm, h.asmChords = h.asm.withoutTiles(), ch
			runtime.GC()
			return h.asm
		}
	}
	h.asm = nil
	runtime.GC()
	a := buildAssemblyUncached(t, c.model, p, ch)
	h.asmChords, h.asm = ch, a
	return a
}

// withoutTiles returns the chords with no tiles.
func (ch assemblyChords) withoutTiles() assemblyChords {
	ch.tile = 0
	return ch
}

// withoutTiles returns the assembly less its tiles. The parts keep their order and identity; the meshes are shared.
func (a *assembly) withoutTiles() *assembly {
	out := &assembly{core: a.core, model: a.model}
	for _, p := range a.parts {
		if p.kind != kindTile {
			out.parts = append(out.parts, p)
		}
	}
	return out
}
