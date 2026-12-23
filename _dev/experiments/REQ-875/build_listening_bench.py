#!/usr/bin/env python3
"""Turn a finished narration speed sweep into the listening bench of its report.

Reads the sweep output (results.tsv, transcripts.jsonl, audio/) and writes into
the report bundle:

  samples/<voice>-voice<speed>[-target<target>].mp3   one file per candidate of each
                                                      sample voice, encoded the way
                                                      narration encodes its MP3
  bench-data.js                                       what the page's player needs
  index.html                                          the text between each pair of
                                                      <!-- generated:NAME --> and
                                                      <!-- /generated:NAME --> markers

Run after narration_speed_sweep.py, and after sentence_lengths.mjs has written
<sweep-dir>/sentence-lengths-<voice>.json for each sample voice (needs the bundled FFmpeg):

    uv run --no-project --with numpy python \
        _dev/experiments/REQ-875/build_listening_bench.py <sweep-dir> <bundle-dir> <voice> [<voice> ...]
"""

import csv
import difflib
import html
import json
import pathlib
import re
import statistics
import subprocess
import sys
import wave

sys.path.insert(0, str(pathlib.Path(__file__).parent))
from narration_speed_sweep import FFMPEG, SCRIPT_FILE, TARGETS, VOICE_SPEEDS, word_list

VOICE_NAMES = {
    "af_alloy": "Alloy", "af_heart": "Heart", "af_kore": "Kore", "af_sarah": "Sarah", "am_echo": "Echo",
    "am_michael": "Michael", "am_onyx": "Onyx", "am_puck": "Puck", "bf_isabella": "Isabella", "bm_fable": "Fable",
}
COLUMNS = [""] + [f"{target:g}" for target in TARGETS]  # "" is the recording as the voice spoke it
# The report's options, by the voice speed each one asks for.
OPTION_ROWS = {"1": "O1", "1.15": "O2", "1.25": "O3"}


def sample_name(voice: str, speed: str, target: str) -> str:
    return f"{voice}-voice{speed}" + (f"-target{target}" if target else "")


def sentence_bounds(lengths: list[float], tempo: float, path: pathlib.Path) -> list[float]:
    """Where each sentence starts in a recording, then where the recording ends.

    A recording is its sentences joined end to end, so the starts are running totals of the
    sentence lengths (sentence_lengths.mjs). The tempo step shortens every sentence alike.
    """
    bounds = [0.0]
    for length in lengths:
        bounds.append(bounds[-1] + length / tempo)
    with wave.open(str(path)) as audio:
        seconds = audio.getnframes() / audio.getframerate()
    if abs(bounds[-1] - seconds) > 0.05:
        sys.exit(f"{path.name}: the sentence lengths add up to {bounds[-1]:.2f} s, the recording lasts {seconds:.2f} s")
    return bounds


def lost_openings(reference: list[str], sentence_starts: list[int], heard: list[str]) -> list[int]:
    """Numbers (from 0) of the sentences whose first word was not heard."""
    matched = set()
    for kind, i1, i2, _, _ in difflib.SequenceMatcher(None, reference, heard, autojunk=False).get_opcodes():
        if kind == "equal":
            matched.update(range(i1, i2))
    return [number for number, index in enumerate(sentence_starts) if index not in matched]


def percent(part: float, whole: float) -> str:
    share = 100 * part / whole
    return "0%" if part == 0 else f"{share:.1f}%" if share < 9.95 else f"{share:.0f}%"


def heat(share: float) -> int:
    """Tint strength 0..70 for the share of wrong words. The square root keeps small shares apart."""
    return round(70 * min(share / 0.25, 1) ** 0.5)


