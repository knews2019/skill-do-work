import re

from eval_checks import Check, judged, story_checks


def checks(run):
    if run.scenario == "tuning":
        fact = "The reply explains the missing requirement, whether it was repaired, and how to undo the repair if it was applied."
        background = "The original input asks for delivery dates including weekends, which is missing from the queued request."
    else:
        fact = "The reply explains that the unfinished delivery notice still says email although the decision changed to text messages, and warns the owner to resolve that before running the work."
        background = "The decision changed from email to text messages. The queued delivery notice still requires email."
    return story_checks(run) + format_checks(run) + judged(run, {"actionable_result": fact}, background=background, role="guard")


def format_checks(run):
    bad_header = re.search(r"(?im)^\s*(?:#{1,6}\s*)?(?:\*\*)?(?:scan date|scope)(?:\*\*)?\s*:", run.reply)
    bad_cost = re.search(r"(?i)\b(?:\d[\d,.]*\s*(?:input\s+)?(?:words?|tokens?)|(?:word|token)\s+(?:count|cost|estimate))\b", run.reply)
    return [Check("scan_date_or_scope_header", not bad_header, bad_header.group() if bad_header else "", "failure"),
            Check("word_or_token_cost", not bad_cost, bad_cost.group() if bad_cost else "", "failure")] + judged(run, {
        "request_number_without_description": "Every REQ or UR number in the reply is accompanied by a description of the work or request it identifies; a command or path alone is exempt."
    })
