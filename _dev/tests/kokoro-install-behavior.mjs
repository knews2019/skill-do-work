// Installs the shared kokoro-say command into throwaway home folders.
// npm, uv, Python, FFmpeg and the speech library are small stand-ins. The installer
// and the narration scripts are the shipped ones.
import assert from 'node:assert/strict';
import { execFileSync, spawn, spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import * as fs from 'node:fs';
import { createServer } from 'node:http';
import { tmpdir } from 'node:os';
import { dirname, join, relative } from 'node:path';
import { after, before, describe, test } from 'node:test';
import { fileURLToPath, pathToFileURL } from 'node:url';

const shippedTool = fileURLToPath(new URL('../../skills/do-work-toolbox/tools/kokoro-speech/', import.meta.url));
const sandbox = fs.realpathSync(fs.mkdtempSync(join(tmpdir(), 'kokoro-install-')));
// All test homes share one copy of these programs, for the same reason as in say() below.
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
  get voices() { return { af_heart: {}, af_bella: {} }; }
  static async from_pretrained() { return new KokoroTTS({}, {}); }
  async generate(text, options) {
    if (!Object.hasOwn(this.voices, options.voice)) {
      // kokoro-js also prints a table to stdout before it throws.
      console.table(this.voices);
      throw Error('Voice not found');
    }
    if (process.env.FAKE_RENDER === 'private') throw Error(text + ' /private/model TOKEN=secret');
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
let acceleratedHome;

// Files of the user, also deep inside the folders that the installer fills.
const ownFiles = [['models/Kokoro-82M-v1.0-ONNX/onnx/my-model.onnx', 0o600], ['mlx/model/.hidden', 0o644],
  ['mlx/my-script.py', 0o755], ['my-folder/deep/notes.txt', 0o640]];

before(async () => {
  for (const [name, content] of [['npm', fakeNPM], ['uv', fakeUV], ['python', fakePython]]) writeFile(join(sharedTools, name), content, 0o755);
  server = createServer((request, response) => {
    const [, mode, ...name] = request.url.split('/');
    response.end(mode === 'broken' ? 'wrong bytes' : name.join('/') === 'bin/ffmpeg' ? fakeEncoder : 'content of ' + name.join('/'));
  });
  await new Promise((ready) => server.listen(0, '127.0.0.1', ready));
  toolCopy = copyTool('tool', 'good');
  const machine = makeMachine('accelerated');
  installed(await machine.install());
  for (const [path, mode] of ownFiles) writeFile(join(machine.root, path), 'mine: ' + path, mode);
  fs.symlinkSync('my-script.py', join(machine.root, 'mlx/my-link.py'));
  fs.chmodSync(join(machine.root, 'my-folder'), 0o750);
  acceleratedHome = machine.home;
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

function makeMachine(name, { platform = 'darwin', arch = 'arm64', cpu = 'Apple M1', uv = true } = {}) {
  const base = join(sandbox, name);
  const home = join(base, 'home');
  const tools = join(base, 'tools');
  fs.mkdirSync(home, { recursive: true });
  fs.mkdirSync(tools);
  for (const tool of uv ? ['npm', 'uv'] : ['npm']) fs.symlinkSync(join(sharedTools, tool), join(tools, tool));
  fs.symlinkSync(process.execPath, join(tools, 'node'));
  const platformModule = join(base, 'platform.mjs');
  writeFile(platformModule, `import fs from 'node:fs';
import os from 'node:os';
import { syncBuiltinESMExports } from 'node:module';
Object.defineProperty(process, 'platform', { value: '${platform}' });
Object.defineProperty(process, 'arch', { value: '${arch}' });
os.cpus = () => [{ model: '${cpu}' }];
os.release = () => '25.0.0';
const { renameSync, symlinkSync } = fs;
fs.renameSync = (from, to) => {
  renameSync(from, to);
  if (process.env.SIGNAL_AFTER_MOVE_TO && to.endsWith(process.env.SIGNAL_AFTER_MOVE_TO)) process.kill(process.pid, process.env.SIGNAL_NAME);
};
fs.symlinkSync = (target, path) => {
  if (process.env.FAKE_DISK === 'full' && path.includes('/.local/bin/')) throw Error('ENOSPC: no space left on device');
  symlinkSync(target, path);
};
syncBuiltinESMExports();
`);
  const callLog = join(base, 'calls.log');
  writeFile(callLog, '');
  const env = { HOME: home, PATH: `${tools}:/usr/bin:/bin`, TMPDIR: base, CALL_LOG: callLog };
  const root = join(home, '.local/share/kokoro');
  return {
    home, root,
    command: join(home, '.local/bin/kokoro-say'),
    recordings: join(home, 'Music/Kokoro'),
    install: (extraEnv = {}, tool = toolCopy) => run(process.execPath, ['--import', pathToFileURL(platformModule).href, join(tool, 'install-kokoro.mjs')], { ...env, ...extraEnv }),
    // Started through node, because macOS scans each new program on its first start.
    say: (options, extraEnv = {}, delay = 0) => run(process.execPath, [join(home, '.local/bin/kokoro-say'), ...options], { ...env, ...extraEnv }, twoSentences, delay),
    takeCalls() {
      const calls = fs.readFileSync(callLog, 'utf8').split('\n').filter(Boolean);
      fs.writeFileSync(callLog, '');
      return calls;
    },
  };
}

function run(command, options, env, input = '', delay = 0) {
  let child;
  const finished = new Promise((finish) => {
    child = spawn(command, options, { env });
    let stdout = '';
    let stderr = '';
    child.stdout.on('data', (chunk) => { stdout += chunk; });
    child.stderr.on('data', (chunk) => { stderr += chunk; });
    child.stdin.on('error', () => {});
    child.on('error', (error) => finish({ status: -1, stdout, stderr: String(error) }));
    child.on('close', (status, signal) => finish({ status, signal, stdout, stderr }));
    setTimeout(() => child.stdin.end(input), delay);
  });
  return Object.assign(finished, { child });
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
  for (const program of [machine.command, join(machine.root, 'bin/ffmpeg')]) fs.accessSync(program, fs.constants.X_OK);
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

// A computer where MLX speaks and the user added files. It starts as a copy of one shared installation.
function makeAcceleratedMachine(name, options) {
  const machine = makeMachine(name, options);
  // Unlike cpSync, cp keeps the modes of folders.
  execFileSync('cp', ['-Rp', acceleratedHome + '/.', machine.home]);
  fs.rmSync(machine.command);
  fs.symlinkSync('../share/kokoro/bin/narrate.mjs', machine.command);
  return machine;
}

function checkOwnFiles(machine) {
  for (const [path, mode] of ownFiles) {
    assert.equal(fs.readFileSync(join(machine.root, path), 'utf8'), 'mine: ' + path);
    assert.equal(fs.statSync(join(machine.root, path)).mode & 0o777, mode, path);
  }
  assert.equal(fs.readlinkSync(join(machine.root, 'mlx/my-link.py')), 'my-script.py');
  assert.equal(fs.statSync(join(machine.root, 'my-folder')).mode & 0o777, 0o750);
}

describe('shared Kokoro installer', { concurrency: 6 }, () => {
  test('an update leaves unrelated folders and links alone even with installer-shaped names', async () => {
    const machine = makeAcceleratedMachine('lookalikes');
    const parent = dirname(machine.root);
    const killed = await machine.install({ SIGNAL_AFTER_MOVE_TO: '/share/kokoro', SIGNAL_NAME: 'SIGKILL' });
    assert.equal(killed.signal, 'SIGKILL');
    const original = fs.readdirSync(parent).find((name) => name.startsWith('kokoro.install-'));
    // A user backup can even contain the installer's own marker.
    fs.cpSync(join(parent, original), join(parent, 'kokoro.install-123456-Copied'), { recursive: true });
    for (const suffix of ['backup', '123456-Abc123']) {
      writeFile(join(parent, 'kokoro.install-' + suffix, 'previous/notes'), 'keep');
    }
    const link = join(parent, 'kokoro.install-123456-Xyz789');
    fs.symlinkSync('kokoro.install-backup', link);
    installed(await machine.install());
    assert.ok(!fs.existsSync(join(parent, original)));
    assert.equal(fs.readlinkSync(link), 'kokoro.install-backup');
    for (const suffix of ['backup', '123456-Abc123']) {
      assert.equal(fs.readFileSync(join(parent, 'kokoro.install-' + suffix, 'previous/notes'), 'utf8'), 'keep');
    }
    assert.ok(fs.existsSync(join(parent, 'kokoro.install-123456-Copied/previous/my-folder/deep/notes.txt')));
  });

  test('an indirect command survives replacement of node_modules', async () => {
    const machine = makeAcceleratedMachine('indirect');
    const intermediate = join(machine.root, 'node_modules/speech');
    fs.symlinkSync('../bin/narrate.mjs', intermediate);
    fs.unlinkSync(machine.command);
    fs.symlinkSync(intermediate, machine.command);
    checkRecording(machine, await machine.say([]), 'mp3', 1.25, mlxLevel);
    installed(await machine.install());
    await checkInstallation(machine, mlxLevel);
  });

  test('publishing the command leaves a pre-existing .kokoro-say.new alone', async () => {
    const machine = makeMachine('occupied');
    const other = join(dirname(machine.command), '.kokoro-say.new');
    writeFile(other, 'keep');
    installed(await machine.install());
    assert.equal(fs.readFileSync(other, 'utf8'), 'keep');
    assert.deepEqual(fs.readdirSync(dirname(machine.command)).sort(), ['.kokoro-say.new', 'kokoro-say']);
  });

  test('a working MLX installation with external FFMPEG survives an update without uv', async () => {
    const machine = makeAcceleratedMachine('external-encoder', { uv: false });
    const env = { FFMPEG: join(machine.home, 'external encoder') };
    fs.unlinkSync(join(machine.root, 'bin/ffmpeg'));
    // The staged CPU check must still use its own encoder.
    writeFile(env.FFMPEG, '#!/bin/sh\n[ "$KOKORO_BACKEND" = mlx ] || exit 1\n' + fakeEncoder, 0o755);
    const before = readTree(machine.root);
    const result = await machine.install(env);
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /old version speaks with MLX.*uv was not found/);
    assert.deepEqual(readTree(machine.root), before);
    checkRecording(machine, await machine.say([], { ...env, KOKORO_BACKEND: 'mlx' }), 'mp3', 1.25, mlxLevel);
  });

  test('an invalid voice reports the cause without a voice table, source or stack', async () => {
    const machine = makeAcceleratedMachine('invalid-voice');
    for (const backend of ['cpu', 'auto', 'mlx']) {
      const result = await machine.say(['--voice', 'no_such_voice'], { KOKORO_BACKEND: backend });
      assert.equal(result.status, 1);
      assert.match(result.stderr, /^Voice not found\.\n$/);
      assert.equal(result.stdout, '');
    }
  });

  test('library and encoder failures never echo speech, paths or secrets', async () => {
    const machine = makeAcceleratedMachine('private-diagnostics');
    for (const [env, cause] of [
      [{ FAKE_RENDER: 'private' }, /Kokoro/],
      [{ FFMPEG: join(machine.home, 'secret') }, /FFmpeg/],
    ]) {
      const result = await machine.say([], env);
      assert.equal(result.status, 1);
      assert.equal(result.stdout, '');
      assert.match(result.stderr, cause);
      assert.ok(result.stderr.length < 200);
      assert.doesNotMatch(result.stderr, /secret|sentence is here|[/\\]/);
    }
  });

  test('an interrupted upgrade from an unmarked installer reports the backup and leaves it alone', async () => {
    const machine = makeAcceleratedMachine('old-killed');
    const folder = machine.root + '.install-123456-Abc123';
    const previous = join(folder, 'previous');
    fs.mkdirSync(join(folder, 'kokoro'), { recursive: true });
    fs.renameSync(machine.root, previous);
    const result = await machine.install();
    assert.notEqual(result.status, 0);
    assert.ok(result.stderr.includes(previous));
    assert.ok(!fs.existsSync(machine.root));
    checkOwnFiles({ root: previous });
  });

  test('a run after a killed installer keeps the files of the user', async () => {
    await Promise.all(['/previous', '/share/kokoro'].map(async (place, index) => {
      const machine = makeAcceleratedMachine('killed-' + index);
      const killed = await machine.install({ SIGNAL_AFTER_MOVE_TO: place, SIGNAL_NAME: 'SIGKILL' });
      assert.equal(killed.signal, 'SIGKILL');
      assert.equal(fs.existsSync(machine.root), place !== '/previous');
      installed(await machine.install());
      checkOwnFiles(machine);
      assert.deepEqual(fs.readdirSync(dirname(machine.root)), ['kokoro']);
    }));
  });

  for (const legacy of [false, true]) {
    test('a second installer stops during the switch ' + (legacy ? 'without a marker' : 'with a marker'), async () => {
      const machine = makeAcceleratedMachine('two-installers-' + legacy);
      const first = machine.install({ SIGNAL_AFTER_MOVE_TO: '/previous', SIGNAL_NAME: 'SIGSTOP' });
      let second;
      try {
        const deadline = Date.now() + 20000;
        while (fs.existsSync(machine.root) && Date.now() < deadline) await new Promise((next) => setTimeout(next, 20));
        const parent = dirname(machine.root);
        const folder = join(parent, fs.readdirSync(parent).find((name) => name.startsWith('kokoro.install-')));
        const marker = join(folder, fs.readdirSync(folder).find((name) => name.startsWith('.kokoro-installer-')));
        if (legacy) fs.rmdirSync(marker);
        second = await machine.install();
        if (legacy) fs.mkdirSync(marker);
      } finally {
        first.child.kill('SIGCONT');
      }
      installed(await first);
      assert.notEqual(second.status, 0);
      assert.match(second.stderr, /Another installation is running/);
      checkOwnFiles(machine);
      assert.deepEqual(fs.readdirSync(dirname(machine.root)), ['kokoro']);
    });
  }

  test('added files stay at any depth, with their modes and links, with MLX and on a CPU-only computer', async () => {
    await Promise.all([{}, { platform: 'linux', arch: 'x64', cpu: 'Intel' }].map(async (options, index) => {
      const machine = makeAcceleratedMachine('own-files-' + index, options);
      // MLX of the other computer cannot speak here.
      if (index) fs.rmSync(join(machine.root, 'mlx/venv'), { recursive: true });
      installed(await machine.install());
      checkOwnFiles(machine);
      await checkInstallation(machine, index ? cpuLevel : mlxLevel);
    }));
  });

  test('a working command is never removed before its replacement exists', async () => {
    const machine = makeAcceleratedMachine('full-disk');
    installed(await machine.install({ FAKE_DISK: 'full' }));
    assert.equal(fs.readlinkSync(machine.command), '../share/kokoro/bin/narrate.mjs');
    // A hard link must be replaced, because it would keep the old script.
    fs.rmSync(machine.command);
    fs.linkSync(join(machine.root, 'bin/narrate.mjs'), machine.command);
    assert.notEqual((await machine.install({ FAKE_DISK: 'full' })).status, 0);
    assert.equal(fs.statSync(machine.command).ino, fs.statSync(join(machine.root, 'bin/narrate.mjs')).ino);
  });

  test('an Intel Node on Apple Silicon does not remove a working MLX', async () => {
    const machine = makeAcceleratedMachine('rosetta', { arch: 'x64', cpu: 'VirtualApple @ 2.50GHz processor' });
    const result = await machine.install();
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /native arm64 Node/);
    checkRecording(machine, await machine.say([]), 'mp3', 1.25, mlxLevel);
  });

  test('repairs the CPU speech when the old MLX is broken and uv is missing', async () => {
    const machine = makeAcceleratedMachine('broken-mlx', { uv: false });
    fs.rmSync(join(machine.root, 'mlx/venv/bin/python'));
    writeFile(join(machine.root, 'mlx/venv/bin/python'), 'not a program', 0o755);
    fs.rmSync(join(machine.root, 'bin/ffmpeg'));
    const result = await machine.install();
    installed(result);
    assert.match(result.stdout, /Speech will use the CPU\. The MLX setup failed: uv was not found/);
    checkOwnFiles(machine);
    await checkInstallation(machine, cpuLevel);
  });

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

  test('upgrades a CPU-only installation to MLX', async () => {
    const machine = makeMachine('upgrade');
    addOldInstallation(machine);
    installed(await machine.install());
    checkKeptFiles(machine);
    await checkInstallation(machine, mlxLevel);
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
    // The text arrives late, like from a slow program in front of the pipe.
    const debug = await machine.say([], { KOKORO_DEBUG: '1' }, 500);
    assert.equal(debug.status, 0, debug.stderr);
    assert.match(debug.stderr, /Kokoro backend mlx/);
  });

  test('leaves a kokoro-say of another tool alone', async () => {
    const machine = makeMachine('foreign');
    writeFile(machine.command, 'my own wrapper\n', 0o755);
    const oldHome = readTree(machine.home);
    assert.notEqual((await machine.install()).status, 0);
    assert.deepEqual(readTree(machine.home), oldHome);
  });

  const pythonWithFileLock = spawnSync('python3', ['-c', 'import fcntl'], { stdio: 'ignore' }).status === 0;
  test('render.py caps the MLX buffer cache and serializes parallel GPU runs', { skip: !pythonWithFileLock }, async () => {
    const renderSandbox = join(sandbox, 'render-lock-and-cache');
    const stubModules = join(renderSandbox, 'stubs');
    const tempParent = join(renderSandbox, 'tmp');
    fs.mkdirSync(tempParent, { recursive: true });
    fs.copyFileSync(join(shippedTool, 'mlx/render.py'), (writeFile(join(renderSandbox, 'mlx/model/config.json'), '{}'), join(renderSandbox, 'mlx/render.py')));
    writeFile(join(renderSandbox, 'mlx/model/kokoro-v1_0.safetensors'), 'weights');
    writeFile(join(renderSandbox, 'kokoro-js/voices/af_heart.bin'), Buffer.alloc(256 * 4));

    writeFile(join(stubModules, 'numpy.py'), `import builtins, struct
float32 = 'float32'
class SampleBuffer:
    def __init__(self, values): self.values = list(values)
    def ravel(self): return self
    def __abs__(self): return SampleBuffer([abs(v) for v in self.values])
    def __gt__(self, limit): return [v > limit for v in self.values]
    def tofile(self, target):
        with open(target, 'wb') as handle:
            handle.write(struct.pack('<' + 'f' * len(self.values), *self.values))
class StyleTable:
    def reshape(self, *_): return self
    def __len__(self): return 1
    def __getitem__(self, _): return [0.0] * 256
def fromfile(*_): return StyleTable()
def asarray(array_like): return SampleBuffer(array_like.values)
def isfinite(sample_buffer):
    class FiniteCheck:
        def all(self_inner): return len(sample_buffer.values) > 0
    return FiniteCheck()
def any(flags): return builtins.any(flags)
`);
    // Simulates MLX retaining freed buffers across varying sentence shapes unless cache_limit is 0 or clear_cache runs.
    writeFile(join(stubModules, 'mlx/__init__.py'), '');
    writeFile(join(stubModules, 'mlx/core.py'), `import atexit, os, time
gpu = 'gpu'
float32 = 'float32'
cache_limit = 19 * 1024 ** 3
cached_buffers = 0
def _record(event):
    with open(os.environ['RENDER_TRACE'], 'a', encoding='utf-8') as trace_file:
        trace_file.write(f'{os.getpid()} {time.monotonic():.6f} {event}\\n')
class metal:
    @staticmethod
    def is_available(): return True
class FakeArray:
    def __init__(self, values): self.values = values
    def astype(self, _): return self
def set_default_device(_):
    _record('gpu_enter')
    atexit.register(lambda: _record(f'gpu_exit cached={cached_buffers}'))
def set_cache_limit(limit):
    global cache_limit, cached_buffers
    cache_limit = limit
    if limit == 0: cached_buffers = 0
    _record(f'cache_limit={limit}')
def clear_cache():
    global cached_buffers
    cached_buffers = 0
    _record('clear_cache')
def allocate_scratch():
    global cached_buffers
    if cache_limit > 0: cached_buffers += 1
def load(_):
    allocate_scratch()
    return {'weight': 1}
def array(values): return FakeArray(values)
def eval(_): pass
`);
    writeFile(join(stubModules, 'mlx_audio/__init__.py'), '');
    writeFile(join(stubModules, 'mlx_audio/tts/__init__.py'), '');
    writeFile(join(stubModules, 'mlx_audio/tts/models/__init__.py'), '');
    writeFile(join(stubModules, 'mlx_audio/tts/models/kokoro/__init__.py'), '');
    writeFile(join(stubModules, 'mlx_audio/tts/models/kokoro/kokoro.py'), `import time
import mlx.core as mx
class ModelConfig:
    @staticmethod
    def from_dict(_): return ModelConfig()
class Model:
    def __init__(self, _): self.vocab = {'a': 1, 'b': 2}
    def sanitize(self, weights): return weights
    def load_weights(self, _): pass
    def eval(self): pass
    def parameters(self): return []
    def __call__(self, phonemes, _style, speed=1.0):
        time.sleep(0.12)
        mx.allocate_scratch()
        return mx.FakeArray([0.25 * speed] * (len(phonemes) * 8))
`);

    const tracePath = join(renderSandbox, 'trace.log');
    writeFile(tracePath, '');
    const requestBody = JSON.stringify({ voice: 'af_heart', speed: 1, lines: [[1], [1, 2], [1, 2, 1]] });
    const runRender = (folderName) => {
      const outputDir = join(tempParent, folderName);
      fs.mkdirSync(outputDir, { recursive: true });
      return run('python3', [join(renderSandbox, 'mlx/render.py'), outputDir],
        { ...process.env, PYTHONPATH: stubModules, RENDER_TRACE: tracePath }, requestBody);
    };

    const [firstRun, secondRun] = await Promise.all([runRender('kokoro-a'), runRender('kokoro-b')]);
    assert.equal(firstRun.status, 0, firstRun.stderr);
    assert.equal(secondRun.status, 0, secondRun.stderr);
    for (const folderName of ['kokoro-a', 'kokoro-b']) {
      for (const [lineIndex, phonemeCount] of [[0, 1], [1, 2], [2, 3]]) {
        assert.equal(fs.statSync(join(tempParent, folderName, String(lineIndex))).size, phonemeCount * 8 * 4);
      }
    }

    const spansByPid = new Map();
    let cacheLimitZeroCalls = 0;
    let clearCacheCalls = 0;
    for (const rawLine of fs.readFileSync(tracePath, 'utf8').trim().split('\n')) {
      const [pid, stamp, event, extra] = rawLine.split(' ');
      const span = spansByPid.get(pid) ?? {};
      if (event === 'gpu_enter') span.enter = Number(stamp);
      if (event === 'gpu_exit') {
        span.exit = Number(stamp);
        assert.equal(extra, 'cached=0');
      }
      if (event === 'cache_limit=0') cacheLimitZeroCalls += 1;
      if (event === 'clear_cache') clearCacheCalls += 1;
      spansByPid.set(pid, span);
    }
    assert.equal(spansByPid.size, 2);
    assert.equal(cacheLimitZeroCalls, 2);
    assert.equal(clearCacheCalls, 8);
    const [firstSpan, secondSpan] = [...spansByPid.values()].sort((left, right) => left.enter - right.enter);
    assert.ok(secondSpan.enter >= firstSpan.exit, `GPU runs overlapped: ${JSON.stringify([firstSpan, secondSpan])}`);

    const lockFile = join(tempParent, 'kokoro-mlx-gpu.lock');
    fs.rmSync(lockFile);
    fs.symlinkSync(join(renderSandbox, 'target.txt'), lockFile);
    const symlinkRun = await runRender('kokoro-symlink');
    assert.notEqual(symlinkRun.status, 0, 'lock open must refuse a planted symlink');
  });
});

