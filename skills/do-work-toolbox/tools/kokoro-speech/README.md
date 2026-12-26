# Shared Kokoro speech

`install-kokoro.mjs` installs the `kokoro-say` command. See the [setup guide](../../docs/ai-report-guide.md#set-up-local-speech-generation) for its use.

This folder holds only the scripts and the pinned versions. The installer downloads the rest and checks each file against a recorded hash.

| Part | Version | Source | License | Recorded in |
|---|---|---|---|---|
| Speech library with voices | `kokoro-js` 1.2.1 | npm | Apache-2.0 | `package-lock.json` |
| Tokenizer and CPU engine | `@huggingface/transformers` 3.8.1, ONNX Runtime 1.21.0 | npm | Apache-2.0, MIT | `package-lock.json` |
| Pronunciation | `phonemizer` 1.2.1, contains eSpeak NG | npm | Apache-2.0, eSpeak NG is GPL-3.0-or-later | `package-lock.json` |
| CPU model, its configuration and tokenizer data | Kokoro 82M v1.0, q8 | `onnx-community/Kokoro-82M-v1.0-ONNX` on Hugging Face | Apache-2.0 | `downloads.json` |
| MLX model and its configuration | Kokoro 82M v1.0 | `mlx-community/Kokoro-82M-bf16` on Hugging Face | Apache-2.0 | `downloads.json` |
| MLX engine | `mlx` 0.33.0, `mlx-audio` 0.6.13, Python 3.12 | PyPI | MIT | `mlx/requirements.txt` |
| Encoder | FFmpeg 7.1 on macOS, 7.0.2 on Linux | `imageio/imageio-binaries` on GitHub | GPL | `downloads.json` |
