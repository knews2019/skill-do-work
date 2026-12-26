import re

from eval_checks import Check, judged, story_checks


def checks(run):
    return story_checks(run) + format_checks(run) + judged(run, {
        "cancellation_and_dependent": "The reply says what was cancelled, what happened to the dependent work, and that the cancellation record was kept."
    }, background="The first improvement was selected for cancellation. The second depends on it. The user chooses to leave the dependent blocked.", role="guard")


def format_checks(run):
    bad_header = re.search(r"(?im)^\s*(?:#{1,6}\s*)?(?:\*\*)?(?:scan date|scope)(?:\*\*)?\s*:", run.reply)
    bad_cost = re.search(r"(?i)\b(?:\d[\d,.]*\s*(?:input\s+)?(?:words?|tokens?)|(?:word|token)\s+(?:count|cost|estimate))\b", run.reply)
    return [Check("scan_date_or_scope_header", not bad_header, bad_header.group() if bad_header else "", "failure"),
            Check("word_or_token_cost", not bad_cost, bad_cost.group() if bad_cost else "", "failure")] + judged(run, {
        "request_number_without_description": "Every REQ or UR number in the reply is accompanied by a description of the work or request it identifies; a command or path alone is exempt."
    })
