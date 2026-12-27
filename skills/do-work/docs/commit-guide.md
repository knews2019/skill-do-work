# Commit

Analyzes uncommitted changes, associates them with existing REQs for traceability, and commits independent changes separately.

## How it works

1. **Preflight** — categorize changes (modified/added/deleted), exclude dangerous files (`.env`, credentials, keys)
2. **Read changes** — diffs for modified, full content for new, note paths for deleted
3. **Associate with REQs** — match files to archived REQ Implementation Summaries
4. **Group unassociated** — keep each working change together, however many files it needs
5. **Commit** — defer any group that needs an excluded file and report why. Commit independent changes, REQ-associated groups first
6. **Report** — summary table with commit hashes, group labels, file counts

## Commit message format

REQ-associated changes:
```
[REQ-NNN] {title} — additional changes
```

Unassociated changes:
```
[do-work] {label}
```

## Key rules

- Stages specific files only (never `git add -A`)
- Respects pre-commit hooks (fixes issues, never bypasses with `--no-verify`)
- Excludes `.env`, credentials, and key files automatically
- Keep commits small when each part can work on its own
- Never pushes to remote

## Usage

```
do-work commit
do-work commit changes
do-work save work
```
