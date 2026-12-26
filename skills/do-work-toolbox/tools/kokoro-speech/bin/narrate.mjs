#!/usr/bin/env node
import { execFileSync } from 'node:child_process';
import { existsSync, mkdirSync } from 'node:fs';
import { homedir } from 'node:os';
import { join } from 'node:path';
import { text } from 'node:stream/consumers';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';

// Only messages we compose are safe to print. Library errors can contain the script or paths.
class SpeechError extends Error {}

let failure = 'Invalid options. Run kokoro-say --help.';
try {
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
    throw new SpeechError('Use a speaking speed from 0.5 to 2, for example --speed 1.25');
  }
  if (!['wav', 'mp3'].includes(voiceOptions.format)) throw new SpeechError('Choose mp3 or wav.');
  if (process.stdin.isTTY) throw new SpeechError('Pipe the spoken script into this command.');
  // A blocking read fails with EAGAIN when the text arrives late.
  failure = 'Could not read the spoken script.';
  const spokenText = (await text(process.stdin)).trim();
  if (!spokenText) throw new SpeechError('The spoken script is empty.');

  // Keep individual calls short. Kokoro silently truncates oversized phoneme sequences.
  const sentenceSplitter = new Intl.Segmenter('en', { granularity: 'sentence' });
  const speechLines = Array.from(sentenceSplitter.segment(spokenText), (textPart) => textPart.segment.trim())
    .filter(Boolean);
  const longLineIndex = speechLines.findIndex((lineText) => lineText.length > 240);
  if (longLineIndex !== -1) throw new SpeechError('Split sentence ' + (longLineIndex + 1) + ' into shorter sentences.');

  const ffmpegPath = process.env.FFMPEG || fileURLToPath(new URL('./ffmpeg', import.meta.url));
  const backend = process.env.KOKORO_BACKEND || 'auto';
  if (!['auto', 'mlx', 'cpu'].includes(backend)) throw new SpeechError('Choose auto, mlx or cpu.');
  // The installer adds this Python only on Apple Silicon with working Metal.
  const hasMLX = existsSync(new URL('../mlx/venv/bin/python', import.meta.url));
  if (backend === 'mlx' && !hasMLX) throw new SpeechError('MLX is not installed. Run the Kokoro installer again or use KOKORO_BACKEND=auto.');
  // kokoro-js prints its full voice table to stdout before throwing on an unknown voice.
  failure = 'Could not load the Kokoro speech library.';
  const { KokoroTTS } = await import('../kokoro-js/dist/kokoro.js');
  if (!Object.hasOwn(new KokoroTTS(null, null).voices, voiceOptions.voice)) throw new SpeechError('Voice not found.');

  let rendered;
  if (hasMLX && backend !== 'cpu') {
    try {
      const { renderMLX } = await import('./mlx.mjs');
      rendered = await renderMLX(speechLines, voiceOptions.voice, speechSpeed);
    } catch (error) {
      const reason = error.message?.replace(/^(ValueError|RuntimeError): /, '');
      const cause = ['Metal is unavailable', 'Invalid phoneme count', 'Invalid MLX audio', 'Invalid voice'].includes(reason)
        ? reason : 'Check the MLX model and Python environment.';
      if (backend === 'mlx') throw new SpeechError('MLX failed. ' + cause);
      console.error('MLX unavailable, retrying on CPU.', cause);
    }
  }
  if (process.env.KOKORO_DEBUG) console.error('Kokoro backend', rendered ? 'mlx' : 'cpu');
  failure = 'Could not load the Kokoro voice model.';
  const speakLine = rendered ? null
    : await (await import('./narrator.mjs')).createNarrator(speechSpeed, voiceOptions.voice);
  failure = 'Kokoro could not generate speech.';
  const sampleRate = 24000;
  const audioChunks = [];
  for (const [lineIndex, lineText] of speechLines.entries()) {
    const { audio: speechSamples, sampling_rate: actualRate } = rendered ? rendered[lineIndex] : await speakLine(lineText);
    if (actualRate !== sampleRate) throw new SpeechError('Unexpected Kokoro sample rate.');
    const isAudible = (sampleValue) => Math.abs(sampleValue) > 0.002;
    const firstSound = speechSamples.findIndex(isAudible);
    const lastSound = speechSamples.findLastIndex(isAudible);
    if (firstSound < 0) throw new SpeechError('No speech in sentence ' + (lineIndex + 1));
    // Trim only excess model silence. Preserve quiet consonants and a brief pause.
    const startSample = Math.max(0, firstSound - 0.08 * sampleRate);
    const stopSample = Math.min(speechSamples.length, lastSound + 0.16 * sampleRate);
    const trimmedLine = speechSamples.subarray(startSample, stopSample);
    audioChunks.push(Buffer.from(trimmedLine.buffer, trimmedLine.byteOffset, trimmedLine.byteLength));
  }

  failure = 'Could not create the recording folder.';
  const outputFolder = join(homedir(), 'Music', 'Kokoro');
  mkdirSync(outputFolder, { recursive: true, mode: 0o700 });
  const timeStamp = new Date().toISOString().replaceAll(':', '-');
  const fileName = 'session-' + timeStamp + '-' + speechSpeed + 'x.' + voiceOptions.format;
  const outputPath = join(outputFolder, fileName);
  const codecOptions = voiceOptions.format === 'mp3' ? ['-c:a', 'libmp3lame', '-b:a', '128k'] : ['-c:a', 'pcm_s16le'];
  const combinedSpeech = Buffer.concat(audioChunks);
  failure = 'FFmpeg could not encode the recording.';
  execFileSync(ffmpegPath, [
    '-v', 'error', '-n', '-f', 'f32le', '-ar', String(sampleRate), '-ac', '1', '-i', 'pipe:0',
    '-af', 'loudnorm=I=-15:TP=-2:LRA=9', '-ar', '48000', ...codecOptions, outputPath,
  ], { input: combinedSpeech, stdio: 'pipe' });
  failure = 'FFmpeg could not verify the recording.';
  execFileSync(ffmpegPath, ['-v', 'error', '-xerror', '-i', outputPath, '-f', 'null', '-'], { stdio: 'pipe' });
  const durationSeconds = combinedSpeech.length / Float32Array.BYTES_PER_ELEMENT / sampleRate;
  console.log(JSON.stringify({ outputPath, speechSpeed, durationSeconds: Number(durationSeconds.toFixed(2)) }));
} catch (error) {
  console.error(error instanceof SpeechError ? error.message : failure);
  process.exitCode = 1;
}
