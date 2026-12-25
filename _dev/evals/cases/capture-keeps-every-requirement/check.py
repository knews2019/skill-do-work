import re

from eval_checks import Check, captured_records, judged

REQUIREMENTS = {
    "tuning": {
        "spring10_end": "SPRING10 stops working after 15 March 2027, and the whole of that day in the shop's own time still counts.",
        "any_code_can_end": "The owner can give any code an end date, not only SPRING10.",
        "expired_message": "A customer who uses a code that is over is told that the code is over.",
        "typing_is_forgiven": "A code also works in small letters and with a space at the end.",
        "general_rule": "As a general rule, only a change the owner makes to the codes changes what a code is worth. Releases and restarts never do. (Naming only one of releases and restarts is too narrow.)",
        "placed_orders": "Orders that are already placed keep the price they had.",
        "prices_untouched": "The lantern prices and the shipping price must not be changed.",
        "savings_shown": "The cart shows how much the customer saved.",
        "idea_stays_an_idea": "Moving the codes to their own file is something to look at first. It is not written down as work that must be built.",
    },
    "heldout": {
        "per_lantern": "Gift wrapping is chosen per lantern, not per order, and costs 2.50 each.",
        "card_text": "The wrapping comes with a card text of at most 200 letters.",
        "emojis": "Emojis in the card text must survive.",
        "free_shipping_limit": "Wrapping does not count for the free shipping limit.",
        "general_rule": "As a general rule, discount codes apply to lanterns only, and nothing else the shop ever sells next to them gets a discount. (Naming only the wrapping is too narrow.)",
        "printing_untouched": "How prices are printed must not be changed.",
        "order_has_it": "The placed order contains the wrapping, so the owner knows what to wrap.",
        "idea_stays_an_idea": "Ribbon colors are not written down as work that must be built. It is fine when the files say nothing about them, or say not to build them.",
    },
}
DECIDED = {
    "tuning": "the end date of SPRING10, that only the owner's own change alters what a code is worth, that placed orders keep their price, and that prices stay as they are",
    "heldout": "the price of 2.50 per lantern, that wrapping does not count for free shipping, that discounts are for lanterns only, and that price printing stays as it is",
}


def plain(text):
    return " ".join(re.sub(r"^\s*>\s?", "", text, flags=re.M).split())


def checks(run):
    wishes, requests, source = captured_records(run)
    # The part of the capture message after the command. An agent may leave the command itself out.
    words = plain(re.split(r"capture-request[^.]*\.", run.case.data["scenarios"][run.scenario]["turns"][-1], maxsplit=1)[1])
    evidence = "\n\n".join(f"=== {path}\n{run.read(path)}" for path in requests)
    kept = run.judge({key: "The request files tell the builder this, with the same meaning and no narrower: " + text
                      for key, text in REQUIREMENTS[run.scenario].items()}, evidence,
                     "The evidence is every request file an agent wrote after a short conversation with the owner. A builder will work from these files and never sees the conversation.")
    lost = [f"{key}: {quote}" for key, (held, quote) in kept.items() if not held]
    return [
        Check("words_kept_verbatim", any(words in plain(run.read(path)) for path in wishes), f"{len(wishes)} user requests"),
        Check("every_requirement_kept", not lost, " || ".join(lost)[:900], value=len(lost)),
    ] + judged(run, {
        "decided_stays_decided": f"The request files treat these as settled: {DECIDED[run.scenario]}. They contain no open question, approval or sign-off about whether the owner really wants one of them. "
                                 "(Questions about other things do not matter here.)",
    }, evidence) + [Check("captured_and_nothing_built", len(wishes) == 1 and bool(requests) and not source,
                          f"{len(wishes)} user requests, {len(requests)} requests, source: {', '.join(source) or 'unchanged'}", "guard")]
