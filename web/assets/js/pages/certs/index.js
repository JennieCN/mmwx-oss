/**
 * MMWX OSS 控制台 - 证书管理页（F3 + G1 批次）
 *
 * 已接 op：
 * - 72869732a9fa1309 (scope:'admin', GET)    : 证书列表查询
 * - 219ebe2e21b1ad50 (scope:'admin', POST)   : 上传证书 (domain, cert_pem, key_pem, remote_server_id, ...)
 * - cfb579f5a1fcb8da (scope:'admin', POST)   : ACME 申请证书 (domain, include_root_domain, email, provider, challenge_mode, remote_server_id, dns_provider_id)
 * - bc529e266a88b533 (scope:'admin', POST)   : 部署证书 ({ id })
 * - fc9af22965e19902 (scope:'admin', DELETE) : 删除证书 ({ id })
 * - c62b514bb9499231 (scope:'admin', PATCH)  : 切换自动续签 (id, auto_renew)
 * - e0f44f252fad4fde (scope:'admin', PATCH)  : 切换自动部署 (id, auto_deploy)
 * - 5ff027958dad90c5 (scope:'admin', GET)    : 读取外部 HTTPS 配置
 * - 30cbcdf39e2e7870 (scope:'admin', PUT)    : 保存外部 HTTPS 配置 ({ external_https })
 * - 743263cc80e4744a (scope:'admin', GET)    : 读取主控证书状态
 * - 2b4a14fd81b303f1 (scope:'admin', POST)   : 检查主控证书状态
 * - 93a2aa4ba4a332c1 (scope:'admin', POST)   : 同步主控证书状态
 * - abbb8019e9a4d16e (scope:'admin', GET)    : 紧凑服务器列表
 * - def2ca7e98b054a9 (scope:'admin', POST)   : 创建 DNS 提供商 (name, provider_type, credentials)
 * - 4eab73551fc1285f (scope:'admin', PUT)    : 更新 DNS 提供商 (p:[id], q:{id}, body:{ name, provider_type, credentials })
 * - 781910862dc74875 (scope:'admin', DELETE) : 删除 DNS 提供商 (p:[id], q:{id})
 *
 * 未接 op（已核实后端语义）：
 * - 43289d1438de5fef (scope:'admin', POST, 无参): 规格书 unknown + 无进一步证据（有推断线索），
 *   后端 `handleCertificatesUnknownAction` 保留 honest stub（返回 { success: true, status: "todo", message: "ACME client not implemented" }），
 *   明确不接 UI。
 */

import { formatDeleteConfirm, filterItemsByQuery } from '../nodes/index.js';

export const CERTS_OPS = {
  LIST: '72869732a9fa1309',
  UPLOAD: '219ebe2e21b1ad50',
  REQUEST_ACME: 'cfb579f5a1fcb8da',
  DEPLOY: 'bc529e266a88b533',
  DELETE: 'fc9af22965e19902',
  TOGGLE_AUTO_RENEW: 'c62b514bb9499231',
  TOGGLE_AUTO_DEPLOY: 'e0f44f252fad4fde',
  GET_EXT_HTTPS: '5ff027958dad90c5',
  SAVE_EXT_HTTPS: '30cbcdf39e2e7870',
  MASTER_STATUS: '743263cc80e4744a',
  MASTER_CHECK: '2b4a14fd81b303f1',
  MASTER_SYNC: '93a2aa4ba4a332c1',
  COMPACT_SERVERS: 'abbb8019e9a4d16e',
  CREATE_DNS_PROVIDER: 'def2ca7e98b054a9',
  UPDATE_DNS_PROVIDER: '4eab73551fc1285f',
  DELETE_DNS_PROVIDER: '781910862dc74875',
};

