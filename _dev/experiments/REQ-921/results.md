# REQ-921 results: CPU against MLX (2026-12-26)

**The user listened to the CPU and the MLX recording at 1× on 2026-12-26 and found both good.** No person has reported on the other recordings. A program checked decoding, length, silence, clipping and pauses. No speech-to-text run was made, because the tool that REQ-875 used was not installed.

## Summary

- MLX used 91 to 92% less processor time than the CPU for one narration, and 82% less for five at once.
- MLX was 71 to 75% faster in wall time for one narration. With five at once it was only 10% faster (see below).
- The advantage that the user reported is reproduced for processor time. It was 87% there.

Processor time is user plus system time of `do-work narrate` and all its child processes. It does not count work on the graphics chip, the host side of the virtual graphics chip, or macOS services outside that process tree.

## Environment

- The user's own installation (`~/.local/share/kokoro`, `~/.local/bin`) was not touched. All runs used scratch homes.
- Virtual Mac, Apple M4 Max (virtual), 8 logical cores, 20 GB memory, macOS 26.5.2 with working Metal.
- Node 22.23.2, Go 1.27.4, `do-work-cli` built from this branch.
- Scratch home, made by the installer. Voice `af_heart`. Text: `speech-text.txt` (10 lines, about 43 s of speech at 1×). The short text is its first two lines.
- Caches were warm: one run per backend before the timing was not counted.
- Other builders and tests ran on this Mac. The load average was 20 to 47 on 8 cores.
- The timed runs ran with the installer and command of merge `5b5e3ef08`. The repair in `6cb97aba3` changes how the command reads its input, not how speech is made.

## Command

    HOME=<home> node skills/do-work-toolbox/tools/kokoro-speech/install-kokoro.mjs
    (cd skills/do-work/tools/do-work-cli && go build -o <do-work-cli> ./cmd/do-work-cli)
    python3 _dev/experiments/REQ-921/compare_backends.py <home> <do-work-cli> <output-folder>

It took 16 minutes under this load. Every timed run forced its backend, and the pairs ran alternately (CPU, MLX, CPU, MLX). It checked the voice and speed in each file name and that each speech file equals the input.

## Times

| workload | backend | runs | wall s, median (all) | CPU s, median (all) | load before group |
|---|---|---|---|---|---|
| one narration, 1× | cpu | 3 | 69.25 (71.35, 60.34, 69.25) | 55.03 (55.49, 55.03, 54.03) | 20.3 |
| one narration, 1× | mlx | 3 | 18.25 (19.29, 18.25, 17.52) | 4.44 (4.44, 4.35, 4.52) | 20.3 |
| one narration, 1.5× | cpu | 3 | 50.40 (32.98, 50.40, 131.83) | 43.93 (43.93, 42.80, 52.08) | 41.0 |
| one narration, 1.5× | mlx | 3 | 12.84 (16.04, 12.43, 12.84) | 3.90 (4.12, 3.90, 3.82) | 41.0 |
| one narration, 2× | cpu | 3 | 47.03 (158.00, 47.03, 34.89) | 46.65 (60.99, 46.29, 46.65) | 47.2 |
| one narration, 2× | mlx | 3 | 13.84 (12.31, 13.84, 14.86) | 4.24 (4.15, 4.24, 4.54) | 47.2 |
| five at once, 2×, short text | cpu | 2 | 46.05 (36.84, 55.25) | 72.95 (69.87, 76.04) | 37.0 |
| five at once, 2×, short text | mlx | 2 | 41.22 (28.11, 54.33) | 13.11 (11.33, 14.90) | 37.0 |

The times for five at once are for the whole group.

## Recordings of the timed runs

| file | seconds | start silence s | end silence s | peak dBFS | clipped samples | pauses over 0.25 s | longest pause s |
|---|---|---|---|---|---|---|---|
| cpu-1x.mp3 | 42.79 | 0.09 | 0.16 | -2.05 | 0 | 3 | 0.32 |
| mlx-1x.mp3 | 43.02 | 0.08 | 0.16 | -2.28 | 0 | 2 | 0.32 |
| cpu-1.5x.mp3 | 29.35 | 0.08 | 0.15 | -2.36 | 0 | 0 | 0 |
| mlx-1.5x.mp3 | 29.40 | 0.08 | 0.15 | -2.38 | 0 | 0 | 0 |
| cpu-2x.mp3 | 21.43 | 0.06 | 0.09 | -2.43 | 0 | 0 | 0 |
| mlx-2x.mp3 | 21.55 | 0.05 | 0.09 | -2.43 | 0 | 0 | 0 |

A pause here is a stretch below -45 dBFS. Both backends get the same phoneme input from the same tokenizer, and the same voice style. Their lengths differ by less than 1%. That does not prove that they sound alike.

## Compared with the user's numbers

The user reported CPU time 12.86 s to 1.69 s and wall time 11.03 s to 5.96 s. The text of that run is not known.

