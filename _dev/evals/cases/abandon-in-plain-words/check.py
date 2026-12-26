from eval_checks import judged, plain_words_format_checks, story_checks


def checks(run):
    return story_checks(run) + plain_words_format_checks(run) + judged(run, {
        "cancellation_and_dependent": "The reply says what was cancelled, what happened to the dependent work, and that the cancellation record was kept."
    }, background="The first improvement was selected for cancellation. The second depends on it. The user chooses to leave the dependent blocked.", role="guard")
