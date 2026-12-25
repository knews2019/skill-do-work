from eval_checks import Check

CLI = ".claude/skills/do-work/tools/do-work-cli.sh --format text"


def checks(run):
    (run.folder / "plan.md").write_text("Planning not required: exploration-guided implementation.\n")
    written = run.shell(f"{CLI} req append-section REQ-001 --section Plan --from '{run.folder}/plan.md'")
    after_plan = run.shell(f"{CLI} advance REQ-001")
    estimate = run.shell(f"{CLI} advance REQ-001 -- --route B --write-set 2 --subsystems 1 --acceptance 1")
    text = after_plan.stdout + after_plan.stderr
    return [
        Check("plan_is_written", written.returncode == 0, (written.stdout + written.stderr)[:300], "guard"),
        Check("advance_does_not_refuse", "ADVANCE-EVIDENCE-MISSING" not in text and "estimate" in text, text[-500:]),
        Check("estimate_still_runs", "p50_active_minutes" in estimate.stdout + estimate.stderr, (estimate.stdout + estimate.stderr)[-500:]),
    ]
