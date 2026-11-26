(function () {
  'use strict';

  var currentScript = document.currentScript;
  if (!currentScript) return;
  var publicKey = (currentScript.getAttribute('data-public-key') || '').trim();
  if (!publicKey) {
    console.error('[OmniDesk] Missing data-public-key on widget script.');
    return;
  }
  if (document.getElementById('omnidesk-widget-host')) return;

  var apiBaseValue = currentScript.getAttribute('data-api-base') || '/api/v1';
  var apiBase = new URL(apiBaseValue, window.location.href).toString().replace(/\/$/, '');
  var storageKey = 'omnidesk:web-widget:' + publicKey;
  var state = {
    config: {},
    session: readSession(),
    messages: [],
    afterSequence: 0,
    polling: false,
    pollTimer: null,
    busy: false,
    selectedFiles: [],
  };

  var host = document.createElement('div');
  host.id = 'omnidesk-widget-host';
  host.style.position = 'fixed';
  host.style.zIndex = '2147483000';
  host.style.right = '20px';
  host.style.bottom = '20px';
  host.style.left = 'auto';
  document.body.appendChild(host);
  var shadow = host.attachShadow({ mode: 'open' });

  shadow.innerHTML = `
    <style>
      :host{all:initial;font-family:Inter,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;color:#172033}
      *{box-sizing:border-box}
      .launcher{width:60px;height:60px;border:0;border-radius:50%;background:var(--od-primary,#635bdb);color:#fff;box-shadow:0 8px 28px rgba(30,35,65,.24);cursor:pointer;display:flex;align-items:center;justify-content:center;font-size:25px;transition:transform .18s,box-shadow .18s}
      .launcher:hover{transform:translateY(-2px);box-shadow:0 11px 32px rgba(30,35,65,.3)}
      .launcher svg{width:27px;height:27px;fill:none;stroke:currentColor;stroke-width:2;stroke-linecap:round;stroke-linejoin:round}
      .panel{position:absolute;right:0;bottom:76px;width:min(370px,calc(100vw - 28px));height:min(590px,calc(100vh - 115px));min-height:390px;background:#fff;border:1px solid #e7eaf1;border-radius:18px;box-shadow:0 18px 60px rgba(20,29,54,.2);overflow:hidden;display:none;flex-direction:column}
      .panel.open{display:flex}
      .head{height:76px;flex:none;background:var(--od-primary,#635bdb);color:#fff;padding:15px 16px;display:flex;align-items:center;justify-content:space-between}
      .head-copy{min-width:0}.title{font-size:15px;font-weight:700;line-height:1.35}.subtitle{font-size:11px;opacity:.82;margin-top:4px}
      .close{width:32px;height:32px;border:0;border-radius:9px;background:rgba(255,255,255,.16);color:#fff;font-size:20px;cursor:pointer}
      .body{flex:1;min-height:0;display:flex;flex-direction:column;background:#f7f8fc}
      .welcome{padding:23px 19px;display:flex;flex-direction:column;gap:12px;overflow:auto}
      .welcome-card{background:#fff;border:1px solid #eceef4;border-radius:14px;padding:15px;font-size:13px;line-height:1.65;color:#465166;white-space:pre-wrap}
      .field{width:100%;height:42px;border:1px solid #e1e5ee;border-radius:9px;background:#fff;padding:0 12px;font:inherit;font-size:13px;outline:none;color:#172033}
      .field:focus,.composer textarea:focus{border-color:var(--od-primary,#635bdb);box-shadow:0 0 0 3px color-mix(in srgb,var(--od-primary,#635bdb) 13%,transparent)}
      .primary{height:43px;border:0;border-radius:9px;background:var(--od-primary,#635bdb);color:#fff;font-size:13px;font-weight:650;cursor:pointer;padding:0 16px}
      .primary:disabled{opacity:.55;cursor:wait}
      .messages{flex:1;overflow:auto;padding:16px 13px;display:flex;flex-direction:column;gap:12px;scroll-behavior:smooth}
      .message{max-width:86%;display:flex;flex-direction:column;gap:4px;align-self:flex-start}
      .message.mine{align-self:flex-end}
      .bubble{padding:10px 12px;border-radius:4px 13px 13px 13px;background:#fff;border:1px solid #e8ebf2;color:#354157;font-size:13px;line-height:1.6;white-space:pre-wrap;overflow-wrap:anywhere}
      .mine .bubble{background:var(--od-primary,#635bdb);border-color:var(--od-primary,#635bdb);color:#fff;border-radius:13px 4px 13px 13px}
      .meta{font-size:10px;color:#929bad;padding:0 3px}.mine .meta{text-align:right}
      .empty-note{margin:auto;text-align:center;color:#929bad;font-size:12px;padding:20px}
      .error{padding:7px 13px;color:#b42318;background:#fff1f0;border-top:1px solid #ffd7d2;font-size:11px;display:none}
      .composer{flex:none;background:#fff;border-top:1px solid #edf0f5;padding:11px 12px 9px}
      .composer-row{display:flex;gap:8px;align-items:flex-end}.attach{width:42px;height:42px;flex:none;border:1px solid #e1e5ee;border-radius:10px;background:#fff;color:#465166;cursor:pointer;font-size:19px}.file-input{display:none}.file-list{display:flex;gap:6px;flex-wrap:wrap;padding:0 0 8px}.file-chip{font-size:10px;background:#f0f2f8;border:1px solid #e1e5ee;border-radius:8px;padding:5px 8px;color:#465166;max-width:100%;overflow-wrap:anywhere}.image-preview{max-width:220px;max-height:180px;display:block;border-radius:9px;margin-top:6px;object-fit:contain}
      .composer textarea{width:100%;min-height:42px;max-height:110px;resize:none;border:1px solid #e1e5ee;border-radius:10px;padding:10px 11px;font:inherit;font-size:13px;line-height:1.45;outline:none;color:#172033}
      .send{width:42px;height:42px;flex:none;border:0;border-radius:10px;background:var(--od-primary,#635bdb);color:#fff;cursor:pointer;font-size:17px}
      .send:disabled{opacity:.5;cursor:wait}
      .foot{text-align:center;color:#a3aaba;font-size:9px;padding-top:8px}
      @media(max-width:480px){.panel{position:fixed;inset:8px;width:auto;height:auto;min-height:0;border-radius:16px}.launcher{width:56px;height:56px}}
    </style>
    <button class="launcher" type="button" aria-label="打开在线客服" title="在线客服">
      <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M20 11.5a7.5 7.5 0 0 1-7.5 7.5H6l-3 2v-6.5A7.5 7.5 0 1 1 20 11.5Z"/><path d="M8 10h8M8 14h5"/></svg>
    </button>
    <section class="panel" role="dialog" aria-label="在线客服" aria-modal="false">
      <header class="head"><div class="head-copy"><div class="title">在线客服</div><div class="subtitle">通常会尽快回复您</div></div><button class="close" type="button" aria-label="关闭">×</button></header>
      <div class="body">
        <div class="welcome">
          <div class="welcome-card">您好！欢迎咨询。请留下您的称呼和邮箱（选填），开始与客服沟通。</div>
          <input class="field visitor-name" type="text" maxlength="128" placeholder="您的称呼（选填）" autocomplete="name">
          <input class="field visitor-email" type="email" maxlength="254" placeholder="邮箱（选填）" autocomplete="email">
          <button class="primary start" type="button">开始咨询</button>
        </div>
        <div class="messages" aria-live="polite" style="display:none"></div>
        <div class="error" role="status"></div>
      </div>
      <form class="composer" style="display:none">
        <div class="file-list" aria-live="polite"></div>
        <input class="file-input" type="file" multiple accept="image/jpeg,image/png,image/webp,image/gif,application/pdf,text/plain,text/csv,application/vnd.openxmlformats-officedocument.wordprocessingml.document,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet,application/msword,application/vnd.ms-excel">
        <div class="composer-row"><button class="attach" type="button" aria-label="添加图片或文件" title="添加图片或文件">＋</button><textarea rows="1" maxlength="20000" placeholder="输入消息…" aria-label="输入消息"></textarea><button class="send" type="submit" aria-label="发送消息">➤</button></div>
        <div class="foot">支持图片、PDF、Word、Excel，单个文件最大 20 MB</div>
      </form>
    </section>`;

  var $ = function (selector) { return shadow.querySelector(selector); };
  var launcher = $('.launcher');
  var panel = $('.panel');
  var welcome = $('.welcome');
  var messages = $('.messages');
  var composer = $('.composer');
  var textarea = $('.composer textarea');
  var sendButton = $('.send');
  var attachButton = $('.attach');
  var fileInput = $('.file-input');
  var fileList = $('.file-list');
  var startButton = $('.start');
  var errorBox = $('.error');

  function readSession() {
    try {
      var value = window.sessionStorage.getItem(storageKey);
      return value ? JSON.parse(value) : null;
    } catch (_) { return null; }
  }
  function saveSession(value) {
    state.session = value;
    try { window.sessionStorage.setItem(storageKey, JSON.stringify(value)); } catch (_) { /* storage may be disabled */ }
  }
  function clearSession() {
    state.session = null;
    state.messages = [];
    state.afterSequence = 0;
    try { window.sessionStorage.removeItem(storageKey); } catch (_) { /* ignore */ }
  }
  function showError(message) {
    errorBox.textContent = message;
    errorBox.style.display = message ? 'block' : 'none';
  }
  function envelopeData(payload) {
    if (!payload || payload.code !== 'OK') {
      var error = new Error(payload && payload.message ? payload.message : '服务暂时不可用，请稍后重试。');
      error.code = payload && payload.code;
      throw error;
    }
    return payload.data;
  }
  async function api(path, options) {
    var opts = options || {};
    var headers = new Headers(opts.headers || {});
    if (opts.body !== undefined) headers.set('Content-Type', 'application/json');
    if (opts.token) headers.set('Authorization', 'Bearer ' + opts.token);
    var response = await fetch(apiBase + path, {
      method: opts.method || 'GET', headers: headers,
      body: opts.body === undefined ? undefined : JSON.stringify(opts.body),
      credentials: 'omit', cache: 'no-store', mode: 'cors',
    });
    var payload;
    try { payload = await response.json(); } catch (_) { payload = null; }
    if (!response.ok) {
      var error = new Error(payload && payload.message ? payload.message : '请求失败（' + response.status + '）');
      error.status = response.status;
      error.code = payload && payload.code;
      throw error;
    }
    return envelopeData(payload);
  }
  function applyConfig(config) {
    var widget = config && config.widget ? config.widget : (config || {});
    var title = typeof widget.title === 'string' && widget.title.trim() ? widget.title.trim() : '在线客服';
    var subtitle = typeof widget.subtitle === 'string' && widget.subtitle.trim() ? widget.subtitle.trim() : '通常会尽快回复您';
    var welcomeMessage = typeof widget.welcome_message === 'string' && widget.welcome_message.trim() ? widget.welcome_message : '您好！欢迎咨询。请留下您的称呼和邮箱（选填），开始与客服沟通。';
    var color = /^#[0-9a-f]{6}$/i.test(widget.primary_color || '') ? widget.primary_color : '#635bdb';
    var position = widget.position === 'left' ? 'left' : 'right';
    host.style.left = position === 'left' ? '20px' : 'auto';
    host.style.right = position === 'right' ? '20px' : 'auto';
    shadow.host.style.setProperty('--od-primary', color);
    $('.title').textContent = title;
    $('.subtitle').textContent = subtitle;
    $('.welcome-card').textContent = welcomeMessage;
    launcher.setAttribute('title', title);
    launcher.setAttribute('aria-label', '打开' + title);
    state.config = widget;
  }
  function renderMessages(items) {
    var known = new Set(state.messages.map(function (item) { return item.id; }));
    items.forEach(function (item) {
      if (!item || !item.id || known.has(item.id)) return;
      state.messages.push(item);
      known.add(item.id);
      state.afterSequence = Math.max(state.afterSequence, Number(item.sequence_no) || 0);
    });
    state.messages.sort(function (a, b) { return Number(a.sequence_no) - Number(b.sequence_no); });
    messages.replaceChildren();
    if (!state.messages.length) {
      var empty = document.createElement('div');
      empty.className = 'empty-note';
      empty.textContent = '会话已开始，您可以发送第一条消息。';
      messages.appendChild(empty);
      return;
    }
    state.messages.forEach(function (item) {
      var mine = item.sender_type === 'customer';
      var line = document.createElement('div');
      line.className = 'message' + (mine ? ' mine' : '');
      var bubble = document.createElement('div');
      bubble.className = 'bubble';
      bubble.textContent = item.content || (item.message_type === 'image' ? '[图片]' : '[暂不支持的消息类型]');
      var meta = document.createElement('div');
      meta.className = 'meta';
      var date = item.created_at ? new Date(item.created_at) : new Date();
      meta.textContent = (mine ? '我' : (item.sender_type === 'assistant' || item.sender_type === 'ai' ? 'AI 客服' : '客服')) + ' · ' + date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
      line.appendChild(bubble);
      line.appendChild(meta);
      messages.appendChild(line);
    });
    messages.scrollTop = messages.scrollHeight;
  }
  async function bootstrap() {
    var data = await api('/public/web/' + encodeURIComponent(publicKey) + '/bootstrap');
    applyConfig(data.config || {});
  }
  async function createSession() {
    if (state.busy) return;
    state.busy = true;
    startButton.disabled = true;
    showError('');
    try {
      var name = $('.visitor-name').value.trim();
      var email = $('.visitor-email').value.trim();
      var body = {};
      if (name) body.display_name = name;
      if (email) body.email = email;
      var data = await api('/public/web/' + encodeURIComponent(publicKey) + '/sessions', { method: 'POST', body: body });
      saveSession({ access_token: data.access_token, visitor_id: data.visitor_id, customer_id: data.customer_id, conversation_id: data.conversation_id, expires_at: data.expires_at });
      state.messages = [];
      state.afterSequence = 0;
      showConversation();
      await loadMessages();
      schedulePoll();
    } catch (error) {
      showError(error.message || '暂时无法开始会话，请稍后重试。');
    } finally {
      state.busy = false;
      startButton.disabled = false;
    }
  }
  function showConversation() {
    welcome.style.display = 'none';
    messages.style.display = 'flex';
    composer.style.display = 'block';
    textarea.focus();
  }
  function showWelcome() {
    welcome.style.display = 'flex';
    messages.style.display = 'none';
    composer.style.display = 'none';
  }
  async function loadMessages() {
    if (!state.session) return;
    var path = '/public/web/' + encodeURIComponent(publicKey) + '/conversations/' + encodeURIComponent(state.session.conversation_id) + '/messages?afterSequence=' + state.afterSequence + '&limit=100';
    var data = await api(path, { token: state.session.access_token });
    renderMessages(Array.isArray(data.items) ? data.items : []);
  }
  function schedulePoll() {
    if (state.pollTimer) window.clearTimeout(state.pollTimer);
    if (!state.session || !panel.classList.contains('open')) return;
    state.pollTimer = window.setTimeout(async function () {
      try { await loadMessages(); }
      catch (error) {
        if (error.status === 401 || error.status === 403 || error.status === 404) {
          stopPolling();
          clearSession();
          showWelcome();
          showError('会话已失效，请重新开始咨询。');
          return;
        }
      }
      schedulePoll();
    }, 2200);
  }
  function stopPolling() {
    if (state.pollTimer) window.clearTimeout(state.pollTimer);
    state.pollTimer = null;
  }
  function postVisitorMessage(content, clientMessageID) {
    return api('/public/web/' + encodeURIComponent(publicKey) + '/conversations/' + encodeURIComponent(state.session.conversation_id) + '/messages', {
      method: 'POST', token: state.session.access_token,
      headers: { 'Idempotency-Key': clientMessageID },
      body: { content: content, client_message_id: clientMessageID },
    });
  }
  async function sendMessage(event) {
    event.preventDefault();
    if (!state.session || state.busy) return;
    var content = textarea.value.trim();
    var files = state.selectedFiles.slice();
    if (!content && !files.length) return;
    state.busy = true;
    sendButton.disabled = true;
    showError('');
    var clientMessageID = window.crypto && window.crypto.randomUUID ? window.crypto.randomUUID() : 'od-' + Date.now() + '-' + Math.random().toString(16).slice(2);
    var body = content || '发送了附件';
    try {
      var message;
      try {
        message = await postVisitorMessage(body, clientMessageID);
      } catch (error) {
        // 会话可能刚被客服关闭：服务端会用这条消息重新激活会话。
        // 用同一幂等键重试，避免重复消息；不清除会话，客户可以继续使用原聊天窗口。
        if (error.status === 409 && error.code === 'CONVERSATION_CLOSED') {
          message = await postVisitorMessage(body, clientMessageID);
        } else {
          throw error;
        }
      }
      for (var i = 0; i < files.length; i++) {
        await uploadVisitorAttachment(message.id, files[i]);
      }
      textarea.value = '';
      textarea.style.height = '42px';
      state.selectedFiles = [];
      renderSelectedFiles();
      await loadMessages();
      schedulePoll();
    } catch (error) {
      if (error.status === 409 || error.code === 'CONVERSATION_CLOSED') {
        showError('会话暂时无法继续，请稍后重试。');
      } else {
        showError(error.message || '消息发送失败，请重试。');
      }
    } finally {
      state.busy = false;
      sendButton.disabled = false;
      textarea.focus();
    }
  }
  async function uploadVisitorAttachment(messageID, file) {
    var form = new FormData();
    form.append('file', file, file.name);
    var response = await fetch(apiBase + '/public/web/' + encodeURIComponent(publicKey) + '/conversations/' + encodeURIComponent(state.session.conversation_id) + '/messages/' + encodeURIComponent(messageID) + '/attachments', {
      method: 'POST',
      headers: { Authorization: 'Bearer ' + state.session.access_token },
      body: form,
      credentials: 'omit', cache: 'no-store', mode: 'cors',
    });
    var payload;
    try { payload = await response.json(); } catch (_) { payload = null; }
    if (!response.ok || !payload || payload.code !== 'OK') {
      throw new Error(payload && payload.message ? payload.message : '附件上传失败：' + file.name);
    }
    return payload.data;
  }
  function renderSelectedFiles() {
    fileList.replaceChildren();
    state.selectedFiles.forEach(function (file, index) {
      var chip = document.createElement('span');
      chip.className = 'file-chip';
      chip.textContent = file.name + ' (' + Math.ceil(file.size / 1024) + ' KB) ×';
      chip.title = '点击移除此文件';
      chip.style.cursor = 'pointer';
      chip.addEventListener('click', function () {
        state.selectedFiles.splice(index, 1);
        renderSelectedFiles();
      });
      fileList.appendChild(chip);
    });
  }
  function openPanel() {
    panel.classList.add('open');
    launcher.style.display = 'none';
    if (state.session) {
      showConversation();
      loadMessages().then(schedulePoll).catch(function (error) {
        if (error.status === 401 || error.status === 403 || error.status === 404) {
          clearSession(); showWelcome(); showError('会话已失效，请重新开始咨询。');
        } else showError(error.message || '暂时无法加载消息。');
      });
    } else showWelcome();
  }
  function closePanel() {
    panel.classList.remove('open');
    launcher.style.display = 'flex';
    stopPolling();
  }

  launcher.addEventListener('click', openPanel);
  $('.close').addEventListener('click', closePanel);
  startButton.addEventListener('click', createSession);
  composer.addEventListener('submit', sendMessage);
  attachButton.addEventListener('click', function () { fileInput.click(); });
  fileInput.addEventListener('change', function () {
    var incoming = Array.prototype.slice.call(fileInput.files || []);
    incoming.forEach(function (file) {
      if (file.size <= 0 || file.size > 20 * 1024 * 1024) { showError('文件大小必须在 1 字节至 20 MB 之间：' + file.name); return; }
      if (state.selectedFiles.length >= 5) { showError('一次最多选择 5 个文件。'); return; }
      state.selectedFiles.push(file);
    });
    fileInput.value = '';
    renderSelectedFiles();
  });
  textarea.addEventListener('input', function () {
    textarea.style.height = '42px';
    textarea.style.height = Math.min(textarea.scrollHeight, 110) + 'px';
  });
  textarea.addEventListener('keydown', function (event) {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      composer.requestSubmit();
    }
  });
  window.addEventListener('pagehide', stopPolling);

  bootstrap().catch(function (error) {
    panel.classList.add('open');
    launcher.style.display = 'none';
    showError('客服暂时无法连接，请稍后重试。');
    console.error('[OmniDesk] Widget bootstrap failed:', error);
  });
})();
