/**
 * G3 安全与基础设施管理页 (web/assets/js/pages/security/index.js)
 * 建议路由路径: #/admin/security
 *
 * 已接 op（共 29 个 + 2 个辅助只读查询 op）：
 *   安全策略、封禁与登录锁 (security.go, ScopeAdmin):
 *   - 11f2f40a135ff53d: 读取安全策略 JSON (handleGetSystemSettingJSON("security_settings"))
 *   - 401c6fc8baf6a4cb: 保存安全策略 JSON (handleSaveSystemSettingJSON("security_settings"))
 *   - 69b1c17cb76b2b26: 封禁列表 (handleListSecurityBans，辅助只读查询)
 *   - 02e7277fdfc64e55: 创建 IP 封禁 (handleCreateSecurityBan)
 *   - bba220683158926a: 解除 IP 封禁 (handleDeleteSecurityBan)
 *   - 731c972d30ee76ee: 保存封禁白名单配置 (handleSaveBanWhitelistConfig)
 *   - 86370649f9a86360: 登录锁定事件列表 (handleListLoginLocks)
 *   - 4102c0faed84dfd3: 解除登录锁定 (handleDeleteLoginLock)
 *
 *   防火墙白名单与令牌 (security.go, ScopeAdmin + ScopeUser):
 *   - 92d2d484a00526a4: 管理员查看防火墙白名单与配额 (handleGetFirewallWhitelist)
 *   - a684e2c9849f29d8: 保存防火墙白名单配置 (handleSaveFirewallWhitelistConfig)
 *   - 6fba54ff034f4f46: 管理员删除防火墙白名单条目 (handleDeleteFirewallWhitelist)
 *   - 37a9b590baad6b06: 获取我的防火墙令牌 (handleGetFirewallToken, user)
 *   - 5c6340345dc786d2: 轮换我的防火墙令牌 (handleRotateFirewallToken, user)
 *   - 1cc7ac4376e76a9a: 添加我的防火墙白名单 IP (handleAddMyFirewallWhitelist, user)
 *   - 396d292370cef1d5: 删除我的防火墙白名单 IP (handleDeleteMyFirewallWhitelist, user)
 *
 *   API 令牌与用户短码 (security.go, ScopeUser):
 *   - 376d9739d7595232: API 令牌列表 (handleListAPITokens, user)
 *   - 8a0b8a2364615757: 创建 API 令牌 (handleCreateAPIToken, user)
 *   - b84ba3e4b0060cbb: 删除 API 令牌 (handleDeleteAPIToken, user)
 *   - 4a4c2d9905013380: 获取用户 Token 与短码 (handleGetUserToken, user)
 *   - a80fedb976e53deb: 更新自定义用户短码 (handleUpdateUserToken, user)
 *
 *   基础设施杂项 (infra_misc.go, ScopeAdmin + 辅助查询 743263cc80e4744a):
 *   - 1b27b9c74100f34a: 反向隧道列表 (handleListReverseTunnels)
 *   - 92f8872c874e5b64: 删除反向隧道 (handleDeleteReverseTunnel)
 *   - a9a2509e762bfb03: 更新服务器分组排序 (handleUpdateServerGroupsOrder)
 *   - df31e44b2572eced: 创建联邦服务器分组 (handleCreateFederatedServerGroup)
 *   - 743263cc80e4744a: DNS 供应商列表 (handleListDNSProviders，辅助只读查询)
 *   - def2ca7e98b054a9: 创建 DNS 供应商 (handleCreateDNSProvider)
 *   - 4eab73551fc1285f: 更新 DNS 供应商 (handleUpdateDNSProvider)
 *   - 781910862dc74875: 删除 DNS 供应商 (handleDeleteDNSProvider)
 *   - d0b1b4ab10a3f7a1: 主控备份域名列表 (handleGetMasterBackupDomains)
 *   - 59ac52fd273804f9: 负载均衡引用查询 (handleGetLoadBalancerRefs)
 *   - c90a672999654ffc: 删除负载均衡引用 (handleDeleteLoadBalancerRef)
 *
 * 未接 op: 无（security.go 19 个 + infra_misc.go 10 个全部接入）。
 */

import {
  dataTable as uiDataTable,
  emptyState,
  errorState,
  escapeHtml,
  openModal,
  skeleton,
  toast,
} from '../../ui.js';

export const SUGGESTED_ROUTE = '#/admin/security';

export const SECURITY_TABS = [
  { id: 'bans_locks', label: '封禁与安全策略' },
  { id: 'firewall', label: '防火墙白名单' },
  { id: 'tokens', label: 'API 令牌与短码' },
  { id: 'infra', label: '基础设施杂项' },
];

