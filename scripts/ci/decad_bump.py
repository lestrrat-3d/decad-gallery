#!/usr/bin/env python3
"""The steps of the automated Decad bump that .github/workflows/update-decad.yml runs."""

import argparse
import json
import math
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import time


MODULE = "github.com/lestrrat-3d/decad"
SKETCH = "github.com/lestrrat-3d/sketch"
BRANCH = "auto-bump/decad"
# The only paths a bump may commit. The patch and the images come from jobs that ran model code.
TEXT_PATHS = re.compile(r"go\.mod|go\.sum|models/spurgear/(generation\.json|involute\.go|spurgear\.go|tooth_section\.go)")
IMAGE_PATHS = re.compile(r"(models|features|docs)/[A-Za-z0-9_./-]+\.(png|gif)")
RELATIVE_TOLERANCE = 1e-9
BOUNDS_TOLERANCE_MM = 1e-6
SLOWER_RATIO = 1.5
SLOWER_SECONDS = 30
BODY_LIMIT = 60000
TESSELLATE = "func (b *Body) Tessellate(ctx context.Context, tol units.Value, opts ...TessellateOption) (*Mesh, error) {"

MEASURE_GO = '''package decad

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/lestrrat-3d/units"
)

var measureMu sync.Mutex

// Tessellate measures the body for every caller outside this module and appends one JSON line to $MEASURE_LOG.
func (b *Body) Tessellate(ctx context.Context, tol units.Value, opts ...TessellateOption) (*Mesh, error) {
	mesh, err := b.tessellateMeasured(ctx, tol, opts...)
	_, self, _, _ := runtime.Caller(0)
	if _, file, _, ok := runtime.Caller(1); ok && strings.HasPrefix(file, filepath.Dir(self)+"/") {
		return mesh, err
	}
	record := map[string]any{"solid": b.IsSolid(), "faces": len(b.Faces())}
	var errs []string
	if v, verr := b.Volume(); verr != nil {
		errs = append(errs, "volume: "+verr.Error())
	} else {
		record["volume"] = []float64{v.Value.Base(), v.Bound.Base()}
	}
	if a, aerr := b.Area(); aerr != nil {
		errs = append(errs, "area: "+aerr.Error())
	} else {
		record["area"] = []float64{a.Value.Base(), a.Bound.Base()}
	}
	if box, berr := b.Bounds(); berr != nil {
		errs = append(errs, "bounds: "+berr.Error())
	} else {
		record["bounds"] = []float64{box.Min.X, box.Min.Y, box.Min.Z, box.Max.X, box.Max.Y, box.Max.Z}
	}
	if err != nil {
		errs = append(errs, "tessellate: "+err.Error())
	} else {
		record["triangles"] = len(mesh.n.Triangles)
	}
	record["errors"] = errs
	line, jerr := json.Marshal(record)
	if jerr != nil {
		panic(jerr)
	}
	measureMu.Lock()
	defer measureMu.Unlock()
	f, ferr := os.OpenFile(os.Getenv("MEASURE_LOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if ferr != nil {
		panic(ferr)
	}
	defer f.Close()
	if _, werr := f.Write(append(line, '\\n')); werr != nil {
		panic(werr)
	}
	return mesh, err
}
'''


def output(command, cwd=None):
    return subprocess.check_output(command, cwd=cwd, text=True).strip()


def write_outputs(values):
    with open(os.environ.get("GITHUB_OUTPUT", os.devnull), "a", encoding="utf-8") as out:
        for name, value in values.items():
            out.write(f"{name}={value}\n")
    print(json.dumps(values))


def required(go_mod, module):
    """Return the version go_mod text requires for module, or an empty string."""
    match = re.search(rf"^(?:require\s+|\t){re.escape(module)} (\S+)", go_mod, re.MULTILINE)
    return match.group(1) if match else ""


def pseudo_time(version):
    """Return the commit time stamp of a pseudo-version."""
    match = re.search(r"(\d{14})-[0-9a-f]{12}$", version)
    if not match:
        raise ValueError(f"not a pseudo-version: {version}")
    return match.group(1)


