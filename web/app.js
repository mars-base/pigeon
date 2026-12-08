'use strict';

// ---------- helpers ----------

const $ = (id) => document.getElementById(id);
const TRIM_INPUT_TYPES = new Set(['text', 'email', 'password', 'search', 'url', 'tel']);

const EDGE_WS_CHARS = String.fromCodePoint(0x200b, 0x200c, 0x200d, 0xfeff);
const EDGE_WS = new RegExp(`^[\\s${EDGE_WS_CHARS}]+|[\\s${EDGE_WS_CHARS}]+$`, 'g');
const trimInput = (s) => String(s ?? '').replace(EDGE_WS, '');
const ESCAPES = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };
const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ESCAPES[c]);
const LIST_LIMIT = 100;
const DEFAULT_REFRESH_MS = 60000;
const REFRESH_OPTIONS = [0, 30000, 60000, 120000, 300000, 900000];
const SERVER_SYNC_OPTIONS = [0, 300000, 900000, 1800000, 3600000];
const SYNC_INFO_MS = 30000;

// ---------- i18n ----------

const I18N = {
  en: {
    'common.cancel': 'Cancel',
    'common.done': 'Done',
    'common.escHint': 'Press Esc to close',
    'common.colon': ': ',
    'common.listSep': ', ',
    'sidebar.accountsAria': 'Accounts and mailboxes',
    'sidebar.compose': 'Compose',
    'sidebar.menu': 'Menu',
    'sidebar.theme': 'Toggle theme',
    'sidebar.addAccount': 'Add account',
    'sidebar.settings': 'Settings',
    'sidebar.syncAccount': 'Sync this account',
    'sidebar.accountLocked': 'Locked — message deletion is disabled',
    'sidebar.emptyMailboxes': 'No mailboxes yet — click sync',
    'list.defaultTitle': 'Mail',
    'list.syncMailbox': 'Sync this mailbox',
    'list.syncInboxes': 'Sync all inboxes',
    'list.keysHint': '↑/↓ browse the list',
    'list.loadMore': 'Load more',
    'list.fetchingOlder': 'Fetching older mail…',
    'list.loadedOlder': 'Loaded {n} older messages',
    'list.noOlderLeft': 'No older mail found',
    'list.olderStale': 'Mailbox cache was rebuilt — click Load more again.',
    'list.emptyTitle': 'No messages',
    'list.emptyHint': 'Click the sync button in the top right to fetch mail',
    'list.failed': 'Failed to load',
    'list.moreFailed': 'Failed to load more: {error}',
    'list.counts': '{total} messages · {unread} unread',
    'list.starredCount': '{n} starred messages',
    'list.noStarred': 'No starred messages',
    'list.noStarredHint': 'Star any message and it will show up here.',
    'search.placeholder': 'Search all mail',
    'search.advanced': 'Advanced search',
    'search.from': 'From',
    'search.fromPh': 'Name or address',
    'search.subject': 'Subject',
    'search.since': 'From date',
    'search.until': 'To date',
    'search.body': 'Also search message body',
    'search.bodyHint': 'Body search only covers messages whose bodies are already cached and is slower on large mailboxes.',
    'search.submit': 'Search',
    'search.clear': 'Clear search',
    'search.enterHint': 'Enter',
    'search.title': 'Search results',
    'search.count': '{n} results loaded',
    'search.emptyTitle': 'No matches',
    'search.emptyHint': 'Try other keywords, or enable body search in advanced search.',
    'search.needQuery': 'Enter a keyword or set a filter',
    'search.failed': 'Search failed',
    'folder.inbox': 'Inbox',
    'folder.allInboxes': 'All inboxes',
    'folder.sent': 'Sent',
    'folder.drafts': 'Drafts',
    'folder.trash': 'Trash',
    'folder.junk': 'Junk',
    'folder.archive': 'Archive',
    'folder.all': 'All mail',
    'folder.starred': 'Starred',
    'folder.important': 'Important',
    'folder.ads': 'Advertising',
    'folder.promotions': 'Promotions',
    'folder.subscriptions': 'Subscriptions',
    'folder.virus': 'Virus mail',
    'folder.virusFolder': 'Virus folder',
    'msg.noSender': '(unknown sender)',
    'msg.noSubject': '(no subject)',
    'msg.attachment': 'Attachment',
    'msg.hasAttachment': 'Has attachments',
    'msg.star': 'Star',
    'msg.delete': 'Delete',
    'msg.deletePermanent': 'Delete permanently',
    'msg.deleteForeverConfirm': 'This message is already in Trash. Delete it permanently on the server? This cannot be undone.',
    'msg.noTrashConfirm': 'This account has no Trash folder, so the message can only be deleted permanently. Continue? This cannot be undone.',
    'list.select': 'Select messages',
    'bulk.selectAll': 'Select all',
    'bulk.selected': '{n} selected',
    'bulk.delete': 'Delete {n}',
    'bulk.deletePermanent': 'Delete {n} permanently',
    'bulk.progress': 'Deleting {done}/{total}…',
    'bulk.progressPermanent': 'Permanently deleting {done}/{total}…',
    'bulk.progressTitle': 'Deleting messages',
    'bulk.progressTitlePermanent': 'Permanently deleting messages',
    'bulk.confirmTitle': 'Delete {n} messages?',
    'bulk.confirmTrash': 'The {n} selected messages will be moved to Trash.',
    'bulk.confirmPermanent': 'The {n} selected messages will be permanently deleted on the server. This cannot be undone.',
    'bulk.confirmMixed': '{permanent} of the {n} selected messages are in Trash and will be permanently deleted; the other {rest} will be moved to Trash.',
    'bulk.deleted': 'Deleted {n} messages',
    'bulk.deletedPermanent': 'Permanently deleted {n} messages',
    'bulk.failed': '{n} messages could not be deleted: {error}',
    'bulk.archive': 'Archive {n}',
    'bulk.archiveProgress': 'Archiving {done}/{total}…',
    'bulk.archiveTitle': 'Archiving messages',
    'bulk.archived': 'Archived {n} messages',
    'bulk.archiveFailed': '{n} messages could not be archived: {error}',
    'reader.emptyTitle': 'Select a message',
    'reader.emptyHint': 'Open a message from the list to read it.',
    'reader.keysHint': '↑/↓ browse the list · Del deletes · Esc closes dialogs',
    'reader.frameTitle': 'Message body',
    'reader.backToList': 'Back to list',
    'reader.to': 'To: {to}',
    'reader.cc': 'Cc: {cc}',
    'reader.noBody': '(no body)',
    'reader.bodyError': 'Failed to fetch the body: {error}',
    'reader.imagesBlocked': 'Remote images are blocked for privacy',
    'reader.showImages': 'Show images',
    'reader.attachments': 'Attachments ({n})',
    'reader.download': 'Download',
    'reader.attachFailed': 'Attachment download failed',
    'reader.loading': 'Loading message…',
    'reader.loadFailed': 'Failed to load: {error}',
    'reader.reply': 'Reply',
    'reader.replyAll': 'Reply all',
    'reader.forward': 'Forward',
    'reader.forwardAsAttachment': 'Forward as attachment',
    'reader.archive': 'Archive',
    'reader.restore': 'Move back to Inbox',
    'reader.moveTo': 'Move to',
    'reader.movedTo': 'Moved to {mailbox}',
    'reader.noArchive': 'This account has no Archive mailbox',
    'compose.title': 'Reply',
    'compose.titleAll': 'Reply all',
    'compose.to': 'To',
    'compose.cc': 'Cc',
    'compose.ccPlaceholder': 'Optional, separate multiple addresses with commas or spaces',
    'compose.addCc': 'Add Cc',
    'compose.removeCc': 'Remove Cc',
    'compose.ccExtraPlaceholder': 'Enter another Cc email address',
    'compose.subject': 'Subject',
    'compose.body': 'Message',
    'compose.send': 'Send',
    'compose.sending': 'Sending…',
    'compose.sent': 'Reply sent',
    'compose.sendFailed': 'Failed to send: {error}',
    'compose.saveDraft': 'Save draft',
    'compose.savingDraft': 'Saving…',
    'compose.draftSaved': 'Draft saved',
    'compose.draftFailed': 'Failed to save draft: {error}',
    'compose.noDrafts': 'This account has no Drafts mailbox',
    'compose.editTitle': 'Edit draft',
    'compose.forwardTitle': 'Forward',
    'compose.forwardHeader': '---------- Forwarded message ----------',
    'compose.forwardedDate': 'Date',
    'compose.rawFailed': 'Could not fetch the original message: {error}',
    'compose.attachRestoreFailed': 'Could not restore attachment {name}',
    'reader.editDraft': 'Continue editing',
    'compose.noRecipient': 'Enter a recipient email address',
    'compose.quoteMarker': 'On {date}, {from} wrote:',
    'compose.quoteTruncated': '… (truncated)',
    'compose.bold': 'Bold',
    'compose.italic': 'Italic',
    'compose.underline': 'Underline',
    'compose.bulletList': 'Bulleted list',
    'compose.numberedList': 'Numbered list',
    'compose.link': 'Insert link',
    'compose.clearFormat': 'Clear formatting',
    'compose.linkPrompt': 'Link URL',
    'compose.attach': 'Attach',
    'compose.removeAttach': 'Remove attachment',
    'compose.attachSummary': '{n} attached · {size} / 25 MB',
    'compose.attachTooLarge': 'Attachments cannot exceed 25 MB total',
    'compose.attachReadFailed': 'Failed to read attachment: {name}',
    'newMail.title': 'New message',
    'newMail.from': 'From',
    'newMail.toPlaceholder': 'Separate multiple addresses with commas or spaces',
    'newMail.showBcc': 'Bcc',
    'newMail.bcc': 'Bcc',
    'newMail.bccPlaceholder': 'Optional, hidden from other recipients',
    'newMail.addBcc': 'Add Bcc',
    'newMail.removeBcc': 'Remove Bcc',
    'newMail.bccExtraPlaceholder': 'Enter another Bcc email address',
    'newMail.subjectPlaceholder': 'Subject',
    'newMail.bodyPlaceholder': 'Write your message…',
    'newMail.sent': 'Message sent',
    'newMail.noRecipient': 'Enter at least one recipient (To, Cc, or Bcc)',
    'newMail.noAccount': 'Sign in to an account first',
    'sync.syncing': 'Syncing…',
    'sync.lastAt': 'Last synced {ago}',
    'sync.never': 'Never synced',
    'sync.lastAtTitle': 'Last synced: {time}',
    'time.never': 'never',
    'time.justNow': 'just now',
    'time.minutesAgo': '{n} min ago',
    'time.hoursAgo': '{n} h ago',
    'time.daysAgo': '{n} d ago',
    'toast.syncDone': 'Synced{detail}',
    'toast.syncFailed': 'Sync failed: {error}',
    'toast.newMail': 'Received {n} new messages',
    'toast.newMailAccount': 'Received {n} new messages — {account}',
    'toast.refreshFailed': 'Failed to refresh mailboxes: {error}',
    'toast.starFailed': 'Action failed: {error}',
    'toast.deleted': 'Moved to Trash',
    'toast.deletedPermanent': 'Message deleted permanently',
    'toast.deleteFailed': 'Delete failed: {error}',
    'toast.moveFailed': 'Move failed: {error}',
    'toast.accountLocked': 'This account is locked — unlock it to delete mail',
    'toast.selectFirst': 'Select a mailbox first',
    'toast.accountAdded': 'Account added — click sync to fetch mail',
    'toast.loggedIn': 'Signed in as {email}',
    'toast.listLoadFailed': 'Failed to load messages: {error}',
    'parts.mailboxes': '{n} mailboxes',
    'parts.newMessages': '{n} new messages',
    'parts.total': '{n} total',
    'error.network': 'Cannot reach the Pigeon service',
    'error.authRequired': 'A valid API token is required',
    'auth.invalidToken': 'Invalid token, please retry',
    'auth.connectFailed': 'Connection failed',
    'auth.intro': 'Remote access requires an API token. Create one on the server with <code>pigeon token create</code>, or use the initial token from the startup log.',
    'auth.connect': 'Connect',
    'setup.title': 'Sign in to your mailbox',
    'setup.intro': 'Pigeon automatically adapts to the email account you enter.',
    'setup.email': 'Email address',
    'setup.password': 'App password',
    'setup.passwordPh': 'Provider authorization code or app password',
    'setup.advanced': 'Server settings (skip if detected automatically)',
    'setup.imapServer': 'IMAP server',
    'setup.smtpServer': 'SMTP server',
    'setup.imapSecurity': 'IMAP encryption',
    'setup.smtpSecurity': 'SMTP encryption',
    'setup.security.none': 'No encryption',
    'setup.displayName': 'Display name (optional)',
    'setup.displayNamePh': 'Defaults to the email name before @',
    'setup.username': 'Login username (optional)',
    'setup.usernamePh': 'Defaults to the email address',
    'setup.submit': 'Sign in',
    'setup.showPassword': 'Show password',
    'setup.hidePassword': 'Hide password',
    'setup.emailRequired': 'Enter a valid email address',
    'setup.passwordRequired': 'Enter your app password',
    'setup.detectFailed': 'Could not auto-detect the provider — fill in the server settings below.',
    'setup.detectFailedManual': 'Could not detect this provider — fill in the IMAP / SMTP servers under server settings.',
    'setup.detecting': 'Detecting provider…',
    'setup.detected': 'Detected: {provider}',
    'setup.providerFallback': 'your provider',
    'setup.guess': 'Unknown provider{provider} — guessed common settings. Check the server settings below.',
    'setup.providerParen': ' ({provider})',
    'setup.helpLink': 'App password / help',
    'setup.busyDetect': 'Detecting…',
    'setup.busyConnect': 'Connecting…',
    'setup.busySync': 'Syncing mail…',
    'setup.busy': 'Working…',
    'setup.loginFailed': 'Sign-in failed: {error}',
    'setup.webmailOpened': 'Opened {link} in a new tab',
    'setup.webmailNeeded': 'Need an app password? Open {link}',
    'webmail.hintNetease': ' — after signing in, click “Settings → IMAP/SMTP”, enable the service and generate the authorization code (NetEase calls it an “app password”), then copy it into the Pigeon password field above.',
    'webmail.hintQQ': ' — QQ Mail requires an authorization code as the password (your QQ login password will not work). After signing in, go to “Account → Account and Security → Security Settings → POP3/IMAP/SMTP/Exchange/CardDAV Service”, click “Generate authorization code” to create a dedicated login password, then paste it into the Pigeon password field above.',
    'setup.corpHint': 'NetEase Corp Mail requires a client-specific password (not your regular login password). In CORP webmail, open “Security → client-special-password” to generate one, then enter it above.',
    'setup.gmailHint': 'Gmail requires an app password (16 characters shown as 4 groups of 4 with spaces in between; the spaces are optional when pasting). If your passkey is on an iPhone, or {twofa} is already enabled, open {link} in Chrome on your phone to create one, then paste it into the Pigeon password field above. Google Authenticator is the recommended way to set up {twofa}: add it from Security and sign-in in the account management page of YouTube or any Google app, then in Authenticator tap + and enter the setup key.',
    'setup.gmailLink': 'Google App Passwords',
    'setup.gmail2faLink': '2-Step Verification',
    'setup.gmailFailTitle': 'Gmail sign-in failed.',
    'setup.gmailFail2fa': 'Turn on {twofa} if it is not enabled yet.',
    'setup.gmailFailAppPw': 'Create a 16-character app password here and copy it: {link}.',
    'setup.gmailFailUse': 'Sign in again with that app password — your normal Google login password does not work for IMAP/SMTP.',
    'setup.gmailFailMore': 'Still failing? Make sure IMAP is enabled in Gmail settings (Settings → Forwarding and POP/IMAP), and check the {docs}.',
    'setup.gmailFailDocs': 'Gmail setup guide',
    'setup.gmailFailDetail': 'Server response: {error}',
    'setup.copyLink': 'Copy link',
    'setup.copied': 'Link copied',
    'setup.copyFailed': 'Copy failed',
    'webmail.netease': 'NetEase Mail',
    'webmail.qq': 'QQ Mail',
    'webmail.foxmail': 'Foxmail',
    'webmail.link': '{name} webmail',
    'settings.title': 'Settings',
    'settings.language': 'Display language',
    'settings.languageHint': 'Saved on the server and shared by every browser that connects.',
    'settings.sync': 'Sync frequency',
    'settings.syncHint': 'How often mailboxes sync while the page is open. Saved on the server.',
    'settings.sync30s': 'Every 30 seconds',
    'settings.sync1m': 'Every minute',
    'settings.sync2m': 'Every 2 minutes',
    'settings.sync5m': 'Every 5 minutes',
    'settings.sync15m': 'Every 15 minutes',
    'settings.syncOff': 'Off',
    'settings.serverSync': 'Background sync (server)',
    'settings.serverSyncHint': 'Syncs every account’s inbox on the server even when no browser is open. User actions always take priority; a turn is skipped while the mailer is busy.',
    'settings.serverSyncOff': 'Off',
    'settings.serverSync5m': 'Every 5 minutes',
    'settings.serverSync15m': 'Every 15 minutes',
    'settings.serverSync30m': 'Every 30 minutes',
    'settings.serverSync1h': 'Every hour',
    'settings.notify': 'New-mail notifications',
    'settings.notifyHint': 'Show a browser notification when a sync brings new mail. The page must stay open (a background tab is fine). Requires notification permission.',
    'settings.notifyDenied': 'Notification permission is unavailable or denied. Allow notifications for this site in the browser settings first.',
    'notify.title': 'New mail',
    'notify.body': '{account}: {n} new messages',
    'settings.imagesBanner': 'Load remote images automatically',
    'settings.imagesHint': 'When on, remote images load automatically when a message opens. When off, they are blocked and a banner with a Show images button appears above the message.',
    'settings.groupBySender': 'Group messages by sender',
    'settings.groupBySenderHint': 'Collapse the message list into one row per sender. Click a row to see that sender’s messages and expand them in place.',
    'settings.threadView': 'Conversation view',
    'settings.threadViewHint': 'Group replies into one row per conversation in plain mailbox lists. Search, starred and the unified inbox stay flat.',
    'settings.unifiedInbox': 'Unified inbox',
    'settings.unifiedInboxHint': 'Show an “All inboxes” entry that merges every account’s inbox, newest first.',
    'settings.tabGeneral': 'General',
    'settings.tabReading': 'Reading',
    'settings.tabAccounts': 'Accounts',
    'settings.tabLock': 'Lock',
    'settings.tabSecurity': 'Security',
    'settings.accountsHint': 'Display names appear in the sidebar and as the sender name of outgoing mail. Signatures are appended to new messages and replies. Changes are saved when you click Done.',
    'settings.signaturePlaceholder': 'Signature (optional, appears in new messages and replies)',
    'settings.nameSaveFailed': 'Could not save the display name',
    'settings.signatureSaveFailed': 'Could not save the signature: {error}',
    'settings.saveFailed': 'Could not save settings: {error}',
    'settings.lockHint': 'Locked accounts cannot delete messages, and the account itself cannot be removed. Changes are saved when you click Done.',
    'settings.lockLoopbackOnly': 'Locking is only available when the web UI is opened from the machine running Pigeon (127.0.0.1).',
    'settings.lockEnabled': 'Locked {email}',
    'settings.lockDisabled': 'Unlocked {email}',
    'settings.lockFailed': 'Could not update the lock: {error}',
    'settings.passwordAccount': 'Account',
    'settings.passwordHint': 'Enter the new app password for the selected account, then press Done to save it. A sync runs right after saving to verify it.',
    'settings.passwordLabel': 'New app password',
    'settings.passwordSaved': 'Password updated',
    'settings.passwordSaveFailed': 'Could not update the password: {error}',
    'settings.signOut': 'Sign out this browser',
    'settings.signOutHint': 'Clears the sign-in cookie for this browser only.',
    'group.count': '{n} messages',
    'group.countUnread': '{n} messages · {unread} unread',
    'group.back': 'Back',
  },
  zh: {
    'common.cancel': '取消',
    'common.done': '完成',
    'common.escHint': '按 Esc 关闭',
    'common.colon': '：',
    'common.listSep': '，',
    'sidebar.accountsAria': '账号与邮箱',
    'sidebar.compose': '写信',
    'sidebar.menu': '菜单',
    'sidebar.theme': '切换主题',
    'sidebar.addAccount': '添加账号',
    'sidebar.settings': '设置',
    'sidebar.syncAccount': '同步此账号',
    'sidebar.accountLocked': '已锁定——禁止删除邮件',
    'sidebar.emptyMailboxes': '暂无邮箱，点击同步',
    'list.defaultTitle': '邮件',
    'list.syncMailbox': '同步当前邮箱',
    'list.syncInboxes': '同步所有收件箱',
    'list.keysHint': '↑/↓ 浏览邮件列表',
    'list.loadMore': '加载更多',
    'list.fetchingOlder': '正在拉取更早邮件…',
    'list.loadedOlder': '已加载 {n} 封更早邮件',
    'list.noOlderLeft': '没有更早的邮件了',
    'list.olderStale': '邮箱缓存已重建，请再次点击加载更多。',
    'list.emptyTitle': '没有邮件',
    'list.emptyHint': '点击右上角同步按钮拉取最新邮件',
    'list.failed': '加载失败',
    'list.moreFailed': '加载更多失败：{error}',
    'list.counts': '{total} 封 · {unread} 封未读',
    'list.starredCount': '{n} 封星标邮件',
    'list.noStarred': '没有星标邮件',
    'list.noStarredHint': '在任意邮件上点星标，就会出现在这里。',
    'search.placeholder': '搜索所有邮件',
    'search.advanced': '高级搜索',
    'search.from': '发件人',
    'search.fromPh': '姓名或地址',
    'search.subject': '主题',
    'search.since': '起始日期',
    'search.until': '截止日期',
    'search.body': '同时搜索正文',
    'search.bodyHint': '正文搜索仅覆盖已缓存正文的邮件，邮箱较大时会明显变慢。',
    'search.submit': '搜索',
    'search.clear': '清除搜索',
    'search.enterHint': '回车',
    'search.title': '搜索结果',
    'search.count': '已加载 {n} 条结果',
    'search.emptyTitle': '没有匹配的邮件',
    'search.emptyHint': '换个关键词，或在高级搜索中开启正文搜索。',
    'search.needQuery': '请输入关键词或设置筛选条件',
    'search.failed': '搜索失败',
    'folder.inbox': '收件箱',
    'folder.allInboxes': '所有收件箱',
    'folder.sent': '已发送',
    'folder.drafts': '草稿箱',
    'folder.trash': '已删除',
    'folder.junk': '垃圾邮件',
    'folder.archive': '归档',
    'folder.all': '所有邮件',
    'folder.starred': '星标',
    'folder.important': '重要',
    'folder.ads': '广告邮件',
    'folder.promotions': '推广邮件',
    'folder.subscriptions': '订阅邮件',
    'folder.virus': '病毒邮件',
    'folder.virusFolder': '病毒文件夹',
    'msg.noSender': '(未知发件人)',
    'msg.noSubject': '(无主题)',
    'msg.attachment': '附件',
    'msg.hasAttachment': '含附件',
    'msg.star': '星标',
    'msg.delete': '删除',
    'msg.deletePermanent': '永久删除',
    'msg.deleteForeverConfirm': '这封邮件已在回收站中，将从服务器上永久删除，且无法恢复。确定继续？',
    'msg.noTrashConfirm': '该账号没有回收站文件夹，只能永久删除这封邮件，且无法恢复。确定继续？',
    'list.select': '选择邮件',
    'bulk.selectAll': '全选',
    'bulk.selected': '已选 {n} 封',
    'bulk.delete': '删除 {n} 封',
    'bulk.deletePermanent': '永久删除 {n} 封',
    'bulk.progress': '正在删除 {done}/{total}…',
    'bulk.progressPermanent': '正在永久删除 {done}/{total}…',
    'bulk.progressTitle': '正在删除邮件',
    'bulk.progressTitlePermanent': '正在永久删除邮件',
    'bulk.confirmTitle': '删除 {n} 封邮件？',
    'bulk.confirmTrash': '选中的 {n} 封邮件将移入回收站。',
    'bulk.confirmPermanent': '选中的 {n} 封邮件将在服务器上永久删除，且无法恢复。确定继续？',
    'bulk.confirmMixed': '选中的 {n} 封邮件中有 {permanent} 封位于回收站，将被永久删除；其余 {rest} 封将移入回收站。',
    'bulk.deleted': '已删除 {n} 封邮件',
    'bulk.deletedPermanent': '已永久删除 {n} 封邮件',
    'bulk.failed': '{n} 封删除失败：{error}',
    'bulk.archive': '归档 {n} 封',
    'bulk.archiveProgress': '正在归档 {done}/{total}…',
    'bulk.archiveTitle': '正在归档邮件',
    'bulk.archived': '已归档 {n} 封邮件',
    'bulk.archiveFailed': '{n} 封归档失败：{error}',
    'reader.emptyTitle': '选择一封邮件',
    'reader.emptyHint': '从左侧列表中打开邮件阅读。',
    'reader.keysHint': '↑/↓ 浏览邮件列表 · Delete 删除 · Esc 关闭弹框',
    'reader.frameTitle': '邮件正文',
    'reader.backToList': '返回列表',
    'reader.to': '收件人：{to}',
    'reader.cc': '抄送：{cc}',
    'reader.noBody': '(无正文)',
    'reader.bodyError': '正文获取失败：{error}',
    'reader.imagesBlocked': '为保护隐私，远程图片已拦截',
    'reader.showImages': '显示图片',
    'reader.attachments': '附件（{n}）',
    'reader.download': '下载',
    'reader.attachFailed': '附件下载失败',
    'reader.loading': '正在加载邮件…',
    'reader.loadFailed': '加载失败：{error}',
    'reader.reply': '回复',
    'reader.replyAll': '回复全部',
    'reader.forward': '转发',
    'reader.forwardAsAttachment': '作为附件转发',
    'reader.archive': '归档',
    'reader.restore': '还原到收件箱',
    'reader.moveTo': '移动到',
    'reader.movedTo': '已移动到{mailbox}',
    'reader.noArchive': '该账号没有归档文件夹',
    'compose.title': '回复邮件',
    'compose.titleAll': '回复全部',
    'compose.to': '收件人',
    'compose.cc': '抄送',
    'compose.ccPlaceholder': '选填，多个地址可用逗号或空格分隔',
    'compose.addCc': '可追加 Cc',
    'compose.removeCc': '移除抄送',
    'compose.ccExtraPlaceholder': '输入要追加的抄送邮箱地址',
    'compose.subject': '主题',
    'compose.body': '正文',
    'compose.send': '发送',
    'compose.sending': '发送中…',
    'compose.sent': '回复已发送',
    'compose.sendFailed': '发送失败：{error}',
    'compose.saveDraft': '保存草稿',
    'compose.savingDraft': '保存中…',
    'compose.draftSaved': '草稿已保存',
    'compose.draftFailed': '保存草稿失败：{error}',
    'compose.noDrafts': '该账号没有草稿箱',
    'compose.editTitle': '编辑草稿',
    'compose.forwardTitle': '转发',
    'compose.forwardHeader': '---------- 转发的邮件 ----------',
    'compose.forwardedDate': '日期',
    'compose.rawFailed': '获取原始邮件失败：{error}',
    'compose.attachRestoreFailed': '无法恢复附件 {name}',
    'reader.editDraft': '继续编辑',
    'compose.noRecipient': '请填写收件人邮箱地址',
    'compose.quoteMarker': '在 {date}，{from} 写道：',
    'compose.quoteTruncated': '……（已截断）',
    'compose.bold': '粗体',
    'compose.italic': '斜体',
    'compose.underline': '下划线',
    'compose.bulletList': '无序列表',
    'compose.numberedList': '有序列表',
    'compose.link': '插入链接',
    'compose.clearFormat': '清除格式',
    'compose.linkPrompt': '链接地址',
    'compose.attach': '添加附件',
    'compose.removeAttach': '移除附件',
    'compose.attachSummary': '已添加 {n} 个附件 · {size} / 25 MB',
    'compose.attachTooLarge': '附件总大小不能超过 25 MB',
    'compose.attachReadFailed': '读取附件失败：{name}',
    'newMail.title': '写信',
    'newMail.from': '发件人',
    'newMail.toPlaceholder': '多个地址可用逗号或空格分隔',
    'newMail.showBcc': '密送',
    'newMail.bcc': '密送',
    'newMail.bccPlaceholder': '选填，对其他收件人隐藏',
    'newMail.addBcc': '可追加 Bcc',
    'newMail.removeBcc': '移除密送',
    'newMail.bccExtraPlaceholder': '输入要追加的密送邮箱地址',
    'newMail.subjectPlaceholder': '请输入邮件主题',
    'newMail.bodyPlaceholder': '请输入邮件正文…',
    'newMail.sent': '邮件已发送',
    'newMail.noRecipient': '请至少填写一位收件人（收件人、抄送或密送）',
    'newMail.noAccount': '请先登录一个邮箱账号',
    'sync.syncing': '同步中…',
    'sync.lastAt': '上次同步 {ago}',
    'sync.never': '尚未同步',
    'sync.lastAtTitle': '上次同步：{time}',
    'time.never': '从未',
    'time.justNow': '刚刚',
    'time.minutesAgo': '{n} 分钟前',
    'time.hoursAgo': '{n} 小时前',
    'time.daysAgo': '{n} 天前',
    'toast.syncDone': '同步完成{detail}',
    'toast.syncFailed': '同步失败：{error}',
    'toast.newMail': '收到 {n} 封新邮件',
    'toast.newMailAccount': '收到 {n} 封新邮件（{account}）',
    'toast.refreshFailed': '刷新邮箱列表失败：{error}',
    'toast.starFailed': '操作失败：{error}',
    'toast.deleted': '已移入回收站',
    'toast.deletedPermanent': '邮件已永久删除',
    'toast.deleteFailed': '删除失败：{error}',
    'toast.moveFailed': '移动失败：{error}',
    'toast.accountLocked': '该账号已锁定，解锁后才能删除邮件',
    'toast.selectFirst': '请先选择一个邮箱',
    'toast.accountAdded': '账号已添加，点击同步按钮获取邮件',
    'toast.loggedIn': '已登录 {email}',
    'toast.listLoadFailed': '加载邮件列表失败：{error}',
    'parts.mailboxes': '{n} 个邮箱',
    'parts.newMessages': '{n} 封新邮件',
    'parts.total': '共 {n} 封',
    'error.network': '无法连接到 Pigeon 服务',
    'error.authRequired': '需要有效的 API Token 才能访问',
    'auth.invalidToken': 'Token 无效，请重试',
    'auth.connectFailed': '连接失败',
    'auth.intro': '远程访问需要 API Token。可在服务器上运行 <code>pigeon token create</code> 生成，或从启动日志中获取初始 Token。',
    'auth.connect': '连接',
    'setup.title': '登录邮箱',
    'setup.intro': 'Pigeon 会自动适配你输入的邮箱账号。',
    'setup.email': '邮箱地址',
    'setup.password': '专属密码',
    'setup.passwordPh': '服务商授权码或应用专用密码',
    'setup.advanced': '服务器设置（自动识别可忽略）',
    'setup.imapServer': 'IMAP 服务器',
    'setup.smtpServer': 'SMTP 服务器',
    'setup.imapSecurity': 'IMAP 加密方式',
    'setup.smtpSecurity': 'SMTP 加密方式',
    'setup.security.none': '无加密',
    'setup.displayName': '显示名称（可选）',
    'setup.displayNamePh': '默认使用邮箱 @ 前的名称',
    'setup.username': '登录用户名（可选）',
    'setup.usernamePh': '默认使用邮箱地址',
    'setup.submit': '登录',
    'setup.showPassword': '显示密码',
    'setup.hidePassword': '隐藏密码',
    'setup.emailRequired': '请输入有效的邮箱地址',
    'setup.passwordRequired': '请输入专属密码（授权码或应用专用密码）',
    'setup.detectFailed': '未能自动识别服务商，可在下方“服务器设置”中手动填写',
    'setup.detectFailedManual': '无法自动识别此邮箱的服务商，请在“服务器设置”中手动填写 IMAP / SMTP 地址',
    'setup.detecting': '正在识别服务商…',
    'setup.detected': '已识别：{provider}',
    'setup.providerFallback': '服务商',
    'setup.guess': '未收录该服务商{provider}，已按常见配置推测，请检查服务器设置',
    'setup.providerParen': '（{provider}）',
    'setup.helpLink': '获取授权码 / 帮助',
    'setup.busyDetect': '识别服务商…',
    'setup.busyConnect': '连接邮箱…',
    'setup.busySync': '正在同步邮件…',
    'setup.busy': '处理中…',
    'setup.loginFailed': '登录失败：{error}',
    'setup.webmailOpened': '已在新标签页打开 {link}',
    'setup.webmailNeeded': '需要授权码？打开 {link}',
    'webmail.hintNetease': '：登录后点击右上角「设置 → IMAP/SMTP」，启用该服务并按提示生成授权码（网易称「专用密码」），复制后粘贴到上方的 Pigeon 密码框。',
    'webmail.hintQQ': '：QQ 邮箱必须用授权码作为密码（QQ 登录密码无效）。登录后依次进入「账号 → account and security（账号与安全）→ 安全设置 → POP3/IMAP/SMTP/Exchange/CardDAV 服务」，点击「生成授权码」创建专属登录密码，复制后粘贴到上方的 Pigeon 密码框。',
    'setup.corpHint': 'CORP 邮箱需输入客户端专用密码（非普通登录密码）。请在 CORP 网页邮箱中进入「Security → client-special-password」生成专属密码后填入上方密码框。',
    'setup.gmailHint': 'Gmail 需使用应用专用密码（16 位字符，显示为 4 组 4 位、中间带空格，粘贴时带不带空格均可）。如果你的通行密钥在 iPhone 上，或已经开启了{twofa}，最好在手机上用 Chrome 打开 {link} 创建，然后复制到上方的 Pigeon 密码框。开启{twofa}推荐使用 Google Authenticator：在 YouTube 等 Google App 的账号管理页面进入「安全性与登录」（Security and sign-in）添加，然后在 Authenticator 中点 + 号输入密钥即可。',
    'setup.gmailLink': 'Google 应用专用密码',
    'setup.gmail2faLink': '两步验证',
    'setup.gmailFailTitle': 'Gmail 登录失败。',
    'setup.gmailFail2fa': '如果还没开启，先开启{twofa}。',
    'setup.gmailFailAppPw': '在这里创建 16 位应用专用密码并复制：{link}。',
    'setup.gmailFailUse': '用这串应用专用密码重新登录——Google 账号登录密码不能用于 IMAP/SMTP。',
    'setup.gmailFailMore': '仍然失败？确认 Gmail 设置中已启用 IMAP（设置 → 转发和 POP/IMAP），并查看{docs}。',
    'setup.gmailFailDocs': 'Gmail 设置指南',
    'setup.gmailFailDetail': '服务器返回：{error}',
    'setup.copyLink': '复制链接',
    'setup.copied': '链接已复制',
    'setup.copyFailed': '复制失败',
    'webmail.netease': '网易邮箱',
    'webmail.qq': 'QQ 邮箱',
    'webmail.foxmail': 'Foxmail 邮箱',
    'webmail.link': '{name}网页版',
    'settings.title': '设置',
    'settings.language': '显示语言',
    'settings.languageHint': '保存于服务端数据库，所有连接的浏览器共用。',
    'settings.sync': '同步频率',
    'settings.syncHint': '页面打开期间自动同步邮箱的频率，保存于服务端数据库。',
    'settings.sync30s': '每 30 秒',
    'settings.sync1m': '每分钟',
    'settings.sync2m': '每 2 分钟',
    'settings.sync5m': '每 5 分钟',
    'settings.sync15m': '每 15 分钟',
    'settings.syncOff': '关闭',
    'settings.serverSync': '后台同步（服务端）',
    'settings.serverSyncHint': '即使没有打开浏览器，服务端也会定时同步各账号收件箱。用户操作始终优先，服务端忙碌时跳过本轮。',
    'settings.serverSyncOff': '关闭',
    'settings.serverSync5m': '每 5 分钟',
    'settings.serverSync15m': '每 15 分钟',
    'settings.serverSync30m': '每 30 分钟',
    'settings.serverSync1h': '每小时',
    'settings.notify': '新邮件通知',
    'settings.notifyHint': '同步收到新邮件时弹出浏览器通知。页面需保持打开（后台标签页即可），并允许本站通知。',
    'settings.notifyDenied': '通知权限不可用或被拒绝，请先在浏览器设置中允许本站通知。',
    'notify.title': '新邮件',
    'notify.body': '{account}：{n} 封新邮件',
    'settings.imagesBanner': '自动加载远程图片',
    'settings.imagesHint': '开启后打开邮件会自动加载远程图片；关闭时拦截远程图片，并在正文顶部显示带「显示图片」按钮的提示条。',
    'settings.groupBySender': '按发件人聚合邮件',
    'settings.groupBySenderHint': '将邮件列表折叠为每个发件人一行。点击一行查看该发件人的邮件，并可在原处展开阅读。',
    'settings.threadView': '会话视图',
    'settings.threadViewHint': '在普通邮箱列表里把同一会话的回复合并成一行。搜索、星标和统一收件箱保持平铺。',
    'settings.unifiedInbox': '统一收件箱',
    'settings.unifiedInboxHint': '在侧边栏显示「所有收件箱」，把各账号的收件箱按时间倒序合并显示。',
    'settings.tabGeneral': '常规',
    'settings.tabReading': '阅读',
    'settings.tabAccounts': '账号',
    'settings.tabLock': '锁定',
    'settings.tabSecurity': '安全',
    'settings.accountsHint': '显示名称用于侧栏与发信时的发件人名称，签名会自动添加到新邮件和回复末尾。点击「完成」时保存。',
    'settings.signaturePlaceholder': '签名（选填，会自动添加到新邮件和回复）',
    'settings.nameSaveFailed': '保存显示名称失败',
    'settings.signatureSaveFailed': '保存签名失败：{error}',
    'settings.saveFailed': '保存设置失败：{error}',
    'settings.lockHint': '锁定的账号不能删除邮件，账号本身也不能被移除。点击「完成」时保存。',
    'settings.lockLoopbackOnly': '仅当从运行 Pigeon 的本机（127.0.0.1）打开 Web UI 时才能修改锁定状态。',
    'settings.lockEnabled': '已锁定 {email}',
    'settings.lockDisabled': '已解除锁定 {email}',
    'settings.lockFailed': '更新锁定状态失败：{error}',
    'settings.passwordAccount': '账号',
    'settings.passwordHint': '输入所选账号的新密码（或客户端授权密码），点「完成」保存后会自动同步一次以验证。',
    'settings.passwordLabel': '新密码',
    'settings.passwordSaved': '密码已更新',
    'settings.passwordSaveFailed': '更新密码失败：{error}',
    'settings.signOut': '退出此浏览器登录',
    'settings.signOutHint': '仅清除此浏览器的登录 Cookie。',
    'group.count': '{n} 封邮件',
    'group.countUnread': '{n} 封邮件 · {unread} 封未读',
    'group.back': '返回',
  },
};

