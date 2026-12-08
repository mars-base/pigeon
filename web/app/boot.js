'use strict';

// ---------- boot ----------

async function boot() {
  initTheme();
  applyLang();
  bindStatic();
  await migrateStoredToken();
  startAutoRefresh();
  try {
    await loadSettings();
    await enterApp();
  } catch (err) {
    if (err.status === 401) showAuth('');
    else toast(err.message || t('list.failed'), 'error');
  }
}

async function enterApp() {
  const [accounts, meta] = await Promise.all([api('/api/accounts'), api('/api/meta')]);
  state.accounts = accounts;
  state.loopback = meta.loopback === true;
  if (!state.accounts.length) {
    $('app').hidden = true;
    showSetup({ first: true });
    return;
  }
  await loadMailboxes();
  $('app').hidden = false;
  renderSidebar();
  if (state.unifiedInbox && inboxEntries().length) {
    await selectUnified();
    return;
  }
  const target = findInbox();
  if (target) await selectMailbox(target.accountId, target.mailbox);
}

async function loadMailboxes() {
  await Promise.all(state.accounts.map(async (acc) => {
    try {
      state.mailboxes.set(acc.id, await api(`/api/accounts/${acc.id}/mailboxes`));
    } catch (err) {
      state.mailboxes.set(acc.id, []);
      if (err.status === 401) throw err;
    }
  }));
}

function isNoselect(mb) {
  return (mb.attrs || []).some((a) => a.toLowerCase() === '\\noselect');
}

function isInbox(mb) {
  const attrs = (mb.attrs || []).map((a) => a.toLowerCase());
  return attrs.includes('\\inbox') || (mb.path || '').toLowerCase() === 'inbox' || (mb.name || '').toLowerCase() === 'inbox';
}

function findInbox() {
  for (const acc of state.accounts) {
    const list = state.mailboxes.get(acc.id) || [];
    const mb = list.find(isInbox);
    if (mb) return { accountId: acc.id, mailbox: mb };
  }
  for (const acc of state.accounts) {
    const mb = (state.mailboxes.get(acc.id) || []).find((m) => !isNoselect(m));
    if (mb) return { accountId: acc.id, mailbox: mb };
  }
  return null;
}

function isUnifiedSel() {
  return !!(state.sel && state.sel.unified);
}

function isStarredSel() {
  return !!(state.sel && state.sel.starred);
}

function isCrossAccountView() {
  return isUnifiedSel() || isStarredSel() || isSearching();
}

// Title for the message list header; safe for sentinels whose mailbox is null.
function listTitle() {
  if (isUnifiedSel()) return t('folder.allInboxes');
  if (isStarredSel()) return t('folder.starred');
  return state.sel ? mailboxLabel(state.sel.mailbox) : t('list.defaultTitle');
}

function isSearching() {
  return state.search.active;
}

// Thread view only reshapes plain single-mailbox lists; the cross-account
// views (unified, starred) and search results stay flat.
function isThreadView() {
  return state.threadView && !isSearching() && !isUnifiedSel() && !isStarredSel()
    && !!state.sel && !!state.sel.mailbox;
}

function inboxEntries() {
  const out = [];
  for (const acc of state.accounts) {
    const mb = (state.mailboxes.get(acc.id) || []).find(isInbox);
    if (mb) out.push({ accountId: acc.id, mailbox: mb });
  }
  return out;
}

function inboxTotals() {
  let total = 0;
  let unread = 0;
  for (const { mailbox } of inboxEntries()) {
    total += mailbox.total || 0;
    unread += mailbox.unread || 0;
  }
  return { total, unread };
}

function updateDocumentTitle() {
  const { unread } = inboxTotals();
  document.title = unread > 0 ? `(${unread}) Pigeon` : 'Pigeon';
}

function accountFor(accountId) {
  return state.accounts.find((a) => a.id === accountId) || null;
}