def resolve(revision):
    """Report the Decad and Sketch versions to move to, and whether anything changes."""
    current = Path("go.mod").read_text(encoding="utf-8")
    environment = dict(os.environ, GOPROXY="direct", GOWORK="off")
    found = json.loads(subprocess.check_output(
        ["go", "mod", "download", "-json", f"{MODULE}@{revision}"], env=environment, text=True))
    sketch = required(current, SKETCH)
    wanted = required(Path(found["GoMod"]).read_text(encoding="utf-8"), SKETCH)
    if wanted and pseudo_time(wanted) > pseudo_time(sketch):
        sketch = wanted
    write_outputs({"version": found["Version"], "sketch": sketch,
                   "changed": str(found["Version"] != required(current, MODULE)).lower()})


def instrumented(tree, directory):
    """Return a go.mod for tree that builds against a copy of its Decad that measures the bodies it tessellates.

    A go build overlay cannot do this: Go refuses to replace files beneath the module cache.
    """
    directory.mkdir(parents=True, exist_ok=True)
    subprocess.run(["go", "mod", "download"], cwd=tree, check=True)
    module = Path(output(["go", "list", "-m", "-f", "{{.Dir}}", MODULE], cwd=tree))
    copy = directory / "decad"
    shutil.copytree(module, copy, copy_function=shutil.copyfile)
    # The module cache is read-only, and copytree keeps the mode of each directory.
    for path in (copy, *copy.rglob("*")):
        if path.is_dir():
            path.chmod(0o755)
    source = (copy / "tessellate.go").read_text(encoding="utf-8")
    if source.count(TESSELLATE) != 1:
        raise ValueError("Decad's Body.Tessellate signature changed; update TESSELLATE and MEASURE_GO")
    (copy / "tessellate.go").write_text(
        source.replace(TESSELLATE, TESSELLATE.replace(") Tessellate(", ") tessellateMeasured(")), encoding="utf-8")
    (copy / "zz_measure.go").write_text(MEASURE_GO, encoding="utf-8")
    modfile = directory / "go.mod"
    shutil.copyfile(tree / "go.mod", modfile)
    shutil.copyfile(tree / "go.sum", directory / "go.sum")
    subprocess.run(["go", "mod", "edit", f"-replace={MODULE}={copy}", str(modfile)], cwd=tree, check=True)
    return modfile


def dirty(tree):
    text = output(["git", "ls-files", "--modified", "--others", "--exclude-standard"], cwd=tree)
    return {line for line in text.splitlines() if IMAGE_PATHS.fullmatch(line)}


def differs(left, right):
    if not left.is_file() or not right.is_file():
        return left.is_file() != right.is_file()
    return left.read_bytes() != right.read_bytes()


def measure(model, old, new, out):
    """Render model in both trees, and keep the timings, body readings and changed images."""
    old, new, out = old.resolve(), new.resolve(), out.resolve()
    out.mkdir(parents=True, exist_ok=True)
    result = {"model": model}
    for side, tree in (("old", old), ("new", new)):
        log, binary = out / f"{side}.jsonl", out.parent / f"{side}-render"
        log.write_text("", encoding="utf-8")
        entry = result[side] = {"rc": None, "seconds": None, "bodies": []}
        try:
            modfile = instrumented(tree, out.parent / f"{side}-module")
            subprocess.run(["go", "build", f"-modfile={modfile}", "-o", str(binary), "./tools/render"],
                           cwd=tree, check=True)
        except (OSError, ValueError, subprocess.CalledProcessError) as error:
            entry["error"] = str(error)
            continue
        start = time.monotonic()
        rendered = subprocess.run([str(binary), "-all", "-model", model, "-root", str(tree)], cwd=tree,
                                  env=dict(os.environ, MEASURE_LOG=str(log)), stderr=subprocess.PIPE, text=True)
        entry["seconds"] = round(time.monotonic() - start, 1)
        entry["rc"] = rendered.returncode
        entry["error"] = rendered.stderr[-2000:] if rendered.returncode else ""
        sys.stderr.write(rendered.stderr)
        entry["bodies"] = [json.loads(line) for line in log.read_text(encoding="utf-8").splitlines()]
    images = sorted(name for name in dirty(old) | dirty(new) if differs(old / name, new / name))
    result["images"] = images
    for name in sorted(set(images) & dirty(new)):
        if (new / name).is_file():
            target = out / "images" / name
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(new / name, target)
    (out / "result.json").write_text(json.dumps(result), encoding="utf-8")


