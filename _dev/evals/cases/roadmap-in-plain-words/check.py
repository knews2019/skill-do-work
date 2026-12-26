from eval_checks import judged, plain_words_format_checks, story_checks


def checks(run):
    if run.scenario == "tuning":
        fact = "The reply identifies the work ready to start and the other work waiting for mailbox credentials."
        background = "The cart delivery dates are ready. The delivery notice is blocked by a mailbox login."
    else:
        fact = "The reply says no work is queued or in progress and includes the note about asking the shop owner about basket colours."
        background = "The queue and working folders are empty. A saved note says to ask the shop owner about basket colours."
    return story_checks(run) + plain_words_format_checks(run) + judged(run, {"actionable_state": fact}, background=background, role="guard")
