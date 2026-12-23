#!/usr/bin/env bash
# Run the REQ-875 narration speed measurement again and rebuild its report's sound.
#
# Git does not keep MP3 files, so a fresh checkout has the report page without its
# samples. This makes every recording again, transcribes it, and rewrites the samples,
# bench-data.js and the generated parts of index.html. `git diff` afterwards shows
# whether any figure moved (a rerun can differ by a word or two per recording).
#
# Needs the shared Kokoro install (~/.local/bin/kokoro-say), node and uv.
# The first run takes about 40 minutes. A rerun reuses what the sweep folder already holds.
#
# Memory: the first run of the sweep grew to 13 GB, because MLX cached every freed GPU
# buffer. The sweep now limits that cache to 1 GB, but no full run has checked the limit.
# After the first voice, run `footprint <pid>` on the python process and stop this script
# if the figure is far above 3 GB.
set -euo pipefail

experiment_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "$experiment_dir/../../.." && pwd)"
report_bundle="$repo_root/ai-reports/2026-12-23_1539_proposal-REQ-875-narration-speed-mix"
sweep_dir="${TMPDIR:-/tmp}/do-work-narration-speed-sweep"
sample_voices=(af_kore af_heart am_echo)
voice_speeds="1,1.1,1.15,1.2,1.25,1.3,1.4,1.5,2"
# The Homebrew FFmpeg on the maintainer's machine is broken; the bundled one always works.
export PATH="$HOME/.local/share/kokoro/bin:$PATH"

mkdir -p "$sweep_dir"
uv run --no-project --with mlx-whisper python "$experiment_dir/narration_speed_sweep.py" "$sweep_dir"
for sample_voice in "${sample_voices[@]}"; do
  if [ ! -s "$sweep_dir/sentence-lengths-$sample_voice.json" ]; then
    node "$experiment_dir/sentence_lengths.mjs" "$experiment_dir/sweep-script.txt" "$sample_voice" "$voice_speeds" \
      "$sweep_dir/sentence-lengths-$sample_voice.json"
  fi
done
uv run --no-project --with numpy python "$experiment_dir/build_listening_bench.py" "$sweep_dir" "$report_bundle" "${sample_voices[@]}" >/dev/null
echo "Samples: $report_bundle/samples"
echo "Sweep recordings, safe to delete: $sweep_dir"
