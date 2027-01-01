import os
from pathlib import Path
import subprocess
import tempfile
import unittest

import decad_bump as bump


def body(volume=100.0, bound=0.0, faces=6, edge=10.0):
    return {"solid": True, "faces": faces, "volume": [volume, bound], "area": [600.0, 0.0],
            "bounds": [0, 0, 0, edge, 10, 10], "errors": None, "triangles": 12}


def side(bodies, rc=0, seconds=10.0):
    return {"rc": rc, "seconds": seconds, "bodies": bodies, "error": "boom" if rc else ""}


def result(old, new, images=()):
    return {"model": "m", "old": old, "new": new, "images": list(images)}


class JudgeTest(unittest.TestCase):
    def judge(self, old, new):
        return bump.judge(["m"], {"m": result(old, new)})

    def test_rounding_and_order_do_not_stop(self):
        stops, slow, _ = self.judge(side([body(), body(faces=7)]), side([body(faces=7), body(100.0 + 1e-8)]))
        self.assertEqual(([], []), (stops, slow))

    def test_stated_bounds_are_allowed(self):
        self.assertEqual([], self.judge(side([body(bound=0.01)]), side([body(100.015, bound=0.01)]))[0])

    def test_changes_stop(self):
        for changed in (body(100.001), body(faces=8), body(edge=10.001)):
            with self.subTest(changed=changed):
                self.assertEqual(1, len(self.judge(side([body()]), side([changed]))[0]))

    def test_failures_and_missing_results_stop(self):
        self.assertIn("new version", self.judge(side([]), side([], rc=1))[0][0])
        self.assertIn("no result", bump.judge(["m"], {})[0][0])

    def test_slower_is_reported_without_stopping(self):
        stops, slow, _ = self.judge(side([], seconds=100.0), side([], seconds=200.0))
        self.assertEqual(([], ["m: 100.0 s to 200.0 s"]), (stops, slow))


class PathTest(unittest.TestCase):
    def test_patch_outside_the_allowed_paths_is_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            patch = Path(directory) / "p"
            patch.write_text("diff --git a/x.sh b/x.sh\nnew file mode 100644\n--- /dev/null\n+++ b/x.sh\n"
                             "@@ -0,0 +1 @@\n+x\n", encoding="utf-8")
            subprocess.run(["git", "init", "-q", directory], check=True)
            before = os.getcwd()
            os.chdir(directory)
            try:
                with self.assertRaisesRegex(ValueError, "may not"):
                    bump.patch_paths(patch)
            finally:
                os.chdir(before)

    def test_only_images_are_copied(self):
        with tempfile.TemporaryDirectory() as directory:
            root, results = Path(directory) / "root", Path(directory) / "results"
            image = results / "measure-m/images/models/m/images/a.png"
            image.parent.mkdir(parents=True)
            image.write_bytes(b"png")
            self.assertEqual(["models/m/images/a.png"], bump.copy_images(results, root))
            (image.parent / "a.go").write_bytes(b"go")
            with self.assertRaisesRegex(ValueError, "refused"):
                bump.copy_images(results, root)


class VersionTest(unittest.TestCase):
    def test_go_mod_requirements(self):
        text = "require (\n\tgithub.com/lestrrat-3d/sketch v0.0.0-20261226010945-be8df64eac62\n)\n"
        version = bump.required(text, bump.SKETCH)
        self.assertEqual("20261226010945", bump.pseudo_time(version))
        self.assertEqual("", bump.required(text, bump.MODULE))


if __name__ == "__main__":
    unittest.main()
