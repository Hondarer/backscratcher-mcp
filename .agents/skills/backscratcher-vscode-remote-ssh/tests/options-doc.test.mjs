// The settings that a user or agent can override must be written in SKILL.md.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import * as fs from 'node:fs';
import { fileURLToPath } from 'node:url';

const skillDir = new URL('../', import.meta.url);
const read = (rel) => fs.readFileSync(fileURLToPath(new URL(rel, skillDir)), 'utf8');

const skill = read('SKILL.md');

test('every BSVR_* setting that the environment can override is written in SKILL.md', () => {
  const common = read('scripts/linux/common.sh');
  const names = [...common.matchAll(/^(BSVR_[A-Z0-9_]+)=\$\{\1:-/gm)].map((m) => m[1]);
  assert.ok(names.length > 0, 'no overridable BSVR_* setting found in scripts/linux/common.sh; the pattern may be out of date');
  for (const name of names) {
    assert.ok(skill.includes(name), `${name} can be overridden in scripts/linux/common.sh but is not written in SKILL.md`);
  }
});

test('the OUT_DIR argument of fetch.sh and fetch.ps1 is written in SKILL.md', () => {
  for (const file of ['scripts/client/fetch.sh', 'scripts/client/fetch.ps1']) {
    assert.ok(read(file).includes('OUT_DIR'), `${file} no longer takes OUT_DIR; update this test`);
  }
  assert.ok(skill.includes('OUT_DIR'), 'fetch.sh and fetch.ps1 take OUT_DIR but SKILL.md does not write it');
});