def reading_matches(old, new):
    """Compare two [value, bound] readings."""
    if old is None or new is None:
        return old is new
    allowed = old[1] + new[1] + RELATIVE_TOLERANCE * max(abs(old[0]), abs(new[0]))
    return math.isclose(old[0], new[0], rel_tol=0, abs_tol=allowed)


def body_matches(old, new):
    if any(old.get(key) != new.get(key) for key in ("solid", "faces", "errors")):
        return False
    if not all(reading_matches(old.get(key), new.get(key)) for key in ("volume", "area")):
        return False
    a, b = old.get("bounds"), new.get("bounds")
    if a is None or b is None:
        return a is b
    return all(abs(x - y) <= BOUNDS_TOLERANCE_MM for x, y in zip(a, b))


def unmatched(old, new):
    """Pair bodies of the two sides in any order; return the ones left over on each."""
    left, spare = [], list(new)
    for body in old:
        for index, other in enumerate(spare):
            if body_matches(body, other):
                del spare[index]
                break
        else:
            left.append(body)
    return left, spare


def judge(models, results):
    """Return (stop reasons, slower models, other notes) for the measured models."""
    stops, slow, notes = [], [], []
    for model in models:
        result = results.get(model)
        if result is None:
            stops.append(f"{model}: no result; its job failed or timed out")
            continue
        old, new = result["old"], result["new"]
        if new["rc"] != 0:
            if old["rc"] != 0:
                stops.append(f"{model}: fails with both versions: {new['error'].strip()[-500:]}")
            else:
                stops.append(f"{model}: fails with the new version: {new['error'].strip()[-500:]}")
            continue
        if old["rc"] != 0:
            stops.append(f"{model}: the old version fails, so nothing can be compared")
            continue
        gone, added = unmatched(old["bodies"], new["bodies"])
        if gone or added:
            stops.append(f"{model}: {len(gone)} old and {len(added)} new body readings have no match; "
                         f"first old {json.dumps(gone[:1])}, first new {json.dumps(added[:1])}")
        before, after = old["seconds"], new["seconds"]
        if after > before * SLOWER_RATIO and after - before > SLOWER_SECONDS:
            slow.append(f"{model}: {before} s to {after} s")
        notes.append(f"| {model} | {before} | {after} | {len(new['bodies'])} | {len(result['images'])} |")
    return stops, slow, notes


def report_text(version, stops, slow, notes, spur):
    lines = ["- move Gallery to the current Decad and regenerate what the move changes",
             f"- Decad `{version}`", ""]
    for title, entries in (("Stopped", stops), ("Slower", slow)):
        if entries:
            lines += [f"## {title}", ""] + [f"- {entry}" for entry in entries] + [""]
    if spur:
        lines += ["## Spur step", "", spur, ""]
    lines += ["## Renders", "", "| Model | Old s | New s | Body readings | Changed images |",
              "|---|---|---|---|---|"] + notes
    lines += ["", "Readings cover rendered bodies only. The pull request checks cover the tests."]
    return "\n".join(lines) + "\n"


def report(version, models, results_dir, spur, out):
    results = {}
    for path in sorted(results_dir.glob("*/result.json")):
        result = json.loads(path.read_text(encoding="utf-8"))
        results[result["model"]] = result
    stops, slow, notes = judge(models, results)
    spur_note = ""
    if spur != "success":
        spur_note = "The spur step failed, so the spur files are unchanged. See the prepare job log."
        stops.insert(0, "spur step failed")
    out.write_text(report_text(version, stops, slow, notes, spur_note), encoding="utf-8")
    write_outputs({"stopped": str(bool(stops)).lower()})


def patch_paths(patch):
    paths = [line.split("\t")[2] for line in output(["git", "apply", "--numstat", str(patch)]).splitlines()]
    refused = [path for path in paths if not TEXT_PATHS.fullmatch(path)]
    if refused:
        raise ValueError(f"patch changes paths a bump may not: {', '.join(refused)}")
    return paths


