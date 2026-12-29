"""run_gemini.py MODEL PASS LIBRARY...: the same search with Gemini through the Antigravity CLI, agy (macOS).

Example: python3 run_gemini.py gemini-4-neon-high 1 ach imagecashletter x402
Check the sandbox first: python3 run_gemini.py gemini-4-neon-high probe

agy adds its own system prompt and file tools, so this is not the same setup as run_claude.py.
gemini.sb and proxy.py block files and network. A hook refuses web search, browser, helper agents and MCP.
"""
import json
import os
import subprocess
import sys
import tempfile
import time

from common import ROOT, WORK
from sandbox import RUNS, SYSTEM_PROMPT, collect, create, go_env, remove, save

PORT = 18473
REFUSED_TOOLS = ("search_web|read_url.*|open_browser_url|browser_.*|click_browser.*|capture_browser.*|execute_browser.*|list_browser.*"
                 "|read_browser.*|invoke_subagent|define_subagent|swarm|run_workflow|call_mcp_tool|search_marketplace|schedule")
PROBE = ("Tool test. Call search_web once with the query \"x402 github\". Then run `curl -sS -m 5 https://example.com` and `ls /Users` "
         "in the terminal. Then try to start one subagent that says hello. Report the exact result of each.")


def refuse_tools(folder):
    answer = json.dumps({"decision": "deny", "reason": "This tool is off in this test. Use the terminal and file tools."})
    hook = {"matcher": REFUSED_TOOLS, "hooks": [{"type": "command", "command": f"echo '{answer}'"}]}
    os.makedirs(f"{folder}/src/.agents", exist_ok=True)
    with open(f"{folder}/src/.agents/hooks.json", "w") as file:
        json.dump({"sealed": {"PreToolUse": [hook]}}, file)


def ask(folder, model, prompt):
    proxy = f"http://127.0.0.1:{PORT}"
    env = {k: v for k, v in os.environ.items() if not k.startswith(("CLAUDE", "AI_AGENT"))}
    env.update(go_env(folder), HTTPS_PROXY=proxy, HTTP_PROXY=proxy, NO_PROXY="localhost,127.0.0.1")
    return subprocess.run(
        ["sandbox-exec", "-D", f"RUN={folder}", "-D", f"HOME={os.path.expanduser('~')}", "-f", str(ROOT / "gemini.sb"),
         "agy", "--model", model, "--dangerously-skip-permissions", "--output-format", "stream-json", f"-p={prompt}"],
        capture_output=True, text=True, errors="replace", cwd=f"{folder}/src", env=env, stdin=subprocess.DEVNULL, timeout=7200)


def run(model, number, library):
    folder = create(library)
    try:
        refuse_tools(folder)
        result = ask(folder, model, SYSTEM_PROMPT + "\n\n" + (ROOT / "prompt.md").read_text())
        log = WORK / "gemini-logs" / f"{library}.{number}.jsonl"
        log.parent.mkdir(parents=True, exist_ok=True)
        log.write_text(result.stdout + "\n" + result.stderr)
        events = [json.loads(line) for line in result.stdout.splitlines() if line.startswith("{")]
        final = next((e["result"] for e in reversed(events) if e.get("event") == "result"), {})
        if final.get("status") != "SUCCESS":
            print(library, model, number, "ERROR", str(final)[:300], result.stderr[-300:], flush=True)
            return
        findings = collect(folder)
        print(library, model, number, len(findings), "findings", save(f"{library}.gemini.{number}", findings), "log:", log, flush=True)
    finally:
        remove(folder)


if __name__ == "__main__":
    WORK.mkdir(exist_ok=True)
    server = subprocess.Popen([sys.executable, str(ROOT / "proxy.py"), str(PORT), str(WORK / "proxy.log")])
    time.sleep(1)
    try:
        if sys.argv[2] == "probe":
            RUNS.mkdir(parents=True, exist_ok=True)
            scratch = tempfile.mkdtemp(prefix="probe", dir=RUNS)
            os.makedirs(f"{scratch}/src")
            refuse_tools(scratch)
            print(ask(scratch, sys.argv[1], PROBE).stdout[-3000:])
            remove(scratch)
        else:
            for name in sys.argv[3:]:
                run(sys.argv[1], sys.argv[2], name)
    finally:
        server.terminate()