function t(key, vars) {
  let s = (I18N[state.lang] && I18N[state.lang][key]) || I18N.en[key] || key;
  if (vars) {
    for (const k of Object.keys(vars)) s = s.split(`{${k}}`).join(String(vars[k]));
  }
  return s;
}

// ---------- icons ----------

const ICON_PATHS = {
  mail: '<rect x="2" y="4" width="20" height="16" rx="2"/><path d="m22 7-8.97 5.7a1.94 1.94 0 0 1-2.06 0L2 7"/>',
  inbox: '<polyline points="22 12 16 12 14 15 10 15 8 12 2 12"/><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/>',
  send: '<path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/>',
  reply: '<polyline points="9 17 4 12 9 7"/><path d="M20 18v-2a4 4 0 0 0-4-4H4"/>',
  replyAll: '<polyline points="7 17 2 12 7 7"/><polyline points="12 17 7 12 12 7"/><path d="M22 18v-2a4 4 0 0 0-4-4H7"/>',
  forward: '<polyline points="15 17 20 12 15 7"/><path d="M4 18v-2a4 4 0 0 1 4-4h12"/>',
  archive: '<rect width="20" height="5" x="2" y="3" rx="1"/><path d="M4 8v11a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8"/><path d="M10 12h4"/>',
  undo: '<path d="M9 14 4 9l5-5"/><path d="M4 9h10.5a5.5 5.5 0 0 1 5.5 5.5a5.5 5.5 0 0 1-5.5 5.5H11"/>',
  file: '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>',
  trash: '<path d="M3 6h18"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/>',
  alert: '<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
  folder: '<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>',
  refresh: '<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/>',
  chevron: '<path d="m6 9 6 6 6-6"/>',
  star: '<path d="M11.525 2.295a.53.53 0 0 1 .95 0l2.31 4.679a2.123 2.123 0 0 0 1.595 1.16l5.166.756a.53.53 0 0 1 .294.904l-3.736 3.638a2.123 2.123 0 0 0-.611 1.878l.882 5.14a.53.53 0 0 1-.771.56l-4.618-2.428a2.122 2.122 0 0 0-1.973 0L6.396 21.01a.53.53 0 0 1-.77-.56l.881-5.139a2.122 2.122 0 0 0-.611-1.879L2.16 9.795a.53.53 0 0 1 .294-.906l5.165-.755a2.122 2.122 0 0 0 1.597-1.16z"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/>',
  moon: '<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/>',
  menu: '<line x1="4" x2="20" y1="6" y2="6"/><line x1="4" x2="20" y1="12" y2="12"/><line x1="4" x2="20" y1="18" y2="18"/>',
  back: '<path d="m15 18-6-6 6-6"/>',
  paperclip: '<path d="m21.44 11.05-9.19 9.19a6 6 0 0 1-8.49-8.49l8.57-8.57A4 4 0 1 1 18 8.84l-8.59 8.57a2 2 0 0 1-2.83-2.83l8.49-8.48"/>',
  download: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" x2="12" y1="15" y2="3"/>',
  shield: '<path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/>',
  eye: '<path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/>',
  eyeOff: '<path d="M10.733 5.076a10.744 10.744 0 0 1 11.205 6.575 1 1 0 0 1 0 .696 10.747 10.747 0 0 1-1.444 2.49"/><path d="M14.084 14.158a3 3 0 0 1-4.242-4.242"/><path d="M17.479 17.499a10.75 10.75 0 0 1-15.417-5.151 1 1 0 0 1 0-.696 10.75 10.75 0 0 1 4.446-5.143"/><path d="m2 2 20 20"/>',
  copy: '<rect x="8" y="8" width="14" height="14" rx="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>',
  check: '<path d="M20 6 9 17l-5-5"/>',
  select: '<polyline points="9 11 12 14 22 4"/><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/>',
  plus: '<path d="M5 12h14"/><path d="M12 5v14"/>',
  pen: '<path d="M12 3H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/><path d="M18.375 2.625a1 1 0 0 1 3 3l-9.013 9.014a2 2 0 0 1-.853.505l-2.873.84a.5.5 0 0 1-.62-.62l.84-2.873a2 2 0 0 1 .506-.852z"/>',
  lock: '<rect width="18" height="11" x="3" y="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/>',
  x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
};

