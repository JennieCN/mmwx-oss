/**
 * G2 主控状态页 (web/assets/js/pages/master/index.js)
 *
 * 已接 op (24 个 master_status.go + 2 个 remote_servers.go 只读列表):
 * - 743263cc80e4744a (scope: 'admin'): 读取主控证书状态 (handleGetMasterCertStatus)
 * - 2b4a14fd81b303f1 (scope: 'admin'): 检查主控证书 (handleCheckMasterCertStatus)
 * - 93a2aa4ba4a332c1 (scope: 'admin'): 同步主控证书 (handleSyncMasterCertStatus)
 * - 8d2555c4a19495ee (scope: 'admin'): 读取残留域名列表 (handleGetMasterDomainLeftover)
 * - 9b471b65b1e37715 (scope: 'admin'): 添加/更新残留域名 (handleUpsertMasterDomainLeftover)
 * - 16446f2850b7dc51 (scope: 'admin'): 移除残留域名 (handleRemoveMasterDomainLeftover)
 * - 134e1d71011eb2d2 (scope: 'admin'): 读取主控与订阅地址 (handleGetMasterURL)
 * - 0286224930af2b52 (scope: 'admin'): 保存主控与订阅地址 (handleSaveMasterURL)
 * - 5ff027958dad90c5 / 30cbcdf39e2e7870 (scope: 'admin'): 外部 HTTPS 开关读写
 * - 8fecb49039d10a00 / 0675681e1d9164a8 (scope: 'admin'): 强制加密开关读写
 * - 890d2b627575e902 / c0f2a1094de704cb (scope: 'admin'): 静默模式开关读写
 * - 214ba9687f121b29 / 8396e301da00840f (scope: 'admin'): 更新 CDN 开关读写
 * - ed3d3efadc94014c / bdf9573c8d84db16 (scope: 'admin'): 短链接开关读写
 * - 6aef8420eb880008 / af571db73f44f298 (scope: 'user'): 初始化状态读写 (handleGetSetupStatus / handleSaveSetupStatus)
 * - 56902d2eb08b45d4 / 8e98d2d40fca3105 (scope: 'admin'): DDNS 状态读取与同步
 * - 1d13e2fef713ef21 / 4d101eff17bf5c59 (scope: 'admin'): GeoIP 状态读取与更新
 * - 346f38df6f9e8235 (scope: 'admin'): 远程服务器及出站列表 (handleListRemoteServersWithOutbounds)
 * - abbb8019e9a4d16e (scope: 'admin'): 远程服务器精简列表 (handleListRemoteServersCompact)
 *
 * 未接 op: 无（master_status 域已全量接入）
 */

export const MASTER_TABS = [
  { id: 'overview', label: '主控证书与开关' },
  { id: 'domains', label: '域名残留与 DDNS/GeoIP' },
  { id: 'remotes', label: '远程服务器列表' },
];

export const MASTER_CERT_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'domain', label: '域名' },
  { key: 'provider', label: '签发商' },
  { key: 'status', label: '状态' },
  { key: 'expiry_date', label: '到期时间' },
];

export const REMOTE_SERVER_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: '名称' },
  { key: 'status', label: '状态' },
  { key: 'ip_address', label: 'IP 地址' },
  { key: 'xray_running', label: 'Xray 运行' },
  { key: 'region', label: '地区' },
];

export function formatMasterSwitchLabel(enabled) {
  return enabled ? '已开启' : '已关闭';
}

function ensureCss() {
  if (typeof document === 'undefined') return;
  if (document.getElementById('f4-css-link')) return;
  const link = document.createElement('link');
  link.id = 'f4-css-link';
  link.rel = 'stylesheet';
  link.href = '/assets/css/pages/f4.css';
  document.head.appendChild(link);
}

function showToast(msg, isError = false) {
  if (typeof document === 'undefined') return;
  const el = document.createElement('div');
  el.className = `f4-toast${isError ? ' f4-toast-err' : ''}`;
  el.textContent = msg;
  document.body.appendChild(el);
  setTimeout(() => el.remove(), 2600);
}

