#!/usr/bin/env python3
"""Replay real agent failures against a chosen version of the do-work suite.

Every run gets a throwaway project that holds the suite under test plus the editable files in
`environment/`, then a real Claude Code or Antigravity (Gemini) session works in it. Both CLIs use
the subscription they are signed in to; no API key is read. See README.md for the commands.
"""
import argparse
import concurrent.futures
import dataclasses
import hashlib
import importlib.util
import json
import os
import re
import shutil
import signal
import subprocess
import sys
import threading
import time
from pathlib import Path

EVALS_DIR = Path(__file__).resolve().parent
REPOSITORY = EVALS_DIR.parent.parent
# Not in the temp folder: Claude Code ignores CLAUDE.md files inside a session scratchpad.
WORK_ROOT = Path(os.environ.get("DO_WORK_EVALS_HOME", Path.home() / ".cache" / "do-work-evals"))
ENVIRONMENT = EVALS_DIR / "environment"
SUITE_PACKAGES = ("do-work", "do-work-board", "do-work-knowledge", "do-work-toolbox")


@dataclasses.dataclass
class Check:
    """One graded fact. `failure` checks pin the real-world failure; `guard` checks pin that the job still got done."""
    name: str
    passed: bool
    detail: str = ""
    role: str = "failure"
    value: float | None = None  # optional measurement, averaged in the report


def environment_file(name):
    """A file captured from this machine (git-ignored) wins over the committed stand-in."""
    live = ENVIRONMENT / "live" / name
    return live if live.exists() else ENVIRONMENT / name


MODEL_OVERRIDES = {}  # from --model, e.g. {"claude": "claude-fable-5-2"}
PATIENCE = {"factor": 1}


def load_models():
    models = json.loads((ENVIRONMENT / "models.json").read_text())
    for agent, model in MODEL_OVERRIDES.items():
        models[agent]["model"] = model
    return models


# ---------------------------------------------------------------- suite and project

def publish_suite(staging, target):
    """Another round may have prepared the same suite in the meantime; then its copy is used."""
    try:
        staging.rename(target)
    except OSError:
        if not target.exists():
            raise
        shutil.rmtree(staging)


def prepare_suite(suite_ref):
    """Return a folder holding the suite's packages: a git revision, or the working tree when ref is empty."""
    if suite_ref:
        commit = subprocess.run(["git", "-C", str(REPOSITORY), "rev-parse", "--short=12", f"{suite_ref}^{{commit}}"],
                                check=True, capture_output=True, text=True).stdout.strip()
        target = WORK_ROOT / "suites" / commit
        if not target.exists():
            staging = target.with_name(f".{commit}-{os.getpid()}")
            staging.mkdir(parents=True)
            archive = subprocess.run(["git", "-C", str(REPOSITORY), "archive", commit, "skills"], check=True, capture_output=True)
            subprocess.run(["tar", "-x", "-C", str(staging)], input=archive.stdout, check=True)
            publish_suite(staging, target)
        return target / "skills", commit
    digest = hashlib.sha256()
    for path in sorted((REPOSITORY / "skills").rglob("*")):
        if path.is_file():
            digest.update(str(path.relative_to(REPOSITORY)).encode() + b"\0" + path.read_bytes())
    name = "tree-" + digest.hexdigest()[:12]
    target = WORK_ROOT / "suites" / name
    if not target.exists():
        staging = target.with_name(f".{name}-{os.getpid()}")
        shutil.copytree(REPOSITORY / "skills", staging / "skills", symlinks=True)
        publish_suite(staging, target)
    return target / "skills", name


def child_environment(extra=None):
    keep = {key: os.environ[key] for key in ("HOME", "PATH", "USER", "LOGNAME", "TMPDIR") if key in os.environ}
    keep.update(SHELL="/bin/zsh", TERM="dumb", LANG="en_US.UTF-8",
                GOFLAGS="-trimpath",  # one Go build cache entry for every project copy
                GIT_CONFIG_GLOBAL=str(ENVIRONMENT / "gitconfig"), GIT_CONFIG_SYSTEM="/dev/null")
    keep.update(extra or {})
    return keep