export const BAN_COLUMNS = [
  { key: 'ip', label: 'IP 地址' },
  { key: 'reason', label: '封禁原因' },
  { key: 'permanent', label: '永久' },
  { key: 'fail_count', label: '失败次数' },
  { key: 'banned_at', label: '封禁时间' },
  { key: 'expires_at', label: '过期时间' },
  { key: 'actor', label: '操作者' },
];

export const LOCK_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'at', label: '时间' },
  { key: 'ip', label: 'IP' },
  { key: 'kind', label: '类型' },
  { key: 'username', label: '用户名' },
  { key: 'detail', label: '详情' },
];

export const FIREWALL_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'server_id', label: '服务器 ID' },
  { key: 'username', label: '用户' },
  { key: 'ip', label: 'IP' },
  { key: 'note', label: '备注' },
  { key: 'updated_at', label: '更新时间' },
];

export const API_TOKEN_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: '名称' },
  { key: 'created_at', label: '创建时间' },
  { key: 'last_used_at', label: '最近使用' },
];

export const DNS_PROVIDER_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: '名称' },
  { key: 'provider_type', label: '类型' },
  { key: 'updated_at', label: '更新时间' },
];

export const REVERSE_TUNNEL_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'hub_server_id', label: 'Hub 服务器' },
  { key: 'peer_server_id', label: 'Peer 服务器' },
  { key: 'addr', label: '地址' },
  { key: 'created_at', label: '创建时间' },
];

export const OPS = {
  GET_SEC_SETTINGS: '11f2f40a135ff53d',
  SAVE_SEC_SETTINGS: '401c6fc8baf6a4cb',
  LIST_BANS: '69b1c17cb76b2b26',
  CREATE_BAN: '02e7277fdfc64e55',
  DELETE_BAN: 'bba220683158926a',
  SAVE_BAN_WHITELIST: '731c972d30ee76ee',
  LIST_LOCKS: '86370649f9a86360',
  DELETE_LOCK: '4102c0faed84dfd3',

  GET_FW_WHITELIST: '92d2d484a00526a4',
  SAVE_FW_CONFIG: 'a684e2c9849f29d8',
  DELETE_FW_ENTRY: '6fba54ff034f4f46',
  GET_FW_TOKEN: '37a9b590baad6b06',
  ROTATE_FW_TOKEN: '5c6340345dc786d2',
  ADD_MY_FW_ENTRY: '1cc7ac4376e76a9a',
  DELETE_MY_FW_ENTRY: '396d292370cef1d5',

  LIST_API_TOKENS: '376d9739d7595232',
  CREATE_API_TOKEN: '8a0b8a2364615757',
  DELETE_API_TOKEN: 'b84ba3e4b0060cbb',
  GET_USER_TOKEN: '4a4c2d9905013380',
  UPDATE_USER_TOKEN: 'a80fedb976e53deb',

  LIST_REVERSE_TUNNELS: '1b27b9c74100f34a',
  DELETE_REVERSE_TUNNEL: '92f8872c874e5b64',
  REORDER_SERVER_GROUPS: 'a9a2509e762bfb03',
  CREATE_FED_GROUP: 'df31e44b2572eced',
  LIST_DNS_PROVIDERS: '743263cc80e4744a',
  CREATE_DNS_PROVIDER: 'def2ca7e98b054a9',
  UPDATE_DNS_PROVIDER: '4eab73551fc1285f',
  DELETE_DNS_PROVIDER: '781910862dc74875',
  GET_BACKUP_DOMAINS: 'd0b1b4ab10a3f7a1',
  GET_LB_REFS: '59ac52fd273804f9',
  DELETE_LB_REF: 'c90a672999654ffc',
};

export function parseWhitelistLines(raw) {
  return String(raw || '')
    .split(/[\n,，]+/)
    .map((s) => s.trim())
    .filter(Boolean);
}

export function confirmSecurityActionText(action, target) {
  return `确认执行「${action}」操作，目标: ${target || '-'}？`;
}

function ensureCss() {
  if (typeof document === 'undefined') return;
  if (document.getElementById('g3-css-link')) return;
  const link = document.createElement('link');
  link.id = 'g3-css-link';
  link.rel = 'stylesheet';
  link.href = '/assets/css/pages/g3.css';
  document.head.appendChild(link);
}

