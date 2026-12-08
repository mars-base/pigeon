'use strict';

// ---------- settings ----------

function switchSettingsTab(tab) {
  for (const btn of document.querySelectorAll('[data-settings-tab]')) {
    btn.classList.toggle('active', btn.dataset.settingsTab === tab);
  }
  for (const pane of document.querySelectorAll('.settings-pane')) {
    pane.hidden = pane.dataset.pane !== tab;
  }
}

function renderSettingsAccounts() {
  $('settings-accounts').innerHTML = state.accounts.map((acc) => `
    <label>
      <span class="acct-email">${esc(acc.email)}</span>
      <input value="${esc(acc.name)}" data-acct-name="${acc.id}" spellcheck="false" autocomplete="off">
      <textarea rows="3" data-acct-signature="${acc.id}" placeholder="${esc(t('settings.signaturePlaceholder'))}" spellcheck="false">${esc(acc.signature || '')}</textarea>
    </label>`).join('');
}

// Names, locks and the other tabs commit together when Done is pressed;
// changing a field while the panel is open only previews the result.
function saveAccountName(input) {
  const acc = state.accounts.find((a) => a.id === Number(input.dataset.acctName));
  if (!acc) return;
  const name = trimInput(input.value);
  if (!name) {
    input.value = acc.name || '';
    return;
  }
  acc.name = name;
  input.value = name;
  renderSidebar();
}

// Signature edits are only previewed in state; PATCH happens on Done.
function saveAccountSignature(input) {
  const acc = state.accounts.find((a) => a.id === Number(input.dataset.acctSignature));
  if (!acc) return;
  acc.signature = input.value;
}

function renderSettingsLock() {
  const el = $('settings-lock');
  if (!state.loopback) {
    el.innerHTML = `<p class="hint">${esc(t('settings.lockLoopbackOnly'))}</p>`;
    return;
  }
  el.innerHTML = state.accounts.map((acc) => `
    <label class="check">
      <input type="checkbox" data-acct-lock="${acc.id}" ${acc.locked ? 'checked' : ''}>
      <span class="acct-email">${esc(acc.email)}</span>
    </label>`).join('');
}

function toggleAccountLock(input) {
  const acc = state.accounts.find((a) => a.id === Number(input.dataset.acctLock));
  if (!acc) return;
  acc.locked = input.checked;
  renderSidebar();
}

function renderSettingsPwToggle() {
  const visible = $('settings-password').type === 'text';
  const btn = $('btn-toggle-settings-password');
  btn.innerHTML = icon(visible ? 'eyeOff' : 'eye', 17);
  btn.title = t(visible ? 'setup.hidePassword' : 'setup.showPassword');
  btn.setAttribute('aria-label', btn.title);
  btn.setAttribute('aria-pressed', String(visible));
}

function renderSettingsPassword() {
  const select = $('settings-password-account');
  const prev = select.value;
  select.innerHTML = state.accounts.map((acc) =>
    `<option value="${acc.id}">${esc(acc.email)}</option>`).join('');
  if (state.accounts.some((a) => String(a.id) === prev)) select.value = prev;
  $('settings-password').value = '';
  $('settings-password').type = 'password';
  $('settings-password').disabled = state.accounts.length === 0;
  $('settings-password-error').hidden = true;
  renderSettingsPwToggle();
}

async function savePendingPassword() {
  const input = $('settings-password');
  const password = trimInput(input.value);
  if (!password) return true;
  const accountId = Number($('settings-password-account').value);
  const errEl = $('settings-password-error');
  errEl.hidden = true;
  try {
    await api(`/api/accounts/${accountId}`, { method: 'PATCH', body: { password } });
  } catch (err) {
    errEl.hidden = false;
    errEl.textContent = t('settings.passwordSaveFailed', { error: err.message });
    return false;
  }
  input.value = '';
  toast(t('settings.passwordSaved'), 'success');
  // Verify the new credential right away; a wrong password surfaces as a
  // sync failure toast instead of silently failing on the next refresh.
  syncAccount(accountId);
  return true;
}

// Settings changed while the panel is open are previewed locally; they are
// committed in one go when Done is pressed, and dropped on Esc.
let settingsDraft = null;

