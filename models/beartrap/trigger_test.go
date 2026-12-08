package beartrap

// CI: isolated-tests

import (
	"fmt"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/decad-gallery/internal/m2fastener"
	"github.com/lestrrat-3d/decad-gallery/internal/sketchcheck"
	"github.com/lestrrat-3d/r3"
	"github.com/stretchr/testify/require"
)

func TestTriggerSketchesFullyConstrained(t *testing.T) {
	for name, s := range triggerSketches() {
		_, err := s.Solve(t.Context())
		require.NoError(t, err, name)
		require.NoError(t, sketchcheck.VerifyFullyConstrained(t.Context(), s), name)
	}
}

// TestDogRestsOnJaw proves the set dog's nose bears on the flat +Y jaw's rim: it touches there, stands clear when
// the dog is thrown up half a degree, and would sink into the rim half a degree lower.
func TestDogRestsOnJaw(t *testing.T) {
	doc := decad.New()
	dog, jaw := BuildDog(t.Context(), doc), BuildJaw(t.Context(), doc)
	jawPose := JawPose(1, JawLift(1, SetAngle()))
	requireTouch(t, doc, dog, jaw, DogPose(0), jawPose, "dog on the jaw")
	requireGap(t, doc, dog, jaw, DogPose(.5), jawPose, 0, "dog thrown up 0.5 deg")
	requireOverlap(t, doc, dog, jaw, DogPose(-.5), jawPose, "dog pressed 0.5 deg into the jaw")
}

// TestJawThrowsDog proves the rising +Y jaw can push the dog out of its way: at each jaw lift the dog, turned up by
// the paired angle, stands clear of the jaw. Every angle is inside the range TestDogThrownClear proves free of the
// other parts. From about 22 degrees of lift the jaw has passed the dog's nose, so the dog lying flat is clear.
func TestJawThrowsDog(t *testing.T) {
	doc := decad.New()
	dog, jaw := BuildDog(t.Context(), doc), BuildJaw(t.Context(), doc)
	for _, c := range []struct{ lift, dog float64 }{{.5, 6}, {2, 10}, {5, 20}, {10, 40}, {20, 64}, {25, 0}} {
		requireGap(t, doc, dog, jaw, DogPose(c.dog), JawPose(1, c.lift), 0,
			fmt.Sprintf("jaw lifted %g, dog up %g", c.lift, c.dog))
	}
}

// TestLipHoldsDog proves the lip holds the dog's tip down until the pan has turned past the lip's 3 mm hold, and then
// lets the dog go: with the pan turned up to 4 degrees the dog cannot rise half a degree without meeting the lip;
// with the pan turned 5.5 degrees the dog rises clear.
func TestLipHoldsDog(t *testing.T) {
	doc := decad.New()
	lever, dog := BuildPan(t.Context(), doc), BuildDog(t.Context(), doc)
	requireTouch(t, doc, lever, dog, PanPose(0), DogPose(0), "lip on the dog's tip")
	for _, pan := range []float64{0, 2, 4} {
		requireOverlap(t, doc, lever, dog, PanPose(pan), DogPose(.5), "dog rising under the lip")
	}
	for _, dogUp := range []float64{0, .5, 5} {
		requireGap(t, doc, lever, dog, PanPose(5.5), DogPose(dogUp), 0, "dog past the lip")
	}
}

