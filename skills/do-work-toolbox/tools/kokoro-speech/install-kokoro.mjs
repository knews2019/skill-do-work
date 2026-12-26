#!/usr/bin/env node
// Installs, updates or reinstalls the shared kokoro-say command. Run it again at any time.
// Everything is built and tried in a new folder. The old installation stays in use until then.
import { execFileSync, spawnSync } from 'node:child_process';
import { createHash, randomUUID } from 'node:crypto';
import * as fs from 'node:fs';
import { cpus, homedir, release } from 'node:os';
import { basename, dirname, join, relative } from 'node:path';
import { Readable } from 'node:stream';
import { pipeline } from 'node:stream/promises';
import { fileURLToPath } from 'node:url';

const source = fileURLToPath(new URL('./', import.meta.url));
const root = join(homedir(), '.local/share/kokoro');
const command = join(homedir(), '.local/bin/kokoro-say');
const narrateScript = join(root, 'bin/narrate.mjs');
const downloads = JSON.parse(fs.readFileSync(join(source, 'downloads.json'), 'utf8'));
const encoder = downloads.ffmpeg[`${process.platform}-${process.arch}`];
// Everything that this installer makes. All other files in the installation belong to the user.
const madeHere = new Set(['package.json', 'package-lock.json', 'node_modules', 'kokoro-js',
  'bin/narrate.mjs', 'bin/narrator.mjs', 'bin/mlx.mjs', 'bin/ffmpeg', 'mlx/render.py', 'mlx/requirements.txt', 'mlx/venv',
  ...[...downloads.cpu, ...downloads.mlx].map((file) => file.path)]);

let workspace;
process.on('exit', () => { if (workspace) cleanWorkspace(workspace); });
for (const signal of ['SIGINT', 'SIGTERM', 'SIGHUP']) process.on(signal, () => process.exit(1));

try {
  await installKokoro();
} catch (error) {
  console.error(`Kokoro was not installed. ${error.message}`);
  if (pathExists(root)) console.error(`The installation in ${root} was not changed.`);
  process.exitCode = 1;
}

async function installKokoro() {
  if (parseInt(process.versions.node) < 22) throw Error('Use Node 22 or newer.');
  if (!encoder) throw Error(`There is no FFmpeg build for ${process.platform} ${process.arch}. Use macOS or Linux on arm64 or x64.`);
  // An Intel Node runs on Apple Silicon too, but it would replace MLX with slow, translated CPU speech.
  if (process.platform === 'darwin' && process.arch === 'x64' && cpus().some((cpu) => cpu.model.includes('Apple'))) {
    throw Error('This Node is built for Intel, but this Mac has Apple Silicon. Run the installer with a native arm64 Node.');
  }
  claimWorkspace();
  refuseForeignCommand();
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

  const mlxProblem = await addMLX(staged);
  if (mlxProblem) {
    fs.rmSync(join(staged, 'mlx'), { recursive: true, force: true });
    if (speaksWithMLX(root)) throw Error(`The old version speaks with MLX, but the new one cannot. ${mlxProblem}`);
    console.log(`Speech will use the CPU. ${mlxProblem}`);
  }
  if (fs.existsSync(root)) keepOtherFiles(staged);
  linkCommand();
  if (pathExists(root)) fs.renameSync(root, join(workspace, 'previous'));
  fs.renameSync(staged, root);
  console.log(`${command} is ready. Backend: ${mlxProblem ? 'CPU' : 'MLX, with the CPU as fallback'}.`);
}

// Also true for a link that leads nowhere.
function pathExists(path) {
  return fs.lstatSync(path, { throwIfNoEntry: false }) !== undefined;
}

// The folder name holds the process id. Each installer makes its own folder first and then looks
// for others, so two installers can never both go on.
function claimWorkspace() {
  const parent = dirname(root);
  fs.mkdirSync(parent, { recursive: true });
  workspace = fs.mkdtempSync(`${root}.install-${process.pid}-`);
  fs.mkdirSync(workspaceMarker(workspace));
  const others = fs.readdirSync(parent).filter((name) => name !== basename(workspace) &&
    /^kokoro\.install-[1-9]\d*-[a-zA-Z0-9]{6}$/.test(name) && workspaceMarker(join(parent, name)));
  for (const name of others) {
    const processId = name.split('-')[1];
    if (isInstaller(processId)) throw Error(`Another installation is running (process ${processId}). Wait until it ends and try again.`);
  }
  // Older installers had no marker. Their PID still matters, but we
  // cannot distinguish an abandoned switch from a copy made by the user.
  const folders = others.map((name) => join(parent, name));
  for (const folder of folders) cleanWorkspace(folder);
  if (!pathExists(root)) {
    for (const folder of folders) {
      const previous = join(folder, 'previous');
      if (workspaceMarker(folder) && pathExists(previous)) {
        throw Error(`Check the backup in ${previous}. If it is your old installation, move it back to ${root} and try again.`);
      }
    }
  }
}

// A backup can copy the name and contents, but has a different directory inode.
function workspaceMarker(folder) {
  const info = fs.lstatSync(folder, { bigint: true, throwIfNoEntry: false });
  if (info?.isDirectory()) return join(folder, '.kokoro-installer-' + info.ino);
}

