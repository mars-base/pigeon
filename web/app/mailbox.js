'use strict';

// ---------- sidebar ----------

function mailboxIcon(mb) {
  const attrs = (mb.attrs || []).map((a) => a.toLowerCase());
  if (attrs.includes('\\sent')) return 'send';
  if (attrs.includes('\\drafts')) return 'file';
  if (attrs.includes('\\trash')) return 'trash';
  if (attrs.includes('\\junk')) return 'alert';
  if (attrs.includes('\\flagged')) return 'star';
  if (attrs.includes('\\all')) return 'mail';
  if (isInbox(mb)) return 'inbox';
  return 'folder';
}

// Prefer the configured display name, falling back to the email address.
function accountLabel(acc) {
  return acc.name && acc.name !== acc.email ? acc.name : acc.email;
}

function renderSidebar() {
  const nav = $('accounts');
  if (!state.accounts.length) {
    nav.innerHTML = '';
    return;
  }
  let unified = '';
  const entries = inboxEntries();
  if (state.unifiedInbox && entries.length) {
    const { unread } = inboxTotals();
    const active = isUnifiedSel();
    unified = `<div class="unified-entry mailbox${active ? ' active' : ''}" data-unified="1" role="button" tabindex="0" aria-label="${esc(t('folder.allInboxes'))}">
      <span class="mb-icon">${icon('inbox', 16)}</span>
      <span class="mb-name">${esc(t('folder.allInboxes'))}</span>
      ${unread > 0 ? `<span class="badge">${unread}</span>` : ''}
    </div>`;
  }
  const starredActive = isStarredSel();
  const starred = `<div class="unified-entry mailbox${starredActive ? ' active' : ''}" data-starred="1" role="button" tabindex="0" aria-label="${esc(t('folder.starred'))}">
    <span class="mb-icon">${icon('star', 16)}</span>
    <span class="mb-name">${esc(t('folder.starred'))}</span>
  </div>`;
  nav.innerHTML = unified + starred + state.accounts.map((acc) => {
    const list = (state.mailboxes.get(acc.id) || []).filter((m) => !isNoselect(m));
    const sorted = [...list].sort((a, b) => (isInbox(b) - isInbox(a)));
    const hue = (acc.id * 47) % 360;
    const initial = String(acc.name || acc.email || '?').trim().charAt(0).toUpperCase();
    const syncing = state.syncingAccounts.has(acc.id);
    const at = accountLastSync(acc.id);
    const expanded = state.expandedAccounts.has(acc.id);
    const meta = acc.name && acc.name !== acc.email
      ? `<strong>${esc(acc.name)}</strong><small>${esc(acc.email)}</small>`
      : `<strong>${esc(acc.email)}</strong>`;
    const items = sorted.map((mb) => {
      const active = state.sel && state.sel.accountId === acc.id && state.sel.mailbox.id === mb.id;
      return `<li class="mailbox${active ? ' active' : ''}" data-account="${acc.id}" data-mailbox="${mb.id}">
        <span class="mb-icon">${icon(mailboxIcon(mb), 16)}</span>
        <span class="mb-name" title="${esc(mb.path)}">${esc(mailboxLabel(mb))}</span>
        ${mb.unread > 0 ? `<span class="badge">${mb.unread}</span>` : ''}
      </li>`;
    }).join('');
    return `<div class="account">
      <div class="account-head" data-account-toggle="${acc.id}" role="button" tabindex="0" aria-expanded="${expanded}">
        <span class="avatar" style="--hue:${hue}">${esc(initial)}</span>
        <span class="account-meta">${meta}</span>
        ${acc.locked ? `<span class="account-lock" title="${esc(t('sidebar.accountLocked'))}" aria-label="${esc(t('sidebar.accountLocked'))}">${icon('lock', 13)}</span>` : ''}
        <span class="account-chevron" aria-hidden="true">${icon('chevron', 15)}</span>
        <button class="account-sync icon-btn${syncing ? ' spinning' : ''}" data-account-sync="${acc.id}" title="${esc(t('sidebar.syncAccount'))}" aria-label="${esc(t('sidebar.syncAccount'))}">${icon('refresh', 15)}</button>
      </div>
      <p class="account-sync-status${syncing ? ' syncing' : ''}" data-sync-status="${acc.id}" title="${at ? esc(t('sync.lastAtTitle', { time: fmtFull(at) })) : ''}">${esc(accountSyncText(acc.id))}</p>
      <ul class="mailbox-list"${expanded ? '' : ' hidden'}>${items || `<li class="mailbox-empty">${esc(t('sidebar.emptyMailboxes'))}</li>`}</ul>
    </div>`;
  }).join('');
}