// TestPanStopAndLeaf proves the lever's +Y face rests on the pan stop when set and leaves it as the pan is pressed,
// and that the leaf's finger reaches leafPreload into the plate, which is the leaf's drawn preload. The stop is
// checked on the lever less its leaf, and the preload on the leaf alone.
func TestPanStopAndLeaf(t *testing.T) {
	doc := decad.New()
	base, lever := BuildBase(t.Context(), doc), BuildPan(t.Context(), doc)
	below := box(t.Context(), doc, r3.Vec{X: panX0 - 1, Y: leafY0 - 1, Z: 0}, r3.Vec{X: panX1 + 1, Y: stopY0 + 1, Z: leafTop},
		"below the lever's body")
	leafRegion := mustPair(decad.Copy(below).Do(t.Context()))
	body := mustPair(decad.Cut(mustPair(decad.Copy(lever).Do(t.Context())), below).Do(t.Context()))
	leaf := mustPair(decad.Intersect(lever, leafRegion).Do(t.Context()))
	requireTouch(t, doc, body, base, PanPose(0), r3.Identity(), "lever on the stop")
	for _, pan := range []float64{3, 5.5} {
		requireGap(t, doc, body, base, PanPose(pan), r3.Identity(), 0, "pressed lever")
	}
	requireOverlap(t, doc, leaf, base, mustPair(r3.Translation(r3.Vec{Z: leafPreload - .05})), r3.Identity(), "leaf preload")
	requireGap(t, doc, leaf, base, mustPair(r3.Translation(r3.Vec{Z: leafPreload + .05})), r3.Identity(), 0, "leaf lifted")
}

// TestDogThrownClear proves that, with the pan pressed past the hold, nothing stops the dog from being thrown up and
// over: at each angle it stands clear of the lever, the disc, the arm and the base.
func TestDogThrownClear(t *testing.T) {
	doc := decad.New()
	dog := BuildDog(t.Context(), doc)
	others := []struct {
		name string
		body *decad.Body
		pose r3.Transform
	}{
		{"lever", BuildPan(t.Context(), doc), PanPose(5.5)}, {"disc", BuildDisc(t.Context(), doc), PanPose(5.5)},
		{"arm", BuildArm(t.Context(), doc), r3.Identity()}, {"base", BuildBase(t.Context(), doc), r3.Identity()},
	}
	for _, up := range []float64{1, 15, 45, 90, SprungDog} {
		for _, o := range others {
			requireGap(t, doc, dog, o.body, DogPose(up), o.pose, 0, "dog thrown "+o.name)
		}
	}
}

// TestTriggerFasteners checks each M2 bolt and nut against its site: a standard length, the head flush with the face
// its pocket opens to, the tip not past the far face, and the nut inside its cavity and reached by the tip.
func TestTriggerFasteners(t *testing.T) {
	doc := decad.New()
	for _, f := range []struct {
		name string
		site m2fastener.Site
		far  float64 // the far face, measured from the head along the bolt
	}{
		{"pan pivot", panPivotSite(), cheekHi[1] - cheekLo[0]},
		{"dog pivot", dogPivotSite(), forkHi[1] - forkLo[0]},
		{"disc", discSite(), panZ1 - seatZ0},
		{"foot 0", footSite(footBolts[0]), bossTop},
		{"foot 1", footSite(footBolts[1]), bossTop},
	} {
		require.NoError(t, f.site.Validate(), f.name)
		bolt := mustPair(m2fastener.PlaceBolt(t.Context(), doc, f.site)).Body
		nut := mustPair(m2fastener.PlaceNut(t.Context(), doc, f.site)).Body
		// along returns the body's extent along the site's line, measured from the head.
		along := func(b *decad.Body) (float64, float64, float64) {
			bb := mustPair(b.Bounds())
			lo, hi := bb.Min.Sub(f.site.Head).Dot(f.site.Dir), bb.Max.Sub(f.site.Head).Dot(f.site.Dir)
			return min(lo, hi), max(lo, hi), bb.Bound.Base() + 2e-3
		}
		lo, hi, tol := along(bolt)
		require.InDelta(t, 0, lo, tol, "%s: head flush", f.name)
		require.LessOrEqual(t, hi, f.far+tol, "%s: tip past the far face", f.name)
		nlo, nhi, ntol := along(nut)
		require.GreaterOrEqual(t, nlo, f.site.Cavity-ntol, "%s: nut inside its cavity", f.name)
		require.LessOrEqual(t, nhi, f.site.CavityFar()+ntol, "%s: nut inside its cavity", f.name)
		require.GreaterOrEqual(t, hi, nhi-ntol, "%s: tip reaches through the nut", f.name)
	}
}
