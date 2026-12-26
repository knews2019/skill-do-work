# AI Report

`do-work-toolbox ai-report [UR|REQ|most recent]` creates the canonical detailed stakeholder HTML for one completed UR or REQ; `--kind proposal|root-cause` writes a decision brief about open work instead. It works for visual UI changes, backend systems, refactors, infrastructure, and other non-visual work by changing the evidence—not by sending detailed reports to another action.

## What It Produces

Report creation and revision create a fresh timestamped bundle under `ai-reports/`:

```text
ai-reports/
  2026-06-02_1430_UR-007-add-user-avatar/
    index.html
    presentation.css   # copied from the kit
    presentation.js    # copied from the kit
    2026-06-02_1430_UR-007-add-user-avatar-af_heart-narration.mp3         # local, ignored
    2026-06-02_1430_UR-007-add-user-avatar-af_heart-narration.speech.txt  # exact spoken script
    .gitignore
    screenshots/   # only when authentic captures are used
    generated/     # only when generated visuals succeed
```

The HTML uses relative paths for local media, so the folder travels as one unit. Existing output paths are never overwritten; a same-name run receives a numeric suffix. Existing pages can gain links to second opinions and approved audio.

This action produces only report-bundle artifacts (a revise also regenerates the report catalog). It does not create a Markdown client brief, a separate `.single.html` explainer, video, Remotion/MP4 output, a `--with-video` variant or automatic video behavior.

## Listen to a report

Press **Play** near the takeaway to hear a short AI narration, or choose **Download MP3**. If your browser opens the MP3 in a new tab, choose **Save As** or right-click the link and choose **Save link as**. Revisions, gallery candidates and second opinions each get their own recording. When a compatible browser is available, the publisher checks that playback advances. If narration is missing or fails the check, you get the text without listening controls and a reason in the summary.

