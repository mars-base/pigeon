'use strict';

// ---------- delete ----------

const deletingIds = new Set();
const movingIds = new Set();

function messageInTrash(msg) {
  if (!msg || !msg.mailboxId) return false;
  const mb = (state.mailboxes.get(msg.accountId) || []).find((m) => m.id === msg.mailboxId);
  return !!mb && (mb.attrs || []).some((a) => a.toLowerCase() === '\\trash');
}

function messageInDrafts(msg) {
  if (!msg || !msg.mailboxId) return false;
  const mb = (state.mailboxes.get(msg.accountId) || []).find((m) => m.id === msg.mailboxId);
  return !!mb && (mb.attrs || []).some((a) => a.toLowerCase() === '\\drafts');
}

function mailboxHasAttr(mb, attr) {
  return !!mb && (mb.attrs || []).some((a) => a.toLowerCase() === attr);
}

function archiveMailboxFor(accountId) {
  return (state.mailboxes.get(accountId) || []).find((m) => mailboxHasAttr(m, '\\archive')) || null;
}

function inboxMailboxFor(accountId) {
  return (state.mailboxes.get(accountId) || []).find(isInbox) || null;
}

function confirmModal({ title, body, confirmLabel }, onConfirm) {
  const root = $('modal-root');
  root.innerHTML = `
    <div class="modal-overlay">
      <div class="modal confirm" role="alertdialog" aria-modal="true" aria-labelledby="confirm-title">
        <div class="modal-head">
          <h2 id="confirm-title">${esc(title)}</h2>
          <button type="button" class="icon-btn" id="confirm-close" title="${esc(t('common.cancel'))}" aria-label="${esc(t('common.cancel'))}">${icon('x', 16)}</button>
        </div>
        <div class="modal-body"><p class="confirm-text">${esc(body)}</p></div>
        <div class="modal-foot">
          <button type="button" class="text-btn" id="confirm-cancel">${esc(t('common.cancel'))}</button>
          <button type="button" class="primary-btn" id="confirm-ok">${esc(confirmLabel)}</button>
        </div>
      </div>
    </div>`;
  root.hidden = false;
  const overlay = root.querySelector('.modal-overlay');
  overlay.addEventListener('click', (ev) => {
    if (ev.target === overlay) closeModal();
  });
  $('confirm-close').addEventListener('click', closeModal);
  $('confirm-cancel').addEventListener('click', closeModal);
  $('confirm-ok').addEventListener('click', () => {
    closeModal();
    onConfirm();
  });
  $('confirm-ok').focus();
}

function requestDelete(id) {
  const msg = state.messages.find((m) => m.id === id)
    || (state.current && state.current.id === id && state.current.subject !== undefined ? state.current : null)
    || (state.openMsg && state.openMsg.id === id ? state.openMsg : null);
  if (!msg) return;
  const acc = accountFor(msg.accountId);
  if (acc && acc.locked) {
    toast(t('toast.accountLocked'), 'error');
    return;
  }
  if (messageInTrash(msg)) {
    confirmModal({
      title: t('msg.deletePermanent'),
      body: t('msg.deleteForeverConfirm'),
      confirmLabel: t('msg.deletePermanent'),
    }, () => deleteMessage(msg, true));
    return;
  }
  deleteMessage(msg, false);
}

async function deleteMessage(msg, permanent) {
  if (deletingIds.has(msg.id)) return;
  deletingIds.add(msg.id);
  try {
    await api(`/api/messages/${msg.id}${permanent ? '?permanent=true' : ''}`, { method: 'DELETE' });
  } catch (err) {
    deletingIds.delete(msg.id);
    if (err.status === 423) {
      toast(t('toast.accountLocked'), 'error');
      return;
    }
    if (err.status === 409 && err.code === 'no_trash') {
      confirmModal({
        title: t('msg.deletePermanent'),
        body: t('msg.noTrashConfirm'),
        confirmLabel: t('msg.deletePermanent'),
      }, () => deleteMessage(msg, true));
      return;
    }
    toast(t('toast.deleteFailed', { error: err.message }), 'error');
    return;
  }
  deletingIds.delete(msg.id);
  afterDelete(msg);
  toast(permanent ? t('toast.deletedPermanent') : t('toast.deleted'), 'success');
}

