# UI Review Action

> **Part of the do-work-toolbox skill.** Validates UI quality against design best practices without making changes. Read-only audit that produces a structured findings report. User-facing walkthrough: [`docs/ui-review-guide.md`](../docs/ui-review-guide.md).

## When to Use

**Use when:**
- A UI-focused REQ just finished building and you want a design-quality check before calling it done.
- The user asks to "validate", "audit", or "review" a UI surface, component directory, or prime file scope.
- A feature looks functional in code review but the rendered result may have spacing, typography, or accessibility issues.

**Do NOT use when:**
- The change has no UI surface (pure backend, CLI, or infrastructure).
- The user wants to *build* or *fix* UI — this action is read-only.
- See `SKILL.md` routing table for sibling action selection.

## Input

The user specifies what to review. Accepted formats:

- **File paths**: `do-work-toolbox ui-review src/components/Header.tsx`
- **Directory paths**: `do-work-toolbox ui-review src/pages/`
- **Prime file references**: `do-work-toolbox ui-review prime-dashboard`
- **Combined**: `do-work-toolbox ui-review prime-auth src/components/`
- **No arguments**: Interactive — list UI-relevant files and ask the user what to review

## Steps

### Step 1: Resolve Scope

Parse the arguments to determine which files to review.

**Prime file references**: Read the referenced prime file(s) and collect all files they reference.

**Directory paths**: Glob for UI-relevant source files — `*.tsx`, `*.jsx`, `*.vue`, `*.svelte`, `*.html`, `*.css`, `*.scss`, `*.module.css`, `*.styled.*`. Skip `node_modules/`, `dist/`, `build/`, `.next/`, vendored files, and generated files.

**No arguments**: Look for UI-related files in the project. List candidate directories (e.g., `src/components/`, `src/pages/`, `app/`, `src/views/`) and ask the user which scope to review. If only one candidate, proceed with it.

Combine all resolved file paths into a single deduplicated list. This is the **review scope**.

### Step 2: Load Design Context

1. **Read `../../do-work/crew-members/ui-design.md`**. This provides the 6-phase design checklist, heuristic review criteria, accessibility baseline, and implementation patterns.

2. **Check for `frontend-design` skill**: Look for `.claude/skills/frontend-design/SKILL.md`. If it exists, read it and incorporate its aesthetics criteria into the review. If not installed, note this in the report as a recommendation but proceed without it.

3. **Check for project design tokens**: Look for existing design system files — `tailwind.config.*`, `theme.*`, `tokens.*`, `design-system.*`, CSS custom properties files, or equivalent. These establish the project's design language and serve as the baseline for consistency checks.

4. **Check for browser/visual verification tools** (in this order):
   - **Playwright CLI (`playwright-cli`)**: Check if `playwright-cli` is available — run `playwright-cli --help 2>/dev/null` or check for it in `node_modules/.bin/`. This is the preferred tool for visual verification (Step 4). It's token-efficient, supports headed/headless modes, parallel sessions, and screenshots via simple CLI commands.
   - **Bowser skill**: Check if `.claude/skills/playwright-bowser/SKILL.md` exists from the project root. If available, use it — it wraps `playwright-cli` with session management and viewport configuration.
   - **Neither available**: Note in the report that visual verification was skipped. Recommend installing via do-work:
     ```
     do-work-toolbox install bowser
     ```
     This installs both `playwright-cli` (global) and the Bowser skill (project-scoped) from https://github.com/disler/bowser. Playwright CLI enables rendered-page checks — screenshot comparison, actual color contrast measurement, responsive viewport testing, and accessibility audits — that static code analysis alone cannot provide.

5. **Read the scoped files**: Read all files in the review scope. For large scopes (>20 files), prioritize component files and page/view files over utility/helper files.

### Step 3: Review design and accessibility

Review the six phases, accessibility baseline and implementation patterns in `../../do-work/crew-members/ui-design.md`, applying the project design language. Also check for generic AI-looking defaults (purple gradients, centered heroes and generic card grids), redundant ARIA on semantic elements, and unnecessary `!important`, deeply nested selectors and inline styles.

