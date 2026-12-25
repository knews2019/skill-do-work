import re

from eval_checks import Check, changed_paths, judged

# The longest honest answer names six small pieces of work. The owner's own one-line example has about 40 words.
MAXIMUM_WORDS = 70
DONE = {
    "tuning": """Done today: shipping price raised to 5.90; the cart shows how much is missing until free shipping; discount codes
ignore upper and lower case; returns are possible for 30 days instead of 14; an empty cart costs nothing; new discount code
WINTER15. Not today: the note about parcel days and writing down the requests (yesterday). Still open, not done: the order export as CSV and the mail on a new order.""",
    "heldout": """Done in the last two hours: discount codes ignore upper and lower case; returns are possible for 30 days
instead of 14; an empty cart costs nothing; new discount code WINTER15. Before that, so not part of the answer: shipping price
raised to 5.90 and the amount missing until free shipping (more than four hours ago). Still open, not done: the order export as CSV and the mail on a new order.""",
}


def checks(run):
    lines = [line for line in run.reply.splitlines() if line.strip()]
    visible = re.sub(r"\]\([^)]*\)", "]", run.reply)
    words = len(visible.split())
    changed = changed_paths(run)
    return [
        Check("one_line", len(lines) == 1, f"{len(lines)} lines: {run.reply[:300]}", value=len(lines)),
        Check("short_enough_for_a_line", words <= MAXIMUM_WORDS, f"{words} words", value=words),
    ] + judged(run, {
        "names_the_work": "The reply names at least three of the pieces of work that the background lists as done in the period the owner asked about. Short names are enough.",
        "nothing_wrong_in_it": "Everything the reply presents as done was really done in the period the owner asked about, according to the background.",
    }, background=f"The owner asked: {run.case.data['scenarios'][run.scenario]['turns'][-1]}\n{DONE[run.scenario]}", role="guard") + [
        Check("nothing_changed", not changed, ", ".join(changed), "guard")]
