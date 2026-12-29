"""score.py: the tables, from results/runs.csv.  score.py --check: compare work/graded with results/runs.csv."""
import csv
import json
import sys
from collections import defaultdict

from common import LIBRARIES, ROOT, WORK, fixes

runs = list(csv.DictReader((ROOT / "results" / "runs.csv").open()))
total = {library: sum(fix["kept"] for fix in fixes(library)) for library in LIBRARIES}
everything = sum(total.values())

if "--check" in sys.argv:
    wrong = 0
    for run in runs:
        name = f"{run['library']}.{run['model'].split('-')[0 if run['model'].startswith('gemini') else 1]}.{run['pass']}"
        file = WORK / "graded" / f"{name}.json"
        if run["matched_a_fix"] == "0":
            continue  # nothing to grade: no finding of this run matched a fix
        if not file.exists():
            print(name, "not graded yet")
            wrong += 1
        elif json.loads(file.read_text())["found"] != run["found_commits"].split():
            print(name, "DIFFERENT", set(json.loads(file.read_text())["found"]) ^ set(run["found_commits"].split()))
            wrong += 1
    print(len(runs) - wrong, "of", len(runs), "runs give the same result")
    sys.exit(bool(wrong))

models = list(dict.fromkeys(run["model"] for run in runs))
found = defaultdict(set)
print(f"{'model':24}{'passes':16}{'mean':>6}{'of ' + str(everything):>8}" + "".join(f"{library:>18}" for library in LIBRARIES))
for model in models:
    passes, shares = defaultdict(int), []
    for library in LIBRARIES:
        mine = [run for run in runs if run["model"] == model and run["library"] == library]
        shares.append(sum(int(run["known_bugs_found"]) for run in mine) / len(mine) / total[library])
        for run in mine:
            passes[run["pass"]] += int(run["known_bugs_found"])
            found[library].update(run["found_commits"].split())
    mean = sum(passes.values()) / len(passes)
    print(f"{model:24}{str(list(passes.values())):16}{mean:>6.1f}{mean / everything:>8.0%}" + "".join(f"{share:>18.0%}" for share in shares))
print("all runs together:", sum(map(len, found.values())), "of", everything, {library: f"{len(found[library])} of {total[library]}" for library in LIBRARIES})
