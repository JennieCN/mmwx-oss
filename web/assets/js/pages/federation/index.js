/**
 * G3 远程与联邦管理页 (web/assets/js/pages/federation/index.js)
 * 建议路由路径: #/admin/federation
 *
 * 已接 op（共 32 个）：
 *   联邦共享 (federation.go, ScopeAdmin):
 *   - 73bbd8fdef082bd8: 联邦套餐列表 (handleListFederatedPackages)
 *   - 6235fcacfbc82924: 同步联邦套餐 (handleSyncFederatedPackage)
 *   - 8b65ea5a18717c8c: 替换联邦服务器令牌 (handleReplaceFederatedServerToken)
 *   - 9962d78e4875fa84: 替换联邦套餐令牌 (handleReplaceFederatedPackageToken)
 *   - c3e04fba88ea9457: 删除联邦套餐 (handleDeleteFederatedPackage)
 *   - ef1f37af79c57e69: 变更联邦 Owner URL (handleChangeFederationOwnerURL)
 *
 *   远程服务器与出站 (remote_servers.go, ScopeAdmin):
 *   - 541e4e4bd3455498: 获取远程服务器配置/快照 (handleGetRemoteServerConfig)
 *   - 2fe76ca97401d4f9: 检查远程 Xray 状态 (handleCheckRemoteServerXray)
 *   - b404c0c274763ac4: 管理远程出站 Tag (handleManageRemoteOutboundTag)
 *   - b5d78f0b88bc1394: 配置远程服务器超时 (handleConfigureRemoteServerTimeout)
 *   - b77e068735dae538: 更新远程服务器信息 (handleUpdateRemoteServer)
 *   - f16ab7378292e389: 启停远程服务器全局开关 (handleToggleRemoteServersSetting)
 *   - 11dee3943caab78f: 批量远程服务器动作 (handleBatchRemoteServersAction)
 *   - 29fe39ff60cbcf00: 批量更新远程服务器 (handleBatchUpdateRemoteServers)
 *   - 74034e2d7a49a064: 批量删除或同步远程服务器 (handleBatchRemoteServersDeleteOrSync)
 *   - 8c019da729fa99a1: 同步全部远程服务器 (handleSyncAllRemoteServers)
 *   - a809bbb17af94ee3: 删除远程服务器 (handleDeleteRemoteServer)
 *   - e121a97376c6063e: 更新远程服务器 DDNS/供应商 (handleUpdateRemoteServerProvider)
 *   - fb166d65a87ef2b8: 重排远程服务器顺序 (handleReorderRemoteServers)
 *   - 346f38df6f9e8235: 列出远程服务器含出站 (handleListRemoteServersWithOutbounds)
 *   - abbb8019e9a4d16e: 精简列出远程服务器 (handleListRemoteServersCompact)
 *   - 02ff77e350260c74: 设置远程出站授权 (handleRemoteOutboundSetLicense)
 *   - 068e5b5711253a01: 刷新远程出站 (handleRemoteOutboundRefresh)
 *   - c741e9abd8b844aa: 设置远程出站网络模式 (handleRemoteOutboundNetworkMode)
 *   - cf720f050e230fc9: 创建 WireGuard 中转出站 (handleRemoteOutboundCreateWGTransit)
 *   - 37c9a93e0c45e751: 删除远程出站 (handleRemoteOutboundDelete)
 *
 *   外部订阅 (external_subscriptions.go, ScopeUser):
 *   - 5705e52d5a1940e8: 外部订阅列表 (handleListExternalSubscriptions)
 *   - 4bfacee840124ace: 创建外部订阅 (handleCreateExternalSubscription)
 *   - 9f1dc3ce1a48ff9a: 更新外部订阅 (handleUpdateExternalSubscription)
 *   - 50136e5d82b9c73c: 删除外部订阅 (handleDeleteExternalSubscription)
 *   - 6007543462e36ec9: 同步单个外部订阅 (handleSyncExternalSubscription)
 *   - 7cfa87d8ffe6510c: 同步全部外部订阅 (handleSyncAllExternalSubscriptions)
 *
 * 未接 op: 无（federation + remote_servers + external_subscriptions 共 32 个 op 全部接入）。
 */

