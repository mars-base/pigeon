'use strict';

// ---------- sync ----------

function syncSummary(res, keys) {
  const parts = [];
  for (const { field, key } of keys) {
    if (res && res[field]) parts.push(t(key, { n: res[field] }));
  }
  return parts.length ? t('common.colon') + parts.join(t('common.listSep')) : '';
}

async function syncAccount(accountId) {
  syncBegin(accountId);
  try {
    const res = await api(`/api/accounts/${accountId}/sync`, { method: 'POST', body: {} });
    toast(t('toast.syncDone', { detail: syncSummary(res, [
      { field: 'mailboxes', key: 'parts.mailboxes' },
      { field: 'newMessages', key: 'parts.newMessages' },
    ]) }), 'success');
    await refreshMailboxes(accountId);
    if (isSearching()) {
      await runSearch();
    } else if (isUnifiedSel() || isStarredSel()) {
      updateMailboxSub();
      await loadMessages();
    } else if (state.sel && state.sel.accountId === accountId) {
      const mb = (state.mailboxes.get(accountId) || []).find((m) => m.id === state.sel.mailbox.id);
      if (mb) {
        state.sel.mailbox = mb;
        updateMailboxSub();
      }
      await loadMessages();
    }
  } catch (err) {
    toast(t('toast.syncFailed', { error: err.message }), 'error');
  } finally {
    syncEnd(accountId);
  }
}

async function syncAllInboxes(btn) {
  const entries = inboxEntries();
  btn?.classList.add('spinning');
  try {
    let added = 0;
    for (const { accountId, mailbox } of entries) {
      syncBegin(accountId);
      try {
        const res = await api(`/api/accounts/${accountId}/sync`, { method: 'POST', body: { mailbox: mailbox.path } });
        if (res && res.newMessages) added += res.newMessages;
        await refreshMailboxes(accountId, { silent: true });
      } catch (err) {
        toast(t('toast.syncFailed', { error: err.message }), 'error');
      } finally {
        syncEnd(accountId);
      }
    }
    toast(t('toast.syncDone', { detail: syncSummary({ newMessages: added }, [
      { field: 'newMessages', key: 'parts.newMessages' },
    ]) }), 'success');
    updateMailboxSub();
    await (isSearching() ? runSearch() : loadMessages());
  } finally {
    btn?.classList.remove('spinning');
  }
}

async function syncCurrent(btn) {
  if (!state.sel) {
    toast(t('toast.selectFirst'));
    return;
  }
  if (isUnifiedSel() || isStarredSel()) {
    await syncAllInboxes(btn);
    return;
  }
  const { accountId, mailbox } = state.sel;
  btn?.classList.add('spinning');
  syncBegin(accountId);
  try {
    const res = await api(`/api/accounts/${accountId}/sync`, { method: 'POST', body: { mailbox: mailbox.path } });
    toast(t('toast.syncDone', { detail: syncSummary(res, [
      { field: 'newMessages', key: 'parts.newMessages' },
      { field: 'total', key: 'parts.total' },
    ]) }), 'success');
    await refreshMailboxes(accountId);
    const mb = (state.mailboxes.get(accountId) || []).find((m) => m.id === state.sel.mailbox.id);
    if (mb) {
      state.sel.mailbox = mb;
      updateMailboxSub();
    }
    await (isSearching() ? runSearch() : loadMessages());
  } catch (err) {
    toast(t('toast.syncFailed', { error: err.message }), 'error');
  } finally {
    syncEnd(accountId);
    btn?.classList.remove('spinning');
  }
}

// ---------- auto refresh ----------

let autoRefreshTimer = null;
let syncInfoTimer = null;
let autoRefreshBound = false;

function notificationsReady() {
  try {
    return 'Notification' in window && Notification.permission === 'granted';
  } catch {
    return false;
  }
}

// Must be called from a user gesture (a change event qualifies).
async function ensureNotificationPermission() {
  try {
    if (!('Notification' in window)) return false;
    if (Notification.permission === 'granted') return true;
    if (Notification.permission === 'denied') return false;
    return (await Notification.requestPermission()) === 'granted';
  } catch {
    return false;
  }
}

// Fire-and-forget: whether the notification is accepted, refused or throws,
// the sync loop must never wait on it or break.
function showNewMailNotification(acc, n) {
  setTimeout(() => {
    try {
      if (!state.notifyNewMail || !notificationsReady()) return;
      const note = new Notification(t('notify.title'), {
        body: t('notify.body', { account: accountLabel(acc), n }),
        tag: 'pigeon-' + acc.id,
      });
      note.onclick = () => {
        try { window.focus(); } catch {}
        try { note.close(); } catch {}
      };
    } catch {
      // best effort only; a refused notification must not affect mail flow
    }
  }, 0);
}

async function autoRefresh() {
  if (!state.refreshMs) return;
  if (state.syncingAccounts.size > 0 || !state.accounts.length) return;
  if (document.hidden) {
    // A hidden tab only keeps syncing when it can surface new mail as a
    // notification; otherwise wait for the next visible tick.
    if (!state.notifyNewMail || !notificationsReady()) return;
  } else if (!$('setup-overlay').hidden || !$('settings-overlay').hidden || !$('auth-overlay').hidden || !$('modal-root').hidden) {
    return;
  }
  for (const acc of state.accounts) {
    if (state.syncingAccounts.size > 0) return;
    await autoSyncAccount(acc);
  }
}

async function autoSyncAccount(acc) {
  const sel = state.sel && state.sel.accountId === acc.id ? state.sel : null;
  const target = sel ? sel.mailbox : (state.mailboxes.get(acc.id) || []).find(isInbox);
  if (!target) return;
  syncBegin(acc.id);
  try {
    const res = await api(`/api/accounts/${acc.id}/sync`, { method: 'POST', body: { mailbox: target.path } });
    await refreshMailboxes(acc.id, { silent: true });
    if ((isUnifiedSel() || isStarredSel() || (sel && state.sel === sel)) && !isSearching() && !state.loading && !state.fetchingOlder && state.messages.length <= LIST_LIMIT) {
      if (!isUnifiedSel() && !isStarredSel()) {
        const mb = (state.mailboxes.get(acc.id) || []).find((m) => m.id === sel.mailbox.id);
        if (mb) sel.mailbox = mb;
      }
      await loadMessages();
    }
    if (res && res.newMessages > 0) {
      const key = state.accounts.length > 1 ? 'toast.newMailAccount' : 'toast.newMail';
      toast(t(key, { n: res.newMessages, account: accountLabel(acc) }), 'success');
      showNewMailNotification(acc, res.newMessages);
    }
  } catch {
    // transient network or IMAP errors: retry on the next tick
  } finally {
    syncEnd(acc.id);
  }
}

function startAutoRefresh() {
  if (!autoRefreshBound) {
    autoRefreshBound = true;
    document.addEventListener('visibilitychange', () => {
      if (!document.hidden) autoRefresh();
    });
  }
  clearInterval(autoRefreshTimer);
  clearInterval(syncInfoTimer);
  autoRefreshTimer = state.refreshMs > 0 ? setInterval(autoRefresh, state.refreshMs) : null;
  syncInfoTimer = setInterval(updateAccountSyncInfo, SYNC_INFO_MS);
}