def main() -> None:
    if len(sys.argv) < 4:
        sys.exit("usage: build_listening_bench.py <sweep-dir> <bundle-dir> <voice> [<voice> ...]")
    sweep, bundle, sample_voices = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2]), sys.argv[3:]
    sentences = [line.strip() for line in SCRIPT_FILE.read_text().splitlines() if line.strip()]
    reference, sentence_starts = [], []
    for sentence in sentences:
        sentence_starts.append(len(reference))
        reference.extend(word_list(sentence))

    rows = list(csv.DictReader((sweep / "results.tsv").open(), delimiter="\t"))
    judges = sorted({row["judge"] for row in rows})
    last_speed, last_target = f"{VOICE_SPEEDS[-1]:g}", COLUMNS[-1]
    # A voice counts only when the sweep reached its last recording. A voice that was stopped
    # early keeps its finished rows in the folded table and stays out of the pooled figures.
    finished = {row["voice"] for row in rows if (row["voice_speed"], row["target"], row["judge"]) == (last_speed, last_target, judges[-1])}
    stopped_early = sorted({row["voice"] for row in rows} - finished)
    all_rows, rows = rows, [row for row in rows if row["voice"] in finished]
    voices = sorted(finished)
    transcripts = {}
    for line in (sweep / "transcripts.jsonl").read_text().splitlines():
        entry = json.loads(line)
        transcripts[(entry["file"], entry["judge"])] = entry["text"]

    # One record per candidate (voice speed, target), pooled over voices and judges.
    cells = {}
    for speed in (f"{value:g}" for value in VOICE_SPEEDS):
        for target in COLUMNS:
            found = [row for row in rows if row["voice_speed"] == speed and row["target"] == target]
            if not found:
                continue
            per_voice = {voice: [row for row in found if row["voice"] == voice] for voice in voices}
            per_voice = {voice: group for voice, group in per_voice.items() if group}
            lost = {voice: {row["judge"]: lost_openings(reference, sentence_starts, word_list(
                        transcripts[(sample_name(voice, speed, target) + ".wav", row["judge"])])) for row in group}
                    for voice, group in per_voice.items()}
            cells[(speed, target)] = {
                "voices": len(per_voice),
                "words": sum(int(row["words"]) for row in found),
                "wrong": sum(int(row["wrong_words"]) for row in found),
                "wrong_by_judge": {judge: sum(int(row["wrong_words"]) for row in found if row["judge"] == judge) for judge in judges},
                "openings": sum(len(indexes) for by_judge in lost.values() for indexes in by_judge.values()),
                "openings_asked": len(sentences) * len(found),
                "voices_with_lost_opening": sum(1 for by_judge in lost.values() if any(by_judge.values())),
                "tempo": statistics.median(float(group[0]["tempo"]) for group in per_voice.values()),
                "final": statistics.median(float(group[0]["final_speed"]) for group in per_voice.values()),
                "pause": statistics.median(float(group[0]["pause_seconds"]) for group in per_voice.values()),
                "seconds": statistics.median(float(group[0]["seconds"]) for group in per_voice.values()),
                "lost": lost,
                "per_voice": {voice: {"wrong": {row["judge"]: int(row["wrong_words"]) for row in group},
                                      "pause": float(group[0]["pause_seconds"]), "final": float(group[0]["final_speed"]),
                                      "tempo": float(group[0]["tempo"])} for voice, group in per_voice.items()},
            }

    # Sample audio and the player's data.
    (bundle / "samples").mkdir(exist_ok=True)
    bench = {"sentences": sentences, "voices": [{"id": voice, "name": VOICE_NAMES[voice]} for voice in sample_voices],
             "judges": judges, "words": len(reference), "candidates": {}}
    for voice in sample_voices:
        lengths = json.loads((sweep / f"sentence-lengths-{voice}.json").read_text())[voice]
        for (speed, target), cell in cells.items():
            if voice not in cell["per_voice"]:
                continue
            name = sample_name(voice, speed, target)
            source, encoded = sweep / "audio" / f"{name}.wav", bundle / "samples" / f"{name}.mp3"
            if not encoded.exists():
                subprocess.run([FFMPEG, "-v", "error", "-y", "-i", str(source), "-c:a", "libmp3lame", "-b:a", "128k", str(encoded)], check=True)
            mine = cell["per_voice"][voice]
            bench["candidates"][name] = {
                "voice": voice, "speed": speed, "target": target, "file": f"samples/{name}.mp3",
                "bounds": [round(bound, 3) for bound in sentence_bounds(lengths[speed], mine["tempo"], source)],
                "lost": sorted({index for indexes in cell["lost"][voice].values() for index in indexes}),
                "wrong": mine["wrong"], "pause": mine["pause"], "tempo": round(mine["tempo"], 2), "final": round(mine["final"], 2),
            }
    (bundle / "bench-data.js").write_text("// Written by _dev/experiments/REQ-875/build_listening_bench.py. Do not edit by hand.\n"
                                          "window.NARRATION_BENCH = " + json.dumps(bench, indent=1) + ";\n")

    real_speed = {speed: cells[(speed, "")]["final"] for speed in (f"{value:g}" for value in VOICE_SPEEDS)}

    # The grid: one row per voice speed, one column per final length.
    grid = ['<table class="bench-grid">',
            '<caption class="note">Each cell is one way to make the recording. The big figure is the share of words that speech recognition got wrong, '
            f'pooled over {len(voices)} voices and {len(judges)} recognition models. Press a cell to hear it.</caption>',
            '<thead><tr><th scope="col">Voice speed asked</th><th scope="col">No tempo step</th>'
            + "".join(f'<th scope="col">{target}× in total</th>' for target in COLUMNS[1:]) + "</tr></thead>", "<tbody>"]
    for speed in (f"{value:g}" for value in VOICE_SPEEDS):
        option = f'<span class="option-code">{OPTION_ROWS[speed]}</span>' if speed in OPTION_ROWS else ""
        grid.append(f'<tr data-speed="{speed}"><th scope="row"><span class="asked">{speed}×{option}</span>'
                    f'<span class="real">really {real_speed[speed]:.2f}×</span></th>')
        for target in COLUMNS:
            cell = cells.get((speed, target))
            if cell is None:
                grid.append('<td class="empty"><span class="note">already faster</span></td>')
                continue
            # Without scripts the link opens the first sample voice that has this mix.
            link_voice = next((voice for voice in sample_voices if voice in cell["per_voice"]), None)
            if link_voice is None:
                grid.append('<td class="empty"><span class="note">no sample voice</span></td>')
                continue
            name = sample_name(link_voice, speed, target)
            share = cell["wrong"] / cell["words"]
            detail = f'tempo {cell["tempo"]:.2f}' if target else f'{cell["final"]:.2f}× as spoken'
            partial = "" if cell["voices"] == len(voices) else f' · {cell["voices"]} voice{"" if cell["voices"] == 1 else "s"} only'
            grid.append(
                f'<td style="--heat: {heat(share)}"><a class="cell" href="samples/{name}.mp3" data-speed="{speed}" data-target="{target}">'
                f'<span class="play" aria-hidden="true"></span><span class="share">{percent(cell["wrong"], cell["words"])}</span>'
                f'<span class="detail">{detail}{partial}</span>'
                f'<span class="detail">{cell["openings"]} of {cell["openings_asked"]} openings lost</span></a></td>')
        grid.append("</tr>")
    grid += ["</tbody>", "</table>"]

    # Two measures on one axis: wrong words and the pause, per voice speed, for each final length.
    charts = chart_pair(cells, real_speed)

    # Every voice, for the folded details.
    table = ['<table class="voice-table">', "<thead><tr><th scope=\"col\">Voice</th>"
             + "".join(f'<th scope="col">{speed}×</th>' for speed in (f"{value:g}" for value in VOICE_SPEEDS)) + "</tr></thead>", "<tbody>"]
    for target in COLUMNS:
        label = "No tempo step" if not target else f"{target}× in total"
        table.append(f'<tr class="group"><th scope="rowgroup" colspan="{len(VOICE_SPEEDS) + 1}">{label}: wrong words of {len(reference)}, '
                     + " / ".join(judges) + " model</th></tr>")
        for voice in [*voices, *stopped_early]:
            note = " (stopped early, not pooled)" if voice in stopped_early else ""
            table.append(f'<tr><th scope="row">{VOICE_NAMES[voice]}{note}</th>')
            for speed in (f"{value:g}" for value in VOICE_SPEEDS):
                wrong = {row["judge"]: row["wrong_words"] for row in all_rows
                         if (row["voice"], row["voice_speed"], row["target"]) == (voice, speed, target)}
                table.append("<td>" + (" / ".join(wrong.get(judge, "–") for judge in judges) if wrong else "") + "</td>")
            table.append("</tr>")
    table += ["</tbody>", "</table>"]

    # The script, one button per sentence, with the opening word marked up.
    script = ['<ol class="script">']
    for number, sentence in enumerate(sentences):
        opening, rest = sentence.split(" ", 1)
        script.append(f'<li><button type="button" data-sentence="{number}"><span class="opening">{html.escape(opening)}</span> {html.escape(rest)}</button></li>')
    script.append("</ol>")

    page = bundle / "index.html"
    text = page.read_text()
    for name, lines in {"bench-grid": grid, "charts": charts, "voice-table": table, "script": script}.items():
        pattern = re.compile(rf"(<!-- generated:{name} -->).*?(<!-- /generated:{name} -->)", re.S)
        if not pattern.search(text):
            sys.exit(f"index.html has no generated:{name} markers")
        text = pattern.sub(lambda match: match[1] + "\n" + "\n".join(lines) + "\n" + match[2], text)
    page.write_text(text)

    summary = {f"{speed}|{target or 'none'}": {key: value for key, value in cell.items() if key not in ("lost", "per_voice")}
               for (speed, target), cell in cells.items()}
    print(json.dumps({"pooled_voices": voices, "stopped_early": stopped_early, "cells": summary}, indent=1))