function toggleAccount(accountId) {
  if (state.expandedAccounts.has(accountId)) {
    state.expandedAccounts.delete(accountId);
    renderSidebar();
    return;
  }
  // Accordion: only one account stays expanded at a time.
  state.expandedAccounts.clear();
  state.expandedAccounts.add(accountId);
  renderSidebar();
  openAccountInbox(accountId);
}

// Opening an account switches the message list to that account's INBOX.
async function openAccountInbox(accountId) {
  let list = state.mailboxes.get(accountId);
  if (!list || !list.length) {
    try {
      list = await api(`/api/accounts/${accountId}/mailboxes`);
      state.mailboxes.set(accountId, list);
      renderSidebar();
    } catch {
      return;
    }
  }
  const inbox = list.find((m) => !isNoselect(m) && isInbox(m)) || list.find((m) => !isNoselect(m));
  if (inbox) await selectMailbox(accountId, inbox);
}

async function refreshMailboxes(accountId, { silent = false } = {}) {
  try {
    state.mailboxes.set(accountId, await api(`/api/accounts/${accountId}/mailboxes`));
  } catch (err) {
    if (err.status === 401) return;
    if (!silent) toast(t('toast.refreshFailed', { error: err.message }), 'error');
  }
  renderSidebar();
}

// ---------- message list ----------

function skeletonRows(n) {
  return Array.from({ length: n }, () => '<div class="skeleton-row"><div class="s-avatar"></div><div class="s-lines"><div></div><div></div></div></div>').join('');
}

function emptyList(title, hint) {
  return `<div class="list-empty">${icon('inbox', 40)}<p>${esc(title)}</p><p class="hint">${esc(hint || '')}</p></div>`;
}

function updateMailboxSub() {
  if (isSearching()) {
    $('mailbox-title').textContent = t('search.title');
    $('mailbox-sub').textContent = t('search.count', { n: state.messages.length });
    return;
  }
  if (!state.sel) return;
  if (isStarredSel()) {
    $('mailbox-sub').textContent = t('list.starredCount', { n: state.messages.length });
    return;
  }
  const counts = isUnifiedSel() ? inboxTotals() : state.sel.mailbox;
  $('mailbox-sub').textContent = t('list.counts', { total: counts.total || 0, unread: counts.unread || 0 });
}

function accountLastSync(accountId) {
  let at = 0;
  for (const m of state.mailboxes.get(accountId) || []) at = Math.max(at, m.lastSyncAt || 0);
  return at;
}

function accountSyncText(accountId) {
  if (state.syncingAccounts.has(accountId)) return t('sync.syncing');
  const at = accountLastSync(accountId);
  return at ? t('sync.lastAt', { ago: fmtAgo(at) }) : t('sync.never');
}

function updateAccountSyncInfo() {
  for (const acc of state.accounts) {
    const syncing = state.syncingAccounts.has(acc.id);
    document.querySelector(`[data-account-sync="${acc.id}"]`)?.classList.toggle('spinning', syncing);
    const el = document.querySelector(`[data-sync-status="${acc.id}"]`);
    if (!el) continue;
    const at = accountLastSync(acc.id);
    el.classList.toggle('syncing', syncing);
    el.textContent = accountSyncText(acc.id);
    el.title = at ? t('sync.lastAtTitle', { time: fmtFull(at) }) : '';
  }
}

function syncBegin(accountId) {
  state.syncingAccounts.add(accountId);
  updateAccountSyncInfo();
}

function syncEnd(accountId) {
  state.syncingAccounts.delete(accountId);
  updateAccountSyncInfo();
  updateMailboxSub();
}

function updateSyncTooltip() {
  const key = isUnifiedSel() || isStarredSel() ? 'list.syncInboxes' : 'list.syncMailbox';
  const btn = $('btn-sync');
  btn.title = t(key);
  btn.setAttribute('aria-label', t(key));
}

function primeList() {
  document.body.classList.remove('reading');
  closeReader();
  resetSelect();
  renderSidebar();
  state.messages = [];
  state.threads = [];
  state.threadsFetched = 0;
  state.listFetched = 0;
  state.listSeq++;
  $('message-list').innerHTML = skeletonRows(6);
  $('btn-more').hidden = true;
}