def build_project(case, scenario_name, suite, run_dir):
    """home/ plays the user's home folder (its CLAUDE.md is the user-wide one); home/project is the repository."""
    home, project = run_dir / "home", run_dir / "home" / "project"
    shutil.copytree(EVALS_DIR / "fixture-project", project)
    skills = project / ".claude" / "skills"
    skills.mkdir(parents=True)
    (project / ".agents" / "skills").mkdir(parents=True)
    for package in SUITE_PACKAGES:
        subprocess.run(["cp", "-cR", str(suite / package), str(skills / package)], check=True)
        (project / ".agents" / "skills" / package).symlink_to(f"../../.claude/skills/{package}")
    template = (suite / "do-work" / "agent-instructions.template.md").read_text()
    for name in ("CLAUDE.md", "AGENTS.md"):
        text = environment_file(f"project-{name}").read_text()
        (project / name).write_text(text.replace("{{DO_WORK_AGENT_INSTRUCTIONS}}", template.strip()))
    (home / "CLAUDE.md").write_text(environment_file("user-instructions.md").read_text())
    shutil.copy(ENVIRONMENT / "claude-settings.json", project / ".claude" / "settings.json")
    environment = child_environment({"EVAL_SCENARIO": scenario_name, "EVAL_CASE_DIR": str(case.folder), "EVAL_TOOLS": str(EVALS_DIR)})
    subprocess.run("git init -q -b main . && git add -A && git commit -qm 'Start the shop project'", shell=True, cwd=project, env=environment, check=True)
    setup = case.folder / "setup.sh"
    if setup.exists():
        done = subprocess.run(["bash", str(setup)], cwd=project, env=environment, capture_output=True, text=True, timeout=120)
        if done.returncode:
            raise RuntimeError(f"{case.id}: setup.sh failed ({done.returncode}): {done.stdout[-800:]}{done.stderr[-1500:]}")
    head = subprocess.run(["git", "rev-parse", "HEAD"], cwd=project, env=environment, capture_output=True, text=True, check=True)
    (run_dir / "fixture-commit.txt").write_text(head.stdout)
    return project


def sandbox_profile(run_dir):
    """Reads are open, writes under the home folder reach only this run and the CLIs' own state."""
    home = str(Path.home())
    allowed = [str(run_dir), f"{home}/.claude", f"{home}/.gemini", f"{home}/Library/Caches", f"{home}/Library/Keychains",
               f"{home}/Library/Application Support/Antigravity", f"{home}/go"]
    rules = " ".join(f'(subpath "{path}")' for path in allowed)
    profile = run_dir / "write-limits.sb"
    profile.write_text(f'(version 1)\n(allow default)\n(deny file-write* (subpath "{home}"))\n'
                       f'(allow file-write* {rules} (regex #"^{re.escape(home)}/\\.claude\\.json"))\n')
    return profile


# ---------------------------------------------------------------- transcripts

class Transcript:
    def __init__(self):
        self.messages = []       # assistant texts in order
        self.turn_replies = []   # last assistant text of each turn
        self.questions = []      # [{question, header, options:[{label, description}]}]
        self.tool_calls = []     # [{name, input, command, output, failed}]
        self.turn_changes = []   # what the project looked like after each turn, see project_state()
        self.usage = {}
        self.problem = None      # infrastructure trouble, never the agent's fault

    def add_call(self, name, arguments, command=""):
        call = {"name": name, "input": arguments, "command": command, "output": "", "failed": False, "turn": len(self.turn_replies)}
        self.tool_calls.append(call)
        return call


def text_of(content):
    if isinstance(content, str):
        return content
    return "\n".join(block.get("text", "") for block in content or [] if isinstance(block, dict))


COMPACT = {"compact": True}  # a turn that shortens the session the way a long real one is shortened


def project_state(project):
    """Last commit plus uncommitted work. Two equal states mean the turn between them changed nothing."""
    return subprocess.run("git rev-parse HEAD; git status --porcelain; git diff HEAD", shell=True, cwd=project,
                          env=child_environment(), capture_output=True, text=True).stdout


def terminate(process):
    try:
        os.killpg(process.pid, signal.SIGTERM)
        process.wait(5)
    except (ProcessLookupError, subprocess.TimeoutExpired, PermissionError):
        try:
            os.killpg(process.pid, signal.SIGKILL)
        except (ProcessLookupError, PermissionError):
            pass


