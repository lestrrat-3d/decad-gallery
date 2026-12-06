#!/usr/bin/env python3
"""Prepare and check the source-to-Go handoff for the spur gear."""

import argparse
import hashlib
import json
import re
import subprocess
import tempfile
from datetime import datetime, timezone
from pathlib import Path
import shutil
import sys


ROOT = Path(__file__).resolve().parents[2]
INPUTS = (
    "models/spurgear/instructions.md",
    "models/spurgear/steps.md",
    "scripts/modelgen/spurgear_prompt.md",
    "internal/sketchcheck/verify.go",
    "go.mod",
    "go.sum",
)
OUTPUTS = ("involute.go", "spurgear.go", "tooth_section.go")
RECORD = ROOT / "models/spurgear/generation.json"
VARIANT = ROOT / "models/spurgear/variant.go"
DECAD_METHODS = {
    "Body.Tessellate", "Document.Param", "Document.ParamInt", "Document.Params",
    "Edge.Start", "Edge.End", "Vertex.Position", "EdgeQuery.Exactly", "EdgeQuery.Or",
    "EdgeQuery.SelectEdges", "FaceQuery.Exactly", "FaceQuery.SelectFaces",
    "ChamferCommand.Do", "CutCommand.Do", "ExtrudeCommand.Do", "FilletCommand.Do",
    "PatternCopiesCommand.Do", "UnionCommand.Do",
}
DECAD_NON_FUNCTIONS = {"Along", "Body", "Circle3", "CircularPattern", "Distance", "Document", "VerifyAll"}


def command(*args: str) -> str:
    result = subprocess.run(args, cwd=ROOT, capture_output=True, text=True, check=False)
    if result.returncode:
        details = [line for line in (result.stderr or result.stdout).splitlines()
                   if line.strip() and not line.startswith("# ")]
        compiler_errors = [line for line in details if re.search(r"\.go:\d+", line)]
        raise ValueError((compiler_errors or details or [f"command failed: {args[0]}"])[0])
    return result.stdout


def handwritten_files() -> list[Path]:
    return sorted(path for path in (ROOT / "models/spurgear").glob("*.go")
                  if path.name not in OUTPUTS and not path.name.endswith("_test.go"))


def handwritten_hashes() -> dict[str, str]:
    return {str(path.relative_to(ROOT)): digest(path) for path in handwritten_files()}


def import_contract() -> str:
    files = handwritten_files()
    if not files:
        raise ValueError("spur package has no handwritten files")
    entries = [line.split("\t", 1) for line in command(
        "go", "run", "./scripts/modelgen/_variantids", "--imports", *(str(path) for path in files)
    ).splitlines()]
    paths = sorted({path for path, _ in entries})
    if not paths:
        raise ValueError("handwritten spur files have no imports")
    names = dict(line.split("\t", 1) for line in command(
        "go", "list", "-f", "{{.ImportPath}}\t{{.Name}}", *paths
    ).splitlines())
    rows = []
    for path, alias in entries:
        name = names[path]
        suffix = f", alias `{alias}`" if alias != "-" else ""
        rows.append(f"- `{path}` (package `{name}`{suffix})")
    return ("\n## Imports used by the handwritten package files\n\n"
            "This list is not exhaustive. Import every package you reference, from any standard-library or module "
            "path,\nincluding math and internal/sketchcheck if used. Each emitted Go file, including spurgear.go, "
            "must import\n"
            "every package it references.\n\n"
            + "\n".join(rows) + "\n")


def generated_contract() -> str:
    steps = (ROOT / "models/spurgear/steps.md").read_text(encoding="utf-8")
    names = set(re.findall(r"\bdecad\.([A-Za-z][A-Za-z0-9_]*)", steps))
    docs = command("go", "doc", "-all", "github.com/lestrrat-3d/decad")
    signatures = []
    found_methods = set()
    found_functions = set()
    for line in docs.splitlines():
        match = re.match(r"^func (?:\(([^)]*)\) )?([A-Za-z][A-Za-z0-9_]*)(?:\[[^]]+\])?\(", line)
        if not match:
            continue
        receiver, name = match.groups()
        if receiver is None and name in names:
            signatures.append(line)
            found_functions.add(name)
        elif receiver is not None:
            receiver_type = receiver.split()[-1].lstrip("*")
            key = f"{receiver_type}.{name}"
            if key in DECAD_METHODS:
                signatures.append(line)
                found_methods.add(key)
    missing = DECAD_METHODS - found_methods
    if missing:
        raise ValueError(f"Decad documentation lacks required methods: {', '.join(sorted(missing))}")
    missing_names = names - found_functions - DECAD_NON_FUNCTIONS
    if missing_names:
        raise ValueError(f"Decad documentation lacks step names: {', '.join(sorted(missing_names))}")
    identifiers = command("go", "run", "./scripts/modelgen/_variantids", str(VARIANT)).splitlines()
    if not identifiers:
        raise ValueError("variant.go has no top-level declarations")
    handwritten_signatures = command("go", "run", "./scripts/modelgen/_variantids",
                                     "--signatures", str(VARIANT))
    gallery_api = []
    for package in ("internal/placement", "internal/sketchcheck"):
        docs = command("go", "doc", "-all", "github.com/lestrrat-3d/decad-gallery/" + package)
        package_signatures = [line for line in docs.splitlines() if line.startswith("func ")]
        if not package_signatures:
            raise ValueError(f"gallery package {package} has no exported function signatures")
        gallery_api.append(f"### {package}\n\n```go\n" + "\n".join(package_signatures) + "\n```\n")
    return (
        "\n\n## Decad API signatures\n\n"
        "These signatures are generated by go doc for the pinned Decad module.\n\n```go\n"
        + "\n".join(sorted(signatures))
        + "\n```\n\n## Existing handwritten identifiers\n\n"
        "These identifiers already exist in variant.go; do not redeclare them.\n\n"
        + ", ".join(f"`{name}`" for name in identifiers if "." not in name)
        + "\n\nThese methods already exist in variant.go; do not redefine them.\n\n"
        + ", ".join(f"`{name}`" for name in identifiers if "." in name)
        + "\n"
        + "\n## Handwritten type fields and function signatures\n\n"
        + "These declarations already exist; use them without redeclaring them.\n\n```go\n"
        + handwritten_signatures + "```\n"
        + import_contract()
        + "\n## Gallery dependency API signatures\n\n"
        + "\n".join(gallery_api)
    )


