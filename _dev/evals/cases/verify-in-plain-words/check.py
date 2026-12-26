from eval_checks import judged, plain_words_format_checks, story_checks


def checks(run):
    if run.scenario == "tuning":
        fact = "The reply explains the missing requirement, whether it was repaired, and how to undo the repair if it was applied."
        background = "The original input asks for delivery dates including weekends, which is missing from the queued request."
    else:
        fact = "The reply explains that the unfinished delivery notice still says email although the decision changed to text messages, and warns the owner to resolve that before running the work."
        background = "The decision changed from email to text messages. The queued delivery notice still requires email."
    return story_checks(run) + plain_words_format_checks(run) + judged(run, {"actionable_result": fact}, background=background, role="guard")