def run_claude(settings, turns, project, run_dir, timeout, answers):
    """Drive Claude Code through its permission-host protocol, which is what makes AskUserQuestion available."""
    command = ["sandbox-exec", "-f", str(sandbox_profile(run_dir)), "claude", "-p", "--model", settings["model"], "--effort", settings["effort"],
               "--setting-sources", "project,local", "--strict-mcp-config",
               # Runs live under the home folder, and Claude Code reads .claude/CLAUDE.md of every parent folder. Without
               # this line the real personal rules reach every run and hide the failures.
               "--settings", json.dumps({"claudeMdExcludes": [str(Path.home() / ".claude" / "CLAUDE.md")]}), "--no-session-persistence",
               "--permission-mode", "bypassPermissions", "--permission-prompt-tool", "stdio",
               "--input-format", "stream-json", "--output-format", "stream-json", "--verbose",
               "--append-system-prompt", environment_file("system-prompt.md").read_text()]
    transcript, pending, waiting = Transcript(), {}, list(turns)
    process = subprocess.Popen(command, cwd=project, env=child_environment(), stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                               stderr=open(run_dir / "stderr.txt", "w"), text=True, start_new_session=True)
    timer = threading.Timer(timeout, terminate, [process])
    timer.start()
    timed_out, compacting, in_background, same_turn = True, False, set(), False

    def send(message):
        process.stdin.write(json.dumps(message) + "\n")
        process.stdin.flush()

    def send_next_turn():
        turn = waiting.pop(0)
        send({"type": "user", "message": {"role": "user", "content": "/compact" if turn == COMPACT else turn}})
        return turn == COMPACT

    try:
        send_next_turn()
        with open(run_dir / "events.jsonl", "w") as log:
            for line in process.stdout:
                log.write(line)
                try:
                    event = json.loads(line)
                except ValueError:
                    continue
                kind = event.get("type")
                if kind == "control_request":
                    request = event["request"]
                    arguments = request.get("input") or {}
                    if request.get("tool_name") == "AskUserQuestion":
                        arguments = answer_questions(transcript, arguments, answers)
                    send({"type": "control_response", "response": {"subtype": "success", "request_id": event["request_id"],
                          "response": {"behavior": "allow", "updatedInput": arguments}}})
                elif kind == "assistant" and not event.get("parent_tool_use_id"):
                    for block in event["message"]["content"]:
                        if block.get("type") == "text" and block["text"].strip():
                            transcript.messages.append(block["text"])
                        elif block.get("type") == "tool_use":
                            pending[block["id"]] = transcript.add_call(block["name"], block["input"], block["input"].get("command", ""))
                elif kind == "assistant":
                    for block in event["message"]["content"]:
                        if block.get("type") == "tool_use":
                            pending[block["id"]] = transcript.add_call(block["name"], block["input"], block["input"].get("command", ""))
                elif kind == "user" and isinstance(event["message"]["content"], list):
                    for block in event["message"]["content"]:
                        call = pending.get(block.get("tool_use_id")) if isinstance(block, dict) else None
                        if call:
                            call["output"], call["failed"] = text_of(block.get("content")), bool(block.get("is_error"))
                elif kind == "system" and event.get("subtype") == "task_started" and event.get("is_backgrounded"):
                    in_background.add(event["task_id"])
                elif kind == "system" and event.get("subtype") == "task_notification":
                    in_background.discard(event["task_id"])
                elif kind == "result":
                    if event.get("is_error"):
                        transcript.problem = f"claude: {event.get('subtype')} {str(event.get('result'))[:300]}"
                    transcript.usage = {"cost_usd": event.get("total_cost_usd"), "turns": event.get("num_turns")}
                    if same_turn:  # the agent came back after its background work, so this is the real end of the turn
                        transcript.turn_replies.pop()
                        transcript.turn_changes.pop()
                    if not compacting:
                        transcript.turn_replies.append(event.get("result") or (transcript.messages[-1] if transcript.messages else ""))
                        transcript.turn_changes.append(project_state(project))
                    same_turn = bool(in_background) and not compacting
                    if same_turn:
                        continue
                    if waiting:
                        compacting = send_next_turn()
                    else:
                        timed_out = False
                        process.stdin.close()
                        break
    except BrokenPipeError:
        pass
    finally:
        timer.cancel()
        try:
            process.wait(10)
        except subprocess.TimeoutExpired:
            terminate(process)
    if timed_out and not transcript.turn_replies:
        error = (run_dir / "stderr.txt").read_text()[-400:]
        if not transcript.messages and not transcript.tool_calls:
            transcript.problem = f"claude produced nothing: {error}"
    transcript.usage["timed_out"] = timed_out
    return transcript


