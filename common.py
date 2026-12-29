"""Shared helpers: library metadata, one source tree per version, and running one Go test."""
import json
import os
import re
import shutil
import subprocess
import threading
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parent
WORK = ROOT / "work"
LIBRARIES = json.loads((ROOT / "data" / "libraries.json").read_text())

_tree_lock = threading.Lock()
_package_locks = defaultdict(threading.Lock)


def sh(command, cwd=None, timeout=600, env=None):
    """Run a shell command. A timeout is returned as a failure, not raised."""
    try:
        return subprocess.run(command, shell=True, cwd=cwd, env=env, timeout=timeout,
                              capture_output=True, text=True, errors="replace")
    except subprocess.TimeoutExpired:
        return subprocess.CompletedProcess(command, 124, "", "timeout")


def repo(library):
    return WORK / "repos" / library


def git(library, args):
    return sh(f"git -C '{repo(library)}' {args}").stdout.strip()


def fixes(library):
    """Every later fix whose bug is in the old version. kept=True means it is one of the 88."""
    return json.loads((ROOT / "data" / f"{library}.json").read_text())


def export(library, commit, target):
    """Write the files of one commit, without git history."""
    shutil.rmtree(target, ignore_errors=True)
    target.mkdir(parents=True)
    result = sh(f"git -C '{repo(library)}' archive {commit} | tar -x -C '{target}'")
    if result.returncode or not any(target.iterdir()):
        raise RuntimeError(f"cannot export {library} {commit}: {result.stderr}")


def tree(library, commit):
    """The source of one version. Created once, then reused."""
    path = WORK / "versions" / library / commit
    with _tree_lock:
        if not path.exists():
            export(library, commit, path)
    return path


def snapshot(library):
    """The old version that the models saw."""
    return tree(library, LIBRARIES[library]["snapshot"])


def later_commits(library):
    """The Go commits after the snapshot, oldest first."""
    info = LIBRARIES[library]
    return git(library, f"log --reverse --first-parent --format=%H {info['snapshot']}..{info['newest']} -- '*.go'").split()


def run_finding(version, path, body, siblings=None):
    """Run one finding on one version: 'pass', 'fail', 'no compile', 'no test' or 'no folder'.

    siblings: the other findings of the same run, for a test that uses a helper from another file.
    """
    file = Path(version) / path
    if not file.parent.is_dir():
        return "no folder"
    names = re.findall(r"^func (Test\w+)\(", body, re.M)
    if not names:
        return "no test"
    with _package_locks[str(file.parent)]:
        written = [file]
        file.write_text(body)
        for other, text in (siblings or {}).items():
            if other != path and Path(other).parent == Path(path).parent:
                (Path(version) / other).write_text(text)
                written.append(Path(version) / other)
        package = os.path.dirname(path)
        result = sh(f"go test -count=1 -timeout 120s -run '^({'|'.join(names)})$' ./{package}", version, 300)
        for item in written:
            item.unlink()
    output = result.stdout + result.stderr
    if "no tests to run" in output:
        return "no test"
    if "build failed" in output or "setup failed" in output:
        return "no compile"
    return "pass" if result.returncode == 0 else "fail"