def copy_images(results_dir, root):
    copied = []
    for source in sorted(results_dir.glob("*/images/**/*")):
        if source.is_dir() and not source.is_symlink():
            continue
        parts = source.relative_to(results_dir).parts
        name = "/".join(parts[2:])
        if source.is_symlink() or ".." in parts or not IMAGE_PATHS.fullmatch(name):
            raise ValueError(f"refused image path: {name}")
        target = root / name
        if not target.parent.resolve().is_relative_to(root.resolve()) or target.is_symlink():
            raise ValueError(f"image path leaves the checkout: {name}")
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source, target)
        copied.append(name)
    return copied


def publish(version, patch, results_dir, body, stopped, author):
    """Commit the bump to BRANCH and open or update its pull request. author is "name <email>"."""
    parsed = re.fullmatch(r"(.+) <(.+)>", author)
    if parsed is None:
        raise ValueError(f"author is not 'name <email>': {author}")
    name, email = parsed.groups()
    seen = output(["git", "ls-remote", "origin", f"refs/heads/{BRANCH}"]).split("\t")[0]
    if seen:
        subprocess.run(["git", "fetch", "origin", BRANCH], check=True)
        others = set(output(["git", "log", "--format=%ae", "HEAD..FETCH_HEAD"]).split()) - {email}
        if others:
            raise ValueError(f"{BRANCH} holds commits by {', '.join(sorted(others))}; merge or delete it first")
    subprocess.run(["git", "switch", "-C", BRANCH], check=True)
    paths = patch_paths(patch)
    subprocess.run(["git", "apply", "--index", str(patch)], check=True)
    if not stopped:
        images = copy_images(results_dir, Path.cwd())
        if images:
            subprocess.run(["git", "add", "--", *images], check=True)
        paths += images
    short = version.rsplit("-", 1)[-1][:8]
    subprocess.run(["git", "-c", f"user.name={name}", "-c", f"user.email={email}", "commit",
                    "-m", f"update decad to {short}"], check=True)
    subprocess.run(["git", "push", f"--force-with-lease={BRANCH}:{seen}", "origin", BRANCH], check=True)
    text = body.read_text(encoding="utf-8")
    if len(text) > BODY_LIMIT:
        text = text[:BODY_LIMIT] + "\n\nCut short; the full report is in the workflow run.\n"
    trimmed = body.with_suffix(".pr.md")
    trimmed.write_text(text, encoding="utf-8")
    title = ("STOPPED: " if stopped else "") + f"update decad to {short}"
    number = output(["gh", "pr", "list", "--head", BRANCH, "--state", "open", "--json", "number",
                     "--jq", ".[0].number // empty"])
    if number:
        subprocess.run(["gh", "pr", "edit", number, "--title", title, "--body-file", str(trimmed)], check=True)
        ready = ["gh", "pr", "ready", number] + (["--undo"] if stopped else [])
        subprocess.run(ready, check=True)
    else:
        create = ["gh", "pr", "create", "--head", BRANCH, "--base", "main", "--title", title,
                  "--body-file", str(trimmed)] + (["--draft"] if stopped else [])
        subprocess.run(create, check=True)
    print(f"committed {len(paths)} files")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("resolve").add_argument("--revision", default="main")
    sub = commands.add_parser("measure")
    sub.add_argument("--model", required=True)
    for name in ("--old", "--new", "--out"):
        sub.add_argument(name, required=True, type=Path)
    for name in ("report", "publish"):
        sub = commands.add_parser(name)
        sub.add_argument("--version", required=True)
        sub.add_argument("--results", required=True, type=Path)
        if name == "report":
            sub.add_argument("--models", required=True, help="JSON list of the models that had to report")
            sub.add_argument("--spur", required=True)
            sub.add_argument("--out", required=True, type=Path)
        else:
            sub.add_argument("--patch", required=True, type=Path)
            sub.add_argument("--body", required=True, type=Path)
            sub.add_argument("--stopped", required=True, choices=("true", "false"))
            sub.add_argument("--author", required=True)
    args = parser.parse_args()
    try:
        if args.command == "resolve":
            resolve(args.revision)
        elif args.command == "measure":
            measure(args.model, args.old, args.new, args.out)
        elif args.command == "report":
            report(args.version, json.loads(args.models), args.results, args.spur, args.out)
        else:
            publish(args.version, args.patch.resolve(), args.results.resolve(), args.body.resolve(),
                    args.stopped == "true", args.author)
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        print(f"decad bump: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
