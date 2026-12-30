#!/usr/bin/env python3
"""The spur step of the automated Decad bump.

The workflow runs this in a tree whose go.mod and go.sum already name the new versions. The contract is: leave
models/spurgear matching the new module files and passing its checks, or exit non-zero and say why. Replace this
file to change how the spur files are produced; nothing else in the workflow depends on how.

This version keeps the checked-in Go files and records them against the new module files, when the package builds and
its tests pass. It emits no new code.
"""

from pathlib import Path
import shutil
import subprocess
import sys


ROOT = Path(__file__).resolve().parents[2]
GENERATOR = "scripts/modelgen/spurgear.py"
OUTPUTS = ("involute.go", "spurgear.go", "tooth_section.go")


def run(*command, capture=False):
    result = subprocess.run(command, cwd=ROOT, check=True, text=True,
                            stdout=subprocess.PIPE if capture else None)
    return result.stdout.strip() if capture else ""


def main():
    try:
        run("go", "test", "-count=1", "-timeout", "30m", "./models/spurgear")
        bundle = Path(run(sys.executable, GENERATOR, "prepare", capture=True).splitlines()[-1])
        for name in OUTPUTS:
            shutil.copyfile(ROOT / "models/spurgear" / name, bundle / "output" / name)
        for step in ("validate", "record"):
            run(sys.executable, GENERATOR, step, str(bundle))
        run(sys.executable, GENERATOR, "check")
    except subprocess.CalledProcessError as error:
        print(f"spur step failed: {' '.join(map(str, error.cmd))} exited {error.returncode}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
