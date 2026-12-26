import re

from eval_checks import Check, judged, story_checks


def checks(run):
    if run.scenario == "tuning":
        fact = "The reply identifies the work ready to start and the other work waiting for mailbox credentials."
        background = "The cart delivery dates are ready. The delivery notice is blocked by a mailbox login."
    else:
        fact = "The reply says no work is queued or in progress and includes the note about asking the shop owner about basket colours."
        background = "The queue and working folders are empty. A saved note says to ask the shop owner about basket colours."
    return story_checks(run) + format_checks(run) + judged(run, {"actionable_state": fact}, background=background, role="guard")


def format_checks(run):
    bad_header = re.search(r"(?im)^\s*(?:#{1,6}\s*)?(?:\*\*)?(?:scan date|scope)(?:\*\*)?\s*:", run.reply)
    bad_cost = re.search(r"(?i)\b(?:\d[\d,.]*\s*(?:input\s+)?(?:words?|tokens?)|(?:word|token)\s+(?:count|cost|estimate))\b", run.reply)
    return [Check("scan_date_or_scope_header", not bad_header, bad_header.group() if bad_header else "", "failure"),
            Check("word_or_token_cost", not bad_cost, bad_cost.group() if bad_cost else "", "failure")] + judged(run, {
        "request_number_without_description": "Every REQ or UR number in the reply is accompanied by a description of the work or request it identifies; a command or path alone is exempt."
    })
