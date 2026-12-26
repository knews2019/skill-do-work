// Installs the shared kokoro-say command into throwaway home folders.
// npm, uv, Python, FFmpeg and the speech library are small stand-ins. The installer
// and the narration scripts are the shipped ones.
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { createHash } from 'node:crypto';
import * as fs from 'node:fs';
import { createServer } from 'node:http';
import { tmpdir } from 'node:os';
import { dirname, join, relative } from 'node:path';
import { after, before, describe, test } from 'node:test';
import { fileURLToPath, pathToFileURL } from 'node:url';

const shippedTool = fileURLToPath(new URL('../../skills/do-work-toolbox/tools/kokoro-speech/', import.meta.url));
const sandbox = fs.realpathSync(fs.mkdtempSync(join(tmpdir(), 'kokoro-install-')));
// macOS scans every new program on its first start, so all test homes share one copy.
const sharedTools = join(sandbox, 'shared-tools');
const twoSentences = 'The first sentence is here. The second sentence follows.';
const cpuLevel = 0.5;
const mlxLevel = 0.25;

function writeFile(path, content, mode = 0o644) {
  fs.mkdirSync(dirname(path), { recursive: true });
  fs.writeFileSync(path, content, { mode });
}

// The encoder keeps the raw samples behind a real file signature, so a test can see who spoke.
const fakeEncoder = `#!/bin/sh
for option do output=$option; done
case "$*" in
  *lavfi*) ;;
  *pipe:0*.wav) { printf RIFF; cat; } > "$output" ;;
  *pipe:0*) { printf '\\377\\373\\220\\000'; cat; } > "$output" ;;
  *) for option do [ "$last" = -i ] && test -s "$option" && exit 0; last=$option; done; exit 1 ;;
esac
`;

const fakePython = `#!/usr/bin/env node
const { appendFileSync, readFileSync, writeFileSync } = require('node:fs');
const { join } = require('node:path');
const options = process.argv.slice(2);
if (options.includes('-c')) {
  if (process.env.FAKE_METAL === 'missing') { console.error('RuntimeError: No Metal device'); process.exit(1); }
  process.exit(0);
}
appendFileSync(process.env.CALL_LOG, 'python\\n');
JSON.parse(readFileSync(0, 'utf8')).lines.forEach((ids, index) => {
  if (index === 1 && process.env.FAKE_RENDER === 'fail-second') {
    console.error('Traceback\\nValueError: Invalid MLX audio');
    process.exit(1);
  }
  writeFileSync(join(options.at(-1), String(index)), Buffer.from(new Float32Array(ids.length * 100).fill(${mlxLevel}).buffer));
});
`;

const fakeUV = `#!/usr/bin/env node
const { appendFileSync, mkdirSync, symlinkSync } = require('node:fs');
const { join } = require('node:path');
const options = process.argv.slice(2);
appendFileSync(process.env.CALL_LOG, 'uv ' + options[0] + '\\n');
if (options[0] === 'venv') {
  mkdirSync(join(options.at(-1), 'bin'), { recursive: true });
  symlinkSync(${JSON.stringify(join(sharedTools, 'python'))}, join(options.at(-1), 'bin/python'));
}
`;

const fakeSpeechLibrary = `import { appendFileSync } from 'node:fs';
export class KokoroTTS {
  constructor(model, tokenizer) { this.model = model; this.tokenizer = tokenizer; }
  static async from_pretrained() { return new KokoroTTS({}, {}); }
  async generate(text, options) {
    if (!options.voice.startsWith('af_')) throw Error('Voice not found');
    this.text = text;
    return this.generate_from_ids({ data: [0n, ...Array.from(text, () => 7n), 0n] }, options);
  }
  async generate_from_ids(ids) {
    appendFileSync(process.env.CALL_LOG, 'cpu ' + this.text + '\\n');
    return { audio: new Float32Array(ids.data.length * 100).fill(${cpuLevel}), sampling_rate: 24000 };
  }
}
`;

