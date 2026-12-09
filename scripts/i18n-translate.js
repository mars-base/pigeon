#!/usr/bin/env node
// i18n-translate.js — machine-translate web/app/i18n/en.json into every other
// registered language, using the local `fy` binary.
//
//   node scripts/i18n-translate.js            # all pending languages
//   node scripts/i18n-translate.js ja ru      # only these
//   node scripts/i18n-translate.js --force ja # retranslate keys already present
//
// Three things make the output usable rather than merely plausible:
//
//   1. Placeholders and brand names are swapped for __Qn__ sentinels before
//      translation. Unprotected, the engine translates them ({account} becomes
//      {アカウント}, "Pigeon" becomes a bird) and the template breaks at
//      runtime. The sentinel must not be an English word: __KEEP0__ was
//      translated to __GARDER0__ in French and __रखें0__ in Hindi.
//   2. Short labels are sent to the engine as a disambiguated English phrase
//      from scripts/i18n-context.json, because a bare "Compose" comes back as
//      "compose music". Substituting the source avoids the in-band hint
//      markers that the engine reorders and translates, leaving residue.
//   3. Count keys are translated once per CLDR plural category with a real
//      numeral in place of the count, so the engine inflects the noun to match
//      (ru 1 сообщение / 2 сообщения / 5 сообщений).
//
// Traditional Chinese is not machine-translated: it is converted from zh.json
// with OpenCC, which handles the vocabulary differences (设置 -> 設定) that a
// translation engine flattens.

'use strict';

const fs = require('fs');
const path = require('path');
const { execFileSync } = require('child_process');

const ROOT = path.resolve(__dirname, '..');
const SRC_DIR = path.join(ROOT, 'web/app/i18n');
const REGISTRY = path.join(ROOT, 'internal/i18n/i18n.go');
const CONTEXT = path.join(ROOT, 'scripts/i18n-context.json');
const OPENCC_PY = process.env.OPENCC_PYTHON || '/tmp/opencc-venv/bin/python';

const PLURAL_SUFFIX_RE = /\.(one|few|many)$/;
const PLACEHOLDER_RE = /\{[a-zA-Z0-9_]+\}/g;
const SENTINEL_RE = /__[A-Za-z]\d+__|__#0__/;
const BAD_OUTPUT_RE = /(^Error:|^Usage:|\[Warn\])/;

// One fy call per 60 lines. fy preserves line count at any size, but a smaller
// batch keeps a single mangled line from discarding a whole language.
const BATCH_SIZE = 60;

// A count key's generic form is translated with this numeral, which reads as
// plural in every language and is unlikely to be mistaken for a date.
const GENERIC_COUNT = 1000;