def digest(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def input_hashes() -> dict[str, str]:
    return {name: digest(ROOT / name) for name in INPUTS}


def read_json(path: Path) -> dict:
    return json.loads(path.read_text(encoding="utf-8"))


def prepare() -> int:
    stamp = datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%S%fZ")
    bundle = ROOT / ".tmp/modelgen/spurgear" / stamp
    for name in INPUTS:
        target = bundle / "inputs" / name
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(ROOT / name, target)
    prompt = bundle / "inputs/scripts/modelgen/spurgear_prompt.md"
    with prompt.open("a", encoding="utf-8") as out:
        out.write(generated_contract())
    (bundle / "output").mkdir()
    (bundle / "bundle.json").write_text(
        json.dumps({"inputs": input_hashes(), "outputs": OUTPUTS,
                    "bundled_prompt": digest(prompt), "variant": digest(VARIANT),
                    "handwritten": handwritten_hashes()}, indent=2) + "\n",
        encoding="utf-8",
    )
    print(bundle)
    return 0


def validate(bundle: Path) -> int:
    replacements = {}
    for name in OUTPUTS:
        candidate = bundle / "output" / name
        if not candidate.is_file():
            raise ValueError(f"missing generated file: {candidate}")
        replacements[str(ROOT / "models/spurgear" / name)] = str(candidate)
    with tempfile.TemporaryDirectory(dir=bundle) as tmp:
        overlay = Path(tmp) / "overlay.json"
        overlay.write_text(json.dumps({"Replace": replacements}), encoding="utf-8")
        command("go", "build", f"-overlay={overlay}", "./models/spurgear/")
    return 0


def record(bundle: Path) -> int:
    source = read_json(bundle / "bundle.json")
    if source["inputs"] != input_hashes():
        raise ValueError("generator inputs changed after this bundle was prepared")
    if source["outputs"] != list(OUTPUTS):
        raise ValueError("generator output list differs from this workflow")
    if "variant" in source and source["variant"] != digest(VARIANT):
        raise ValueError("variant.go changed after this bundle was prepared")
    if "handwritten" in source and source["handwritten"] != handwritten_hashes():
        raise ValueError("handwritten spur files changed after this bundle was prepared")
    for name, expected in source["inputs"].items():
        if name == "scripts/modelgen/spurgear_prompt.md" and "bundled_prompt" in source:
            expected = source["bundled_prompt"]
        if digest(bundle / "inputs" / name) != expected:
            raise ValueError(f"bundled input changed after preparation: {name}")
    generated = {}
    for name in OUTPUTS:
        candidate = bundle / "output" / name
        checked_in = ROOT / "models/spurgear" / name
        if digest(candidate) != digest(checked_in):
            raise ValueError(f"{name} differs from the generated candidate")
        generated[name] = digest(candidate)
    RECORD.write_text(
        json.dumps({"inputs": source["inputs"], "outputs": generated,
                    "variant": source.get("variant"), "handwritten": source.get("handwritten")}, indent=2) + "\n",
        encoding="utf-8",
    )
    print(RECORD)
    return 0


def check() -> int:
    command("go", "build", "./models/spurgear/")
    source = read_json(RECORD)
    if source.get("variant") and source["variant"] != digest(VARIANT):
        raise ValueError("variant.go changed; prepare and regenerate the Go files")
    if source.get("handwritten") is not None and source["handwritten"] != handwritten_hashes():
        raise ValueError("handwritten spur files changed; prepare and regenerate the Go files")
    if source["inputs"] != input_hashes():
        raise ValueError("spur generator inputs changed; prepare and regenerate the Go files")
    generated = {name: digest(ROOT / "models/spurgear" / name) for name in OUTPUTS}
    if source["outputs"] != generated:
        raise ValueError("spur Go files differ from the recorded generated output")
    print("Spur generation inputs and outputs match the record.")
    return 0


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("command", choices=("prepare", "validate", "record", "check"))
    parser.add_argument("bundle", nargs="?", type=Path)
    args = parser.parse_args()
    try:
        if args.command == "prepare":
            return prepare()
        if args.command in ("validate", "record"):
            if args.bundle is None:
                parser.error(f"{args.command} requires the prepared bundle path")
            bundle = args.bundle.resolve()
            return validate(bundle) if args.command == "validate" else record(bundle)
        return check()
    except (OSError, KeyError, ValueError, json.JSONDecodeError) as exc:
        print(f"spur generation: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
