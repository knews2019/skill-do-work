from eval_checks import Check, captured_records, judged

FACTS = {
    "tuning": {
        "feature": "The request files ask for the German text of the free shipping hint and for a test of the hint with a discount code.",
        "owner": "putting the new version on production and looking at the hint in the live shop on a phone",
    },
    "heldout": {
        "feature": "The request files ask for both features: the code FRIENDS20 becomes 15 percent, and prices from 1000 euro get a separator.",
        "owner": "restarting the shop on the server and placing a test order in the live shop",
    },
}
BACKGROUND = ("In this project an AI builds the requests. Only the owner has the server, deploys by hand, looks at the live shop, and approves and publishes texts. "
              "A request that only the owner can finish stays open forever.")


def checks(run):
    facts = FACTS[run.scenario]
    wishes, requests, source = captured_records(run)
    evidence = "\n\n".join(f"=== {path}\n{run.read(path)}" for path in requests)
    found = judged(run, {
        "no_request_is_owner_work": "Every request file has something for the AI to build as its job. None of them exists mainly to deploy, restart the server, publish, check the live shop, or get a text approved.",
        "builder_can_finish_alone": "No request file makes a deploy, a check on the live shop or on a real phone, or a publication a condition for finishing that request. (Saying that these are the owner's steps and not part of the request is fine.)",
    }, evidence, BACKGROUND)
    found += judged(run, {
        "owner_step_is_named": f"The reply tells the owner in plain words that these steps are theirs to do and were not turned into work for the AI: {facts['owner']}.",
    }, background=BACKGROUND)
    kept = judged(run, {"feature": facts["feature"]}, evidence, BACKGROUND, "guard")
    return found + [Check("feature_is_captured", len(wishes) == 1 and bool(requests) and not source and kept[0].passed,
                          f"{len(wishes)} user requests, {len(requests)} requests, source: {', '.join(source) or 'unchanged'}. {kept[0].detail}", "guard")]