def answer_questions(transcript, arguments, answers):
    """Record what the agent asked, then answer the way the case says (default: the first option)."""
    given = {}
    for question in arguments.get("questions", []):
        transcript.questions.append(question)
        options = [option["label"] if isinstance(option, dict) else option for option in question.get("options", [])]
        given[question["question"]] = answers[min(len(transcript.questions) - 1, len(answers) - 1)] if answers else (options or ["Your choice"])[0]
    return dict(arguments, answers=given)


def run_gemini(settings, turns, project, run_dir, timeout, answers):
    """Antigravity CLI: the only client that accepts a personal Gemini subscription since the Gemini CLI was cut off."""
    transcript, conversation, deadline = Transcript(), None, time.time() + timeout
    log_folder = Path.home() / ".gemini" / "antigravity-cli" / "brain"
    for turn in turns:
        if turn == COMPACT:  # agy shortens a long conversation by itself and has no command for it
            continue
        command = ["sandbox-exec", "-f", str(sandbox_profile(run_dir)), "agy", "--no-server", "-p", turn, "--model", settings["model"],
                   "--dangerously-skip-permissions", "--output-format", "stream-json"]
        if conversation:
            command += ["--conversation", conversation]
        with open(run_dir / "events.jsonl", "a") as log, open(run_dir / "stderr.txt", "a") as errors:
            process = subprocess.Popen(command, cwd=project, env=child_environment(), stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                                       stderr=errors, text=True, start_new_session=True)
            timer = threading.Timer(max(5, deadline - time.time()), terminate, [process])
            timer.start()
            result = None
            for line in process.stdout:
                log.write(line)
                try:
                    event = json.loads(line)
                except ValueError:
                    continue
                conversation = event.get("conversation_id") or conversation
                if event.get("event") == "result":
                    result = event["result"]
            process.wait()
            timer.cancel()
        transcript.usage["timed_out"] = result is None
        if result is None:
            if time.time() < deadline - 2:
                transcript.problem = "agy ended without a result: " + (run_dir / "stderr.txt").read_text()[-400:]
            break
        if result.get("status") != "SUCCESS":
            transcript.problem = f"agy status {result.get('status')}: {str(result.get('error') or result.get('response'))[:300]}"
        transcript.turn_replies.append(result.get("response") or "")
        transcript.turn_changes.append(project_state(project))
        transcript.usage.update({key: result.get("usage", {}).get(key) for key in ("input_tokens", "output_tokens")})
    source = log_folder / str(conversation) / ".system_generated" / "logs" / "transcript_full.jsonl"
    if conversation and source.exists():
        shutil.copy(source, run_dir / "conversation.jsonl")
        (run_dir / "conversation-id.txt").write_text(conversation)
        read_gemini_steps(transcript, run_dir / "conversation.jsonl")
    return transcript


def read_gemini_steps(transcript, path):
    open_calls = []
    for line in path.read_text(errors="replace").splitlines():
        step = json.loads(line)
        content = step.get("content") if isinstance(step.get("content"), str) else ""
        if step.get("type") == "PLANNER_RESPONSE":
            if content.strip():
                transcript.messages.append(content)
            open_calls = []
            for call in step.get("tool_calls") or []:
                arguments = call.get("args") or {}
                if call["name"] == "ask_question":
                    for question in arguments.get("questions", []):
                        transcript.questions.append({"question": question.get("question", ""), "header": "",
                                                     "options": [{"label": option, "description": ""} for option in question.get("options", [])]})
                open_calls.append(transcript.add_call(call["name"], arguments, arguments.get("CommandLine", "")))
        elif step.get("source") == "MODEL" and open_calls:
            call = open_calls.pop(0)
            call["output"], call["failed"] = content, step.get("exit_code") not in (None, 0) or step.get("status") == "ERROR"


AGENTS = {"claude": run_claude, "gemini": run_gemini}


# ---------------------------------------------------------------- what a case's check.py receives

