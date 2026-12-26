import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { AutoTokenizer } from '@huggingface/transformers';
import { KokoroTTS } from '../kokoro-js/dist/kokoro.js';

const root = fileURLToPath(new URL('../', import.meta.url));

// Keep Kokoro's existing text normalization, pronunciation and voice validation.
class SpeechInputs extends KokoroTTS {
  async generate_from_ids(ids) {
    return Array.from(ids.data, Number).slice(1, -1);
  }
}

export async function renderMLX(lines, voice, speed) {
  const tokenizer = await AutoTokenizer.from_pretrained(join(root, 'models/Kokoro-82M-v1.0-ONNX'), { local_files_only: true });
  const reader = new SpeechInputs(null, tokenizer);
  const inputs = [];
  for (const line of lines) inputs.push(await reader.generate(line, {voice, speed}));
  const dir = mkdtempSync(join(tmpdir(), 'kokoro-'));
  try {
    execFileSync(join(root, 'mlx/venv/bin/python'), ['-I', join(root, 'mlx/render.py'), dir], {
      input: JSON.stringify({voice, speed, lines: inputs}), stdio: ['pipe', 'ignore', 'pipe']
    });
    // Read the audio only after every line succeeded, so partial GPU output is never used.
    return inputs.map((_, i) => {
      const data = readFileSync(join(dir, String(i)));
      return {audio: new Float32Array(data.buffer, data.byteOffset, data.length / 4), sampling_rate: 24000};
    });
  } catch (error) {
    // Python names the cause on its last line. The first line only repeats the command.
    throw Error(error.stderr?.toString().trim().split('\n').at(-1) || error.message, { cause: error });
  } finally {
    rmSync(dir, {recursive: true, force: true});
  }
}
