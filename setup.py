"""setup.py: clone the three libraries and check that the old versions pass their own tests."""
import shutil
import sys

from common import LIBRARIES, WORK, git, repo, sh, snapshot


def clone(library, info):
    target = repo(library)
    if target.exists():
        return
    target.parent.mkdir(parents=True, exist_ok=True)
    source = WORK / "repos" / f"{library}-full" if "folder" in info else target
    if not source.exists():
        print("clone", info["url"], flush=True)
        if sh(f"git clone -q {info['url']} '{source}'", timeout=1800).returncode:
            sys.exit(f"cannot clone {info['url']}")
    if "folder" in info:
        # x402 holds several languages. Keep the history of its Go folder only. This gives the same commit ids each time.
        sh(f"git checkout -q {info['upstream']}", source)
        split = sh(f"git subtree split -q --prefix={info['folder']}", source, 1800).stdout.split()[-1]
        sh(f"git branch -f split {split}", source)
        sh(f"git clone -q --single-branch -b split '{source}' '{target}'", timeout=1800)
        shutil.rmtree(source)


for library, info in LIBRARIES.items():
    clone(library, info)
    if git(library, f"cat-file -t {info['newest']}") != "commit":
        sys.exit(f"{library}: commit {info['newest']} is missing")
    old = snapshot(library)
    sh("go mod download", old)
    result = sh("go test -count=1 ./...", old, 1200)
    print(library, info["date"], info["snapshot"][:7], "own tests pass" if result.returncode == 0 else result.stdout[-800:], flush=True)
