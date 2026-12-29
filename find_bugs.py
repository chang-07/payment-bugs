"""find_bugs.py LIBRARY...: which later fixes repair a bug that is already in the old version?

No model output is used. For each later commit that changes code and tests:
  1. Put its new tests on the old version. If they fail there and pass at the fix, the bug was present.
  2. If they do not compile on the old version, try the version just before the fix. Then the bug counts
     only if at least 80% of the lines that the fix touches are older than the snapshot.
Prints the list and compares it with data/LIBRARY.json.
"""
import os
import re
import shutil
import sys

from common import LIBRARIES, WORK, export, fixes, git, later_commits, sh, snapshot, tree


def copy(source, target, file):
    os.makedirs(os.path.dirname(f"{target}/{file}"), exist_ok=True)
    shutil.copy(f"{source}/{file}", f"{target}/{file}")


def new_tests(library, commit, file):
    """The test functions that this commit adds or changes."""
    diff = git(library, f"diff {commit}^ {commit} -- '{file}'")
    return set(re.findall(r"^\+func (Test\w+)\(", diff, re.M)) | set(re.findall(r"^@@.*@@ func (Test\w+)\(", diff, re.M))


def go_test(folder, package, names):
    result = sh(f"go test -count=1 -timeout 120s -run '^({'|'.join(sorted(names))})$' ./{package}", folder, 300)
    output = result.stdout + result.stderr
    if "build failed" in output or "setup failed" in output:
        return "no compile"
    return "pass" if result.returncode == 0 else "fail"


def check(library, commit):
    files = git(library, f"show --name-only --format= {commit}").split()
    tests = [f for f in files if f.endswith("_test.go")]
    code = [f for f in files if f.endswith(".go") and not f.endswith("_test.go")]
    if not tests or not code:
        return None, code
    fixed = tree(library, commit)
    probe = WORK / "probe" / library
    shutil.rmtree(probe, ignore_errors=True)
    shutil.copytree(snapshot(library), probe)

    packages, copied = {}, []
    for file in tests:
        names = new_tests(library, commit, file)
        if names and (fixed / file).exists() and (probe / file).parent.is_dir():
            copy(fixed, probe, file)
            copied.append(file)
            packages.setdefault(os.path.dirname(file), set()).update(names)
    for file in files:
        if "testdata" in file and (fixed / file).exists():
            copy(fixed, probe, file)

    result = None
    for package, names in sorted(packages.items()):
        old = go_test(probe, package, names)
        if old == "no compile" and result != "present":
            result = "no compile"
        elif old == "fail" and go_test(fixed, package, names) == "pass":
            result = "present"
    if result == "no compile":
        export(library, f"{commit}^", probe)
        for file in tests:
            if (fixed / file).exists() and (probe / file).parent.is_dir():
                copy(fixed, probe, file)
        for package, names in sorted(packages.items()):
            if go_test(probe, package, names) == "fail" and go_test(fixed, package, names) == "pass":
                result = "present just before the fix"
    return result, code


def share_of_old_lines(library, commit, code):
    """How much of the code that the fix touches is older than the snapshot?"""
    base, total, old = LIBRARIES[library]["snapshot"], 0, 0
    for file in code:
        for start, count in re.findall(r"^@@ -(\d+)(?:,(\d+))? ", git(library, f"diff -U0 {commit}^ {commit} -- '{file}'"), re.M):
            first = max(int(start), 1)
            last = first + max(int(count or 1), 1) - 1
            for line in git(library, f"blame -l -s -L {first},{last} {commit}^ -- '{file}'").splitlines():
                author_commit = line.split()[0].lstrip("^")
                total += 1
                old += git(library, f"merge-base --is-ancestor {author_commit} {base} && echo yes") == "yes"
    return old / total if total else 0


def find(library):
    found = []
    for commit in later_commits(library):
        title = git(library, f"log -1 --format=%s {commit}")
        result, code = check(library, commit)
        code = [f for f in code if not f.startswith("cmd/")]
        if not code or re.match(r"(feat|docs|chore|perf|refactor|test)\b", title):
            continue
        if result == "present" or (result == "present just before the fix" and share_of_old_lines(library, commit, code) >= 0.8):
            found.append(commit[:7])
            print(" ", commit[:7], title, flush=True)
    recorded = {fix["commit"] for fix in fixes(library)}
    print(library, len(found), "fixes. Not in data:", sorted(set(found) - recorded), "Only in data:", sorted(recorded - set(found)), flush=True)


if __name__ == "__main__":
    for name in sys.argv[1:] or LIBRARIES:
        find(name)