function afterDelete(msg) {
  const idx = state.messages.findIndex((m) => m.id === msg.id);
  const inGroup = !!state.currentGroup;
  let groupNext = null;
  if (inGroup && state.openMsgId === msg.id) {
    const g = currentGroup();
    if (g) {
      const gi = g.msgs.findIndex((m) => m.id === msg.id);
      groupNext = g.msgs[gi + 1] || g.msgs[gi - 1] || null;
    }
  }
  if (idx >= 0) state.messages.splice(idx, 1);
  state.listFetched = Math.max(0, state.listFetched - 1);

  const mb = (state.mailboxes.get(msg.accountId) || []).find((m) => m.id === msg.mailboxId);
  if (mb) {
    mb.total = Math.max(0, (mb.total || 0) - 1);
    if (!msg.seen) mb.unread = Math.max(0, (mb.unread || 0) - 1);
    if (state.sel && state.sel.mailbox && state.sel.mailbox.id === mb.id) state.sel.mailbox = mb;
  }
  const acc = accountFor(msg.accountId);
  if (acc && !msg.seen) acc.unread = Math.max(0, (acc.unread || 0) - 1);

  if (isThreadView()) {
    removeFromThread(msg);
    renderSidebar();
    updateMailboxSub();
    renderMessages();
    updateMoreButton();
    return;
  }

  const wasOpen = (state.current && state.current.id === msg.id) || (inGroup && state.openMsgId === msg.id);
  if (inGroup) {
    if (wasOpen && state.openMsgId === msg.id) {
      state.openMsgId = null;
      state.openMsg = null;
      state.readerSeq++;
    }
    renderGroupView();
    if (groupNext) toggleGroupMsg(groupNext.id);
  } else if (wasOpen) {
    const next = idx >= 0 ? (state.messages[idx] || state.messages[idx - 1] || null) : null;
    if (next) {
      openMessage(next.id);
    } else {
      closeReader();
      document.body.classList.remove('reading');
    }
  }
  renderSidebar();
  updateMailboxSub();
  renderMessages();
  updateMoreButton();
}

// Remove a moved message from the list and shift the counter deltas between
// source and destination mailboxes, without rendering.
function removeMovedLocal(msg, dest) {
  const idx = state.messages.findIndex((m) => m.id === msg.id);
  if (idx >= 0) state.messages.splice(idx, 1);
  state.listFetched = Math.max(0, state.listFetched - 1);
  const src = (state.mailboxes.get(msg.accountId) || []).find((m) => m.id === msg.mailboxId);
  if (src) {
    src.total = Math.max(0, (src.total || 0) - 1);
    if (!msg.seen) src.unread = Math.max(0, (src.unread || 0) - 1);
    if (state.sel && state.sel.mailbox && state.sel.mailbox.id === src.id) state.sel.mailbox = src;
  }
  if (dest) {
    dest.total = (dest.total || 0) + 1;
    if (!msg.seen) dest.unread = (dest.unread || 0) + 1;
  }
  const acc = accountFor(msg.accountId);
  if (acc && !msg.seen) {
    if (src && isInbox(src)) acc.unread = Math.max(0, (acc.unread || 0) - 1);
    if (dest && isInbox(dest)) acc.unread = (acc.unread || 0) + 1;
  }
  state.selected.delete(msg.id);
}

async function moveMessage(msg, dest) {
  if (!dest || movingIds.has(msg.id)) return;
  movingIds.add(msg.id);
  try {
    await api(`/api/messages/${msg.id}/move`, { method: 'POST', body: { mailboxId: dest.id } });
  } catch (err) {
    movingIds.delete(msg.id);
    toast(t('toast.moveFailed', { error: err.message }), 'error');
    return;
  }
  movingIds.delete(msg.id);
  afterMove(msg, dest);
  toast(t('reader.movedTo', { mailbox: mailboxLabel(dest) }), 'success');
}

