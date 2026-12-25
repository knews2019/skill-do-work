# Agent-Instructions Action

> **Part of the do-work-toolbox skill.** Keep a project's agent rules in one file: `AGENTS.md` holds all the text, and `CLAUDE.md` holds the single line `@AGENTS.md`. Codex and other tools read `AGENTS.md` directly, and Claude Code loads it through that line. It lives in toolbox because it is an optional repository utility, like `actions/tidy-repo.md`.

Typing the command is the approval. The only question to ask is how to settle two rules that contradict each other.

## When to Use

**Use when:**
- `CLAUDE.md` holds the rules, and `AGENTS.md` is missing or only says "read CLAUDE.md"
- Both files hold rules, and they repeat each other or drift apart

**Do NOT use when:**
- The user wants the rules shortened or rewritten. This action moves text and does not edit it.
- Other files are in the wrong place → use `actions/tidy-repo.md`

## Steps

### Step 1: Read the current state

Work at the Git root. Read both files completely, and check `git status --short -- CLAUDE.md AGENTS.md`.

- **`CLAUDE.md` is only `@AGENTS.md`, and `AGENTS.md` does not point back:** already arranged. Say so and stop.
- **Neither file exists:** there is nothing to arrange. Say so and stop.
- **Either file has uncommitted changes:** stop and ask the user to commit them first. Step 4 compares the result with the last commit, and an undo must not lose their edits.
- **A setting forbids editing `CLAUDE.md`** (for example a deny rule in `.claude/settings.json`): the owner locked the rules on purpose. Do not go around it. Stop, name the setting, and say that `AGENTS.md` needs the same lock after the move.
- **One file is a symlink to the other:** the text exists once. Remove the link, treat that file as missing, and continue. The do-work installer refuses to write through a symlink.

### Step 2: Write `AGENTS.md`

Build it in this order:

1. The full text of `CLAUDE.md`.
2. The text of `AGENTS.md` that `CLAUDE.md` does not already say.

Then apply these rules:

- Drop a line whose only job is to send the reader to the other file, such as "READ CLAUDE.md" or `@AGENTS.md`. Left in, the two files point at each other.
- Copy a block between a tool's markers (for example `<!-- >>> do-work:communication-style >>> -->`) whole, with its markers. When both files hold the same block, keep the `CLAUDE.md` copy only: the tool that owns it refreshes one copy.
- Only some tools load an `@path` line. Where the rules import another file that way, keep the line and add in plain words that the reader must open that file.
- When two rules contradict each other, show both to the user and ask which one stays before you write either file.

### Step 3: Write `CLAUDE.md`

Its whole content is one line. The `@` matters: a plain Markdown link does not load the file.

```text
@AGENTS.md
```

### Step 4: Check that no rule was lost

Run this at the Git root. It prints every line of the old files that is not in the new `AGENTS.md`.

```bash
for instructions_file in CLAUDE.md AGENTS.md; do
  git show "HEAD:$instructions_file" 2>/dev/null
done | grep -vxFf AGENTS.md
```

Each printed line must be one that Step 2 dropped or changed on purpose. Put back any other line. Printing nothing, with exit code 1, means that every line is present.

Then check that each tool-owned begin marker appears once in `AGENTS.md` and never in `CLAUDE.md`.

### Step 5: Fix what reads the old file

Search the project for `CLAUDE.md`. Skip `do-work/`, `ai-reports/`, `.claude/skills/` and dependency folders.

- A script, test or CI job that reads the text of the root `CLAUDE.md` → point it at `AGENTS.md`.
- A link to a heading inside it (`CLAUDE.md#some-heading`) → point it at `AGENTS.md`.
- A setting that protects `CLAUDE.md` in another tool or hook → add the same protection for `AGENTS.md`, because the rules live there now.
- A plain link to the file still works. Leave it.

Leave a `CLAUDE.md` in a subfolder alone and name it in the report. The one in the knowledge base folder is that tool's own schema file and must stay.

### Step 6: Report

Say in plain words what each file holds now, which lines were dropped or merged, and what else changed. When `AGENTS.md` is larger than 32 KB, say that Codex by default reads only the first 32 KB. Say that later do-work updates keep this arrangement.

Commit as the project's own rules say. When they say nothing, do not commit, and end with `do-work commit` as the next step.