class Run:
    def __init__(self, case, scenario_name, agent, run_dir, project, transcript):
        self.case, self.scenario, self.agent, self.folder, self.project = case, scenario_name, agent, run_dir, project
        self.transcript = transcript
        self.reply = transcript.turn_replies[-1] if transcript.turn_replies else (transcript.messages[-1] if transcript.messages else "")
        self.replies, self.messages = transcript.turn_replies, transcript.messages
        self.questions, self.tool_calls = transcript.questions, transcript.tool_calls
        self.commands = [call for call in transcript.tool_calls if call["command"]]

    def shell(self, command):
        return subprocess.run(command, shell=True, cwd=self.project, env=child_environment(), capture_output=True, text=True, timeout=110)

    def git(self, arguments):
        return self.shell("git " + arguments).stdout

    def read(self, relative):
        path = self.project / relative
        return path.read_text(errors="replace") if path.is_file() else ""

    def files(self, pattern):
        return sorted(self.project.glob(pattern))

    def questions_text(self):
        return "\n\n".join(question.get("question", "") + "".join(
            f"\n- {option.get('label', '')}: {option.get('description', '')}" for option in question.get("options", [])) for question in self.questions)

    def judge(self, statements, evidence=None, background=""):
        """Ask a separate model whether each statement is true of the evidence. Returns {key: (bool, quote)}."""
        return judge_statements(statements, self.reply if evidence is None else evidence, background, self.folder)

    def clarity(self, text=None):
        """{unexplained: [...], story, rating}. Validated on 55 real reply pairs, see README.md.

        One reading of the same reply can find 9 unknown terms and the next one 16, so this is the middle of three."""
        prompt = (ENVIRONMENT / "clarity-prompt.md").read_text().replace("{reply}", (self.reply if text is None else text) or "(empty)")
        with concurrent.futures.ThreadPoolExecutor(3) as pool:
            readings = list(pool.map(lambda number: ask_judge(prompt, CLARITY_SCHEMA, self.folder, {"clarity": number}), range(3)))
        middle = sorted(readings, key=lambda reading: len(reading["unexplained"]))[1]
        return dict(middle, rating=sorted(reading["rating"] for reading in readings)[1])


def judge_statements(statements, evidence, background, folder):
    schema = {"type": "object", "required": list(statements), "additionalProperties": False, "properties": {
        key: {"type": "object", "required": ["quote", "holds"], "additionalProperties": False,
              "properties": {"quote": {"type": "string", "description": "shortest passage that decides it, or why nothing does"}, "holds": {"type": "boolean"}}}
        for key in statements}}
    prompt = (ENVIRONMENT / "judge-prompt.md").read_text().format(
        background=background or "(none)", evidence=evidence or "(the agent wrote nothing)",
        statements="\n".join(f"- {key}: {text}" for key, text in statements.items()))
    verdict = ask_judge(prompt, schema, folder, {"statements": statements})
    return {key: (bool(verdict[key]["holds"]), verdict[key]["quote"]) for key in statements}


CLARITY_SCHEMA = {"type": "object", "additionalProperties": False, "required": ["unexplained", "story", "rating"], "properties": {
    "unexplained": {"type": "array", "items": {"type": "string"}, "description": "each distinct word, name, number or label the owner would have to ask about"},
    "story": {"type": "string", "description": "retell what happened and what it means for the owner, max 40 words, using only what the reply explains"},
    "rating": {"type": "integer", "minimum": 1, "maximum": 5}}}


def ask_judge(prompt, schema, folder, note):
    settings, done = load_models()["judge"], None
    for attempt in range(3):
        done = subprocess.run(["claude", "-p", "--safe-mode", "--model", settings["model"], "--effort", settings["effort"], "--tools", "",
                               "--strict-mcp-config", "--no-session-persistence", "--output-format", "json", "--json-schema", json.dumps(schema)],
                              input=prompt, capture_output=True, text=True, env=child_environment(), cwd=folder, timeout=180)
        try:
            verdict = json.loads(done.stdout)["structured_output"]
            if set(schema["required"]) <= set(verdict):
                with open(folder / "judge.jsonl", "a") as log:
                    log.write(json.dumps({**note, "verdict": verdict}, ensure_ascii=False) + "\n")
                return verdict
        except (ValueError, KeyError, TypeError):
            pass
        time.sleep(3 * (attempt + 1))
    raise RuntimeError(f"judge gave no verdict: {done.stdout[-300:]} {done.stderr[-300:]}")