async function selectMailbox(accountId, mailbox) {
  if (isSearching()) await exitSearch(true);
  state.sel = { accountId, mailbox };
  primeList();
  $('mailbox-title').textContent = mailboxLabel(mailbox);
  updateSyncTooltip();
  updateMailboxSub();
  await loadMessages();
}

async function selectUnified() {
  if (isSearching()) await exitSearch(true);
  state.sel = { unified: true, accountId: 0, mailbox: null };
  primeList();
  $('mailbox-title').textContent = t('folder.allInboxes');
  updateSyncTooltip();
  updateMailboxSub();
  await loadMessages();
}

async function selectStarred() {
  if (isSearching()) await exitSearch(true);
  state.sel = { starred: true, accountId: 0, mailbox: null };
  primeList();
  $('mailbox-title').textContent = t('folder.starred');
  updateSyncTooltip();
  updateMailboxSub();
  await loadMessages();
}

// ---------- search ----------

function updateSearchClear() {
  const filled = isSearching()
    || ['search-input', 'search-from', 'search-subject', 'search-since', 'search-until'].some((id) => trimInput($(id).value) !== '')
    || $('search-body').checked;
  const focused = document.activeElement === $('search-input');
  $('search-clear').hidden = !filled;
  // Idle box advertises the "/" shortcut, a focused one the Enter key.
  $('search-enter-hint').hidden = filled || !focused;
  $('search-key-hint').hidden = filled || focused;
}

function readSearchForm() {
  return {
    q: trimInput($('search-input').value),
    from: trimInput($('search-from').value),
    subject: trimInput($('search-subject').value),
    since: $('search-since').value,
    until: $('search-until').value,
    body: $('search-body').checked,
  };
}

function searchDateSecs(value, endOfDay) {
  const parts = value.split('-').map(Number);
  if (parts.length !== 3 || parts.some((n) => !Number.isFinite(n))) return 0;
  const d = new Date(parts[0], parts[1] - 1, parts[2], endOfDay ? 23 : 0, endOfDay ? 59 : 0, endOfDay ? 59 : 0);
  return Math.floor(d.getTime() / 1000);
}

async function beginSearch() {
  const form = readSearchForm();
  if (!form.q && !form.from && !form.subject && !form.since && !form.until) {
    toast(t('search.needQuery'));
    $('search-input').focus();
    return;
  }
  state.search = { active: true, ...form };
  primeList();
  updateSyncTooltip();
  updateMailboxSub();
  updateSearchClear();
  await runSearch();
}

async function runSearch(append = false) {
  if (!isSearching()) return null;
  const seq = ++state.listSeq;
  state.loading = true;
  const s = state.search;
  const params = new URLSearchParams();
  if (s.q) params.set('q', s.q);
  if (s.from) params.set('from', s.from);
  if (s.subject) params.set('subject', s.subject);
  if (s.since) params.set('since', String(searchDateSecs(s.since, false)));
  if (s.until) params.set('until', String(searchDateSecs(s.until, true)));
  if (s.body) params.set('body', '1');
  params.set('limit', String(LIST_LIMIT));
  params.set('offset', String(append ? state.messages.length : 0));
  try {
    const data = await api(`/api/search?${params.toString()}`);
    if (seq !== state.listSeq) return null;
    if (append) {
      const known = new Set(state.messages.map((m) => m.id));
      for (const m of data) if (!known.has(m.id)) state.messages.push(m);
      state.messages.sort((a, b) => (b.date - a.date) || (b.id - a.id));
    } else {
      state.messages = data;
    }
    state.lastPageFull = data.length >= LIST_LIMIT;
    renderMessages();
    updateMoreButton();
    updateMailboxSub();
    return data;
  } catch (err) {
    if (seq !== state.listSeq) return null;
    if (!append) $('message-list').innerHTML = emptyList(t('search.failed'), err.message);
    else toast(t('list.moreFailed', { error: err.message }), 'error');
    return null;
  } finally {
    if (seq === state.listSeq) state.loading = false;
  }
}

async function exitSearch(silent = false) {
  if (!isSearching()) return;
  state.search = { active: false, q: '', from: '', subject: '', since: '', until: '', body: false };
  if (!silent) {
    for (const id of ['search-input', 'search-from', 'search-subject', 'search-since', 'search-until']) $(id).value = '';
    $('search-body').checked = false;
    $('search-advanced').open = false;
  }
  updateSearchClear();
  if (silent || !state.sel) return;
  primeList();
  $('mailbox-title').textContent = listTitle();
  updateSyncTooltip();
  updateMailboxSub();
  await loadMessages();
}