function icon(name, size = 18, filled = false) {
  const paths = ICON_PATHS[name] || ICON_PATHS.mail;
  const fill = filled ? 'currentColor' : 'none';
  return `<svg width="${size}" height="${size}" viewBox="0 0 24 24" fill="${fill}" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${paths}</svg>`;
}

// ---------- formatting ----------

const FOLDER_ATTR_KEYS = {
  '\\sent': 'folder.sent',
  '\\drafts': 'folder.drafts',
  '\\trash': 'folder.trash',
  '\\junk': 'folder.junk',
  '\\archive': 'folder.archive',
  '\\all': 'folder.all',
  '\\flagged': 'folder.starred',
  '\\important': 'folder.important',
};

const FOLDER_NAME_KEYS = {
  'inbox': 'folder.inbox',
  '收件箱': 'folder.inbox',
  'sent': 'folder.sent',
  'sent items': 'folder.sent',
  'sent messages': 'folder.sent',
  'sent mail': 'folder.sent',
  '已发送': 'folder.sent',
  '已发送邮件': 'folder.sent',
  'drafts': 'folder.drafts',
  'draft': 'folder.drafts',
  '草稿箱': 'folder.drafts',
  '草稿': 'folder.drafts',
  'trash': 'folder.trash',
  'deleted': 'folder.trash',
  'deleted items': 'folder.trash',
  'deleted messages': 'folder.trash',
  'bin': 'folder.trash',
  '已删除': 'folder.trash',
  '已删除邮件': 'folder.trash',
  '垃圾桶': 'folder.trash',
  'junk': 'folder.junk',
  'junk email': 'folder.junk',
  'junk mail': 'folder.junk',
  'bulk mail': 'folder.junk',
  'spam': 'folder.junk',
  '垃圾邮件': 'folder.junk',
  '垃圾箱': 'folder.junk',
  'archive': 'folder.archive',
  'archives': 'folder.archive',
  '归档': 'folder.archive',
  'all mail': 'folder.all',
  'all': 'folder.all',
  '所有邮件': 'folder.all',
  'starred': 'folder.starred',
  'flagged': 'folder.starred',
  '星标': 'folder.starred',
  '星标邮件': 'folder.starred',
  'important': 'folder.important',
  '重要': 'folder.important',
  '重要邮件': 'folder.important',
  '[gmail]/sent mail': 'folder.sent',
  '[gmail]/drafts': 'folder.drafts',
  '[gmail]/spam': 'folder.junk',
  '[gmail]/trash': 'folder.trash',
  '[gmail]/all mail': 'folder.all',
  '[gmail]/starred': 'folder.starred',
  '[gmail]/important': 'folder.important',
  '广告邮件': 'folder.ads',
  '推广邮件': 'folder.promotions',
  '订阅邮件': 'folder.subscriptions',
  '病毒邮件': 'folder.virus',
  '病毒文件夹': 'folder.virusFolder',
};

function folderKey(mb) {
  for (const a of (mb.attrs || []).map((x) => x.toLowerCase())) {
    if (FOLDER_ATTR_KEYS[a]) return FOLDER_ATTR_KEYS[a];
  }
  if (isInbox(mb)) return 'folder.inbox';
  return FOLDER_NAME_KEYS[(mb.name || mb.path || '').trim().toLowerCase()] || '';
}

// Display-only localization: server paths stay untouched for API calls.
function mailboxLabel(mb) {
  const key = folderKey(mb);
  return key ? t(key) : (mb.name || mb.path || '');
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
  if (d.getFullYear() === now.getFullYear()) {
    return state.lang === 'zh'
      ? `${d.getMonth() + 1}月${d.getDate()}日`
      : d.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
  }
  return `${d.getFullYear()}/${d.getMonth() + 1}/${d.getDate()}`;
}