function readRegistry() {
  const src = fs.readFileSync(REGISTRY, 'utf8');
  const block = src.slice(src.indexOf('var Supported = []Lang{'));
  const re = /\{Code:\s*"([^"]*)",\s*Label:\s*"([^"]*)",\s*Locale:\s*"([^"]*)",\s*Fy:\s*"([^"]*)"/g;
  return [...block.matchAll(re)].map((m) => ({
    code: m[1], label: m[2], locale: m[3], fy: m[4],
  }));
}

function readJSON(file) {
  return JSON.parse(fs.readFileSync(file, 'utf8'));
}

// Smallest positive integer in each CLDR category, so the engine sees a
// numeral that agrees with the noun it is about to inflect.
function categoryRepresentatives(locale) {
  const rules = new Intl.PluralRules(locale);
  const rep = {};
  // Start at 1, not 0: a zero representative would have to be stripped back out
  // of the translation, and a stray "0" is far easier to hit by accident than
  // a stray "5". Locales that treat 0 as "one" (hi, pt-BR, fr) still get the
  // right category at runtime, because t() asks Intl rather than this table.
  for (let n = 1; n <= 2000; n++) {
    const cat = rules.select(n);
    if (!(cat in rep)) rep[cat] = n;
  }
  return rep;
}

// Which placeholder the runtime counts on: {n} unless the caller names another
// one, which only list.counts does (it counts on {total}).
function countVarOf(text) {
  return text.includes('{n}') ? '{n}' : '{total}';
}

// Replace placeholders and brand terms with __Qn__ sentinels. The count
// placeholder travels as a separate __#0__ marker rather than a numbered
// slot, so it can never be renumbered by the placeholders around it.
function protect(text, keepTerms) {
  const slots = [];
  let out = text.replace(PLACEHOLDER_RE, (m) => `__Q${slots.push(m) - 1}__`);
  for (const term of keepTerms) {
    if (!out.includes(term)) continue;
    out = out.split(term).join(`__Q${slots.push(term) - 1}__`);
  }
  return { out, slots };
}

// The engine occasionally rewrites the sentinel's letter while translating the
// words around it: Spanish turns "See __Q2__." into "Ver __P2__.", because
// "ver" is also a Spanish word. Accept any single letter in that position so
// the slot is recovered regardless of the mutation; the placeholder-set check
// downstream still rejects anything that does not restore cleanly.
const SENTINEL_SLOT_RE = /__[A-Za-z](\d+)__/g;

function restore(text, slots) {
  return text.replace(SENTINEL_SLOT_RE, (m, n) => {
    const orig = slots[Number(n)];
    return orig === undefined ? m : orig;
  });
}

function placeholders(s) {
  return (s.match(PLACEHOLDER_RE) || []).sort();
}

function sameSet(a, b) {
  return a.length === b.length && a.every((v, i) => v === b[i]);
}

function translateBatch(fy, lines) {
  if (!lines.length) return [];
  const raw = execFileSync('fy', [fy, lines.join('\n')], {
    encoding: 'utf8',
    maxBuffer: 32 * 1024 * 1024,
  });
  const out = raw.replace(/\n$/, '').split('\n');
  if (out.length !== lines.length) {
    throw new Error(`fy ${fy} returned ${out.length} lines for ${lines.length} inputs`);
  }
  return out.map((line, i) => {
    if (BAD_OUTPUT_RE.test(line)) {
      throw new Error(`fy ${fy} reported an error on line ${i + 1}: ${line}`);
    }
    return line.trim();
  });
}

// Build the list of translation jobs for one language: bare keys become one
// job, count keys become one job per plural category plus a generic one.
// A `source` override steers the engine but may not mention every placeholder
// the real value has (a bare "To:" for "To: {to}"). Re-append the missing ones
// so the output still interpolates at runtime.
function withPlaceholders(src, real) {
  const missing = (real.match(PLACEHOLDER_RE) || [])
    .filter((p) => !src.includes(p) && !/\{(n|total)\}/.test(p));
  return missing.length ? `${src} ${missing.join(' ')}` : src;
}

function buildJobs(en, ctx, existing, force, reps) {
  const jobs = [];
  for (const [key, val] of Object.entries(en)) {
    if (PLURAL_SUFFIX_RE.test(key)) continue;   // derived from the bare key
    if (ctx.skip.includes(key)) continue;
    if (!force && existing && key in existing) continue;

    const counts = /\{(n|total)\}/.test(val);
    const withPh = withPlaceholders(ctx.source[key] || val, val);
    if (!counts) {
      jobs.push({ key, cat: null, text: withPh, numeral: null });
      continue;
    }
    const cv = countVarOf(val);
    // The bare key carries the generic ("other") form.
    const generic = { key, cat: null, numeral: GENERIC_COUNT, countVar: cv, srcText: withPh };
    const cats = Object.entries(reps)
      .filter(([cat]) => cat !== 'other')
      .map(([cat, n]) => {
        // Translate the singular from English's own .one text when it exists:
        // the bare key reads "{n} messages", so sending it with a 1 would still
        // produce a plural noun in most languages.
        const real = cat === 'one' && en[`${key}.one`] ? en[`${key}.one`] : val;
        return {
          key, cat, numeral: n, countVar: cv,
          srcText: withPlaceholders(ctx.source[key] || real, real),
        };
      });
    for (const j of [generic, ...cats]) {
      // Keep the placeholder as a marker next to the numeral: the numeral
      // drives inflection, the marker guarantees the placeholder survives.
      // Restoring from the numeral alone fails where the engine spells small
      // numbers out (ru "The 2 selected" -> "Два выбранных").
      const base = j.srcText.split(cv).join(`__#0__ ${j.numeral}`);
      jobs.push({ ...j, text: base, countSentinel: true });
    }
  }
  return jobs;
}

// Translate one language; returns { dict, problems }.
function translateLang(lang, en, ctx, existing, force) {
  const { code, locale, fy } = lang;
  const reps = categoryRepresentatives(locale);
  const problems = [];
  const dict = {};

  for (const k of ctx.skip) if (k in en) dict[k] = en[k];

  const jobs = buildJobs(en, ctx, existing, force, reps);

  for (let i = 0; i < jobs.length; i += BATCH_SIZE) {
    const chunk = jobs.slice(i, i + BATCH_SIZE);
    const prepared = chunk.map((j) => {
      const { out, slots } = protect(j.text, ctx.keep);
      return { ...j, protectedText: out, slots };
    });

    let translated;
    try {
      translated = translateBatch(fy, prepared.map((p) => p.protectedText));
    } catch (e) {
      problems.push(e.message);
      break;
    }

    prepared.forEach((p, idx) => {
      const outKey = p.cat ? `${p.key}.${p.cat}` : p.key;
      let text = translated[idx];

      // Restore the numbered slots before touching numerals: a locale whose
      // representative is 0 (French "one") would otherwise have the 0 inside
      // __Q0__ stripped as if it were the count.
      text = restore(text, p.slots);

      if (p.countSentinel) {
        // __#0__ was reserved for the count placeholder; the numeral next to
        // it was only there to steer inflection and must not reach the UI.
        // Word order moves the pair around (ko puts the count last) and some
        // locales group thousands (fr "1 000"), so drop the numeral wherever
        // it is rather than requiring it next to the marker.
        const num = String(p.numeral);
        if (!text.includes('__#0__')) {
          problems.push(`${code}.${outKey}: count marker lost in "${text}"`);
          return;
        }
        text = text.replace(/__#0__/g, p.countVar);
        const grouped = num.length > 3 ? `${num.slice(0, -3)}[\\s .,']?${num.slice(-3)}` : num;
        text = text.replace(new RegExp(`(?<![\\d])${grouped}(?![\\d])`, 'g'), '');
        text = text.replace(/\s{2,}/g, ' ').replace(/\s+([?!.,:;])/g, '$1').trim();
      }

      if (SENTINEL_RE.test(text)) {
        problems.push(`${code}.${outKey}: sentinel survived: ${text}`);
        return;
      }
      if (!sameSet(placeholders(en[p.key]), placeholders(text))) {
        problems.push(`${code}.${outKey}: placeholders want [${placeholders(en[p.key])}], got [${placeholders(text)}]`);
        return;
      }
      dict[outKey] = text;
    });

    process.stdout.write(`\r  ${code}: ${Math.min(i + BATCH_SIZE, jobs.length)}/${jobs.length}`);
  }
  if (jobs.length) process.stdout.write('\r' + ' '.repeat(48) + '\r');

  // Preserve any keys the caller already had that this run did not produce.
  if (existing) {
    for (const [k, v] of Object.entries(existing)) {
      if (!(k in dict)) dict[k] = v;
    }
  }

  return { dict, problems };
}

function translateTraditional(en, zh, locale) {
  // OpenCC converts vocabulary, not just glyphs, which is what makes the result
  // read as Taiwanese rather than as a character-level transliteration.
  const keys = Object.keys(en);
  const values = keys.map((k) => zh[k] ?? en[k]);
  const script = `
import json, sys
from opencc import OpenCC
d = json.load(sys.stdin)
cc = OpenCC('s2twp')
print(json.dumps([cc.convert(v) for v in d['values']], ensure_ascii=False))
`;
  const out = execFileSync(OPENCC_PY, ['-c', script], {
    input: JSON.stringify({ values }),
    encoding: 'utf8',
    maxBuffer: 32 * 1024 * 1024,
  });
  const converted = JSON.parse(out);
  // Chinese has no plural categories, so English's .one variants are dropped:
  // keeping them would leave untranslated English in the fallback slots.
  const cats = new Set(new Intl.PluralRules(locale).resolvedOptions().pluralCategories);
  const dict = {};
  keys.forEach((k, i) => {
    const m = k.match(PLURAL_SUFFIX_RE);
    if (m && !cats.has(m[1])) return;
    dict[k] = converted[i];
  });
  return dict;
}

function main() {
  const args = process.argv.slice(2);
  const force = args.includes('--force');
  const wanted = args.filter((a) => !a.startsWith('--'));

  const langs = readRegistry();
  const en = readJSON(path.join(SRC_DIR, 'en.json'));
  const zh = readJSON(path.join(SRC_DIR, 'zh.json'));
  const ctx = readJSON(CONTEXT);

  // English and Chinese are hand-maintained sources, never regenerated.
  const targets = langs.filter((l) =>
    l.code !== 'en' && l.code !== 'zh' && (!wanted.length || wanted.includes(l.code)));

  let failed = 0;
  for (const lang of targets) {
    const file = path.join(SRC_DIR, `${lang.code}.json`);
    const existing = fs.existsSync(file) ? readJSON(file) : null;

    let dict;
    let problems = [];
    if (lang.code === 'zh-TW') {
      dict = translateTraditional(en, zh, lang.locale);
      console.log(`  zh-TW: converted ${Object.keys(dict).length} keys from zh.json via OpenCC`);
    } else {
      const res = translateLang(lang, en, ctx, existing, force);
      dict = res.dict;
      problems = res.problems;
    }

    // Keep en.json's key order so diffs stay reviewable.
    const ordered = {};
    for (const k of Object.keys(en)) if (k in dict) ordered[k] = dict[k];
    for (const k of Object.keys(dict)) if (!(k in ordered)) ordered[k] = dict[k];

    fs.writeFileSync(file, JSON.stringify(ordered, null, 2) + '\n');
    console.log(`${lang.code}: wrote ${Object.keys(ordered).length} keys` +
      (problems.length ? `, ${problems.length} problem(s)` : ''));
    for (const p of problems) console.log(`  ! ${p}`);
    if (problems.length) failed++;
  }

  if (failed) {
    console.log(`\n${failed} language(s) had problems — run scripts/i18n-check.js to see what is missing`);
  }
}

main();
