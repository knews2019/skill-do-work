#!/usr/bin/env node
// Length of every sentence of the sweep script, exactly as the voice tool cuts it.
// The listening bench needs these to play one sentence of a recording: a recording is
// the sentences joined end to end, so each sentence starts where the lengths before it end.
//
// Run:  node sentence_lengths.mjs <script.txt> <voice,voice> <speed,speed> <output.json>
import { readFileSync, writeFileSync } from 'node:fs';
import { homedir } from 'node:os';
import { join } from 'node:path';
import { pathToFileURL } from 'node:url';

const [scriptFile, voiceList, speedList, outputFile] = process.argv.slice(2);
if (!outputFile) throw Error('usage: sentence_lengths.mjs <script.txt> <voice,voice> <speed,speed> <output.json>');
const { createNarrator } = await import(pathToFileURL(join(homedir(), '.local/share/kokoro/bin/narrator.mjs')));
const sentenceSplitter = new Intl.Segmenter('en', { granularity: 'sentence' });
const speechLines = Array.from(sentenceSplitter.segment(readFileSync(scriptFile, 'utf8').trim()), (part) => part.segment.trim())
  .filter(Boolean);

const sentenceLengths = {};
for (const voiceName of voiceList.split(',')) {
  sentenceLengths[voiceName] = {};
  for (const speechSpeed of speedList.split(',')) {
    const speakLine = await createNarrator(Number(speechSpeed), voiceName);
    const lengths = [];
    for (const lineText of speechLines) {
      const { audio: speechSamples, sampling_rate: sampleRate } = await speakLine(lineText);
      const isAudible = (sampleValue) => Math.abs(sampleValue) > 0.002;
      // The same cut as narrate.mjs: from 0.08 s before the first sound to 0.16 s after the last.
      const startSample = Math.max(0, speechSamples.findIndex(isAudible) - 0.08 * sampleRate);
      const stopSample = Math.min(speechSamples.length, speechSamples.findLastIndex(isAudible) + 0.16 * sampleRate);
      lengths.push((stopSample - startSample) / sampleRate);
    }
    sentenceLengths[voiceName][speechSpeed] = lengths;
  }
}
writeFileSync(outputFile, JSON.stringify(sentenceLengths));