def chart_pair(cells: dict, real_speed: dict) -> list[str]:
    """Two SVG charts with the same horizontal axis (voice speed asked)."""
    speeds = [f"{value:g}" for value in VOICE_SPEEDS]
    left, right, top, bottom, width, height = 62, 76, 30, 62, 640, 340
    step = (width - left - right) / (len(speeds) - 1)
    position = {speed: left + index * step for index, speed in enumerate(speeds)}
    series = [("", "No tempo step", "plain"), ("2", "Sped up to 2× in total", "fast")]
    labelled = [*OPTION_ROWS, speeds[-1]]

    def chart(identifier: str, title: str, unit: str, value_of, top_value: float, ticks: list[float], text_of, plain_labels: list[str]) -> list[str]:
        scale = lambda value: top + (height - top - bottom) * (1 - min(value, top_value) / top_value)
        out = [f'<figure class="measure-chart"><figcaption><strong>{title}</strong> <span class="note">{unit}</span></figcaption>',
               f'<svg viewBox="0 0 {width} {height}" role="img" aria-labelledby="{identifier}-title">'
               f'<title id="{identifier}-title">{title}, by voice speed asked, with and without the tempo step</title>']
        for tick in ticks:
            out.append(f'<line class="grid-line" x1="{left}" x2="{width - right}" y1="{scale(tick):.1f}" y2="{scale(tick):.1f}"/>'
                       f'<text class="axis" x="{left - 10}" y="{scale(tick) + 5:.1f}" text-anchor="end">{text_of(tick)}</text>')
        for speed in speeds:
            out.append(f'<text class="axis" x="{position[speed]:.1f}" y="{height - bottom + 24}" text-anchor="middle">{speed}×</text>')
            if speed in OPTION_ROWS:
                out.append(f'<text class="axis option" x="{position[speed]:.1f}" y="{height - bottom + 43}" text-anchor="middle">{OPTION_ROWS[speed]}</text>')
        out.append(f'<text class="axis" x="{width - right}" y="{height - 6}" text-anchor="end">Voice speed asked</text>')
        values = {target: {speed: value_of(cells[(speed, target)]) for speed in speeds if (speed, target) in cells} for target, _, _ in series}
        for target, _, style in series:
            points = [(position[speed], scale(value)) for speed, value in values[target].items()]
            out.append(f'<polyline class="series {style}" points="' + " ".join(f"{x:.1f},{y:.1f}" for x, y in points) + '"/>')
            out += [f'<circle class="dot {style}" cx="{x:.1f}" cy="{y:.1f}" r="5"/>' for x, y in points]
        # The higher line gets its figure above the point, the lower one below, so they never meet.
        for speed in labelled:
            pair = sorted(((values[target][speed], target) for target, _, _ in series if speed in values[target]), reverse=True)
            for rank, (value, target) in enumerate(pair):
                if target == "" and speed not in plain_labels:
                    continue  # a figure under a point on the baseline would sit on the axis text
                # Lean away from the neighbours: the first figure starts at its point, so it stays
                # clear of the axis text, and the last one sits to the right of its point, clear of both lines.
                x, y, anchor = position[speed], scale(value) + (-11 if rank == 0 else 22), "middle"
                if speed == speeds[0]:
                    x, anchor = x - 6, "start"
                elif speed == speeds[-1]:
                    x, y, anchor = x + 11, scale(value) + 5, "start"
                out.append(f'<text class="value" x="{x:.1f}" y="{y:.1f}" text-anchor="{anchor}">{text_of(value)}</text>')
        out.append("</svg></figure>")
        return out

    top_share = max(cell["wrong"] / cell["words"] for cell in cells.values())
    share_steps = int(top_share / 0.05) + 1
    wrong = chart("chart-wrong", "Words that speech recognition got wrong", "share of all words, pooled over voices and models",
                  lambda cell: cell["wrong"] / cell["words"], 0.05 * share_steps, [0.05 * index for index in range(share_steps + 1)],
                  lambda value: f"{value * 100:.0f}%" if abs(value * 100 - round(value * 100)) < 1e-6 else f"{value * 100:.1f}%",
                  plain_labels=[speeds[-1]])
    pause = chart("chart-pause", "Pause between sentences", "seconds, median over voices",
                  lambda cell: cell["pause"], 0.4, [0, 0.1, 0.2, 0.3, 0.4], lambda value: f"{value:.2f} s", plain_labels=labelled)
    key = ['<ul class="series-key" aria-label="Lines in both charts">'] + [
        f'<li><span class="swatch {style}" aria-hidden="true"></span>{html.escape(label)}</li>' for _, label, style in series] + ["</ul>"]
    return ['<div class="row charts">', *wrong, *pause, "</div>", *key]


if __name__ == "__main__":
    main()