function afterMove(msg, dest) {
  const inGroup = !!state.currentGroup;
  let groupNext = null;
  if (inGroup && state.openMsgId === msg.id) {
    const g = currentGroup();
    if (g) {
      const gi = g.msgs.findIndex((m) => m.id === msg.id);
      groupNext = g.msgs[gi + 1] || g.msgs[gi - 1] || null;
    }
  }
  const idx = state.messages.findIndex((m) => m.id === msg.id);
  removeMovedLocal(msg, dest);
  if (isThreadView()) {
    removeFromThread(msg);
    renderSidebar();
    updateMailboxSub();
    renderMessages();
    updateMoreButton();
    return;
  }
  const wasOpen = (state.current && state.current.id === msg.id) || (inGroup && state.openMsgId === msg.id);
  if (inGroup) {
    if (wasOpen && state.openMsgId === msg.id) {
      state.openMsgId = null;
      state.openMsg = null;
      state.readerSeq++;
    }
    renderGroupView();
    if (groupNext) toggleGroupMsg(groupNext.id);
  } else if (wasOpen) {
    const next = idx >= 0 ? (state.messages[idx] || state.messages[idx - 1] || null) : null;
    if (next) {
      openMessage(next.id);
    } else {
      closeReader();
      document.body.classList.remove('reading');
    }
  }
  renderSidebar();
  updateMailboxSub();
  renderMessages();
  updateMoreButton();
}

// ---------- bulk selection ----------

function resetSelect() {
  state.selectMode = false;
  state.groupSelectMode = false;
  state.selected.clear();
  updateSelectUI();
}

function enterSelectMode() {
  if (state.selectMode || !state.messages.length || isThreadView()) return;
  if (state.groupSelectMode) exitGroupSelectMode();
  state.selectMode = true;
  state.selected.clear();
  renderMessages();
  updateSelectUI();
}

function exitSelectMode() {
  if (!state.selectMode) return;
  resetSelect();
  renderMessages();
}

function updateSelectUI() {
  $('btn-select').classList.toggle('active', state.selectMode);
  $('bulk-bar').hidden = !state.selectMode;
  if (!state.selectMode) return;
  const n = state.selected.size;
  const all = state.messages.length > 0 && state.messages.every((m) => state.selected.has(m.id));
  $('bulk-all').checked = all;
  $('bulk-all').indeterminate = n > 0 && !all;
  $('bulk-count').textContent = t('bulk.selected', { n });
  $('bulk-delete').disabled = n === 0 || state.bulkRunning;
  $('bulk-delete-permanent').disabled = n === 0 || state.bulkRunning;
  $('bulk-archive').disabled = n === 0 || state.bulkRunning;
  $('bulk-delete').textContent = n ? t('bulk.delete', { n }) : t('msg.delete');
  $('bulk-delete-permanent').textContent = n ? t('bulk.deletePermanent', { n }) : t('msg.deletePermanent');
  $('bulk-archive').textContent = n ? t('bulk.archive', { n }) : t('reader.archive');
}

function toggleSelected(id) {
  const row = document.querySelector(`.msg[data-id="${id}"]`);
  const on = !state.selected.has(id);
  if (on) state.selected.add(id); else state.selected.delete(id);
  if (row) {
    row.classList.toggle('checked', on);
    row.setAttribute('aria-selected', String(on));
    row.querySelector('.msg-check')?.classList.toggle('on', on);
  }
  updateSelectUI();
}

function toggleGroupSelected(key) {
  const g = groupMessages().find((x) => x.key === key);
  if (!g) return;
  const allOn = g.msgs.every((m) => state.selected.has(m.id));
  for (const m of g.msgs) {
    if (allOn) state.selected.delete(m.id); else state.selected.add(m.id);
  }
  renderMessages();
  // Keep keyboard focus on the same row after the re-render.
  document.querySelector(`.group-row[data-gkey="${CSS.escape(key)}"]`)?.focus({ preventScroll: true });
  updateSelectUI();
}

