"""Prepare one sealed copy of an old version: the source, the Go modules it needs and a warm build cache."""
import glob
import os
import shutil
import subprocess
import tempfile
from pathlib import Path

from common import WORK, sh, snapshot

RUNS = Path("/private/var/tmp/payment-bugs")
SYSTEM_PROMPT = "You are a careful payments engineer who reviews code. You can use Bash. Work only in the current folder."


def go_env(folder):
    """Go settings that never reach the network."""
    return {
        "GOPROXY": "off", "GOFLAGS": "-mod=mod", "GONOSUMDB": "*", "GOTOOLCHAIN": "local", "GOENV": "off",
        "GOPATH": f"{folder}/gopath", "GOMODCACHE": f"{folder}/mod", "GOCACHE": f"{folder}/cache",
        "GIT_CONFIG_GLOBAL": "/dev/null",
    }


def modules(library):
    """Only the modules that this old version needs, so that the cache does not show a newer version."""
    folder = WORK / "modules" / library
    if not (folder / "done").exists():
        folder.mkdir(parents=True, exist_ok=True)
        env = {**os.environ, **go_env(folder), "GOPROXY": "https://proxy.golang.org"}
        result = sh("go mod download && go vet ./... ; go test -count=1 ./...", snapshot(library), 1800, env)
        if result.returncode:
            raise RuntimeError(result.stdout[-800:])
        (folder / "done").touch()
    return folder


def create(library):
    """A new run folder with src, mod and cache. It has no git history."""
    RUNS.mkdir(parents=True, exist_ok=True)
    cached = modules(library)
    folder = tempfile.mkdtemp(prefix="run", dir=RUNS)
    for source, name in ((snapshot(library), "src"), (cached / "mod", "mod"), (cached / "cache", "cache")):
        subprocess.run(["cp", "-Rc", str(source), f"{folder}/{name}"], check=True)
    return folder


def collect(folder):
    """The finding files that the model wrote."""
    files = sorted(glob.glob(f"{folder}/src/**/finding_*_test.go", recursive=True))
    return {os.path.relpath(f, f"{folder}/src"): Path(f).read_text() for f in files}


def remove(folder):
    subprocess.run(["chmod", "-R", "u+w", folder])
    shutil.rmtree(folder, ignore_errors=True)


def save(name, findings):
    """Write the findings to runs/NAME, ready for grade.py."""
    target = Path(__file__).resolve().parent / "runs" / name
    for path, body in findings.items():
        (target / path).parent.mkdir(parents=True, exist_ok=True)
        (target / path).write_text(body)
    return target