async function loadMessages(append = false) {
  if (!state.sel) return null;
  if (isThreadView()) return loadThreads(append);
  const seq = ++state.listSeq;
  state.loading = true;
  const unified = isUnifiedSel();
  const starred = isStarredSel();
  const mb = state.sel.mailbox;
  const offset = append ? state.listFetched : 0;
  const url = unified
    ? `/api/inbox/messages?limit=${LIST_LIMIT}&offset=${offset}`
    : starred
      ? `/api/starred/messages?limit=${LIST_LIMIT}&offset=${offset}`
      : `/api/mailboxes/${mb.id}/messages?limit=${LIST_LIMIT}&offset=${offset}`;
  try {
    const data = await api(url);
    if (seq !== state.listSeq) return null;
    state.listFetched = offset + data.length;
    if (append) {
      // Backfilled rows slot in according to their date, so an offset page
      // can repeat earlier rows; drop the duplicates and keep date order.
      const known = new Set(state.messages.map((m) => m.id));
      for (const m of data) if (!known.has(m.id)) state.messages.push(m);
      state.messages.sort((a, b) => (b.date - a.date) || (b.id - a.id));
    } else {
      state.messages = data;
    }
    state.lastPageFull = data.length >= LIST_LIMIT;
    renderMessages();
    updateMoreButton();
    updateMailboxSub();
    if (state.currentGroup) renderGroupView({ preserve: true });
    return data;
  } catch (err) {
    if (seq !== state.listSeq) return null;
    if (!append) $('message-list').innerHTML = emptyList(t('list.failed'), err.message);
    else toast(t('list.moreFailed', { error: err.message }), 'error');
    return null;
  } finally {
    if (seq === state.listSeq) state.loading = false;
  }
}

// Thread paging mirrors loadMessages but pages by conversation. The flattened
// message list keeps every helper that looks up a message by id working.
async function loadThreads(append = false) {
  const seq = ++state.listSeq;
  state.loading = true;
  const mb = state.sel.mailbox;
  const offset = append ? state.threadsFetched : 0;
  try {
    const data = await api(`/api/mailboxes/${mb.id}/threads?limit=${LIST_LIMIT}&offset=${offset}`);
    if (seq !== state.listSeq) return null;
    if (append) {
      const byKey = new Map(state.threads.map((th) => [th.threadKey, th]));
      for (const th of data) byKey.set(th.threadKey, th);
      state.threads = sortThreads([...byKey.values()]);
    } else {
      state.threads = sortThreads(data);
    }
    state.threadsFetched = offset + data.length;
    flattenThreads();
    state.lastPageFull = data.length >= LIST_LIMIT;
    renderMessages();
    updateMoreButton();
    updateMailboxSub();
    syncOpenThread();
    return data;
  } catch (err) {
    if (seq !== state.listSeq) return null;
    if (!append) $('message-list').innerHTML = emptyList(t('list.failed'), err.message);
    else toast(t('list.moreFailed', { error: err.message }), 'error');
    return null;
  } finally {
    if (seq === state.listSeq) state.loading = false;
  }
}

function threadMaxId(th) {
  let n = 0;
  for (const m of th.messages) if (m.id > n) n = m.id;
  return n;
}

function sortThreads(list) {
  list.sort((a, b) => (b.latestDate - a.latestDate) || (threadMaxId(b) - threadMaxId(a)));
  return list;
}

function flattenThreads() {
  const seen = new Set();
  const out = [];
  for (const th of state.threads) {
    for (const m of th.messages) {
      if (seen.has(m.id)) continue;
      seen.add(m.id);
      out.push(m);
    }
  }
  out.sort((a, b) => (b.date - a.date) || (b.id - a.id));
  state.messages = out;
}

// Keep the open conversation in step with a reloaded list; close the reader
// when the conversation no longer has any message in this mailbox.
function syncOpenThread() {
  if (!state.currentThread) return;
  const th = state.threads.find((t) => t.threadKey === state.currentThread.threadKey);
  if (!th) {
    closeReader();
    document.body.classList.remove('reading');
    renderMessages();
    return;
  }
  const prev = state.currentThread;
  state.currentThread = th;
  // Background refreshes usually bring identical data; skipping the repaint
  // keeps the open conversation and its scroll position stable.
  const unchanged = prev.threadKey === th.threadKey
    && prev.count === th.count
    && (prev.unread || 0) === (th.unread || 0)
    && prev.messages.length === th.messages.length
    && th.messages.every((m, i) => prev.messages[i].id === m.id && !!prev.messages[i].seen === !!m.seen);
  if (unchanged) return;
  renderThreadView();
}