// Selection inside the group view (right pane); it shares state.selected with
// the list selection but the two modes are mutually exclusive.
function enterGroupSelectMode() {
  if (!state.currentGroup || !currentGroup()) return;
  if (state.selectMode) exitSelectMode();
  state.groupSelectMode = true;
  state.selected.clear();
  state.openMsgId = null;
  state.openMsg = null;
  state.readerSeq++;
  renderGroupView();
}

function exitGroupSelectMode() {
  if (!state.groupSelectMode) return;
  state.groupSelectMode = false;
  state.selected.clear();
  renderGroupView();
}

function updateGroupSelectUI() {
  const bar = $('reader-view').querySelector('.group-bulk');
  if (!bar) return;
  const g = currentGroup();
  if (!g) return;
  const n = g.msgs.filter((m) => state.selected.has(m.id)).length;
  const all = g.msgs.length > 0 && n === g.msgs.length;
  bar.querySelector('#group-bulk-all').checked = all;
  bar.querySelector('#group-bulk-all').indeterminate = n > 0 && !all;
  bar.querySelector('#group-bulk-count').textContent = t('bulk.selected', { n });
  const del = bar.querySelector('#group-bulk-del');
  const delp = bar.querySelector('#group-bulk-del-perm');
  const arch = bar.querySelector('#group-bulk-archive');
  del.disabled = n === 0 || state.bulkRunning;
  delp.disabled = n === 0 || state.bulkRunning;
  arch.disabled = n === 0 || state.bulkRunning;
  del.textContent = n ? t('bulk.delete', { n }) : t('msg.delete');
  delp.textContent = n ? t('bulk.deletePermanent', { n }) : t('msg.deletePermanent');
  arch.textContent = n ? t('bulk.archive', { n }) : t('reader.archive');
}

function toggleGroupMsgSelected(id) {
  const row = document.querySelector(`.gmsg[data-gmid="${id}"]`);
  const on = !state.selected.has(id);
  if (on) state.selected.add(id); else state.selected.delete(id);
  if (row) {
    row.classList.toggle('checked', on);
    row.setAttribute('aria-selected', String(on));
    row.querySelector('.msg-check')?.classList.toggle('on', on);
  }
  updateGroupSelectUI();
}

function toggleSelectAll() {
  if ($('bulk-all').checked) {
    for (const m of state.messages) state.selected.add(m.id);
  } else {
    state.selected.clear();
  }
  renderMessages();
  updateSelectUI();
}

function selectedMessages() {
  return state.messages.filter((m) => state.selected.has(m.id));
}

function requestBulkDelete(forcePermanent) {
  const msgs = selectedMessages();
  if (!msgs.length || state.bulkRunning) return;
  const permanentMsgs = forcePermanent ? msgs : msgs.filter(messageInTrash);
  const trashMsgs = forcePermanent ? [] : msgs.filter((m) => !messageInTrash(m));
  let body;
  if (!trashMsgs.length) {
    body = t('bulk.confirmPermanent', { n: msgs.length });
  } else if (!permanentMsgs.length) {
    body = t('bulk.confirmTrash', { n: msgs.length });
  } else {
    body = t('bulk.confirmMixed', { n: msgs.length, permanent: permanentMsgs.length, rest: trashMsgs.length });
  }
  confirmModal({
    title: t('bulk.confirmTitle', { n: msgs.length }),
    body,
    confirmLabel: trashMsgs.length ? t('msg.delete') : t('msg.deletePermanent'),
  }, () => runBulkDelete(msgs, forcePermanent));
}

// Remove one deleted message from the local list and counters without any
// rendering; runBulkDelete renders once at the end instead of per message.
function removeDeletedLocal(msg) {
  const idx = state.messages.findIndex((m) => m.id === msg.id);
  if (idx >= 0) state.messages.splice(idx, 1);
  state.listFetched = Math.max(0, state.listFetched - 1);
  const mb = (state.mailboxes.get(msg.accountId) || []).find((m) => m.id === msg.mailboxId);
  if (mb) {
    mb.total = Math.max(0, (mb.total || 0) - 1);
    if (!msg.seen) mb.unread = Math.max(0, (mb.unread || 0) - 1);
    if (state.sel && state.sel.mailbox && state.sel.mailbox.id === mb.id) state.sel.mailbox = mb;
  }
  const acc = accountFor(msg.accountId);
  if (acc && !msg.seen) acc.unread = Math.max(0, (acc.unread || 0) - 1);
  state.selected.delete(msg.id);
}