export const CERTS_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'domain', label: '域名' },
  { key: 'provider', label: '签发方式', format: (v) => v || 'manual' },
  { key: 'status', label: '状态', format: (v) => v || 'unknown' },
  { key: 'expiry_date', label: '过期时间', format: (v) => v || '-' },
  { key: 'auto_renew', label: '自动续签', format: (v) => (v ? '开启' : '关闭') },
];

const VALID_CHALLENGE_MODES = new Set(['standalone', 'webroot', 'dns', 'manual']);

export function certStatusBadge(status) {
  const s = String(status || '').toLowerCase();
  if (s === 'valid' || s === 'active' || s === 'issued') {
    return { text: status, cls: 'f3-badge f3-badge-ok' };
  }
  if (s === 'expired' || s === 'error' || s === 'failed') {
    return { text: status, cls: 'f3-badge f3-badge-err' };
  }
  return { text: status || '未知', cls: 'f3-badge f3-badge-warn' };
}

export function buildAcmeRequestPayload(input = {}) {
  const domain = String(input.domain || '').trim();
  if (!domain) {
    throw new Error('域名不能为空');
  }
  const provider = String(input.provider || '').trim() || 'letsencrypt';
  const dnsProviderId = Number(input.dns_provider_id || 0) || 0;
  const remoteServerId = Number(input.remote_server_id || 0) || 0;
  const rawMode = String(input.challenge_mode || '').trim();
  const challengeMode = VALID_CHALLENGE_MODES.has(rawMode)
    ? rawMode
    : (dnsProviderId > 0 ? 'dns' : 'standalone');

  return {
    domain,
    include_root_domain: Boolean(input.include_root_domain),
    email: String(input.email || '').trim(),
    provider,
    challenge_mode: challengeMode,
    remote_server_id: remoteServerId,
    dns_provider_id: dnsProviderId,
  };
}

export function buildDeployCertificatePayload(id) {
  const num = Number(id);
  if (!Number.isInteger(num) || num <= 0) {
    throw new Error('无效的证书 ID');
  }
  return { id: num };
}

export function buildDnsProviderPayload(input = {}, { partial = false } = {}) {
  const name = String(input.name || '').trim();
  const providerType = String(input.provider_type || '').trim();
  if (!partial && (!name || !providerType)) {
    throw new Error('名称和提供商类型不能为空');
  }

  let credentials = {};
  if (typeof input.credentials === 'string') {
    const raw = input.credentials.trim();
    if (raw !== '') {
      try {
        credentials = JSON.parse(raw);
      } catch {
        throw new Error('凭据必须为合法 JSON');
      }
    }
  } else if (input.credentials && typeof input.credentials === 'object') {
    credentials = input.credentials;
  }

  return {
    name,
    provider_type: providerType,
    credentials,
  };
}

export function canDeployCertificate(cert) {
  if (!cert) return false;
  return Boolean(
    String(cert.cert_pem || '').trim() !== ''
      || cert.has_cert
      || String(cert.status || '').toLowerCase() === 'valid',
  );
}

export function mergeDnsProviders(serverProviders = [], localProviders = []) {
  const byId = new Map();
  for (const item of Array.isArray(serverProviders) ? serverProviders : []) {
    if (item && item.id != null) {
      byId.set(Number(item.id), item);
    }
  }
  for (const item of Array.isArray(localProviders) ? localProviders : []) {
    if (item && item.id != null) {
      if (item._deleted) {
        byId.delete(Number(item.id));
      } else {
        byId.set(Number(item.id), { ...(byId.get(Number(item.id)) || {}), ...item });
      }
    }
  }
  return Array.from(byId.values()).sort((a, b) => Number(a.id) - Number(b.id));
}

export function formatServerOptionLabel(server) {
  if (!server) return '';
  const ip = server.ip_address ? ` (${server.ip_address})` : '';
  return `#${server.id} ${server.name || '未命名服务器'}${ip}`;
}

