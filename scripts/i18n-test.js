#!/usr/bin/env node
// i18n-test.js — exercise the generated t() in Node, without a browser.
//
//   node scripts/i18n-test.js
//
// Loads web/app/i18n.js plus every web/app/i18n/<lang>.js into a sandbox with
// a stub `state` and `document`, then asserts that t() never returns a bare
// key and never leaves a {placeholder} behind, for every locale and every
// count that the UI can produce. Also pins the CLDR boundaries that decide
// which plural form a language shows, since those are easy to break by
// swapping an Intl option.

'use strict';

const fs = require('fs');
const path = require('path');
const vm = require('vm');

const ROOT = path.resolve(__dirname, '..');
const SRC_DIR = path.join(ROOT, 'web/app/i18n');
const RUNTIME = path.join(ROOT, 'web/app/i18n.js');

const COUNTS = [0, 1, 2, 3, 4, 5, 11, 21, 22, 100, 101, 1000];
const BARE_KEY_RE = /^[a-z][a-zA-Z0-9]*(\.[a-zA-Z0-9]+)+$/;
const LEFTOVER_RE = /\{[a-zA-Z0-9_]+\}/;

let failures = 0;
const fail = (msg) => { failures++; console.log(`  FAIL ${msg}`); };

// The runtime script is a classic script that assigns top-level consts, so run
// it in a vm context and reach the bindings through a getter it exposes.
function loadRuntime(lang) {
  const files = [RUNTIME];
  const langFile = path.join(SRC_DIR, `${lang}.js`);
  if (lang !== 'en' && fs.existsSync(langFile)) files.push(langFile);

  const sandbox = {
    console,
    Intl,
    state: { lang },
    // loadLang() only touches document when it has to fetch a file, which
    // never happens here because every language is preloaded.
    document: { head: { appendChild() {} }, createElement: () => ({}) },
    Promise,
  };
  vm.createContext(sandbox);
  for (const f of files) {
    vm.runInContext(fs.readFileSync(f, 'utf8'), sandbox, { filename: f });
  }
  vm.runInContext('globalThis.__t = t; globalThis.__langs = LANGS;', sandbox);
  return { t: sandbox.__t, langs: sandbox.__langs };
}

const langs = loadRuntime('en').langs;
const en = JSON.parse(fs.readFileSync(path.join(SRC_DIR, 'en.json'), 'utf8'));

// Every bare key that interpolates a count, with the variable it counts on and
// the full set of placeholders its callers pass.
const PLURAL_SUFFIX_RE = /\.(one|few|many)$/;
const countKeys = [];
for (const [key, val] of Object.entries(en)) {
  if (PLURAL_SUFFIX_RE.test(key)) continue;
  const vars = {};
  for (const ph of val.match(/\{[a-zA-Z0-9_]+\}/g) || []) {
    vars[ph.slice(1, -1)] = 0;
  }
  if ('n' in vars) countKeys.push({ key, vars, pluralVar: undefined });
  else if ('total' in vars) countKeys.push({ key, vars, pluralVar: 'total' });
}

console.log(`locales: ${langs.length}, count keys: ${countKeys.length}, counts: ${COUNTS.length}`);

// 1. No bare key, no leftover placeholder — across every locale and count.
for (const l of langs) {
  const code = fs.existsSync(path.join(SRC_DIR, `${l.code}.json`)) ? l.code : 'en';
  const { t } = loadRuntime(code);
  for (const { key, vars: baseVars, pluralVar } of countKeys) {
    for (const n of COUNTS) {
      const vars = { ...baseVars, n, ...(pluralVar ? { [pluralVar]: n } : {}) };
      const out = t(key, vars, pluralVar);
      if (BARE_KEY_RE.test(out)) fail(`${code} ${key} n=${n}: bare key "${out}"`);
      else if (LEFTOVER_RE.test(out)) fail(`${code} ${key} n=${n}: leftover placeholder "${out}"`);
    }
  }
}

// 2. English actually switches to the singular form; this is the bug that
//    motivated plural support ("1 messages").
{
  const { t } = loadRuntime('en');
  const cases = [
    ['group.count', '1 message', '2 messages'],
    ['bulk.deleted', 'Deleted 1 message', 'Deleted 2 messages'],
    ['bulk.confirmTitle', 'Delete 1 message?', 'Delete 2 messages?'],
    ['toast.newMail', 'Received 1 new message', 'Received 2 new messages'],
  ];
  for (const [key, one, other] of cases) {
    const gotOne = t(key, { n: 1 });
    const gotOther = t(key, { n: 2 });
    if (gotOne !== one) fail(`en ${key} n=1: got "${gotOne}", want "${one}"`);
    if (gotOther !== other) fail(`en ${key} n=2: got "${gotOther}", want "${other}"`);
  }
  // list.counts counts on {total}, not on {n}.
  const sub1 = t('list.counts', { total: 1, unread: 0 }, 'total');
  const sub2 = t('list.counts', { total: 2, unread: 0 }, 'total');
  if (sub1 !== '1 message · 0 unread') fail(`en list.counts total=1: got "${sub1}"`);
  if (sub2 !== '2 messages · 0 unread') fail(`en list.counts total=2: got "${sub2}"`);
}

// 3. Russian CLDR boundaries, which a wrong Intl option would silently shift.
{
  const rules = new Intl.PluralRules('ru');
  const expected = { 1: 'one', 2: 'few', 3: 'few', 4: 'few', 5: 'many', 11: 'many', 21: 'one', 22: 'few', 100: 'many' };
  for (const [n, cat] of Object.entries(expected)) {
    const got = rules.select(Number(n));
    if (got !== cat) fail(`ru plural category for ${n}: got ${got}, want ${cat}`);
  }
  // Until ru.json exists t() must fall back to English rather than emit the
  // key, and must still pick the English category for the Russian locale.
  const { t } = loadRuntime('ru');
  const out = t('group.count', { n: 5 });
  if (BARE_KEY_RE.test(out)) fail(`ru fallback group.count: bare key "${out}"`);
}

// 4. A language with no dictionary degrades to English, never to a bare key,
//    and never throws on the plural lookup for its (unknown) locale.
{
  const { t } = loadRuntime('xx');   // registered nowhere, so no file loads
  const out = t('sidebar.compose', {});
  if (out !== 'Compose') fail(`unknown-lang fallback sidebar.compose: got "${out}", want "Compose"`);
  const counted = t('group.count', { n: 1 });
  if (BARE_KEY_RE.test(counted)) fail(`unknown-lang fallback group.count: bare key "${counted}"`);
}

// 5. A key that does not exist anywhere returns itself, so a typo is visible
//    in the UI instead of rendering as an empty string.
{
  const { t } = loadRuntime('en');
  const out = t('does.notExist', { n: 1 });
  if (out !== 'does.notExist') fail(`unknown key: got "${out}"`);
}

console.log(failures ? `\n${failures} failure(s)` : '\nall i18n tests passed');
process.exit(failures ? 1 : 0);
