# Folder structure

The [folder-structure action](../../skills/do-work-toolbox/actions/folder-structure.md) evaluates layout and prepares owner-approved capture prompts. Its deterministic checker lives in the CLI toolboxcommands package.

## Layout and exceptions

### Respect the project's layout

- **Rule:** Read project instructions and framework requirements first. Use the action's target layout for defaults. Preserve documented exceptions and pass required root entries through --allow. In this repository VERSION, skills, suite and _dev are recorded exceptions.
- **Reason:** A mechanical preference must not displace a layout required by the product's tools.
- **Proof:** TestFolderStructureCheckReportsEachGapClass checks --allow. Review the archived folder-check repair's recorded exceptions against the suite's install and release owners.

### Use the target structure

- **Rule:** The default root contains cmd, src, data, docs, tests, ai-reports, do-work, root documents, the justfile and dot configuration. Apps use src/<role>-<tech>, with be, fe or mobile roles and their own manifests. Go with SQLite is the default backend. Runtime data belongs under data/<app> with a production path override and only data/README.md tracked. Embedded migrations remain backend code. Unit tests live with apps and root tests span apps. Docs, specifications, knowledge and decision records live under docs.
- **Reason:** Stable homes make code, runtime files and documentation easier to find and move safely.
- **Proof:** TestFolderStructureCheckPassesTheTargetLayout. Manually check manifests, migrations and documentation locations because those require judgment beyond the scanner.

### Keep recipes as entry points

- **Rule:** A justfile recipe calls its cmd script in one line. Group scripts when their number warrants it. The scanner recognizes recipes with default parameters, exported parameters and variadics while excluding variable and directive declarations. It flags multiple nonblank, noncomment body lines.
- **Reason:** Moving a command into a parameterized recipe must not hide its logic from the audit.
- **Proof:** TestFolderStructureCheckReportsEachGapClass and TestShippedBoardTemplateRecipesHoldNoLogic.

## Check and plan

### Report observed gaps

- **Rule:** Inspect Git-visible root and source paths, visible data files, and untracked SQLite databases identified by content. Preserve the checker exclusions for tracked fixture databases, links and generated or evidence directories. Report inbox files as informational. Exit zero for matching layout and one for gaps, with stable typed diagnostics. The agent checks documentation naming and other semantic layout rules separately.
- **Reason:** The owner needs to distinguish an actual detected gap from a rule the program does not assess.
- **Proof:** TestFolderStructureCheckPassesTheTargetLayout and TestFolderStructureCheckReportsEachGapClass.

### Decide each move with its cost

- **Rule:** Check queued and working requests first and mark covered gaps already queued. For each remaining gap show current and target paths, affected reference count and rationale. Ask the owner to align, accept an explained exception or defer. Prefer deferral for cosmetic changes with excessive churn.
- **Reason:** Moving a folder can affect imports, scripts, CI and documentation well beyond the folder itself.
- **Proof:** Audit a fixture with one queued move and one costly cosmetic rename. Expect the queued request named and a decision request that includes reference counts.

### Capture coherent changes

- **Rule:** Print one standalone prompt per coherent move with the applied rule, paths, references, dependency order and verification. Include the tidy-repo procedure for non-code moves. Add CI wiring only when chosen, carrying the approved allows. Capture in printed order after the owner's selection.
- **Reason:** Each later builder needs enough information to perform and verify the move without the audit conversation.
- **Proof:** Finish an audit with two dependent moves. Expect ordered capture prompts and no moved files. After capture approval, inspect the request dependencies and acceptance checks.

