#!/usr/bin/env node
// i18n-extract.js — one-off: pull the en/zh dictionaries out of the legacy
// web/app/i18n.js into web/app/i18n/{en,zh}.json.
//
// The legacy file is a flat object of single-line, single-quoted entries, so a
// regex is lossless here. Run with --check to verify the JSON still matches.

'use strict';

const fs = require('fs');
const path = require('path');

const ROOT = path.resolve(__dirname, '..');
const SRC = path.join(ROOT, 'web/app/i18n.js');
const OUT_DIR = path.join(ROOT, 'web/app/i18n');

const ENTRY_RE = /^ {4}'([a-zA-Z0-9_.]+)': '(.*)',$/;

function parseLegacy() {
  const lines = fs.readFileSync(SRC, 'utf8').split('\n');
  const dicts = {};
  let current = null;
  let bad = [];
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    const open = line.match(/^ {2}([a-zA-Z-]+): \{$/);
    if (open) {
      current = open[1];
      dicts[current] = {};
      continue;
    }
    if (current && line === '  },') {
      current = null;
      continue;
    }
    if (!current) continue;
    const m = line.match(ENTRY_RE);
    if (m) {
      dicts[current][m[1]] = m[2];
    } else if (line.trim() !== '') {
      bad.push(`${i + 1}: ${line}`);
    }
  }
  return { dicts, bad };
}

const { dicts, bad } = parseLegacy();
if (bad.length) {
  console.error('unparsed lines:\n' + bad.join('\n'));
  process.exit(1);
}

for (const [lang, dict] of Object.entries(dicts)) {
  const keys = Object.keys(dict);
  const file = path.join(OUT_DIR, `${lang}.json`);
  const body = JSON.stringify(dict, null, 2) + '\n';
  if (process.argv.includes('--check')) {
    const have = fs.existsSync(file) ? fs.readFileSync(file, 'utf8') : '';
    console.log(`${lang}: ${keys.length} keys, ${have === body ? 'up to date' : 'STALE'}`);
    continue;
  }
  fs.mkdirSync(OUT_DIR, { recursive: true });
  fs.writeFileSync(file, body);
  console.log(`${lang}: wrote ${keys.length} keys to ${path.relative(ROOT, file)}`);
}