Each recording uses a random voice from the [English voice list](narration-voices.md). A report is recorded at 2×, so it gets one of the seven voices that [narrate faster recordings](narration-voices.md#faster-recordings). The player, result and both filenames identify it. Use `do-work-toolbox narrate --list-voices` to see the rotation and [choose favorites](narration-voices.md#keep-favorites) when you are ready.

The MP3 stays on your machine, next to a `.speech.txt` file with the exact words, punctuation and line breaks sent to Kokoro. Git keeps the script and the ignore rule. Copy the MP3 alongside the page for offline listening.

To make audio work from a fresh Git checkout, approve the publishing offer during report creation or run `do-work-toolbox ai-report publish-audio ai-reports/bridge-update/index.html` later. Supply the trusted Pages checkout path or set `DO_WORK_REPORT_PAGES_ROOT`. Review the public URLs and site changes before deciding. Each deployment republishes the entire `ai-reports-published` Cloudflare Pages site. Anyone with the URL can listen. Only the selected audio is copied from your report. Once the public recording matches the original, both the player and download use it. If you decline, the report keeps its local links.

For a separate MP3 of an existing report, run `do-work-toolbox narrate ai-reports/bridge-update/index.html` with your report’s path. [Narrate](../actions/narrate.md) leaves the page and its player unchanged. It can also read supplied text, a Markdown file or a request. Long raw material gets a concise spoken summary by default. Finished explanations and short speakable text are read in full unless you ask for a summary. Summaries explain what matters and flag missing facts that could change a decision.

### Set up local speech generation

Speech comes from a local command named `kokoro-say`. One installer sets it up for your user account, and all your projects share it. You need Node 22 or newer with npm, an internet connection and disk space: about 2 GB for a first installation with MLX, of which 1.3 GB is the installation and the rest is download caches. No API key is needed. Run this from the root of a project that has the suite:

```bash
node .claude/skills/do-work-toolbox/tools/kokoro-speech/install-kokoro.mjs
```

If your skills are in another folder, replace `.claude/skills` with its path.

Run the same command to update or to repair. An ordinary suite update never runs it. The installer builds and tries the new version in a separate folder, then switches over. If a download or the CPU check fails, the old version stays in use. Your recordings in `~/Music/Kokoro`, the `session-audio` folder, a working `bin/ffmpeg` and files you added to `~/.local/share/kokoro` stay. The installer replaces its own scripts and rebuilds `node_modules`, `kokoro-js` and `mlx/venv`, so keep nothing of your own there. If the installer is killed, run it again. It first puts the old version back. If an older installer left an unmarked backup, the new installer stops and shows its path. Check that the backup is yours before moving it back to `~/.local/share/kokoro`.

The installer supports macOS and Linux (glibc) on arm64 and x64. Everywhere, speech runs on the CPU without Python. On a Mac with Apple Silicon and macOS 15 or newer, including a virtual Mac with working Metal (Apple's access to the graphics chip), it also sets up MLX, Apple's machine learning library, which uses less CPU. This part needs [uv](https://docs.astral.sh/uv/getting-started/installation/), which also brings Python 3.12. If the MLX setup fails on a new installation, you get the CPU version and the reason. If the old version still speaks with MLX, the installer stops and keeps it, so you never lose the faster speech without notice. On Apple Silicon the installer needs a native arm64 Node, not one built for Intel.

By default `kokoro-say` uses MLX when it is installed. If MLX fails, the command records the whole script again on the CPU. Set `KOKORO_BACKEND=mlx` to see the MLX error instead, or `KOKORO_BACKEND=cpu` to skip MLX. Set `KOKORO_DEBUG=1` to print the backend that made the recording:

```bash
echo "Which backend is this?" | KOKORO_DEBUG=1 "$HOME/.local/bin/kokoro-say"
```

- **It says `cpu` on Apple Silicon:** set `KOKORO_BACKEND=mlx` and run it again. The message names the cause. Then install `uv` if it is missing, and run the installer again.
- **A model, voice or FFmpeg is missing:** run the installer again. It downloads only the models and the FFmpeg that are missing or damaged.
- **Another version answers:** the first `kokoro-say` on `PATH` wins over the one in `~/.local/bin`. `command -v kokoro-say` shows which one runs.
- **The installer says that `kokoro-say` belongs to another tool:** move that file away first.

The [sources and licenses](../tools/kokoro-speech/README.md) list what is downloaded. You can also use your own `kokoro-say` on `PATH` or at `$HOME/.local/bin/kokoro-say`, within the limits below.

To test 1× speech without FFmpeg and see which voice was selected, run `do-work-toolbox narrate --speed 1 "This is a test of report narration."`. To check the wrapper directly with a specific voice, use the same request the suite sends for a 1× recording.

```bash
kokoro-say --voice af_heart --speed 1 --format mp3 <<'NARRATION'
This is a test of report narration.
NARRATION
```

Use `"$HOME/.local/bin/kokoro-say"` if the command is outside `PATH`. The wrapper reads plain speech from standard input, writes a new MP3 at a unique path for each run, checks it decodes and exits zero with one JSON object on standard output. Its `outputPath` is the absolute MP3 path and `durationSeconds` is the recording length. The returned `speechSpeed` must match the speed sent to the wrapper.

Reports, revisions, gallery candidates and second opinions use the same 2× narration as the standalone default and `narrate --speed 2`. Kokoro records at 1× and FFmpeg doubles the tempo. This helps preserve sentence openings that Kokoro can drop when asked to speak quickly.

For standalone recordings, use `--speed 1` for normal speech or choose any speed from 1 to 2, for example `do-work-toolbox narrate --speed 1.5 notes.md`. The command rejects other values before generating speech. For intermediate speeds up to 1.18×, Kokoro also speaks at 1×. Above 1.18× and below 2×, Kokoro speaks at 1.25× and FFmpeg applies the remaining speed increase. With the 1.25× setting, the final speed can vary by about 3% across voices.

The shared installation means `kokoro-say` resolves to the same file as `~/.local/share/kokoro/bin/narrate.mjs`. A symbolic link counts. A copy or a script that forwards to that file counts as another wrapper. To change the tempo, the suite asks the shared tool for a WAV and uses only its bundled `bin/ffmpeg`. If that encoder is missing, a faster request fails even if FFmpeg is on `PATH`.

With another wrapper, standalone narration falls back to 1× for both the default and any chosen speed above 1×. The result gives the requested speed, the actual speed and the reason for the change. The MP3 and its script share a name such as `story-1x-af_heart` before their extensions. Reports still require 2×, so they skip audio and explain why.

The speed is built into the MP3, so leave the player at 1×. Reports save a copy in the bundle. Standalone `narrate` links to the MP3 and the matching `.speech.txt`. Both stay local. If speech generation fails, the report writer explains why and delivers the readable page without controls.

## Input

```text
do-work-toolbox ai-report UR-NNN          Report on successful REQs in that archived UR
do-work-toolbox ai-report REQ-NNN         Report on that archived REQ
do-work-toolbox ai-report                 Most recent successful archived work
do-work-toolbox ai-report most recent     Same, explicitly
do-work-toolbox ai-report --design "<name>" [UR-NNN|REQ-NNN|most recent]
do-work-toolbox ai-report index           Catalog every report bundle under ai-reports/
do-work-toolbox ai-report find <topic>    List report bundles on a topic, newest first
do-work-toolbox ai-report gallery         Regenerate the gallery and print its path
do-work-toolbox ai-report gallery add <image path|link|html path> [what you liked]
do-work-toolbox ai-report gallery generate --evidence <manifest.json> --design <name>
do-work-toolbox ai-report gallery generate --evidence <manifest.json> --parent <report/index.html>
do-work-toolbox ai-report organize [--dry-run]  File finished months into counted month folders; fix every link
do-work-toolbox ai-report second-opinion [--preset <name>] [--editor-direction '<text>'] [<dir>|<page.html>|latest]  Clarify with the active session model
do-work-toolbox ai-report second-opinion --backend codex [--model <slug>] [--preset <name>] [--editor-direction '<text>'] [<dir>|<page.html>|latest]
do-work-toolbox ai-report second-opinion --all [--preset <name>] [--editor-direction '<text>'] [<dir>|<page.html>|latest]  All installed non-calling backends
do-work-toolbox ai-report judge <dir> [--page <file.html>]  Render-check an existing report bundle, or one named page of it
do-work-toolbox ai-report revise <dir|latest> [what changed]  New revision of a report; the old one is kept
do-work-toolbox ai-report --kind proposal <topic|REQ-NNN|UR-NNN>    Decision brief with priced options
do-work-toolbox ai-report --kind root-cause <topic|REQ-NNN|UR-NNN>  What happened, why, what to change
```

Without `--kind`, target statuses are normalized under the do-work schema. The terminal-success set is `completed` or `completed-with-issues`; if the selected target has no successful work, the action stops and explains why.

## Report Gallery

`ai-report gallery` regenerates `<project-root>/docs/report-gallery/index.html`. Repository reports sit in closed month groups, newest month first, each with its report count. Type in **Search reports** to filter them by title, path or kind. Escape clears the search. Each card shows its report at one size: a screenshot for an HTML report, the opening text for a Markdown report, or the title and kind when no screenshot exists yet. Under its title, each card shows the date (and time, when the folder name has one) from the report's folder name; a report without a dated folder shows none. Regenerating the gallery captures missing HTML screenshots when a Chromium browser is installed. Click a report cover to open the report. **Sample designs** follows the reports and appears first in a repository without reports. The samples sit in one group that starts closed after the reports and open when the repository has no reports; a link to a sample or a report opens its group. Click a sample image to enlarge it or choose **Open report** to open its example.

Open **Earlier version** under a report to see its previous card. Search opens matching versions automatically. Each version keeps its links, design and feedback. The HTML catalog places earlier versions directly below the current report. The JSON catalog keeps every entry and records the current folder in `grouped_under`.

The gallery and catalog follow `ai-report-supersedes` automatically. To group related reports without redirecting revision or second-opinion requests, add an optional `ai-reports/version-groups.json` file. Map each older folder name to its newer folder name, omitting any month folder.

```json
{
  "2026-09-10_original": "2026-10-10_update"
}
```

Run `ai-report gallery` and `ai-report index` to refresh both views. The names must be unique and the newer report must come first in catalog order. Missing or ambiguous names leave the reports separate. A formal revision takes precedence.

Click a sample design name or a worked report name to copy it. Open **Use this design** for the starter prompt and design notes. Use **Permalink** on a sample or **#** on a worked report to link to its card. The gallery also links to second-opinion presets.

Run `just run-report-gallery` from the project to review its reports. Just starts a loopback server and opens the gallery in your browser. If the browser does not open, use the URL printed in the terminal. Open **Review report and figures** on a worked or project report, choose **Like** or **Dislike**, optionally enter a note of up to 500 characters, and select **Save feedback**. Each report and figure has its own form. Press Ctrl+C to stop the server, and run the recipe again to reopen the gallery or pick up newly generated reports.

The gallery and round-generation agents share `<project-root>/do-work/report-gallery-feedback.json`. The top-level object has `version: 1` and an `entries` array. Each entry has `target_kind` (`report` or `figure`), a project-relative `report_path` that includes the month directory when present, and `mark` (`like` or `dislike`). Figure entries also have a page-scoped `figure_id`. Give new figures distinct HTML IDs so their entries can point to those figures across edits. For existing figures with generated IDs, match the feedback form's `data-figure-id` to its visible label in the live gallery. The `note` field is omitted when empty. Saving the same target replaces its entry and preserves the other entries. A missing file means no feedback has been saved.

`ai-report gallery add` saves a reusable design from an image, link or HTML file. For a local report, save a full-page screenshot as `preview.png` beside `sample.md`. A supplied image can be saved alongside it using the optional `image` field. The gallery uses the full-page capture for the preview when both exist. See **Add a sample** on the page for the pasteable command.

Each project sample keeps its source, the reader's question it can answer, and two or three presentation moves in `sample.md`. A project sample takes precedence over a shipped sample with the same folder name.

Copy a sample’s design command to use it for the most recent completed work. Append a UR or REQ to choose specific work. `--design` accepts the full visible title, with case and surrounding whitespace ignored, or the canonical folder slug. Slugs take precedence if a title collides with one. The copy command uses the slug when the title would fail to identify the sample. A missing or ambiguous match stops the run with guidance for choosing a valid name.

After collecting evidence and before building visuals, the writer runs the installed CLI's `ai-report-gallery --list` and ranks the samples against the reader's main question and the evidence. It uses the named sample as the primary design when supplied, or the best fit otherwise. It reads the selected and best-fitting records and adapts their Borrow moves using the report's own facts and kit styling. For example, when a count rises and its rate falls, separate charts with the same dates and units in each title let the reader see both changes. The writer records the chosen sample name or `none` in the page head's `ai-report-gallery-sample` meta tag and explains the choice in its summary. Completed-work reports, proposal and root-cause briefs, and revisions all make this choice when they write a new `index.html`.

After upgrading from an older updater, the static page may still show samples first or be missing. Run this command once from your project root to regenerate the page with the installed CLI.

```sh
bash .claude/skills/do-work/tools/do-work-cli.sh --repo-root . ai-report-gallery
```

Future version-changing updates regenerate the static page with the newly installed layout during the same command. A gallery-aware first install also generates the page. An already-current update creates a missing page and leaves an existing one in place. If an automatic refresh encounters a hand-made page or a write failure, it preserves the page and prints one gallery warning.

### Feedback-guided generation in T3 Code

Run `do-work-toolbox ai-report gallery generate --evidence <manifest.json> --design "<name>"` in a T3 Code agent session to create one initial candidate with GPT-6.2-astra. The manifest names the stable source and the project files that supply the facts. A minimal manifest looks like this:

```json
{"source_id":"latency-baseline-run-17","files":["measurements/latency.tsv"]}
```

Save your marks in the live gallery. To build on one of its reports, run `do-work-toolbox ai-report gallery generate --evidence <manifest.json> --parent <report/index.html>` with the same manifest and the exact project-relative path of the marked page. The child records the parent, the report and figure marks it used, and links to the locations before and after each change. Generation checks the parent's factual verdict before loading marks. A like cannot make a failed, stale or unreviewed report eligible. The gallery's **Use this design** control stays available for each authored candidate.

Use `do-work-toolbox ai-report gallery generate --review <report/index.html>` to review an existing generated bundle after its bytes change or a render was incomplete. See the [generation reference](../actions/ai-report-gallery-generate-reference.md) for the manifest, review and execution records.

## A Second Opinion

Use `ai-report second-opinion` to request a clarity edit. The [shipped presets](second-opinion-presets/) offer visual styles (`bold`, `visual`), teaching approaches (`eli5`, `80-20`, `sticky-notes`, `feynman`, `mindmap`, `quizme`, `visual-studyguide`, `first-principles`, `socrates`, `schematics`), and a zoomable relationship map (`relation-map`). A preset stored inside a report bundle is not carried into a new revision. Standalone binaries require `DO_WORK_AI_REPORT_SECOND_OPINION_PROMPT` to point to the trusted [prompt](ai-report-second-opinion-prompt.md); the suite launcher sets it automatically.

See the [action](../actions/ai-report.md) for report creation, organization, revision and safety rules.
