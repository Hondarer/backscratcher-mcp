// version.env is the single definition of the code-server version and the target port range.
// These tests fail when a copy of those values in another file is left behind.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import * as fs from 'node:fs';
import { fileURLToPath } from 'node:url';

const skillDir = new URL('../', import.meta.url);
const read = (rel, base = skillDir) => fs.readFileSync(fileURLToPath(new URL(rel, base)), 'utf8');

function parseEnv(text) {
  const env = {};
  for (const line of text.split(/\r?\n/)) {
    const m = /^([A-Z][A-Z0-9_]*)=(.*)$/.exec(line);
    if (m) env[m[1]] = m[2].trim();
  }
  return env;
}

const env = parseEnv(read('version.env'));
const manifestPath = 'scripts/linux/remote-dns/manifest.json';
const manifest = JSON.parse(read(manifestPath));
const first = Number(env.CODE_SERVER_PORT_FIRST);
const last = Number(env.CODE_SERVER_PORT_LAST);

// SKILL.md files that mention the port range. The connect skill is skipped when it is not installed beside this one.
const skillDocs = [{ name: 'backscratcher-code-server/SKILL.md', rel: 'SKILL.md', base: skillDir }];
const connectDoc = new URL('../backscratcher-connect/SKILL.md', skillDir);
if (fs.existsSync(fileURLToPath(connectDoc))) {
  skillDocs.push({ name: 'backscratcher-connect/SKILL.md', rel: 'SKILL.md', base: new URL('../backscratcher-connect/', skillDir) });
}

// Converts a port glob made of literals, '?' and '[...]' sets to a RegExp. Anything else is rejected.
function portGlobToRegExp(glob) {
  let re = '';
  for (let i = 0; i < glob.length; i++) {
    const c = glob[i];
    if (/[0-9]/.test(c)) re += c;
    else if (c === '?') re += '[0-9]';
    else if (c === '[') {
      const end = glob.indexOf(']', i);
      assert.ok(end > i + 1, `unterminated [ in port glob ${glob}`);
      const set = glob.slice(i + 1, end);
      assert.match(set, /^[0-9]([0-9]|-[0-9])*$/, `unsupported character set [${set}] in port glob ${glob}`);
      re += `[${set}]`;
      i = end;
    } else assert.fail(`unsupported character ${c} in port glob ${glob}`);
  }
  return new RegExp(`^${re}$`);
}

test('version.env defines the values this test compares', () => {
  for (const key of ['CODE_SERVER_VERSION', 'CODE_SERVER_VSCODE_VERSION', 'CODE_SERVER_LINUX_AMD64_SHA256', 'CODE_SERVER_LINUX_ARM64_SHA256']) {
    assert.ok(env[key], `${key} is missing in version.env`);
  }
  assert.ok(Number.isInteger(first) && Number.isInteger(last) && first <= last, 'CODE_SERVER_PORT_FIRST and CODE_SERVER_PORT_LAST must be integers with FIRST <= LAST');
});

test('remote-dns manifest.json matches version.env', () => {
  const where = `${manifestPath} vs version.env`;
  assert.equal(manifest.codeServerVersion, env.CODE_SERVER_VERSION, `${where}: codeServerVersion / CODE_SERVER_VERSION`);
  assert.equal(manifest.vscodeVersion, env.CODE_SERVER_VSCODE_VERSION, `${where}: vscodeVersion / CODE_SERVER_VSCODE_VERSION`);
  assert.equal(manifest.platforms['linux-amd64'].archiveSha256, env.CODE_SERVER_LINUX_AMD64_SHA256, `${where}: linux-amd64 archiveSha256 / CODE_SERVER_LINUX_AMD64_SHA256`);
  assert.equal(manifest.platforms['linux-arm64'].archiveSha256, env.CODE_SERVER_LINUX_ARM64_SHA256, `${where}: linux-arm64 archiveSha256 / CODE_SERVER_LINUX_ARM64_SHA256`);
});

test('code-server SKILL.md does not hard-code the versions', () => {
  const text = read('SKILL.md');
  for (const key of ['CODE_SERVER_VERSION', 'CODE_SERVER_VSCODE_VERSION']) {
    assert.ok(!text.includes(env[key]), `SKILL.md contains ${key} (${env[key]}); write <version> or refer to version.env`);
  }
});

for (const doc of skillDocs) {
  test(`${doc.name}: port globs match exactly the range in version.env`, () => {
    const text = read(doc.rel, doc.base);
    const globs = [...text.matchAll(/127\.0\.0\.1:([0-9?[\]-]*[?[][0-9?[\]-]*)/g)].map((m) => m[1]);
    if (doc.rel === 'SKILL.md' && doc.name.startsWith('backscratcher-code-server')) {
      assert.ok(globs.length > 0, `no port glob found in ${doc.name}; the check would pass without checking anything`);
    }
    for (const glob of globs) {
      const re = portGlobToRegExp(glob);
      const matched = [];
      for (let port = 0; port <= 65535; port++) if (re.test(String(port))) matched.push(port);
      assert.deepEqual([matched[0], matched[matched.length - 1], matched.length], [first, last, last - first + 1],
        `${doc.name}: port glob ${glob} matches ${matched.length} ports (${matched[0]}-${matched[matched.length - 1]}), but version.env defines ${first}-${last}`);
    }
  });

  test(`${doc.name}: written port ranges match version.env`, () => {
    const text = read(doc.rel, doc.base);
    for (const m of text.matchAll(/\b(\d{4,5})[\u2013-](\d{4,5})\b/g)) {
      assert.deepEqual([Number(m[1]), Number(m[2])], [first, last], `${doc.name}: range ${m[0]} differs from version.env ${first}-${last}`);
    }
  });
}
