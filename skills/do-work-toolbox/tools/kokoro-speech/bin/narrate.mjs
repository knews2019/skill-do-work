#!/usr/bin/env node
import { execFileSync } from 'node:child_process';
import { existsSync, mkdirSync } from 'node:fs';
import { homedir } from 'node:os';
import { join } from 'node:path';
import { text } from 'node:stream/consumers';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';

const { values: voiceOptions } = parseArgs({
  options: {
    voice: { type: 'string', default: 'af_heart' },
    speed: { type: 'string', default: '1.25' },
    format: { type: 'string', default: 'mp3' },
    help: { type: 'boolean' },
  },
});
if (voiceOptions.help) {
  console.log('Read plain English from stdin. Options: --speed 1.25 --voice af_heart --format mp3|wav');
  process.exit(0);
}
const speechSpeed = Number(voiceOptions.speed.trim().replace(/^[x×]|[x×]$/gi, ''));
if (!Number.isFinite(speechSpeed) || speechSpeed < 0.5 || speechSpeed > 2) {
  throw Error('Use a speaking speed from 0.5 to 2, for example --speed 1.25');
}
if (!['wav', 'mp3'].includes(voiceOptions.format)) throw Error('Choose mp3 or wav.');
if (process.stdin.isTTY) throw Error('Pipe the spoken script into this command.');
// A blocking read fails with EAGAIN when the text arrives late.
const spokenText = (await text(process.stdin)).trim();
if (!spokenText) throw Error('The spoken script is empty.');

// Keep individual calls short. Kokoro silently truncates oversized phoneme sequences.
const sentenceSplitter = new Intl.Segmenter('en', { granularity: 'sentence' });
const speechLines = Array.from(sentenceSplitter.segment(spokenText), (textPart) => textPart.segment.trim())
  .filter(Boolean);
const longLineIndex = speechLines.findIndex((lineText) => lineText.length > 240);
if (longLineIndex !== -1) throw Error('Split sentence ' + (longLineIndex + 1) + ' into shorter sentences.');

const ffmpegPath = process.env.FFMPEG || fileURLToPath(new URL('./ffmpeg', import.meta.url));
const backend = process.env.KOKORO_BACKEND || 'auto';
if (!['auto', 'mlx', 'cpu'].includes(backend)) throw Error('Choose auto, mlx or cpu.');
// The installer adds this Python only on Apple Silicon with working Metal.
const hasMLX = existsSync(new URL('../mlx/venv/bin/python', import.meta.url));
if (backend === 'mlx' && !hasMLX) throw Error('MLX is not installed. Run the Kokoro installer again or use KOKORO_BACKEND=auto.');
let rendered;
if (hasMLX && backend !== 'cpu') {
  try {
    const { renderMLX } = await import('./mlx.mjs');
    rendered = await renderMLX(speechLines, voiceOptions.voice, speechSpeed);
  } catch (error) {
    if (backend === 'mlx') {
      console.error('MLX failed.', error.message);
      process.exit(1);
    }
    console.error('MLX unavailable, retrying on CPU.', error.message.split('\n')[0]);
  }
}
if (process.env.KOKORO_DEBUG) console.error('Kokoro backend', rendered ? 'mlx' : 'cpu');
const speakLine = rendered ? null
  : await (await import('./narrator.mjs')).createNarrator(speechSpeed, voiceOptions.voice);
const sampleRate = 24000;
const audioChunks = [];
for (const [lineIndex, lineText] of speechLines.entries()) {
  const { audio: speechSamples, sampling_rate: actualRate } = rendered ? rendered[lineIndex] : await speakLine(lineText);
  if (actualRate !== sampleRate) throw Error('Unexpected Kokoro sample rate.');
  const isAudible = (sampleValue) => Math.abs(sampleValue) > 0.002;
  const firstSound = speechSamples.findIndex(isAudible);
  const lastSound = speechSamples.findLastIndex(isAudible);
  if (firstSound < 0) throw Error('No speech in sentence ' + (lineIndex + 1));
  // Trim only excess model silence. Preserve quiet consonants and a brief pause.
  const startSample = Math.max(0, firstSound - 0.08 * sampleRate);
  const stopSample = Math.min(speechSamples.length, lastSound + 0.16 * sampleRate);
  const trimmedLine = speechSamples.subarray(startSample, stopSample);
  audioChunks.push(Buffer.from(trimmedLine.buffer, trimmedLine.byteOffset, trimmedLine.byteLength));
}

const outputFolder = join(homedir(), 'Music', 'Kokoro');
mkdirSync(outputFolder, { recursive: true, mode: 0o700 });
const timeStamp = new Date().toISOString().replaceAll(':', '-');
const fileName = 'session-' + timeStamp + '-' + speechSpeed + 'x.' + voiceOptions.format;
const outputPath = join(outputFolder, fileName);
const codecOptions = voiceOptions.format === 'mp3' ? ['-c:a', 'libmp3lame', '-b:a', '128k'] : ['-c:a', 'pcm_s16le'];
const combinedSpeech = Buffer.concat(audioChunks);
execFileSync(ffmpegPath, [
  '-v', 'error', '-n', '-f', 'f32le', '-ar', String(sampleRate), '-ac', '1', '-i', 'pipe:0',
  '-af', 'loudnorm=I=-15:TP=-2:LRA=9', '-ar', '48000', ...codecOptions, outputPath,
], { input: combinedSpeech });
execFileSync(ffmpegPath, ['-v', 'error', '-xerror', '-i', outputPath, '-f', 'null', '-']);
const durationSeconds = combinedSpeech.length / Float32Array.BYTES_PER_ELEMENT / sampleRate;
console.log(JSON.stringify({ outputPath, speechSpeed, durationSeconds: Number(durationSeconds.toFixed(2)) }));