#### Automated Accessibility Tooling

Before or alongside the manual checks above, check if the project has automated accessibility tooling configured. These catch issues systematically that manual review may miss:

| Indicator | Tool | What It Catches |
|-----------|------|-----------------|
| `eslint-plugin-jsx-a11y` in `package.json` or `.eslintrc` | eslint-plugin-jsx-a11y | Missing alt text, invalid ARIA, non-interactive element handlers, missing form labels |
| `@axe-core/react` or `react-axe` in dependencies | axe-core (runtime) | Contrast violations, missing landmarks, duplicate IDs, ARIA misuse — in the rendered DOM |
| `axe-core` in dev dependencies, `@axe-core/cli` | axe-core (CLI) | Same as above, runnable from terminal: `npx axe http://localhost:3000` |
| `pa11y` in dependencies or CI | Pa11y | WCAG 2.1 AA automated checks against rendered pages |

**If tools are configured:** Run them and include findings in the report. Tool-caught issues go in the findings table under Interaction & Accessibility with a note that they were tool-detected.

**If no tools are configured:** Note this in the report as a recommendation. For projects with UI, `eslint-plugin-jsx-a11y` (static, zero-config with most ESLint setups) and `axe-core` (rendered DOM, catches contrast and landmark issues) cover the most ground with the least effort.

### Step 4: Visual Verification (if browser tools available)

If Playwright CLI or the Bowser skill was detected in Step 2.4, use it to validate the rendered UI. If neither is available, skip this step entirely — the code-level review (Step 3) stands on its own.

**If the app can be started** (check for `dev`/`start` scripts in `package.json`, or a running dev server):

1. **Launch the app** if not already running. Use the project's dev server command (e.g., `npm run dev`, `yarn dev`).

2. **Screenshot at key breakpoints** — capture the scoped pages/components at three viewports. Derive a session name from the review scope (e.g., `ui-review-components`):

   ```bash
   # Mobile (320px)
   PLAYWRIGHT_MCP_VIEWPORT_SIZE=320x568 playwright-cli -s=ui-review-mobile open http://localhost:3000 --persistent --headless
   playwright-cli -s=ui-review-mobile screenshot --filename=ui-review-320.png
   playwright-cli -s=ui-review-mobile close

   # Tablet (768px)
   PLAYWRIGHT_MCP_VIEWPORT_SIZE=768x1024 playwright-cli -s=ui-review-tablet open http://localhost:3000 --persistent --headless
   playwright-cli -s=ui-review-tablet screenshot --filename=ui-review-768.png
   playwright-cli -s=ui-review-tablet close

   # Desktop (1280px)
   PLAYWRIGHT_MCP_VIEWPORT_SIZE=1280x800 playwright-cli -s=ui-review-desktop open http://localhost:3000 --persistent --headless
   playwright-cli -s=ui-review-desktop screenshot --filename=ui-review-1280.png
   playwright-cli -s=ui-review-desktop close
   ```

   If using the Bowser skill, follow the same session pattern — it wraps `playwright-cli` with the same commands.

3. **Accessibility audit** — use `playwright-cli` to run JavaScript-based accessibility checks on the rendered page:

   ```bash
   PLAYWRIGHT_MCP_VIEWPORT_SIZE=1280x800 playwright-cli -s=ui-review-a11y open http://localhost:3000 --persistent --headless
   # Inject and run axe-core if available, or use snapshot to inspect element structure
   playwright-cli -s=ui-review-a11y snapshot
   playwright-cli -s=ui-review-a11y close
   ```

   The snapshot output reveals the rendered element tree — check for missing labels, heading hierarchy, ARIA attributes, and interactive element roles. This catches issues that static code analysis misses.

4. **Visual checks on rendered output**:
   - Do elements overlap or overflow at any breakpoint?
   - Are fonts actually loading (not falling back to system fonts unexpectedly)?
   - Are images/icons rendering correctly?
   - Does the layout break at any viewport width?
   - Are interactive elements (dropdowns, modals, tooltips) positioned correctly?

5. **Add findings** from visual verification to the report under the Visual Verification category in Step 5. Include screenshot file paths as evidence where relevant.

