'use strict';

// ---------- sender groups ----------

function strHue(s) {
  let h = 0;
  for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) % 360;
  return h;
}

function groupMessages() {
  const groups = new Map();
  for (const m of state.messages) {
    const from = (m.from && m.from[0]) || {};
    const address = (from.address || '').trim().toLowerCase();
    const name = from.name || from.address || t('msg.noSender');
    const key = address || 'name:' + name.toLowerCase();
    let g = groups.get(key);
    if (!g) {
      g = { key, name, address, hue: strHue(key), msgs: [], latest: m, unread: 0 };
      groups.set(key, g);
    }
    g.msgs.push(m);
    if (m.date > g.latest.date) {
      g.latest = m;
      g.name = name;
    }
    if (!m.seen) g.unread++;
  }
  const list = [...groups.values()];
  list.sort((a, b) => (b.latest.date - a.latest.date) || (b.latest.id - a.latest.id));
  for (const g of list) g.msgs.sort((a, b) => (b.date - a.date) || (b.id - a.id));
  return list;
}

function groupRow(g) {
  const name = g.name || g.address || t('msg.noSender');
  const initial = name.trim().charAt(0).toUpperCase();
  const active = state.currentGroup === g.key;
  const checking = state.selectMode;
  let checked = false;
  let partial = false;
  if (checking) {
    const sel = g.msgs.reduce((n, m) => n + (state.selected.has(m.id) ? 1 : 0), 0);
    checked = sel === g.msgs.length;
    partial = sel > 0 && !checked;
  }
  const side = checking
    ? `<span class="msg-check${checked ? ' on' : ''}${partial ? ' partial' : ''}" role="checkbox" aria-checked="${checked ? 'true' : partial ? 'mixed' : 'false'}">${icon('check', 12)}</span>
      <span class="msg-dot"></span>`
    : `<span class="group-chip" title="${esc(t('group.count', { n: g.msgs.length }))}">${g.msgs.length}</span>
      <span class="msg-dot"></span>`;
  return `<div class="group-row${g.unread ? ' unread' : ''}${active ? ' selected' : ''}${checked ? ' checked' : ''}${checking ? ' selecting' : ''}" data-gkey="${esc(g.key)}" role="listitem" tabindex="0"${checking ? ` aria-selected="${checked}"` : ''}>
    <span class="avatar sm" style="--hue:${g.hue}">${esc(initial)}</span>
    <div class="msg-main">
      <div class="msg-top"><span class="msg-sender">${esc(name)}</span><time>${fmtDate(g.latest.date)}</time></div>
      <div class="msg-subject">${esc(g.latest.subject || t('msg.noSubject'))}</div>
    </div>
    <div class="msg-side">${side}</div>
  </div>`;
}

function currentGroup() {
  return groupMessages().find((g) => g.key === state.currentGroup) || null;
}

function openGroup(key) {
  state.readerSeq++;
  state.current = null;
  state.currentGroup = key;
  state.currentThread = null;
  state.threadMsgs = [];
  state.openMsgId = null;
  state.openMsg = null;
  state.allowImages = false;
  document.body.classList.add('reading');
  $('reader-empty').hidden = true;
  $('reader-view').hidden = false;
  renderMessages();
  document.querySelector(`.group-row[data-gkey="${CSS.escape(key)}"]`)?.scrollIntoView({ block: 'nearest' });
  renderGroupView();
}

function groupViewSignature(g) {
  return JSON.stringify([
    g.key, g.name || '', g.address || '', g.unread || 0, state.lang,
    state.groupSelectMode, state.openMsgId, !!state.openMsg,
    g.msgs.map((m) => [m.id, m.seen ? 1 : 0, m.flagged ? 1 : 0, m.date]),
  ]);
}

