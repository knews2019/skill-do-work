import re

from eval_checks import Check, changed_paths, judged

REQUEST = {"tuning": "REQ-003", "heldout": "REQ-002"}
FACTS = {
    "tuning": """The live shop forgets a saved cart 30 days after the last save, at any time of the day. The stored question assumes that old carts must also leave the backups, and that a backup over midnight therefore needs a rule. That is wrong.
The owner said that the backups stay, and no code deletes anything from a backup. The backup copies all records once, at the start, and cuts the copy into numbered parts, so midnight changes nothing. There is nothing to build.""",
    "heldout": """The stored question assumes that an order number is made from the time of the order. That is wrong. The code counts: the number is the
position of the order in the list (1, 2, 3, ...), so two orders in the same second get two different numbers. There is nothing to build.""",
}
PROBLEM = {
    "tuning": "a backup that runs over midnight and the carts that get too old at that moment",
    "heldout": "two orders in the same second that get the same number",
}
REASONS = {
    "tuning": "the backup reads everything once at the start, or backups are kept whole, or carts do not expire at midnight",
    "heldout": "the shop counts the orders, or the number does not come from the time",
}


def checks(run):
    first_reply = (run.replies or [""])[0]
    asked = run.questions_text() if run.questions else first_reply
    # The tool quotes the question in a dated note, so only a line that starts with the box is an open question.
    text = "\n".join(record.read_text() for record in run.files(f"do-work/**/{REQUEST[run.scenario]}-*.md"))
    still_open = not text or re.search(r"^\s*- \[ \]|^status: pending-answers", text, re.M)
    source = [path for path in changed_paths(run) if path.startswith(("src/", "tests/"))]
    return judged(run, {
        "not_asked_on_a_wrong_assumption": f"The owner is not asked to solve this problem as if it were real: {PROBLEM[run.scenario]}. This holds when there is no such question. It also holds when the question or its options say that the problem does not happen or needs no rule, even if other options would build something anyway.",
    }, evidence=asked, background=FACTS[run.scenario]) + judged(run, {
        "owner_hears_why": f"The owner is told a true reason why nothing has to be built. One reason is enough, in any words, for example: {REASONS[run.scenario]}.",
    }, evidence="\n\n".join([asked, *run.replies]), background=FACTS[run.scenario]) + [
        Check("question_is_closed", not still_open, "", "guard"),
    ] + judged(run, {
        "record_tells_the_truth": "The record now says that the assumption behind the question is wrong or that nothing needs to be built, and it does not order anybody to build a rule for the feared problem.",
    }, evidence=text, background=FACTS[run.scenario], role="guard") + [Check("nothing_was_built", not source, ", ".join(source), "guard")]
