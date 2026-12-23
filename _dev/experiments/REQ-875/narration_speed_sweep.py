#!/usr/bin/env python3
"""Narration speed sweep for REQ-875 (standalone narration speed).

Question: a faster recording can be made in two ways. The voice tool can speak
faster ("voice speed"), or the finished audio can be sped up ("tempo"). Which mix
keeps every word and the pause between sentences?

For each voice the sweep makes the script at several voice speeds, then raises the
tempo so that every candidate of one target lasts equally long. Local speech
recognition transcribes each file, and the transcript is compared with the script.

Run (about 35 minutes, writes only into <output-dir>; a rerun skips what is there):

    uv run --no-project --with mlx-whisper python \
        _dev/experiments/REQ-875/narration_speed_sweep.py <output-dir>

Memory: after the first voice, check `footprint <pid>` of the python process. It should
stay near 3 GB. Stop the run if it is far above that.

Needs the shared Kokoro install (~/.local/bin/kokoro-say and its bundled FFmpeg).
Speech recognition is a temporary measuring tool here, not a project dependency.
"""

import concurrent.futures
import difflib
import json
import os
import pathlib
import re
import statistics
import subprocess
import sys
import wave

import numpy

HOME = pathlib.Path.home()
KOKORO_SAY = HOME / ".local/bin/kokoro-say"
FFMPEG = os.environ.get("FFMPEG", str(HOME / ".local/share/kokoro/bin/ffmpeg"))
SCRIPT_FILE = pathlib.Path(__file__).with_name("sweep-script.txt")

# The ten voices of the active rotation (narration_voices.go).
VOICES = "af_alloy af_heart af_kore af_sarah am_echo am_michael am_onyx am_puck bf_isabella bm_fable".split()
VOICE_SPEEDS = [1.0, 1.1, 1.15, 1.2, 1.25, 1.3, 1.4, 1.5, 2.0]
# Target = how many times shorter than the 1x recording the final file is.
TARGETS = [1.5, 1.75, 2.0]
# "small" is the main judge. "tiny" is a weaker model that fails earlier on
# degraded speech, so it separates candidates that "small" scores alike.
JUDGES = {
    "small": "mlx-community/whisper-small.en-mlx",
    "tiny": "mlx-community/whisper-tiny.en-mlx",
}
SILENCE_DBFS = -45.0
MLX_CACHE_BYTES = 1024**3

ONES = "zero one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen".split()
TENS = "zero ten twenty thirty forty fifty sixty seventy eighty ninety".split()


def number_words(value: int) -> str:
    if value < 20:
        return ONES[value]
    tens, ones = divmod(value, 10)
    return TENS[tens] + ("" if ones == 0 else " " + ONES[ones])


def word_list(text: str) -> list[str]:
    """Lower-case words, with digits written out the way the script spells them."""
    text = text.lower().replace("-", " ")
    text = re.sub(r"\b(\d{1,2})[:.](\d{2})\b", lambda m: number_words(int(m[1])) + " " + number_words(int(m[2])), text)
    text = re.sub(r"\b\d{1,2}\b", lambda m: number_words(int(m[0])), text)
    return re.findall(r"[a-z']+", text)


def make_voice(voice: str, speed: float, target: pathlib.Path, spoken: str) -> None:
    """Ask the voice tool for one WAV at one voice speed. It names its own file."""
    if target.exists():
        return
    for attempt in range(2):
        run = subprocess.run([str(KOKORO_SAY), "--voice", voice, "--speed", f"{speed:g}", "--format", "wav"],
                             input=spoken, capture_output=True, text=True)
        if run.returncode == 0:
            pathlib.Path(json.loads(run.stdout)["outputPath"]).rename(target)
            return
    raise RuntimeError(f"kokoro-say failed for {voice} at {speed}: {run.stderr[-300:]}")


def raise_tempo(source: pathlib.Path, tempo: float, target: pathlib.Path) -> None:
    if not target.exists():
        subprocess.run([FFMPEG, "-v", "error", "-y", "-i", str(source), "-af", f"atempo={tempo:.4f}", str(target)], check=True)


def read_samples(path: pathlib.Path) -> tuple[numpy.ndarray, int]:
    with wave.open(str(path)) as audio:
        frames = audio.readframes(audio.getnframes())
        return numpy.frombuffer(frames, dtype=numpy.int16).astype(numpy.float32) / 32768.0, audio.getframerate()


def sentence_pause(samples: numpy.ndarray, rate: int, sentence_count: int) -> float:
    """Median of the longest silent gaps inside the file, one per sentence break."""
    frame = rate // 100
    usable = len(samples) // frame * frame
    loudness = numpy.sqrt((samples[:usable].reshape(-1, frame) ** 2).mean(axis=1))
    silent = loudness < 10 ** (SILENCE_DBFS / 20)
    gaps, run_start = [], None
    for index, quiet in enumerate(silent):
        if quiet and run_start is None:
            run_start = index
        elif not quiet and run_start is not None:
            if run_start > 0:  # skip the leading silence
                gaps.append((index - run_start) / 100)
            run_start = None
    gaps = sorted(gaps, reverse=True)[: sentence_count - 1]
    return statistics.median(gaps) if gaps else 0.0