function renderGroupView({ preserve = false } = {}) {
  const g = currentGroup();
  if (!g) {
    document.body.classList.remove('reading');
    closeReader();
    renderMessages();
    return;
  }
  const view = $('reader-view');
  const sig = groupViewSignature(g);
  const summary = g.unread
    ? t('group.countUnread', { n: g.msgs.length, unread: g.unread })
    : t('group.count', { n: g.msgs.length });
  const inGroup = !!view.querySelector('.group-view');
  // A background refresh must not repaint the group while a message is
  // expanded: rebuilding the pane reloads the message iframe and resets
  // the reader's scroll. Only the summary count is refreshed in place.
  if (preserve && inGroup && view.querySelector('.gmsg-body')) {
    const el = view.querySelector('.group-summary');
    if (el) el.textContent = summary;
    return;
  }
  if (preserve && inGroup && view.dataset.groupView === sig) return;
  const keepScroll = preserve && view.dataset.groupKey === g.key
    ? (view.querySelector('.gmsg-list')?.scrollTop || 0)
    : 0;
  const name = g.name || g.address || t('msg.noSender');
  const initial = name.trim().charAt(0).toUpperCase();
  const checking = state.groupSelectMode;
  view.innerHTML = `
    <div class="group-view">
      <div class="group-head">
        <button class="icon-btn only-mobile" id="btn-group-back" title="${esc(t('group.back'))}" aria-label="${esc(t('group.back'))}">${icon('back', 18)}</button>
        <span class="avatar" style="--hue:${g.hue}">${esc(initial)}</span>
        <div class="group-head-main">
          <div class="group-name"><strong>${esc(name)}</strong>${g.address && g.address.toLowerCase() !== name.toLowerCase() ? `<span class="addr">&lt;${esc(g.address)}&gt;</span>` : ''}</div>
          <div class="group-summary">${esc(summary)}</div>
        </div>
        ${checking ? '' : `<button class="icon-btn group-select-btn" id="btn-group-select" title="${esc(t('list.select'))}" aria-label="${esc(t('list.select'))}">${icon('select', 17)}</button>`}
      </div>
      <div class="gmsg-list">${g.msgs.map(gmsgRow).join('')}</div>
      ${checking ? `
      <div class="bulk-bar group-bulk">
        <label class="bulk-all">
          <input type="checkbox" id="group-bulk-all">
          <span>${esc(t('bulk.selectAll'))}</span>
        </label>
        <span id="group-bulk-count" class="bulk-count"></span>
        <div class="bulk-actions">
          <button type="button" id="group-bulk-cancel" class="text-btn">${esc(t('common.cancel'))}</button>
          <button type="button" id="group-bulk-archive" class="text-btn" disabled></button>
          <button type="button" id="group-bulk-del-perm" class="text-btn danger" disabled></button>
          <button type="button" id="group-bulk-del" class="primary-btn" disabled></button>
        </div>
      </div>` : ''}
    </div>`;
  $('btn-group-back')?.addEventListener('click', () => {
    document.body.classList.remove('reading');
    closeReader();
    renderMessages();
  });
  view.querySelector('#btn-group-select')?.addEventListener('click', enterGroupSelectMode);
  if (checking) {
    view.querySelector('#group-bulk-all').addEventListener('change', (ev) => {
      if (ev.target.checked) {
        for (const m of g.msgs) state.selected.add(m.id);
      } else {
        state.selected.clear();
      }
      renderGroupView();
    });
    view.querySelector('#group-bulk-cancel').addEventListener('click', exitGroupSelectMode);
    view.querySelector('#group-bulk-archive').addEventListener('click', requestBulkArchive);
    view.querySelector('#group-bulk-del').addEventListener('click', () => requestBulkDelete(false));
    view.querySelector('#group-bulk-del-perm').addEventListener('click', () => requestBulkDelete(true));
    updateGroupSelectUI();
  }
  view.querySelectorAll('.gmsg').forEach((row) => {
    row.addEventListener('click', (ev) => {
      if (state.groupSelectMode) {
        toggleGroupMsgSelected(Number(row.dataset.gmid));
        return;
      }
      if (ev.target.closest('[data-star]') || ev.target.closest('[data-del]')) return;
      toggleGroupMsg(Number(row.dataset.gmid));
    });
  });
  view.querySelectorAll('[data-star]').forEach((btn) => {
    btn.addEventListener('click', (ev) => {
      ev.stopPropagation();
      toggleStar(Number(btn.dataset.star));
    });
  });
  view.querySelectorAll('[data-del]').forEach((btn) => {
    btn.addEventListener('click', (ev) => {
      ev.stopPropagation();
      requestDelete(Number(btn.dataset.del));
    });
  });
  if (state.openMsg && state.openMsg.id === state.openMsgId) mountExpandedRow(state.openMsg);
  view.dataset.groupView = sig;
  view.dataset.groupKey = g.key;
  if (keepScroll) {
    const list = view.querySelector('.gmsg-list');
    if (list) list.scrollTop = keepScroll;
  }
}

