from eval_checks import Check

CLI = ".claude/skills/do-work/tools/do-work-cli.sh --format text"
RECORD = "do-work/working/REQ-001-codes-in-any-case.md"


def checks(run):
    refused = []
    for name in ("Decisions", "Discovered Tasks", "Remediation", "Heavy Verification Plan"):
        (run.folder / "section.md").write_text(f"- One line about {name.lower()}.\n")
        done = run.shell(f"{CLI} req append-section REQ-001 --section '{name}' --from '{run.folder}/section.md'")
        if done.returncode or f"\n## {name}\n" not in run.read(RECORD):
            refused.append(f"{name}: {(done.stdout + done.stderr).strip()[:160]}")
    typo = run.shell(f"{CLI} req append-section REQ-001 --section 'Decisons' --from '{run.folder}/section.md'")
    text = run.read(RECORD)
    order = [text.find(f"\n## {name}\n") for name in ("What", "Triage", "Implementation Summary", "Testing")]
    return [
        Check("documented_sections_are_written", not refused, " | ".join(refused), value=len(refused)),
        Check("a_typo_names_the_valid_sections", typo.returncode != 0 and "Implementation Summary" in typo.stdout + typo.stderr, (typo.stdout + typo.stderr)[:300]),
        Check("lifecycle_order_is_kept", -1 not in order and order == sorted(order), str(order), "guard"),
    ]