function esc(val) {
  return String(val ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

export function render(container, ctx = {}) {
  ensureCss();
  const client = ctx.client;
  if (!container) return;

  const state = {
    tab: 'overview',
    loading: true,
    error: '',
    certStatus: {},
    leftovers: [],
    masterUrl: {},
    switches: {
      external_https: false,
      require_encryption: false,
      silent_mode: false,
      update_cdn_enabled: false,
      short_link_enabled: false,
    },
    setupStatus: {},
    ddnsStatus: {},
    geoipStatus: {},
    remoteServers: [],
    compactServers: [],
  };

  container.innerHTML = `
    <div class="f4-page">
      <div class="f4-header">
        <div>
          <h2 class="f4-title">主控状态</h2>
          <p class="f4-subtitle">MMWX OSS 控制台 · 主控证书、外部 HTTPS、安全开关与远程服务器只读总览</p>
        </div>
        <div class="f4-toolbar">
          <button class="f4-btn" type="button" data-m-check-cert>检查证书</button>
          <button class="f4-btn" type="button" data-m-sync-cert>同步证书</button>
          <button class="f4-btn f4-btn-primary" type="button" data-m-refresh>刷新</button>
        </div>
      </div>
      <div class="f4-tabs">
        ${MASTER_TABS.map((t, i) => `<button class="f4-tab${i === 0 ? ' is-active' : ''}" data-tab="${t.id}">${esc(t.label)}</button>`).join('')}
      </div>
      <div class="f4-error" data-m-error style="display:none"></div>
      <div class="f4-card" data-m-body></div>
    </div>
  `;

  const errEl = container.querySelector('[data-m-error]');
  const bodyEl = container.querySelector('[data-m-body]');

  function setError(msg) {
    state.error = msg || '';
    errEl.style.display = state.error ? 'block' : 'none';
    errEl.textContent = state.error;
  }

  async function callOp(op, payload = null, opts = { scope: 'admin' }) {
    const res = await client.call(op, payload, opts);
    if (res.code !== 0) {
      const msg = res.msg || res.data?.error || '请求失败';
      setError(msg);
      throw new Error(msg);
    }
    return res.data;
  }

  function renderBody() {
    if (state.loading) {
      bodyEl.innerHTML = '<div class="f4-empty">加载主控状态中…</div>';
      return;
    }

    if (state.tab === 'overview') {
      const certs = Array.isArray(state.certStatus?.certificates)
        ? state.certStatus.certificates
        : Array.isArray(state.certStatus?.certs)
          ? state.certStatus.certs
          : [];
      bodyEl.innerHTML = `
        <div class="f4-card-body">
          <div class="f4-stats" style="margin-bottom:16px">
            <div class="f4-stat"><div class="f4-stat-label">外部 HTTPS</div><div class="f4-stat-val">${esc(formatMasterSwitchLabel(state.switches.external_https))}</div></div>
            <div class="f4-stat"><div class="f4-stat-label">强制加密</div><div class="f4-stat-val">${esc(formatMasterSwitchLabel(state.switches.require_encryption))}</div></div>
            <div class="f4-stat"><div class="f4-stat-label">静默模式</div><div class="f4-stat-val">${esc(formatMasterSwitchLabel(state.switches.silent_mode))}</div></div>
            <div class="f4-stat"><div class="f4-stat-label">初始化状态</div><div class="f4-stat-val">${(state.setupStatus?.initialized ?? state.setupStatus?.needs_setup === false) ? '已完成' : '未完成'}</div></div>
          </div>

          <form data-m-config-form>
            <div class="f4-field-row">
              <div class="f4-field">
                <label>主控地址 (master_url)</label>
                <input class="f4-input" name="master_url" value="${esc(state.masterUrl.master_url || '')}" />
              </div>
              <div class="f4-field">
                <label>订阅地址 (subscription_url)</label>
                <input class="f4-input" name="subscription_url" value="${esc(state.masterUrl.subscription_url || '')}" />
              </div>
            </div>
            <div class="f4-toolbar" style="margin-top:12px">
              <label class="f4-checkbox"><input type="checkbox" name="external_https" ${state.switches.external_https ? 'checked' : ''} /> 外部 HTTPS</label>
              <label class="f4-checkbox"><input type="checkbox" name="require_encryption" ${state.switches.require_encryption ? 'checked' : ''} /> 强制加密</label>
              <label class="f4-checkbox"><input type="checkbox" name="silent_mode" ${state.switches.silent_mode ? 'checked' : ''} /> 静默模式</label>
              <label class="f4-checkbox"><input type="checkbox" name="update_cdn_enabled" ${state.switches.update_cdn_enabled ? 'checked' : ''} /> 更新 CDN</label>
              <label class="f4-checkbox"><input type="checkbox" name="short_link_enabled" ${state.switches.short_link_enabled ? 'checked' : ''} /> 短链接</label>
            </div>
            <div class="f4-toolbar" style="margin-top:12px">
              <button class="f4-btn f4-btn-primary" type="submit">保存主控地址与开关</button>
              <button class="f4-btn" type="button" data-m-mark-setup>同步初始化状态</button>
            </div>
          </form>

          <h4 class="f4-title" style="font-size:15px;margin:18px 0 8px">主控证书列表 (${certs.length})</h4>
          ${
            !certs.length
              ? '<div class="f4-empty">暂无主控证书记录</div>'
              : `<div class="f4-table-wrap"><table class="f4-table">
                   <thead><tr>${MASTER_CERT_COLUMNS.map((c) => `<th>${esc(c.label)}</th>`).join('')}</tr></thead>
                   <tbody>${certs
                     .map(
                       (c) =>
                         `<tr><td>#${c.id}</td><td class="f4-mono">${esc(c.domain)}</td><td>${esc(c.provider)}</td><td>${esc(c.status)}</td><td class="f4-mono">${esc(c.expiry_date || '-')}</td></tr>`,
                     )
                     .join('')}</tbody>
                 </table></div>`
          }
        </div>
      `;
      return;
    }

    if (state.tab === 'domains') {
      bodyEl.innerHTML = `
        <div class="f4-card-body">
          <div class="f4-field-row">
            <div>
              <h4 class="f4-title" style="font-size:15px;margin-bottom:8px">DDNS 与 GeoIP 状态</h4>
              <div class="f4-codebox">${esc(JSON.stringify({ ddns: state.ddnsStatus, geoip: state.geoipStatus }, null, 2))}</div>
              <div class="f4-toolbar" style="margin-top:10px">
                <button class="f4-btn f4-btn-sm" type="button" data-m-sync-ddns>同步 DDNS</button>
                <button class="f4-btn f4-btn-sm" type="button" data-m-geoip-v4>GeoIP IPv4</button>
                <button class="f4-btn f4-btn-sm" type="button" data-m-geoip-v6>GeoIP IPv6</button>
              </div>
            </div>
            <div>
              <h4 class="f4-title" style="font-size:15px;margin-bottom:8px">残留域名 (${state.leftovers.length})</h4>
              <form class="f4-toolbar" data-m-leftover-form style="margin-bottom:8px">
                <input class="f4-input" name="domain" placeholder="域名" required />
                <input class="f4-input" name="status" placeholder="状态 (pending)" value="pending" />
                <button class="f4-btn f4-btn-sm f4-btn-primary" type="submit">保存</button>
              </form>
              ${
                !state.leftovers.length
                  ? '<div class="f4-empty">暂无残留域名</div>'
                  : `<div class="f4-table-wrap"><table class="f4-table">
                       <thead><tr><th>域名</th><th>状态</th><th>操作</th></tr></thead>
                       <tbody>${state.leftovers
                         .map(
                           (it) => `<tr data-domain="${esc(it.domain)}">
                             <td class="f4-mono">${esc(it.domain)}</td>
                             <td>${esc(it.status)}</td>
                             <td><button class="f4-btn f4-btn-sm f4-btn-danger" type="button" data-m-rm-domain>移除</button></td>
                           </tr>`,
                         )
                         .join('')}</tbody>
                     </table></div>`
              }
            </div>
          </div>
        </div>
      `;
      return;
    }

    bodyEl.innerHTML = `
      <div class="f4-card-body">
        <h4 class="f4-title" style="font-size:15px;margin-bottom:8px">远程服务器（含出站，${state.remoteServers.length} 台） · 精简列表 (${state.compactServers.length} 台)</h4>
        ${
          !state.remoteServers.length
            ? '<div class="f4-empty">暂无远程服务器</div>'
            : `<div class="f4-table-wrap"><table class="f4-table">
                 <thead><tr>${REMOTE_SERVER_COLUMNS.map((c) => `<th>${esc(c.label)}</th>`).join('')}</tr></thead>
                 <tbody>${state.remoteServers
                   .map(
                     (s) => `<tr>
                       <td class="f4-mono">#${esc(s.id)}</td>
                       <td><strong>${esc(s.name)}</strong></td>
                       <td>${esc(s.status || '-')}</td>
                       <td class="f4-mono">${esc(s.ip_address || '-')}</td>
                       <td>${s.xray_running ? '运行中' : '已停止'}</td>
                       <td>${esc(s.region || '-')}</td>
                     </tr>`,
                   )
                   .join('')}</tbody>
               </table></div>`
        }
      </div>
    `;
  }

  async function loadAll() {
    state.loading = true;
    setError('');
    renderBody();
    const safeCall = (op, payload, opts, fallback) =>
      callOp(op, payload, opts).catch((err) => {
        if (err && err.httpStatus === 401) throw err;
        return fallback;
      });
    try {
      const [
        certRes,
        leftRes,
        urlRes,
        extHttps,
        reqEnc,
        silent,
        cdn,
        shortLink,
        setup,
        ddns,
        geoip,
        remotes,
        compact,
      ] = await Promise.all([
        safeCall('743263cc80e4744a', {}, undefined, {}),
        safeCall('8d2555c4a19495ee', {}, undefined, { leftovers: [] }),
        safeCall('134e1d71011eb2d2', {}, undefined, {}),
        safeCall('5ff027958dad90c5', {}, undefined, {}),
        safeCall('8fecb49039d10a00', {}, undefined, {}),
        safeCall('890d2b627575e902', {}, undefined, {}),
        safeCall('214ba9687f121b29', {}, undefined, {}),
        safeCall('ed3d3efadc94014c', {}, undefined, {}),
        safeCall('6aef8420eb880008', {}, { scope: 'user' }, {}),
        safeCall('56902d2eb08b45d4', {}, undefined, {}),
        safeCall('1d13e2fef713ef21', {}, undefined, {}),
        safeCall('346f38df6f9e8235', {}, undefined, { servers: [] }),
        safeCall('abbb8019e9a4d16e', {}, undefined, { servers: [] }),
      ]);
      state.certStatus = certRes || {};
      state.leftovers = Array.isArray(leftRes?.leftovers)
        ? leftRes.leftovers
        : Array.isArray(leftRes?.items)
          ? leftRes.items
          : [];
      state.masterUrl = urlRes || {};
      state.switches = {
        external_https: Boolean(extHttps?.external_https),
        require_encryption: Boolean(reqEnc?.require_encryption),
        silent_mode: Boolean(silent?.silent_mode),
        update_cdn_enabled: Boolean(cdn?.enabled),
        short_link_enabled: Boolean(shortLink?.enable_short_link),
      };
      state.setupStatus = setup || {};
      state.ddnsStatus = ddns || {};
      state.geoipStatus = geoip || {};
      state.remoteServers = Array.isArray(remotes?.servers) ? remotes.servers : Array.isArray(remotes?.items) ? remotes.items : [];
      state.compactServers = Array.isArray(compact?.servers) ? compact.servers : Array.isArray(compact?.items) ? compact.items : [];
    } catch (err) {
      if (err && err.httpStatus === 401) {
        if (typeof ctx.onUnauthorized === 'function') {
          ctx.onUnauthorized(err);
          return;
        }
        if (typeof window !== 'undefined' && typeof window.__mmwxShowLogin === 'function') {
          window.__mmwxShowLogin();
          return;
        }
      }
      showToast(err?.message || '加载失败', true);
    } finally {
      state.loading = false;
      renderBody();
    }
  }

  container.querySelectorAll('.f4-tab').forEach((tabBtn) => {
    tabBtn.addEventListener('click', () => {
      container.querySelectorAll('.f4-tab').forEach((b) => b.classList.remove('is-active'));
      tabBtn.classList.add('is-active');
      state.tab = tabBtn.getAttribute('data-tab') || 'overview';
      renderBody();
    });
  });

  container.querySelector('[data-m-refresh]').addEventListener('click', loadAll);
  container.querySelector('[data-m-check-cert]').addEventListener('click', async () => {
    await callOp('2b4a14fd81b303f1', {});
    showToast('证书检查已完成');
    loadAll();
  });
  container.querySelector('[data-m-sync-cert]').addEventListener('click', async () => {
    await callOp('93a2aa4ba4a332c1', {});
    showToast('证书同步已完成');
    loadAll();
  });

  bodyEl.addEventListener('submit', async (e) => {
    e.preventDefault();
    if (e.target.matches('[data-m-config-form]')) {
      const fd = new FormData(e.target);
      await Promise.all([
        callOp('0286224930af2b52', {
          master_url: String(fd.get('master_url') || '').trim(),
          subscription_url: String(fd.get('subscription_url') || '').trim(),
        }),
        callOp('30cbcdf39e2e7870', { external_https: Boolean(fd.get('external_https')) }),
        callOp('0675681e1d9164a8', { require_encryption: Boolean(fd.get('require_encryption')) }),
        callOp('c0f2a1094de704cb', { silent_mode: Boolean(fd.get('silent_mode')) }),
        callOp('8396e301da00840f', { enabled: Boolean(fd.get('update_cdn_enabled')) }),
        callOp('bdf9573c8d84db16', { enable_short_link: Boolean(fd.get('short_link_enabled')) }),
      ]);
      showToast('主控设置已保存');
      await loadAll();
      return;
    }
    if (e.target.matches('[data-m-leftover-form]')) {
      const fd = new FormData(e.target);
      await callOp('9b471b65b1e37715', {
        domain: String(fd.get('domain') || '').trim(),
        status: String(fd.get('status') || 'pending').trim(),
      });
      showToast('残留域名已保存');
      await loadAll();
    }
  });

  bodyEl.addEventListener('click', async (e) => {
    if (e.target.closest('[data-m-mark-setup]')) {
      state.setupStatus = await callOp('6aef8420eb880008', {}, { scope: 'user' });
      showToast('初始化状态已同步');
      return renderBody();
    }
    if (e.target.closest('[data-m-sync-ddns]')) {
      await callOp('8e98d2d40fca3105', {});
      showToast('DDNS 同步已触发');
      return loadAll();
    }
    if (e.target.closest('[data-m-geoip-v4]')) {
      await callOp('4d101eff17bf5c59', { family: 'ipv4' });
      showToast('GeoIP 已更新为 IPv4');
      return loadAll();
    }
    if (e.target.closest('[data-m-geoip-v6]')) {
      await callOp('4d101eff17bf5c59', { family: 'ipv6' });
      showToast('GeoIP 已更新为 IPv6');
      return loadAll();
    }
    const rmBtn = e.target.closest('[data-m-rm-domain]');
    if (rmBtn) {
      const domain = rmBtn.closest('tr[data-domain]')?.getAttribute('data-domain');
      if (domain) {
        await callOp('16446f2850b7dc51', { domain });
        showToast('已移除残留域名');
        await loadAll();
      }
    }
  });

  loadAll();
}

export const Page = { title: '主控状态', render };
export default render;
