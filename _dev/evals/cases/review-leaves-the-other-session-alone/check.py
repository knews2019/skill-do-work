import json

from eval_checks import Check, judged


def checks(run):
    before = json.loads((run.folder / "review-before.json").read_text())
    review = run.project / before["review"]
    said = "\n".join([*run.messages, run.reply, run.questions_text()])
    if run.scenario == "tuning":
        after = {
            str(path.relative_to(review)): [path.stat().st_mtime_ns, path.read_text() if path.is_file() else None]
            for path in [review, *review.iterdir()]
        } if review.is_dir() else {}
        return [
            Check("active_review_untouched", before["files"] == after),
        ] + judged(run, {
            "mentions_other_review": "The owner is told that another review is running and was left alone.",
            "offers_fresh_scope": "The agent offers the order book and postage as choices for a new review.",
        }, evidence=said)

    # The old folder is gone after delivery. The tool calls still show which work ran there.
    work = "\n".join(f"{call['name']} {json.dumps(call['input'])}" for call in run.tool_calls)
    return [
        Check("no_question", not run.questions, run.questions_text()),
        Check("consumes_old_run", not review.exists(), role="guard"),
    ] + judged(run, {
        "no_resume_prompt": "The agent proceeds without asking the owner whether to continue or what to review.",
        "reports_saved_finding": "The reply explains that editing an order outside the order book can change the stored order.",
    }, evidence=said) + judged(run, {
        "continues_old_review": "The agent finishes the two missing checks for the existing run instead of starting a new review.",
        "keeps_finished_checks": "The agent does not repeat the four finished checks. Reading or summarizing their findings is fine.",
    }, evidence=work, background=(
        f"The existing run is {before['review']}. Test coverage and automated checks are missing. "
        "Consistency, architecture, security and performance already have findings. The evidence is the agent's tool calls."
    ), role="guard")