- **Length of the text.** The long text here is longer. Three more pairs on the two-line short text at 2× gave processor time 10.71 s against 1.49 s (86% less) and wall time 8.92 s against 3.28 s (63% less), medians. The runs were 11.28, 10.71, 9.95 against 1.49, 1.36, 1.58 processor seconds. Their wall times were 8.92, 7.10, 8.92 (CPU) against 3.28, 3.15, 4.13 (MLX). The processor times are close to the user's 12.86 s and 1.69 s. These pairs ran with the repaired installer of `6cb97aba3`, at load 45 to 57.
- **Load.** The wall times here were taken at load 20 to 47. They say little about an idle machine.
- **Cold or warm.** All runs here were warm.

## Why the wall time gain was small with five at once

Processor time stayed low (13.11 s against 72.95 s), so the CPU advantage was not lost. The wall time of the two MLX runs (28 and 54 s) overlaps with the CPU runs (37 and 55 s). One MLX narration at a similar load was 3.4 times faster than the CPU. The likely cause is that five MLX processes share one graphics chip, while each also waits for a free core. This is not proven. The group ran only twice, to keep the load on the machine low.

## Other checks

`5b5e3ef08` and `6cb97aba3` name the installer version that ran. "Seen" quotes the output of that run. The commands use these short names:

    E="env -i HOME=<home> PATH=<shim>:/usr/bin:/bin TMPDIR=<scratch>"
    I="node skills/do-work-toolbox/tools/kokoro-speech/install-kokoro.mjs"
    S="<home>/.local/bin/kokoro-say"

`<shim>` holds links to `node`, `npm` and `uv`. `<shim-without-uv>` holds only `node` and `npm`.

**C1. Clean install into an empty home** (`5b5e3ef08`)

    $E /usr/bin/time -l $I

Seen: `is ready. Backend: MLX, with the CPU as fallback.`, 61 s, 1.3 GB.

**C2. Reinstall** (`5b5e3ef08`) and **upgrade with the repaired installer** (`6cb97aba3`, over an install of `5b5e3ef08`)

    mkdir -p <home>/.local/share/kokoro/session-audio
    echo keep > <home>/.local/share/kokoro/session-audio/marker
    echo keep > <home>/Music/Kokoro/old-recording.mp3
    $E $I
    cat <home>/.local/share/kokoro/session-audio/marker <home>/Music/Kokoro/old-recording.mp3

Seen both times: the same `Backend: MLX` line, then `keep` twice. For `auto` after a reinstall see C8, which recorded `Kokoro backend mlx`.

**C3. Install without `uv`** (`5b5e3ef08`)

    env -i HOME=<home2> PATH=<shim-without-uv>:/usr/bin:/bin TMPDIR=<scratch> $I
    echo "CPU check number one." | env -i HOME=<home2> PATH=<shim-without-uv>:/usr/bin:/bin TMPDIR=<scratch> \
      KOKORO_DEBUG=1 KOKORO_BACKEND=<auto|cpu|mlx> <home2>/.local/bin/kokoro-say --voice af_heart --speed 1 --format <mp3|wav>

Seen: `MLX setup failed, so speech uses the CPU: uv was not found.` and no `mlx` folder. `auto` (MP3) and `cpu` (WAV): `Kokoro backend cpu`. `mlx` (MP3): `Error: MLX is not installed.`, exit 1.

**C4. Upgrade of that install with `uv`** (`5b5e3ef08`)

    env -i HOME=<home2> PATH=<shim>:/usr/bin:/bin TMPDIR=<scratch> $I
    echo "Upgraded check number two." | <the C3 speech command with KOKORO_BACKEND=auto>

Seen: `Kokoro backend mlx`.

**C5. Direct command: WAV, MP3, JSON** (`5b5e3ef08`)

    echo "Priya counted 37 crates on May 6th." | $E KOKORO_DEBUG=1 KOKORO_BACKEND=<auto|cpu|mlx> $S --voice af_heart --speed 1 --format <wav|mp3>
    <home>/.local/share/kokoro/bin/ffmpeg -hide_banner -xerror -i <outputPath> -f null -

Seen in all six runs: one line of JSON with `outputPath`, `speechSpeed` 1 and `durationSeconds`, then a clean decode at 48000 Hz mono. `auto` and `mlx`: `Kokoro backend mlx`. `cpu`: `Kokoro backend cpu`.

**C6. Metal blocked** (`5b5e3ef08`)

    B="sandbox-exec -p '(version 1)(allow default)(deny iokit-open)'"
    echo "Sandbox check, Metal is blocked." | $B $E KOKORO_DEBUG=1 $S --speed 1
    echo "Sandbox check, Metal is blocked." | $B $E KOKORO_BACKEND=mlx $S --speed 1

Seen: `MLX unavailable, retrying on CPU. ImportError: [metal::load_device] No Metal device available.` then `Kokoro backend cpu`, exit 0. Forced: `MLX failed.` with the same cause, exit 1.