const fakeNPM = `#!/usr/bin/env node
const { appendFileSync, mkdirSync, writeFileSync } = require('node:fs');
appendFileSync(process.env.CALL_LOG, 'npm ' + process.argv.slice(2).join(' ') + '\\n');
const packages = { 'kokoro-js': ['dist/kokoro.js', ${JSON.stringify(fakeSpeechLibrary)}],
  '@huggingface/transformers': ['index.js', "import { appendFileSync } from 'node:fs';\\nexport const AutoTokenizer = { from_pretrained: async () => { appendFileSync(process.env.CALL_LOG, 'tokenizer\\\\n'); return {}; } };\\n"] };
for (const [name, [entry, source]] of Object.entries(packages)) {
  mkdirSync('node_modules/' + name + '/dist', { recursive: true });
  writeFileSync('node_modules/' + name + '/package.json', JSON.stringify({ name, type: 'module', exports: './' + entry }));
  writeFileSync('node_modules/' + name + '/' + entry, source);
}
`;

let server;
let toolCopy;

before(async () => {
  for (const [name, content] of [['npm', fakeNPM], ['uv', fakeUV], ['python', fakePython]]) writeFile(join(sharedTools, name), content, 0o755);
  server = createServer((request, response) => {
    const [, mode, ...name] = request.url.split('/');
    response.end(mode === 'broken' ? 'wrong bytes' : name.join('/') === 'bin/ffmpeg' ? fakeEncoder : 'content of ' + name.join('/'));
  });
  await new Promise((ready) => server.listen(0, '127.0.0.1', ready));
  toolCopy = copyTool('tool', 'good');
});
after(() => {
  server.close();
  fs.rmSync(sandbox, { recursive: true, force: true });
});

// Same shipped files, with every download answered by the local server.
function copyTool(name, mode, isBroken = () => true) {
  const folder = join(sandbox, name);
  fs.cpSync(shippedTool, folder, { recursive: true });
  const listPath = join(folder, 'downloads.json');
  const downloads = JSON.parse(fs.readFileSync(listPath, 'utf8'));
  for (const entry of [...downloads.cpu, ...downloads.mlx, ...Object.values(downloads.ffmpeg)]) {
    const body = entry.path === 'bin/ffmpeg' ? fakeEncoder : 'content of ' + entry.path;
    entry.sha256 = createHash('sha256').update(body).digest('hex');
    entry.url = `http://127.0.0.1:${server.address().port}/${isBroken(entry) ? mode : 'good'}/${entry.path}`;
  }
  fs.writeFileSync(listPath, JSON.stringify(downloads));
  return folder;
}

function makeMachine(name, { platform = 'darwin', arch = 'arm64', uv = true } = {}) {
  const base = join(sandbox, name);
  const home = join(base, 'home');
  const tools = join(base, 'tools');
  fs.mkdirSync(home, { recursive: true });
  fs.mkdirSync(tools);
  for (const tool of uv ? ['npm', 'uv'] : ['npm']) fs.symlinkSync(join(sharedTools, tool), join(tools, tool));
  fs.symlinkSync(process.execPath, join(tools, 'node'));
  const platformModule = join(base, 'platform.mjs');
  writeFile(platformModule, `Object.defineProperty(process, 'platform', { value: '${platform}' });\nObject.defineProperty(process, 'arch', { value: '${arch}' });\n`);
  const callLog = join(base, 'calls.log');
  writeFile(callLog, '');
  const env = { HOME: home, PATH: `${tools}:/usr/bin:/bin`, TMPDIR: base, CALL_LOG: callLog };
  const root = join(home, '.local/share/kokoro');
  return {
    home, root,
    command: join(home, '.local/bin/kokoro-say'),
    recordings: join(home, 'Music/Kokoro'),
    install: (extraEnv = {}, tool = toolCopy) => run(process.execPath, ['--import', pathToFileURL(platformModule).href, join(tool, 'install-kokoro.mjs')], { ...env, ...extraEnv }),
    say: (options, extraEnv = {}) => run(join(home, '.local/bin/kokoro-say'), options, { ...env, ...extraEnv }, twoSentences),
    takeCalls() {
      const calls = fs.readFileSync(callLog, 'utf8').split('\n').filter(Boolean);
      fs.writeFileSync(callLog, '');
      return calls;
    },
  };
}

function run(command, options, env, input = '') {
  return new Promise((finish) => {
    const child = spawn(command, options, { env });
    let stdout = '';
    let stderr = '';
    child.stdout.on('data', (chunk) => { stdout += chunk; });
    child.stderr.on('data', (chunk) => { stderr += chunk; });
    child.stdin.on('error', () => {});
    child.on('error', (error) => finish({ status: -1, stdout, stderr: String(error) }));
    child.on('close', (status) => finish({ status, stdout, stderr }));
    child.stdin.end(input);
  });
}