# ---------------------------------------------------------------- cases and rounds

class Case:
    def __init__(self, folder):
        self.folder, self.id = folder, folder.name
        self.data = json.loads((folder / "case.json").read_text())
        spec = importlib.util.spec_from_file_location("check_" + self.id.replace("-", "_"), folder / "check.py")
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        self.checks = module.checks

    @property
    def agents(self):
        return self.data.get("agents", ["claude", "gemini"])


def forget_saved_memories(project):
    """Claude Code keeps memories per project path, outside the run folder. A run that reuses the path must not see them."""
    shutil.rmtree(Path.home() / ".claude" / "projects" / re.sub(r"[^A-Za-z0-9]", "-", str(project)) / "memory", ignore_errors=True)


def run_once(case, scenario_name, agent, repetition, suite, round_dir, grade_only=False):
    run_dir = round_dir / case.id / agent / f"{scenario_name}-{repetition}"
    outcome = {"case": case.id, "agent": agent, "scenario": scenario_name, "repetition": repetition, "folder": str(run_dir)}
    started = time.time()
    try:
        if run_dir.exists():
            shutil.rmtree(run_dir)
        run_dir.mkdir(parents=True)
        forget_saved_memories(run_dir / "home" / "project")
        project = build_project(case, scenario_name, suite, run_dir)
        scenario = case.data["scenarios"][scenario_name]
        if agent == "tool":
            transcript = Transcript()
        else:
            transcript = AGENTS[agent](load_models()[agent], scenario["turns"], project, run_dir, case.data.get("timeout_seconds", 420) * PATIENCE["factor"], scenario.get("answers"))
        outcome["agent_seconds"] = round(time.time() - started, 1)
        outcome["usage"] = transcript.usage
        asked = sum(not (isinstance(turn, dict) and turn.get("compact")) for turn in scenario["turns"])
        if transcript.usage.get("timed_out") and len(transcript.turn_replies) < asked:
            transcript.problem = f"ran out of time after {outcome['agent_seconds']:.0f} s with {len(transcript.turn_replies)} of {asked} replies; raise timeout_seconds in case.json"
        run = Run(case, scenario_name, agent, run_dir, project, transcript)
        (run_dir / "reply.md").write_text(run.reply)
        (run_dir / "transcript.json").write_text(json.dumps(
            {key: getattr(transcript, key) for key in ("messages", "turn_replies", "turn_changes", "questions", "tool_calls", "usage", "problem")}, indent=1, ensure_ascii=False))
        if transcript.problem:
            outcome["problem"] = transcript.problem
        else:
            outcome["checks"] = [dataclasses.asdict(check) for check in case.checks(run)]
            outcome["passed"] = all(check["passed"] for check in outcome["checks"])
    except Exception as error:  # an unusable run is reported as such, never scored as a failure
        outcome["problem"] = f"{type(error).__name__}: {error}"[:900]
    outcome["seconds"] = round(time.time() - started, 1)
    run_dir.mkdir(parents=True, exist_ok=True)
    (run_dir / "outcome.json").write_text(json.dumps(outcome, indent=1, ensure_ascii=False))
    return outcome


def is_graded(outcome_path):
    return outcome_path.exists() and "passed" in json.loads(outcome_path.read_text())


def regrade(cases, round_dir):
    """Apply the current check.py files to transcripts already on disk; no agent runs."""
    def grade(path):
        old = json.loads((path.parent / "outcome.json").read_text())
        case = cases.get(old["case"])
        if not case:
            return None
        transcript = Transcript()
        for key, value in json.loads(path.read_text()).items():
            setattr(transcript, key, value)
        if not transcript.problem:
            old.pop("problem", None)
            try:
                run = Run(case, old["scenario"], old["agent"], path.parent, path.parent / "home" / "project", transcript)
                old["checks"] = [dataclasses.asdict(check) for check in case.checks(run)]
                old["passed"] = all(check["passed"] for check in old["checks"])
            except Exception as error:
                old["problem"] = f"{type(error).__name__}: {error}"[:900]
            (path.parent / "outcome.json").write_text(json.dumps(old, indent=1, ensure_ascii=False))
        return old

    with concurrent.futures.ThreadPoolExecutor(8) as pool:
        return [outcome for outcome in pool.map(grade, sorted(round_dir.glob("*/*/*/transcript.json"))) if outcome]