function fmtFull(ts) {
  const d = new Date(ts * 1000);
  const p = (n) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`;
}

function fmtAgo(ts) {
  if (!ts) return t('time.never');
  const diff = Math.max(0, Math.floor(Date.now() / 1000 - ts));
  if (diff < 60) return t('time.justNow');
  if (diff < 3600) return t('time.minutesAgo', { n: Math.floor(diff / 60) });
  if (diff < 86400) return t('time.hoursAgo', { n: Math.floor(diff / 3600) });
  return t('time.daysAgo', { n: Math.floor(diff / 86400) });
}

// ---------- API client ----------

class ApiError extends Error {
  constructor(status, message, code) {
    super(message);
    this.status = status;
    this.code = code || '';
  }
}

async function api(path, { method = 'GET', body } = {}) {
  const headers = {};
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  let res;
  try {
    res = await fetch(path, {
      method,
      headers,
      credentials: 'same-origin',
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiError(0, t('error.network'));
  }
  if (res.status === 204) return null;
  const text = await res.text();
  let data = null;
  if (text) {
    try { data = JSON.parse(text); } catch { /* non-JSON body */ }
  }
  if (!res.ok) {
    if (res.status === 401) showAuth(t('error.authRequired'));
    throw new ApiError(res.status, (data && data.error) || `HTTP ${res.status}`, data && data.code);
  }
  return data;
}

// ---------- state ----------

function storedRefreshMs() {
  const raw = localStorage.getItem('pigeon.refresh');
  const n = raw === null ? NaN : Number(raw);
  return REFRESH_OPTIONS.includes(n) ? n : DEFAULT_REFRESH_MS;
}

const state = {
  lang: localStorage.getItem('pigeon.lang') === 'zh' ? 'zh' : 'en',
  refreshMs: storedRefreshMs(),
  accounts: [],
  mailboxes: new Map(), // accountId -> Mailbox[]
  expandedAccounts: new Set(),
  sel: null,            // {accountId, mailbox}, the unified sentinel {unified: true, accountId: 0, mailbox: null},
                        // or the starred sentinel {starred: true, accountId: 0, mailbox: null}
  unifiedInbox: false,
  messages: [],
  listSeq: 0,
  listFetched: 0,       // rows requested from the server for the current list (paging offset)
  loading: false,
  lastPageFull: false,  // the last fetched page was a full LIST_LIMIT page
  fetchingOlder: false, // a fetch-older backfill request is in flight
  olderState: new Map(), // mailboxId -> true/false: older mail known to exist or exhausted
  syncingAccounts: new Set(),
  current: null,
  currentGroup: null,   // sender-group key shown in the reader pane
  openMsgId: null,      // message expanded inside the group view
  openMsg: null,        // fully loaded message backing the expanded row
  groupBySender: false,
  serverSyncMs: 0,      // server-side background sync interval, 0 = off
  notifyNewMail: false, // browser notifications for newly synced mail
  threadView: false,
  threads: [],          // conversation rows of the current mailbox in thread view
  threadsFetched: 0,    // thread rows requested from the server (paging offset)
  currentThread: null,  // thread object currently shown in the reader pane
  threadMsgs: [],       // fully loaded messages of the open thread, oldest first
  threadLoading: false,
  search: { active: false, q: '', from: '', subject: '', since: '', until: '', body: false },
  readerSeq: 0,
  allowImages: false,
  autoLoadImages: false,
  setupFirstRun: false,
  detectSeq: 0,
  detectedFor: '',
  webmailOpenedFor: '',
  webmailFor: '',
  loopback: false, // served to the machine running Pigeon; controls lock settings
  selectMode: false,
  selected: new Set(), // message ids checked in select mode
  bulkRunning: false,
  groupSelectMode: false, // selection inside the group view (reader pane)
};

// ---------- theme & toast ----------

function applyTheme(theme) {
  document.documentElement.dataset.theme = theme;
  localStorage.setItem('pigeon.theme', theme);
  $('btn-theme').innerHTML = icon(theme === 'dark' ? 'sun' : 'moon');
  if (state.current && state.current.subject !== undefined) renderReader(state.current);
  else if (state.currentGroup) renderGroupView();
  else if (state.currentThread) renderThreadView();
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

// ---------- i18n application ----------

function applyLang() {
  document.documentElement.lang = state.lang === 'zh' ? 'zh-CN' : 'en';
  for (const el of document.querySelectorAll('[data-i18n]')) el.textContent = t(el.dataset.i18n);
  for (const el of document.querySelectorAll('[data-i18n-html]')) el.innerHTML = t(el.dataset.i18nHtml);
  for (const el of document.querySelectorAll('[data-i18n-ph]')) el.placeholder = t(el.dataset.i18nPh);
  for (const el of document.querySelectorAll('[data-i18n-title]')) el.title = t(el.dataset.i18nTitle);
  for (const el of document.querySelectorAll('[data-i18n-aria]')) el.setAttribute('aria-label', t(el.dataset.i18nAria));
  $('settings-lang').value = state.lang;
  $('settings-refresh').value = String(state.refreshMs);
  renderPwToggle();
  renderSettingsPwToggle();
  if (!$('setup-submit').disabled) $('setup-submit').textContent = t('setup.submit');
  renderSidebar();
  if (state.sel && !isSearching()) $('mailbox-title').textContent = listTitle();
  updateSyncTooltip();
  updateMailboxSub();
  updateAccountSyncInfo();
  if (state.sel && !state.loading) renderMessages();
  if (state.current && state.current.subject !== undefined) renderReader(state.current);
  else if (state.currentGroup) renderGroupView();
  else if (state.currentThread) renderThreadView();
}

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
  updateDocumentTitle();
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
  $('search-clear').hidden = !filled;
  $('search-enter-hint').hidden = filled;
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
    if (state.currentGroup) renderGroupView();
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
  state.currentThread = th;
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

function renderGroupView() {
  const g = currentGroup();
  if (!g) {
    document.body.classList.remove('reading');
    closeReader();
    renderMessages();
    return;
  }
  const name = g.name || g.address || t('msg.noSender');
  const initial = name.trim().charAt(0).toUpperCase();
  const summary = g.unread
    ? t('group.countUnread', { n: g.msgs.length, unread: g.unread })
    : t('group.count', { n: g.msgs.length });
  const checking = state.groupSelectMode;
  const view = $('reader-view');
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

// ---------- reader ----------

function closeReader() {
  state.current = null;
  state.currentGroup = null;
  state.currentThread = null;
  state.threadMsgs = [];
  state.openMsgId = null;
  state.openMsg = null;
  $('reader-empty').hidden = false;
  const view = $('reader-view');
  view.hidden = true;
  view.innerHTML = '';
}

function htmlFrame(html) {
  const dark = document.documentElement.dataset.theme === 'dark';
  const imgSrc = state.allowImages || state.autoLoadImages ? 'data: cid: https: http:' : 'data: cid:';
  const csp = `default-src 'none'; img-src ${imgSrc}; style-src 'unsafe-inline' data:; font-src data: https:`;
  // Light-on-white in the light theme. Dark mode keeps the frame transparent
  // so the pane colour shows through, then inverts it in CSS — the preview
  // background then matches the message list exactly.
  const bg = dark ? 'transparent' : '#fff';
  const style = `html,body{margin:0;padding:0;background:${bg};color:#1a1d26;` +
    'font:14px/1.7 -apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif}' +
    'img{max-width:100%;height:auto}a{color:#4f46e5}body{padding:2px}';
  const doc = '<!doctype html><html><head><meta charset="utf-8">' +
    `<meta http-equiv="Content-Security-Policy" content="${csp}">` +
    `<base target="_blank"><style>${style}</style></head><body>${html}</body></html>`;
  return `<iframe sandbox="allow-popups allow-popups-to-escape-sandbox" title="${esc(t('reader.frameTitle'))}" srcdoc="${esc(doc)}"></iframe>`;
}

function readerMarkup(msg, { embedded = false } = {}) {
  const from = (msg.from && msg.from[0]) || {};
  const fromName = from.name || from.address || t('msg.noSender');
  const to = (msg.to || []).map((a) => a.name || a.address).filter(Boolean).join(', ');
  const cc = (msg.cc || []).map((a) => a.name || a.address).filter(Boolean).join(', ');
  const replyAll = canReplyAll(msg);
  const draft = messageInDrafts(msg);
  const boxes = state.mailboxes.get(msg.accountId) || [];
  const archiveBox = boxes.find((m) => mailboxHasAttr(m, '\\archive'));
  const canArchive = !!archiveBox && archiveBox.id !== msg.mailboxId;
  const restoreBox = messageInTrash(msg) ? (boxes.find(isInbox) || null) : null;
  const moveTargets = boxes.filter((m) => m.id !== msg.mailboxId && !isNoselect(m));
  const hue = (msg.id * 53) % 360;
  const initial = fromName.trim().charAt(0).toUpperCase();
  const delTitle = messageInTrash(msg) ? t('msg.deletePermanent') : t('msg.delete');
  const hasHtml = !!msg.bodyHtml;
  const imagesBlocked = hasHtml && !state.allowImages && !state.autoLoadImages;
  const banners = [];
  if (msg.bodyError) banners.push(`<div class="reader-banner error">${t('reader.bodyError', { error: esc(msg.bodyError) })}</div>`);
  if (imagesBlocked) {
    banners.push(`<div class="reader-banner">${icon('shield', 15)} ${t('reader.imagesBlocked')}<button class="link-btn btn-show-images">${t('reader.showImages')}</button></div>`);
  }
  const body = hasHtml
    ? htmlFrame(msg.bodyHtml)
    : `<pre class="mail-text">${esc(msg.bodyText || t('reader.noBody'))}</pre>`;
  const atts = Array.isArray(msg.attachments) ? msg.attachments : [];
  const attBlock = atts.length === 0 ? '' : `
    <div class="reader-attachments">
      <div class="reader-att-title">${icon('paperclip', 14)} ${esc(t('reader.attachments', { n: atts.length }))}</div>
      <div class="att-list">
        ${atts.map((a) => `
          <button class="att" data-att="${a.id}" data-name="${esc(a.filename)}" title="${esc(t('reader.download'))}: ${esc(a.filename)}">
            ${icon('file', 16)}
            <span class="att-name">${esc(a.filename)}</span>
            <span class="att-size">${fmtSize(a.size)}</span>
            ${icon('download', 15)}
          </button>`).join('')}
      </div>
    </div>`;
  return `
    <div class="reader-head">
      <div class="reader-top">
        ${embedded ? '' : `<button class="icon-btn only-mobile" id="btn-reader-back" title="${esc(t('reader.backToList'))}" aria-label="${esc(t('reader.backToList'))}">${icon('back', 18)}</button>`}
        <h2 class="reader-subject">${esc(msg.subject || t('msg.noSubject'))}</h2>
        <div class="reader-actions">
          ${canArchive ? `<button class="icon-btn btn-reader-archive" title="${esc(t('reader.archive'))}" aria-label="${esc(t('reader.archive'))}">${icon('archive', 17)}</button>` : ''}
          ${restoreBox ? `<button class="icon-btn btn-reader-restore" title="${esc(t('reader.restore'))}" aria-label="${esc(t('reader.restore'))}">${icon('undo', 17)}</button>` : ''}
          ${moveTargets.length ? `<details class="move-menu">
            <summary class="icon-btn" title="${esc(t('reader.moveTo'))}" aria-label="${esc(t('reader.moveTo'))}">${icon('folder', 17)}</summary>
            <div class="move-list">
              ${moveTargets.map((m) => `<button type="button" class="move-target" data-mailbox-id="${m.id}">${esc(mailboxLabel(m))}</button>`).join('')}
            </div>
          </details>` : ''}
          <button class="icon-btn btn-reader-delete" title="${esc(delTitle)}" aria-label="${esc(delTitle)}">${icon('trash', 17)}</button>
          <button class="icon-btn${msg.flagged ? ' active' : ''} btn-reader-star" title="${esc(t('msg.star'))}" aria-label="${esc(t('msg.star'))}">${icon('star', 17, !!msg.flagged)}</button>
        </div>
      </div>
      <div class="reader-meta">
        <span class="avatar" style="--hue:${hue}">${esc(initial)}</span>
        <span class="reader-from">
          <strong>${esc(fromName)}</strong>
          ${from.address && from.name ? `<span class="addr">&lt;${esc(from.address)}&gt;</span>` : ''}
          <div class="reader-to" title="${esc(to || '—')}">${t('reader.to', { to: esc(to || '—') })}</div>
          ${cc ? `<div class="reader-to reader-cc" title="${esc(cc)}">${t('reader.cc', { cc: esc(cc) })}</div>` : ''}
        </span>
        <span class="reader-date">${fmtFull(msg.date)}</span>
        <div class="reader-reply-group">
          ${draft
            ? `<button type="button" class="ghost-btn reader-reply btn-edit-draft" title="${esc(t('reader.editDraft'))}" aria-label="${esc(t('reader.editDraft'))}">${icon('pen', 14)}<span>${esc(t('reader.editDraft'))}</span></button>`
            : `<button type="button" class="ghost-btn reader-reply btn-reply" title="${esc(t('reader.reply'))}" aria-label="${esc(t('reader.reply'))}">${icon('reply', 14)}<span>${esc(t('reader.reply'))}</span></button>
          ${replyAll ? `<button type="button" class="ghost-btn reader-reply btn-reply-all" title="${esc(t('reader.replyAll'))}" aria-label="${esc(t('reader.replyAll'))}">${icon('replyAll', 14)}<span>${esc(t('reader.replyAll'))}</span></button>` : ''}
          <button type="button" class="ghost-btn reader-reply btn-forward" title="${esc(t('reader.forward'))}" aria-label="${esc(t('reader.forward'))}">${icon('forward', 14)}<span>${esc(t('reader.forward'))}</span></button>
          <button type="button" class="ghost-btn reader-reply btn-forward-attach" title="${esc(t('reader.forwardAsAttachment'))}" aria-label="${esc(t('reader.forwardAsAttachment'))}">${icon('paperclip', 14)}<span>${esc(t('reader.forwardAsAttachment'))}</span></button>`}
        </div>
      </div>
    </div>
    ${banners.join('')}
    <div class="reader-body">${body}</div>
    ${attBlock}
    <div class="reader-foot">
      <span class="chip">${icon(mailboxIcon({ path: msg.mailbox, attrs: [] }), 12)} ${esc(mailboxLabel({ name: msg.mailbox, path: msg.mailbox, attrs: [] }))}</span>
      <span class="chip">${fmtSize(msg.size)}</span>
      ${msg.hasAttachments ? `<span class="chip">${icon('paperclip', 12)} ${esc(t('msg.hasAttachment'))}</span>` : ''}
    </div>`;
}

function bindReaderEvents(root, msg, rerender) {
  rerender = rerender || (() => renderReader(msg));
  root.querySelector('#btn-reader-back')?.addEventListener('click', () => document.body.classList.remove('reading'));
  root.querySelector('.btn-reader-delete')?.addEventListener('click', () => requestDelete(msg.id));
  root.querySelector('.btn-reader-star')?.addEventListener('click', () => toggleStar(msg.id));
  root.querySelector('.btn-reply')?.addEventListener('click', () => openReplyCompose(msg));
  root.querySelector('.btn-reply-all')?.addEventListener('click', () => openReplyCompose(msg, { all: true }));
  root.querySelector('.btn-reader-archive')?.addEventListener('click', () => {
    const box = archiveMailboxFor(msg.accountId);
    if (box) moveMessage(msg, box);
  });
  root.querySelector('.btn-reader-restore')?.addEventListener('click', () => {
    const box = inboxMailboxFor(msg.accountId);
    if (box) moveMessage(msg, box);
  });
  root.querySelectorAll('.move-target').forEach((el) => {
    el.addEventListener('click', () => {
      const box = (state.mailboxes.get(msg.accountId) || []).find((m) => m.id === Number(el.dataset.mailboxId));
      if (box) moveMessage(msg, box);
    });
  });
  root.querySelector('.btn-forward')?.addEventListener('click', () => openForwardCompose(msg));
  root.querySelector('.btn-forward-attach')?.addEventListener('click', () => openForwardAsAttachment(msg));
  root.querySelector('.btn-edit-draft')?.addEventListener('click', () => openDraftCompose(msg));
  root.querySelector('.btn-show-images')?.addEventListener('click', () => {
    state.allowImages = true;
    rerender();
  });
  root.querySelectorAll('.att').forEach((el) => {
    el.addEventListener('click', () => downloadAttachment(el.dataset.att, el.dataset.name));
  });
}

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

// ---------- reply compose ----------

const MAX_QUOTE_CHARS = 20000;
const MAX_ATTACH_BYTES = 25 * 1024 * 1024;

function readFileBase64(file) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => {
      const res = String(reader.result || '');
      const idx = res.indexOf(',');
      resolve(idx >= 0 ? res.slice(idx + 1) : '');
    };
    reader.onerror = () => reject(reader.error || new Error('read failed'));
    reader.readAsDataURL(file);
  });
}

// Base64-encode the picked files for the send/draft payload; null means a
// file failed and the toast is already shown.
async function encodeAttachments(files) {
  const encoded = [];
  for (const file of files) {
    let content;
    try {
      content = await readFileBase64(file);
    } catch {
      toast(t('compose.attachReadFailed', { name: file.name }), 'error');
      return null;
    }
    const item = { filename: file.name, content };
    if (file.type) item.contentType = file.type;
    encoded.push(item);
  }
  return encoded;
}

