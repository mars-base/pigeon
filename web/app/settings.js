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
    <div class="acct-block">
      <label>
        <span class="acct-email">${esc(acc.email)}</span>
        <input value="${esc(acc.name)}" data-acct-name="${acc.id}" spellcheck="false" autocomplete="off">
        <textarea rows="3" data-acct-signature="${acc.id}" placeholder="${esc(t('settings.signaturePlaceholder'))}" spellcheck="false">${esc(acc.signature || '')}</textarea>
      </label>
    </div>`).join('');
}

function renderSettingsRemove() {
  $('settings-remove').innerHTML = state.accounts.map((acc) => `
    <div class="settings-row acct-remove">
      <div class="grow">
        <strong>${esc(acc.email)}</strong>
      </div>
      <button type="button" class="mini danger" data-acct-remove="${acc.id}">${esc(t('settings.removeAccountBtn'))}</button>
    </div>`).join('');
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

function renderProxyAccounts() {
  const el = $('settings-proxy-accounts');
  if (!state.loopback) {
    el.innerHTML = `<p class="hint">${esc(t('settings.proxyLoopbackOnly'))}</p>`;
    return;
  }
  if (!state.proxyEnabled) {
    el.innerHTML = `<p class="hint">${esc(t('settings.proxyAccountsDisabled'))}</p>`;
    return;
  }
  el.innerHTML = state.accounts.map((acc) => `
    <label class="check">
      <input type="checkbox" data-acct-proxy="${acc.id}" ${acc.useProxy ? 'checked' : ''}>
      <span class="acct-email">${esc(acc.email)}</span>
    </label>`).join('');
}

function toggleAccountProxy(input) {
  const acc = state.accounts.find((a) => a.id === Number(input.dataset.acctProxy));
  if (!acc) return;
  acc.useProxy = input.checked;
}

function renderSettingsPwToggle() {
  const visible = $('settings-password').type === 'text';
  const btn = $('btn-toggle-settings-password');
  btn.innerHTML = icon(visible ? 'eyeOff' : 'eye', 17);
  btn.title = t(visible ? 'setup.hidePassword' : 'setup.showPassword');
  btn.setAttribute('aria-label', btn.title);
  btn.setAttribute('aria-pressed', String(visible));
}

function renderProxyPwToggle() {
  const visible = $('settings-proxy-password').type === 'text';
  const btn = $('btn-toggle-proxy-password');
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

// Set when the user asks to drop the stored proxy password. The password
// itself never enters state: it is read straight from the input on Done.
let proxyPasswordClear = false;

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
    proxyEnabled: state.proxyEnabled,
    proxyType: state.proxyType,
    proxyHost: state.proxyHost,
    proxyPort: state.proxyPort,
    proxyUsername: state.proxyUsername,
    proxyPasswordSet: state.proxyPasswordSet,
    accountNames: new Map(state.accounts.map((a) => [a.id, a.name || ''])),
    accountSignatures: new Map(state.accounts.map((a) => [a.id, a.signature || ''])),
    accountLocks: new Map(state.accounts.map((a) => [a.id, !!a.locked])),
    accountProxies: new Map(state.accounts.map((a) => [a.id, !!a.useProxy])),
  };
}

function renderProxyPane() {
  const editable = state.loopback;
  $('settings-proxy-loopback').hidden = editable;
  for (const id of ['settings-proxy-enabled', 'settings-proxy-type', 'settings-proxy-host',
    'settings-proxy-port', 'settings-proxy-username', 'settings-proxy-password',
    'btn-toggle-proxy-password', 'btn-proxy-clear-password', 'btn-proxy-test']) {
    $(id).disabled = !editable;
  }
  const stored = state.proxyPasswordSet && !proxyPasswordClear;
  $('settings-proxy-pwset').hidden = !stored;
  $('btn-proxy-clear-password').hidden = !(stored && editable);
}

const PROXY_TEST_CLOSE_MS = 2000;

// Maps a proxy.Error stage onto a translated sentence. Explicit, because t()
// returns the bare key on a miss, which would show up verbatim in the dialog.
const PROXY_TEST_STAGES = {
  config: 'Config', connect: 'Connect', auth: 'Auth',
  handshake: 'Handshake', target: 'Target',
};

// proxyTestModal opens the result dialog straight away and returns the two ways
// it can end. The 2 s auto-close starts when a result lands, not on open: a
// probe can take seconds, and counting from the click would flash the answer.
function proxyTestModal() {
  const root = $('modal-root');
  root.innerHTML = `
    <div class="modal-overlay">
      <div class="modal confirm" role="alertdialog" aria-modal="true" aria-labelledby="proxy-test-title">
        <div class="modal-head">
          <h2 id="proxy-test-title">${esc(t('settings.proxyTestTitle'))}</h2>
          <button type="button" class="icon-btn" id="proxy-test-close" title="${esc(t('common.cancel'))}" aria-label="${esc(t('common.cancel'))}">${icon('x', 16)}</button>
        </div>
        <div class="modal-body">
          <p class="confirm-text proxy-test-status" id="proxy-test-status"><span class="spinner"></span><span id="proxy-test-text">${esc(t('settings.proxyTesting'))}</span></p>
          <p class="proxy-test-detail" id="proxy-test-detail" hidden></p>
        </div>
        <div class="modal-foot">
          <button type="button" class="text-btn" id="proxy-test-cancel">${esc(t('common.cancel'))}</button>
        </div>
      </div>
    </div>`;
  root.hidden = false;
  const overlay = root.querySelector('.modal-overlay');
  const box = root.querySelector('.modal');
  const status = $('proxy-test-status');
  const detail = $('proxy-test-detail');
  overlay.addEventListener('click', (ev) => {
    if (ev.target === overlay) closeModal();
  });
  $('proxy-test-close').addEventListener('click', closeModal);
  $('proxy-test-cancel').addEventListener('click', closeModal);

  const finish = (cls, message, raw) => {
    status.className = 'confirm-text proxy-test-status ' + cls;
    status.innerHTML = icon(cls === 'ok' ? 'check' : 'alert', 16) + `<span>${esc(message)}</span>`;
    detail.hidden = !raw;
    detail.textContent = raw || '';
    // closeModal() empties root, so a box that is no longer in the document
    // was already dismissed by hand — and this timer must not then close
    // whatever dialog the user opened in its place.
    setTimeout(() => { if (root.contains(box)) closeModal(); }, PROXY_TEST_CLOSE_MS);
  };
  return {
    result(out) {
      // api() hands back null for a 2xx body it could not parse; that is not
      // a verdict, so treat it as a failed request rather than "works".
      if (!out || typeof out.ok !== 'boolean') {
        finish('fail', t('settings.proxyTestFailed', { error: t('error.network') }), '');
        return;
      }
      if (out.ok) {
        finish('ok', t('settings.proxyTestOk', { target: out.target, proxy: out.proxy, ms: out.elapsedMs }), '');
        return;
      }
      const stage = PROXY_TEST_STAGES[out.stage] || 'Unknown';
      finish('fail', t('settings.proxyTestStage' + stage, {
        proxy: out.proxy, target: out.target, error: out.detail,
      }), out.detail);
    },
    error(message) {
      finish('fail', t('settings.proxyTestFailed', { error: message }), '');
    },
  };
}

// Reads the form, never state.proxy*: the change listeners in wiring.js only
// fire on blur, so someone who types a host and clicks Test at once would
// otherwise test the previous value. Nothing here touches state or
// settingsDraft, so Done still persists exactly what was typed.
async function testProxy() {
  const btn = $('btn-proxy-test');
  if (btn.disabled) return;
  btn.disabled = true;
  const seq = ++state.proxyTestSeq;
  const show = proxyTestModal();
  try {
    const out = await api('/api/proxy/test', { method: 'POST', body: {
      proxyType: $('settings-proxy-type').value,
      proxyHost: trimInput($('settings-proxy-host').value),
      proxyPort: Number($('settings-proxy-port').value) || 0,
      proxyUsername: trimInput($('settings-proxy-username').value),
      proxyPassword: trimInput($('settings-proxy-password').value),
      proxyPasswordClear: proxyPasswordClear && !$('settings-proxy-password').value,
    }});
    if (seq !== state.proxyTestSeq) return; // the panel was closed or reopened meanwhile
    show.result(out);
  } catch (err) {
    if (seq !== state.proxyTestSeq) return;
    show.error(err.message);
  } finally {
    btn.disabled = false;
  }
}

async function persistSettingsDraft() {
  const draft = settingsDraft;
  if (!draft) return true;
  const patch = {};
  if (state.lang !== draft.lang) patch.lang = state.lang;
  if (state.refreshMs !== draft.refreshMs) patch.refreshIntervalMs = state.refreshMs;
  if (state.serverSyncMs !== draft.serverSyncMs) patch.serverSyncIntervalMs = state.serverSyncMs;
  if (state.notifyNewMail !== draft.notifyNewMail) patch.notifyNewMail = state.notifyNewMail;
  if (state.autoLoadImages !== draft.autoLoadImages) patch.imagesBanner = state.autoLoadImages;
  if (state.groupBySender !== draft.groupBySender) patch.groupBySender = state.groupBySender;
  if (state.threadView !== draft.threadView) patch.threadView = state.threadView;
  if (state.unifiedInbox !== draft.unifiedInbox) patch.unifiedInbox = state.unifiedInbox;
  if (state.proxyEnabled !== draft.proxyEnabled) patch.proxyEnabled = state.proxyEnabled;
  if (state.proxyType !== draft.proxyType) patch.proxyType = state.proxyType;
  if (state.proxyHost !== draft.proxyHost) patch.proxyHost = state.proxyHost;
  if (state.proxyPort !== draft.proxyPort) patch.proxyPort = state.proxyPort;
  if (state.proxyUsername !== draft.proxyUsername) patch.proxyUsername = state.proxyUsername;
  // An empty field means "keep the stored password", so it is only sent when
  // the user typed something or explicitly asked to remove the saved one.
  const proxyPassword = trimInput($('settings-proxy-password').value);
  if (proxyPasswordClear) patch.proxyPassword = '';
  else if (proxyPassword) patch.proxyPassword = proxyPassword;
  if (Object.keys(patch).length) {
    try {
      const saved = await api('/api/settings', { method: 'PUT', body: patch });
      state.proxyPasswordSet = saved.proxyPasswordSet === true;
      proxyPasswordClear = false;
      $('settings-proxy-password').value = '';
    } catch (err) {
      if (Object.keys(patch).some((k) => k.startsWith('proxy'))) {
        // Keep the panel open with the reason inline: closing it would throw
        // away the values the user just typed.
        const errEl = $('settings-proxy-error');
        errEl.hidden = false;
        errEl.textContent = t('settings.proxyInvalid', { error: err.message });
        switchSettingsTab('network');
        return false;
      }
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
  for (const acc of state.accounts) {
    const was = !!draft.accountProxies.get(acc.id);
    if (!!acc.useProxy === was) continue;
    try {
      const saved = await api(`/api/accounts/${acc.id}`, { method: 'PATCH', body: { useProxy: acc.useProxy } });
      acc.useProxy = saved.useProxy;
    } catch (err) {
      acc.useProxy = was;
      toast(t('settings.proxySaveFailed', { error: err.message }), 'error');
      renderProxyAccounts();
    }
  }
  return true;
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
  state.proxyEnabled = draft.proxyEnabled;
  state.proxyType = draft.proxyType;
  state.proxyHost = draft.proxyHost;
  state.proxyPort = draft.proxyPort;
  state.proxyUsername = draft.proxyUsername;
  state.proxyPasswordSet = draft.proxyPasswordSet;
  proxyPasswordClear = false;
  $('settings-proxy-password').value = '';
  $('settings-proxy-password').type = 'password';
  $('settings-proxy-error').hidden = true;
  renderProxyPwToggle();
  renderProxyPane();
  const threadChanged = state.threadView !== draft.threadView;
  state.threadView = draft.threadView;
  for (const acc of state.accounts) {
    const name = draft.accountNames.get(acc.id);
    if (name !== undefined) acc.name = name;
    const sig = draft.accountSignatures.get(acc.id);
    if (sig !== undefined) acc.signature = sig;
    const locked = draft.accountLocks.get(acc.id);
    if (locked !== undefined) acc.locked = locked;
    const useProxy = draft.accountProxies.get(acc.id);
    if (useProxy !== undefined) acc.useProxy = useProxy;
  }
  renderProxyAccounts();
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
    if (!(await persistSettingsDraft())) return;
    closeSettings();
  } finally {
    btn.disabled = false;
  }
}

function openSettings() {
  settingsDraft = snapshotSettings();
  // Bump the guard so a probe still in flight cannot land on a panel that has
  // been reopened with different values.
  state.proxyTestSeq++;
  $('settings-lang').value = state.lang;
  $('settings-refresh').value = String(state.refreshMs);
  $('settings-server-sync').value = String(state.serverSyncMs);
  $('settings-notify').checked = state.notifyNewMail;
  $('settings-images-banner').checked = state.autoLoadImages;
  $('settings-group-sender').checked = state.groupBySender;
  $('settings-thread-view').checked = state.threadView;
  $('settings-unified-inbox').checked = state.unifiedInbox;
  $('settings-proxy-enabled').checked = state.proxyEnabled;
  $('settings-proxy-type').value = state.proxyType;
  $('settings-proxy-host').value = state.proxyHost;
  $('settings-proxy-port').value = String(state.proxyPort);
  $('settings-proxy-username').value = state.proxyUsername;
  proxyPasswordClear = false;
  $('settings-proxy-password').value = '';
  $('settings-proxy-password').type = 'password';
  $('settings-proxy-error').hidden = true;
  renderProxyPwToggle();
  renderProxyPane();
  renderProxyAccounts();
  renderSettingsAccounts();
  renderSettingsLock();
  renderSettingsRemove();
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
  state.proxyEnabled = settings.proxyEnabled === true;
  state.proxyType = settings.proxyType === 'http' ? 'http' : 'socks5';
  state.proxyHost = settings.proxyHost || '';
  state.proxyPort = Number(settings.proxyPort) || 1080;
  state.proxyUsername = settings.proxyUsername || '';
  state.proxyPasswordSet = settings.proxyPasswordSet === true;
  renderSidebar();
  $('settings-refresh').value = String(state.refreshMs);
  // Settings are loaded before enterApp so the unified-inbox choice shapes the
  // default selection; re-render the list in case this ever runs after a view
  // is already mounted.
  if (state.sel && !state.loading) renderMessages();
  if (state.currentGroup) renderGroupView();
}

// ---------- remove account ----------

// Removal is destructive and irreversible, so the button stays clickable and
// reports the lock instead of being disabled: a disabled control would look
// like a bug, and the user could not tell why it cannot be used.
function requestRemoveAccount(id) {
  const acc = accountFor(id);
  if (!acc) return;
  if (acc.locked) {
    toast(t('toast.accountLockedRemove'), 'error');
    return;
  }
  removeAccountModal(acc, (purgeServer) => runRemoveAccount(acc, purgeServer));
}

// Written separately from confirmModal() on purpose: that helper escapes its
// body as plain text and runs onConfirm synchronously, neither of which suits
// a checkbox whose value decides whether the server is emptied.
function removeAccountModal(acc, onConfirm) {
  const root = $('modal-root');
  root.innerHTML = `
    <div class="modal-overlay">
      <div class="modal confirm" role="alertdialog" aria-modal="true" aria-labelledby="remove-title">
        <div class="modal-head">
          <h2 id="remove-title">${esc(t('settings.removeConfirmTitle', { email: acc.email }))}</h2>
          <button type="button" class="icon-btn" id="confirm-close" title="${esc(t('common.cancel'))}" aria-label="${esc(t('common.cancel'))}">${icon('x', 16)}</button>
        </div>
        <div class="modal-body">
          <p class="confirm-text">${esc(t('settings.removeConfirmBody'))}</p>
          <label class="check remove-server">
            <input type="checkbox" id="remove-server">
            <span>${esc(t('settings.removeServerLabel'))}</span>
          </label>
          <p class="confirm-text remove-server-hint" id="remove-server-hint" hidden>${esc(t('settings.removeServerHint'))}</p>
        </div>
        <div class="modal-foot">
          <button type="button" class="text-btn" id="confirm-cancel">${esc(t('common.cancel'))}</button>
          <button type="button" class="primary-btn danger" id="confirm-ok">${esc(t('settings.removeAccountBtn'))}</button>
        </div>
      </div>
    </div>`;
  root.hidden = false;
  const overlay = root.querySelector('.modal-overlay');
  const box = $('remove-server');
  const hint = $('remove-server-hint');
  box.addEventListener('change', () => { hint.hidden = !box.checked; });
  overlay.addEventListener('click', (ev) => {
    if (ev.target === overlay) closeModal();
  });
  $('confirm-close').addEventListener('click', closeModal);
  $('confirm-cancel').addEventListener('click', closeModal);
  $('confirm-ok').addEventListener('click', () => {
    const purgeServer = box.checked;
    closeModal();
    onConfirm(purgeServer);
  });
  $('confirm-cancel').focus();
}

// Not progressModal(): that one has no footer and only takes a count. This job
// also has to name the mailbox it is emptying and offer a way out.
function purgeProgressModal(onCancel) {
  const root = $('modal-root');
  root.innerHTML = `
    <div class="modal-overlay">
      <div class="modal confirm progress-modal" role="alertdialog" aria-modal="true" aria-labelledby="purge-title">
        <div class="modal-head"><h2 id="purge-title">${esc(t('settings.removeProgressTitle'))}</h2></div>
        <div class="modal-body">
          <p class="confirm-text" id="purge-mailbox"></p>
          <p class="confirm-text" id="purge-count"></p>
          <div class="progress-track"><div class="progress-fill" id="purge-fill"></div></div>
        </div>
        <div class="modal-foot">
          <button type="button" class="text-btn" id="purge-cancel">${esc(t('common.cancel'))}</button>
        </div>
      </div>
    </div>`;
  root.hidden = false;
  const mailbox = $('purge-mailbox');
  const count = $('purge-count');
  const fill = $('purge-fill');
  const btn = $('purge-cancel');
  btn.addEventListener('click', () => {
    btn.disabled = true;
    btn.textContent = t('settings.removeCancelling');
    onCancel();
  });
  return {
    set(snap) {
      mailbox.textContent = snap.mailbox
        ? t('settings.removeProgressMailbox', {
          name: snap.mailbox, index: snap.mailboxIndex, total: snap.mailboxTotal,
        })
        : '';
      count.textContent = t('settings.removeProgressCount', { done: snap.done, total: snap.total });
      fill.style.width = (snap.total ? Math.round((snap.done / snap.total) * 100) : 0) + '%';
    },
    close: closeModal,
  };
}

const PURGE_POLL_MS = 500;

async function runRemoveAccount(acc, purgeServer) {
  if (!purgeServer) {
    try {
      await api(`/api/accounts/${acc.id}`, { method: 'DELETE' });
    } catch (err) {
      removeAccountFailed(err);
      return;
    }
    toast(t('toast.accountRemoved'), 'success');
    await afterAccountRemoved(acc.id);
    return;
  }

  let snap;
  try {
    snap = await api(`/api/accounts/${acc.id}/purge`, { method: 'POST' });
  } catch (err) {
    removeAccountFailed(err);
    return;
  }

  // Esc must not close this dialog: the job on the server cannot be undone,
  // and only the Cancel button should stop it.
  state.bulkRunning = true;
  const progress = purgeProgressModal(async () => {
    try {
      await api(`/api/accounts/${acc.id}/purge`, { method: 'DELETE' });
    } catch { /* the poll below reports the outcome either way */ }
  });
  try {
    for (;;) {
      progress.set(snap);
      if (snap.state !== 'running') break;
      await new Promise((resolve) => setTimeout(resolve, PURGE_POLL_MS));
      try {
        snap = await api(`/api/accounts/${acc.id}/purge`);
      } catch (err) {
        // A restart kills the worker and leaves the account in place, so a
        // missing job is a failure — never a silent success.
        if (err.status === 404) snap = { state: 'failed', error: err.message };
        else throw err;
      }
    }
  } catch (err) {
    progress.close();
    state.bulkRunning = false;
    removeAccountFailed(err);
    return;
  }
  progress.close();
  state.bulkRunning = false;

  if (snap.state === 'done') {
    toast(t('toast.accountRemovedWithMail'), 'success');
    await afterAccountRemoved(acc.id);
    return;
  }
  if (snap.state === 'cancelled') toast(t('toast.removeCancelled'), 'error');
  else toast(t('toast.removeFailed', { error: snap.error || '' }), 'error');
}

function removeAccountFailed(err) {
  if (err.status === 409 && err.code === 'account_locked') {
    toast(t('toast.accountLockedRemove'), 'error');
    return;
  }
  if (err.status === 409 && err.code === 'purge_busy') {
    toast(t('toast.removeBusy'), 'error');
    return;
  }
  toast(t('toast.removeFailed', { error: err.message }), 'error');
}

// Drop every local trace of an account the server no longer has. Anything left
// behind would keep rows of a deleted account in the list or the reader.
async function afterAccountRemoved(id) {
  const mailboxIds = (state.mailboxes.get(id) || []).map((mb) => mb.id);
  const readsRemoved = [state.current, state.openMsg, state.currentThread]
    .some((m) => m && m.accountId === id);
  const groupRemoved = !!state.currentGroup;
  const selRemoved = !!state.sel && state.sel.accountId === id;

  state.accounts = state.accounts.filter((a) => a.id !== id);
  state.mailboxes.delete(id);
  state.expandedAccounts.delete(id);
  state.syncingAccounts.delete(id);
  for (const mbId of mailboxIds) state.olderState.delete(mbId);
  state.messages = state.messages.filter((m) => m.accountId !== id);
  state.threads = state.threads
    .map((th) => ({ ...th, messages: (th.messages || []).filter((m) => m.accountId !== id) }))
    .filter((th) => th.messages.length);
  state.threadMsgs = state.threadMsgs.filter((m) => m.accountId !== id);
  state.selected.clear();
  if (settingsDraft) {
    settingsDraft.accountNames.delete(id);
    settingsDraft.accountSignatures.delete(id);
    settingsDraft.accountLocks.delete(id);
    settingsDraft.accountProxies.delete(id);
  }
  if (readsRemoved || groupRemoved) closeReader();
  if (selRemoved) state.sel = null;
  if (isSearching()) await exitSearch(true);

  if (!state.accounts.length) {
    // Same empty state enterApp() handles; close the panel first so the setup
    // overlay is not drawn underneath it.
    closeSettings();
    $('app').hidden = true;
    showSetup({ first: true });
    return;
  }

  renderSettingsAccounts();
  renderSettingsLock();
  renderSettingsRemove();
  renderSettingsPassword();
  renderProxyAccounts();
  // Re-fetching everything is cheaper than reconciling the sidebar, the list
  // and the reader against a hand-patched selection.
  await enterApp();
}