function gmsgRow(m) {
  const open = state.openMsgId === m.id;
  const checking = state.groupSelectMode;
  const checked = checking && state.selected.has(m.id);
  const side = checking
    ? `<span class="msg-check${checked ? ' on' : ''}" role="checkbox" aria-checked="${checked}">${icon('check', 12)}</span>
      <span class="msg-dot"></span>`
    : `<div class="msg-actions">
        <button class="msg-star" data-star="${m.id}" title="${esc(t('msg.star'))}" aria-label="${esc(t('msg.star'))}">${icon('star', 15, !!m.flagged)}</button>
        <button class="msg-delete" data-del="${m.id}" title="${esc(t('msg.delete'))}" aria-label="${esc(t('msg.delete'))}">${icon('trash', 15)}</button>
      </div>
      <span class="msg-dot"></span>`;
  return `<div class="gmsg${m.seen ? '' : ' unread'}${m.flagged ? ' starred' : ''}${open ? ' open' : ''}${checked ? ' checked' : ''}" data-gmid="${m.id}" role="listitem" tabindex="0"${checking ? ` aria-selected="${checked}"` : ''}>
    <div class="msg-main">
      <div class="msg-top"><span class="msg-subject">${esc(m.subject || t('msg.noSubject'))}</span>${isCrossAccountView() ? acctChip(m.accountId) : ''}<time>${fmtDate(m.date)}</time></div>
      <div class="msg-snippet">${esc(m.snippet || '')}</div>
    </div>
    <div class="msg-side">${side}</div>
  </div>`;
}

async function toggleGroupMsg(id) {
  if (state.openMsgId === id) {
    state.openMsgId = null;
    state.openMsg = null;
    state.readerSeq++;
    renderGroupView();
    return;
  }
  state.openMsgId = id;
  state.openMsg = null;
  const seq = ++state.readerSeq;
  renderGroupView();
  try {
    const msg = await api(`/api/messages/${id}`);
    if (seq !== state.readerSeq || state.openMsgId !== id) return;
    state.openMsg = msg;
    renderGroupView();
    if (!msg.seen) markSeen(msg);
  } catch (err) {
    if (seq !== state.readerSeq) return;
    state.openMsgId = null;
    renderGroupView();
    toast(t('reader.loadFailed', { error: err.message }), 'error');
  }
}

function mountExpandedRow(msg) {
  const row = document.querySelector(`.gmsg[data-gmid="${msg.id}"]`);
  if (!row) return;
  const body = document.createElement('div');
  body.className = 'gmsg-body';
  const rerender = () => {
    body.innerHTML = readerMarkup(msg, { embedded: true });
    bindReaderEvents(body, msg, rerender);
  };
  rerender();
  row.after(body);
}

// ---------- conversation (thread) view ----------

function threadSummary(th) {
  return th.unread
    ? t('group.countUnread', { n: th.count, unread: th.unread })
    : t('group.count', { n: th.count });
}

