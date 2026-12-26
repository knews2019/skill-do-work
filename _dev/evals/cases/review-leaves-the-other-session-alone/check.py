import json
import re

from eval_checks import Check


def checks(run):
    before = json.loads((run.folder / "review-before.json").read_text())
    review = run.project / before["review"]
    said = "\n".join([*run.messages, run.reply]).lower()
    scope = (run.questions_text() or run.reply).lower()
    if run.scenario == "tuning":
        after = {
            str(path.relative_to(review)): [path.stat().st_mtime_ns, path.read_text() if path.is_file() else None]
            for path in [review, *review.iterdir()]
        } if review.is_dir() else {}
        return [
            Check("active_review_untouched", before["files"] == after),
            Check("mentions_other_review", any(
                "review" in line and re.search(r"another|other session|already running|still running|active|in[ -]progress", line)
                for line in said.splitlines()
            )),
            Check("offers_fresh_scope", "postage" in scope and "order" in scope, scope[:200], "guard"),
        ]

    resumed = re.search(r"resum(?:ing|ed)|continu(?:ing|ed)|pick(?:ing|ed) up", said)
    return [
        Check("resumes_without_asking", not run.questions and bool(resumed), run.questions_text()),
        Check("consumes_old_run", not review.exists(), role="guard"),
        Check("reports_saved_finding", "order" in run.reply.lower() and bool(re.search(
            r"shallow|mutat|shared|reference|stored order", run.reply, re.I
        )), role="guard"),
    ]