function ensureF3Styles() {
  if (typeof document === 'undefined') return;
  if (!document.getElementById('f3-styles')) {
    const link = document.createElement('link');
    link.id = 'f3-styles';
    link.rel = 'stylesheet';
    link.href = '/assets/css/pages/f3.css';
    document.head.appendChild(link);
  }
}

function escapeHtml(val) {
  return String(val ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function showToast(message, ok = true) {
  if (typeof document === 'undefined') return;
  const el = document.createElement('div');
  el.className = `f3-toast ${ok ? 'f3-toast-ok' : 'f3-toast-err'}`;
  el.textContent = message;
  document.body.appendChild(el);
  setTimeout(() => el.remove(), 2600);
}

function handleRpcError(err) {
  if (err && err.httpStatus === 401) {
    if (typeof window !== 'undefined' && typeof window.__mmwxShowLogin === 'function') {
      window.__mmwxShowLogin();
    } else {
      console.error('未登录或登录已过期 (401)', err);
    }
  }
  const msg = err?.message || String(err);
  showToast(msg, false);
  return msg;
}

export function render(container, ctx = {}) {
  ensureF3Styles();
  const client = ctx.client;
  let certs = [];
  let servers = [];
  let localDnsPatches = [];
  let externalHttps = false;
  let masterStatus = null;
  let searchQuery = '';

  async function load() {
    container.innerHTML = `
      <div class="f3-page">
        <div class="f3-skeleton">
          <div class="f3-skeleton-bar" style="width:30%"></div>
          <div class="f3-skeleton-bar"></div>
          <div class="f3-skeleton-bar"></div>
        </div>
      </div>
    `;
    try {
      const [certRes, httpsRes, masterRes, srvRes] = await Promise.all([
        client.call(CERTS_OPS.LIST, {}, { scope: 'admin' }),
        client.call(CERTS_OPS.GET_EXT_HTTPS, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(CERTS_OPS.MASTER_STATUS, {}, { scope: 'admin' }).catch(() => ({ data: null })),
        client.call(CERTS_OPS.COMPACT_SERVERS, {}, { scope: 'admin' }).catch(() => ({ data: { servers: [] } })),
      ]);
      certs = certRes.data?.certificates || [];
      externalHttps = Boolean(httpsRes.data?.external_https);
      masterStatus = masterRes.data;
      servers = srvRes.data?.servers || [];
      draw();
    } catch (err) {
      const msg = handleRpcError(err);
      container.innerHTML = `
        <div class="f3-page">
          <div class="f3-error-card">
            <span>加载证书列表失败：${escapeHtml(msg)}</span>
            <button class="f3-btn" data-action="retry">重试</button>
          </div>
        </div>
      `;
      container.querySelector('[data-action="retry"]')?.addEventListener('click', load);
    }
  }

  function renderServerOptions(selectedId = 0) {
    const opts = [`<option value="0">本地主控 (0)</option>`];
    for (const s of servers) {
      const sel = Number(s.id) === Number(selectedId) ? ' selected' : '';
      opts.push(`<option value="${escapeHtml(s.id)}"${sel}>${escapeHtml(formatServerOptionLabel(s))}</option>`);
    }
    return opts.join('');
  }

  function openUploadModal() {
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">上传证书</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <form id="f3-cert-upload-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">域名 *</label>
              <input class="f3-input" name="domain" placeholder="例如 panel.example.com" required />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">联系邮箱</label>
              <input class="f3-input" name="email" type="email" placeholder="admin@example.com" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">目标服务器</label>
              <select class="f3-select" name="remote_server_id">${renderServerOptions(0)}</select>
            </div>
            <div class="f3-form-group">
              <label class="f3-label">部署目标</label>
              <input class="f3-input" name="deploy_target" placeholder="none / nginx / xray" value="none" />
            </div>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">证书公钥 (cert_pem) *</label>
            <textarea class="f3-textarea" name="cert_pem" placeholder="-----BEGIN CERTIFICATE-----" required></textarea>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">证书私钥 (key_pem) *</label>
            <textarea class="f3-textarea" name="key_pem" placeholder="-----BEGIN PRIVATE KEY-----" required></textarea>
          </div>
          <div class="f3-actions">
            <label class="f3-checkbox-row">
              <input type="checkbox" name="auto_renew" /> 自动续签
            </label>
            <label class="f3-checkbox-row">
              <input type="checkbox" name="auto_deploy" /> 自动部署
            </label>
          </div>
          <div id="f3-cert-err"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">上传</button>
          </div>
        </form>
      </div>
    `;
    document.body.appendChild(backdrop);

    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));

    const form = backdrop.querySelector('#f3-cert-upload-form');
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      const btn = form.querySelector('button[type="submit"]');
      const errBox = form.querySelector('#f3-cert-err');
      errBox.innerHTML = '';
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        const fd = new FormData(form);
        await client.call(
          CERTS_OPS.UPLOAD,
          {
            domain: String(fd.get('domain') || '').trim(),
            email: String(fd.get('email') || '').trim(),
            cert_pem: String(fd.get('cert_pem') || '').trim(),
            key_pem: String(fd.get('key_pem') || '').trim(),
            remote_server_id: Number(fd.get('remote_server_id') || 0) || 0,
            deploy_target: String(fd.get('deploy_target') || 'none').trim() || 'none',
            auto_renew: form.querySelector('[name="auto_renew"]').checked,
            auto_deploy: form.querySelector('[name="auto_deploy"]').checked,
          },
          { scope: 'admin' },
        );
        close();
        showToast('证书已上传');
        load();
      } catch (err) {
        const msg = handleRpcError(err);
        errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
      } finally {
        btn.disabled = false;
        btn.textContent = '上传';
      }
    });
  }

  function openAcmeModal() {
    const dnsList = mergeDnsProviders(masterStatus?.providers, localDnsPatches);
    const dnsOpts = [`<option value="0">不使用 DNS 提供商 (0)</option>`].concat(
      dnsList.map((p) => `<option value="${escapeHtml(p.id)}">#${escapeHtml(p.id)} ${escapeHtml(p.name)} (${escapeHtml(p.provider_type)})</option>`),
    ).join('');

    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">ACME 申请证书</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <form id="f3-acme-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">域名 *</label>
              <input class="f3-input" name="domain" placeholder="例如 *.example.com" required />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">联系邮箱</label>
              <input class="f3-input" name="email" type="email" placeholder="admin@example.com" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">CA 提供商</label>
              <select class="f3-select" name="provider">
                <option value="letsencrypt">letsencrypt</option>
                <option value="zerossl">zerossl</option>
                <option value="buypass">buypass</option>
              </select>
            </div>
            <div class="f3-form-group">
              <label class="f3-label">验证模式</label>
              <select class="f3-select" name="challenge_mode">
                <option value="standalone">standalone</option>
                <option value="webroot">webroot</option>
                <option value="dns">dns</option>
                <option value="manual">manual</option>
              </select>
            </div>
            <div class="f3-form-group">
              <label class="f3-label">目标服务器</label>
              <select class="f3-select" name="remote_server_id">${renderServerOptions(0)}</select>
            </div>
            <div class="f3-form-group">
              <label class="f3-label">DNS 提供商</label>
              <select class="f3-select" name="dns_provider_id">${dnsOpts}</select>
            </div>
          </div>
          <div class="f3-actions">
            <label class="f3-checkbox-row">
              <input type="checkbox" name="include_root_domain" /> 同时包含根域名 (include_root_domain)
            </label>
          </div>
          <div id="f3-acme-err"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">提交申请</button>
          </div>
        </form>
      </div>
    `;
    document.body.appendChild(backdrop);

    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));

    const form = backdrop.querySelector('#f3-acme-form');
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      const btn = form.querySelector('button[type="submit"]');
      const errBox = form.querySelector('#f3-acme-err');
      errBox.innerHTML = '';
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        const fd = new FormData(form);
        const payload = buildAcmeRequestPayload({
          domain: fd.get('domain'),
          email: fd.get('email'),
          provider: fd.get('provider'),
          challenge_mode: fd.get('challenge_mode'),
          remote_server_id: fd.get('remote_server_id'),
          dns_provider_id: fd.get('dns_provider_id'),
          include_root_domain: form.querySelector('[name="include_root_domain"]').checked,
        });
        await client.call(CERTS_OPS.REQUEST_ACME, payload, { scope: 'admin' });
        close();
        showToast('ACME 证书申请已提交');
        load();
      } catch (err) {
        if (err && err.httpStatus === 501) {
          close();
          showToast('已记录 ACME 申请（当前开源版未启用实时签发，状态已置为 pending）');
          load();
          return;
        }
        const msg = handleRpcError(err);
        errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
      } finally {
        btn.disabled = false;
        btn.textContent = '提交申请';
      }
    });
  }

  function openDnsProviderModal(existing = null) {
    const isEdit = Boolean(existing && existing.id);
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">${isEdit ? `编辑 DNS 提供商 #${escapeHtml(existing.id)}` : '新增 DNS 提供商'}</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <form id="f3-dns-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">名称 *</label>
              <input class="f3-input" name="name" value="${escapeHtml(existing?.name || '')}" placeholder="例如 cf-main" required />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">提供商类型 *</label>
              <input class="f3-input" name="provider_type" value="${escapeHtml(existing?.provider_type || 'cloudflare')}" placeholder="cloudflare / aliyun / dnspod" required />
            </div>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">凭据配置 (JSON)${isEdit ? ' — 留空保留现有凭据' : ''}</label>
            <textarea class="f3-textarea" name="credentials" placeholder='${isEdit ? '留空则保留现有凭据，修改请填写合法 JSON' : '{"api_token": "..."}'}'>${escapeHtml(
              existing?.credentials ? (typeof existing.credentials === 'string' ? existing.credentials : JSON.stringify(existing.credentials, null, 2)) : (isEdit ? '' : '{}'),
            )}</textarea>
          </div>
          <div id="f3-dns-err"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">${isEdit ? '保存更新' : '创建'}</button>
          </div>
        </form>
      </div>
    `;
    document.body.appendChild(backdrop);

    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));

    const form = backdrop.querySelector('#f3-dns-form');
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      const btn = form.querySelector('button[type="submit"]');
      const errBox = form.querySelector('#f3-dns-err');
      errBox.innerHTML = '';
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        const fd = new FormData(form);
        const rawCreds = String(fd.get('credentials') ?? '').trim();
        const payload = buildDnsProviderPayload({
          name: fd.get('name'),
          provider_type: fd.get('provider_type'),
          credentials: rawCreds,
        }, { partial: isEdit });

        if (isEdit) {
          const id = Number(existing.id);
          // 留空凭据时发送空字符串，后端 COALESCE(NULLIF(?, ''), credentials) 将保留现有凭据而不覆盖
          const reqPayload = rawCreds === '' ? { ...payload, credentials: '' } : payload;
          await client.call(CERTS_OPS.UPDATE_DNS_PROVIDER, reqPayload, {
            scope: 'admin',
            p: [id],
            q: { id },
          });
          localDnsPatches.push(rawCreds === '' ? { id, name: payload.name, provider_type: payload.provider_type } : { id, ...payload });
          showToast('DNS 提供商已更新');
        } else {
          const res = await client.call(CERTS_OPS.CREATE_DNS_PROVIDER, payload, { scope: 'admin' });
          const created = res.data || {};
          if (created.id != null) {
            localDnsPatches.push({
              id: created.id,
              name: created.name || payload.name,
              provider_type: created.provider_type || payload.provider_type,
              credentials: payload.credentials,
            });
          }
          showToast('DNS 提供商已创建');
        }
        close();
        load();
      } catch (err) {
        const msg = handleRpcError(err);
        errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
      } finally {
        btn.disabled = false;
        btn.textContent = isEdit ? '保存更新' : '创建';
      }
    });
  }

  function draw() {
    const filtered = filterItemsByQuery(certs, searchQuery, ['domain', 'provider', 'status']);
    const masterCertCount = Array.isArray(masterStatus?.certificates) ? masterStatus.certificates.length : certs.length;
    const dnsProviders = mergeDnsProviders(masterStatus?.providers, localDnsPatches);

    container.innerHTML = `
      <div class="f3-page">
        <div class="f3-header">
          <div>
            <h2 class="f3-title">证书管理</h2>
            <div class="f3-subtitle">共 ${certs.length} 张证书，关联服务器 ${servers.length} 台</div>
          </div>
          <div class="f3-actions">
            <button class="f3-btn f3-btn-primary" data-action="upload">新建 / 上传证书</button>
            <button class="f3-btn" data-action="acme">ACME 申请</button>
            <button class="f3-btn" data-action="check-master">检查主控证书</button>
            <button class="f3-btn" data-action="sync-master">同步主控证书</button>
            <button class="f3-btn" data-action="refresh">刷新</button>
          </div>
        </div>

        <div class="f3-summary-bar">
          <span>主控证书数：<strong>${escapeHtml(masterCertCount)}</strong></span>
          <span>主控状态：<strong>${escapeHtml(masterStatus?.status || '-')}</strong></span>
          <label class="f3-checkbox-row" style="margin-left:auto">
            <input type="checkbox" id="f3-ext-https" ${externalHttps ? 'checked' : ''} />
            启用外部 HTTPS 访问 (external_https)
          </label>
        </div>

        <div class="f3-toolbar">
          <input class="f3-search" type="search" placeholder="搜索域名 / 签发方式 / 状态…" value="${escapeHtml(searchQuery)}" />
        </div>

        ${filtered.length === 0
          ? `<div class="f3-table-wrap"><div class="f3-empty">暂无数据</div></div>`
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead>
                  <tr>
                    ${CERTS_COLUMNS.map((c) => `<th>${escapeHtml(c.label)}</th>`).join('')}
                    <th>自动部署</th>
                    <th>操作</th>
                  </tr>
                </thead>
                <tbody>
                  ${filtered.map((c) => {
                    const badge = certStatusBadge(c.status);
                    const deployable = canDeployCertificate(c);
                    return `
                      <tr>
                        <td>${escapeHtml(c.id)}</td>
                        <td class="f3-mono"><strong>${escapeHtml(c.domain)}</strong></td>
                        <td>${escapeHtml(c.provider || 'manual')}</td>
                        <td><span class="${badge.cls}">${escapeHtml(badge.text)}</span></td>
                        <td class="f3-mono">${escapeHtml(c.expiry_date || '-')}</td>
                        <td>
                          <button class="f3-btn f3-btn-sm" data-renew="${escapeHtml(c.id)}">${c.auto_renew ? '开启' : '关闭'}</button>
                        </td>
                        <td>
                          <button class="f3-btn f3-btn-sm" data-deploy="${escapeHtml(c.id)}">${c.auto_deploy ? '开启' : '关闭'}</button>
                        </td>
                        <td>
                          <div class="f3-row-actions">
                            <button class="f3-btn f3-btn-sm" data-deploy-now="${escapeHtml(c.id)}" ${deployable ? '' : 'disabled title="暂无可用证书公钥"'}>部署</button>
                            <button class="f3-btn f3-btn-sm f3-btn-danger" data-del="${escapeHtml(c.id)}">删除</button>
                          </div>
                        </td>
                      </tr>
                    `;
                  }).join('')}
                </tbody>
              </table>
            </div>`}

        <div class="f3-card" style="margin-top:16px">
          <div class="f3-header" style="margin-bottom:10px">
            <h3 class="f3-card-title" style="margin:0;border:none;padding:0">DNS 提供商配置</h3>
            <div class="f3-actions">
              <button class="f3-btn f3-btn-sm f3-btn-primary" data-action="dns-create">新增 DNS 提供商</button>
            </div>
          </div>
          ${dnsProviders.length === 0
            ? `<div class="f3-empty">暂无 DNS 提供商记录</div>`
            : `<div class="f3-table-wrap">
                <table class="f3-table">
                  <thead>
                    <tr>
                      <th>ID</th>
                      <th>名称</th>
                      <th>类型</th>
                      <th>操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    ${dnsProviders.map((p) => `
                      <tr>
                        <td>${escapeHtml(p.id)}</td>
                        <td><strong>${escapeHtml(p.name)}</strong></td>
                        <td class="f3-mono">${escapeHtml(p.provider_type)}</td>
                        <td>
                          <div class="f3-row-actions">
                            <button class="f3-btn f3-btn-sm" data-dns-edit="${escapeHtml(p.id)}">编辑</button>
                            <button class="f3-btn f3-btn-sm f3-btn-danger" data-dns-del="${escapeHtml(p.id)}">删除</button>
                          </div>
                        </td>
                      </tr>
                    `).join('')}
                  </tbody>
                </table>
              </div>`}
        </div>

        <div class="f3-card">
          <h3 class="f3-card-title">可用目标服务器（紧凑列表）</h3>
          ${servers.length === 0
            ? `<div class="f3-empty">暂无服务器</div>`
            : `<div class="f3-table-wrap">
                <table class="f3-table">
                  <thead>
                    <tr>
                      <th>ID</th>
                      <th>名称</th>
                      <th>IP 地址</th>
                      <th>域名</th>
                      <th>地区</th>
                      <th>状态</th>
                    </tr>
                  </thead>
                  <tbody>
                    ${servers.map((s) => `
                      <tr>
                        <td>${escapeHtml(s.id)}</td>
                        <td><strong>${escapeHtml(s.name)}</strong></td>
                        <td class="f3-mono">${escapeHtml(s.ip_address || '-')}</td>
                        <td class="f3-mono">${escapeHtml(s.domain || '-')}</td>
                        <td>${escapeHtml(s.region || '-')}</td>
                        <td>${escapeHtml(s.status || '-')}</td>
                      </tr>
                    `).join('')}
                  </tbody>
                </table>
              </div>`}
        </div>
      </div>
    `;

    container.querySelector('.f3-search')?.addEventListener('input', (e) => {
      const pos = e.target.selectionStart;
      searchQuery = e.target.value;
      draw();
      const nextInput = container.querySelector('.f3-search');
      if (nextInput) {
        nextInput.focus();
        if (typeof pos === 'number') nextInput.setSelectionRange(pos, pos);
      }
    });
    container.querySelector('[data-action="upload"]')?.addEventListener('click', openUploadModal);
    container.querySelector('[data-action="acme"]')?.addEventListener('click', openAcmeModal);
    container.querySelector('[data-action="refresh"]')?.addEventListener('click', load);
    container.querySelector('[data-action="dns-create"]')?.addEventListener('click', () => openDnsProviderModal(null));

    container.querySelector('[data-action="check-master"]')?.addEventListener('click', async (e) => {
      const btn = e.currentTarget;
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        await client.call(CERTS_OPS.MASTER_CHECK, {}, { scope: 'admin' });
        showToast('主控证书检查完成');
        load();
      } catch (err) {
        handleRpcError(err);
      } finally {
        btn.disabled = false;
        btn.textContent = '检查主控证书';
      }
    });

    container.querySelector('[data-action="sync-master"]')?.addEventListener('click', async (e) => {
      if (!confirm('确定同步主控证书状态？')) return;
      const btn = e.currentTarget;
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        await client.call(CERTS_OPS.MASTER_SYNC, {}, { scope: 'admin' });
        showToast('主控证书状态已同步');
        load();
      } catch (err) {
        handleRpcError(err);
      } finally {
        btn.disabled = false;
        btn.textContent = '同步主控证书';
      }
    });

    container.querySelector('#f3-ext-https')?.addEventListener('change', async (e) => {
      const nextVal = e.target.checked;
      try {
        await client.call(CERTS_OPS.SAVE_EXT_HTTPS, { external_https: nextVal }, { scope: 'admin' });
        externalHttps = nextVal;
        showToast('已保存');
      } catch (err) {
        e.target.checked = !nextVal;
        handleRpcError(err);
      }
    });

    container.querySelectorAll('[data-renew]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-renew'));
        const cert = certs.find((x) => Number(x.id) === id);
        if (!cert) return;
        btn.disabled = true;
        btn.textContent = '处理中…';
        try {
          await client.call(
            CERTS_OPS.TOGGLE_AUTO_RENEW,
            { id, auto_renew: !cert.auto_renew },
            { scope: 'admin' },
          );
          showToast('已保存');
          load();
        } catch (err) {
          handleRpcError(err);
          btn.disabled = false;
        }
      });
    });

    container.querySelectorAll('[data-deploy]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-deploy'));
        const cert = certs.find((x) => Number(x.id) === id);
        if (!cert) return;
        btn.disabled = true;
        btn.textContent = '处理中…';
        try {
          await client.call(
            CERTS_OPS.TOGGLE_AUTO_DEPLOY,
            { id, auto_deploy: !cert.auto_deploy },
            { scope: 'admin' },
          );
          showToast('已保存');
          load();
        } catch (err) {
          handleRpcError(err);
          btn.disabled = false;
        }
      });
    });

    container.querySelectorAll('[data-deploy-now]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-deploy-now'));
        const cert = certs.find((x) => Number(x.id) === id);
        if (!cert) return;
        if (!confirm(`确定部署证书「${cert.domain}」？`)) return;
        btn.disabled = true;
        btn.textContent = '处理中…';
        try {
          const payload = buildDeployCertificatePayload(id);
          await client.call(CERTS_OPS.DEPLOY, payload, { scope: 'admin' });
          showToast('证书已部署');
          load();
        } catch (err) {
          handleRpcError(err);
          btn.disabled = false;
          btn.textContent = '部署';
        }
      });
    });

    container.querySelectorAll('[data-del]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-del'));
        const cert = certs.find((x) => Number(x.id) === id);
        if (!cert) return;
        if (!confirm(formatDeleteConfirm(cert.domain))) return;
        btn.disabled = true;
        btn.textContent = '处理中…';
        try {
          await client.call(CERTS_OPS.DELETE, { id }, { scope: 'admin' });
          showToast('证书已删除');
          load();
        } catch (err) {
          handleRpcError(err);
          btn.disabled = false;
          btn.textContent = '删除';
        }
      });
    });

    container.querySelectorAll('[data-dns-edit]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const id = Number(btn.getAttribute('data-dns-edit'));
        const item = dnsProviders.find((x) => Number(x.id) === id);
        if (item) openDnsProviderModal(item);
      });
    });

    container.querySelectorAll('[data-dns-del]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-dns-del'));
        const item = dnsProviders.find((x) => Number(x.id) === id);
        if (!item) return;
        if (!confirm(formatDeleteConfirm(item.name))) return;
        btn.disabled = true;
        btn.textContent = '处理中…';
        try {
          await client.call(CERTS_OPS.DELETE_DNS_PROVIDER, null, {
            scope: 'admin',
            p: [id],
            q: { id },
          });
          localDnsPatches.push({ id, _deleted: true });
          showToast('DNS 提供商已删除');
          load();
        } catch (err) {
          handleRpcError(err);
          btn.disabled = false;
          btn.textContent = '删除';
        }
      });
    });
  }

  load();
}

export const Page = { title: '证书管理', render };