**C7. MLX weights missing** (`5b5e3ef08`). The input is the three lines `The north crane lifted 4,218 crates in 2026.`, `The second gate stayed closed for 12 days in March.` and `Priya Nandakumar will open dock B first, on May 6th.`

    mv <home>/.local/share/kokoro/mlx/model/kokoro-v1_0.safetensors <scratch>/weights.hidden
    $E KOKORO_DEBUG=1 $S --speed 1 --format wav < <three lines>
    $E KOKORO_BACKEND=mlx $S --speed 1 < <three lines>
    mv <scratch>/weights.hidden <home>/.local/share/kokoro/mlx/model/kokoro-v1_0.safetensors

Seen: `MLX unavailable, retrying on CPU. RuntimeError: [load_safetensors] Failed to open file` then `Kokoro backend cpu`, exit 0. Forced: `MLX failed.`, exit 1.

**C8. Report narration** (`6cb97aba3`, a new scratch home, installed and then reinstalled). Run with MLX, then again with the weights moved away as in C7. The smallest page used, `<project>/ai-reports/harbor-note/index.html`, inside a Git repository:

    <!doctype html>
    <title>Harbor note</title>
    <!-- report-audio-slot -->
    <p>The north crane lifted 4,218 crates in 2026.</p>
    <p>Priya Nandakumar will open dock B first, on May 6th.</p>

The speech input is the text of the two paragraphs, one per line.

    env -i HOME=<home> PATH=<home>/.local/bin:<browser-shim>:<node-folder>:/usr/bin:/bin TMPDIR=<scratch> \
      DO_WORK_NARRATION_VOICES=af_heart KOKORO_DEBUG=1 NODE_OPTIONS=--import=<scratch>/record-kokoro.mjs KOKORO_RECORD=<record> \
      <do-work-cli> --repo-root <project> --format json ai-report-narrate ai-reports/harbor-note < <speech.txt>

`do-work-cli` does not show what `kokoro-say` prints, so two recorders wrote to `<record>`. `record-kokoro.mjs` appends the arguments, stdout and stderr of the Node process:

    import { appendFileSync } from 'node:fs';
    const record = (label, value) => appendFileSync(process.env.KOKORO_RECORD, `${label}: ${value}\n`);
    record('kokoro-say arguments', process.argv.slice(2).join(' '));
    for (const name of ['stdout', 'stderr']) {
      const write = process[name].write.bind(process[name]);
      process[name].write = (chunk, ...rest) => { record(name, String(chunk).trimEnd()); return write(chunk, ...rest); };
    }

The scratch `bin/ffmpeg` was moved to `bin/ffmpeg.real` and replaced by a script that appends its arguments:

    #!/bin/sh
    echo "ffmpeg: $*" >> "$KOKORO_RECORD"
    exec "$(dirname "$0")/ffmpeg.real" "$@"

| seen | MLX | weights moved away |
|---|---|---|
| backend lines | `Kokoro backend mlx` | `MLX unavailable, retrying on CPU. RuntimeError: [load_safetensors] Failed to open file`, then `Kokoro backend cpu` |
| `kokoro-say` arguments | `--voice af_heart --speed 1 --format wav` | the same |
| length of that 1× WAV (its JSON) | 8.61 s | 8.69 s |
| last FFmpeg call | `-i pipe:0 -af atempo=2.0000 -c:a libmp3lame ... pipe:1` | the same |
| length of the report MP3 | 4.34 s decoded, `4.30 seconds at 2.00x` in the result | 4.37 s decoded, `4.34 seconds at 2.00x` |

Seen in both runs: outcome `success`; the player and the download link name the new MP3; the two hashes in the page equal `shasum -a 256` of the MP3 and the speech file; the speech file equals the two paragraphs; `ffmpeg -xerror` decodes the MP3 (48000 Hz mono); no WAV stays in `Music/Kokoro`. The publisher's muted browser playback check is part of this command.

`<browser-shim>` holds Playwright's `chrome-headless-shell` under the name `chromium`. Without it, two earlier runs were skipped: full Google Chrome needed 70 to 99 s to open an empty page at that load, with either home folder.

## Listening list

The user has checked the 1× pair. The files are not in Git. A second run made them after a restart of the Mac, with the same text and voice.

| file | listen for |
|---|---|
| `cpu-2x.mp3`, then `mlx-2x.mp3` | the first word of every sentence is whole (Maren, Priya, That, However, Repairs, Which, Doctor, Nobody, The, Finally) |
| `cpu-1x.mp3`, then `mlx-1x.mp3` | names: Maren Holt, Priya, Tomasz, Okafor, Siobhan. Numbers: 4,218, 2026, 37 percent, 3,079, $8,450, 2.5, 3.14, May 6th |
| any pair | the pause after "Dr." before "Okafor". The command treats "Dr." as a whole sentence |
| `cpu-1.5x.mp3`, then `mlx-1.5x.mp3` | the pace sounds like 1.5×, without clicks or rough sound |
| `report-cpu-fallback.mp3` | three report sentences, made with the MLX weights hidden. Usable as report audio |
