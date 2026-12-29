# payment-bugs

Can AI models find real bugs in payment code? This repo has 88 known bugs in three open-source Go libraries, and a script that checks if a model found them. The short version is at [chang.work/payment-bugs](https://chang.work/payment-bugs).

| Model | Known bugs found in 3 passes | Mean, of 88 | ach (45) | imagecashletter (12) | x402 (31) |
|---|---|---|---|---|---|
| Gemini 4 Neon* | 25, 26, 27 | 26.0 (30%) | 34% | 53% | 14% |
| Claude Fable 5.2 | 24, 21, 25 | 23.3 (27%) | 28% | 58% | 12% |
| Claude Sonnet 5.5 | 15, 18, 19 | 17.3 (20%) | 19% | 56% | 6% |
| Claude Opus 5.5 | 16, 15, 14 | 15.0 (17%) | 19% | 42% | 5% |
| Claude Haiku 5.5 | 13, 9, 9 | 10.3 (12%) | 11% | 42% | 1% |

All 45 runs together found 40 of the 88. *Gemini ran in the Antigravity CLI and the others in Claude Code, so this is not a clean comparison of the models.

## How it works

1. **Old version.** One commit of [ach](https://github.com/moov-io/ach) (1 November 2026), [imagecashletter](https://github.com/moov-io/imagecashletter) (1 May 2026) and the Go code of [x402](https://github.com/x402-foundation/x402) (1 October 2026). All their own tests pass.
2. **Bug list.** `find_bugs.py` takes every later fix and runs its new tests on the old version. If they fail there and pass at the fix, the bug was already present. The list has 109 fixes.
3. **Payment bugs only.** A fix stays if the old code gave a wrong amount, recipient, account, signature, accept/reject decision or settlement status, or lost payment data. 88 stay. The other 21 are in `data/` too, each with the reason.
4. **Search.** The model gets the old code and a terminal, with no network, git history or hints ([prompt.md](prompt.md)). It writes one failing Go test for each bug, 25 at most.
5. **Grade.** `grade.py` runs each test on the old version, then on the later versions. A bug counts if the test fails on the old version and one of the 88 fixes makes it pass. Two tests for one fix count once. No AI model takes part in this step.

## Check the scores

You need Python 3.9+, Go and git. No model is called.

```
python3 setup.py                  # clones the libraries into work/
python3 score.py                  # the table, from results/runs.csv
python3 grade.py findings/imagecashletter.*   # grade some of the published findings again
python3 grade.py findings/*       # all of them, about 30 minutes on an 18-core Mac
python3 score.py --check          # compares your grades with results/runs.csv
python3 find_bugs.py              # builds the bug list again from the libraries' history
```

## Test a model

The runners need macOS, because the sandboxes use its Seatbelt.

```
python3 run_claude.py claude-sonnet-5-5 1 ach imagecashletter x402
python3 run_gemini.py gemini-4-neon-high 1 ach imagecashletter x402
python3 grade.py runs/ach.sonnet.1
```

For another tool, put the finding files in `runs/LIBRARY.MODEL.PASS/`, with the same paths as in the library, and run `grade.py`.

## Files

| Path | What |
|---|---|
| `data/*.json` | The 109 fixes with links, and which ones count |
| `results/runs.csv` | The 45 runs: what each one reported and found, with the price and time |
| `results/hint_test.csv` | The test that named the buggy file |
| `results/blind_check.csv` | The second opinion on 28 fixes |
| `findings/` | The 384 model tests that match a public fix |

**Not published:** 279 of the 663 tests. 278 still fail on the newest version, and 1 did not show a bug. Some of the 278 are wrong and some are real bugs that nobody has fixed, so they stay private until somebody has checked them.

## More effort on x402

Sonnet, Opus and Haiku each did one more search on x402, and then we told them to continue three times.

| Known bugs found, of 31 | First stop | After 3 more tries |
|---|---|---|
| Sonnet 5.5 | 2 | 3 |
| Opus 5.5 | 0 | 2 |
| Haiku 5.5 | 0 | 1 |

## Naming the file

An early test gave Opus and Haiku the name of the buggy file. This table compares it with the main runs on the same 10 bugs ([hint_test.csv](results/hint_test.csv)).

| Bugs found, of 10 | Whole library, mean of 3 passes | File named, 1 try |
|---|---|---|
| Opus 5.5 | 4.3 | 8 |
| Haiku 5.5 | 4.0 | 7 |

The two setups are not the same. The early test did not block the network, did not set the effort to high, and had one try for each bug. It also had an 11th bug from another library, which neither model found. One of the 10 is [ach#2003](https://github.com/moov-io/ach/pull/2003), which is not in the list of 88 (see Limits).

## Limits

- **Claude applied the rule in step 3.** A second Claude agent judged 28 of the fixes without seeing the first decisions. It agreed on 24: all 8 removed ones and 16 of the 20 that count. A person read short descriptions of 10 fixes that count and agreed with all 10. If 20% of the full list is wrong, the best score is about 37%.
- **For ach and imagecashletter, the first model results were known when the rule was applied.** For x402 the list was made before any run.
- **The 88 are a minimum.** They are only the bugs that somebody fixed later, with a test that runs on the old code.
- **Two ach fixes are missing from the list.** `find_bugs.py` finds 111 fixes, not 109. It also finds [ach#2003](https://github.com/moov-io/ach/pull/2003) and [ach#2004](https://github.com/moov-io/ach/pull/2004), which are both real payment bugs. The original list left them out, and we don't know why. 14 of the 15 passes found the first one, and one Gemini pass found the second. With them, the scores are 30%, 27%, 20%, 18% and 12% of 90. The list stays at 88 so that it matches the published results.
- **Three passes are few.** Gemini and Fable are too close to rank, and so are Sonnet and Opus.
- **Some x402 bugs need knowledge of the protocol.** The second agent called 4 of the 7 that it judged hard to find from the code, and 1 not possible.
- **The models can remember some fixes from training.** We did not check the training dates.
- **The grader changed once.** The first version tested open claims only on the newest version, where unrelated changes can break a correct test. The step with single fixes was added after the Opus, Sonnet and Haiku runs, and all the runs were graded with it.
- **These scripts are a cleaned version** of the ones that did the original runs. They give the same grades for all the published findings.

Claude Code wrote most of this code.
