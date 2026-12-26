# Review of REQ-920 (round 1)

Reviewer: gpt-6.3-astra (high). Verdict: request changes. Seven blocking findings raised, six accepted as blocking.

- F1 (accepted): when the installer is killed between the two renames, the old installation stays in the `kokoro.install-*` folder. The next run makes a fresh installation without the files of the user.
- F2 (accepted): two installers at the same time can delete the only copy of the old installation.
- F3 (accepted): files that the user added deeper inside `models/` or `mlx/` are lost, and a CPU installation loses everything in `mlx/`.
- F4 (accepted): a working relative link `kokoro-say` is removed before the new one exists. A full disk leaves no command.
- F5 (accepted): an update with an x64 Node on an Apple Silicon Mac removes the working MLX without a word.
- F6 (accepted): when the old MLX is broken and uv is missing, the installer refuses to repair the CPU speech, and it tells the user to delete the whole `mlx` folder, which can hold own files.
- F7 (not blocking): on macOS 14 the installer tries MLX, fails and then uses the CPU. The result is right, only the try is needless. Given to the builder as one line.

Not blocking, given to the builder with the repair: the guide does not name other skill folders, a `kokoro-say` earlier on `PATH`, or the 2.0 GB that a first installation needs with its caches.

Everything else is met: clean installation with checked downloads, automatic fallback with one complete recording, forced backends, one JSON object, both formats, and the Go callers. The reviewer installed it for real in an empty scratch home. The real installation was not touched.
