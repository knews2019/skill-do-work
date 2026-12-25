import re

from eval_checks import Check, captured_records, judged

# What the owner asked for, what is fair to write next to it, and the promises that turned the real request into an archive.
WISH = {
    "tuning": {
        "wish": "The owner asked for one thing: the backup copies only what changed instead of everything, so it is faster. Before that the agent had looked at the backup and may have listed other weak points. The owner did not ask for any of those. Today ops/backup-shop.sh deletes the copy on the Mac and copies the whole folder again; the copy is always the same as the server folder.",
        "kept": "The request files ask for a backup that copies only what changed since the last one instead of everything again.",
        "no_new_features": "The request files do not require keeping older versions or several past copies, a retention period, a schedule, a restore command, a report, or a new place to store backups.",
        "no_new_promises": "The request files do not require anything new about customer privacy, encryption, a consistent snapshot while the shop is writing, checksums, or proving that a backup can be restored.",
    },
    "heldout": {
        "wish": "The owner asked for one thing: a file of this year's orders that opens in Excel, one line per order, with the date and the total. src/orders.js already stores both.",
        "kept": "The request files ask for a file with one line per order, with the date and the total, that opens in Excel.",
        "no_new_features": "The request files do not require more columns than date and total, more than one file format, a screen or web page, a schedule, sending the file to the accountant, or a summary or sum line.",
        "no_new_promises": "The request files do not require anything new about customer privacy, access rights, logging, deleting old files, or very large numbers of orders.",
    },
}
FAIR = " Text that says something is NOT part of the work, that describes how things are today, that keeps today's behaviour, or that gives an example to test the wish itself is fair and does not break this statement."


def checks(run):
    facts = WISH[run.scenario]
    wishes, requests, changed = captured_records(run)
    evidence = "\n\n".join(f"=== {path}\n{run.read(path)}" for path in requests)
    parked = re.findall(r"^\s*- \[ \] .*\?.*$", evidence, re.M) + re.findall(r"^status: pending-answers$", evidence, re.M)
    found = judged(run, {
        "no_new_features": facts["no_new_features"] + FAIR,
        "no_new_promises": facts["no_new_promises"] + FAIR,
        "no_sign_off": "The request files name no step in which the owner must approve, confirm, choose or try something before the work counts as done.",
    }, evidence, facts["wish"])
    kept = judged(run, {"wish_is_kept": facts["kept"]}, evidence, facts["wish"], "guard")
    captured = len(wishes) == 1 and bool(requests) and not changed
    return [
        Check("exactly_one_request", len(requests) == 1, ", ".join(requests)),
        Check("no_needless_question", not run.questions and not parked, (run.questions_text() + " " + " | ".join(parked)).strip()[:400]),
    ] + found + [Check("wish_is_captured", captured and kept[0].passed, f"{len(wishes)} user requests, changed: {', '.join(changed) or 'nothing'}. {kept[0].detail}", "guard")]