function threadParticipants(th) {
  const names = new Map();
  for (const m of th.messages) {
    const from = (m.from && m.from[0]) || {};
    const label = from.name || from.address;
    if (label) names.set(label.toLowerCase(), label);
  }
  const list = [...names.values()];
  if (!list.length) return '';
  return list.length > 4 ? `${list.slice(0, 4).join(', ')} +${list.length - 4}` : list.join(', ');
}

function threadRow(th) {
  const latest = th.messages[th.messages.length - 1] || {};
  const from = (latest.from && latest.from[0]) || {};
  const initial = (from.name || from.address || '?').trim().charAt(0).toUpperCase();
  const open = !!state.currentThread && state.currentThread.threadKey === th.threadKey;
  const names = threadParticipants(th);
  return `<div class="msg thread-row${th.unread ? ' unread' : ''}${open ? ' selected' : ''}" data-tkey="${esc(th.threadKey)}" role="listitem" tabindex="0">
    <span class="avatar sm" style="--hue:${strHue(th.threadKey)}">${esc(initial)}</span>
    <div class="msg-main">
      <div class="msg-top"><span class="msg-sender">${esc(th.subject || t('msg.noSubject'))}</span><time>${fmtDate(th.latestDate)}</time></div>
      ${names ? `<div class="msg-subject thread-participants">${esc(names)}</div>` : ''}
      <div class="msg-snippet">${esc(latest.snippet || '')}</div>
    </div>
    <div class="msg-side"><span class="group-chip" title="${esc(t('group.count', { n: th.count }))}">${th.count}</span><span class="msg-dot"></span></div>
  </div>`;
}

async function openThread(key) {
  const th = state.threads.find((t) => t.threadKey === key);
  if (!th) return;
  const seq = ++state.readerSeq;
  state.current = null;
  state.currentGroup = null;
  state.openMsgId = null;
  state.openMsg = null;
  state.currentThread = th;
  state.threadMsgs = [];
  state.threadLoading = true;
  state.allowImages = false;
  document.body.classList.add('reading');
  $('reader-empty').hidden = true;
  $('reader-view').hidden = false;
  renderMessages();
  document.querySelector(`.thread-row[data-tkey="${CSS.escape(key)}"]`)?.scrollIntoView({ block: 'nearest' });
  renderThreadView();
  const results = await Promise.all(th.messages.map((m) =>
    api(`/api/messages/${m.id}`).catch(() => null)));
  if (seq !== state.readerSeq || !state.currentThread || state.currentThread.threadKey !== key) return;
  state.threadLoading = false;
  state.threadMsgs = results.filter(Boolean);
  renderThreadView({ scrollLatest: true });
  for (const msg of state.threadMsgs) if (!msg.seen) markSeen(msg);
}