function updateMoreButton() {
  const btn = $('btn-more');
  if (isSearching() || isStarredSel()) {
    btn.hidden = !state.lastPageFull;
    btn.disabled = false;
    btn.textContent = t('list.loadMore');
    return;
  }
  const unified = isUnifiedSel();
  const mb = state.sel && state.sel.mailbox;
  const known = mb ? state.olderState.get(mb.id) : undefined;
  const more = unified
    ? state.lastPageFull || inboxEntries().some((e) => state.olderState.get(e.mailbox.id) !== false)
    : state.lastPageFull
      || known === true
      || (known === undefined && mb && (mb.total || 0) > state.messages.length);
  btn.hidden = !more;
  btn.disabled = state.fetchingOlder;
  btn.textContent = state.fetchingOlder ? t('list.fetchingOlder') : t('list.loadMore');
}

// Transient overlay for server-side backfills: only appears if the fetch is
// slower than a blink, morphs into a checkmark when it finishes.
const loadPrompt = {
  el: null,
  showTimer: 0,
  hideTimer: 0,
  start() {
    this.cancel();
    this.showTimer = setTimeout(() => this.show(), 200);
  },
  show() {
    const el = document.createElement('div');
    el.className = 'load-prompt';
    el.innerHTML = `<div class="load-prompt-card" role="status" aria-live="polite">
        <span class="spinner"></span>
        <span class="load-prompt-check">${icon('check', 22)}</span>
        <span class="load-prompt-text"></span>
      </div>`;
    el.querySelector('.load-prompt-text').textContent = t('list.fetchingOlder');
    document.body.appendChild(el);
    this.el = el;
    requestAnimationFrame(() => { if (this.el === el) el.classList.add('visible'); });
  },
  done(n) {
    clearTimeout(this.showTimer);
    if (!this.el) return;
    this.el.classList.add('done');
    this.el.querySelector('.load-prompt-text').textContent = n > 0
      ? t('list.loadedOlder', { n })
      : t('list.noOlderLeft');
    this.hideTimer = setTimeout(() => this.cancel(), 1000);
  },
  cancel() {
    clearTimeout(this.showTimer);
    clearTimeout(this.hideTimer);
    const el = this.el;
    this.el = null;
    if (el) {
      el.classList.remove('visible');
      setTimeout(() => el.remove(), 200);
    }
  },
};

async function loadMore() {
  if (!state.sel || state.loading || state.fetchingOlder) return;
  if (isSearching()) return runSearch(true);
  if (isStarredSel()) return loadMessages(true);
  const sel = state.sel;
  if (isUnifiedSel()) return loadMoreUnified(sel);
  const page = await loadMessages(true);
  if (page == null || state.sel !== sel) return;
  if (page.length >= LIST_LIMIT) return; // more local rows to page through
  const mb = sel.mailbox;
  if (state.olderState.get(mb.id) === false) {
    updateMoreButton();
    return;
  }
  state.fetchingOlder = true;
  updateMoreButton();
  loadPrompt.start();
  try {
    const res = await api(`/api/mailboxes/${mb.id}/fetch-older`, { method: 'POST', body: {} });
    if (state.sel !== sel) return loadPrompt.cancel();
    state.olderState.set(mb.id, !!res.hasOlder);
    if (typeof res.total === 'number') mb.total = res.total;
    if (typeof res.unread === 'number') mb.unread = res.unread;
    updateMailboxSub();
    if (res.newMessages > 0) await loadMessages(true);
    loadPrompt.done(res.newMessages);
  } catch (err) {
    loadPrompt.cancel();
    if (state.sel !== sel) return;
    if (err.status === 409) {
      state.olderState.delete(mb.id);
      toast(t('list.olderStale'), 'error');
    } else {
      toast(t('list.moreFailed', { error: err.message }), 'error');
    }
  } finally {
    state.fetchingOlder = false;
    updateMoreButton();
  }
}

