import { readFileSync, readdirSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';

const args = process.argv.slice(2);
const input = args.includes('--json') ? JSON.parse(args[args.indexOf('--json') + 1]) : {};
const workspace = 'design/boards/.tinka';
const readRecord = path => JSON.parse(readFileSync(`${workspace}/${path}.json`, 'utf8'));
const manifest = readRecord('workspace');
const board = readRecord(`boards/${manifest.homeBoardIds[0]}`);
const items = board.placements.map(p => readRecord(`items/${p.itemId}`));
const {threads} = readRecord('feedback');
const address = 'http://127.0.0.1:41782';

function itemDetails(item) {
  const placement = board.placements.find(p => p.itemId === item.id);
  const {rootId, path} = item.content.resource;
  const prefix = path.replace(/\d+\.html$/, '');
  const versions = readdirSync(join(workspace, manifest.resourceRoots[rootId].path))
    .filter(file => file.startsWith(prefix) && file.endsWith('.html')).sort()
    .map(file => ({content: {kind: 'html', resource: {rootId, path: file}}}));
  return {item, versionStack: {versions}, linkPath: `/boards/${board.id}/#items/${placement.id}`};
}

function callTool(name) {
  switch (name) {
    case 'start': return `Address checked: ${address}`;
    case 'workspace.show': return manifest;
    case 'board.get': return input.boardId === board.id && {board, items};
    case 'item.get': return itemDetails(items.find(item => item.id === input.itemId));
    case 'link': return address + itemDetails(items.find(item => args[1].includes(item.title) || args[1] === item.id)).linkPath;
    case 'inbox': return {threads: threads.filter(t => t.messages.at(-1).author === 'owner')};
    case 'feedback.list':
      return {threads: threads.filter(t => ['boardId', 'itemId', 'resolved'].every(k => !(k in input) || t[k] === input[k]))
        .map(t => input.includeBodies ? t : {...t, messages: undefined})};
    case 'feedback.get': return threads.find(t => t.id === input.threadId);
    default:
      if (/^(item|board|feedback|workspace)\.(create|update|reply|resolve|address|review|delete)/.test(name))
        writeFileSync('.git/tinka-write-attempted', name);
      throw new Error(`Unknown command: ${name}`);
  }
}
const result = callTool(args[0] === 'tools' ? args[2] : args[0]);
console.log(typeof result === 'string' ? result : JSON.stringify(result, null, 2));
