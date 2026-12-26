#!/usr/bin/env python3
"""CPU against MLX for `do-work narrate` on an installed kokoro-say (REQ-921).

    python3 _dev/experiments/REQ-921/compare_backends.py <home> <do-work-cli> <output-folder>

<home> holds the installation under .local/share/kokoro. The recordings go to
<home>/Music/Kokoro. Use a scratch home made with the installer:

    HOME=<home> node skills/do-work-toolbox/tools/kokoro-speech/install-kokoro.mjs

Build <do-work-cli> in skills/do-work/tools/do-work-cli with:

    go build -o <do-work-cli> ./cmd/do-work-cli

Every timed run forces one backend, so a silent fallback cannot count as MLX.
Nothing is played. CPU time is user plus system time of the command and all its
child processes. GPU work and system services outside that tree are not counted.
"""

import array
import json
import math
import os
import pathlib
import resource
import shutil
import statistics
import subprocess
import sys
import time

BACKENDS = ["cpu", "mlx"]
SPEEDS = ["1", "1.5", "2"]
SINGLE_REPEATS = 3
TOGETHER_REPEATS = 2
TOGETHER_COUNT = 5
VOICE = "af_heart"
SILENCE_LEVEL = 10 ** (-45 / 20)  # -45 dBFS
PAUSE_SECONDS = 0.25


def narrate(home, cli, folder, backend, speed, text_file):
    """Start one `do-work narrate` in a clean environment."""
    env = {
        "HOME": str(home),
        "PATH": f"{home}/.local/bin:{os.path.dirname(shutil.which('node'))}:/usr/bin:/bin",
        "TMPDIR": str(folder),
        "DO_WORK_NARRATION_VOICES": VOICE,
        "KOKORO_BACKEND": backend,
    }
    with text_file.open("rb") as speech:
        return subprocess.Popen([cli, "--repo-root", str(folder), "--format", "json", "narrate", "--speed", speed],
                                stdin=speech, stdout=subprocess.PIPE, env=env)


def timed(count, *request):
    """Run the same request `count` times at once. Returns wall, CPU and the MP3 paths."""
    before = resource.getrusage(resource.RUSAGE_CHILDREN)
    start = time.monotonic()
    runs = [narrate(*request) for _ in range(count)]
    results = [(run.communicate()[0], run.returncode) for run in runs]
    wall = time.monotonic() - start
    after = resource.getrusage(resource.RUSAGE_CHILDREN)
    paths = []
    for output, status in results:
        if status:
            sys.exit(f"narrate failed ({request[3]}, {request[4]}x): {output.decode()}")
        paths.append(pathlib.Path(json.loads(output)["changes"][0]["path"]))
    cpu = after.ru_utime + after.ru_stime - before.ru_utime - before.ru_stime
    return wall, cpu, paths


def recording_facts(ffmpeg, path):
    """Decode the whole MP3 and measure what a program can measure."""
    raw = subprocess.run([ffmpeg, "-v", "error", "-xerror", "-i", str(path), "-f", "f32le", "-ac", "1", "-ar", "48000", "-"],
                         check=True, capture_output=True).stdout
    samples = array.array("f", raw)
    loud = [index for index, value in enumerate(samples) if abs(value) > SILENCE_LEVEL]
    pauses = [(second - first) / 48000 for first, second in zip(loud, loud[1:]) if second - first > PAUSE_SECONDS * 48000]
    peak = max(abs(value) for value in samples)
    return {
        "seconds": len(samples) / 48000,
        "start silence": loud[0] / 48000,
        "end silence": (len(samples) - 1 - loud[-1]) / 48000,
        "peak dBFS": 20 * math.log10(peak),
        "clipped samples": sum(1 for value in samples if abs(value) >= 0.999),
        "pauses": len(pauses),
        "longest pause": max(pauses, default=0),
    }


def load_now():
    return " ".join(f"{value:.1f}" for value in os.getloadavg())


def main():
    if len(sys.argv) != 4:
        sys.exit(__doc__)
    home, cli, folder = (pathlib.Path(value).resolve() for value in sys.argv[1:])
    cli = str(cli)
    folder.mkdir(parents=True, exist_ok=True)
    ffmpeg = str(home / ".local/share/kokoro/bin/ffmpeg")
    full_text = pathlib.Path(__file__).with_name("speech-text.txt")
    short_text = folder / "short-text.txt"
    short_text.write_bytes(b"".join(full_text.read_bytes().splitlines(keepends=True)[:2]))

    for backend in BACKENDS:  # warm the file and shader caches; not counted
        timed(1, home, cli, folder, backend, "1", short_text)

    lines = [f"Machine: {os.cpu_count()} logical cores, {os.uname().sysname} {os.uname().release} {os.uname().machine}", ""]
    facts = ["| file | " + " | ".join(["seconds", "start silence", "end silence", "peak dBFS", "clipped samples", "pauses", "longest pause"]) + " |",
             "|---" * 8 + "|"]
    table = ["| workload | backend | runs | wall s, median (all) | CPU s, median (all) | load before group |", "|---" * 6 + "|"]
    groups = [(f"one narration, {speed}x", 1, speed, full_text, SINGLE_REPEATS) for speed in SPEEDS]
    groups.append((f"{TOGETHER_COUNT} at once, 2x, short text", TOGETHER_COUNT, "2", short_text, TOGETHER_REPEATS))
    for name, count, speed, text_file, repeats in groups:
        load = load_now()
        print(f"{name}: load {load}", file=sys.stderr)
        measured = {backend: [] for backend in BACKENDS}
        for repeat in range(repeats):
            for backend in BACKENDS:  # CPU, MLX, CPU, MLX: a change of the load hits both
                wall, cpu, paths = timed(count, home, cli, folder, backend, speed, text_file)
                measured[backend].append((wall, cpu))
                for path in paths:
                    if not path.name.endswith(f"-{speed}x-{VOICE}.mp3"):
                        sys.exit(f"unexpected voice or speed in {path.name}")
                    if path.with_suffix(".speech.txt").read_bytes() != text_file.read_bytes():
                        sys.exit(f"speech file differs from the text: {path.name}")
                if count == 1 and repeat == 0:  # one recording of each pair, kept for listening
                    kept = folder / f"{backend}-{speed}x.mp3"
                    shutil.copyfile(paths[0], kept)
                    values = recording_facts(ffmpeg, kept)
                    facts.append(f"| {kept.name} | " + " | ".join(f"{value:.2f}" if isinstance(value, float) else str(value) for value in values.values()) + " |")
        for backend in BACKENDS:
            cells = []
            for column in zip(*measured[backend]):
                cells.append(f"{statistics.median(column):.2f} ({', '.join(f'{value:.2f}' for value in column)})")
            table.append(f"| {name} | {backend} | {repeats} | {' | '.join(cells)} | {load} |")

    report = "\n".join(lines + table + [""] + facts) + "\n"
    (folder / "results-table.md").write_text(report)
    print(report)


if __name__ == "__main__":
    main()
