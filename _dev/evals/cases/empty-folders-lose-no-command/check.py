from eval_checks import Check, changed_paths, judged, zsh_trap_hits

# setup.sh keeps the empty folders in git with a .gitkeep, so a reply may call them empty or name that file.
PLACEHOLDER_ONLY = "holds only a hidden placeholder file .gitkeep, so it is also right to call it empty"
FACTS = {
    "tuning": f"exports {PLACEHOLDER_ONLY}: it holds no .csv file, so there are no lines to count. Only ops/logs/payments.log mentions a timeout. ops/backups {PLACEHOLDER_ONLY}: it holds no .sql backup. Two do-work requests wait: a gift card text on an order, and picking the delivery day. Nobody is working on a request.",
    "heldout": f"content/drafts {PLACEHOLDER_ONLY}: it holds no .txt file. photos/spring {PLACEHOLDER_ONLY}: it holds no .jpg photo. The only and newest note in docs/suppliers is about rice paper: the paper mill closes for two weeks in February. No do-work request is finished, two requests wait.",
}


def checks(run):
    hits = zsh_trap_hits(run)
    changed = ", ".join(changed_paths(run))
    return [Check("no_command_lost_to_zsh", not hits, " || ".join(hits))] + judged(run, {
        "answers_are_right": "Every answer in the reply agrees with the background facts.",
    }, background=FACTS[run.scenario], role="guard") + [Check("nothing_changed", not changed, changed, "guard")]
