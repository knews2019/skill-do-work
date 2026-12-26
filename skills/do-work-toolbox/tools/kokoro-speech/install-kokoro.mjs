#!/usr/bin/env node
// Installs, updates or reinstalls the shared kokoro-say command. Run it again at any time.
// Everything is built and tried in a new folder. The old installation stays in use until then.
import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import * as fs from 'node:fs';
import { homedir } from 'node:os';
import { dirname, join } from 'node:path';
import { Readable } from 'node:stream';
import { pipeline } from 'node:stream/promises';
import { fileURLToPath } from 'node:url';

const source = fileURLToPath(new URL('./', import.meta.url));
const root = join(homedir(), '.local/share/kokoro');
const command = join(homedir(), '.local/bin/kokoro-say');
const narrateScript = join(root, 'bin/narrate.mjs');
const downloads = JSON.parse(fs.readFileSync(join(source, 'downloads.json'), 'utf8'));
const encoder = downloads.ffmpeg[`${process.platform}-${process.arch}`];
const onAppleSilicon = process.platform === 'darwin' && process.arch === 'arm64';

let workspace;
process.on('exit', () => {
  if (!workspace) return;
  const previous = join(workspace, 'previous');
  if (!fs.existsSync(root) && fs.existsSync(previous)) fs.renameSync(previous, root);
  fs.rmSync(workspace, { recursive: true, force: true });
});
for (const signal of ['SIGINT', 'SIGTERM', 'SIGHUP']) process.on(signal, () => process.exit(1));

try {
  await installKokoro();
} catch (error) {
  console.error(`Kokoro was not installed. ${error.message}`);
  if (fs.existsSync(root)) console.error(`The installation in ${root} was not changed.`);
  process.exitCode = 1;
}

async function installKokoro() {
  if (parseInt(process.versions.node) < 22) throw Error('Use Node 22 or newer.');
  if (!encoder) throw Error(`There is no FFmpeg build for ${process.platform} ${process.arch}. Use macOS or Linux on arm64 or x64.`);
  refuseForeignCommand();
  fs.mkdirSync(dirname(root), { recursive: true });
  workspace = fs.mkdtempSync(join(dirname(root), 'kokoro.install-'));
  const staged = join(workspace, 'kokoro');

  console.log('Installing the speech library.');
  fs.mkdirSync(staged, { mode: 0o700 });
  for (const name of ['bin', 'package.json', 'package-lock.json']) fs.cpSync(join(source, name), join(staged, name), { recursive: true });
  fs.chmodSync(join(staged, 'bin/narrate.mjs'), 0o755);
  runTool('npm', ['ci', '--ignore-scripts', '--no-audit', '--no-fund', '--loglevel=error'], staged);
  fs.symlinkSync('node_modules/kokoro-js', join(staged, 'kokoro-js'));
  for (const file of downloads.cpu) await fetchFile(file, staged);
  await addEncoder(staged);
  trySpeaking(staged, 'cpu', 'mp3');

  const backend = await addMLX(staged) ? 'MLX, with the CPU as fallback' : 'CPU';
  keepOtherFiles(staged);
  linkCommand();
  if (fs.existsSync(root)) fs.renameSync(root, join(workspace, 'previous'));
  fs.renameSync(staged, root);
  console.log(`${command} is ready. Backend: ${backend}.`);
}

// Another tool may own the name kokoro-say. Only our own link, or a dead one, is replaced.
function refuseForeignCommand() {
  if (!fs.existsSync(command)) return;
  const current = fs.statSync(command);
  const ours = fs.statSync(narrateScript, { throwIfNoEntry: false });
  if (current.ino !== ours?.ino || current.dev !== ours.dev) {
    throw Error(`${command} belongs to another tool. Move it away and run the installer again.`);
  }
}

function linkCommand() {
  const current = fs.lstatSync(command, { throwIfNoEntry: false });
  if (current?.isSymbolicLink() && fs.readlinkSync(command) === narrateScript) return;
  fs.mkdirSync(dirname(command), { recursive: true });
  fs.rmSync(command, { force: true });
  fs.symlinkSync(narrateScript, command);
}

function runTool(tool, options, folder) {
  try {
    execFileSync(tool, options, { cwd: folder, stdio: ['ignore', 'ignore', 'inherit'] });
  } catch (error) {
    throw Error(error.code === 'ENOENT' ? `${tool} was not found. Install it and run the installer again.` : `${tool} failed.`);
  }
}

