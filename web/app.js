'use strict';

// ---------- helpers ----------

const $ = (id) => document.getElementById(id);
const ESCAPES = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };
const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ESCAPES[c]);
const LIST_LIMIT = 50;
const AUTO_REFRESH_MS = 30000;

const ICON_PATHS = {
  mail: '<rect x="2" y="4" width="20" height="16" rx="2"/><path d="m22 7-8.97 5.7a1.94 1.94 0 0 1-2.06 0L2 7"/>',
  inbox: '<polyline points="22 12 16 12 14 15 10 15 8 12 2 12"/><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/>',
  send: '<path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/>',
  file: '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>',
  trash: '<path d="M3 6h18"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/>',
  alert: '<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
  folder: '<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>',
  refresh: '<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/>',
  star: '<path d="M11.525 2.295a.53.53 0 0 1 .95 0l2.31 4.679a2.123 2.123 0 0 0 1.595 1.16l5.166.756a.53.53 0 0 1 .294.904l-3.736 3.638a2.123 2.123 0 0 0-.611 1.878l.882 5.14a.53.53 0 0 1-.771.56l-4.618-2.428a2.122 2.122 0 0 0-1.973 0L6.396 21.01a.53.53 0 0 1-.77-.56l.881-5.139a2.122 2.122 0 0 0-.611-1.879L2.16 9.795a.53.53 0 0 1 .294-.906l5.165-.755a2.122 2.122 0 0 0 1.597-1.16z"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/>',
  moon: '<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/>',
  menu: '<line x1="4" x2="20" y1="6" y2="6"/><line x1="4" x2="20" y1="12" y2="12"/><line x1="4" x2="20" y1="18" y2="18"/>',
  back: '<path d="m15 18-6-6 6-6"/>',
  paperclip: '<path d="m21.44 11.05-9.19 9.19a6 6 0 0 1-8.49-8.49l8.57-8.57A4 4 0 1 1 18 8.84l-8.59 8.57a2 2 0 0 1-2.83-2.83l8.49-8.48"/>',
  shield: '<path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/>',
  eye: '<path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/>',
  eyeOff: '<path d="M10.733 5.076a10.744 10.744 0 0 1 11.205 6.575 1 1 0 0 1 0 .696 10.747 10.747 0 0 1-1.444 2.49"/><path d="M14.084 14.158a3 3 0 0 1-4.242-4.242"/><path d="M17.479 17.499a10.75 10.75 0 0 1-15.417-5.151 1 1 0 0 1 0-.696 10.75 10.75 0 0 1 4.446-5.143"/><path d="m2 2 20 20"/>',
};

function icon(name, size = 18, filled = false) {
  const paths = ICON_PATHS[name] || ICON_PATHS.mail;
  const fill = filled ? 'currentColor' : 'none';
  return `<svg width="${size}" height="${size}" viewBox="0 0 24 24" fill="${fill}" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${paths}</svg>`;
}

function fmtSize(n) {
  if (!n) return '0 B';
  if (n > 1048576) return (n / 1048576).toFixed(1) + ' MB';
  if (n > 1024) return Math.round(n / 1024) + ' KB';
  return n + ' B';
}

function fmtDate(ts) {
  const d = new Date(ts * 1000);
  const now = new Date();
  if (d.toDateString() === now.toDateString()) {
    return String(d.getHours()).padStart(2, '0') + ':' + String(d.getMinutes()).padStart(2, '0');
  }
  if (d.getFullYear() === now.getFullYear()) return `${d.getMonth() + 1}月${d.getDate()}日`;
  return `${d.getFullYear()}/${d.getMonth() + 1}/${d.getDate()}`;
}

