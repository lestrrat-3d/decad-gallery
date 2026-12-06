import importlib.util
import contextlib
import io
import json
from pathlib import Path
import re
import shutil
import sys
import tempfile
import unittest
from unittest import mock


spec = importlib.util.spec_from_file_location("spurgear_modelgen", Path(__file__).with_name("spurgear.py"))
modelgen = importlib.util.module_from_spec(spec)
spec.loader.exec_module(modelgen)

IMPORT_ROWS = [
    "- `context` (package `context`)",
    "- `fmt` (package `fmt`)",
    "- `github.com/lestrrat-3d/decad` (package `decad`)",
    "- `github.com/lestrrat-3d/decad-gallery/internal/placement` (package `placement`, alias `gearplacement`)",
    "- `github.com/lestrrat-3d/r3` (package `r3`)",
    "- `github.com/lestrrat-3d/sketch` (package `sketch`)",
    "- `github.com/lestrrat-3d/sketch/param` (package `param`)",
    "- `github.com/lestrrat-3d/units` (package `units`)",
]


class SpurBundleTest(unittest.TestCase):
    def test_contract_includes_gallery_dependency_signatures(self):
        contract = modelgen.generated_contract()
        self.assertIn("func Place(ctx context.Context, body *decad.Body, f *r3.Frame) (*decad.Body, error)", contract)
        self.assertIn("func VerifyFullyConstrained(ctx context.Context, s *sketch.Sketch) error", contract)

    def test_contract_includes_handwritten_signatures_without_bodies(self):
        contract = modelgen.generated_contract()
        section = contract.split("## Handwritten type fields and function signatures", 1)[1]
        section = section.split("## Imports used by the handwritten package files", 1)[0]
        self.assertIn("func (v Variant) begin(ctx context.Context, doc *decad.Document, p Params) (*run, error)",
                      section)
        self.assertIn("func (v Variant) tooth(ctx context.Context, r *run) (*decad.Body, error)", section)
        self.assertRegex(section, r"(?s)type run struct \{.*?doc\s+\*decad.Document.*?teeth\s+int")
        self.assertNotIn("return ", section)
        self.assertNotIn("if err", section)

    def test_contract_uses_pinned_api_and_variant_declarations(self):
        contract = modelgen.generated_contract()
        signature = modelgen.command("go", "doc", "github.com/lestrrat-3d/decad.EdgeQuery.SelectEdges")
        self.assertIn(next(line for line in signature.splitlines() if line.startswith("func ")), contract)
        self.assertIn("func Extrude[", contract)
        identifiers = modelgen.command("go", "run", "./scripts/modelgen/_variantids", str(modelgen.VARIANT)).splitlines()
        self.assertEqual(identifiers, [
            "ToothInput", "ToothInput.PlaneAt", "ToothInput.Shifted", "Variant", "Variant.BuildTooth",
            "Variant.begin", "Variant.buildLocal", "Variant.tooth", "filletSpurRoots", "run",
        ])
        self.assertEqual([name for name in identifiers if "." not in name],
                         ["ToothInput", "Variant", "filletSpurRoots", "run"])
        self.assertIn("`Variant.begin`", contract)
        self.assertIn("`Variant.tooth`", contract)
        self.assertIn("## Imports used by the handwritten package files", contract)
        self.assertIn("This list is not exhaustive", contract)
        self.assertIn("every package it references", contract)
        self.assertEqual(re.findall(r"^- `.*$", contract, re.MULTILINE), IMPORT_ROWS)
        steps = (modelgen.ROOT / "models/spurgear/steps.md").read_text()
        names = set(re.findall(r"\bdecad\.([A-Za-z][A-Za-z0-9_]*)", steps))
        functions = set(re.findall(r"^func ([A-Za-z][A-Za-z0-9_]*)(?:\[|\()", contract, re.MULTILINE))
        self.assertEqual(names - functions - modelgen.DECAD_NON_FUNCTIONS, set())

    def test_prepare_writes_contract_into_prompt(self):
        contract = modelgen.generated_contract()
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for name in modelgen.INPUTS:
                path = root / name
                path.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(modelgen.ROOT / name, path)
            variant = root / "models/spurgear/variant.go"
            shutil.copyfile(modelgen.VARIANT, variant)
            output = io.StringIO()
            with mock.patch.object(modelgen, "ROOT", root), mock.patch.object(modelgen, "VARIANT", variant), \
                 mock.patch.object(modelgen, "generated_contract", return_value=contract), \
                 contextlib.redirect_stdout(output):
                self.assertEqual(modelgen.prepare(), 0)
            bundle = Path(output.getvalue().strip())
            prompt = bundle / "inputs/scripts/modelgen/spurgear_prompt.md"
            self.assertIn("## Decad API signatures", prompt.read_text())
            self.assertIn("SelectEdges(body *Body) ([]*Edge, error)", prompt.read_text())
            self.assertIn("## Imports used by the handwritten package files", prompt.read_text())
            for row in IMPORT_ROWS:
                self.assertIn(row, prompt.read_text())
            self.assertEqual(json.loads((bundle / "bundle.json").read_text())["bundled_prompt"],
                             modelgen.digest(prompt))
            self.assertEqual(json.loads((bundle / "bundle.json").read_text())["handwritten"],
                             {"models/spurgear/variant.go": modelgen.digest(variant)})

    def test_check_rejects_duplicate_declaration_before_record(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "go.mod").write_text("module example.test/spurcheck\n\ngo 1.25\n")
            package = root / "models/spurgear"
            package.mkdir(parents=True)
            (package / "first.go").write_text("package spurgear\nfunc duplicate() {}\n")
            (package / "second.go").write_text("package spurgear\nfunc duplicate() {}\n")
            for name in modelgen.OUTPUTS:
                (package / name).write_text("package spurgear\n")
            record = root / "generation.json"
            record.write_text(json.dumps({"inputs": {}, "outputs": {
                name: modelgen.digest(package / name) for name in modelgen.OUTPUTS
            }}))
            with mock.patch.object(modelgen, "ROOT", root), mock.patch.object(modelgen, "RECORD", record), \
                 mock.patch.object(modelgen, "input_hashes", return_value={}):
                with self.assertRaisesRegex(ValueError, "redeclared in this block"):
                    modelgen.check()

    def test_command_reports_first_compiler_error(self):
        with self.assertRaisesRegex(ValueError, r"sample.go:3:6: duplicate"):
            modelgen.command("sh", "-c", "printf '# package\\nsample.go:3:6: duplicate\\nmore\\n' >&2; exit 1")

    def test_validate_rejects_handwritten_collision_before_staging(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "go.mod").write_text("module example.test/spurcheck\n\ngo 1.25\n")
            package = root / "models/spurgear"
            package.mkdir(parents=True)
            (package / "variant.go").write_text("package spurgear\nfunc filletSpurRoots() {}\n")
            bundle = root / "bundle"
            output = bundle / "output"
            output.mkdir(parents=True)
            for name in modelgen.OUTPUTS:
                (package / name).write_text("package spurgear\n")
                shutil.copyfile(package / name, output / name)
            candidate = output / "spurgear.go"
            candidate.write_text("package spurgear\nfunc filletSpurRoots() {}\n")
            errors = io.StringIO()
            with mock.patch.object(modelgen, "ROOT", root), \
                 mock.patch.object(sys, "argv", ["spurgear.py", "validate", str(bundle)]):
                with contextlib.redirect_stderr(errors):
                    self.assertEqual(modelgen.main(), 1)
                self.assertIn("filletSpurRoots redeclared", errors.getvalue())
                self.assertEqual((package / "spurgear.go").read_text(), "package spurgear\n")
                candidate.write_text("package spurgear\nfunc build() { filletSpurRoots() }\n")
                self.assertEqual(modelgen.main(), 0)

    def test_variant_tool_reads_each_handwritten_file_import(self):
        with tempfile.TemporaryDirectory() as tmp:
            first = Path(tmp) / "first.go"
            second = Path(tmp) / "second.go"
            first.write_text('package spurgear\nimport "fmt"\n')
            second.write_text('package spurgear\nimport alias "io"\n')
            rows = modelgen.command("go", "run", "./scripts/modelgen/_variantids", "--imports",
                                    str(first), str(second)).splitlines()
            self.assertEqual(rows, ["fmt\t-", "io\talias"])

    def test_import_contract_derives_package_names_in_order(self):
        with tempfile.TemporaryDirectory() as tmp:
            first = Path(tmp) / "first.go"
            second = Path(tmp) / "second.go"
            first.write_text('package spurgear\nimport ("unicode"; "time"; "strings"; "os"; "net/url")\n')
            second.write_text('package spurgear\nimport ("math/rand/v2"; "io"; "fmt"; "errors"; "context"; "bytes")\n')
            with mock.patch.object(modelgen, "handwritten_files", return_value=[first, second]):
                contract = modelgen.import_contract()
            self.assertEqual(re.findall(r"^- `.*$", contract, re.MULTILINE), [
                "- `bytes` (package `bytes`)",
                "- `context` (package `context`)",
                "- `errors` (package `errors`)",
                "- `fmt` (package `fmt`)",
                "- `io` (package `io`)",
                "- `math/rand/v2` (package `rand`)",
                "- `net/url` (package `url`)",
                "- `os` (package `os`)",
                "- `strings` (package `strings`)",
                "- `time` (package `time`)",
                "- `unicode` (package `unicode`)",
            ])

    def test_variant_tool_skips_blank_imports(self):
        with tempfile.TemporaryDirectory() as tmp:
            source = Path(tmp) / "variant.go"
            source.write_text('package spurgear\nimport (_ "embed"; "fmt")\n')
            output = modelgen.command("go", "run", "./scripts/modelgen/_variantids", "--imports", str(source))
            self.assertEqual(output.splitlines(), ["fmt\t-"])

    def test_variant_tool_rejects_dot_imports(self):
        with tempfile.TemporaryDirectory() as tmp:
            source = Path(tmp) / "variant.go"
            source.write_text('package spurgear\nimport . "math"\n')
            with self.assertRaisesRegex(ValueError, "dot import.*unsupported"):
                modelgen.command("go", "run", "./scripts/modelgen/_variantids", "--imports", str(source))

    def test_record_rejects_new_handwritten_source(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for name in modelgen.INPUTS:
                path = root / name
                path.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(modelgen.ROOT / name, path)
            variant = root / "models/spurgear/variant.go"
            shutil.copyfile(modelgen.VARIANT, variant)
            bundle = root / "bundle"
            bundle.mkdir()
            for name in modelgen.INPUTS:
                target = bundle / "inputs" / name
                target.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(root / name, target)
            for name in modelgen.OUTPUTS:
                (variant.parent / name).write_text("package spurgear\n")
                (bundle / "output").mkdir(exist_ok=True)
                shutil.copyfile(variant.parent / name, bundle / "output" / name)
            with mock.patch.object(modelgen, "ROOT", root), mock.patch.object(modelgen, "VARIANT", variant), \
                 mock.patch.object(modelgen, "RECORD", root / "generation.json"):
                (bundle / "bundle.json").write_text(json.dumps({
                    "inputs": modelgen.input_hashes(), "outputs": modelgen.OUTPUTS,
                    "variant": modelgen.digest(variant), "handwritten": modelgen.handwritten_hashes(),
                }))
                (variant.parent / "extra.go").write_text('package spurgear\nimport "io"\n')
                with self.assertRaisesRegex(ValueError, "handwritten spur files changed"):
                    modelgen.record(bundle)

    def test_check_rejects_changed_handwritten_source(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "go.mod").write_text("module example.test/spurcheck\n\ngo 1.25\n")
            package = root / "models/spurgear"
            package.mkdir(parents=True)
            for name in modelgen.OUTPUTS:
                (package / name).write_text("package spurgear\n")
            variant = package / "variant.go"
            variant.write_text("package spurgear\n")
            record = root / "generation.json"
            with mock.patch.object(modelgen, "ROOT", root), mock.patch.object(modelgen, "RECORD", record), \
                 mock.patch.object(modelgen, "input_hashes", return_value={}):
                record.write_text(json.dumps({"inputs": {}, "outputs": {
                    name: modelgen.digest(package / name) for name in modelgen.OUTPUTS
                }, "handwritten": modelgen.handwritten_hashes()}))
                variant.write_text("package spurgear\n// changed\n")
                with self.assertRaisesRegex(ValueError, "handwritten spur files changed"):
                    modelgen.check()


if __name__ == "__main__":
    unittest.main()
