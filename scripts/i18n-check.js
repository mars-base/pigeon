#!/usr/bin/env node
// i18n-check.js — validate the translation sources in web/app/i18n/*.json.
//
//   node scripts/i18n-check.js            # report issues, exit 1 if any
//   node scripts/i18n-check.js --strict   # also fail on warnings
//
// Checks, per language:
//   error   missing keys, unknown keys, placeholder-set mismatch, values that
//           still look like an unreplaced sentinel or a fy error message
//   warning values byte-identical to English (possible untranslated string)
//           and translations that balloon or shrink far past the source
//
// English is the source of truth; no other language may add or drop keys.

'use strict';

const fs = require('fs');
const path = require('path');

const ROOT = path.resolve(__dirname, '..');
const SRC_DIR = path.join(ROOT, 'web/app/i18n');
const REGISTRY = path.join(ROOT, 'internal/i18n/i18n.go');

const strict = process.argv.includes('--strict');

// Punctuation-only separators translate to different punctuation rather than
// words, and "Off"/"Bcc" legitimately survive unchanged in many languages.
const SAME_AS_EN_OK = new Set(['common.colon', 'common.listSep', 'compose.cc', 'newMail.bcc']);

// Translations beyond this ratio usually mean the engine expanded an idiom,
// or dropped a clause it did not understand.
const LEN_RATIO_WARN = 2.5;
const LEN_MIN_FOR_RATIO = 24;

// CJK and Korean pack far more meaning per character than English, so a short
// translation is expected there. Only flag a shrink for scripts that are
// roughly as verbose as English.
const DENSE_SCRIPT_RE = /[぀-ヿ㐀-鿿가-힯]/;

const PLACEHOLDER_RE = /\{[a-zA-Z0-9_]+\}/g;
// fy reports failures on stdout with exit code 0, so a leaked error message
// would otherwise be committed as a translation.
const BAD_VALUE_RE = /(^Error:|^Usage:)/;

function readRegistryCodes() {
  const src = fs.readFileSync(REGISTRY, 'utf8');
  const block = src.slice(src.indexOf('var Supported = []Lang{'));
  const re = /\{Code:\s*"([^"]*)"/g;
  return [...block.matchAll(re)].map((m) => m[1]);
}

function placeholders(s) {
  return (s.match(PLACEHOLDER_RE) || []).sort();
}

function sameSet(a, b) {
  return a.length === b.length && a.every((v, i) => v === b[i]);
}

const en = JSON.parse(fs.readFileSync(path.join(SRC_DIR, 'en.json'), 'utf8'));
const enKeys = Object.keys(en);

let errors = 0;
let warnings = 0;
const report = [];

function err(lang, key, msg) {
  errors++;
  report.push(`  error  ${lang}.${key}: ${msg}`);
}
function warn(lang, key, msg) {
  warnings++;
  report.push(`  warn   ${lang}.${key}: ${msg}`);
}

const codes = readRegistryCodes();
if (!codes.includes('en')) {
  console.error('internal/i18n/i18n.go does not register "en"');
  process.exit(1);
}

const present = fs.readdirSync(SRC_DIR)
  .filter((f) => f.endsWith('.json'))
  .map((f) => f.slice(0, -5));

// Plural variants live at key.one/.few/.many and are optional: a language that
// has no such category, or whose wording does not change, simply omits them.
const PLURAL_SUFFIX_RE = /\.(one|few|many)$/;
const baseKey = (k) => k.replace(PLURAL_SUFFIX_RE, '');

// Every language must define the bare keys. English's plural variants are the
// reference; a translation may add its own but never for a key English lacks.
const enBaseKeys = enKeys.filter((k) => !PLURAL_SUFFIX_RE.test(k));
const enPluralKeys = enKeys.filter((k) => PLURAL_SUFFIX_RE.test(k));
for (const k of enPluralKeys) {
  if (!enBaseKeys.includes(baseKey(k))) {
    err('en', k, 'plural variant has no bare key');
  }
}

for (const lang of present) {
  if (!codes.includes(lang)) {
    err(lang, '*', 'source file exists but the code is not in internal/i18n.Supported');
  }
  if (lang === 'en') continue;

  const dict = JSON.parse(fs.readFileSync(path.join(SRC_DIR, `${lang}.json`), 'utf8'));

  for (const key of Object.keys(dict)) {
    // A plural variant is allowed when English has one for that base key, or
    // when the language needs a category English does not: Russian and Polish
    // distinguish "few" and "many", which English never writes.
    if (PLURAL_SUFFIX_RE.test(key)) {
      if (!(baseKey(key) in en)) err(lang, key, `plural variant for "${baseKey(key)}", which does not exist in en.json`);
      continue;
    }
    if (!(key in en)) err(lang, key, 'key does not exist in en.json');
  }
  // A plural variant without a bare key would leave t() with nothing for
  // every other category.
  for (const key of Object.keys(dict)) {
    if (PLURAL_SUFFIX_RE.test(key) && !(baseKey(key) in dict)) {
      err(lang, key, `plural variant without the bare key "${baseKey(key)}"`);
    }
  }
  for (const key of enBaseKeys) {
    if (!(key in dict)) {
      err(lang, key, 'key is missing');
      continue;
    }
    const src = en[key];
    const val = dict[key];

    if (typeof val !== 'string' || !val.trim()) {
      err(lang, key, `empty or non-string value: ${JSON.stringify(val)}`);
      continue;
    }
    if (BAD_VALUE_RE.test(val)) {
      err(lang, key, `looks like a failed translation: ${JSON.stringify(val)}`);
    }
    if (val.includes('__PH')) {
      err(lang, key, `placeholder sentinel was never restored: ${JSON.stringify(val)}`);
    }
    if (!sameSet(placeholders(src), placeholders(val))) {
      err(lang, key,
        `placeholder set differs: en has [${placeholders(src)}], value has [${placeholders(val)}]`);
    }
    if (val === src && !SAME_AS_EN_OK.has(key)) {
      warn(lang, key, `identical to English: ${JSON.stringify(val)}`);
    }
    if (src.length >= LEN_MIN_FOR_RATIO) {
      const ratio = val.length / src.length;
      if (ratio > LEN_RATIO_WARN) {
        warn(lang, key, `translation is ${ratio.toFixed(1)}x the English length`);
      } else if (ratio < 1 / LEN_RATIO_WARN && !DENSE_SCRIPT_RE.test(val)) {
        warn(lang, key, `translation is only ${(ratio * 100).toFixed(0)}% of the English length`);
      }
    }
  }
  // Plural variants must carry the same placeholders as their bare key.
  for (const key of Object.keys(dict)) {
    if (!PLURAL_SUFFIX_RE.test(key)) continue;
    const base = baseKey(key);
    if (!(base in dict)) continue;
    if (!sameSet(placeholders(dict[base]), placeholders(dict[key]))) {
      err(lang, key,
        `placeholder set differs from "${base}": [${placeholders(dict[base])}] vs [${placeholders(dict[key])}]`);
    }
  }
}

const missing = codes.filter((c) => !present.includes(c));
console.log(`languages: ${codes.length} registered, ${present.length} translated` +
  (missing.length ? ` (pending: ${missing.join(', ')})` : ''));
console.log(`en keys: ${enBaseKeys.length}` +
  (enPluralKeys.length ? ` (+${enPluralKeys.length} plural variants)` : ''));
for (const line of report) console.log(line);
console.log(`${errors} error(s), ${warnings} warning(s)`);

if (errors || (strict && warnings)) process.exit(1);
