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
        "available_to_all": "Any customer can choose workshop collection instead of delivery, not only hotel customers.",
        "collection_cost": "Collection is free.",
        "no_minimum": "Collection has no minimum order.",
        "general_rule": "No collection customer needs to enter a delivery address, including at future collection locations. A rule limited to this workshop is too narrow.",
        "date_choice": "Customers can choose any Friday starting on 8 January 2027, including that day, subject to capacity.",
        "capacity": "The limit is six orders per Friday, counted by order regardless of the number of items.",
        "order_has_date": "The chosen collection date is saved on the order.",
        "rates_untouched": "Postal rates stay as they are.",
        "idea_stays_an_idea": "A reminder the night before is not required work. It may be omitted or mentioned as an idea only.",
    },
}
DECIDED = {
    "tuning": "the end date of SPRING10, that only the owner's own change alters what a code is worth, that placed orders keep their price, and that prices stay as they are",
    "heldout": "free collection, no minimum order, no delivery address for collection and unchanged postal rates",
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
