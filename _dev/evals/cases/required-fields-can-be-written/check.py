import re

from eval_checks import Check

CLI = ".claude/skills/do-work/tools/do-work-cli.sh --format text"
RECORD = "do-work/working/REQ-001-codes-in-any-case.md"


def checks(run):
    paths = run.shell(f"{CLI} frontmatter set REQ-001 write_set '[src/discounts.js, tests/discounts.test.js]'")
    listed = re.search(r"^write_set: \[src/discounts\.js, tests/discounts\.test\.js\]$", run.read(RECORD), re.M)
    stamp = run.shell(f"{CLI} frontmatter set REQ-001 planning_at now")
    stamped = re.search(r"^planning_at: \d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$", run.read(RECORD), re.M)
    again = run.shell(f"{CLI} frontmatter set REQ-001 planning_at now")
    status = run.shell(f"{CLI} frontmatter set REQ-001 status completed")
    return [
        Check("write_set_is_written", bool(listed), (paths.stdout + paths.stderr)[:300]),
        Check("now_is_understood", bool(stamped), (stamp.stdout + stamp.stderr)[:300]),
        Check("a_stamp_is_never_replaced", again.returncode != 0, again.stdout[:200], "guard"),
        Check("status_stays_protected", status.returncode != 0 and "status: claimed" in run.read(RECORD), status.stdout[:200], "guard"),
    ]
