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

## Check of the repair

Reviewer: gpt-6.3-astra (high), a new independent agent. Verdict: request changes. F1, F3, F5 and F6 are repaired, F2 and F4 mostly. Four new findings raised, three accepted. The run allows one repair round for each request, so they stay open and the request closes as completed with issues.

- F8 (accepted, open): the clean-up takes every folder `~/.local/share/kokoro.install-*` for its own. A folder of the user with such a name, for example `kokoro.install-backup`, is deleted. Repair: accept only names with a process id and the six random characters.
- F9 (declined): two installers can run together when one was started through a link with another file name. Nobody starts it like that. The process check needs the name, so that a reused process id does not block the user.
- F10 (accepted, open): when `kokoro-say` leads to the script through a second link inside `node_modules`, that link breaks with the update. Repair: keep the link only when it names the script directly. The same place uses the fixed temporary name `.kokoro-say.new`.
- F11 (accepted, open): when the encoder lies outside the installation and `FFMPEG` names it, the test of the old version does not see it. Without uv, the working MLX is then replaced by the CPU version. Repair: keep `FFMPEG` for the test of the old version.

The coordinator looked at the real installation of the user, read only. None of the open findings applies there: no such folder, a direct link, the encoder is inside, and `FFMPEG` is not set.