function fmtFull(ts) {
  const d = new Date(ts * 1000);
  const p = (n) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`;
}

function fmtAgo(ts) {
  if (!ts) return '从未';
  const diff = Math.max(0, Math.floor(Date.now() / 1000 - ts));
  if (diff < 60) return '刚刚';
  if (diff < 3600) return `${Math.floor(diff / 60)} 分钟前`;
  if (diff < 86400) return `${Math.floor(diff / 3600)} 小时前`;
  return `${Math.floor(diff / 86400)} 天前`;
}

// ---------- API client ----------

class ApiError extends Error {
  constructor(status, message) {
    super(message);
    this.status = status;
  }
}

async function api(path, { method = 'GET', body } = {}) {
  const headers = {};
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  const token = localStorage.getItem('pigeon.token');
  if (token) headers['Authorization'] = 'Bearer ' + token;
  let res;
  try {
    res = await fetch(path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body) });
  } catch {
    throw new ApiError(0, '无法连接到 Pigeon 服务');
  }
  if (res.status === 204) return null;
  const text = await res.text();
  let data = null;
  if (text) {
    try { data = JSON.parse(text); } catch { /* non-JSON body */ }
  }
  if (!res.ok) {
    if (res.status === 401) showAuth('需要有效的 API Token 才能访问');
    throw new ApiError(res.status, (data && data.error) || `HTTP ${res.status}`);
  }
  return data;
}

// ---------- state ----------

const state = {
  accounts: [],
  mailboxes: new Map(), // accountId -> Mailbox[]
  sel: null,            // {accountId, mailbox}
  messages: [],
  listSeq: 0,
  loading: false,
  syncing: 0,
  current: null,
  allowImages: false,
  setupFirstRun: false,
  detectSeq: 0,
  detectedFor: '',
  webmailOpenedFor: '',
};

// ---------- theme & toast ----------

function applyTheme(theme) {
  document.documentElement.dataset.theme = theme;
  localStorage.setItem('pigeon.theme', theme);
  $('btn-theme').innerHTML = icon(theme === 'dark' ? 'sun' : 'moon');
}

function initTheme() {
  const saved = localStorage.getItem('pigeon.theme');
  const theme = saved || (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light');
  document.documentElement.dataset.theme = theme;
  $('btn-theme').innerHTML = icon(theme === 'dark' ? 'sun' : 'moon');
}

function toast(message, type = '') {
  const el = document.createElement('div');
  el.className = 'toast' + (type ? ' ' + type : '');
  el.textContent = message;
  $('toast-root').appendChild(el);
  setTimeout(() => el.remove(), 3500);
}

// ---------- boot ----------

async function boot() {
  initTheme();
  bindStatic();
  startAutoRefresh();
  try {
    await enterApp();
  } catch (err) {
    if (err.status === 401) showAuth('');
    else toast(err.message || '加载失败', 'error');
  }
}

async function enterApp() {
  state.accounts = await api('/api/accounts');
  if (!state.accounts.length) {
    $('app').hidden = true;
    showSetup({ first: true });
    return;
  }
  await loadMailboxes();
  $('app').hidden = false;
  renderSidebar();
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
  updateSyncStatus();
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

// ---------- sidebar ----------

function mailboxIcon(mb) {
  const attrs = (mb.attrs || []).map((a) => a.toLowerCase());
  if (attrs.includes('\\sent')) return 'send';
  if (attrs.includes('\\drafts')) return 'file';
  if (attrs.includes('\\trash')) return 'trash';
  if (attrs.includes('\\junk')) return 'alert';
  if (isInbox(mb)) return 'inbox';
  return 'folder';
}

function renderSidebar() {
  const nav = $('accounts');
  if (!state.accounts.length) {
    nav.innerHTML = '';
    return;
  }
  nav.innerHTML = state.accounts.map((acc) => {
    const list = (state.mailboxes.get(acc.id) || []).filter((m) => !isNoselect(m));
    const sorted = [...list].sort((a, b) => (isInbox(b) - isInbox(a)));
    const hue = (acc.id * 47) % 360;
    const initial = String(acc.name || acc.email || '?').trim().charAt(0).toUpperCase();
    const items = sorted.map((mb) => {
      const active = state.sel && state.sel.accountId === acc.id && state.sel.mailbox.id === mb.id;
      return `<li class="mailbox${active ? ' active' : ''}" data-account="${acc.id}" data-mailbox="${mb.id}">
        <span class="mb-icon">${icon(mailboxIcon(mb), 16)}</span>
        <span class="mb-name" title="${esc(mb.path)}">${esc(mb.name || mb.path)}</span>
        ${mb.unread > 0 ? `<span class="badge">${mb.unread}</span>` : ''}
      </li>`;
    }).join('');
    return `<div class="account">
      <div class="account-head">
        <span class="avatar" style="--hue:${hue}">${esc(initial)}</span>
        <span class="account-meta"><strong>${esc(acc.name || acc.email)}</strong><small>${esc(acc.email)}</small></span>
        <button class="account-sync icon-btn" data-account-sync="${acc.id}" title="同步此账号" aria-label="同步此账号">${icon('refresh', 15)}</button>
      </div>
      <ul class="mailbox-list">${items || '<li class="mailbox-empty">暂无邮箱，点击同步</li>'}</ul>
    </div>`;
  }).join('');
}

async function refreshMailboxes(accountId, { silent = false } = {}) {
  try {
    state.mailboxes.set(accountId, await api(`/api/accounts/${accountId}/mailboxes`));
  } catch (err) {
    if (err.status === 401) return;
    if (!silent) toast('刷新邮箱列表失败：' + err.message, 'error');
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
  if (!state.sel) return;
  const mb = state.sel.mailbox;
  $('mailbox-sub').textContent = `${mb.total || 0} 封 · ${mb.unread || 0} 封未读`;
}

function updateSyncStatus() {
  const el = $('sync-status');
  el.classList.toggle('syncing', state.syncing > 0);
  let at = 0;
  if (state.sel) {
    at = state.sel.mailbox.lastSyncAt || 0;
  } else {
    for (const list of state.mailboxes.values()) {
      for (const m of list) at = Math.max(at, m.lastSyncAt || 0);
    }
  }
  el.textContent = state.syncing > 0 ? '同步中…' : at ? `上次同步 ${fmtAgo(at)}` : '尚未同步';
  el.title = at ? `上次同步：${fmtFull(at)}` : '';
}

function syncBegin() {
  state.syncing++;
  updateSyncStatus();
}

function syncEnd() {
  state.syncing = Math.max(0, state.syncing - 1);
  updateSyncStatus();
  updateMailboxSub();
}

async function selectMailbox(accountId, mailbox) {
  state.sel = { accountId, mailbox };
  document.body.classList.remove('reading');
  closeReader();
  renderSidebar();
  $('mailbox-title').textContent = mailbox.name || mailbox.path;
  updateMailboxSub();
  updateSyncStatus();
  state.messages = [];
  state.listSeq++;
  $('message-list').innerHTML = skeletonRows(6);
  $('btn-more').hidden = true;
  await loadMessages();
}

async function loadMessages(append = false) {
  if (!state.sel) return;
  const seq = ++state.listSeq;
  state.loading = true;
  const mb = state.sel.mailbox;
  const offset = append ? state.messages.length : 0;
  try {
    const data = await api(`/api/mailboxes/${mb.id}/messages?limit=${LIST_LIMIT}&offset=${offset}`);
    if (seq !== state.listSeq) return;
    if (append) state.messages.push(...data);
    else state.messages = data;
    renderMessages();
    $('btn-more').hidden = data.length < LIST_LIMIT;
  } catch (err) {
    if (seq !== state.listSeq) return;
    if (!append) $('message-list').innerHTML = emptyList('加载失败', err.message);
    else toast('加载更多失败：' + err.message, 'error');
  } finally {
    if (seq === state.listSeq) state.loading = false;
  }
}

function msgRow(m) {
  const from = (m.from && m.from[0]) || {};
  const name = from.name || from.address || '(未知发件人)';
  const initial = name.trim().charAt(0).toUpperCase();
  const hue = (m.id * 53) % 360;
  const active = state.current && state.current.id === m.id;
  return `<div class="msg${m.seen ? '' : ' unread'}${m.flagged ? ' starred' : ''}${active ? ' selected' : ''}" data-id="${m.id}" role="listitem" tabindex="0">
    <span class="avatar sm" style="--hue:${hue}">${esc(initial)}</span>
    <div class="msg-main">
      <div class="msg-top"><span class="msg-sender">${esc(name)}</span><time>${fmtDate(m.date)}</time></div>
      <div class="msg-subject">${esc(m.subject || '(无主题)')}</div>
      <div class="msg-snippet">${esc(m.snippet || '')}</div>
      ${m.hasAttachments ? `<span class="msg-chip">${icon('paperclip', 11)} 附件</span>` : ''}
    </div>
    <div class="msg-side">
      <button class="msg-star" data-star="${m.id}" title="星标" aria-label="星标">${icon('star', 15, !!m.flagged)}</button>
      <span class="msg-dot"></span>
    </div>
  </div>`;
}

function renderMessages() {
  const box = $('message-list');
  if (!state.messages.length) {
    box.innerHTML = emptyList('没有邮件', '点击右上角同步按钮拉取最新邮件');
    return;
  }
  box.innerHTML = state.messages.map(msgRow).join('');
}

async function toggleStar(id) {
  const rowMsg = state.messages.find((m) => m.id === id);
  const target = rowMsg || (state.current && state.current.id === id ? state.current : null);
  if (!target) return;
  try {
    const updated = await api(`/api/messages/${id}/flags`, { method: 'POST', body: { flagged: !target.flagged } });
    if (rowMsg) rowMsg.flagged = updated.flagged;
    if (state.current && state.current.id === id) state.current.flagged = updated.flagged;
    renderMessages();
    if (state.current && state.current.id === id) renderReader(state.current);
  } catch (err) {
    toast('操作失败：' + err.message, 'error');
  }
}

// ---------- reader ----------

function closeReader() {
  state.current = null;
  $('reader-empty').hidden = false;
  const view = $('reader-view');
  view.hidden = true;
  view.innerHTML = '';
}

function htmlFrame(html) {
  const imgSrc = state.allowImages ? 'data: cid: https: http:' : 'data: cid:';
  const csp = `default-src 'none'; img-src ${imgSrc}; style-src 'unsafe-inline' data:; font-src data: https:`;
  const style = 'html,body{margin:0;padding:0;background:#fff;color:#1a1d26;' +
    'font:14px/1.7 -apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif}' +
    'img{max-width:100%;height:auto}a{color:#4f46e5}body{padding:2px}';
  const doc = '<!doctype html><html><head><meta charset="utf-8">' +
    `<meta http-equiv="Content-Security-Policy" content="${csp}">` +
    `<base target="_blank"><style>${style}</style></head><body>${html}</body></html>`;
  return `<iframe sandbox="allow-popups allow-popups-to-escape-sandbox" title="邮件正文" srcdoc="${esc(doc)}"></iframe>`;
}

function renderReader(msg) {
  const view = $('reader-view');
  $('reader-empty').hidden = true;
  view.hidden = false;
  const from = (msg.from && msg.from[0]) || {};
  const fromName = from.name || from.address || '(未知发件人)';
  const to = (msg.to || []).map((a) => a.name || a.address).filter(Boolean).join(', ');
  const hue = (msg.id * 53) % 360;
  const initial = fromName.trim().charAt(0).toUpperCase();
  const hasHtml = !!msg.bodyHtml;
  const banners = [];
  if (msg.bodyError) banners.push(`<div class="reader-banner error">正文获取失败：${esc(msg.bodyError)}</div>`);
  if (hasHtml && !state.allowImages) {
    banners.push(`<div class="reader-banner">${icon('shield', 15)} 为保护隐私，远程图片已拦截<button class="link-btn" id="btn-show-images">显示图片</button></div>`);
  }
  const body = hasHtml
    ? htmlFrame(msg.bodyHtml)
    : `<pre class="mail-text">${esc(msg.bodyText || '(无正文)')}</pre>`;
  view.innerHTML = `
    <div class="reader-head">
      <div class="reader-top">
        <button class="icon-btn only-mobile" id="btn-reader-back" title="返回列表" aria-label="返回列表">${icon('back', 18)}</button>
        <h2 class="reader-subject">${esc(msg.subject || '(无主题)')}</h2>
        <div class="reader-actions">
          <button class="icon-btn${msg.flagged ? ' active' : ''}" id="btn-reader-star" title="星标" aria-label="星标">${icon('star', 17, !!msg.flagged)}</button>
        </div>
      </div>
      <div class="reader-meta">
        <span class="avatar" style="--hue:${hue}">${esc(initial)}</span>
        <span class="reader-from">
          <strong>${esc(fromName)}</strong>
          ${from.address && from.name ? `<span class="addr">&lt;${esc(from.address)}&gt;</span>` : ''}
          <div class="reader-to">收件人：${esc(to || '—')}</div>
        </span>
        <span class="reader-date">${fmtFull(msg.date)}</span>
      </div>
    </div>
    ${banners.join('')}
    <div class="reader-body">${body}</div>
    <div class="reader-foot">
      <span class="chip">${icon(mailboxIcon({ path: msg.mailbox, attrs: [] }), 12)} ${esc(msg.mailbox || '')}</span>
      <span class="chip">${fmtSize(msg.size)}</span>
      ${msg.hasAttachments ? `<span class="chip">${icon('paperclip', 12)} 含附件</span>` : ''}
    </div>`;
  $('btn-reader-back')?.addEventListener('click', () => document.body.classList.remove('reading'));
  $('btn-reader-star')?.addEventListener('click', () => toggleStar(msg.id));
  $('btn-show-images')?.addEventListener('click', () => {
    state.allowImages = true;
    renderReader(msg);
  });
}

async function openMessage(id) {
  state.current = { id };
  state.allowImages = false;
  document.querySelectorAll('.msg.selected').forEach((el) => el.classList.remove('selected'));
  document.querySelector(`.msg[data-id="${id}"]`)?.classList.add('selected');
  document.body.classList.add('reading');
  const view = $('reader-view');
  $('reader-empty').hidden = true;
  view.hidden = false;
  view.innerHTML = '<div class="reader-loading"><span class="spinner"></span>正在加载邮件…</div>';
  try {
    const msg = await api(`/api/messages/${id}`);
    state.current = msg;
    renderReader(msg);
    if (!msg.seen) markSeen(msg);
  } catch (err) {
    view.innerHTML = `<div class="reader-loading">加载失败：${esc(err.message)}</div>`;
  }
}

function markSeen(msg) {
  api(`/api/messages/${msg.id}/flags`, { method: 'POST', body: { seen: true } })
    .then(() => {
      msg.seen = true;
      const rowMsg = state.messages.find((m) => m.id === msg.id);
      if (rowMsg) rowMsg.seen = true;
      renderMessages();
      adjustUnread(msg, -1);
    })
    .catch(() => { /* leave unread */ });
}

function adjustUnread(msg, delta) {
  const list = state.mailboxes.get(msg.accountId) || [];
  const mb = list.find((m) => m.id === msg.mailboxId);
  if (mb) mb.unread = Math.max(0, (mb.unread || 0) + delta);
  const acc = state.accounts.find((a) => a.id === msg.accountId);
  if (acc) acc.unread = Math.max(0, (acc.unread || 0) + delta);
  if (state.sel && state.sel.accountId === msg.accountId && mb && state.sel.mailbox.id === mb.id) {
    state.sel.mailbox = mb;
    updateMailboxSub();
  }
  renderSidebar();
}

// ---------- sync ----------

async function syncAccount(accountId, btn) {
  btn?.classList.add('spinning');
  syncBegin();
  try {
    const res = await api(`/api/accounts/${accountId}/sync`, { method: 'POST', body: {} });
    const parts = [];
    if (res && res.mailboxes) parts.push(`${res.mailboxes} 个邮箱`);
    if (res && res.newMessages) parts.push(`${res.newMessages} 封新邮件`);
    toast('同步完成' + (parts.length ? '：' + parts.join('，') : ''), 'success');
    await refreshMailboxes(accountId);
    if (state.sel && state.sel.accountId === accountId) {
      const mb = (state.mailboxes.get(accountId) || []).find((m) => m.id === state.sel.mailbox.id);
      if (mb) {
        state.sel.mailbox = mb;
        updateMailboxSub();
      }
      await loadMessages();
    }
  } catch (err) {
    toast('同步失败：' + err.message, 'error');
  } finally {
    syncEnd();
    btn?.classList.remove('spinning');
  }
}

async function syncCurrent(btn) {
  if (!state.sel) {
    toast('请先选择一个邮箱');
    return;
  }
  const { accountId, mailbox } = state.sel;
  btn?.classList.add('spinning');
  syncBegin();
  try {
    const res = await api(`/api/accounts/${accountId}/sync`, { method: 'POST', body: { mailbox: mailbox.path } });
    const parts = [];
    if (res && res.newMessages) parts.push(`${res.newMessages} 封新邮件`);
    if (res && res.total) parts.push(`共 ${res.total} 封`);
    toast('同步完成' + (parts.length ? '：' + parts.join('，') : ''), 'success');
    await refreshMailboxes(accountId);
    const mb = (state.mailboxes.get(accountId) || []).find((m) => m.id === state.sel.mailbox.id);
    if (mb) {
      state.sel.mailbox = mb;
      updateMailboxSub();
    }
    await loadMessages();
  } catch (err) {
    toast('同步失败：' + err.message, 'error');
  } finally {
    syncEnd();
    btn?.classList.remove('spinning');
  }
}

// ---------- auto refresh ----------

let autoRefreshTimer = null;

async function autoRefresh() {
  if (state.syncing > 0 || document.hidden || !state.accounts.length) return;
  if (!$('setup-overlay').hidden || !$('auth-overlay').hidden) return;
  const sel = state.sel;
  const target = sel ? { accountId: sel.accountId } : findInbox();
  if (!target) return;
  syncBegin();
  try {
    const body = sel ? { mailbox: sel.mailbox.path } : {};
    const res = await api(`/api/accounts/${target.accountId}/sync`, { method: 'POST', body });
    await refreshMailboxes(target.accountId, { silent: true });
    if (sel && state.sel === sel && !state.loading && state.messages.length <= LIST_LIMIT) {
      const mb = (state.mailboxes.get(target.accountId) || []).find((m) => m.id === sel.mailbox.id);
      if (mb) sel.mailbox = mb;
      await loadMessages();
    }
    if (res && res.newMessages > 0) toast(`收到 ${res.newMessages} 封新邮件`, 'success');
  } catch {
    // transient network or IMAP errors: retry on the next tick
  } finally {
    syncEnd();
  }
}

function startAutoRefresh() {
  if (autoRefreshTimer) return;
  autoRefreshTimer = setInterval(autoRefresh, AUTO_REFRESH_MS);
  setInterval(updateSyncStatus, AUTO_REFRESH_MS);
  document.addEventListener('visibilitychange', () => {
    if (!document.hidden) autoRefresh();
  });
}

function setupError(message) {
  const el = $('setup-error');
  el.hidden = false;
  el.textContent = message;
}

function clearSetupError() {
  $('setup-error').hidden = true;
}

function setDetectHint(html) {
  const el = $('setup-detect');
  el.hidden = false;
  el.innerHTML = html;
}

function showSetup({ first = false } = {}) {
  state.setupFirstRun = first;
  $('setup-overlay').hidden = false;
  $('setup-cancel').hidden = first;
  clearSetupError();
  setTimeout(() => $('setup-email').focus(), 30);
}

function renderPwToggle() {
  const btn = $('btn-toggle-password');
  const visible = $('setup-password').type === 'text';
  btn.innerHTML = icon(visible ? 'eyeOff' : 'eye', 17);
  btn.title = visible ? '隐藏密码' : '显示密码';
  btn.setAttribute('aria-label', btn.title);
  btn.setAttribute('aria-pressed', String(visible));
}

function hideSetup() {
  $('setup-overlay').hidden = true;
  $('setup-form').reset();
  $('setup-detect').hidden = true;
  $('setup-webmail').hidden = true;
  $('setup-advanced').open = false;
  state.detectedFor = '';
  state.webmailOpenedFor = '';
  $('setup-password').type = 'password';
  renderPwToggle();
  for (const id of ['setup-imap-host', 'setup-imap-port', 'setup-imap-sec', 'setup-smtp-host', 'setup-smtp-port', 'setup-smtp-sec']) {
    delete $(id).dataset.auto;
  }
}

function setAuto(id, value) {
  if (value === undefined || value === null || value === '') return;
  const el = $(id);
  if (!el.value.trim() || el.dataset.auto === '1') {
    el.value = value;
    el.dataset.auto = '1';
  }
}

function autofillServers(res) {
  setAuto('setup-imap-host', res.imap?.host);
  setAuto('setup-imap-port', res.imap?.port);
  setAuto('setup-imap-sec', res.imap?.security);
  setAuto('setup-smtp-host', res.smtp?.host);
  setAuto('setup-smtp-port', res.smtp?.port);
  setAuto('setup-smtp-sec', res.smtp?.security);
}

async function runDetect(email) {
  const seq = ++state.detectSeq;
  setDetectHint('<span class="spinner"></span> 正在识别服务商…');
  try {
    const res = await api('/api/detect?email=' + encodeURIComponent(email));
    if (seq !== state.detectSeq) return null;
    state.detectedFor = email;
    autofillServers(res);
    let text = `已识别：${esc(res.provider || '服务商')}`;
    if (res.source === 'guess') {
      text = `未收录该服务商，已按常见配置推测${res.provider ? '：' + esc(res.provider) : ''}，请检查服务器设置`;
    }
    if (res.helpUrl) {
      text += ` · <a href="${esc(res.helpUrl)}" target="_blank" rel="noopener">获取授权码 / 帮助</a>`;
    }
    setDetectHint(text);
    return res;
  } catch (err) {
    if (seq !== state.detectSeq || err.status === 401) return null;
    setDetectHint('未能自动识别服务商，可在下方“服务器设置”中手动填写');
    return null;
  }
}

const WEBMAIL = {
  '163.com': ['网易邮箱', 'https://mail.163.com/'],
  '126.com': ['网易邮箱', 'https://mail.126.com/'],
  'yeah.net': ['网易邮箱', 'https://mail.yeah.net/'],
  '188.com': ['网易邮箱', 'https://mail.188.com/'],
  'qq.com': ['QQ 邮箱', 'https://mail.qq.com/'],
  'vip.qq.com': ['QQ 邮箱', 'https://mail.qq.com/'],
  'foxmail.com': ['Foxmail 邮箱', 'https://mail.qq.com/'],
};

// NetEase and Tencent reject plain account passwords over standard IMAP;
// open their webmail once per dialog so users can enable IMAP and create an
// app-specific password.
function maybeOpenWebmail(email) {
  const hint = $('setup-webmail');
  const at = email.lastIndexOf('@');
  const info = at < 0 ? null : WEBMAIL[email.slice(at + 1).toLowerCase()];
  if (!info) {
    hint.hidden = true;
    return;
  }
  const [name, url] = info;
  const domain = email.slice(at + 1).toLowerCase();
  const link = `<a href="${esc(url)}" target="_blank" rel="noopener">${esc(name)}网页版</a>`;
  let openedNow = false;
  if (state.webmailOpenedFor !== domain) {
    state.webmailOpenedFor = domain;
    const win = window.open(url, '_blank');
    openedNow = !!win;
    if (win) { try { win.opener = null; } catch { /* cross-origin */ } }
  }
  hint.innerHTML = (openedNow ? `已在新标签页打开 ${link}` : `需要授权码？打开 ${link}`) +
    '：登录后在“设置 → POP3/SMTP/IMAP”开启服务并生成授权码，填到上方的密码框。';
  hint.hidden = false;
}

function setupBusy(busy, label) {
  const btn = $('setup-submit');
  btn.disabled = busy;
  btn.innerHTML = busy ? `<span class="spinner" style="border-top-color:#fff"></span>${esc(label || '处理中…')}` : '登录';
}

async function afterLogin(accountId) {
  hideSetup();
  state.accounts = await api('/api/accounts');
  await loadMailboxes();
  $('app').hidden = false;
  renderSidebar();
  const list = state.mailboxes.get(accountId) || [];
  const mb = list.find(isInbox) || list.find((m) => !isNoselect(m));
  if (mb) await selectMailbox(accountId, mb);
  else toast('账号已添加，点击同步按钮获取邮件', 'success');
}

async function submitSetup(ev) {
  ev.preventDefault();
  clearSetupError();
  const email = $('setup-email').value.trim();
  const password = $('setup-password').value;
  if (!email || !email.includes('@')) return setupError('请输入有效的邮箱地址');
  if (!password) return setupError('请输入密码或授权码');

  let imapHost = $('setup-imap-host').value.trim();
  let smtpHost = $('setup-smtp-host').value.trim();
  if (!imapHost || !smtpHost) {
    setupBusy(true, '识别服务商…');
    await runDetect(email);
    setupBusy(false);
    imapHost = $('setup-imap-host').value.trim();
    smtpHost = $('setup-smtp-host').value.trim();
    if (!imapHost || !smtpHost) {
      $('setup-advanced').open = true;
      return setupError('无法自动识别此邮箱的服务商，请在“服务器设置”中手动填写 IMAP / SMTP 地址');
    }
  }

  setupBusy(true, '连接邮箱…');
  let account = null;
  try {
    account = await api('/api/accounts', {
      method: 'POST',
      body: {
        email,
        password,
        name: $('setup-name').value.trim(),
        imapHost,
        imapPort: Number($('setup-imap-port').value) || 0,
        imapSecurity: $('setup-imap-sec').value,
        smtpHost,
        smtpPort: Number($('setup-smtp-port').value) || 0,
        smtpSecurity: $('setup-smtp-sec').value,
      },
    });
    setupBusy(true, '正在同步邮件…');
    await api(`/api/accounts/${account.id}/sync`, { method: 'POST', body: {} });
  } catch (err) {
    if (account) {
      try { await api(`/api/accounts/${account.id}`, { method: 'DELETE' }); } catch { /* ignore */ }
    }
    setupBusy(false);
    if (err.status === 401) return;
    return setupError('登录失败：' + err.message);
  }
  setupBusy(false);
  toast(`已登录 ${email}`, 'success');
  try {
    await afterLogin(account.id);
  } catch (err) {
    if (err.status !== 401) toast('加载邮件列表失败：' + err.message, 'error');
  }
}

// ---------- API token login ----------

function showAuth(message) {
  $('auth-overlay').hidden = false;
  const el = $('auth-error');
  if (message) {
    el.hidden = false;
    el.textContent = message;
  } else {
    el.hidden = true;
  }
  setTimeout(() => $('auth-token').focus(), 30);
}

async function submitAuth(ev) {
  ev.preventDefault();
  const token = $('auth-token').value.trim();
  if (!token) return;
  localStorage.setItem('pigeon.token', token);
  try {
    await enterApp();
    $('auth-overlay').hidden = true;
    $('auth-token').value = '';
  } catch (err) {
    localStorage.removeItem('pigeon.token');
    const el = $('auth-error');
    el.hidden = false;
    el.textContent = err.status === 401 ? 'Token 无效，请重试' : (err.message || '连接失败');
  }
}

// ---------- wiring ----------

function bindStatic() {
  $('btn-theme').addEventListener('click', () => {
    applyTheme(document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark');
  });
  $('btn-add-account').addEventListener('click', () => showSetup({ first: false }));
  $('btn-sync').addEventListener('click', (ev) => syncCurrent(ev.currentTarget));
  $('btn-more').addEventListener('click', () => loadMessages(true));
  $('btn-menu').addEventListener('click', () => document.body.classList.toggle('sidebar-open'));
  $('sidebar-scrim').addEventListener('click', () => document.body.classList.remove('sidebar-open'));

  $('accounts').addEventListener('click', (ev) => {
    const syncBtn = ev.target.closest('[data-account-sync]');
    if (syncBtn) {
      syncAccount(Number(syncBtn.dataset.accountSync), syncBtn);
      return;
    }
    const li = ev.target.closest('.mailbox');
    if (!li) return;
    const accountId = Number(li.dataset.account);
    const mailbox = (state.mailboxes.get(accountId) || []).find((m) => m.id === Number(li.dataset.mailbox));
    if (mailbox) selectMailbox(accountId, mailbox);
    document.body.classList.remove('sidebar-open');
  });

  $('message-list').addEventListener('click', (ev) => {
    const star = ev.target.closest('[data-star]');
    if (star) {
      ev.stopPropagation();
      toggleStar(Number(star.dataset.star));
      return;
    }
    const row = ev.target.closest('.msg');
    if (row) openMessage(Number(row.dataset.id));
  });

  $('setup-form').addEventListener('submit', submitSetup);
  $('setup-cancel').addEventListener('click', () => hideSetup());
  $('auth-form').addEventListener('submit', submitAuth);
  $('reader-empty').querySelector('.empty-art').innerHTML = icon('mail', 40);

  $('btn-toggle-password').addEventListener('click', () => {
    const input = $('setup-password');
    input.type = input.type === 'password' ? 'text' : 'password';
    renderPwToggle();
  });
  renderPwToggle();

  let detectTimer = null;
  $('setup-email').addEventListener('input', () => {
    clearTimeout(detectTimer);
    const value = $('setup-email').value.trim();
    if (!value.includes('@')) return;
    detectTimer = setTimeout(() => {
      maybeOpenWebmail(value);
      if (value !== state.detectedFor) runDetect(value);
    }, 500);
  });
  $('setup-email').addEventListener('blur', () => {
    const value = $('setup-email').value.trim();
    if (!value.includes('@')) return;
    maybeOpenWebmail(value);
    if (value !== state.detectedFor) runDetect(value);
  });
  for (const id of ['setup-imap-host', 'setup-imap-port', 'setup-imap-sec', 'setup-smtp-host', 'setup-smtp-port', 'setup-smtp-sec']) {
    $(id).addEventListener('input', () => { $(id).dataset.auto = '0'; });
  }
}

boot();