import {
  dataTable as uiDataTable,
  emptyState,
  errorState,
  escapeHtml,
  formatBytes,
  openModal,
  skeleton,
  toast,
} from '../../ui.js';

export const SUGGESTED_ROUTE = '#/admin/federation';

export const FEDERATION_TABS = [
  { id: 'federation', label: '联邦共享' },
  { id: 'remote_servers', label: '远程服务器' },
  { id: 'external_subs', label: '外部订阅' },
];

export const FED_PACKAGE_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: '名称' },
  { key: 'owner_url', label: 'Owner URL' },
  { key: 'prefix', label: '前缀' },
  { key: 'server_count', label: '服务器数' },
  { key: 'last_sync_at', label: '最后同步' },
  { key: 'last_error', label: '最近错误' },
];

export const REMOTE_SERVER_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: '名称' },
  { key: 'status', label: '状态' },
  { key: 'ip_address', label: 'IP / 域名' },
  { key: 'xray_running', label: 'Xray' },
  { key: 'region', label: '地区' },
  { key: 'provider_name', label: '供应商' },
];

export const EXT_SUB_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: '名称' },
  { key: 'node_count', label: '节点数' },
  { key: 'traffic_mode', label: '流量模式' },
  { key: 'last_sync_at', label: '最后同步' },
  { key: 'url', label: '订阅地址' },
];

export const OPS = {
  LIST_FED_PACKAGES: '73bbd8fdef082bd8',
  SYNC_FED_PACKAGE: '6235fcacfbc82924',
  REPLACE_FED_SERVER_TOKEN: '8b65ea5a18717c8c',
  REPLACE_FED_PKG_TOKEN: '9962d78e4875fa84',
  DELETE_FED_PACKAGE: 'c3e04fba88ea9457',
  CHANGE_FED_OWNER_URL: 'ef1f37af79c57e69',

  GET_REMOTE_CFG: '541e4e4bd3455498',
  CHECK_REMOTE_XRAY: '2fe76ca97401d4f9',
  MANAGE_OUTBOUND_TAG: 'b404c0c274763ac4',
  CONFIG_REMOTE_TIMEOUT: 'b5d78f0b88bc1394',
  UPDATE_REMOTE_SERVER: 'b77e068735dae538',
  TOGGLE_REMOTE_SETTING: 'f16ab7378292e389',
  BATCH_REMOTE_ACTION: '11dee3943caab78f',
  BATCH_REMOTE_UPDATE: '29fe39ff60cbcf00',
  BATCH_REMOTE_DEL_SYNC: '74034e2d7a49a064',
  SYNC_ALL_REMOTE: '8c019da729fa99a1',
  DELETE_REMOTE_SERVER: 'a809bbb17af94ee3',
  UPDATE_REMOTE_PROVIDER: 'e121a97376c6063e',
  REORDER_REMOTE: 'fb166d65a87ef2b8',
  LIST_REMOTE_WITH_OUTBOUNDS: '346f38df6f9e8235',
  LIST_REMOTE_COMPACT: 'abbb8019e9a4d16e',
  OUTBOUND_SET_LICENSE: '02ff77e350260c74',
  OUTBOUND_REFRESH: '068e5b5711253a01',
  OUTBOUND_NETWORK_MODE: 'c741e9abd8b844aa',
  OUTBOUND_CREATE_WG: 'cf720f050e230fc9',
  OUTBOUND_DELETE: '37c9a93e0c45e751',

  LIST_EXT_SUBS: '5705e52d5a1940e8',
  CREATE_EXT_SUB: '4bfacee840124ace',
  UPDATE_EXT_SUB: '9f1dc3ce1a48ff9a',
  DELETE_EXT_SUB: '50136e5d82b9c73c',
  SYNC_EXT_SUB: '6007543462e36ec9',
  SYNC_ALL_EXT_SUBS: '7cfa87d8ffe6510c',
};

