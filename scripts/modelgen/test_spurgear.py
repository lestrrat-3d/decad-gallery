import importlib.util
from pathlib import Path
import unittest


spec = importlib.util.spec_from_file_location("spurgear_modelgen", Path(__file__).with_name("spurgear.py"))
modelgen = importlib.util.module_from_spec(spec)
spec.loader.exec_module(modelgen)


class SpurBundleTest(unittest.TestCase):
    def test_contract_uses_pinned_api_and_variant_declarations(self):
        contract = modelgen.generated_contract()
        signature = modelgen.command("go", "doc", "github.com/lestrrat-3d/decad.EdgeQuery.SelectEdges")
        self.assertIn(signature.splitlines()[2], contract)
        self.assertIn("func Extrude[", contract)
        self.assertIn("`filletSpurRoots`", contract)

    def test_command_reports_first_compiler_error(self):
        with self.assertRaisesRegex(ValueError, r"sample.go:3:6: duplicate"):
            modelgen.command("sh", "-c", "printf '# package\\nsample.go:3:6: duplicate\\nmore\\n' >&2; exit 1")


if __name__ == "__main__":
    unittest.main()
