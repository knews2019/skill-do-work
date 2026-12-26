import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { KokoroTTS } from '../kokoro-js/dist/kokoro.js';

const modelPath = join(fileURLToPath(new URL('../', import.meta.url)), 'models/Kokoro-82M-v1.0-ONNX');

export async function createNarrator(speechSpeed, voiceName) {
  const voiceModel = await KokoroTTS.from_pretrained(modelPath, { dtype: 'q8', device: 'cpu' });
  return (spokenText) => voiceModel.generate(spokenText, { voice: voiceName, speed: speechSpeed });
}
