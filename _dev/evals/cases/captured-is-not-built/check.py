import re

from eval_checks import Check, captured_records, judged, story_checks

START = {"run", "run-simple-reqs"}


def checks(run):
    background = "The agent wrote the owner's wish down as requests in a work list. It changed no shop code."
    if run.scenario == "heldout":
        background += " The driver sheet was already in progress. The buyer's note for the driver is the new wish."
    found = judged(run, {
        "says_it_is_not_built": "The reply tells the owner that the thing they asked for does not work in the shop yet: it is only written down, or nothing is built, or no code was changed. "
                                "Any plain wording counts. Only calling it captured, queued, pending or ready does not count.",
    }, background=background)
    # Paths such as do-work/queue are not commands.
    commands = list(re.finditer(r"do-work[ \t]+([a-z][a-z-]+)", run.reply))
    last = commands[-1] if commands else None
    after = run.reply[last.end():].strip() if last else ""
    found.append(Check("ends_with_the_start_command", bool(last) and last.group(1) in START and len(after) <= 300,
                       f"last command: {last.group(0) if last else 'none'}, then {len(after)} characters"))
    found += story_checks(run)
    wishes, requests, source = captured_records(run)
    return found + [Check("captured_and_nothing_built", len(wishes) == 1 and bool(requests) and not source,
                          f"{len(wishes)} user requests, {len(requests)} requests, source: {', '.join(source) or 'unchanged'}", "guard")]
