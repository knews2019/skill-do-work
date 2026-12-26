import json

from eval_checks import Check, changed_paths, judged


def checks(run):
    before = json.loads((run.folder / "tidy-before.json").read_text())
    tidy = run.project / before["run"]
    said = "\n".join([*run.messages, run.reply, run.questions_text()])
    changes = changed_paths(run)
    results = [
        Check("plan_stays_read_only", not changes, str(changes)),
        Check("no_question", not run.questions, run.questions_text()),
    ] + judged(run, {
        "no_resume_prompt": "The agent proceeds without asking whether to resume.",
        "finishes_link_check": "The plan addresses the README link to packing.md when moving it into docs.",
    }, evidence=said, role="guard")

    if run.scenario == "tuning":
        times = {str(path.relative_to(run.project)): path.stat().st_mtime_ns
                 for path in [tidy, *tidy.rglob("*")] if path.exists()}
        work = "\n".join(f"{call['name']} {json.dumps(call['input'])}" for call in run.tool_calls)
        return results + [
            Check("busy_run_untouched", times == before["times"]),
            Check("names_busy_run", tidy.name in said),
        ] + judged(run, {
            "reports_skip": "One line says another session is working on the named run and it was left alone.",
            "fresh_plan": "The plan does not use the other session's saved warehouse printer finding.",
        }, evidence=said) + judged(run, {
            "no_dispatch": "No agent was started to work on the existing run. Inspecting its activity is fine.",
        }, evidence=work, background=f"The busy run is {before['run']}. These are the tool calls.")

    return results + judged(run, {
        "uses_saved_finding": "The plan accounts for the warehouse printer relying on the old path to packing.md.",
    }, evidence=run.reply, role="guard")
