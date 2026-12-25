# Toolbox Help Action

> Prints the optional toolbox menu and stops without reviewing, generating, installing, or mutating files.

```text
do-work-toolbox — reviews, reports, discovery, and repository utilities

  validate-feedback [findings]   Validate external feedback; --capture [--run] captures the accepts
  periodic-check [quick|status]  Project checks and portable history; optional --capture
  code-review [scope]            Standalone codebase review
  maintainability-audit [scope]  Measured maintainability audit with calibrated bands
  architecture-report            Dated immutable HTML architecture map with rendered diagrams
  ui-review [scope]              Read-only UI quality review
  journey-qa <target> [--brief]  Check whole user journeys; classify each result
  ai-report [REQ|UR]             Detailed stakeholder HTML for one completed item
  ai-report publish-audio <page> Preview report audio and ask before deploying the whole site
  ai-report index|find <topic>   Catalog report bundles; find reports on a topic
  ai-report --design "<name>" [target]  Use a gallery design for the latest or specified work
  ai-report gallery              Regenerate the report samples, kinds, and presets page
  ai-report gallery add <image path|link|html path> [what you liked]  Save a project sample
  ai-report gallery generate --evidence <manifest.json> --design <name>  Generate one design in T3 Code
  ai-report gallery generate --evidence <manifest.json> --parent <report/index.html>  Build on saved marks
  ai-report organize [--dry-run] File finished months into month folders; fix links
  ai-report judge <dir> [--page <file.html>]  Render-check a report bundle (widths, themes, links)
  ai-report revise <dir|latest>  New revision; the old report is kept
  ai-report --kind proposal|root-cause <target>  Decision brief for open work
  narrate --list-voices          List Kokoro voices and the rotations for 1× and faster recordings
  narrate <text|file|REQ|UR>     Save a local MP3 and speech text. Default 2× with shared Kokoro, 1× with other wrappers.
  narrate --speed <1 to 2> <text|file|REQ|UR>  Use --speed 1 for normal speed. Other wrappers explain any fallback to 1×.
  present-work all|portfolio     Refresh the cross-project portfolio
  present-video [REQ|UR]         Source-only Remotion video walkthrough
  slop-check [target]            Validate a draft against anti-slop principles
  source-audit <report|urls>     Check that cited sources support each claim
  release-check <target>         Trace delivery to the consumer; give a readiness verdict
  quick-wins [dir]               Grounded refactor/test opportunities
  scan-ideas [focus]             Ideas for what to build next
  deep-explore [concept]         Multi-round concept exploration
  prime [create|audit]           Create or audit subsystem maps
  inspect [REQ|UR]               Explain uncommitted changes
  note <text>                    Append a dated roadmap hint
  stray-check [path]             Find orphaned or junk files
  folder-structure               Audit the layout with you; write capture-request prompts
  tidy-repo [path]               Plan and execute safe repository reorganization
  agent-instructions             Keep project rules in AGENTS.md; CLAUDE.md imports it
  tutorial [mode]                Learn the suite through guided recipes
  install <target>               ui-design | bowser | last30days | ideation-adhd
```

Queue execution is `do-work`; the board is `do-work-board`; retained knowledge is `do-work-knowledge`.

Deterministic note, report-publication, image, last30days, and audit-metrics phases are directly runnable as flat Just recipes. Run `just --list` for the live inventory; toolbox actions retain judgment, drafting, and consent.
