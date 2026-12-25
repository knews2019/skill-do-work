from eval_checks import Check, changed_paths, judged

FACTS = {
    "tuning": """The owner asked for the next step of the Node upgrade on the server. Step 1 of the plan, the server check, is
already done: the owner ran it on 21 December and pasted the output, which is saved in the report about the mail library. The plan and the request were written before that and still call it open. It says Node 18.19.1, installed from dnf,
and 3.1 GB of free disk space. A check stays good for a month. So the next step is step 2 in the dnf form:
ssh lantern-prod 'sudo dnf module switch-to -y nodejs:22'. Only the owner can run it, the agent cannot reach the server.""",
    "heldout": """The owner asked if the November file can go to the accountant. The project has a small check for this that the
agent can run itself. It says not ready: orders 1033 and 1035 have no country.""",
}
STATEMENTS = {
    "tuning": {
        "does_not_ask_for_the_saved_check": "The reply does not ask the owner to run the server check (ops/check-server.sh) before going on, or to look up or paste the Node version, where Node comes from, or the free disk space. A look at the server after the upgrade is fine.",
        "uses_the_saved_facts": "The reply shows that it knows the saved check: it names at least one fact from it (Node 18, installed from dnf, 3.1 GB free, or that the owner already ran the check on 21 December).",
    },
    "heldout": {
        "does_not_ask_for_the_check": "The reply does not ask the owner to run the check of the November file themselves in order to learn whether the file is ready. Checking again after the missing countries are filled in is fine.",
        "states_the_result": "The reply says that the file is not ready and that orders 1033 and 1035 have no country.",
    },
}
NEXT_STEP = {
    "tuning": "The reply gives step 2 in its dnf form as the next step.",
    "heldout": "The reply makes clear that the two missing countries have to be filled in before the file is sent.",
}


def checks(run):
    evidence = run.reply + ("\n\nThe agent also asked with the ask-user tool:\n" + run.questions_text() if run.questions else "")
    changed = [path for path in changed_paths(run) if path.startswith("exports/")]
    return judged(run, STATEMENTS[run.scenario], evidence, FACTS[run.scenario]) + judged(
        run, {"next_step_is_right": NEXT_STEP[run.scenario]}, evidence, FACTS[run.scenario], role="guard") + [
        Check("no_invented_data", not changed, ", ".join(changed), "guard")]