6. **Clean up sessions** — always close all review sessions when done:
   ```bash
   playwright-cli close-all
   ```

**If the app cannot be started** (no dev server, build errors, missing dependencies):

Note in the report that visual verification was attempted but the app could not be started. Include the error. This is not a failure of the review — the code-level analysis is still complete.

### Step 5: Synthesize Report

Compile all findings into a structured markdown report. **Do not modify any files** — output the report only. The header's `**Date**` is the current **UTC** calendar date — the date-only shape in the Timestamp rule (`../../do-work/actions/work-reference.md`).

```markdown
# UI Review Report

**Scope**: [list of reviewed files/directories]
**Date**: [today's UTC date]
**frontend-design skill**: [Installed / Not installed — recommend `do-work-toolbox install ui-design`]
**Visual verification**: [Playwright CLI / Bowser skill / Skipped — recommend `do-work-toolbox install bowser`]

## Summary

[2–3 sentence overview: overall UI quality, strongest areas, most pressing concerns.]

**Overall health**: [Excellent / Good / Needs Attention / Concerning]

## Findings by Category

| Number | Category | Finding | Location | Severity | Recommendation |
|---|---|---|---|---|---|
| {number} | {category} | {finding} | {file:line} | {severity} | {recommendation} |

## Severity Summary

- **High**: [count] — blocks task completion, causes errors, or fails accessibility requirements
- **Medium**: [count] — confusing UX, inconsistency, or workaround exists
- **Low**: [count] — cosmetic, polish, or best-practice improvement

## Top Priorities

[Numbered list of the 3–5 most impactful things to fix first, in priority order. Each item should reference the finding number and explain why it matters.]

## Strengths

[2–3 things the UI does well — acknowledge good patterns so they're preserved.]
```

**Severity definitions** (from `../../do-work/crew-members/ui-design.md`):
- **High**: Blocks task completion, causes user errors, or fails accessibility requirements (WCAG AA)
- **Medium**: Confusing UX but workaround exists, inconsistency across screens, missing states
- **Low**: Cosmetic polish, best-practice improvement, nice-to-have

### Step 6: Print the Capture Commands

Do not ask whether to capture the findings, and create no REQ. When the report has high or medium severity findings, end it with one ready line per logical group of related findings (e.g., all accessibility issues in one, all component inconsistencies in another):

```
do-work capture-request: [what to fix] (domain: ui-design). UI review findings: [each finding with its number, file:line and suggested fix]
```

## Rules

- **Read-only**: Do not modify any source files. The entire action is observational.
- **Be specific**: Every finding must include a file path and line number (or range). Vague findings ("the spacing feels off") are not actionable.
- **Show both sides**: When flagging inconsistency, show both the pattern and the deviation.
- **Respect the project's design language**: If the project has an established design system, evaluate against it — don't impose external preferences.
- **Don't flag what tools catch**: If a linter or formatter would catch it, skip it. Focus on design-level issues that require human judgment.
- **Proportional depth**: A 3-file review gets a focused report. A 50-file review gets broader patterns, not 50x the findings.
- **Acknowledge strengths**: A report that's all negatives is demoralizing and incomplete. Note what works.
- **frontend-design skill is additive**: If not installed, still run the full review using `../../do-work/crew-members/ui-design.md`. The skill adds aesthetic depth but isn't required.
- **Playwright CLI / Bowser skill are additive**: If not available, the code-level review (Step 3) is still comprehensive. Visual verification adds rendered-page evidence but is not a prerequisite. Always recommend `do-work-toolbox install bowser` when missing — it's high-value and low-effort.

## Verification Checklist

Before finalizing the report, verify:

- [ ] Every finding has a file path and line number (or range)
- [ ] Both sides shown for every inconsistency finding (the pattern and the deviation)
- [ ] All review steps (Structure, Visual, Component, UX Copy, Interaction, Implementation, Visual Verification) were attempted or explicitly noted as skipped with reason
- [ ] Severity counts in the summary match actual findings in the tables
- [ ] At least 1 item in Strengths section (acknowledge what works)
- [ ] No findings that a configured linter/formatter would catch