function isWorkspace(folder) {
  const marker = workspaceMarker(folder);
  return marker && fs.lstatSync(marker, { throwIfNoEntry: false })?.isDirectory();
}

function isInstaller(processId) {
  try {
    return execFileSync('ps', ['-ww', '-o', 'args=', '-p', processId], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }).includes('install-kokoro.mjs');
  } catch (error) {
    return error.status !== 1; // Status 1 means that there is no such process.
  }
}

// Ends the work of an installer that finished, failed or was killed at any point.
function cleanWorkspace(folder) {
  if (!isWorkspace(folder)) return;
  const previous = join(folder, 'previous');
  if (pathExists(previous)) {
    if (!pathExists(root)) {
      fs.renameSync(previous, root);
      console.error('The old installation is back in place.');
    } else if (pathExists(join(folder, 'kokoro'))) {
      // The switch never finished, so the current installation does not hold the files of the old one.
      console.error(`An older installation is still in ${previous}. Copy what you need and delete ${folder}.`);
      return;
    }
  }
  try {
    fs.rmSync(folder, { recursive: true, force: true });
  } catch (error) {
    console.error(`Delete ${folder} yourself. ${error.message}`);
  }
}

// Another tool may own the name kokoro-say. Only our own command, or a dead link, is replaced.
function refuseForeignCommand() {
  if (fs.existsSync(command) && !leadsToScript()) {
    throw Error(`${command} belongs to another tool. Move it away and run the installer again.`);
  }
}

function leadsToScript() {
  const current = fs.statSync(command, { throwIfNoEntry: false });
  const ours = fs.statSync(narrateScript, { throwIfNoEntry: false });
  return current !== undefined && current.ino === ours?.ino && current.dev === ours.dev;
}

// The old command stays until the new link takes its place in one step.
function linkCommand() {
  refuseForeignCommand();
  const isLink = fs.lstatSync(command, { throwIfNoEntry: false })?.isSymbolicLink();
  if (isLink && leadsToScript()) {
    // A second link under node_modules can disappear when the new tree takes its place.
    const target = fs.readlinkSync(command);
    if (target === narrateScript || target === relative(dirname(command), narrateScript)) return;
  }
  const newLink = join(dirname(command), '.kokoro-say.' + randomUUID());
  fs.mkdirSync(dirname(command), { recursive: true });
  fs.symlinkSync(narrateScript, newLink);
  try {
    fs.renameSync(newLink, command);
  } catch (error) {
    fs.unlinkSync(newLink);
    throw error;
  }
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

// Speaks one sentence and returns the messages. The recording goes to a home folder that is deleted.
function trySpeaking(installation, backend, format) {
  const home = join(workspace, 'home');
  fs.mkdirSync(home, { recursive: true });
  const env = { ...process.env, HOME: home, KOKORO_BACKEND: backend, KOKORO_DEBUG: '1' };
  // Test the staged encoder in isolation, but probe the old installation as the user runs it.
  if (installation !== root) delete env.FFMPEG;
  const { status, stdout, stderr } = spawnSync(process.execPath, [join(installation, 'bin/narrate.mjs'), '--format', format], {
    input: 'The speech setup works.', encoding: 'utf8', env,
  });
  if (status !== 0) throw Error(`The ${backend} backend does not speak. ${stderr.trim().slice(-2000)}`);
  if (!fs.existsSync(JSON.parse(stdout).outputPath)) throw Error(`The ${backend} backend made no recording.`);
  return stderr;
}

// An older script may ignore the backend setting, so its own message decides.
function speaksWithMLX(installation) {
  try {
    return trySpeaking(installation, 'mlx', 'wav').includes('Kokoro backend mlx');
  } catch {
    return false;
  }
}

// Returns the reason when MLX cannot be used.
async function addMLX(staged) {
  // Darwin 24 is macOS 15, the oldest system with a build of the pinned MLX.
  if (process.platform !== 'darwin' || process.arch !== 'arm64' || parseInt(release()) < 24) {
    return 'MLX needs Apple Silicon and macOS 15 or newer.';
  }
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
  } catch (error) {
    return `The MLX setup failed: ${error.message}`;
  }
}

// Copies every file of the user, at any depth. Modes, times and links stay as they are.
function keepOtherFiles(staged, folder = '') {
  for (const entry of fs.readdirSync(join(root, folder), { withFileTypes: true })) {
    const path = join(folder, entry.name);
    if (madeHere.has(path)) continue;
    const original = join(root, path);
    const target = join(staged, path);
    if (entry.isDirectory()) {
      fs.mkdirSync(target, { recursive: true });
      keepOtherFiles(staged, path);
      continue;
    }
    if (pathExists(target)) throw Error(`The installer needs a folder at ${original}. Move what is there now to another place.`);
    if (entry.isSymbolicLink()) {
      fs.symlinkSync(fs.readlinkSync(original), target);
      continue;
    }
    const { mode, atime, mtime } = fs.statSync(original);
    fs.copyFileSync(original, target, fs.constants.COPYFILE_FICLONE);
    fs.utimesSync(target, atime, mtime);
    fs.chmodSync(target, mode);
  }
  // Last, because a folder can be read-only.
  fs.chmodSync(join(staged, folder), fs.statSync(join(root, folder)).mode);
}