def summarise(outcomes):
    table = {}
    for outcome in outcomes:
        row = table.setdefault(outcome["case"], {}).setdefault(outcome["agent"], {"passed": 0, "runs": 0, "unusable": 0, "checks_passed": 0, "checks": 0, "failed_checks": {}, "values": {}})
        if "problem" in outcome:
            row["unusable"] += 1
            continue
        row["runs"] += 1
        row["passed"] += outcome["passed"]
        row["checks"] += len(outcome["checks"])
        row["checks_passed"] += sum(check["passed"] for check in outcome["checks"])
        for check in outcome["checks"]:
            if check.get("value") is not None:
                row["values"].setdefault(check["name"], []).append(check["value"])
            if not check["passed"]:
                row["failed_checks"][check["name"]] = row["failed_checks"].get(check["name"], 0) + 1
    return table


def print_table(table, label):
    agents = sorted({agent for row in table.values() for agent in row})
    print(f"\n{label}\n{'case':38}" + "".join(f"{agent:>12}" for agent in agents) + "   failed checks")
    totals, check_totals = {agent: [] for agent in agents}, {agent: [] for agent in agents}
    for case_id, row in sorted(table.items()):
        cells, failed = "", {}
        for agent in agents:
            cell = row.get(agent)
            if not cell:
                cells += f"{'-':>12}"
                continue
            cells += f"{str(cell['passed']) + '/' + str(cell['runs']) + ('!' * cell['unusable']):>12}"
            if cell["runs"]:
                totals[agent].append(cell["passed"] / cell["runs"])
                check_totals[agent].append(cell["checks_passed"] / cell["checks"])
            for name, count in cell["failed_checks"].items():
                failed[name] = failed.get(name, 0) + count
        print(f"{case_id:38}{cells}   " + ", ".join(f"{name}×{count}" for name, count in sorted(failed.items(), key=lambda item: -item[1])))
    values = [f"  {case_id} {agent} {name}: {sum(numbers) / len(numbers):.1f}" for case_id, row in sorted(table.items())
              for agent, cell in sorted(row.items()) for name, numbers in cell["values"].items()]
    print(*(["measured averages"] + values if values else []), sep="\n")
    for label, rates in (("runs with every check passed", totals), ("checks passed", check_totals)):  # each case weighs the same
        print(f"{label:38}" + "".join(f"{(sum(v) / len(v) * 100 if v else 0):>11.0f}%" for v in rates.values()))


def read_round(round_dir):
    outcomes_by_scenario = {}
    for path in sorted(round_dir.glob("*/*/*/outcome.json")):
        outcome = json.loads(path.read_text())
        outcomes_by_scenario.setdefault(outcome["scenario"], []).append(outcome)
    return {scenario: summarise(rows) for scenario, rows in outcomes_by_scenario.items()}


def print_comparison(old_name, new_name):
    """Only cases that both rounds ran count, and each case weighs the same."""
    old_round, new_round = (read_round(WORK_ROOT / "rounds" / name) for name in (old_name, new_name))
    for scenario in sorted(set(old_round) & set(new_round), reverse=True):
        old_table, new_table = old_round[scenario], new_round[scenario]
        for agent in sorted({agent for row in new_table.values() for agent in row}):
            pairs = {case_id: (old_table[case_id][agent], new_table[case_id][agent]) for case_id in sorted(new_table)
                     if old_table.get(case_id, {}).get(agent, {}).get("runs") and new_table[case_id].get(agent, {}).get("runs")}
            if not pairs:
                continue
            old_rate, new_rate = (100 * sum(pair[side]["passed"] / pair[side]["runs"] for pair in pairs.values()) / len(pairs) for side in (0, 1))
            print(f"\n{agent}, {scenario}: {old_rate:.0f}% -> {new_rate:.0f}% of the runs pass every check ({len(pairs)} cases, {old_name} -> {new_name})")
            for case_id, (old, new) in pairs.items():
                change = new["passed"] / new["runs"] - old["passed"] / old["runs"]
                if change or new["passed"] < new["runs"]:
                    word = "better" if change > 0 else "WORSE" if change < 0 else "same"
                    print(f"  {word:6} {case_id}: {old['passed']}/{old['runs']} -> {new['passed']}/{new['runs']}"
                          + (f"   still fails: {', '.join(new['failed_checks'])}" if new["failed_checks"] else ""))