async function runBulkDelete(msgs, forcePermanent) {
  state.bulkRunning = true;
  updateSelectUI();
  const allPermanent = forcePermanent || msgs.every(messageInTrash);
  const progressKey = allPermanent ? 'bulk.progressPermanent' : 'bulk.progress';
  const progress = progressModal(
    t(allPermanent ? 'bulk.progressTitlePermanent' : 'bulk.progressTitle'),
    msgs.length,
    progressKey
  );
  let done = 0;
  let failed = 0;
  let firstErr = '';
  for (let i = 0; i < msgs.length; i++) {
    const m = msgs[i];
    const permanent = forcePermanent || messageInTrash(m);
    $('bulk-count').textContent = t(progressKey, { done: i, total: msgs.length });
    try {
      await api(`/api/messages/${m.id}${permanent ? '?permanent=true' : ''}`, { method: 'DELETE' });
      done++;
      removeDeletedLocal(m);
    } catch (err) {
      failed++;
      if (!firstErr) firstErr = err.message;
    }
    progress.set(done + failed);
  }
  progress.close();
  state.bulkRunning = false;
  if (state.openMsgId && !state.messages.some((m) => m.id === state.openMsgId)) {
    state.openMsgId = null;
    state.openMsg = null;
    state.readerSeq++;
  }
  if (state.current && state.current.id && !state.messages.some((m) => m.id === state.current.id)) {
    closeReader();
    document.body.classList.remove('reading');
  }
  resetSelect();
  renderSidebar();
  updateMailboxSub();
  renderMessages();
  if (state.currentGroup) renderGroupView();
  updateMoreButton();
  if (done) toast(t(allPermanent ? 'bulk.deletedPermanent' : 'bulk.deleted', { n: done }), 'success');
  if (failed) toast(t('bulk.failed', { n: failed, error: firstErr }), 'error');
}

function requestBulkArchive() {
  const msgs = selectedMessages();
  if (!msgs.length || state.bulkRunning) return;
  runBulkArchive(msgs);
}

async function runBulkArchive(msgs) {
  state.bulkRunning = true;
  updateSelectUI();
  if (state.groupSelectMode) updateGroupSelectUI();
  const progress = progressModal(t('bulk.archiveTitle'), msgs.length, 'bulk.archiveProgress');
  let done = 0;
  let failed = 0;
  let firstErr = '';
  for (let i = 0; i < msgs.length; i++) {
    const m = msgs[i];
    $('bulk-count').textContent = t('bulk.archiveProgress', { done: i, total: msgs.length });
    const dest = archiveMailboxFor(m.accountId);
    if (!dest) {
      failed++;
      if (!firstErr) firstErr = t('reader.noArchive');
    } else {
      try {
        await api(`/api/messages/${m.id}/move`, { method: 'POST', body: { mailboxId: dest.id } });
        done++;
        removeMovedLocal(m, dest);
      } catch (err) {
        failed++;
        if (!firstErr) firstErr = err.message;
      }
    }
    progress.set(done + failed);
  }
  progress.close();
  state.bulkRunning = false;
  if (state.openMsgId && !state.messages.some((m) => m.id === state.openMsgId)) {
    state.openMsgId = null;
    state.openMsg = null;
    state.readerSeq++;
  }
  if (state.current && state.current.id && !state.messages.some((m) => m.id === state.current.id)) {
    closeReader();
    document.body.classList.remove('reading');
  }
  resetSelect();
  renderSidebar();
  updateMailboxSub();
  renderMessages();
  if (state.currentGroup) renderGroupView();
  updateMoreButton();
  if (done) toast(t('bulk.archived', { n: done }), 'success');
  if (failed) toast(t('bulk.archiveFailed', { n: failed, error: firstErr }), 'error');
}

