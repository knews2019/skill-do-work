---
id: UR-260
title: 'Reproducible shared Kokoro narration with Apple MLX and CPU fallback'
created_at: 2026-12-26T19:45:22Z
requests: [REQ-920, REQ-921]
word_count: 34
---
## Summary

The user wants a repeatable installation of the working GPU-accelerated Kokoro setup, with automatic CPU fallback. The original CPU wrapper came from `weekly-signal-diff` commit `4f95a7958`. Its pre-MLX copy matches the local backup byte for byte. The shared installation was assembled manually. The user chose `skill-do-work` to own this work.

## Extracted Requests

| Request | Outcome |
| --- | --- |
| REQ-920 (shared Kokoro installation) | Install, upgrade and reinstall the shared command with MLX, CPU fallback, the existing CLI and setup documentation. |
| REQ-921 (real narration and performance checks) | Verify standalone and report playback, compare quality, and measure CPU and wall time using identical inputs. |

## Batch Constraints

- Work in `skill-do-work`. Keep one shared `kokoro-say`. Leave the other checkout alone and keep the speech engine out of the Go callers.
- Inspect the working implementation under `~/.local/share/kokoro/` before designing anything. Preserve the existing CLI, JSON, voices, pronunciation, speed controls, audio quality and formats. Keep non-Apple installations working.
- The verification request depends on the installer. Both are independent of test-runner CPU optimization. Coordinate the measurements without adding a persistent service, global queue or other infrastructure unless measurements demonstrate a need.

## Evidence From the Earlier Feedback

The user reported that the CPU-only ONNX setup used nearly two cores for five simultaneous narrations on an eight-core machine already busy with development and tests. Through `do-work narrate`, with the same speech, voice and playback speed, CPU time fell from 12.86 s to 1.69 s (87%) and wall time from 11.03 s to 5.96 s (46%). The user reported successful GPU generation in virtualized macOS and successful automatic CPU fallback. These measurements were not repeated during capture.

The preceding review of the pasted feedback found that the local wrapper already implements `KOKORO_BACKEND=auto|mlx|cpu`. It also found that the installer must preserve the same-file check in `narrate.go` and the bundled FFmpeg. The current guide assumes a local installation. No severity was supplied.

## Repository Clarification

> ```
> this is part of the skill-do-work repo
> ```

## Full Verbatim Input
> ```
> do-work capture-request: Make the shared Kokoro installation reproducible with Apple MLX acceleration and automatic CPU fallback, preserving the existing local implementation and CLI contract. Add a repeatable installer, upgrade support, documentation and performance verification.
> ```