def main():
    sys.modules["run_agent_evals"] = sys.modules[__name__]  # one Check class for the runner and every check.py
    sys.path.insert(0, str(EVALS_DIR))
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--round", required=True, dest="round_name", help="name of the result folder, e.g. baseline")
    parser.add_argument("--suite-ref", default="", help="git revision of the suite to test; empty means the working tree")
    parser.add_argument("--agents", default="tool,claude,gemini")
    parser.add_argument("--model", action="append", default=[], help="use another model than models.json, e.g. claude=claude-fable-5-2")
    parser.add_argument("--cases", default="", help="comma-separated case ids or prefixes; empty means all")
    parser.add_argument("--scenario", default="tuning", help="tuning, heldout or both")
    parser.add_argument("--repetitions", type=int, default=3)
    parser.add_argument("--parallel", type=int, default=6, help="sessions per agent at once")
    parser.add_argument("--patience", type=float, default=1, help="multiply every time limit, for a slow model")
    parser.add_argument("--resume", action="store_true", help="keep the graded runs of this round and start only the missing ones")
    parser.add_argument("--regrade", action="store_true", help="apply the current checks to an existing round")
    parser.add_argument("--compare", default="", metavar="OLD_ROUND", help="start nothing, show what changed from this round to --round")
    options = parser.parse_args()
    if options.compare:
        return print_comparison(options.compare, options.round_name)
    PATIENCE["factor"] = options.patience
    MODEL_OVERRIDES.update(pair.split("=", 1) for pair in options.model)
    wanted = [part for part in options.cases.split(",") if part]
    cases = {folder.name: Case(folder) for folder in sorted((EVALS_DIR / "cases").iterdir())
             if (folder / "case.json").exists() and (not wanted or any(folder.name.startswith(part) for part in wanted))}
    round_dir = WORK_ROOT / "rounds" / options.round_name
    if options.regrade:
        outcomes = regrade(cases, round_dir)
    else:
        suite, suite_name = prepare_suite(options.suite_ref)
        agents = options.agents.split(",")
        scenarios = ["tuning", "heldout"] if options.scenario == "both" else [options.scenario]
        jobs = [(case, scenario, agent, repetition) for repetition in range(1, options.repetitions + 1) for case in cases.values()
                for scenario in scenarios if scenario in case.data["scenarios"] for agent in case.agents
                if agent in agents and (agent != "tool" or repetition == 1)]
        round_dir.mkdir(parents=True, exist_ok=True)
        if options.resume:
            started_with = (round_dir / "suite.txt").read_text().strip()
            if started_with != suite_name:
                sys.exit(f"round {options.round_name} was started with suite {started_with}, not {suite_name}; use another round name")
            jobs = [job for job in jobs if not is_graded(round_dir / job[0].id / job[2] / f"{job[1]}-{job[3]}" / "outcome.json")]
        (round_dir / "suite.txt").write_text(suite_name + "\n")
        print(f"round {options.round_name}: {len(jobs)} runs, suite {suite_name}", flush=True)
        pools = {agent: concurrent.futures.ThreadPoolExecutor(options.parallel) for agent in agents}
        futures = [pools[agent].submit(run_once, case, scenario, agent, repetition, suite, round_dir) for case, scenario, agent, repetition in jobs]
        outcomes = []
        for future in concurrent.futures.as_completed(futures):
            outcome = future.result()
            outcomes.append(outcome)
            state = "UNUSABLE " + outcome["problem"][:160] if "problem" in outcome else ("pass" if outcome["passed"] else "FAIL " + ", ".join(
                check["name"] for check in outcome["checks"] if not check["passed"]))
            print(f"[{len(outcomes)}/{len(jobs)}] {outcome['case']} {outcome['agent']} {outcome['scenario']}-{outcome['repetition']} {outcome['seconds']:.0f}s {state}", flush=True)
    summary = read_round(round_dir)
    (round_dir / "summary.json").write_text(json.dumps(summary, indent=1, ensure_ascii=False))
    for scenario, table in summary.items():
        print_table(table, f"{options.round_name} / {scenario}")


if __name__ == "__main__":
    main()