def score(reference: list[str], sentence_starts: list[int], heard: list[str]) -> tuple[int, list[str]]:
    """Wrong words, and the sentence-opening words that were not heard."""
    blocks = difflib.SequenceMatcher(None, reference, heard, autojunk=False).get_opcodes()
    wrong = sum(max(i2 - i1, j2 - j1) for kind, i1, i2, j1, j2 in blocks if kind != "equal")
    matched = set()
    for kind, i1, i2, _, _ in blocks:
        if kind == "equal":
            matched.update(range(i1, i2))
    return wrong, [reference[index] for index in sentence_starts if index not in matched]


def main() -> None:
    if len(sys.argv) != 2:
        sys.exit("usage: narration_speed_sweep.py <output-dir>")
    # The recognition library runs `ffmpeg` from PATH to read a recording. Use the same one as here.
    os.environ["PATH"] = str(pathlib.Path(FFMPEG).parent) + os.pathsep + os.environ["PATH"]
    import mlx.core
    import mlx_whisper

    # MLX keeps freed GPU buffers in a cache with no practical limit. Without this line the
    # first run of this sweep grew to 13 GB on a 20 GB Mac and pushed it into swap.
    mlx.core.set_cache_limit(MLX_CACHE_BYTES)

    output = pathlib.Path(sys.argv[1])
    (output / "audio").mkdir(parents=True, exist_ok=True)
    spoken = SCRIPT_FILE.read_text()
    sentences = [line for line in spoken.splitlines() if line.strip()]
    reference, sentence_starts = [], []
    for sentence in sentences:
        sentence_starts.append(len(reference))
        reference.extend(word_list(sentence))

    judges = dict(JUDGES)
    results = output / "results.tsv"
    done = set()
    if results.exists():
        done = {tuple(line.split("\t")[:4]) for line in results.read_text().splitlines()[1:]}
    else:
        results.write_text("voice\tvoice_speed\ttempo\tjudge\ttarget\tfinal_speed\tseconds\tpause_seconds\twords\twrong_words\topenings_lost\tlost_words\n")
    transcripts = output / "transcripts.jsonl"

    for voice in VOICES:
        pure = {speed: output / "audio" / f"{voice}-voice{speed:g}.wav" for speed in VOICE_SPEEDS}
        with concurrent.futures.ThreadPoolExecutor(3) as pool:
            list(pool.map(lambda speed: make_voice(voice, speed, pure[speed], spoken), VOICE_SPEEDS))
        seconds = {speed: len(read_samples(path)[0]) / read_samples(path)[1] for speed, path in pure.items()}
        candidates = [(speed, 1.0, "", pure[speed]) for speed in VOICE_SPEEDS]
        for target in TARGETS:
            for speed in VOICE_SPEEDS:
                tempo = target / (seconds[1.0] / seconds[speed])
                if 1.02 <= tempo <= 2.0:
                    path = output / "audio" / f"{voice}-voice{speed:g}-target{target:g}.wav"
                    raise_tempo(pure[speed], tempo, path)
                    candidates.append((speed, tempo, f"{target:g}", path))
        measured = {}
        for speed, tempo, target, path in candidates:
            samples, rate = read_samples(path)
            measured[path] = (len(samples) / rate, sentence_pause(samples, rate, len(sentences)))
        # One judge at a time: mlx_whisper holds a single model, so switching the judge for
        # every file would load a model again for every file.
        for judge, model in list(judges.items()):
            for speed, tempo, target, path in candidates:
                key = (voice, f"{speed:g}", f"{tempo:.3f}", judge)
                if key in done or judge not in judges:
                    continue
                length, pause = measured[path]
                try:
                    text = mlx_whisper.transcribe(str(path), path_or_hf_repo=model, temperature=0.0, language="en", verbose=None)["text"]
                except Exception as problem:  # a judge that cannot load is dropped, the sweep goes on
                    print(f"judge {judge} unavailable: {problem}", file=sys.stderr)
                    del judges[judge]
                    continue
                wrong, lost = score(reference, sentence_starts, word_list(text))
                with results.open("a") as table:
                    table.write("\t".join([*key, target, f"{seconds[1.0] / length:.3f}", f"{length:.2f}", f"{pause:.3f}",
                                           str(len(reference)), str(wrong), str(len(lost)), " ".join(lost)]) + "\n")
                with transcripts.open("a") as log:
                    log.write(json.dumps({"file": path.name, "judge": judge, "text": text.strip()}) + "\n")
        print(f"{voice} done", flush=True)


if __name__ == "__main__":
    main()
