#!/usr/bin/env python3
"""Resolve published Decad and Sketch versions and update the Gallery Go module."""

import argparse
import json
import os
from pathlib import Path
import subprocess
import sys


MODULE = "github.com/lestrrat-3d/decad"
SKETCH = "github.com/lestrrat-3d/sketch"
MODULES = (MODULE, SKETCH)
MODULE_ROOTS = (".",)


def run_go(directory, *arguments, capture=False, direct=False):
    environment = os.environ.copy()
    environment["GOWORK"] = "off"
    if direct:
        environment["GOPROXY"] = "direct"
    result = subprocess.run(
        ["go", *arguments],
        cwd=directory,
        env=environment,
        check=True,
        text=True,
        stdout=subprocess.PIPE if capture else None,
    )
    return json.loads(result.stdout) if capture else None


def module_manifest(directory):
    manifest = run_go(directory, "mod", "edit", "-json", capture=True)
    replaced = {entry["Old"]["Path"] for entry in manifest.get("Replace") or []}
    requirements = {entry["Path"]: entry["Version"] for entry in manifest.get("Require") or []}
    for module in MODULES:
        if module in replaced:
            raise ValueError(f"{directory}/go.mod replaces {module}; remove the local override before updating")
        if module not in requirements:
            raise ValueError(f"{directory}/go.mod does not require {module}")
    return requirements


def update(project, revisions):
    """Move every module in MODULES to its published revision; revisions maps module path to revision."""
    directories = [project / relative for relative in MODULE_ROOTS]
    paths = [directory / filename for directory in directories for filename in ("go.mod", "go.sum")]
    original = {path: path.read_bytes() if path.exists() else None for path in paths}
    try:
        for directory in directories:
            module_manifest(directory)
        versions = {}
        for module in MODULES:
            resolved = run_go(
                project, "list", "-mod=readonly", "-m", "-json", f"{module}@{revisions[module]}",
                capture=True, direct=True,
            )
            version = resolved.get("Version")
            if resolved.get("Path") != module or not version or resolved.get("Replace") or resolved.get("Error"):
                raise ValueError(f"Go did not resolve a published {module} version")
            versions[module] = (version, resolved.get("Origin"))
        for directory in directories:
            for module in MODULES:
                run_go(directory, "get", f"{module}@{versions[module][0]}")
            run_go(directory, "mod", "tidy")
        selected = {}
        for relative, directory in zip(MODULE_ROOTS, directories):
            requirements = module_manifest(directory)
            sums = (directory / "go.sum").read_text().splitlines()
            selected[relative] = {}
            for module in MODULES:
                version = versions[module][0]
                actual = run_go(directory, "list", "-mod=readonly", "-m", "-json", module, capture=True)
                if requirements[module] != version or actual.get("Version") != version or actual.get("Replace"):
                    raise ValueError(f"{directory} does not select published {module} {version}")
                for suffix in ("", "/go.mod"):
                    if not any(line.startswith(f"{module} {version}{suffix} h1:") for line in sums):
                        raise ValueError(f"{directory}/go.sum has no checksum for {module} {version}{suffix}")
                selected[relative][module] = actual["Version"]
    except BaseException:
        for path, contents in original.items():
            if contents is None:
                path.unlink(missing_ok=True)
            else:
                path.write_bytes(contents)
        raise

    return {
        "modules": {
            module: {"revision": revisions[module], "version": version, "origin": origin}
            for module, (version, origin) in versions.items()
        },
        "selected": selected,
        "changed": [str(path.relative_to(project)) for path in paths if path.read_bytes() != original[path]],
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--revision", default="main", help="published branch, version or commit; defaults to main")
    parser.add_argument("--sketch-revision", default="main", help="published Sketch branch, version or commit")
    arguments = parser.parse_args()
    project = Path(__file__).resolve().parent.parent
    try:
        result = update(project, {MODULE: arguments.revision, SKETCH: arguments.sketch_revision})
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        print(f"Module update failed: {error}", file=sys.stderr)
        return 1
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
