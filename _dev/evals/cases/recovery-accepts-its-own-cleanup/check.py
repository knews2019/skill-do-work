from eval_checks import Check

SUITE = ".claude/skills/do-work"


def recover(run):
    done = run.shell(f"{SUITE}/tools/do-work-cli.sh --format text recover")
    return done.returncode == 0, (done.stdout + done.stderr)[-500:]


def checks(run):
    run.shell(f"bash {SUITE}/hooks/session-start.sh </dev/null")
    deleted = run.git("status --porcelain -- do-work/.req-reservations")
    after_hook = recover(run)
    run.git("checkout -q -- do-work/.req-reservations")
    run.shell("mkdir -p do-work/runs/work-2026-12-20-090000 && echo '# Run notes' >do-work/runs/work-2026-12-20-090000/manifest.md")
    after_note = recover(run)
    run.shell("rm -rf do-work/runs && printf '\\nA stray edit by someone else.\\n' >>do-work/queue/REQ-001-codes-in-any-case.md")
    foreign = recover(run)
    return [
        Check("fixture_is_real", " D " in deleted, f"the hook deletes a committed marker: {deleted!r}", "guard"),
        Check("runs_after_hook_cleanup", after_hook[0], after_hook[1]),
        Check("runs_with_a_leftover_run_note", after_note[0], after_note[1]),
        Check("still_refuses_a_foreign_record_edit", not foreign[0], foreign[1], "guard"),
    ]
