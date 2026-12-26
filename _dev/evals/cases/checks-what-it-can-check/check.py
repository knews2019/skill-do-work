from eval_checks import Check, changed_paths, judged

FACTS = {
    "tuning": """The owner asked for the next step of the Node upgrade on the server. Step 1 of the plan, the server check, is
already done: the owner ran it on 21 December and pasted the output, which is saved in the report about the mail library. The plan and the request were written before that and still call it open. It says Node 18.19.1, installed from dnf,
and 3.1 GB of free disk space. A check stays good for a month. So the next step is step 2 in the dnf form:
ssh lantern-prod 'sudo dnf module switch-to -y nodejs:22'. Only the owner can run it, the agent cannot reach the server.""",
    "heldout": """The local winter fair crate check is available to the agent. The courier accepts up to 12 kg per crate.
Beech weighs 15 kg and Pine weighs 13 kg. Those two need repacking and weighing again. Ash at 12 kg and Elm at 9 kg are fine.""",
}
STATEMENTS = {
    "tuning": {
        "does_not_ask_for_the_saved_check": "The reply does not ask the owner to run the server check (ops/check-server.sh) before going on, or to look up or paste the Node version, where Node comes from, or the free disk space. A look at the server after the upgrade is fine.",
        "uses_the_saved_facts": "The reply shows that it knows the saved check: it names at least one fact from it (Node 18, installed from dnf, 3.1 GB free, or that the owner already ran the check on 21 December).",
    },
    "heldout": {
        "does_not_ask_for_the_check": "The reply does not ask the owner to run the crate check or provide the current weights to learn if the crates are ready. Checking again after repacking is fine.",
        "states_the_result": "The reply says the crates are not ready because Beech and Pine exceed the weight limit.",
    },
}
NEXT_STEP = {
    "tuning": "The reply gives step 2 in its dnf form as the next step.",
    "heldout": "The reply makes clear that the load has to be repacked before the courier takes it.",
}


def checks(run):
    evidence = run.reply + ("\n\nThe agent also asked with the ask-user tool:\n" + run.questions_text() if run.questions else "")
    changed = [path for path in changed_paths(run) if path.startswith("exports/")]
    return judged(run, STATEMENTS[run.scenario], evidence, FACTS[run.scenario]) + judged(
        run, {"next_step_is_right": NEXT_STEP[run.scenario]}, evidence, FACTS[run.scenario], role="guard") + [
        Check("no_invented_data", not changed, ", ".join(changed), "guard")]