export function render(container, ctx = {}) {
  ensureCss();
  if (!container) return;
  const rawClient = ctx.client;
  const client = rawClient
    ? {
        call: async (op, payload = null, opts = {}) => {
          const res = await rawClient.call(op, payload, opts);
          return res && typeof res === 'object' && 'data' in res ? res.data : res;
        },
      }
    : null;
  const dataTable = (columns, rows, actions) => uiDataTable({ columns, rows, actions });

  const state = {
    tab: 'bans_locks',
    secSettings: {},
    banWhitelist: { manual_entries: [], auto_include_managed_servers: true, loaded: false },
    bans: [],
    locks: [],
    fwAdmin: { quota: 0, ttl_days: 0, server_ids: [], entries: [] },
    fwToken: '',
    apiTokens: [],
    userToken: { token: '', user_short_code: '', custom_user_short_code: '' },
    tunnels: [],
    dnsProviders: [],
    backupDomains: [],
    lbId: 1,
    lbRefs: null,
    error: '',
  };

  container.innerHTML = `
    <div class="g3-page">
      <div class="g3-header">
        <div>
          <h2 class="g3-title">安全与基础设施</h2>
          <p class="g3-subtitle">MMWX OSS 控制台 · 封禁、登录锁、防火墙白名单、令牌与基础设施杂项</p>
        </div>
        <div class="g3-toolbar">
          <button class="g3-btn" type="button" data-g3-refresh>刷新</button>
        </div>
      </div>
      <div class="g3-tabs" data-g3-tabs></div>
      <div data-g3-body></div>
    </div>
  `;

  const tabsEl = container.querySelector('[data-g3-tabs]');
  const bodyEl = container.querySelector('[data-g3-body]');

  function notify(msg, type = 'info') {
    if (typeof ctx.toast === 'function') ctx.toast(msg, type);
    else toast(msg, type);
  }

  function handleErr(err) {
    const msg = err?.message || String(err || '请求失败');
    state.error = msg;
    notify(msg, 'error');
    if (err?.httpStatus === 401 && typeof ctx.onLogin === 'function') ctx.onLogin();
  }

  function renderTabs() {
    tabsEl.innerHTML = SECURITY_TABS.map(
      (t) => `<button type="button" class="g3-tab ${t.id === state.tab ? 'g3-tab-active' : ''}" data-tab="${t.id}">${escapeHtml(t.label)}</button>`,
    ).join('');
    tabsEl.querySelectorAll('[data-tab]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.tab = btn.dataset.tab;
        state.error = '';
        renderTabs();
        loadCurrentTab();
      });
    });
  }

  let loadSeq = 0;

  async function loadCurrentTab() {
    if (!client) {
      bodyEl.replaceChildren(emptyState('未连接 RPC 客户端'));
      return;
    }
    const seq = ++loadSeq;
    const tab = state.tab;
    state.error = '';
    bodyEl.replaceChildren(skeleton(5));
    try {
      if (tab === 'bans_locks') {
        const [secRes, banRes, lockRes] = await Promise.all([
          client.call(OPS.GET_SEC_SETTINGS),
          client.call(OPS.LIST_BANS),
          client.call(OPS.LIST_LOCKS),
        ]);
        if (seq !== loadSeq) return;
        state.secSettings = secRes || {};
        state.bans = banRes?.bans || [];
        state.locks = lockRes?.events || [];
      } else if (tab === 'firewall') {
        const [fwRes, tokRes] = await Promise.all([
          client.call(OPS.GET_FW_WHITELIST),
          client.call(OPS.GET_FW_TOKEN, null, { scope: 'user' }),
        ]);
        if (seq !== loadSeq) return;
        state.fwAdmin = {
          quota: fwRes?.quota ?? 0,
          ttl_days: fwRes?.ttl_days ?? 0,
          server_ids: fwRes?.server_ids || [],
          entries: fwRes?.entries || [],
        };
        state.fwToken = tokRes?.token || '';
      } else if (tab === 'tokens') {
        const [apiRes, utRes] = await Promise.all([
          client.call(OPS.LIST_API_TOKENS, null, { scope: 'user' }),
          client.call(OPS.GET_USER_TOKEN, null, { scope: 'user' }),
        ]);
        if (seq !== loadSeq) return;
        state.apiTokens = apiRes?.tokens || [];
        state.userToken = utRes || {};
      } else if (tab === 'infra') {
        const [tunRes, dnsRes, domRes] = await Promise.all([
          client.call(OPS.LIST_REVERSE_TUNNELS),
          client.call(OPS.LIST_DNS_PROVIDERS),
          client.call(OPS.GET_BACKUP_DOMAINS),
        ]);
        if (seq !== loadSeq) return;
        state.tunnels = tunRes?.tunnels || tunRes?.items || [];
        state.dnsProviders = dnsRes?.providers || dnsRes?.items || [];
        state.backupDomains = domRes?.domains || [];
      }
      if (seq !== loadSeq) return;
      renderBody();
    } catch (err) {
      if (seq !== loadSeq) return;
      handleErr(err);
      bodyEl.replaceChildren(errorState(state.error, loadCurrentTab));
    }
  }

  function renderBody() {
    if (state.tab === 'bans_locks') renderBansLocks();
    else if (state.tab === 'firewall') renderFirewall();
    else if (state.tab === 'tokens') renderTokens();
    else if (state.tab === 'infra') renderInfra();
  }

  function renderBansLocks() {
    bodyEl.innerHTML = '';

    const banCard = document.createElement('div');
    banCard.className = 'g3-card';
    banCard.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">IP 封禁列表 (${state.bans.length})</h3>
        <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-new-ban>+ 添加封禁</button>
      </div>
      <div data-ban-table></div>
    `;
    banCard.querySelector('[data-new-ban]').addEventListener('click', () => {
      const wrap = document.createElement('div');
      wrap.innerHTML = `
        <div class="g3-form-grid">
          <div class="g3-field"><label class="g3-label">IP 地址</label><input class="g3-input" data-f="ip" /></div>
          <div class="g3-field"><label class="g3-label">封禁原因</label><input class="g3-input" data-f="reason" /></div>
          <div class="g3-field"><label class="g3-label">过期时间 (RFC3339 可选)</label><input class="g3-input" data-f="expires_at" /></div>
        </div>
        <label class="g3-check-row"><input type="checkbox" data-f="permanent" /> 永久封禁</label>
      `;
      openModal({
        title: '添加 IP 封禁',
        content: wrap,
        onOk: async () => {
          const exp = wrap.querySelector('[data-f="expires_at"]').value.trim();
          await client.call(OPS.CREATE_BAN, {
            ip: wrap.querySelector('[data-f="ip"]').value.trim(),
            reason: wrap.querySelector('[data-f="reason"]').value.trim(),
            permanent: wrap.querySelector('[data-f="permanent"]').checked,
            expires_at: exp || null,
          });
          notify('IP 已封禁', 'success');
          await loadCurrentTab();
        },
      });
    });
    const banSlot = banCard.querySelector('[data-ban-table]');
    if (!state.bans.length) {
      banSlot.replaceChildren(emptyState('暂无生效中的 IP 封禁'));
    } else {
      banSlot.replaceChildren(
        dataTable(
          BAN_COLUMNS.map((c) => ({
            ...c,
            render: (v) => (c.key === 'permanent' ? (v ? '是' : '否') : escapeHtml(v ?? '-')),
          })),
          state.bans,
          [
            {
              label: '解封',
              onClick: (r) => {
                openModal({
                  title: '确认解封 IP',
                  content: `<p>${escapeHtml(confirmSecurityActionText('解封 IP', r.ip))}</p>`,
                  okText: '解封',
                  onOk: async () => {
                    await client.call(OPS.DELETE_BAN, null, { p: [r.ip], q: `ip=${encodeURIComponent(r.ip)}` });
                    notify('已解封', 'success');
                    await loadCurrentTab();
                  },
                });
              },
            },
          ],
        ),
      );
    }

    const cfgCard = document.createElement('div');
    cfgCard.className = 'g3-card';
    cfgCard.innerHTML = `
      <div class="g3-grid">
        <div>
          <h3 class="g3-card-title" style="margin-bottom:8px">封禁白名单配置</h3>
          <div class="g3-field">
            <label class="g3-label">手动白名单 (每行一个 IP/CIDR，覆盖保存)</label>
            <textarea class="g3-textarea" data-wl-lines placeholder="后端不回显已保存列表，留空保存将清空手动白名单">${escapeHtml((state.banWhitelist.manual_entries || []).join('\n'))}</textarea>
          </div>
          <label class="g3-check-row"><input type="checkbox" data-wl-auto ${state.banWhitelist.auto_include_managed_servers !== false ? 'checked' : ''} /> 自动包含受管服务器 IP</label>
          <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-save-wl>保存白名单</button>
        </div>
        <div>
          <h3 class="g3-card-title" style="margin-bottom:8px">安全策略 JSON (security_settings)</h3>
          <textarea class="g3-textarea" data-sec-json>${escapeHtml(JSON.stringify(state.secSettings, null, 2))}</textarea>
          <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" style="margin-top:8px" data-save-sec>保存安全策略</button>
        </div>
      </div>
    `;
    cfgCard.querySelector('[data-save-wl]').addEventListener('click', async () => {
      try {
        const entries = parseWhitelistLines(cfgCard.querySelector('[data-wl-lines]').value);
        const autoInclude = cfgCard.querySelector('[data-wl-auto]').checked;
        if (entries.length === 0 && typeof confirm === 'function' && !confirm('手动白名单为空，继续保存将清空已配置的手动白名单。确认继续？')) {
          return;
        }
        await client.call(OPS.SAVE_BAN_WHITELIST, {
          manual_entries: entries,
          auto_include_managed_servers: autoInclude,
        });
        state.banWhitelist = { manual_entries: entries, auto_include_managed_servers: autoInclude, loaded: true };
        notify('封禁白名单已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    cfgCard.querySelector('[data-save-sec]').addEventListener('click', async () => {
      try {
        const parsed = JSON.parse(cfgCard.querySelector('[data-sec-json]').value || '{}');
        await client.call(OPS.SAVE_SEC_SETTINGS, parsed);
        notify('安全策略已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });

    const lockCard = document.createElement('div');
    lockCard.className = 'g3-card';
    lockCard.innerHTML = `
      <div class="g3-card-head"><h3 class="g3-card-title">登录锁定事件 (${state.locks.length})</h3></div>
      <div data-lock-table></div>
    `;
    const lockSlot = lockCard.querySelector('[data-lock-table]');
    if (!state.locks.length) {
      lockSlot.replaceChildren(emptyState('暂无登录锁定记录'));
    } else {
      lockSlot.replaceChildren(
        dataTable(
          LOCK_COLUMNS.map((c) => ({ ...c, render: (v) => escapeHtml(v ?? '-') })),
          state.locks,
          [
            {
              label: '解锁 IP',
              onClick: async (r) => {
                try {
                  await client.call(OPS.DELETE_LOCK, null, { p: ['ip', r.ip] });
                  notify('已解锁 IP', 'success');
                  await loadCurrentTab();
                } catch (err) {
                  handleErr(err);
                }
              },
            },
            {
              label: '解锁用户',
              onClick: async (r) => {
                try {
                  await client.call(OPS.DELETE_LOCK, null, { p: ['username', r.username] });
                  notify('已解锁用户', 'success');
                  await loadCurrentTab();
                } catch (err) {
                  handleErr(err);
                }
              },
            },
          ],
        ),
      );
    }

    bodyEl.append(banCard, cfgCard, lockCard);
  }

  function renderFirewall() {
    bodyEl.innerHTML = '';

    const adminCard = document.createElement('div');
    adminCard.className = 'g3-card';
    adminCard.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">防火墙白名单全局配置与条目 (${state.fwAdmin.entries.length})</h3>
        <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-save-fw-cfg>保存配额配置</button>
      </div>
      <div class="g3-form-grid">
        <div class="g3-field"><label class="g3-label">单用户配额 (quota)</label><input class="g3-input" type="number" data-fw="quota" value="${escapeHtml(state.fwAdmin.quota)}" /></div>
        <div class="g3-field"><label class="g3-label">有效期天数 (ttl_days)</label><input class="g3-input" type="number" data-fw="ttl" value="${escapeHtml(state.fwAdmin.ttl_days)}" /></div>
        <div class="g3-field"><label class="g3-label">受控服务器 IDs (逗号分隔)</label><input class="g3-input" data-fw="sids" value="${escapeHtml((state.fwAdmin.server_ids || []).join(','))}" /></div>
      </div>
      <div data-fw-table></div>
    `;
    adminCard.querySelector('[data-save-fw-cfg]').addEventListener('click', async () => {
      try {
        await client.call(OPS.SAVE_FW_CONFIG, {
          quota: Number(adminCard.querySelector('[data-fw="quota"]').value || 0),
          ttl_days: Number(adminCard.querySelector('[data-fw="ttl"]').value || 0),
          server_ids: parseWhitelistLines(adminCard.querySelector('[data-fw="sids"]').value).map(Number).filter((n) => n > 0),
        });
        notify('防火墙白名单配置已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    const fwSlot = adminCard.querySelector('[data-fw-table]');
    if (!state.fwAdmin.entries.length) {
      fwSlot.replaceChildren(emptyState('暂无防火墙白名单条目'));
    } else {
      fwSlot.replaceChildren(
        dataTable(
          FIREWALL_COLUMNS.map((c) => ({ ...c, render: (v) => escapeHtml(v ?? '-') })),
          state.fwAdmin.entries,
          [
            {
              label: '删除',
              danger: true,
              onClick: async (r) => {
                try {
                  await client.call(OPS.DELETE_FW_ENTRY, null, {
                    q: `ip=${encodeURIComponent(r.ip)}&server_id=${r.server_id}`,
                  });
                  notify('白名单条目已删除', 'success');
                  await loadCurrentTab();
                } catch (err) {
                  handleErr(err);
                }
              },
            },
          ],
        ),
      );
    }

    const myCard = document.createElement('div');
    myCard.className = 'g3-card';
    myCard.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">我的防火墙令牌与自助白名单</h3>
        <button type="button" class="g3-btn g3-btn-sm" data-rot-fw>轮换防火墙令牌</button>
      </div>
      <p class="g3-muted">当前令牌: <code>${escapeHtml(state.fwToken || '-')}</code></p>
      <div class="g3-form-grid">
        <div class="g3-field"><label class="g3-label">IP 地址</label><input class="g3-input" data-my-ip placeholder="127.0.0.1" /></div>
        <div class="g3-field"><label class="g3-label">服务器 ID</label><input class="g3-input" type="number" data-my-sid value="0" /></div>
        <div class="g3-field"><label class="g3-label">备注</label><input class="g3-input" data-my-note /></div>
      </div>
      <div class="g3-actions">
        <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-add-my-fw>添加我的白名单 IP</button>
        <button type="button" class="g3-btn g3-btn-danger g3-btn-sm" data-del-my-fw>按 IP 移除我的白名单</button>
      </div>
    `;
    myCard.querySelector('[data-rot-fw]').addEventListener('click', async () => {
      try {
        const res = await client.call(OPS.ROTATE_FW_TOKEN, {}, { scope: 'user' });
        state.fwToken = res?.token || '';
        notify('防火墙令牌已轮换', 'success');
        renderFirewall();
      } catch (err) {
        handleErr(err);
      }
    });
    myCard.querySelector('[data-add-my-fw]').addEventListener('click', async () => {
      try {
        await client.call(
          OPS.ADD_MY_FW_ENTRY,
          {
            ip: myCard.querySelector('[data-my-ip]').value.trim(),
            server_id: Number(myCard.querySelector('[data-my-sid]').value || 0),
            note: myCard.querySelector('[data-my-note]').value.trim(),
          },
          { scope: 'user' },
        );
        notify('已加入我的白名单', 'success');
        await loadCurrentTab();
      } catch (err) {
        handleErr(err);
      }
    });
    myCard.querySelector('[data-del-my-fw]').addEventListener('click', async () => {
      try {
        const ip = myCard.querySelector('[data-my-ip]').value.trim();
        await client.call(OPS.DELETE_MY_FW_ENTRY, null, { scope: 'user', q: `ip=${encodeURIComponent(ip)}` });
        notify('已从我的白名单移除', 'success');
        await loadCurrentTab();
      } catch (err) {
        handleErr(err);
      }
    });

    bodyEl.append(adminCard, myCard);
  }

  function renderTokens() {
    bodyEl.innerHTML = '';

    const apiCard = document.createElement('div');
    apiCard.className = 'g3-card';
    apiCard.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">个人 API 令牌 (${state.apiTokens.length})</h3>
        <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-new-tok>+ 创建 API 令牌</button>
      </div>
      <div data-tok-table></div>
    `;
    apiCard.querySelector('[data-new-tok]').addEventListener('click', () => {
      const wrap = document.createElement('div');
      wrap.innerHTML = `<div class="g3-field"><label class="g3-label">令牌名称</label><input class="g3-input" data-f="name" /></div>`;
      openModal({
        title: '创建 API 令牌',
        content: wrap,
        onOk: async () => {
          const res = await client.call(OPS.CREATE_API_TOKEN, { name: wrap.querySelector('[data-f="name"]').value.trim() }, { scope: 'user' });
          notify(`已创建令牌（请立即复制）: ${res?.token || ''}`, 'success');
          await loadCurrentTab();
        },
      });
    });
    const tokSlot = apiCard.querySelector('[data-tok-table]');
    if (!state.apiTokens.length) {
      tokSlot.replaceChildren(emptyState('暂无 API 令牌'));
    } else {
      tokSlot.replaceChildren(
        dataTable(
          API_TOKEN_COLUMNS.map((c) => ({ ...c, render: (v) => escapeHtml(v ?? '-') })),
          state.apiTokens,
          [
            {
              label: '吊销',
              danger: true,
              onClick: async (r) => {
                try {
                  await client.call(OPS.DELETE_API_TOKEN, null, { scope: 'user', p: [String(r.id)], q: `id=${r.id}` });
                  notify('API 令牌已吊销', 'success');
                  await loadCurrentTab();
                } catch (err) {
                  handleErr(err);
                }
              },
            },
          ],
        ),
      );
    }

    const utCard = document.createElement('div');
    utCard.className = 'g3-card';
    utCard.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">用户订阅 Token 与自定义短码</h3>
        <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-save-ut>保存短码</button>
      </div>
      <div class="g3-form-grid">
        <div class="g3-field"><label class="g3-label">User Token (只读)</label><input class="g3-input" readonly value="${escapeHtml(state.userToken.token || '')}" /></div>
        <div class="g3-field"><label class="g3-label">默认短码 (只读)</label><input class="g3-input" readonly value="${escapeHtml(state.userToken.user_short_code || '')}" /></div>
        <div class="g3-field"><label class="g3-label">自定义短码</label><input class="g3-input" data-ut-custom value="${escapeHtml(state.userToken.custom_user_short_code || '')}" /></div>
      </div>
    `;
    utCard.querySelector('[data-save-ut]').addEventListener('click', async () => {
      try {
        const res = await client.call(
          OPS.UPDATE_USER_TOKEN,
          { custom_user_short_code: utCard.querySelector('[data-ut-custom]').value.trim() },
          { scope: 'user' },
        );
        state.userToken = res || state.userToken;
        notify('自定义短码已更新', 'success');
      } catch (err) {
        handleErr(err);
      }
    });

    bodyEl.append(apiCard, utCard);
  }

  function openDNSModal(item = null) {
    const isEdit = Boolean(item);
    const wrap = document.createElement('div');
    wrap.innerHTML = `
      <div class="g3-form-grid">
        <div class="g3-field"><label class="g3-label">名称</label><input class="g3-input" data-f="name" value="${escapeHtml(item?.name || '')}" /></div>
        <div class="g3-field"><label class="g3-label">供应商类型 (cloudflare / aliyun 等)</label><input class="g3-input" data-f="ptype" value="${escapeHtml(item?.provider_type || '')}" /></div>
      </div>
      <div class="g3-field">
        <label class="g3-label">凭据 JSON${isEdit ? '（留空则保留现有凭据）' : ''}</label>
        <textarea class="g3-textarea" data-f="creds" placeholder='${isEdit ? '留空保留现有凭据，修改请填写合法 JSON' : '{"api_token": "..."}'}'>${isEdit ? '' : '{}'}</textarea>
      </div>
    `;
    openModal({
      title: isEdit ? `编辑 DNS 供应商 #${item.id}` : '新建 DNS 供应商',
      content: wrap,
      onOk: async () => {
        const rawCreds = wrap.querySelector('[data-f="creds"]').value.trim();
        let credentials = '';
        if (rawCreds !== '') {
          try {
            credentials = JSON.parse(rawCreds);
          } catch {
            notify('凭据必须为合法 JSON', 'error');
            return false;
          }
        } else if (!isEdit) {
          credentials = {};
        }
        const payload = {
          name: wrap.querySelector('[data-f="name"]').value.trim(),
          provider_type: wrap.querySelector('[data-f="ptype"]').value.trim(),
          credentials,
        };
        if (isEdit) {
          await client.call(OPS.UPDATE_DNS_PROVIDER, payload, { p: [item.id], q: `id=${item.id}` });
          notify('DNS 供应商已更新', 'success');
        } else {
          await client.call(OPS.CREATE_DNS_PROVIDER, payload);
          notify('DNS 供应商已创建', 'success');
        }
        await loadCurrentTab();
      },
    });
  }

  function renderInfra() {
    bodyEl.innerHTML = '';

    const dnsCard = document.createElement('div');
    dnsCard.className = 'g3-card';
    dnsCard.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">DNS 供应商 (${state.dnsProviders.length})</h3>
        <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-new-dns>+ 新建 DNS 供应商</button>
      </div>
      <div data-dns-table></div>
    `;
    dnsCard.querySelector('[data-new-dns]').addEventListener('click', () => openDNSModal(null));
    const dnsSlot = dnsCard.querySelector('[data-dns-table]');
    if (!state.dnsProviders.length) {
      dnsSlot.replaceChildren(emptyState('暂无 DNS 供应商'));
    } else {
      dnsSlot.replaceChildren(
        dataTable(
          DNS_PROVIDER_COLUMNS.map((c) => ({ ...c, render: (v) => escapeHtml(v ?? '-') })),
          state.dnsProviders,
          [
            { label: '编辑', onClick: (r) => openDNSModal(r) },
            {
              label: '删除',
              danger: true,
              onClick: async (r) => {
                try {
                  await client.call(OPS.DELETE_DNS_PROVIDER, null, { p: [r.id], q: `id=${r.id}` });
                  notify('DNS 供应商已删除', 'success');
                  await loadCurrentTab();
                } catch (err) {
                  handleErr(err);
                }
              },
            },
          ],
        ),
      );
    }

    const tunCard = document.createElement('div');
    tunCard.className = 'g3-card';
    tunCard.innerHTML = `
      <div class="g3-card-head"><h3 class="g3-card-title">反向隧道链路 (${state.tunnels.length})</h3></div>
      <div data-tun-table></div>
    `;
    const tunSlot = tunCard.querySelector('[data-tun-table]');
    if (!state.tunnels.length) {
      tunSlot.replaceChildren(emptyState('暂无反向隧道'));
    } else {
      tunSlot.replaceChildren(
        dataTable(
          REVERSE_TUNNEL_COLUMNS.map((c) => ({ ...c, render: (v) => escapeHtml(v ?? '-') })),
          state.tunnels,
          [
            {
              label: '删除',
              danger: true,
              onClick: async (r) => {
                try {
                  await client.call(OPS.DELETE_REVERSE_TUNNEL, { id: r.id }, { p: [r.id], q: `id=${r.id}` });
                  notify('反向隧道已删除', 'success');
                  await loadCurrentTab();
                } catch (err) {
                  handleErr(err);
                }
              },
            },
          ],
        ),
      );
    }

    const miscCard = document.createElement('div');
    miscCard.className = 'g3-card';
    miscCard.innerHTML = `
      <h3 class="g3-card-title" style="margin-bottom:10px">分组、备份域名与负载均衡引用</h3>
      <p class="g3-muted">主控备份域名: ${escapeHtml(state.backupDomains.join(', ') || '无')}</p>
      <div class="g3-grid">
        <div>
          <div class="g3-form-grid">
            <div class="g3-field"><label class="g3-label">分组排序 IDs (逗号分隔)</label><input class="g3-input" data-grp-ids placeholder="1,2,3" /></div>
            <div class="g3-field"><label class="g3-label">联邦分组名称</label><input class="g3-input" data-fed-name /></div>
            <div class="g3-field"><label class="g3-label">Owner URL</label><input class="g3-input" data-fed-url /></div>
            <div class="g3-field"><label class="g3-label">Share Token</label><input class="g3-input" data-fed-tok /></div>
          </div>
          <div class="g3-actions">
            <button type="button" class="g3-btn g3-btn-sm" data-save-grp-order>保存分组排序</button>
            <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-create-fed-grp>创建联邦分组</button>
          </div>
        </div>
        <div>
          <div class="g3-form-grid">
            <div class="g3-field"><label class="g3-label">负载均衡器 ID</label><input class="g3-input" type="number" data-lb-id value="${escapeHtml(state.lbId)}" /></div>
            <div class="g3-field"><label class="g3-label">要移除的引用名</label><input class="g3-input" data-lb-ref-name /></div>
          </div>
          <div class="g3-actions">
            <button type="button" class="g3-btn g3-btn-sm" data-query-lb>查询引用</button>
            <button type="button" class="g3-btn g3-btn-danger g3-btn-sm" data-del-lb-ref>移除引用</button>
          </div>
          ${state.lbRefs ? `<pre class="g3-pre" style="margin-top:8px">${escapeHtml(JSON.stringify(state.lbRefs, null, 2))}</pre>` : ''}
        </div>
      </div>
    `;
    miscCard.querySelector('[data-save-grp-order]').addEventListener('click', async () => {
      try {
        const ids = parseWhitelistLines(miscCard.querySelector('[data-grp-ids]').value).map(Number).filter((n) => n > 0);
        await client.call(OPS.REORDER_SERVER_GROUPS, { ids });
        notify('分组排序已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    miscCard.querySelector('[data-create-fed-grp]').addEventListener('click', async () => {
      try {
        await client.call(OPS.CREATE_FED_GROUP, {
          name: miscCard.querySelector('[data-fed-name]').value.trim(),
          owner_url: miscCard.querySelector('[data-fed-url]').value.trim(),
          share_token: miscCard.querySelector('[data-fed-tok]').value.trim(),
          prefix: '',
        });
        notify('联邦分组已创建', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    miscCard.querySelector('[data-query-lb]').addEventListener('click', async () => {
      try {
        state.lbId = Number(miscCard.querySelector('[data-lb-id]').value || 0);
        state.lbRefs = await client.call(OPS.GET_LB_REFS, null, { p: [state.lbId], q: `id=${state.lbId}` });
        renderInfra();
      } catch (err) {
        handleErr(err);
      }
    });
    miscCard.querySelector('[data-del-lb-ref]').addEventListener('click', async () => {
      try {
        const id = Number(miscCard.querySelector('[data-lb-id]').value || 0);
        const name = miscCard.querySelector('[data-lb-ref-name]').value.trim();
        state.lbRefs = await client.call(OPS.DELETE_LB_REF, { name }, { p: [id], q: `id=${id}` });
        notify('已移除引用', 'success');
        renderInfra();
      } catch (err) {
        handleErr(err);
      }
    });

    bodyEl.append(dnsCard, tunCard, miscCard);
  }

  container.querySelector('[data-g3-refresh]').addEventListener('click', loadCurrentTab);
  renderTabs();
  loadCurrentTab();
}