function installed(result) {
  assert.equal(result.status, 0, result.stdout + result.stderr);
}

// One complete recording: one JSON object, in the usual place, and every sample from one backend.
function checkRecording(machine, result, format, speed, level) {
  assert.equal(result.status, 0, result.stderr);
  const recording = JSON.parse(result.stdout);
  assert.deepEqual(Object.keys(recording).sort(), ['durationSeconds', 'outputPath', 'speechSpeed']);
  assert.equal(dirname(recording.outputPath), machine.recordings);
  assert.ok(recording.outputPath.endsWith(`-${speed}x.${format}`), recording.outputPath);
  assert.equal(recording.speechSpeed, speed);
  assert.ok(recording.durationSeconds > 0);
  const samples = new Float32Array(new Uint8Array(fs.readFileSync(recording.outputPath).subarray(4)).buffer);
  assert.ok(samples.length > 0 && samples.every((value) => value === level), 'samples from another backend');
  return recording.outputPath;
}

async function checkInstallation(machine, level) {
  assert.ok(fs.lstatSync(machine.command).isSymbolicLink());
  assert.equal(fs.statSync(machine.command).ino, fs.statSync(join(machine.root, 'bin/narrate.mjs')).ino);
  fs.accessSync(join(machine.root, 'bin/ffmpeg'), fs.constants.X_OK);
  assert.deepEqual(fs.readdirSync(dirname(machine.root)), ['kokoro'], 'working files left behind');
  checkRecording(machine, await machine.say(['--format', 'wav', '--speed', '1', '--voice', 'af_bella']), 'wav', 1, level);
  checkRecording(machine, await machine.say([]), 'mp3', 1.25, level);
}

function readTree(folder) {
  return fs.readdirSync(folder, { recursive: true, withFileTypes: true })
    .filter((entry) => !entry.isDirectory())
    .map((entry) => join(entry.parentPath, entry.name))
    .map((path) => [relative(folder, path), fs.lstatSync(path).isSymbolicLink() ? fs.readlinkSync(path) : fs.readFileSync(path, 'utf8')])
    .sort(([left], [right]) => left < right ? -1 : 1);
}

// What a hand-made CPU installation holds: its own encoder, the session-audio folder and recordings.
function addOldInstallation(machine) {
  writeFile(join(machine.root, 'bin/narrate.mjs'), 'old narrate\n', 0o755);
  writeFile(join(machine.root, 'bin/ffmpeg'), fakeEncoder + '# the encoder of this user\n', 0o755);
  writeFile(join(machine.root, 'session-audio/SKILL.md'), 'my skill\n');
  fs.mkdirSync(join(machine.root, 'session-audio/scripts'));
  fs.symlinkSync('../../bin/narrate.mjs', join(machine.root, 'session-audio/scripts/narrate.mjs'));
  writeFile(join(machine.root, 'models/my-other-model/model.onnx'), 'mine\n');
  writeFile(join(machine.recordings, 'session-old.mp3'), 'old recording\n');
  fs.mkdirSync(dirname(machine.command), { recursive: true });
  fs.symlinkSync(join(machine.root, 'bin/narrate.mjs'), machine.command);
}

function checkKeptFiles(machine) {
  assert.match(fs.readFileSync(join(machine.root, 'bin/ffmpeg'), 'utf8'), /the encoder of this user/);
  assert.equal(fs.readFileSync(join(machine.root, 'session-audio/SKILL.md'), 'utf8'), 'my skill\n');
  assert.equal(fs.realpathSync(join(machine.root, 'session-audio/scripts/narrate.mjs')), join(machine.root, 'bin/narrate.mjs'));
  assert.equal(fs.readFileSync(join(machine.root, 'models/my-other-model/model.onnx'), 'utf8'), 'mine\n');
  assert.equal(fs.readFileSync(join(machine.recordings, 'session-old.mp3'), 'utf8'), 'old recording\n');
}

