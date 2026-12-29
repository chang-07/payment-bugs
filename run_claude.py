"""run_claude.py MODEL PASS LIBRARY...: one sealed search per library with Claude Code (macOS).

Example: python3 run_claude.py claude-sonnet-5-5 1 ach imagecashletter x402
The model has Bash only. The sandbox blocks the network and hides /Users and the other runs.
"""
import glob
import json
import os
import subprocess
import sys

from common import ROOT
from sandbox import RUNS, SYSTEM_PROMPT, collect, create, go_env, remove, save


def hidden_folders():
    """Home folders, the other runs and temporary files. Claude Code itself needs its own folder in /private/tmp."""
    own = f"/private/tmp/claude-{os.getuid()}"
    others = [f for f in glob.glob("/private/tmp/*") if f != own]
    return ["/Users", str(RUNS)] + glob.glob(f"{own}/-Users-*") + others


def settings(folder):
    return {"sandbox": {
        "enabled": True, "failIfUnavailable": True, "autoAllowBashIfSandboxed": True, "allowUnsandboxedCommands": False,
        "network": {"allowedDomains": [], "allowLocalBinding": True},
        "filesystem": {"denyRead": hidden_folders(), "allowRead": [folder], "allowWrite": [folder]},
    }}


def run(model, number, library):
    folder = create(library)
    try:
        env = {k: v for k, v in os.environ.items() if not k.startswith(("CLAUDE", "AI_AGENT"))}
        if "CLAUDE_CONFIG_DIR" in os.environ:
            env["CLAUDE_CONFIG_DIR"] = os.environ["CLAUDE_CONFIG_DIR"]
        result = subprocess.run(
            ["claude", "-p", "--model", model, "--effort", "high", "--tools", "Bash", "--allowedTools", "Bash",
             "--system-prompt", SYSTEM_PROMPT, "--strict-mcp-config", "--setting-sources", "",
             "--settings", json.dumps(settings(folder)), "--output-format", "stream-json", "--verbose", "--no-session-persistence"],
            input=(ROOT / "prompt.md").read_text(), capture_output=True, text=True, cwd=f"{folder}/src",
            env={**env, **go_env(folder)}, timeout=7200)
        events = [json.loads(line) for line in result.stdout.splitlines() if line.startswith("{")]
        final = next((e for e in events if e.get("type") == "result"), None)
        if not final or final.get("is_error"):
            print(library, model, number, "ERROR", str(final or result.stderr)[:300], flush=True)
            return
        findings = collect(folder)
        target = save(f"{library}.{model.split('-')[1]}.{number}", findings)
        print(library, model, number, len(findings), "findings", f"${final['total_cost_usd']:.2f}", target,
              "models:", ", ".join(final.get("modelUsage") or {}), flush=True)
    finally:
        remove(folder)


if __name__ == "__main__":
    for name in sys.argv[3:]:
        run(sys.argv[1], sys.argv[2], name)