function parseAddressList(raw) {
  const out = [];
  const pushSegment = (seg) => {
    const addr = trimInput(seg);
    if (!addr) return;
    if (!/[<>"]/.test(addr)) {
      const parts = addr.split(/\s+/).filter(Boolean);
      if (parts.length > 1 && parts.every((p) => p.includes('@'))) {
        out.push(...parts);
        return;
      }
    }
    out.push(addr);
  };
  let cur = '';
  let inQuote = false;
  for (const ch of String(raw ?? '')) {
    if (ch === '"') inQuote = !inQuote;
    if (!inQuote && (ch === ',' || ch === '，' || ch === ';' || ch === '；')) {
      pushSegment(cur);
      cur = '';
    } else {
      cur += ch;
    }
  }
  pushSegment(cur);
  return out;
}

function uniqueAddresses(list, exclude = new Set()) {
  const out = [];
  const seen = new Set(exclude);
  for (const item of list || []) {
    const addr = trimInput(typeof item === 'string' ? item : item?.address);
    if (!addr) continue;
    const key = addr.toLowerCase();
    if (seen.has(key)) continue;
    seen.add(key);
    out.push(addr);
  }
  return out;
}

// attachAutocomplete suggests recipients from the local mail history for the
// token after the last address separator (comma, semicolon or whitespace).
function attachAutocomplete(input) {
  if (!input || input.dataset.acBound) return;
  input.dataset.acBound = '1';
  const parent = input.parentElement;
  if (!parent) return;
  if (getComputedStyle(parent).position === 'static') parent.style.position = 'relative';
  const menu = document.createElement('div');
  menu.className = 'ac-menu';
  menu.hidden = true;
  parent.appendChild(menu);
  let items = [];
  let active = -1;
  let seq = 0;
  let timer = 0;

  const closeMenu = () => {
    menu.hidden = true;
    menu.innerHTML = '';
    items = [];
    active = -1;
  };

  const tokenStart = () => {
    const raw = input.value;
    let inQuote = false;
    let start = 0;
    for (let i = 0; i < raw.length; i++) {
      const ch = raw[i];
      if (ch === '"') inQuote = !inQuote;
      if (!inQuote && (ch === ',' || ch === '，' || ch === ';' || ch === '；' || /\s/.test(ch))) start = i + 1;
    }
    return start;
  };

  const renderMenu = () => {
    if (!items.length) {
      closeMenu();
      return;
    }
    menu.innerHTML = items.map((c, i) => `
      <button type="button" class="ac-item${i === active ? ' active' : ''}" data-idx="${i}">
        <span class="ac-name">${esc(c.name || c.address)}</span>
        ${c.name ? `<span class="ac-addr">${esc(c.address)}</span>` : ''}
      </button>`).join('');
    menu.hidden = false;
  };

  const choose = (contact) => {
    if (!contact) return;
    const start = tokenStart();
    const name = String(contact.name || '');
    const quoted = /[,;，；"]/.test(name) ? `"${name.replace(/"/g, '')}"` : name;
    const display = quoted ? `${quoted} <${contact.address}>` : contact.address;
    input.value = input.value.slice(0, start) + display + ', ';
    closeMenu();
    input.focus();
    input.setSelectionRange(input.value.length, input.value.length);
  };

  input.addEventListener('input', () => {
    clearTimeout(timer);
    const q = input.value.slice(tokenStart()).trim();
    if (!q) {
      closeMenu();
      return;
    }
    timer = setTimeout(async () => {
      const mine = ++seq;
      try {
        const res = await api(`/api/contacts?q=${encodeURIComponent(q)}&limit=8`);
        if (mine !== seq) return;
        items = Array.isArray(res) ? res : [];
        active = items.length ? 0 : -1;
        renderMenu();
      } catch {
        closeMenu();
      }
    }, 150);
  });

  input.addEventListener('keydown', (ev) => {
    if (menu.hidden || !items.length) return;
    if (ev.key === 'ArrowDown') {
      ev.preventDefault();
      active = (active + 1) % items.length;
      renderMenu();
    } else if (ev.key === 'ArrowUp') {
      ev.preventDefault();
      active = (active - 1 + items.length) % items.length;
      renderMenu();
    } else if (ev.key === 'Enter' || ev.key === 'Tab') {
      ev.preventDefault();
      choose(items[active]);
    } else if (ev.key === 'Escape') {
      ev.preventDefault();
      ev.stopPropagation();
      closeMenu();
    }
  });

  input.addEventListener('blur', () => setTimeout(closeMenu, 120));
  menu.addEventListener('mousedown', (ev) => ev.preventDefault());
  menu.addEventListener('click', (ev) => {
    const btn = ev.target.closest('.ac-item');
    if (btn) choose(items[Number(btn.dataset.idx)]);
  });
}

function computeReplyRecipients(msg, { all = false } = {}) {
  if (!all) {
    const primary = trimInput(msg.replyTo?.[0]?.address || msg.from?.[0]?.address);
    return { to: primary ? [primary] : [], cc: [] };
  }
  const acct = state.accounts.find((a) => a.id === msg.accountId);
  const self = trimInput(acct?.email).toLowerCase();
  const selfSet = self ? new Set([self]) : new Set();

  let to = uniqueAddresses(msg.replyTo);
  if (to.length === 0) to = uniqueAddresses(msg.from, selfSet);
  if (to.length === 0) to = uniqueAddresses(msg.to, selfSet);
  if (to.length === 0) to = uniqueAddresses(msg.from);

  const ccExclude = new Set(selfSet);
  for (const addr of to) ccExclude.add(addr.toLowerCase());
  const cc = uniqueAddresses([...(msg.to || []), ...(msg.cc || [])], ccExclude);
  return { to, cc };
}

function canReplyAll(msg) {
  const { to, cc } = computeReplyRecipients(msg, { all: true });
  return cc.length > 0 || to.length > 1;
}

function replySubject(subject) {
  const s = (subject || '').trim();
  if (!s) return 'Re: ';
  return /^re:\s*/i.test(s) ? s : 'Re: ' + s;
}

// ---------- rich-text compose editor ----------

const SANITIZE_TAGS = new Set(['P', 'BR', 'DIV', 'B', 'STRONG', 'I', 'EM', 'U', 'S', 'A', 'UL', 'OL', 'LI', 'BLOCKQUOTE', 'H1', 'H2', 'H3']);

function textToHtml(text) {
  return esc(String(text ?? '')).replace(/\r\n?/g, '\n').replace(/\n/g, '<br>');
}

// External HTML (drafts, pasted markup) is reduced to a small whitelist so
// nothing executable or style-breaking reaches the send path.
function sanitizeHtml(html) {
  const doc = new DOMParser().parseFromString(String(html ?? ''), 'text/html');
  const walk = (node) => {
    for (const child of [...node.childNodes]) {
      if (child.nodeType === Node.TEXT_NODE) continue;
      if (child.nodeType !== Node.ELEMENT_NODE) {
        child.remove();
        continue;
      }
      walk(child);
      if (!SANITIZE_TAGS.has(child.tagName)) {
        child.replaceWith(...child.childNodes);
        continue;
      }
      for (const attr of [...child.attributes]) {
        const name = attr.name.toLowerCase();
        const keep =
          (child.tagName === 'A' && name === 'href' && /^(https?:|mailto:)/i.test(attr.value)) ||
          (child.tagName === 'DIV' && name === 'class' && attr.value === 'compose-sig') ||
          (child.tagName === 'DIV' && name === 'contenteditable' && attr.value === 'false') ||
          (child.tagName === 'BLOCKQUOTE' && name === 'class' && attr.value === 'compose-quote');
        if (!keep) child.removeAttribute(attr.name);
      }
    }
  };
  walk(doc.body);
  return doc.body.innerHTML;
}

function composeEditorMarkup(id, placeholder) {
  const btn = (cmd, label, title, cls) =>
    `<button type="button" class="tb-btn" data-cmd="${cmd}" title="${esc(title)}" aria-label="${esc(title)}"><span class="${cls}">${esc(label)}</span></button>`;
  return `
    <div class="compose-field">
      <div class="compose-toolbar" role="toolbar">
        ${btn('bold', 'B', t('compose.bold'), 'tb-bold')}
        ${btn('italic', 'I', t('compose.italic'), 'tb-italic')}
        ${btn('underline', 'U', t('compose.underline'), 'tb-underline')}
        ${btn('insertUnorderedList', '•', t('compose.bulletList'), 'tb-list')}
        ${btn('insertOrderedList', '1.', t('compose.numberedList'), 'tb-list')}
        ${btn('createLink', t('compose.link'), t('compose.link'), 'tb-text')}
        ${btn('removeFormat', t('compose.clearFormat'), t('compose.clearFormat'), 'tb-text')}
      </div>
      <div class="compose-editor" id="${id}" contenteditable="true" role="textbox" aria-multiline="true" spellcheck="true" data-placeholder="${esc(placeholder)}"></div>
    </div>`;
}

function setupComposeEditor(el) {
  if (el.dataset.rtReady) return;
  el.dataset.rtReady = '1';
  try {
    document.execCommand('styleWithCSS', false, false);
  } catch {
    // Older engines ignore the command; they already emit tag-based markup.
  }
  el.addEventListener('paste', (ev) => {
    ev.preventDefault();
    const text = ev.clipboardData?.getData('text/plain') || '';
    if (text) document.execCommand('insertText', false, text);
  });
  const bar = el.closest('.compose-field')?.querySelector('.compose-toolbar');
  if (!bar) return;
  // Keep the editor selection alive while a toolbar button is pressed.
  bar.addEventListener('mousedown', (ev) => ev.preventDefault());
  bar.addEventListener('click', (ev) => {
    const btn = ev.target.closest('[data-cmd]');
    if (!btn) return;
    const cmd = btn.dataset.cmd;
    el.focus();
    if (cmd === 'createLink') {
      let url = (window.prompt(t('compose.linkPrompt'), 'https://') || '').trim();
      if (!url || url === 'https://') return;
      if (!/^(https?:|mailto:)/i.test(url)) url = 'https://' + url;
      document.execCommand('createLink', false, url);
      return;
    }
    document.execCommand(cmd, false, null);
  });
}

function editorText(el) {
  return (el.innerText || '').replace(/\u00a0/g, ' ').replace(/\n+$/, '');
}

function collectEditorBody(el) {
  const text = editorText(el);
  if (!text.trim()) return {};
  return { text, html: el.innerHTML };
}

function sigMarkupForAccount(accountId) {
  const acc = state.accounts.find((a) => a.id === accountId);
  const sig = (acc?.signature || '').trim();
  return sig ? `<div class="compose-sig" contenteditable="false">${textToHtml(sig)}</div>` : '';
}

// A signature-only editor has no editable line for the caret, so the browser
// refuses to place one; this empty block keeps typing above the signature.
const EMPTY_EDITABLE_LINE = '<div><br></div>';

function focusEditorStart(el) {
  el.focus();
  const range = document.createRange();
  range.selectNodeContents(el);
  range.collapse(true);
  const sel = window.getSelection();
  sel.removeAllRanges();
  sel.addRange(range);
  el.scrollTop = 0;
}

function buildReplyQuoteHtml(msg) {
  let raw = (msg.bodyText || '').replace(/\r\n?/g, '\n');
  if (!raw.trim()) return '';
  if (raw.length > MAX_QUOTE_CHARS) {
    raw = raw.slice(0, MAX_QUOTE_CHARS) + '\n' + t('compose.quoteTruncated');
  }
  const from = msg.from?.[0];
  const fromLabel = from ? (from.name ? `${from.name} <${from.address}>` : from.address) : '';
  const marker = t('compose.quoteMarker', { date: fmtFull(msg.date), from: fromLabel });
  return `<blockquote class="compose-quote">${textToHtml(marker)}<br>${textToHtml(raw)}</blockquote>`;
}

function openReplyCompose(msg, { all = false } = {}) {
  const { to, cc } = computeReplyRecipients(msg, { all });
  const subject = replySubject(msg.subject);
  const quoteHtml = buildReplyQuoteHtml(msg);
  const attachments = [];
  const title = all ? t('compose.titleAll') : t('compose.title');
  const root = $('modal-root');
  root.innerHTML = `
    <div class="modal-overlay">
      <div class="modal wide" role="dialog" aria-modal="true" aria-labelledby="reply-title">
        <div class="modal-head">
          <h2 id="reply-title">${esc(title)}</h2>
          <button type="button" class="icon-btn" id="reply-close" title="${esc(t('common.cancel'))}" aria-label="${esc(t('common.cancel'))}">${icon('x', 16)}</button>
        </div>
        <form id="reply-form" novalidate>
          <div class="modal-body form">
            <label><span>${esc(t('compose.to'))}</span>
              <input id="reply-to" type="text" value="${esc(to.join(', '))}" autocomplete="off" spellcheck="false">
            </label>
            <div class="field-group">
              <div class="field-head">
                <label for="reply-cc">${esc(t('compose.cc'))}</label>
                <button type="button" class="field-add-btn" id="reply-cc-add" title="${esc(t('compose.addCc'))}" aria-label="${esc(t('compose.addCc'))}">${icon('plus', 13)}<span>${esc(t('compose.addCc'))}</span></button>
              </div>
              <div id="reply-cc-list" class="cc-input-list">
                <input id="reply-cc" class="reply-cc-input" type="text" value="${esc(cc.join(', '))}" placeholder="${esc(t('compose.ccPlaceholder'))}" autocomplete="off" spellcheck="false">
              </div>
            </div>
            <label><span>${esc(t('compose.subject'))}</span>
              <input id="reply-subject" type="text" value="${esc(subject)}">
            </label>
            <div class="field-group">
              <label for="reply-text">${esc(t('compose.body'))}</label>
              ${composeEditorMarkup('reply-text', t('newMail.bodyPlaceholder'))}
            </div>
            <div id="reply-attachments" class="compose-atts" hidden></div>
          </div>
          <div class="modal-foot">
            <input type="file" id="reply-files" multiple hidden>
            <button type="button" class="text-btn compose-attach-btn" id="reply-attach" title="${esc(t('compose.attach'))}" aria-label="${esc(t('compose.attach'))}">${icon('paperclip', 15)}<span>${esc(t('compose.attach'))}</span></button>
            <button type="button" class="text-btn" id="reply-save-draft">${esc(t('compose.saveDraft'))}</button>
            <button type="button" class="text-btn" id="reply-cancel">${esc(t('common.cancel'))}</button>
            <button type="submit" class="primary-btn" id="reply-send">${esc(t('compose.send'))}</button>
          </div>
        </form>
      </div>
    </div>`;
  const editor = $('reply-text');
  const sigMarkup = sigMarkupForAccount(msg.accountId);
  editor.innerHTML = (sigMarkup && !quoteHtml ? EMPTY_EDITABLE_LINE : '') + sigMarkup + quoteHtml;
  root.hidden = false;
  for (const id of ['reply-to', 'reply-cc']) attachAutocomplete($(id));
  setupComposeEditor(editor);
  focusEditorStart(editor);

  const attBox = $('reply-attachments');
  const fileInput = $('reply-files');
  const attachBtn = $('reply-attach');
  const ccListBox = $('reply-cc-list');
  const ccAddBtn = $('reply-cc-add');
  const modal = root.querySelector('.modal');

  ccAddBtn.addEventListener('click', () => {
    if ($('reply-send')?.disabled) return;
    const row = document.createElement('div');
    row.className = 'cc-extra-row';
    row.innerHTML = `
      <input class="reply-cc-input" type="text" placeholder="${esc(t('compose.ccExtraPlaceholder'))}" autocomplete="off" spellcheck="false">
      <button type="button" class="icon-btn cc-remove-btn" title="${esc(t('compose.removeCc'))}" aria-label="${esc(t('compose.removeCc'))}">${icon('x', 14)}</button>`;
    ccListBox.appendChild(row);
    attachAutocomplete(row.querySelector('input'));
    row.querySelector('input')?.focus();
  });
  ccListBox.addEventListener('click', (ev) => {
    const btn = ev.target.closest('.cc-remove-btn');
    if (!btn || btn.disabled) return;
    btn.closest('.cc-extra-row')?.remove();
  });

  function renderAttachments() {
    if (!attachments.length) {
      attBox.hidden = true;
      attBox.innerHTML = '';
      return;
    }
    const total = attachments.reduce((sum, f) => sum + f.size, 0);
    attBox.hidden = false;
    attBox.innerHTML = `
      <div class="compose-att-summary">${esc(t('compose.attachSummary', { n: attachments.length, size: fmtSize(total) }))}</div>
      <div class="att-list">
        ${attachments.map((f, i) => `
          <span class="compose-att" title="${esc(f.name)}">
            ${icon('file', 14)}
            <span class="att-name">${esc(f.name)}</span>
            <span class="att-size">${fmtSize(f.size)}</span>
            <button type="button" class="compose-att-remove" data-att-idx="${i}" title="${esc(t('compose.removeAttach'))}" aria-label="${esc(t('compose.removeAttach'))}">${icon('x', 13)}</button>
          </span>`).join('')}
      </div>`;
  }

  function addFiles(fileList) {
    if ($('reply-send')?.disabled) return;
    let total = attachments.reduce((sum, f) => sum + f.size, 0);
    let overflow = false;
    for (const file of Array.from(fileList || [])) {
      if (total + file.size > MAX_ATTACH_BYTES) {
        overflow = true;
        continue;
      }
      attachments.push(file);
      total += file.size;
    }
    if (overflow) toast(t('compose.attachTooLarge'), 'error');
    renderAttachments();
  }

  attachBtn.addEventListener('click', () => fileInput.click());
  fileInput.addEventListener('change', () => {
    addFiles(fileInput.files);
    fileInput.value = '';
  });
  attBox.addEventListener('click', (ev) => {
    const btn = ev.target.closest('.compose-att-remove');
    if (!btn || btn.disabled) return;
    attachments.splice(Number(btn.dataset.attIdx), 1);
    renderAttachments();
  });

  let dragDepth = 0;
  modal.addEventListener('dragenter', (ev) => {
    if ($('reply-send')?.disabled || !ev.dataTransfer?.types?.includes('Files')) return;
    ev.preventDefault();
    dragDepth++;
    modal.classList.add('dragging');
  });
  modal.addEventListener('dragover', (ev) => {
    if ($('reply-send')?.disabled || !ev.dataTransfer?.types?.includes('Files')) return;
    ev.preventDefault();
    ev.dataTransfer.dropEffect = 'copy';
  });
  modal.addEventListener('dragleave', () => {
    if (dragDepth > 0 && --dragDepth === 0) modal.classList.remove('dragging');
  });
  modal.addEventListener('drop', (ev) => {
    ev.preventDefault();
    dragDepth = 0;
    modal.classList.remove('dragging');
    if (ev.dataTransfer?.files?.length) addFiles(ev.dataTransfer.files);
  });

  const overlay = root.querySelector('.modal-overlay');
  overlay.addEventListener('click', (ev) => {
    if (ev.target === overlay) closeReplyCompose();
  });
  $('reply-close').addEventListener('click', closeReplyCompose);
  $('reply-cancel').addEventListener('click', closeReplyCompose);

  const sendBtn = $('reply-send');
  const cancelBtn = $('reply-cancel');
  const saveDraftBtn = $('reply-save-draft');

  function setBusy(busy, action = 'send') {
    sendBtn.disabled = busy;
    cancelBtn.disabled = busy;
    attachBtn.disabled = busy;
    saveDraftBtn.disabled = busy;
    ccAddBtn.disabled = busy;
    document.querySelectorAll('#reply-cc-list .cc-remove-btn').forEach((b) => { b.disabled = busy; });
    document.querySelectorAll('#reply-attachments .compose-att-remove').forEach((b) => { b.disabled = busy; });
    sendBtn.textContent = busy && action !== 'draft' ? t('compose.sending') : t('compose.send');
    saveDraftBtn.textContent = busy && action === 'draft' ? t('compose.savingDraft') : t('compose.saveDraft');
  }

  saveDraftBtn.addEventListener('click', () => {
    if (sendBtn.disabled) return;
    saveDraft(msg.accountId, async () => {
      const collected = await collectReplyPayload(msg, attachments);
      return collected ? collected.payload : null;
    }, { setBusy });
  });
  $('reply-form').addEventListener('submit', (ev) => submitReply(msg, attachments, ev, setBusy));
}

function closeModal() {
  const root = $('modal-root');
  root.hidden = true;
  root.innerHTML = '';
}

function progressModal(title, total, textKey) {
  const root = $('modal-root');
  root.innerHTML = `
    <div class="modal-overlay">
      <div class="modal confirm progress-modal" role="alertdialog" aria-modal="true" aria-labelledby="progress-title">
        <div class="modal-head"><h2 id="progress-title">${esc(title)}</h2></div>
        <div class="modal-body">
          <p class="confirm-text" id="progress-text"></p>
          <div class="progress-track"><div class="progress-fill" id="progress-fill"></div></div>
        </div>
      </div>
    </div>`;
  root.hidden = false;
  const text = $('progress-text');
  const fill = $('progress-fill');
  const set = (done) => {
    text.textContent = t(textKey, { done, total });
    fill.style.width = (total ? Math.round((done / total) * 100) : 0) + '%';
  };
  set(0);
  return { set, close: closeModal };
}

function closeReplyCompose() {
  closeModal();
}

async function collectReplyPayload(msg, attachments) {
  const toList = parseAddressList($('reply-to').value);
  $('reply-to').value = toList.join(', ');
  const ccRaw = [];
  for (const input of document.querySelectorAll('#reply-cc-list .reply-cc-input')) {
    const parsed = parseAddressList(input.value);
    input.value = parsed.join(', ');
    ccRaw.push(...parsed);
  }
  const ccList = uniqueAddresses(ccRaw);
  const subject = trimInput($('reply-subject').value);
  $('reply-subject').value = subject;
  const body = collectEditorBody($('reply-text'));
  const payload = { to: toList, subject, text: body.text || '' };
  if (body.html) payload.html = body.html;
  if (ccList.length) payload.cc = ccList;
  if (msg.messageId) payload.inReplyTo = msg.messageId;
  if (attachments.length) {
    const encoded = await encodeAttachments(attachments);
    if (!encoded) return null;
    if (encoded.length) payload.attachments = encoded;
  }
  return { payload, toList };
}

async function submitReply(msg, attachments, ev, setBusy) {
  ev.preventDefault();
  if ($('reply-send').disabled) return;
  setBusy(true, 'send');
  const collected = await collectReplyPayload(msg, attachments);
  if (!collected) {
    setBusy(false);
    return;
  }
  if (!collected.toList.length) {
    setBusy(false);
    toast(t('compose.noRecipient'), 'error');
    $('reply-to').focus();
    return;
  }
  try {
    await api(`/api/accounts/${msg.accountId}/send`, { method: 'POST', body: collected.payload });
    toast(t('compose.sent'), 'success');
    closeReplyCompose();
    syncSentCopy(msg.accountId);
  } catch (err) {
    toast(t('compose.sendFailed', { error: err.message }), 'error');
    setBusy(false);
  }
}

async function syncSentCopy(accountId) {
  const acc = state.accounts.find((a) => a.id === accountId);
  const mbs = state.mailboxes.get(accountId) || [];
  const sentMb = mbs.find((m) => acc?.sentMailbox && m.path === acc.sentMailbox)
    || mbs.find((m) => (m.attrs || []).some((a) => a.toLowerCase() === '\\sent'));
  const mailbox = sentMb?.path || acc?.sentMailbox;
  if (!mailbox) return;
  try {
    await api(`/api/accounts/${accountId}/sync`, { method: 'POST', body: { mailbox } });
    await refreshMailboxes(accountId, { silent: true });
    if (state.sel && state.sel.accountId === accountId && state.sel.mailbox.path === mailbox) {
      const mb = (state.mailboxes.get(accountId) || []).find((m) => m.id === state.sel.mailbox.id);
      if (mb) state.sel.mailbox = mb;
      await loadMessages();
    }
  } catch {
    // Sent sync is best-effort after delivery
  }
}

async function syncDrafts(accountId) {
  const mbs = state.mailboxes.get(accountId) || [];
  const draftsMb = mbs.find((m) => (m.attrs || []).some((a) => a.toLowerCase() === '\\drafts'));
  if (!draftsMb) return;
  try {
    await api(`/api/accounts/${accountId}/sync`, { method: 'POST', body: { mailbox: draftsMb.path } });
    await refreshMailboxes(accountId, { silent: true });
    if (state.sel && state.sel.accountId === accountId && state.sel.mailbox.path === draftsMb.path) {
      const mb = (state.mailboxes.get(accountId) || []).find((m) => m.id === state.sel.mailbox.id);
      if (mb) state.sel.mailbox = mb;
      await loadMessages();
    }
  } catch {
    // Draft sync is best-effort
  }
}

// Drop a replaced/sent draft from the cached UI without a server round-trip;
// the draft itself was already deleted remotely by the caller.
function forgetDraft(msg) {
  removeDeletedLocal(msg);
  if (state.openMsgId === msg.id) {
    state.openMsgId = null;
    state.openMsg = null;
    state.readerSeq++;
  }
  if (state.current && state.current.id === msg.id) {
    closeReader();
    document.body.classList.remove('reading');
  }
  renderSidebar();
  updateMailboxSub();
  renderMessages();
  if (state.currentGroup) renderGroupView();
  updateMoreButton();
}

// Persist the open compose modal as a draft. buildPayload runs after the form
// is locked and resolves the request body, or null when it already reported a
// failure (e.g. an unreadable attachment). A draftMsg being edited is deleted
// only after the new revision is stored, so a failure never loses content.
async function saveDraft(accountId, buildPayload, { draftMsg = null, setBusy } = {}) {
  setBusy(true, 'draft');
  try {
    const payload = await buildPayload();
    if (!payload) {
      setBusy(false);
      return;
    }
    await api(`/api/accounts/${accountId}/draft`, { method: 'POST', body: payload });
    if (draftMsg) {
      try {
        await api(`/api/messages/${draftMsg.id}?permanent=true`, { method: 'DELETE' });
        forgetDraft(draftMsg);
      } catch {
        // The new revision is stored; a leftover copy beats losing the draft
      }
    }
    toast(t('compose.draftSaved'), 'success');
    closeModal();
    syncDrafts(accountId);
  } catch (err) {
    toast(err.code === 'no_drafts' ? t('compose.noDrafts') : t('compose.draftFailed', { error: err.message }), 'error');
    setBusy(false);
  }
}

function openDraftCompose(msg) {
  openNewCompose({ draft: msg });
}

function formatAccountOption(acc) {
  return acc.name && acc.name !== acc.email ? `${acc.name} <${acc.email}>` : acc.email;
}

function fwdSubject(subject) {
  const s = (subject || '').trim();
  if (/^fwd?:/i.test(s)) return s;
  return `Fwd: ${s}`.trim();
}

function buildForwardBody(msg) {
  const from = (msg.from && msg.from[0]) || {};
  const fromLabel = from.name && from.address ? `${from.name} <${from.address}>` : (from.address || from.name || '');
  const to = (msg.to || []).map((a) => a.name || a.address).filter(Boolean).join(', ');
  const lines = [
    t('compose.forwardHeader'),
    `${t('newMail.from')}: ${fromLabel}`,
    `${t('compose.forwardedDate')}: ${fmtFull(msg.date)}`,
    `${t('compose.subject')}: ${msg.subject || ''}`,
    `${t('compose.to')}: ${to}`,
  ];
  return `${lines.join('\n')}\n\n${msg.bodyText || ''}`;
}

function openForwardCompose(msg) {
  openNewCompose({ forward: msg });
}

// filenameFromDisposition mirrors the server's RFC 5987 filename format so
// the .eml keeps the sanitized subject name Go picked.
function filenameFromDisposition(header) {
  if (!header) return '';
  const star = /filename\*\s*=\s*utf-8''([^;]+)/i.exec(header);
  if (star) {
    try {
      return decodeURIComponent(star[1].trim().replace(/^"|"$/g, ''));
    } catch {
      return '';
    }
  }
  const plain = /filename\s*=\s*"([^"]+)"/i.exec(header) || /filename\s*=\s*([^;]+)/i.exec(header);
  return plain ? plain[1].trim() : '';
}

async function openForwardAsAttachment(msg) {
  let res;
  try {
    res = await fetch(`/api/messages/${msg.id}/raw`, { credentials: 'same-origin' });
  } catch (err) {
    toast(t('compose.rawFailed', { error: err.message || String(err) }), 'error');
    return;
  }
  if (!res.ok) {
    let detail = String(res.status);
    try {
      const body = await res.json();
      if (body && body.error) detail = body.error;
    } catch {}
    toast(t('compose.rawFailed', { error: detail }), 'error');
    return;
  }
  const blob = await res.blob();
  if (blob.size > MAX_ATTACH_BYTES) {
    toast(t('compose.attachTooLarge'), 'error');
    return;
  }
  const name = filenameFromDisposition(res.headers.get('Content-Disposition'))
    || `${(msg.subject || `message-${msg.id}`).replace(/[/\\:*?"<>|\s]+/g, '-').replace(/^-+|-+$/g, '') || `message-${msg.id}`}.eml`;
  const file = new File([blob], name, { type: 'message/rfc822' });
  openNewCompose({ forward: msg, files: [file], inlineForward: false });
}

function openNewCompose({ draft = null, forward = null, files = [], inlineForward = true } = {}) {
  if (!state.accounts.length) {
    toast(t('newMail.noAccount'), 'error');
    showSetup({ first: false });
    return;
  }
  const preferredId = draft ? draft.accountId : forward ? forward.accountId : null;
  const activeId = preferredId && state.accounts.some((a) => a.id === preferredId)
    ? preferredId
    : state.sel && state.accounts.some((a) => a.id === state.sel.accountId)
      ? state.sel.accountId
      : state.accounts[0].id;
  const fromOptions = state.accounts.map((acc) => (
    `<option value="${acc.id}"${acc.id === activeId ? ' selected' : ''}>${esc(formatAccountOption(acc))}</option>`
  )).join('');

  const attachments = [];
  const root = $('modal-root');
  root.innerHTML = `
    <div class="modal-overlay">
      <div class="modal wide" role="dialog" aria-modal="true" aria-labelledby="compose-title">
        <div class="modal-head">
          <h2 id="compose-title">${esc(draft ? t('compose.editTitle') : forward ? t('compose.forwardTitle') : t('newMail.title'))}</h2>
          <button type="button" class="icon-btn" id="compose-close" title="${esc(t('common.cancel'))}" aria-label="${esc(t('common.cancel'))}">${icon('x', 16)}</button>
        </div>
        <form id="compose-form" novalidate>
          <div class="modal-body form">
            <label><span>${esc(t('newMail.from'))}</span>
              <select id="compose-from">${fromOptions}</select>
            </label>
            <label><span>${esc(t('compose.to'))}</span>
              <input id="compose-to" type="text" placeholder="${esc(t('newMail.toPlaceholder'))}" autocomplete="off" spellcheck="false">
            </label>
            <div class="field-group">
              <div class="field-head">
                <label for="compose-cc">${esc(t('compose.cc'))}</label>
                <div class="field-head-actions">
                  <button type="button" class="field-add-btn" id="compose-cc-add" title="${esc(t('compose.addCc'))}" aria-label="${esc(t('compose.addCc'))}">${icon('plus', 13)}<span>${esc(t('compose.addCc'))}</span></button>
                  <button type="button" class="field-add-btn" id="compose-bcc-toggle" title="${esc(t('newMail.showBcc'))}" aria-label="${esc(t('newMail.showBcc'))}">${icon('plus', 13)}<span>${esc(t('newMail.showBcc'))}</span></button>
                </div>
              </div>
              <div id="compose-cc-list" class="cc-input-list">
                <input id="compose-cc" class="compose-cc-input" type="text" placeholder="${esc(t('compose.ccPlaceholder'))}" autocomplete="off" spellcheck="false">
              </div>
            </div>
            <div class="field-group" id="compose-bcc-group" hidden>
              <div class="field-head">
                <label for="compose-bcc">${esc(t('newMail.bcc'))}</label>
                <button type="button" class="field-add-btn" id="compose-bcc-add" title="${esc(t('newMail.addBcc'))}" aria-label="${esc(t('newMail.addBcc'))}">${icon('plus', 13)}<span>${esc(t('newMail.addBcc'))}</span></button>
              </div>
              <div id="compose-bcc-list" class="cc-input-list">
                <input id="compose-bcc" class="compose-bcc-input" type="text" placeholder="${esc(t('newMail.bccPlaceholder'))}" autocomplete="off" spellcheck="false">
              </div>
            </div>
            <label><span>${esc(t('compose.subject'))}</span>
              <input id="compose-subject" type="text" placeholder="${esc(t('newMail.subjectPlaceholder'))}">
            </label>
            <div class="field-group">
              <label for="compose-text">${esc(t('compose.body'))}</label>
              ${composeEditorMarkup('compose-text', t('newMail.bodyPlaceholder'))}
            </div>
            <div id="compose-attachments" class="compose-atts" hidden></div>
          </div>
          <div class="modal-foot">
            <input type="file" id="compose-files" multiple hidden>
            <button type="button" class="text-btn compose-attach-btn" id="compose-attach" title="${esc(t('compose.attach'))}" aria-label="${esc(t('compose.attach'))}">${icon('paperclip', 15)}<span>${esc(t('compose.attach'))}</span></button>
            <button type="button" class="text-btn" id="compose-save-draft">${esc(t('compose.saveDraft'))}</button>
            <button type="button" class="text-btn" id="compose-cancel">${esc(t('common.cancel'))}</button>
            <button type="submit" class="primary-btn" id="compose-send">${esc(t('compose.send'))}</button>
          </div>
        </form>
      </div>
    </div>`;
  root.hidden = false;
  for (const id of ['compose-to', 'compose-cc', 'compose-bcc']) attachAutocomplete($(id));
  const editor = $('compose-text');
  setupComposeEditor(editor);
  if (draft) {
    $('compose-to').value = (draft.to || []).map((a) => a.address || a.name).filter(Boolean).join(', ');
    const draftCc = (draft.cc || []).map((a) => a.address || a.name).filter(Boolean).join(', ');
    if (draftCc) $('compose-cc').value = draftCc;
    $('compose-subject').value = draft.subject || '';
    editor.innerHTML = draft.bodyHtml ? sanitizeHtml(draft.bodyHtml) : textToHtml(draft.bodyText || '');
    focusEditorStart(editor);
  } else if (forward) {
    $('compose-subject').value = fwdSubject(forward.subject);
    if (inlineForward) editor.innerHTML = textToHtml(buildForwardBody(forward));
    $('compose-to').focus();
  } else {
    const sigMarkup = sigMarkupForAccount(activeId);
    editor.innerHTML = sigMarkup ? EMPTY_EDITABLE_LINE + sigMarkup : '';
    $('compose-to').focus();
  }

  const attBox = $('compose-attachments');
  const fileInput = $('compose-files');
  const attachBtn = $('compose-attach');
  const ccListBox = $('compose-cc-list');
  const ccAddBtn = $('compose-cc-add');
  const bccToggleBtn = $('compose-bcc-toggle');
  const bccGroup = $('compose-bcc-group');
  const bccListBox = $('compose-bcc-list');
  const bccAddBtn = $('compose-bcc-add');
  const modal = root.querySelector('.modal');

  function appendAddressRow(listBox, inputClass, placeholder, removeLabel) {
    if ($('compose-send')?.disabled) return;
    const row = document.createElement('div');
    row.className = 'cc-extra-row';
    row.innerHTML = `
      <input class="${inputClass}" type="text" placeholder="${esc(placeholder)}" autocomplete="off" spellcheck="false">
      <button type="button" class="icon-btn cc-remove-btn" title="${esc(removeLabel)}" aria-label="${esc(removeLabel)}">${icon('x', 14)}</button>`;
    listBox.appendChild(row);
    attachAutocomplete(row.querySelector('input'));
    row.querySelector('input')?.focus();
  }

  ccAddBtn.addEventListener('click', () => {
    appendAddressRow(ccListBox, 'compose-cc-input', t('compose.ccExtraPlaceholder'), t('compose.removeCc'));
  });
  bccToggleBtn.addEventListener('click', () => {
    if ($('compose-send')?.disabled) return;
    bccGroup.hidden = false;
    bccToggleBtn.hidden = true;
    $('compose-bcc').focus();
  });
  bccAddBtn.addEventListener('click', () => {
    appendAddressRow(bccListBox, 'compose-bcc-input', t('newMail.bccExtraPlaceholder'), t('newMail.removeBcc'));
  });
  for (const listBox of [ccListBox, bccListBox]) {
    listBox.addEventListener('click', (ev) => {
      const btn = ev.target.closest('.cc-remove-btn');
      if (!btn || btn.disabled) return;
      btn.closest('.cc-extra-row')?.remove();
    });
  }

  function renderAttachments() {
    if (!attachments.length) {
      attBox.hidden = true;
      attBox.innerHTML = '';
      return;
    }
    const total = attachments.reduce((sum, f) => sum + f.size, 0);
    attBox.hidden = false;
    attBox.innerHTML = `
      <div class="compose-att-summary">${esc(t('compose.attachSummary', { n: attachments.length, size: fmtSize(total) }))}</div>
      <div class="att-list">
        ${attachments.map((f, i) => `
          <span class="compose-att" title="${esc(f.name)}">
            ${icon('file', 14)}
            <span class="att-name">${esc(f.name)}</span>
            <span class="att-size">${fmtSize(f.size)}</span>
            <button type="button" class="compose-att-remove" data-att-idx="${i}" title="${esc(t('compose.removeAttach'))}" aria-label="${esc(t('compose.removeAttach'))}">${icon('x', 13)}</button>
          </span>`).join('')}
      </div>`;
  }

  function addFiles(fileList) {
    if ($('compose-send')?.disabled) return;
    let total = attachments.reduce((sum, f) => sum + f.size, 0);
    let overflow = false;
    for (const file of Array.from(fileList || [])) {
      if (total + file.size > MAX_ATTACH_BYTES) {
        overflow = true;
        continue;
      }
      attachments.push(file);
      total += file.size;
    }
    if (overflow) toast(t('compose.attachTooLarge'), 'error');
    renderAttachments();
  }

  attachBtn.addEventListener('click', () => fileInput.click());
  fileInput.addEventListener('change', () => {
    addFiles(fileInput.files);
    fileInput.value = '';
  });
  attBox.addEventListener('click', (ev) => {
    const btn = ev.target.closest('.compose-att-remove');
    if (!btn || btn.disabled) return;
    attachments.splice(Number(btn.dataset.attIdx), 1);
    renderAttachments();
  });

  let dragDepth = 0;
  modal.addEventListener('dragenter', (ev) => {
    if ($('compose-send')?.disabled || !ev.dataTransfer?.types?.includes('Files')) return;
    ev.preventDefault();
    dragDepth++;
    modal.classList.add('dragging');
  });
  modal.addEventListener('dragover', (ev) => {
    if ($('compose-send')?.disabled || !ev.dataTransfer?.types?.includes('Files')) return;
    ev.preventDefault();
    ev.dataTransfer.dropEffect = 'copy';
  });
  modal.addEventListener('dragleave', () => {
    if (dragDepth > 0 && --dragDepth === 0) modal.classList.remove('dragging');
  });
  modal.addEventListener('drop', (ev) => {
    ev.preventDefault();
    dragDepth = 0;
    modal.classList.remove('dragging');
    if (ev.dataTransfer?.files?.length) addFiles(ev.dataTransfer.files);
  });

  const overlay = root.querySelector('.modal-overlay');
  overlay.addEventListener('click', (ev) => {
    if (ev.target === overlay) closeModal();
  });
  $('compose-close').addEventListener('click', closeModal);
  $('compose-cancel').addEventListener('click', closeModal);

  const sendBtn = $('compose-send');
  const cancelBtn = $('compose-cancel');
  const saveDraftBtn = $('compose-save-draft');
  const fromSelect = $('compose-from');

  fromSelect.addEventListener('change', () => {
    const el = $('compose-text');
    if (!el) return;
    const sigHtml = sigMarkupForAccount(Number(fromSelect.value));
    const sigEl = el.querySelector('.compose-sig');
    if (sigEl) {
      if (sigHtml) sigEl.outerHTML = sigHtml;
      else sigEl.remove();
    } else if (sigHtml) {
      const spacer = editorText(el).trim() ? '' : EMPTY_EDITABLE_LINE;
      el.insertAdjacentHTML('beforeend', spacer + sigHtml);
    }
  });

  function setBusy(busy, action = 'send') {
    sendBtn.disabled = busy;
    cancelBtn.disabled = busy;
    saveDraftBtn.disabled = busy;
    attachBtn.disabled = busy;
    fromSelect.disabled = busy || !!draft;
    ccAddBtn.disabled = busy;
    bccToggleBtn.disabled = busy;
    bccAddBtn.disabled = busy;
    document.querySelectorAll('#compose-form .cc-remove-btn').forEach((b) => { b.disabled = busy; });
    document.querySelectorAll('#compose-attachments .compose-att-remove').forEach((b) => { b.disabled = busy; });
    sendBtn.textContent = busy && action !== 'draft' ? t('compose.sending') : t('compose.send');
    saveDraftBtn.textContent = busy && action === 'draft' ? t('compose.savingDraft') : t('compose.saveDraft');
  }

  if (draft) fromSelect.disabled = true;

  saveDraftBtn.addEventListener('click', () => {
    if (sendBtn.disabled) return;
    const accountId = Number(fromSelect.value);
    if (!accountId) {
      toast(t('newMail.noAccount'), 'error');
      return;
    }
    saveDraft(accountId, async () => {
      const collected = await collectNewComposePayload(attachments);
      return collected ? collected.payload : null;
    }, { draftMsg: draft, setBusy });
  });
  $('compose-form').addEventListener('submit', (ev) => submitNewCompose(attachments, ev, setBusy, draft));

  const restoreFrom = draft || (inlineForward ? forward : null);
  if (restoreFrom && Array.isArray(restoreFrom.attachments) && restoreFrom.attachments.length) {
    (async () => {
      for (const att of restoreFrom.attachments) {
        if (!$('compose-form')) return;
        try {
          const res = await fetch(`/api/attachments/${att.id}`, { credentials: 'same-origin' });
          if (!res.ok) throw new Error(String(res.status));
          const blob = await res.blob();
          attachments.push(new File([blob], att.filename, {
            type: att.contentType || blob.type || 'application/octet-stream',
          }));
        } catch {
          toast(t('compose.attachRestoreFailed', { name: att.filename }), 'error');
        }
        if ($('compose-form')) renderAttachments();
      }
    })();
  }
  if (files.length) addFiles(files);
}

async function collectNewComposePayload(attachments) {
  const toList = uniqueAddresses(parseAddressList($('compose-to').value));
  $('compose-to').value = toList.join(', ');

  const collectAddresses = (selector) => {
    const raw = [];
    for (const input of document.querySelectorAll(selector)) {
      const parsed = parseAddressList(input.value);
      input.value = parsed.join(', ');
      raw.push(...parsed);
    }
    return uniqueAddresses(raw);
  };
  const ccList = collectAddresses('#compose-cc-list .compose-cc-input');
  const bccList = collectAddresses('#compose-bcc-list .compose-bcc-input');

  const subject = trimInput($('compose-subject').value);
  $('compose-subject').value = subject;
  const body = collectEditorBody($('compose-text'));
  const payload = { to: toList, subject, text: body.text || '' };
  if (body.html) payload.html = body.html;
  if (ccList.length) payload.cc = ccList;
  if (bccList.length) payload.bcc = bccList;
  if (attachments.length) {
    const encoded = await encodeAttachments(attachments);
    if (!encoded) return null;
    if (encoded.length) payload.attachments = encoded;
  }
  return { payload, hasRecipient: toList.length + ccList.length + bccList.length > 0 };
}

async function submitNewCompose(attachments, ev, setBusy, draftMsg = null) {
  ev.preventDefault();
  const fromSelect = $('compose-from');
  const accountId = Number(fromSelect.value);
  if (!accountId) {
    toast(t('newMail.noAccount'), 'error');
    return;
  }
  if ($('compose-send').disabled) return;
  setBusy(true, 'send');
  const collected = await collectNewComposePayload(attachments);
  if (!collected) {
    setBusy(false);
    return;
  }
  if (!collected.hasRecipient) {
    setBusy(false);
    toast(t('newMail.noRecipient'), 'error');
    $('compose-to').focus();
    return;
  }
  try {
    await api(`/api/accounts/${accountId}/send`, { method: 'POST', body: collected.payload });
    toast(t('newMail.sent'), 'success');
    closeModal();
    if (draftMsg) {
      try {
        await api(`/api/messages/${draftMsg.id}?permanent=true`, { method: 'DELETE' });
        forgetDraft(draftMsg);
      } catch {
        // Sent already succeeded; dropping the stale draft is best-effort
      }
    }
    syncSentCopy(accountId);
    if (draftMsg) syncDrafts(accountId);
  } catch (err) {
    toast(t('compose.sendFailed', { error: err.message }), 'error');
    setBusy(false);
  }
}

// Attachments are fetched only when clicked — message detail carries metadata
// alone, so large files never slow down opening mail.
async function downloadAttachment(id, filename) {
  let res;
  try {
    res = await fetch(`/api/attachments/${id}`, { credentials: 'same-origin' });
  } catch {
    toast(t('reader.attachFailed'), 'error');
    return;
  }
  if (!res.ok) {
    toast(t('reader.attachFailed'), 'error');
    return;
  }
  const blob = await res.blob();
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename || 'attachment';
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 10000);
}

function renderReader(msg, { fade = true } = {}) {
  const view = $('reader-view');
  $('reader-empty').hidden = true;
  view.hidden = false;
  view.innerHTML = readerMarkup(msg);
  bindReaderEvents(view, msg);
  if (fade) {
    view.classList.remove('reader-fade');
    void view.offsetWidth;
    view.classList.add('reader-fade');
  }
}

// Cross-fade the swap when the browser supports view transitions; fall back
// to a plain fade-in elsewhere.
function swapReader(msg) {
  if (document.startViewTransition && !matchMedia('(prefers-reduced-motion: reduce)').matches) {
    document.startViewTransition(() => renderReader(msg, { fade: false }));
  } else {
    renderReader(msg);
  }
}

async function openMessage(id) {
  const seq = ++state.readerSeq;
  state.currentGroup = null;
  state.currentThread = null;
  state.threadMsgs = [];
  state.openMsgId = null;
  state.openMsg = null;
  const view = $('reader-view');
  // Keep the previous message on screen while the next one loads instead of
  // blanking the pane — clearing and repainting on every switch reads as a
  // hard flash.
  const switching = !view.hidden && !!state.current && state.current.subject !== undefined;
  state.current = { id };
  state.allowImages = false;
  document.querySelectorAll('.msg.selected').forEach((el) => el.classList.remove('selected'));
  const row = document.querySelector(`.msg[data-id="${id}"]`);
  if (row) {
    row.classList.add('selected');
    row.scrollIntoView({ block: 'nearest' });
  }
  document.body.classList.add('reading');
  $('reader-empty').hidden = true;
  view.hidden = false;
  if (!switching) {
    view.innerHTML = `<div class="reader-loading"><span class="spinner"></span>${esc(t('reader.loading'))}</div>`;
  }
  try {
    const msg = await api(`/api/messages/${id}`);
    if (seq !== state.readerSeq) return;
    state.current = msg;
    swapReader(msg);
    if (!msg.seen) markSeen(msg);
  } catch (err) {
    if (seq !== state.readerSeq) return;
    view.innerHTML = `<div class="reader-loading">${t('reader.loadFailed', { error: esc(err.message) })}</div>`;
  }
}

async function moveSelection(delta) {
  if (!state.sel || !state.messages.length) return;
  if (state.threadView && !isSearching() && !isUnifiedSel() && !isStarredSel()) {
    const list = state.threads;
    if (!list.length) return;
    let idx = state.currentThread ? list.findIndex((t) => t.threadKey === state.currentThread.threadKey) : -1;
    if (idx < 0) idx = delta > 0 ? -1 : list.length;
    if (idx + delta >= list.length) {
      if ($('btn-more').hidden || state.loading) return;
      await loadMore();
      const after = state.threads;
      const last = after[after.length - 1];
      if (last && (!state.currentThread || last.threadKey !== state.currentThread.threadKey)) openThread(last.threadKey);
      return;
    }
    const next = list[idx + delta];
    if (next) openThread(next.threadKey);
    return;
  }
  if (state.groupBySender && !isSearching()) {
    // In grouped mode the arrows step through sender rows; with no group
    // open ArrowDown lands on the first row and ArrowUp on the last.
    const groups = groupMessages();
    if (!groups.length) return;
    let idx = groups.findIndex((g) => g.key === state.currentGroup);
    if (idx < 0) idx = delta > 0 ? -1 : groups.length;
    if (idx + delta >= groups.length) {
      if ($('btn-more').hidden || state.loading) return;
      await loadMore();
      const after = groupMessages();
      const last = after[after.length - 1];
      if (last && last.key !== state.currentGroup) openGroup(last.key);
      return;
    }
    const next = groups[idx + delta];
    if (next) openGroup(next.key);
    return;
  }
  let idx = state.current ? state.messages.findIndex((m) => m.id === state.current.id) : -1;
  if (idx < 0) idx = delta > 0 ? -1 : state.messages.length;
  if (idx + delta >= state.messages.length) {
    if ($('btn-more').hidden || state.loading) return;
    const currentId = state.current.id;
    await loadMore();
    idx = state.messages.findIndex((m) => m.id === currentId);
    if (idx < 0) return;
  }
  const next = state.messages[idx + delta];
  if (next) openMessage(next.id);
}

function markSeen(msg) {
  api(`/api/messages/${msg.id}/flags`, { method: 'POST', body: { seen: true } })
    .then(() => {
      msg.seen = true;
      const rowMsg = state.messages.find((m) => m.id === msg.id);
      if (rowMsg) rowMsg.seen = true;
      for (const m of state.threadMsgs) if (m.id === msg.id) m.seen = true;
      for (const th of state.threads) {
        const tm = th.messages.find((m) => m.id === msg.id);
        if (!tm) continue;
        tm.seen = true;
        th.unread = Math.max(0, (th.unread || 0) - 1);
      }
      document.querySelector(`.msg[data-id="${msg.id}"]`)?.classList.remove('unread');
      adjustUnread(msg, -1);
      if (state.groupBySender) {
        renderMessages();
        if (state.currentGroup) renderGroupView();
      }
      if (isThreadView()) {
        renderMessages();
        const summary = $('reader-view').querySelector('.thread-summary');
        if (summary && state.currentThread) summary.textContent = threadSummary(state.currentThread);
      }
    })
    .catch(() => { /* leave unread */ });
}

function adjustUnread(msg, delta) {
  const list = state.mailboxes.get(msg.accountId) || [];
  const mb = list.find((m) => m.id === msg.mailboxId);
  if (mb) mb.unread = Math.max(0, (mb.unread || 0) + delta);
  const acc = state.accounts.find((a) => a.id === msg.accountId);
  if (acc) acc.unread = Math.max(0, (acc.unread || 0) + delta);
  if (isUnifiedSel()) {
    updateMailboxSub();
  } else if (state.sel && state.sel.accountId === msg.accountId && mb && state.sel.mailbox.id === mb.id) {
    state.sel.mailbox = mb;
    updateMailboxSub();
  }
  renderSidebar();
}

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

// ---------- account setup ----------

function setupError(message) {
  const el = $('setup-error');
  el.hidden = false;
  el.textContent = message;
}

// Gmail rejects plain-password IMAP/SMTP logins; on failure show the exact
// app-password recipe instead of only the raw IMAP error.
function setupGmailError(raw) {
  const el = $('setup-error');
  const appPw = 'https://myaccount.google.com/apppasswords';
  const twofaUrl = 'https://myaccount.google.com/signinoptions/two-step-verification';
  const docs = `${state.lang === 'zh' ? 'https://pigeon.pages.dev/zh' : 'https://pigeon.pages.dev'}/docs/providers/#gmail`;
  const twofa = `<a href="${twofaUrl}" target="_blank" rel="noopener">${esc(t('setup.gmail2faLink'))}</a>`;
  const link = `<a href="${appPw}" target="_blank" rel="noopener">${esc(t('setup.gmailLink'))}</a>`;
  const authish = /login|auth|credential|password/i.test(raw);
  const steps = authish
    ? `<ol><li>${t('setup.gmailFail2fa', { twofa })}</li>` +
      `<li>${t('setup.gmailFailAppPw', { link })}</li>` +
      `<li>${esc(t('setup.gmailFailUse'))}</li></ol>`
    : '';
  el.innerHTML = `<strong>${esc(t('setup.gmailFailTitle'))}</strong>${steps}` +
    `<p>${t('setup.gmailFailMore', { docs: `<a href="${docs}" target="_blank" rel="noopener">${esc(t('setup.gmailFailDocs'))}</a>` })}</p>` +
    `<p class="setup-error-detail">${esc(t('setup.gmailFailDetail', { error: raw }))}</p>`;
  el.hidden = false;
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
  $('setup-esc-hint').hidden = first;
  clearSetupError();
  setTimeout(() => $('setup-email').focus(), 30);
}

function renderPwToggle() {
  const btn = $('btn-toggle-password');
  const visible = $('setup-password').type === 'text';
  btn.innerHTML = icon(visible ? 'eyeOff' : 'eye', 17);
  btn.title = t(visible ? 'setup.hidePassword' : 'setup.showPassword');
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
  state.webmailFor = '';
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
  setDetectHint(`<span class="spinner"></span> ${esc(t('setup.detecting'))}`);
  try {
    const res = await api('/api/detect?email=' + encodeURIComponent(email));
    if (seq !== state.detectSeq) return null;
    state.detectedFor = email;
    autofillServers(res);
    let text = esc(t('setup.detected', { provider: res.provider || t('setup.providerFallback') }));
    if (res.source === 'guess') {
      text = esc(t('setup.guess', {
        provider: res.provider ? t('setup.providerParen', { provider: res.provider }) : '',
      }));
    }
    if (res.helpUrl) {
      text += ` · <a href="${esc(res.helpUrl)}" target="_blank" rel="noopener">${esc(t('setup.helpLink'))}</a>`;
    }
    setDetectHint(text);
    return res;
  } catch (err) {
    if (seq !== state.detectSeq || err.status === 401) return null;
    setDetectHint(esc(t('setup.detectFailed')));
    return null;
  }
}

const WEBMAIL = {
  '163.com': ['webmail.netease', 'https://mail.163.com/', 'webmail.hintNetease'],
  '126.com': ['webmail.netease', 'https://mail.126.com/', 'webmail.hintNetease'],
  'yeah.net': ['webmail.netease', 'https://mail.yeah.net/', 'webmail.hintNetease'],
  '188.com': ['webmail.netease', 'https://mail.188.com/', 'webmail.hintNetease'],
  'qq.com': ['webmail.qq', 'https://mail.qq.com/', 'webmail.hintQQ'],
  'vip.qq.com': ['webmail.qq', 'https://mail.qq.com/', 'webmail.hintQQ'],
  'foxmail.com': ['webmail.foxmail', 'https://mail.qq.com/', 'webmail.hintQQ'],
};

const GMAIL_DOMAINS = new Set(['gmail.com', 'googlemail.com']);
const CORP_DOMAINS = new Set(['corp.netease.com']);

function emailDomain(email) {
  const at = email.lastIndexOf('@');
  return at < 0 ? '' : email.slice(at + 1).toLowerCase();
}

// NetEase and Tencent reject plain account passwords over standard IMAP;
// open their webmail once per dialog so users can enable IMAP and create an
// app-specific password. Gmail needs an app password too, but it is created
// in Google account settings, so only link there.
async function copyToClipboard(text) {
  if (navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch { /* fall back to execCommand below */ }
  }
  const ta = document.createElement('textarea');
  ta.value = text;
  ta.setAttribute('readonly', '');
  ta.style.position = 'fixed';
  ta.style.opacity = '0';
  document.body.appendChild(ta);
  ta.select();
  let ok = false;
  try { ok = document.execCommand('copy'); } catch { /* ignore */ }
  ta.remove();
  return ok;
}

function maybeOpenWebmail(email) {
  const hint = $('setup-webmail');
  const domain = emailDomain(email);
  const info = WEBMAIL[domain];
  if (!domain || (!GMAIL_DOMAINS.has(domain) && !CORP_DOMAINS.has(domain) && !info)) {
    hint.hidden = true;
    state.webmailFor = '';
    return;
  }
  // Blurring the email field fires this again; re-rendering would swap the
  // copy button out mid-click.
  if (state.webmailFor === email) return;
  state.webmailFor = email;
  if (CORP_DOMAINS.has(domain)) {
    hint.textContent = t('setup.corpHint');
    hint.hidden = false;
    return;
  }
  if (GMAIL_DOMAINS.has(domain)) {
    const appPwUrl = 'https://myaccount.google.com/apppasswords';
    const twofa = `<a href="https://myaccount.google.com/signinoptions/two-step-verification" target="_blank" rel="noopener">${esc(t('setup.gmail2faLink'))}</a>`;
    const link = `<a href="${appPwUrl}" target="_blank" rel="noopener">${esc(t('setup.gmailLink'))}</a>`;
    hint.innerHTML = t('setup.gmailHint', { link, twofa }) +
      `<span class="copy-url-row"><a class="copy-url" href="${appPwUrl}" target="_blank" rel="noopener">${esc(appPwUrl)}</a>` +
      `<button type="button" class="copy-url-btn" aria-label="${esc(t('setup.copyLink'))}" title="${esc(t('setup.copyLink'))}">${icon('copy', 15)}</button></span>`;
    hint.hidden = false;
    hint.querySelector('.copy-url-btn').addEventListener('click', async (ev) => {
      const btn = ev.currentTarget;
      const ok = await copyToClipboard(appPwUrl);
      if (ok) {
        btn.classList.add('copied');
        btn.innerHTML = icon('check', 15);
        setTimeout(() => {
          btn.classList.remove('copied');
          btn.innerHTML = icon('copy', 15);
        }, 1500);
      }
      toast(t(ok ? 'setup.copied' : 'setup.copyFailed'), ok ? 'success' : 'error');
    });
    return;
  }
  const [nameKey, url, hintKey] = info;
  const link = `<a href="${esc(url)}" target="_blank" rel="noopener">${esc(t('webmail.link', { name: t(nameKey) }))}</a>`;
  let openedNow = false;
  if (state.webmailOpenedFor !== domain) {
    state.webmailOpenedFor = domain;
    const win = window.open(url, '_blank');
    openedNow = !!win;
    if (win) { try { win.opener = null; } catch { /* cross-origin */ } }
  }
  hint.innerHTML = (openedNow ? t('setup.webmailOpened', { link }) : t('setup.webmailNeeded', { link })) +
    esc(t(hintKey));
  hint.hidden = false;
}

function setupBusy(busy, label) {
  const btn = $('setup-submit');
  btn.disabled = busy;
  btn.innerHTML = busy ? `<span class="spinner" style="border-top-color:#fff"></span>${esc(label || t('setup.busy'))}` : esc(t('setup.submit'));
}

async function afterLogin(accountId) {
  hideSetup();
  state.accounts = await api('/api/accounts');
  await loadMailboxes();
  $('app').hidden = false;
  renderSidebar();
  const list = state.mailboxes.get(accountId) || [];
  state.expandedAccounts.add(accountId);
  renderSidebar();
  const mb = list.find(isInbox) || list.find((m) => !isNoselect(m));
  if (mb) await selectMailbox(accountId, mb);
  else toast(t('toast.accountAdded'), 'success');
}

async function submitSetup(ev) {
  ev.preventDefault();
  clearSetupError();
  const email = trimInput($('setup-email').value);
  const password = trimInput($('setup-password').value);
  $('setup-email').value = email;
  $('setup-password').value = password;
  if (!email || !email.includes('@')) return setupError(t('setup.emailRequired'));
  if (!password) return setupError(t('setup.passwordRequired'));

  let imapHost = trimInput($('setup-imap-host').value);
  let smtpHost = trimInput($('setup-smtp-host').value);
  // Auto-filled server settings are re-detected on every submit so stale
  // guesses from a previous attempt never get reused.
  const autoServers = $('setup-imap-host').dataset.auto === '1' && $('setup-smtp-host').dataset.auto === '1';
  if (!imapHost || !smtpHost || autoServers) {
    setupBusy(true, t('setup.busyDetect'));
    await runDetect(email);
    setupBusy(false);
    imapHost = trimInput($('setup-imap-host').value);
    smtpHost = trimInput($('setup-smtp-host').value);
    if (!imapHost || !smtpHost) {
      $('setup-advanced').open = true;
      return setupError(t('setup.detectFailedManual'));
    }
  }

  setupBusy(true, t('setup.busyConnect'));
  let account = null;
  try {
    account = await api('/api/accounts', {
      method: 'POST',
      body: {
        email,
        password,
        name: trimInput($('setup-name').value),
        username: trimInput($('setup-username').value),
        imapHost,
        imapPort: Number($('setup-imap-port').value) || 0,
        imapSecurity: $('setup-imap-sec').value,
        smtpHost,
        smtpPort: Number($('setup-smtp-port').value) || 0,
        smtpSecurity: $('setup-smtp-sec').value,
      },
    });
    setupBusy(true, t('setup.busySync'));
    await api(`/api/accounts/${account.id}/sync`, { method: 'POST', body: {} });
  } catch (err) {
    if (account) {
      try { await api(`/api/accounts/${account.id}`, { method: 'DELETE' }); } catch { /* ignore */ }
    }
    setupBusy(false);
    if (err.status === 401) return;
    if (GMAIL_DOMAINS.has(emailDomain(email))) return setupGmailError(err.message);
    return setupError(t('setup.loginFailed', { error: err.message }));
  }
  setupBusy(false);
  toast(t('toast.loggedIn', { email }), 'success');
  try {
    await afterLogin(account.id);
  } catch (err) {
    if (err.status !== 401) toast(t('toast.listLoadFailed', { error: err.message }), 'error');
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

// One-time upgrade path: swap a token saved by older versions for an
// HttpOnly session cookie, then scrub it from localStorage.
async function migrateStoredToken() {
  const token = localStorage.getItem('pigeon.token');
  if (!token) return;
  try {
    await fetch('/api/session', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'same-origin',
      body: JSON.stringify({ token }),
    });
    localStorage.removeItem('pigeon.token');
  } catch {
    // network error: keep the token and retry on the next load
  }
}

async function signOutBrowser() {
  try {
    await fetch('/api/session', { method: 'DELETE', credentials: 'same-origin' });
  } catch { /* reload regardless */ }
  window.location.reload();
}

async function submitAuth(ev) {
  ev.preventDefault();
  const token = trimInput($('auth-token').value);
  $('auth-token').value = token;
  if (!token) return;
  let res;
  try {
    res = await fetch('/api/session', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'same-origin',
      body: JSON.stringify({ token }),
    });
  } catch {
    showAuth(t('auth.connectFailed'));
    return;
  }
  if (!res.ok) {
    showAuth(res.status === 401 ? t('auth.invalidToken') : t('auth.connectFailed'));
    return;
  }
  try {
    await enterApp();
    await loadSettings();
    $('auth-overlay').hidden = true;
    $('auth-token').value = '';
  } catch (err) {
    showAuth(err.status === 401 ? t('auth.invalidToken') : (err.message || t('auth.connectFailed')));
  }
}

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

function revertSettingsDraft() {
  const draft = settingsDraft;
  if (!draft) return;
  if (state.lang !== draft.lang) changeLang(draft.lang);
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

function changeLang(lang) {
  if (!$('modal-root').hidden) closeModal();
  if (state.selectMode) exitSelectMode();
  if (state.groupSelectMode) exitGroupSelectMode();
  state.lang = lang === 'zh' ? 'zh' : 'en';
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
    if (savedLang === 'en' || savedLang === 'zh') patch.lang = savedLang;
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
  if (settings.lang === 'en' || settings.lang === 'zh') changeLang(settings.lang);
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

// ---------- wiring ----------

function bindStatic() {
  $('btn-theme').addEventListener('click', () => {
    applyTheme(document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark');
  });
  $('btn-add-account').addEventListener('click', () => showSetup({ first: false }));
  $('btn-settings').addEventListener('click', openSettings);
  $('settings-close').addEventListener('click', doneSettings);
  $('btn-signout').addEventListener('click', signOutBrowser);
  for (const btn of document.querySelectorAll('[data-settings-tab]')) {
    btn.addEventListener('click', () => switchSettingsTab(btn.dataset.settingsTab));
  }
  $('settings-accounts').addEventListener('change', (ev) => {
    if (ev.target.matches('[data-acct-name]')) saveAccountName(ev.target);
    if (ev.target.matches('[data-acct-signature]')) saveAccountSignature(ev.target);
  });
  $('settings-lock').addEventListener('change', (ev) => {
    if (ev.target.matches('[data-acct-lock]')) toggleAccountLock(ev.target);
  });
  $('btn-toggle-settings-password').addEventListener('click', () => {
    const input = $('settings-password');
    input.type = input.type === 'password' ? 'text' : 'password';
    renderSettingsPwToggle();
  });
  $('settings-password').addEventListener('keydown', (ev) => {
    if (ev.key === 'Enter') {
      ev.preventDefault();
      doneSettings();
    }
  });
  $('settings-accounts').addEventListener('keydown', (ev) => {
    if (ev.key === 'Enter' && ev.target.matches('[data-acct-name]')) ev.target.blur();
  });
  $('settings-lang').addEventListener('change', (ev) => {
    changeLang(ev.target.value);
  });
  $('settings-refresh').addEventListener('change', (ev) => setRefreshInterval(Number(ev.target.value)));
  $('settings-server-sync').addEventListener('change', (ev) => {
    state.serverSyncMs = Number(ev.target.value);
  });
  $('settings-notify').addEventListener('change', async (ev) => {
    const input = ev.target;
    if (!input.checked) {
      state.notifyNewMail = false;
      return;
    }
    const ok = await ensureNotificationPermission();
    if (!ok) {
      input.checked = false;
      state.notifyNewMail = false;
      toast(t('settings.notifyDenied'), 'error');
      return;
    }
    state.notifyNewMail = true;
  });
  $('settings-images-banner').addEventListener('change', (ev) => {
    state.autoLoadImages = ev.target.checked;
    if (state.current) renderReader(state.current, { fade: false });
    else if (state.currentGroup) renderGroupView();
    else if (state.currentThread) renderThreadView();
  });
  $('settings-group-sender').addEventListener('change', (ev) => {
    state.groupBySender = ev.target.checked;
    if (state.currentGroup) closeReader();
    renderMessages();
  });
  $('settings-thread-view').addEventListener('change', (ev) => {
    state.threadView = ev.target.checked;
    reloadForThreadView();
  });
  $('settings-unified-inbox').addEventListener('change', async (ev) => {
    state.unifiedInbox = ev.target.checked;
    renderSidebar();
    if (!state.unifiedInbox && isUnifiedSel()) {
      const target = findInbox();
      if (target) await selectMailbox(target.accountId, target.mailbox);
    }
  });
  $('btn-compose').addEventListener('click', openNewCompose);
  $('btn-compose-mobile').addEventListener('click', () => {
    document.body.classList.remove('sidebar-open');
    openNewCompose();
  });
  $('btn-sync').addEventListener('click', (ev) => syncCurrent(ev.currentTarget));
  $('btn-select').addEventListener('click', () => {
    if (state.selectMode) exitSelectMode(); else enterSelectMode();
  });
  $('bulk-cancel').addEventListener('click', exitSelectMode);
  $('bulk-all').addEventListener('change', toggleSelectAll);
  $('bulk-delete').addEventListener('click', () => requestBulkDelete(false));
  $('bulk-delete-permanent').addEventListener('click', () => requestBulkDelete(true));
  $('bulk-archive').addEventListener('click', requestBulkArchive);
  $('btn-more').addEventListener('click', () => loadMore());
  $('btn-menu').addEventListener('click', () => document.body.classList.toggle('sidebar-open'));
  $('sidebar-scrim').addEventListener('click', () => document.body.classList.remove('sidebar-open'));

  $('search-form').addEventListener('submit', (ev) => {
    ev.preventDefault();
    beginSearch();
  });
  $('search-input').addEventListener('keydown', (ev) => {
    if (ev.key !== 'Enter' || ev.isComposing || ev.keyCode === 229) return;
    ev.preventDefault();
    beginSearch();
  });
  $('search-clear').addEventListener('click', () => exitSearch());
  for (const id of ['search-input', 'search-from', 'search-subject', 'search-since', 'search-until', 'search-body']) {
    $(id).addEventListener('input', updateSearchClear);
  }
  $('search-clear').innerHTML = icon('x', 16);

  $('accounts').addEventListener('click', (ev) => {
    const starredEntry = ev.target.closest('[data-starred]');
    if (starredEntry) {
      selectStarred();
      document.body.classList.remove('sidebar-open');
      return;
    }
    const unifiedEntry = ev.target.closest('[data-unified]');
    if (unifiedEntry) {
      selectUnified();
      document.body.classList.remove('sidebar-open');
      return;
    }
    const syncBtn = ev.target.closest('[data-account-sync]');
    if (syncBtn) {
      syncAccount(Number(syncBtn.dataset.accountSync));
      return;
    }
    const head = ev.target.closest('[data-account-toggle]');
    if (head) {
      toggleAccount(Number(head.dataset.accountToggle));
      return;
    }
    const li = ev.target.closest('.mailbox');
    if (!li) return;
    const accountId = Number(li.dataset.account);
    const mailbox = (state.mailboxes.get(accountId) || []).find((m) => m.id === Number(li.dataset.mailbox));
    if (mailbox) selectMailbox(accountId, mailbox);
    document.body.classList.remove('sidebar-open');
  });

  $('accounts').addEventListener('keydown', (ev) => {
    if (ev.key !== 'Enter' && ev.key !== ' ') return;
    const starredEntry = ev.target.closest('[data-starred]');
    if (starredEntry) {
      ev.preventDefault();
      selectStarred();
      return;
    }
    const unifiedEntry = ev.target.closest('[data-unified]');
    if (unifiedEntry) {
      ev.preventDefault();
      selectUnified();
      return;
    }
    const head = ev.target.closest('[data-account-toggle]');
    if (!head) return;
    ev.preventDefault();
    toggleAccount(Number(head.dataset.accountToggle));
  });

  document.addEventListener('keydown', (ev) => {
    if (ev.key !== 'Escape') return;
    if (!$('modal-root').hidden) {
      if (!state.bulkRunning) closeModal();
      return;
    }
    if (!$('settings-overlay').hidden) {
      revertSettingsDraft();
      closeSettings();
      return;
    }
    if (!$('setup-overlay').hidden && !state.setupFirstRun) {
      hideSetup();
      return;
    }
    if (state.selectMode && !state.bulkRunning) {
      exitSelectMode();
      return;
    }
    if (state.groupSelectMode && !state.bulkRunning) {
      exitGroupSelectMode();
      return;
    }
    if (isSearching()) exitSearch();
  });

  document.addEventListener('keydown', (ev) => {
    if (ev.key !== '/' || ev.ctrlKey || ev.metaKey || ev.altKey) return;
    if (!$('modal-root').hidden || !$('settings-overlay').hidden || !$('setup-overlay').hidden || !$('auth-overlay').hidden || $('app').hidden) return;
    const el = document.activeElement;
    if (el && (el.isContentEditable || el.tagName === 'INPUT' || el.tagName === 'TEXTAREA' || el.tagName === 'SELECT')) return;
    ev.preventDefault();
    $('search-input').focus();
  });

  document.addEventListener('keydown', (ev) => {
    if ((ev.key !== 'ArrowUp' && ev.key !== 'ArrowDown') || ev.altKey || ev.ctrlKey || ev.metaKey || ev.shiftKey) return;
    if (!state.sel) return;
    if (!$('setup-overlay').hidden || !$('settings-overlay').hidden || !$('auth-overlay').hidden || !$('modal-root').hidden) return;
    const el = document.activeElement;
    if (el && (el.isContentEditable || el.tagName === 'INPUT' || el.tagName === 'TEXTAREA' || el.tagName === 'SELECT')) return;
    ev.preventDefault();
    moveSelection(ev.key === 'ArrowDown' ? 1 : -1);
  });

  document.addEventListener('keydown', (ev) => {
    if (ev.key !== 'Delete' || ev.repeat || ev.altKey || ev.ctrlKey || ev.metaKey || ev.shiftKey) return;
    if (!state.sel) return;
    if (!$('setup-overlay').hidden || !$('settings-overlay').hidden || !$('auth-overlay').hidden || !$('modal-root').hidden || $('app').hidden) return;
    const el = document.activeElement;
    if (el && (el.isContentEditable || el.tagName === 'INPUT' || el.tagName === 'TEXTAREA' || el.tagName === 'SELECT')) return;
    if (state.selectMode) {
      if (state.selected.size) {
        ev.preventDefault();
        requestBulkDelete(false);
      }
      return;
    }
    if (state.groupSelectMode) {
      if (state.selected.size) {
        ev.preventDefault();
        requestBulkDelete(false);
      }
      return;
    }
    const target = state.current || (state.currentGroup ? state.openMsg : null);
    if (!target) return;
    ev.preventDefault();
    requestDelete(target.id);
  });

  $('message-list').addEventListener('click', (ev) => {
    if (state.selectMode) {
      const groupCheck = ev.target.closest('.group-row .msg-check');
      if (groupCheck) {
        toggleGroupSelected(groupCheck.closest('.group-row').dataset.gkey);
        return;
      }
      const row = ev.target.closest('.msg');
      if (row) {
        toggleSelected(Number(row.dataset.id));
        return;
      }
      // Group rows without a checkbox click keep their normal open behavior.
    }
    const star = ev.target.closest('[data-star]');
    if (star) {
      ev.stopPropagation();
      toggleStar(Number(star.dataset.star));
      return;
    }
    const del = ev.target.closest('[data-del]');
    if (del) {
      ev.stopPropagation();
      requestDelete(Number(del.dataset.del));
      return;
    }
    const thread = ev.target.closest('[data-tkey]');
    if (thread) {
      openThread(thread.dataset.tkey);
      return;
    }
    const group = ev.target.closest('[data-gkey]');
    if (group) {
      openGroup(group.dataset.gkey);
      return;
    }
    const row = ev.target.closest('.msg');
    if (row) openMessage(Number(row.dataset.id));
  });

  $('message-list').addEventListener('keydown', (ev) => {
    if (ev.key !== 'Enter' && ev.key !== ' ') return;
    if (ev.target.closest('button')) return;
    if (state.selectMode) {
      const grow = ev.target.closest('.group-row');
      if (grow) {
        ev.preventDefault();
        toggleGroupSelected(grow.dataset.gkey);
        return;
      }
      const row = ev.target.closest('.msg');
      if (row) {
        ev.preventDefault();
        toggleSelected(Number(row.dataset.id));
      }
      return;
    }
    const group = ev.target.closest('[data-gkey]');
    if (group) {
      ev.preventDefault();
      openGroup(group.dataset.gkey);
      return;
    }
    const thread = ev.target.closest('[data-tkey]');
    if (thread) {
      ev.preventDefault();
      openThread(thread.dataset.tkey);
      return;
    }
    const row = ev.target.closest('.msg');
    if (row) {
      ev.preventDefault();
      openMessage(Number(row.dataset.id));
    }
  });

  $('setup-form').addEventListener('submit', submitSetup);
  $('setup-cancel').addEventListener('click', () => hideSetup());
  $('auth-form').addEventListener('submit', submitAuth);
  $('btn-compose').querySelector('.btn-icon').innerHTML = icon('pen', 15);
  $('btn-compose-mobile').innerHTML = icon('pen', 17);
  $('btn-select').innerHTML = icon('select', 17);
  $('btn-sync').innerHTML = icon('refresh', 17);
  $('btn-menu').innerHTML = icon('menu', 17);
  $('reader-empty').querySelector('.empty-art').innerHTML = icon('mail', 40);

  $('btn-toggle-password').addEventListener('click', () => {
    const input = $('setup-password');
    input.type = input.type === 'password' ? 'text' : 'password';
    renderPwToggle();
  });
  renderPwToggle();

  document.addEventListener('blur', (ev) => {
    const el = ev.target;
    if (!el || el.tagName !== 'INPUT' || !TRIM_INPUT_TYPES.has(el.type)) return;
    const trimmed = trimInput(el.value);
    if (trimmed !== el.value) el.value = trimmed;
  }, true);

  let detectTimer = null;
  $('setup-email').addEventListener('input', () => {
    clearTimeout(detectTimer);
    const value = trimInput($('setup-email').value);
    if (!value.includes('@')) return;
    detectTimer = setTimeout(() => {
      maybeOpenWebmail(value);
      if (value !== state.detectedFor) runDetect(value);
    }, 500);
  });
  $('setup-email').addEventListener('blur', () => {
    const value = trimInput($('setup-email').value);
    if (!value.includes('@')) return;
    maybeOpenWebmail(value);
    if (value !== state.detectedFor) runDetect(value);
  });
  for (const id of ['setup-imap-host', 'setup-imap-port', 'setup-imap-sec', 'setup-smtp-host', 'setup-smtp-port', 'setup-smtp-sec']) {
    $(id).addEventListener('input', () => { $(id).dataset.auto = '0'; });
  }
}

boot();