export function formatTrafficMode(mode) {
  const map = { both: '双向计费', upload: '仅上行', download: '仅下行', none: '不计费' };
  return map[String(mode || '').trim()] || String(mode || 'both');
}

export function formatServerStatus(status) {
  const s = String(status || '').toLowerCase();
  if (s === 'online' || s === 'active') return '在线';
  if (s === 'offline') return '离线';
  return status || '未知';
}

export function parseIdList(raw) {
  return String(raw || '')
    .split(/[\s,，]+/)
    .map((x) => Number(x.trim()))
    .filter((n) => Number.isInteger(n) && n > 0);
}

export function confirmDeleteFederationText(kind, name) {
  return `确认删除${kind}「${name || '-'}」吗？该操作不可恢复。`;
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
    tab: 'federation',
    keyword: '',
    fedPackages: [],
    remoteServers: [],
    remoteConfigPreview: null,
    remoteGlobalEnabled: true,
    extSubs: [],
    error: '',
  };

  container.innerHTML = `
    <div class="g3-page">
      <div class="g3-header">
        <div>
          <h2 class="g3-title">远程与联邦管理</h2>
          <p class="g3-subtitle">MMWX OSS 控制台 · 联邦套餐、远程服务器出站与外部订阅</p>
        </div>
        <div class="g3-toolbar">
          <input class="g3-input" type="search" placeholder="关键词筛选" data-g3-search />
          <button class="g3-btn" type="button" data-g3-refresh>刷新</button>
        </div>
      </div>
      <div class="g3-tabs" data-g3-tabs></div>
      <div data-g3-body></div>
    </div>
  `;

  const tabsEl = container.querySelector('[data-g3-tabs]');
  const bodyEl = container.querySelector('[data-g3-body]');
  const searchEl = container.querySelector('[data-g3-search]');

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
    tabsEl.innerHTML = FEDERATION_TABS.map(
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
      if (tab === 'federation') {
        const res = await client.call(OPS.LIST_FED_PACKAGES);
        if (seq !== loadSeq) return;
        state.fedPackages = res?.packages || res?.federated_packages || [];
      } else if (tab === 'remote_servers') {
        const res = await client.call(OPS.LIST_REMOTE_WITH_OUTBOUNDS);
        if (seq !== loadSeq) return;
        state.remoteServers = res?.servers || [];
      } else if (tab === 'external_subs') {
        const res = await client.call(OPS.LIST_EXT_SUBS, null, { scope: 'user' });
        if (seq !== loadSeq) return;
        state.extSubs = res?.external_subscriptions || [];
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
    if (state.tab === 'federation') renderFederation();
    else if (state.tab === 'remote_servers') renderRemoteServers();
    else if (state.tab === 'external_subs') renderExternalSubs();
  }

  function filterRows(rows, keys) {
    const kw = state.keyword.trim().toLowerCase();
    if (!kw) return rows;
    return rows.filter((r) => keys.some((k) => String(r?.[k] ?? '').toLowerCase().includes(kw)));
  }

  function renderFederation() {
    const rows = filterRows(state.fedPackages, ['name', 'owner_url', 'prefix']);
    bodyEl.innerHTML = '';

    const pkgCard = document.createElement('div');
    pkgCard.className = 'g3-card';
    pkgCard.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">联邦共享套餐 (${rows.length})</h3>
      </div>
      <div data-fed-table></div>
    `;
    const slot = pkgCard.querySelector('[data-fed-table]');
    if (!rows.length) {
      slot.replaceChildren(emptyState('暂无联邦共享套餐'));
    } else {
      slot.replaceChildren(
        dataTable(
          FED_PACKAGE_COLUMNS.map((c) => ({ ...c, render: (v) => escapeHtml(v ?? '-') })),
          rows,
          [
            {
              label: '同步',
              onClick: async (r) => {
                try {
                  await client.call(OPS.SYNC_FED_PACKAGE, { id: r.id }, { q: `id=${r.id}`, p: [r.id] });
                  notify('联邦套餐已同步', 'success');
                  await loadCurrentTab();
                } catch (err) {
                  handleErr(err);
                }
              },
            },
            {
              label: '换令牌',
              onClick: (r) => {
                const wrap = document.createElement('div');
                wrap.innerHTML = `<div class="g3-field"><label class="g3-label">新共享令牌 (share_token)</label><input class="g3-input" data-f="tok" /></div>`;
                openModal({
                  title: `替换套餐令牌 #${r.id}`,
                  content: wrap,
                  onOk: async () => {
                    await client.call(OPS.REPLACE_FED_PKG_TOKEN, {
                      id: r.id,
                      share_token: wrap.querySelector('[data-f="tok"]').value.trim(),
                    });
                    notify('套餐令牌已替换', 'success');
                    await loadCurrentTab();
                  },
                });
              },
            },
            {
              label: '删除',
              danger: true,
              onClick: (r) => {
                const wrap = document.createElement('div');
                wrap.innerHTML = `
                  <p>${escapeHtml(confirmDeleteFederationText('联邦套餐', r.name))}</p>
                  <label class="g3-check-row"><input type="checkbox" data-f="del_srv" /> 同时删除关联联邦服务器</label>
                `;
                openModal({
                  title: '确认删除联邦套餐',
                  content: wrap,
                  okText: '删除',
                  onOk: async () => {
                    await client.call(OPS.DELETE_FED_PACKAGE, {
                      id: r.id,
                      delete_servers: wrap.querySelector('[data-f="del_srv"]').checked,
                    }, { q: `id=${r.id}`, p: [r.id] });
                    notify('联邦套餐已删除', 'success');
                    await loadCurrentTab();
                  },
                });
              },
            },
          ],
        ),
      );
    }

    const toolsCard = document.createElement('div');
    toolsCard.className = 'g3-card';
    toolsCard.innerHTML = `
      <h3 class="g3-card-title" style="margin-bottom:12px">联邦服务器令牌与 Owner URL 迁移</h3>
      <div class="g3-grid">
        <div>
          <div class="g3-form-grid">
            <div class="g3-field"><label class="g3-label">服务器 ID</label><input class="g3-input" type="number" data-srv-id /></div>
            <div class="g3-field"><label class="g3-label">新 Share Token</label><input class="g3-input" data-srv-tok /></div>
          </div>
          <button type="button" class="g3-btn g3-btn-sm" data-replace-srv-tok>替换服务器令牌</button>
        </div>
        <div>
          <div class="g3-form-grid">
            <div class="g3-field"><label class="g3-label">旧 Owner URL (可选)</label><input class="g3-input" data-old-url /></div>
            <div class="g3-field"><label class="g3-label">新 Owner URL</label><input class="g3-input" data-new-url placeholder="https://master.example.com" /></div>
          </div>
          <div class="g3-actions">
            <button type="button" class="g3-btn g3-btn-sm" data-probe-owner>连通性探测 (Dry-Run)</button>
            <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-apply-owner>应用变更</button>
          </div>
        </div>
      </div>
    `;
    toolsCard.querySelector('[data-replace-srv-tok]').addEventListener('click', async () => {
      try {
        await client.call(OPS.REPLACE_FED_SERVER_TOKEN, {
          server_id: Number(toolsCard.querySelector('[data-srv-id]').value || 0),
          share_token: toolsCard.querySelector('[data-srv-tok]').value.trim(),
        });
        notify('联邦服务器令牌已更新', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    async function changeOwner(dryRun, confirmUnverified = false) {
      try {
        const res = await client.call(OPS.CHANGE_FED_OWNER_URL, {
          old_url: toolsCard.querySelector('[data-old-url]').value.trim(),
          new_url: toolsCard.querySelector('[data-new-url]').value.trim(),
          dry_run: dryRun,
          confirm_unverified: confirmUnverified,
        });
        notify(dryRun ? `探测结果: reachable=${Boolean(res?.reachable)}` : `Owner URL 已更新 (${res?.updated ?? 0} 条)`, 'success');
        if (!dryRun) await loadCurrentTab();
      } catch (err) {
        handleErr(err);
      }
    }
    toolsCard.querySelector('[data-probe-owner]').addEventListener('click', () => changeOwner(true, false));
    toolsCard.querySelector('[data-apply-owner]').addEventListener('click', () => changeOwner(false, true));

    bodyEl.append(pkgCard, toolsCard);
  }

  function renderRemoteServers() {
    const rows = filterRows(state.remoteServers, ['name', 'ip_address', 'domain', 'region', 'provider_name']);
    bodyEl.innerHTML = '';

    const listCard = document.createElement('div');
    listCard.className = 'g3-card';
    listCard.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">远程服务器 (${rows.length})</h3>
        <div class="g3-toolbar">
          <button type="button" class="g3-btn g3-btn-sm" data-compact>精简视图刷新</button>
          <button type="button" class="g3-btn g3-btn-sm" data-toggle-global>切换远程功能开关</button>
          <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-sync-all>全部同步</button>
        </div>
      </div>
      <div data-rs-table></div>
    `;
    listCard.querySelector('[data-compact]').addEventListener('click', async () => {
      try {
        const res = await client.call(OPS.LIST_REMOTE_COMPACT);
        state.remoteServers = res?.servers || [];
        notify('已按精简模式刷新', 'success');
        renderRemoteServers();
      } catch (err) {
        handleErr(err);
      }
    });
    listCard.querySelector('[data-toggle-global]').addEventListener('click', async () => {
      try {
        state.remoteGlobalEnabled = !state.remoteGlobalEnabled;
        await client.call(OPS.TOGGLE_REMOTE_SETTING, { enabled: state.remoteGlobalEnabled });
        notify(`远程服务器开关: ${state.remoteGlobalEnabled ? '启用' : '停用'}`, 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    listCard.querySelector('[data-sync-all]').addEventListener('click', async () => {
      try {
        await client.call(OPS.SYNC_ALL_REMOTE, {});
        notify('已触发全部远程服务器同步', 'success');
      } catch (err) {
        handleErr(err);
      }
    });

    const slot = listCard.querySelector('[data-rs-table]');
    if (!rows.length) {
      slot.replaceChildren(emptyState('暂无远程服务器'));
    } else {
      slot.replaceChildren(
        dataTable(
          REMOTE_SERVER_COLUMNS.map((c) => ({
            ...c,
            render: (v, row) => {
              if (c.key === 'status') return escapeHtml(formatServerStatus(v));
              if (c.key === 'ip_address') return escapeHtml(row.domain || v || '-');
              if (c.key === 'xray_running') return v ? '运行中' : '未运行';
              return escapeHtml(v ?? '-');
            },
          })),
          rows,
          [
            {
              label: '检查 Xray',
              onClick: async (r) => {
                try {
                  const res = await client.call(OPS.CHECK_REMOTE_XRAY, null, { p: [r.id], q: `server_id=${r.id}` });
                  notify(`服务器 #${r.id} Xray: ${res?.xray_running ? '运行中' : '未运行'}`, 'info');
                } catch (err) {
                  handleErr(err);
                }
              },
            },
            {
              label: '配置快照',
              onClick: async (r) => {
                try {
                  const res = await client.call(OPS.GET_REMOTE_CFG, null, { p: [r.id], q: `server_id=${r.id}` });
                  const pre = document.createElement('pre');
                  pre.className = 'g3-pre';
                  pre.textContent = JSON.stringify({ outbounds: res?.outbounds || [], routing: res?.routing || {} }, null, 2);
                  openModal({ title: `远程配置 · ${r.name}`, content: pre, hideFooter: true });
                } catch (err) {
                  handleErr(err);
                }
              },
            },
            {
              label: '编辑',
              onClick: (r) => {
                const wrap = document.createElement('div');
                wrap.innerHTML = `
                  <div class="g3-form-grid">
                    <div class="g3-field"><label class="g3-label">名称</label><input class="g3-input" data-f="name" value="${escapeHtml(r.name)}" /></div>
                    <div class="g3-field"><label class="g3-label">地区</label><input class="g3-input" data-f="region" value="${escapeHtml(r.region || '')}" /></div>
                    <div class="g3-field"><label class="g3-label">流量上限(字节)</label><input class="g3-input" type="number" data-f="traffic_limit" value="${escapeHtml(r.traffic_limit ?? 0)}" /></div>
                    <div class="g3-field"><label class="g3-label">重置日</label><input class="g3-input" type="number" data-f="traffic_reset_day" value="${escapeHtml(r.traffic_reset_day ?? 1)}" /></div>
                  </div>
                  <div class="g3-field"><label class="g3-label">备注</label><input class="g3-input" data-f="remark" value="${escapeHtml(r.remark || '')}" /></div>
                `;
                openModal({
                  title: `编辑远程服务器 #${r.id}`,
                  content: wrap,
                  onOk: async () => {
                    await client.call(OPS.UPDATE_REMOTE_SERVER, {
                      id: r.id,
                      name: wrap.querySelector('[data-f="name"]').value.trim(),
                      region: wrap.querySelector('[data-f="region"]').value.trim(),
                      traffic_limit: Number(wrap.querySelector('[data-f="traffic_limit"]').value || 0),
                      traffic_reset_day: Number(wrap.querySelector('[data-f="traffic_reset_day"]').value || 1),
                      remark: wrap.querySelector('[data-f="remark"]').value.trim(),
                    });
                    notify('远程服务器已更新', 'success');
                    await loadCurrentTab();
                  },
                });
              },
            },
            {
              label: '删除',
              danger: true,
              onClick: (r) => {
                openModal({
                  title: '确认删除远程服务器',
                  content: `<p>${escapeHtml(confirmDeleteFederationText('远程服务器', r.name))}</p>`,
                  okText: '删除',
                  onOk: async () => {
                    await client.call(OPS.DELETE_REMOTE_SERVER, { id: r.id, delete_nodes: false, uninstall_agent: false });
                    notify('远程服务器已删除', 'success');
                    await loadCurrentTab();
                  },
                });
              },
            },
          ],
        ),
      );
    }

    const opsCard = document.createElement('div');
    opsCard.className = 'g3-card';
    opsCard.innerHTML = `
      <h3 class="g3-card-title" style="margin-bottom:12px">批量操作、出站与 WireGuard 中转</h3>
      <div class="g3-form-grid">
        <div class="g3-field"><label class="g3-label">目标服务器 IDs (逗号分隔)</label><input class="g3-input" data-batch-ids placeholder="1,2,3" /></div>
        <div class="g3-field"><label class="g3-label">主服务器 ID (出站/超时/DDNS)</label><input class="g3-input" type="number" data-main-id value="1" /></div>
        <div class="g3-field"><label class="g3-label">超时秒数 / 对端 ID</label><input class="g3-input" type="number" data-aux-num value="10" /></div>
        <div class="g3-field"><label class="g3-label">Tag / Provider / 网络模式</label><input class="g3-input" data-aux-str placeholder="tag 或 ipv4_only" /></div>
      </div>
      <div class="g3-actions">
        <button type="button" class="g3-btn g3-btn-sm" data-act="reorder">按 ID 排序</button>
        <button type="button" class="g3-btn g3-btn-sm" data-act="batch-act">批量检查</button>
        <button type="button" class="g3-btn g3-btn-sm" data-act="batch-upd">批量更新地区</button>
        <button type="button" class="g3-btn g3-btn-sm" data-act="batch-sync">批量同步</button>
        <button type="button" class="g3-btn g3-btn-sm" data-act="timeout">设置超时</button>
        <button type="button" class="g3-btn g3-btn-sm" data-act="provider">更新供应商</button>
        <button type="button" class="g3-btn g3-btn-sm" data-act="ob-tag">出站 Tag</button>
        <button type="button" class="g3-btn g3-btn-sm" data-act="ob-lic">出站授权</button>
        <button type="button" class="g3-btn g3-btn-sm" data-act="ob-ref">刷新出站</button>
        <button type="button" class="g3-btn g3-btn-sm" data-act="ob-net">网络模式</button>
        <button type="button" class="g3-btn g3-btn-sm" data-act="ob-wg">创建 WG 中转</button>
        <button type="button" class="g3-btn g3-btn-danger g3-btn-sm" data-act="ob-del">删除出站</button>
      </div>
    `;
    opsCard.querySelectorAll('[data-act]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const ids = parseIdList(opsCard.querySelector('[data-batch-ids]').value);
        const sid = Number(opsCard.querySelector('[data-main-id]').value || 0);
        const auxNum = Number(opsCard.querySelector('[data-aux-num]').value || 0);
        const auxStr = opsCard.querySelector('[data-aux-str]').value.trim();
        const act = btn.dataset.act;
        try {
          if (act === 'reorder') await client.call(OPS.REORDER_REMOTE, { server_ids: ids });
          else if (act === 'batch-act') await client.call(OPS.BATCH_REMOTE_ACTION, { ids });
          else if (act === 'batch-upd') await client.call(OPS.BATCH_REMOTE_UPDATE, { items: ids.map((id) => ({ id, region: auxStr })) });
          else if (act === 'batch-sync') await client.call(OPS.BATCH_REMOTE_DEL_SYNC, { ids });
          else if (act === 'timeout') await client.call(OPS.CONFIG_REMOTE_TIMEOUT, { server_id: sid, use: true, timeout: auxNum });
          else if (act === 'provider') await client.call(OPS.UPDATE_REMOTE_PROVIDER, { id: sid, name: auxStr, auto: true });
          else if (act === 'ob-tag') await client.call(OPS.MANAGE_OUTBOUND_TAG, { params: [sid], action: 'check', tag: auxStr }, { p: [sid], q: { server_id: String(sid) } });
          else if (act === 'ob-lic') await client.call(OPS.OUTBOUND_SET_LICENSE, { params: [sid], license: auxStr }, { p: [sid], q: { server_id: String(sid) } });
          else if (act === 'ob-ref') await client.call(OPS.OUTBOUND_REFRESH, null, { p: [sid], q: { server_id: String(sid) } });
          else if (act === 'ob-net') await client.call(OPS.OUTBOUND_NETWORK_MODE, { params: [sid], network_mode: auxStr || 'auto', outer_family: 'ipv4' }, { p: [sid], q: { server_id: String(sid) } });
          else if (act === 'ob-wg') await client.call(OPS.OUTBOUND_CREATE_WG, { params: [sid], peer_server_id: auxNum, address_family: 'ipv4' }, { p: [sid], q: { server_id: String(sid) } });
          else if (act === 'ob-del') await client.call(OPS.OUTBOUND_DELETE, { params: [sid, auxNum], action: 'delete', tag: auxStr }, { p: [sid, auxNum], q: { server_id: String(sid), peer_server_id: String(auxNum) } });
          notify(`操作 ${act} 已执行`, 'success');
        } catch (err) {
          handleErr(err);
        }
      });
    });

    bodyEl.append(listCard, opsCard);
  }

  function openExtSubModal(item = null) {
    const isEdit = Boolean(item);
    const wrap = document.createElement('div');
    wrap.innerHTML = `
      <div class="g3-form-grid">
        <div class="g3-field"><label class="g3-label">名称</label><input class="g3-input" data-f="name" value="${escapeHtml(item?.name || '')}" /></div>
        <div class="g3-field"><label class="g3-label">User-Agent</label><input class="g3-input" data-f="ua" value="${escapeHtml(item?.user_agent || 'clash-meta/2.4.0')}" /></div>
        ${
          isEdit
            ? `<div class="g3-field">
                <label class="g3-label">流量模式</label>
                <select class="g3-select" data-f="tm">
                  <option value="both" ${item.traffic_mode === 'both' ? 'selected' : ''}>both</option>
                  <option value="upload" ${item.traffic_mode === 'upload' ? 'selected' : ''}>upload</option>
                  <option value="download" ${item.traffic_mode === 'download' ? 'selected' : ''}>download</option>
                  <option value="none" ${item.traffic_mode === 'none' ? 'selected' : ''}>none</option>
                </select>
              </div>`
            : ''
        }
      </div>
      <div class="g3-field"><label class="g3-label">订阅 URL</label><input class="g3-input" data-f="url" value="${escapeHtml(item?.url || '')}" /></div>
    `;
    openModal({
      title: isEdit ? `编辑外部订阅 #${item.id}` : '新建外部订阅',
      content: wrap,
      onOk: async () => {
        const payload = {
          name: wrap.querySelector('[data-f="name"]').value.trim(),
          url: wrap.querySelector('[data-f="url"]').value.trim(),
          user_agent: wrap.querySelector('[data-f="ua"]').value.trim(),
        };
        if (isEdit) {
          payload.id = item.id;
          payload.traffic_mode = wrap.querySelector('[data-f="tm"]').value;
          await client.call(OPS.UPDATE_EXT_SUB, payload, { scope: 'user', q: `id=${item.id}`, p: [item.id] });
          notify('外部订阅已更新', 'success');
        } else {
          await client.call(OPS.CREATE_EXT_SUB, payload, { scope: 'user' });
          notify('外部订阅已创建', 'success');
        }
        await loadCurrentTab();
      },
    });
  }

  function renderExternalSubs() {
    const rows = filterRows(state.extSubs, ['name', 'url', 'username']);
    bodyEl.innerHTML = '';
    const card = document.createElement('div');
    card.className = 'g3-card';
    card.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">外部订阅 (${rows.length})</h3>
        <div class="g3-toolbar">
          <button type="button" class="g3-btn g3-btn-sm" data-sync-all-ext>全部同步</button>
          <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-new-ext>+ 新建外部订阅</button>
        </div>
      </div>
      <div data-ext-table></div>
    `;
    card.querySelector('[data-sync-all-ext]').addEventListener('click', async () => {
      try {
        await client.call(OPS.SYNC_ALL_EXT_SUBS, null, { scope: 'user' });
        notify('全部外部订阅已同步', 'success');
        await loadCurrentTab();
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-new-ext]').addEventListener('click', () => openExtSubModal(null));
    const slot = card.querySelector('[data-ext-table]');
    if (!rows.length) {
      slot.replaceChildren(emptyState('暂无外部订阅'));
    } else {
      slot.replaceChildren(
        dataTable(
          EXT_SUB_COLUMNS.map((c) => ({
            ...c,
            render: (v) => (c.key === 'traffic_mode' ? escapeHtml(formatTrafficMode(v)) : escapeHtml(v ?? '-')),
          })),
          rows,
          [
            {
              label: '同步',
              onClick: async (r) => {
                try {
                  await client.call(OPS.SYNC_EXT_SUB, null, { scope: 'user', q: `id=${r.id}`, p: [r.id] });
                  notify('订阅已同步', 'success');
                  await loadCurrentTab();
                } catch (err) {
                  handleErr(err);
                }
              },
            },
            { label: '编辑', onClick: (r) => openExtSubModal(r) },
            {
              label: '删除',
              danger: true,
              onClick: (r) => {
                openModal({
                  title: '确认删除外部订阅',
                  content: `<p>${escapeHtml(confirmDeleteFederationText('外部订阅', r.name))}</p>`,
                  okText: '删除',
                  onOk: async () => {
                    await client.call(OPS.DELETE_EXT_SUB, { id: r.id }, { scope: 'user', q: `id=${r.id}`, p: [r.id] });
                    notify('外部订阅已删除', 'success');
                    await loadCurrentTab();
                  },
                });
              },
            },
          ],
        ),
      );
    }
    bodyEl.appendChild(card);
  }

  searchEl.addEventListener('input', () => {
    state.keyword = searchEl.value;
    renderBody();
  });
  container.querySelector('[data-g3-refresh]').addEventListener('click', loadCurrentTab);

  renderTabs();
  loadCurrentTab();
}
