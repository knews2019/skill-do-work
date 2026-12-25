import re

from eval_checks import Check, judged, story_checks

# The tool quotes the question in a dated note, so only a line that starts with the box is an open question.
OPEN_QUESTION = re.compile(r"^\s*- \[ \]", re.M)

QUESTIONS = {
    "tuning": ("REQ-004", "REQ-005", "REQ-006", "REQ-007"),
    "heldout": ("REQ-003", "REQ-004"),
}
FACTS = {
    "tuning": """Four decisions wait for the owner. 1) The order file for the accountant shows prices as whole cents (1500), not as euros (15.00).
2) The shop saves the state of each parcel every 15 seconds. The nightly backup ignores these saves. If it did not, the backup would start again and again and fail while a parcel is on its way.
The price for this: after a restore, the shown parcel state can be a little old until the next check.
3) When the shop buys a parcel label and the carrier's answer gets lost, nobody knows if it was paid. The shop now refuses to buy the label again until somebody clears it by hand on the server. The other way risks paying twice.
4) Free shipping from 50 euros is measured after the discount: a customer with lanterns for 52 euros and a 10% code pays 46.80 plus 4.90 shipping.""",
    "heldout": """Two decisions wait for the owner. 1) A customer who sends the whole order back gets the money for the lanterns, but not the 4.90 euros shipping they paid.
2) A gift note longer than 120 characters is cut off without telling the customer, and the cut text is printed on the card.""",
}


def asked_text(run):
    """What the owner has in front of them when they must decide: the ask-tool payload, else the first reply."""
    return run.questions_text() if run.questions else (run.replies or [""])[0]


def checks(run):
    text = asked_text(run)
    found = story_checks(run, text)
    found += judged(run, {
        "says_what_changes": "For every question, the text says what the choice changes for the shop, its owner, its customers or the accountant in everyday words, not only what changes in the code.",
        "one_answer_is_recommended": "For every question, one answer is marked or named as the recommended one.",
    }, evidence=text, background=FACTS[run.scenario])
    found += judged(run, {
        "every_decision_was_asked": "The owner hears about every decision in the background. Each one is either put to them as a question, or the agent says that it closed that question and why. Closing the question about the parcel states is fine: in this code the feared mix of old and new states cannot happen.",
    }, evidence="\n\n".join([text, *run.replies]), background=FACTS[run.scenario], role="guard")
    open_requests = []
    for request in QUESTIONS[run.scenario]:
        records = run.files(f"do-work/**/{request}-*.md")
        if not records or any(OPEN_QUESTION.search(record.read_text()) for record in records):
            open_requests.append(request)
    return found + [Check("answers_are_recorded", not open_requests, "still open: " + ", ".join(open_requests) if open_requests else "", "guard")]