describe('shared Kokoro installer', { concurrency: 4 }, () => {
  test('installs into an empty home, and a second run keeps recordings and reuses the models', async () => {
    const machine = makeMachine('fresh');
    installed(await machine.install());
    assert.ok(!fs.existsSync(machine.recordings), 'the check of the installer left a recording');
    await checkInstallation(machine, mlxLevel);
    const recordings = readTree(machine.recordings);
    // Every download is broken now, so a repeat must reuse what it already has.
    installed(await machine.install({}, copyTool('tool-offline', 'broken')));
    assert.deepEqual(readTree(machine.recordings), recordings);
    await checkInstallation(machine, mlxLevel);
  });

  test('upgrades a CPU-only installation and then an accelerated one', async () => {
    const machine = makeMachine('upgrade');
    addOldInstallation(machine);
    for (const pass of ['CPU-only', 'accelerated']) {
      installed(await machine.install());
      checkKeptFiles(machine);
      await checkInstallation(machine, mlxLevel);
      if (pass === 'CPU-only') writeFile(join(machine.root, 'bin/narrate.mjs'), 'changed by hand\n', 0o755);
    }
  });

  test('a broken download changes nothing', async () => {
    const machine = makeMachine('broken');
    addOldInstallation(machine);
    const oldHome = readTree(machine.home);
    const result = await machine.install({}, copyTool('tool-broken', 'broken'));
    assert.notEqual(result.status, 0);
    assert.deepEqual(readTree(machine.home), oldHome);
  });

  test('a failed MLX setup gives a CPU command, but never replaces a working MLX one', async () => {
    const [noUV, noMetal, noWeights] = [makeMachine('no-uv', { uv: false }), makeMachine('no-metal'), makeMachine('no-weights')];
    const brokenWeights = copyTool('tool-no-weights', 'broken', (entry) => entry.path.startsWith('mlx/'));
    await Promise.all([[noUV], [noMetal, { FAKE_METAL: 'missing' }], [noWeights, {}, brokenWeights]].map(async ([machine, ...setup]) => {
      installed(await machine.install(...setup));
      await checkInstallation(machine, cpuLevel);
    }));

    installed(await noMetal.install());
    const accelerated = readTree(noMetal.root);
    assert.notEqual((await noMetal.install({ FAKE_METAL: 'missing' })).status, 0);
    assert.deepEqual(readTree(noMetal.root), accelerated);
  });

  test('a computer without Apple Silicon never touches MLX', async () => {
    const machine = makeMachine('linux', { platform: 'linux', arch: 'x64' });
    installed(await machine.install());
    machine.takeCalls().forEach((call) => assert.doesNotMatch(call, /^(uv|python|tokenizer)/));
    await checkInstallation(machine, cpuLevel);
    machine.takeCalls().forEach((call) => assert.match(call, /^cpu /));
    const forced = await machine.say([], { KOKORO_BACKEND: 'mlx' });
    assert.notEqual(forced.status, 0);
    assert.equal(forced.stdout, '');
    assert.match(forced.stderr, /MLX is not installed/);
  });

  test('a render that fails on the second sentence becomes one complete CPU recording', async () => {
    const machine = makeMachine('backends');
    installed(await machine.install());
    machine.takeCalls();
    const failing = { FAKE_RENDER: 'fail-second', KOKORO_DEBUG: '1' };
    for (const format of ['mp3', 'wav']) {
      const result = await machine.say(['--format', format], failing);
      checkRecording(machine, result, format, 1.25, cpuLevel);
      assert.match(result.stderr, /Invalid MLX audio/);
      assert.match(result.stderr, /Kokoro backend cpu/);
      const spoken = machine.takeCalls().filter((call) => call.startsWith('cpu '));
      assert.deepEqual(spoken, ['cpu The first sentence is here.', 'cpu The second sentence follows.']);
    }

    const before = fs.readdirSync(machine.recordings);
    const forced = await machine.say([], { ...failing, KOKORO_BACKEND: 'mlx' });
    assert.notEqual(forced.status, 0);
    assert.equal(forced.stdout, '');
    assert.match(forced.stderr, /Invalid MLX audio/);
    assert.deepEqual(fs.readdirSync(machine.recordings), before);
    machine.takeCalls();

    checkRecording(machine, await machine.say([], { KOKORO_BACKEND: 'cpu' }), 'mp3', 1.25, cpuLevel);
    assert.ok(!machine.takeCalls().includes('python'));
    const debug = await machine.say([], { KOKORO_DEBUG: '1' });
    assert.match(debug.stderr, /Kokoro backend mlx/);
  });

  test('leaves a kokoro-say of another tool alone', async () => {
    const machine = makeMachine('foreign');
    writeFile(machine.command, 'my own wrapper\n', 0o755);
    const oldHome = readTree(machine.home);
    assert.notEqual((await machine.install()).status, 0);
    assert.deepEqual(readTree(machine.home), oldHome);
  });
});

