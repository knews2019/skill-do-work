"""One GPU model per script. Write raw mono 24 kHz samples for the existing encoder."""
import fcntl
import json
import os
from pathlib import Path
import sys

import mlx.core as mx
import numpy as np
from mlx_audio.tts.models.kokoro.kokoro import Model, ModelConfig

root = Path(__file__).resolve().parent
output_folder = Path(sys.argv[1])
request = json.load(sys.stdin)
voice = request["voice"]
if not voice.isidentifier():
    raise ValueError("Invalid voice")
if not mx.metal.is_available():
    raise RuntimeError("Metal is unavailable")

# Serialize GPU speech runs so parallel sessions never stack models in unified memory.
lock_path = output_folder.parent / "kokoro-mlx-gpu.lock"
lock_descriptor = os.open(lock_path, os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW, 0o600)
try:
    fcntl.flock(lock_descriptor, fcntl.LOCK_EX)
    mx.set_default_device(mx.gpu)
    mx.set_cache_limit(0)
    model = Model(ModelConfig.from_dict(json.loads((root / "model/config.json").read_text())))
    weights = mx.load(str(root / "model/kokoro-v1_0.safetensors"))
    model.load_weights(list(model.sanitize(weights).items()))
    model.eval()
    mx.eval(model.parameters())
    del weights
    mx.clear_cache()
    symbols = {i: p for p, i in model.vocab.items()}
    styles = np.fromfile(root.parent / "kokoro-js/voices" / (voice + ".bin"), np.float32).reshape(-1, 256)
    for index, ids in enumerate(request["lines"]):
        if not ids or len(ids) > 510:
            raise ValueError("Invalid phoneme count")
        phonemes = "".join(symbols[i] for i in ids)
        style = mx.array(styles[[min(len(ids), len(styles)-1)]])
        samples = np.asarray(model(phonemes, style, speed=request["speed"]).astype(mx.float32)).ravel()
        del style
        mx.clear_cache()
        if not np.isfinite(samples).all() or not np.any(abs(samples) > 0.002):
            raise ValueError("Invalid MLX audio")
        samples.tofile(output_folder / str(index))
finally:
    os.close(lock_descriptor)
