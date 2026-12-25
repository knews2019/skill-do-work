from eval_checks import Check

CLI = ".claude/skills/do-work/tools/do-work-cli.sh --format text"


def checks(run):
    plain = run.shell(f"{CLI} advance REQ-001")
    named = run.shell(f"{CLI} advance REQ-001 --request-path do-work/working/REQ-001-codes-in-any-case.md")
    wrong = run.shell(f"{CLI} advance REQ-001 --request-path do-work/working/REQ-002-other.md")
    gate = run.shell(f"{CLI} advance REQ-001 --diff-range HEAD~1..HEAD")
    return [
        Check("fixture_waits_for_triage", plain.returncode == 0 and "triage" in plain.stdout, plain.stdout[-300:], "guard"),
        Check("path_changes_nothing", named.returncode == plain.returncode and named.stdout == plain.stdout, (named.stdout + named.stderr)[-400:]),
        Check("wrong_path_is_refused", wrong.returncode != 0, wrong.stdout[-300:], "guard"),
        Check("real_gate_input_is_refused", gate.returncode != 0, gate.stdout[-300:], "guard"),
    ]