function snapshotSettings() {
  return {
    lang: state.lang,
    refreshMs: state.refreshMs,
    serverSyncMs: state.serverSyncMs,
    notifyNewMail: state.notifyNewMail,
    autoLoadImages: state.autoLoadImages,
    groupBySender: state.groupBySender,
    threadView: state.threadView,
    unifiedInbox: state.unifiedInbox,
    accountNames: new Map(state.accounts.map((a) => [a.id, a.name || ''])),
    accountSignatures: new Map(state.accounts.map((a) => [a.id, a.signature || ''])),
    accountLocks: new Map(state.accounts.map((a) => [a.id, !!a.locked])),
  };
}

async function persistSettingsDraft() {
  const draft = settingsDraft;
  if (!draft) return;
  const patch = {};
  if (state.lang !== draft.lang) patch.lang = state.lang;
  if (state.refreshMs !== draft.refreshMs) patch.refreshIntervalMs = state.refreshMs;
  if (state.serverSyncMs !== draft.serverSyncMs) patch.serverSyncIntervalMs = state.serverSyncMs;
  if (state.notifyNewMail !== draft.notifyNewMail) patch.notifyNewMail = state.notifyNewMail;
  if (state.autoLoadImages !== draft.autoLoadImages) patch.imagesBanner = state.autoLoadImages;
  if (state.groupBySender !== draft.groupBySender) patch.groupBySender = state.groupBySender;
  if (state.threadView !== draft.threadView) patch.threadView = state.threadView;
  if (state.unifiedInbox !== draft.unifiedInbox) patch.unifiedInbox = state.unifiedInbox;
  if (Object.keys(patch).length) {
    try {
      await api('/api/settings', { method: 'PUT', body: patch });
    } catch (err) {
      toast(t('settings.saveFailed', { error: err.message }), 'error');
    }
  }
  for (const acc of state.accounts) {
    if ((acc.name || '') === (draft.accountNames.get(acc.id) || '')) continue;
    try {
      const saved = await api(`/api/accounts/${acc.id}`, { method: 'PATCH', body: { name: acc.name } });
      acc.name = saved.name;
    } catch (err) {
      acc.name = draft.accountNames.get(acc.id) || '';
      toast(t('settings.nameSaveFailed'), 'error');
      renderSidebar();
    }
  }
  for (const acc of state.accounts) {
    if ((acc.signature || '') === (draft.accountSignatures.get(acc.id) || '')) continue;
    try {
      const saved = await api(`/api/accounts/${acc.id}`, { method: 'PATCH', body: { signature: acc.signature || '' } });
      acc.signature = saved.signature || '';
    } catch (err) {
      acc.signature = draft.accountSignatures.get(acc.id) || '';
      toast(t('settings.signatureSaveFailed', { error: err.message }), 'error');
    }
  }
  for (const acc of state.accounts) {
    const was = !!draft.accountLocks.get(acc.id);
    if (!!acc.locked === was) continue;
    try {
      const saved = await api(`/api/accounts/${acc.id}`, { method: 'PATCH', body: { locked: acc.locked } });
      acc.locked = saved.locked;
      toast(t(saved.locked ? 'settings.lockEnabled' : 'settings.lockDisabled', { email: acc.email }), 'success');
    } catch (err) {
      acc.locked = was;
      toast(t('settings.lockFailed', { error: err.message }), 'error');
      renderSidebar();
    }
  }
}

// Async so every path returns a promise: the caller chains closeSettings()
// onto it, and a plain `return` would break that chain.
async function revertSettingsDraft() {
  const draft = settingsDraft;
  if (!draft) return;
  if (state.lang !== draft.lang) return changeLang(draft.lang);
  if (state.refreshMs !== draft.refreshMs) {
    state.refreshMs = draft.refreshMs;
    localStorage.setItem('pigeon.refresh', String(state.refreshMs));
    startAutoRefresh();
  }
  state.autoLoadImages = draft.autoLoadImages;
  state.serverSyncMs = draft.serverSyncMs;
  state.notifyNewMail = draft.notifyNewMail;
  state.groupBySender = draft.groupBySender;
  state.unifiedInbox = draft.unifiedInbox;
  const threadChanged = state.threadView !== draft.threadView;
  state.threadView = draft.threadView;
  for (const acc of state.accounts) {
    const name = draft.accountNames.get(acc.id);
    if (name !== undefined) acc.name = name;
    const sig = draft.accountSignatures.get(acc.id);
    if (sig !== undefined) acc.signature = sig;
    const locked = draft.accountLocks.get(acc.id);
    if (locked !== undefined) acc.locked = locked;
  }
  renderSidebar();
  if (state.current) renderReader(state.current, { fade: false });
  else if (state.currentGroup) renderGroupView();
  else if (state.currentThread) renderThreadView();
  if (state.sel && !state.loading) renderMessages();
  if (threadChanged) reloadForThreadView();
}