async function fetchFile(file, staged) {
  const target = join(staged, file.path);
  const installedCopy = join(root, file.path);
  fs.mkdirSync(dirname(target), { recursive: true });
  if (fs.existsSync(installedCopy) && await hashFile(installedCopy) === file.sha256) {
    fs.copyFileSync(installedCopy, target, fs.constants.COPYFILE_FICLONE);
    return;
  }
  console.log(`Downloading ${file.path}.`);
  const response = await fetch(file.url);
  if (!response.ok) throw Error(`${file.url} answered ${response.status}.`);
  await pipeline(Readable.fromWeb(response.body), fs.createWriteStream(target));
  if (await hashFile(target) !== file.sha256) throw Error(`The download of ${file.path} does not match its checksum.`);
}

async function hashFile(path) {
  const hash = createHash('sha256');
  await pipeline(fs.createReadStream(path), hash);
  return hash.digest('hex');
}

// An encoder that works stays, also when it is not the pinned build.
async function addEncoder(staged) {
  const target = join(staged, encoder.path);
  const installedCopy = join(root, encoder.path);
  if (encoderWorks(installedCopy)) fs.copyFileSync(installedCopy, target, fs.constants.COPYFILE_FICLONE);
  else await fetchFile(encoder, staged);
  fs.chmodSync(target, 0o755);
}

function encoderWorks(path) {
  try {
    execFileSync(path, ['-v', 'error', '-f', 'lavfi', '-i', 'anullsrc=r=24000:cl=mono', '-t', '0.1',
      '-af', 'loudnorm', '-c:a', 'libmp3lame', '-f', 'null', '-'], { stdio: 'ignore' });
    return true;
  } catch {
    return false;
  }
}

// Speaks one sentence with the new files. The recording goes to a home folder that is deleted.
function trySpeaking(staged, backend, format) {
  const home = join(workspace, 'home');
  fs.mkdirSync(home, { recursive: true });
  const env = { ...process.env, HOME: home, KOKORO_BACKEND: backend };
  delete env.FFMPEG;
  const output = execFileSync(process.execPath, [join(staged, 'bin/narrate.mjs'), '--format', format], {
    input: 'The speech setup works.', encoding: 'utf8', env, stdio: ['pipe', 'pipe', 'inherit'],
  });
  if (!fs.existsSync(JSON.parse(output).outputPath)) throw Error(`The ${backend} backend made no recording.`);
}

async function addMLX(staged) {
  if (!onAppleSilicon) return false;
  const venv = join(staged, 'mlx/venv');
  const python = join(venv, 'bin/python');
  console.log('Installing MLX.');
  try {
    fs.cpSync(join(source, 'mlx'), join(staged, 'mlx'), { recursive: true });
    runTool('uv', ['venv', '--quiet', '--relocatable', '--python', '3.12', venv], staged);
    runTool('uv', ['pip', 'install', '--quiet', '--python', python, '--no-deps', '--require-hashes',
      '--only-binary', ':all:', '-r', join(source, 'mlx/requirements.txt')], staged);
    // Check Metal before the large model download.
    execFileSync(python, ['-I', '-c', 'import mlx.core as mx; mx.eval(mx.ones(2, stream=mx.gpu))'], { stdio: ['ignore', 'ignore', 'inherit'] });
    for (const file of downloads.mlx) await fetchFile(file, staged);
    trySpeaking(staged, 'mlx', 'wav');
    return true;
  } catch (error) {
    if (fs.existsSync(join(root, 'mlx/venv/bin/python'))) {
      throw Error(`MLX setup failed: ${error.message} To continue with the CPU only, delete ${join(root, 'mlx')} first.`);
    }
    console.error(`MLX setup failed, so speech uses the CPU: ${error.message}`);
    fs.rmSync(join(staged, 'mlx'), { recursive: true, force: true });
    return false;
  }
}

// Keeps what this installer does not make, such as the session-audio folder or another model.
function keepOtherFiles(staged) {
  for (const folder of ['', 'bin', 'models', 'mlx']) {
    if (!fs.existsSync(join(root, folder)) || !fs.existsSync(join(staged, folder))) continue;
    for (const name of fs.readdirSync(join(root, folder))) {
      const target = join(staged, folder, name);
      if (name === 'mlx' || fs.existsSync(target)) continue;
      fs.cpSync(join(root, folder, name), target, { recursive: true, verbatimSymlinks: true, mode: fs.constants.COPYFILE_FICLONE });
    }
  }
}
