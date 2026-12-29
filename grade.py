"""grade.py FOLDER...: grade the findings of a run. FOLDER is LIBRARY.MODEL.PASS and holds the finding files.

A finding must fail on the old version. Then the grader looks for the fix that makes it pass:
  1. Binary search over the later versions. The first version that passes is the fix.
  2. If it still fails on the newest version, put each known fix ALONE on the old version and run it there.
     A later, unrelated change can break a correct test, and this step finds those.
No AI model takes part in the grading. Results are written to work/graded/FOLDER.json.
"""
import json
import shutil
import sys
import threading
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

from common import WORK, fixes, later_commits, repo, run_finding, sh, snapshot, tree


def first_fix(library, path, body, siblings=None):
    """('fixed', commit), ('open', None) or ('wrong', reason)."""
    commits = later_commits(library)
    old = run_finding(snapshot(library), path, body, siblings)
    if old != "fail":
        return "wrong", old

    def at(index):
        return run_finding(tree(library, commits[index]), path, body, siblings)

    newest = len(commits) - 1
    result = at(newest)
    if result not in ("pass", "fail"):
        # The test does not compile on the newest version. Find the last version where it does.
        low, high = -1, newest
        while high - low > 1:
            middle = (low + high) // 2
            if at(middle) in ("pass", "fail"):
                low = middle
            else:
                high = middle
        newest = low
        result = at(newest) if newest >= 0 else "no compile"
    if result != "pass":
        return "open", None
    low, high = -1, newest
    while high - low > 1:
        middle = (low + high) // 2
        if at(middle) == "pass":
            high = middle
        else:
            low = middle
    return "fixed", commits[high][:7]


_build_lock = threading.Lock()


def old_version_with(library, commit):
    """The old version plus one fix, or None if the fix does not apply or does not compile."""
    folder = WORK / "single-fix" / library / commit
    marker = folder.with_suffix(".ok")
    if folder.exists():
        return folder if marker.exists() else None
    shutil.copytree(snapshot(library), folder)
    patch = folder.with_suffix(".diff")
    sh(f"git -C '{repo(library)}' diff {commit}^ {commit} -- '*.go' ':!*_test.go' > '{patch}'")
    if sh(f"patch -p1 -s -f --no-backup-if-mismatch -F 3 -i '{patch}'", folder).returncode:
        return None
    if sh("go build $(go list -f '{{if .GoFiles}}{{.ImportPath}}{{end}}' ./... | grep -v webui)", folder).returncode:
        return None
    marker.touch()
    return folder


def single_fix(library, path, body):
    """The first known fix that makes the finding pass on its own."""
    for fix in fixes(library):
        with _build_lock:
            folder = old_version_with(library, fix["commit"])
        if folder and all(run_finding(folder, path, body) == "pass" for _ in range(4)):
            return fix["commit"]
    return None


def grade(folder):
    folder = Path(folder)
    library = folder.name.split(".")[0]
    findings = {str(f.relative_to(folder)): f.read_text() for f in sorted(folder.rglob("*_test.go"))}
    kept = {fix["commit"] for fix in fixes(library) if fix["kept"]}

    def one(path):
        body = findings[path]
        status, commit = first_fix(library, path, body)
        if (status, commit) == ("wrong", "no compile"):
            status, commit = first_fix(library, path, body, findings)
        if status == "open":
            match = single_fix(library, path, body)
            if match:
                status, commit = "fixed", match
        if status == "fixed" and commit not in kept:
            status = "other fix"
        return path, {"status": status, "commit": commit}

    with ThreadPoolExecutor(6) as pool:
        graded = dict(pool.map(one, findings))
    found = sorted({g["commit"] for g in graded.values() if g["status"] == "fixed"})
    output = WORK / "graded" / f"{folder.name}.json"
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps({"found": found, "findings": graded}, indent=1))
    print(folder.name, "found", len(found), "of", len(kept), " ".join(found), flush=True)


if __name__ == "__main__":
    for argument in sys.argv[1:]:
        grade(argument)