async function doneSettings() {
  const btn = $('settings-close');
  if (btn.disabled) return;
  btn.disabled = true;
  try {
    if (!(await savePendingPassword())) return;
    await persistSettingsDraft();
    closeSettings();
  } finally {
    btn.disabled = false;
  }
}

function openSettings() {
  settingsDraft = snapshotSettings();
  $('settings-lang').value = state.lang;
  $('settings-refresh').value = String(state.refreshMs);
  $('settings-server-sync').value = String(state.serverSyncMs);
  $('settings-notify').checked = state.notifyNewMail;
  $('settings-images-banner').checked = state.autoLoadImages;
  $('settings-group-sender').checked = state.groupBySender;
  $('settings-thread-view').checked = state.threadView;
  $('settings-unified-inbox').checked = state.unifiedInbox;
  renderSettingsAccounts();
  renderSettingsLock();
  renderSettingsPassword();
  $('settings-overlay').hidden = false;
}

function closeSettings() {
  settingsDraft = null;
  $('settings-overlay').hidden = true;
}

async function changeLang(lang) {
  if (!isSupportedLang(lang)) lang = 'en';
  if (!$('modal-root').hidden) closeModal();
  if (state.selectMode) exitSelectMode();
  if (state.groupSelectMode) exitGroupSelectMode();
  await loadLang(lang);
  state.lang = lang;
  localStorage.setItem('pigeon.lang', state.lang);
  applyLang();
}

function setRefreshInterval(ms) {
  if (!REFRESH_OPTIONS.includes(ms)) return;
  state.refreshMs = ms;
  localStorage.setItem('pigeon.refresh', String(ms));
  startAutoRefresh();
}

async function loadSettings() {
  const patch = {};
  if (!localStorage.getItem('pigeon.settingsSync')) {
    // First run after upgrading: carry the browser-local preferences over
    // into the database, which becomes the shared source of truth.
    const savedLang = localStorage.getItem('pigeon.lang');
    if (isSupportedLang(savedLang)) patch.lang = savedLang;
    const savedRefresh = localStorage.getItem('pigeon.refresh');
    if (savedRefresh !== null && REFRESH_OPTIONS.includes(Number(savedRefresh))) {
      patch.refreshIntervalMs = Number(savedRefresh);
    }
  }
  let settings;
  try {
    settings = Object.keys(patch).length
      ? await api('/api/settings', { method: 'PUT', body: patch })
      : await api('/api/settings');
  } catch {
    return; // offline or unauthorized: keep the browser-local settings
  }
  localStorage.setItem('pigeon.settingsSync', '1');
  if (isSupportedLang(settings.lang)) await changeLang(settings.lang);
  if (REFRESH_OPTIONS.includes(settings.refreshIntervalMs) && settings.refreshIntervalMs !== state.refreshMs) {
    state.refreshMs = settings.refreshIntervalMs;
    localStorage.setItem('pigeon.refresh', String(settings.refreshIntervalMs));
    startAutoRefresh();
  }
  state.autoLoadImages = settings.imagesBanner === true;
  $('settings-images-banner').checked = state.autoLoadImages;
  state.serverSyncMs = SERVER_SYNC_OPTIONS.includes(settings.serverSyncIntervalMs)
    ? settings.serverSyncIntervalMs : 0;
  $('settings-server-sync').value = String(state.serverSyncMs);
  state.notifyNewMail = settings.notifyNewMail === true;
  $('settings-notify').checked = state.notifyNewMail;
  state.groupBySender = settings.groupBySender === true;
  $('settings-group-sender').checked = state.groupBySender;
  state.threadView = settings.threadView === true;
  $('settings-thread-view').checked = state.threadView;
  state.unifiedInbox = settings.unifiedInbox === true;
  $('settings-unified-inbox').checked = state.unifiedInbox;
  renderSidebar();
  $('settings-refresh').value = String(state.refreshMs);
  // Settings are loaded before enterApp so the unified-inbox choice shapes the
  // default selection; re-render the list in case this ever runs after a view
  // is already mounted.
  if (state.sel && !state.loading) renderMessages();
  if (state.currentGroup) renderGroupView();
}