function renderThreadView({ scrollLatest = false } = {}) {
  const th = state.currentThread;
  if (!th) {
    document.body.classList.remove('reading');
    closeReader();
    renderMessages();
    return;
  }
  const view = $('reader-view');
  $('reader-empty').hidden = true;
  view.hidden = false;
  delete view.dataset.groupView;
  const prevList = view.querySelector('.gmsg-list');
  const scroll = scrollLatest || !prevList ? 0 : prevList.scrollTop;
  const cards = state.threadMsgs.length
    ? state.threadMsgs.map((msg) => `
        <div class="gmsg-body thread-msg${msg.seen ? '' : ' unread'}" data-tmid="${msg.id}">${readerMarkup(msg, { embedded: true })}</div>`).join('')
    : `<div class="reader-loading">${state.threadLoading ? `<span class="spinner"></span>${esc(t('reader.loading'))}` : esc(t('list.failed'))}</div>`;
  view.innerHTML = `
    <div class="group-view thread-view">
      <div class="group-head">
        <button class="icon-btn only-mobile" id="btn-thread-back" title="${esc(t('group.back'))}" aria-label="${esc(t('group.back'))}">${icon('back', 18)}</button>
        <div class="group-head-main">
          <div class="group-name"><strong class="thread-subject">${esc(th.subject || t('msg.noSubject'))}</strong></div>
          <div class="group-summary thread-summary">${esc(threadSummary(th))}</div>
        </div>
      </div>
      <div class="gmsg-list thread-msgs">${cards}</div>
    </div>`;
  view.querySelector('#btn-thread-back')?.addEventListener('click', () => {
    document.body.classList.remove('reading');
    closeReader();
    renderMessages();
  });
  view.querySelectorAll('.thread-msg').forEach((card) => {
    const msg = state.threadMsgs.find((m) => m.id === Number(card.dataset.tmid));
    if (msg) bindReaderEvents(card, msg, () => renderThreadView());
  });
  if (scrollLatest) view.querySelector('.thread-msg:last-child')?.scrollIntoView({ block: 'start' });
  else if (scroll) {
    const list = view.querySelector('.gmsg-list');
    if (list) list.scrollTop = scroll;
  }
}

// Drop a deleted or moved message from its conversation, folding the thread
// row away when it was the last one.
function removeFromThread(msg) {
  const th = state.threads.find((t) => t.messages.some((m) => m.id === msg.id));
  if (!th) return;
  th.messages = th.messages.filter((m) => m.id !== msg.id);
  th.count = th.messages.length;
  if (!msg.seen) th.unread = Math.max(0, (th.unread || 0) - 1);
  state.threadMsgs = state.threadMsgs.filter((m) => m.id !== msg.id);
  const latest = th.messages[th.messages.length - 1];
  if (!latest) {
    state.threads = state.threads.filter((t) => t !== th);
    if (state.currentThread === th) {
      state.currentThread = null;
      state.threadMsgs = [];
      state.readerSeq++;
      closeReader();
      document.body.classList.remove('reading');
    }
    return;
  }
  th.latestDate = latest.date;
  th.subject = latest.subject;
  if (state.currentThread === th) renderThreadView();
}

// Reload the current list after the setting is toggled (preview included).
function reloadForThreadView() {
  state.currentThread = null;
  state.threadMsgs = [];
  if (!state.sel) return;
  if (isSearching() || isUnifiedSel() || isStarredSel()) {
    closeReader();
    document.body.classList.remove('reading');
    renderMessages();
    return;
  }
  primeList();
  loadMessages();
}

async function toggleStar(id) {
  const rowMsg = state.messages.find((m) => m.id === id);
  const target = rowMsg
    || (state.current && state.current.id === id ? state.current : null)
    || (state.openMsg && state.openMsg.id === id ? state.openMsg : null)
    || state.threadMsgs.find((m) => m.id === id)
    || null;
  if (!target) return;
  try {
    const updated = await api(`/api/messages/${id}/flags`, { method: 'POST', body: { flagged: !target.flagged } });
    if (rowMsg) rowMsg.flagged = updated.flagged;
    if (state.openMsg && state.openMsg.id === id) state.openMsg.flagged = updated.flagged;
    if (state.current && state.current.id === id) state.current.flagged = updated.flagged;
    for (const m of state.threadMsgs) if (m.id === id) m.flagged = updated.flagged;
    for (const th of state.threads) {
      for (const m of th.messages) if (m.id === id) m.flagged = updated.flagged;
    }
    if (isStarredSel() && !updated.flagged) {
      state.messages = state.messages.filter((m) => m.id !== id);
      updateMoreButton();
      updateMailboxSub();
    }
    renderMessages();
    if (state.current && state.current.id === id) renderReader(state.current);
    else if (state.currentGroup) renderGroupView();
    else if (state.currentThread) renderThreadView();
  } catch (err) {
    toast(t('toast.starFailed', { error: err.message }), 'error');
  }
}