async function loadMoreUnified(sel) {
  const page = await loadMessages(true);
  if (page == null || state.sel !== sel) return;
  if (page.length >= LIST_LIMIT) return; // more local rows to page through
  const targets = inboxEntries().filter((e) => state.olderState.get(e.mailbox.id) !== false);
  if (!targets.length) {
    updateMoreButton();
    return;
  }
  state.fetchingOlder = true;
  updateMoreButton();
  loadPrompt.start();
  try {
    let grew = false;
    let fresh = 0;
    for (const { mailbox } of targets) {
      if (state.sel !== sel) return loadPrompt.cancel();
      try {
        const res = await api(`/api/mailboxes/${mailbox.id}/fetch-older`, { method: 'POST', body: {} });
        if (state.sel !== sel) return loadPrompt.cancel();
        state.olderState.set(mailbox.id, !!res.hasOlder);
        if (typeof res.total === 'number') mailbox.total = res.total;
        if (typeof res.unread === 'number') mailbox.unread = res.unread;
        if (res.newMessages > 0) {
          grew = true;
          fresh += res.newMessages;
        }
      } catch (err) {
        if (state.sel !== sel) return loadPrompt.cancel();
        if (err.status === 409) {
          state.olderState.delete(mailbox.id);
          toast(t('list.olderStale'), 'error');
        } else {
          toast(t('list.moreFailed', { error: err.message }), 'error');
          loadPrompt.cancel();
          break;
        }
      }
    }
    if (state.sel !== sel) return loadPrompt.cancel();
    updateMailboxSub();
    if (grew) await loadMessages(true);
    loadPrompt.done(fresh);
  } finally {
    state.fetchingOlder = false;
    updateMoreButton();
  }
}

function acctChip(accountId) {
  const acc = accountFor(accountId);
  if (!acc) return '';
  const hue = (acc.id * 47) % 360;
  const label = accountLabel(acc);
  return `<span class="acct-chip" title="${esc(label)}"><span class="acct-dot" style="--hue:${hue}"></span><span class="acct-name">${esc(label)}</span></span>`;
}

function msgRow(m) {
  const from = (m.from && m.from[0]) || {};
  const name = from.name || from.address || t('msg.noSender');
  const initial = name.trim().charAt(0).toUpperCase();
  const hue = (m.id * 53) % 360;
  const active = state.current && state.current.id === m.id;
  const checking = state.selectMode;
  const checked = checking && state.selected.has(m.id);
  const lead = checking
    ? `<span class="msg-check${checked ? ' on' : ''}">${icon('check', 12)}</span>`
    : `<span class="avatar sm" style="--hue:${hue}">${esc(initial)}</span>`;
  const side = checking
    ? '<span class="msg-dot"></span>'
    : `<div class="msg-actions">
        <button class="msg-star" data-star="${m.id}" title="${esc(t('msg.star'))}" aria-label="${esc(t('msg.star'))}">${icon('star', 15, !!m.flagged)}</button>
        <button class="msg-delete" data-del="${m.id}" title="${esc(t('msg.delete'))}" aria-label="${esc(t('msg.delete'))}">${icon('trash', 15)}</button>
      </div>
      <span class="msg-dot"></span>`;
  return `<div class="msg${m.seen ? '' : ' unread'}${m.flagged ? ' starred' : ''}${active ? ' selected' : ''}${checked ? ' checked' : ''}" data-id="${m.id}" role="listitem" tabindex="0"${checking ? ` aria-selected="${checked}"` : ''}>
    ${lead}
    <div class="msg-main">
      <div class="msg-top"><span class="msg-sender">${esc(name)}</span>${isCrossAccountView() ? acctChip(m.accountId) : ''}<time>${fmtDate(m.date)}</time></div>
      <div class="msg-subject">${esc(m.subject || t('msg.noSubject'))}</div>
      <div class="msg-snippet">${esc(m.snippet || '')}</div>
      ${m.hasAttachments ? `<span class="msg-chip">${icon('paperclip', 11)} ${esc(t('msg.attachment'))}</span>` : ''}
    </div>
    <div class="msg-side">${side}</div>
  </div>`;
}

function renderMessages() {
  const box = $('message-list');
  $('btn-select').hidden = isThreadView();
  if (isThreadView()) {
    box.innerHTML = state.threads.length
      ? state.threads.map(threadRow).join('')
      : emptyList(t('list.emptyTitle'), t('list.emptyHint'));
    return;
  }
  if (!state.messages.length) {
    box.innerHTML = isSearching()
      ? emptyList(t('search.emptyTitle'), t('search.emptyHint'))
      : isStarredSel()
        ? emptyList(t('list.noStarred'), t('list.noStarredHint'))
        : emptyList(t('list.emptyTitle'), t('list.emptyHint'));
    return;
  }
  if (state.groupBySender && !isSearching()) {
    box.innerHTML = groupMessages().map(groupRow).join('');
    return;
  }
  box.innerHTML = state.messages.map(msgRow).join('');
}

