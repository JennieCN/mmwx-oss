/**
 * MMWX OSS 控制台 - 转发链管理列表页（F3 + G1 完整接入）
 *
 * 已接 op（Admin 作用域）：
 * - 13c9cec20282c043 (GET)    : 转发链总览列表
 * - 1261bcc619c7c3d3 (GET)    : 链与节点组联合列表
 * - 584350a0440a48b7 (POST)   : 新建转发链
 * - 93b3e94708edfef0 (POST)   : 从节点组批量创建转发链
 * - 916249d8f3441232 (PUT)    : 编辑转发链
 * - c03d3c9a682536dd (DELETE) : 删除转发链
 * - 8ac59fe6254c9a4f (PUT)    : 调整转发链顺序
 * - c2580649e0b25889 (POST)   : 下发/应用转发链
 * - 346f38df6f9e8235 (GET)    : 端点服务器列表 (remote-servers-list)
 * - 41d0e2e7372eadd3 (GET)    : 获取转发全局设置 (forward-settings)
 * - 5db7e726f6350e68 (PUT)    : 保存转发全局设置 (forward-settings)
 * - c8afa1cffd159c9c (GET)    : 转发节点组列表
 * - cffff55c6a0cc6ad (POST)   : 新建转发节点组
 * - 9ba6cfaa56985381 (GET)    : 节点组详情
 * - ec849d2097f08793 (POST)   : 测试节点组内延迟
 * - efb66dffa4322410 (GET)    : 获取节点组入口调度
 * - cedc8396e4e99dd2 (PUT)    : 更新节点组入口调度
 * - ca2617168401209e (GET)    : 线路端点列表
 * - daf9e932b485410b (POST)   : 新建线路端点
 * - 86095800f9ba68b4 (PUT)    : 更新线路端点
 * - 74e082d99d5c3a1c (DELETE) : 删除线路端点
 * - 41338a4bfa22dd2e (POST)   : 测试线路端点
 *
 * 未接 op（属于用户端 ScopeUser，非管理员列表页职责）：
 * - 5c2c23b2cbb726e2, ba87cd460fa19b1b, 7146596dfe4b4581, 7b4d373b447f51bf, d44be62f926c28e9
 */

import { formatDeleteConfirm, filterItemsByQuery } from '../nodes/index.js';
import { render as renderDetail } from './detail.js';

export const FORWARD_OPS = {
  OVERVIEW: '13c9cec20282c043',
  CHAINS_AND_GROUPS: '1261bcc619c7c3d3',
  CREATE: '584350a0440a48b7',
  CREATE_FROM_GROUPS: '93b3e94708edfef0',
  UPDATE: '916249d8f3441232',
  DELETE: 'c03d3c9a682536dd',
  REORDER: '8ac59fe6254c9a4f',
  APPLY: 'c2580649e0b25889',
  REMOTE_SERVERS: '346f38df6f9e8235',
  SETTINGS_GET: '41d0e2e7372eadd3',
  SETTINGS_PUT: '5db7e726f6350e68',
  GROUPS_LIST: 'c8afa1cffd159c9c',
  GROUP_CREATE: 'cffff55c6a0cc6ad',
  GROUP_DETAIL: '9ba6cfaa56985381',
  GROUP_LATENCY: 'ec849d2097f08793',
  ENTRY_SCHEDULE_GET: 'efb66dffa4322410',
  ENTRY_SCHEDULE_PUT: 'cedc8396e4e99dd2',
  LINE_ENDPOINTS_LIST: 'ca2617168401209e',
  LINE_ENDPOINT_CREATE: 'daf9e932b485410b',
  LINE_ENDPOINT_UPDATE: '86095800f9ba68b4',
  LINE_ENDPOINT_DELETE: '74e082d99d5c3a1c',
  LINE_ENDPOINT_TEST: '41338a4bfa22dd2e',
};

export const FORWARD_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: '转发链名称' },
  { key: 'engine', label: '引擎', format: (v) => v || 'default' },
  {
    key: 'port_range_start',
    label: '端口范围',
    format: (_, row) => `${row?.port_range_start || 0} - ${row?.port_range_end || 0}`,
  },
  {
    key: 'hops',
    label: '跳数',
    format: (v) => (Array.isArray(v) ? v.length : 0),
  },
  { key: 'dns_domain', label: '入口 DNS', format: (v) => v || '-' },
];

export function buildForwardSettingsPayload(input = {}) {
  return {
    hide_exit_nodes: Boolean(input?.hide_exit_nodes),
  };
}

export function buildCreateChainFromGroupsPayload(input = {}) {
  const name = String(input?.name ?? '').trim();
  if (!name) {
    throw new Error('转发链名称不能为空');
  }
  const rawGroups = Array.isArray(input?.group_ids ?? input?.groupIds)
    ? (input.group_ids ?? input.groupIds)
    : [];
  const group_ids = rawGroups
    .map((v) => Number(v))
    .filter((n) => Number.isInteger(n) && n > 0);
  const rawAddrs = input?.server_addrs ?? input?.serverAddrs;
  const server_addrs = {};
  if (rawAddrs && typeof rawAddrs === 'object' && !Array.isArray(rawAddrs)) {
    for (const [k, v] of Object.entries(rawAddrs)) {
      const key = String(k).trim();
      const val = String(v ?? '').trim();
      if (key && val) server_addrs[key] = val;
    }
  }
  return { name, group_ids, server_addrs };
}

export function buildForwardGroupPayload(input = {}) {
  const name = String(input?.name ?? '').trim();
  if (!name) {
    throw new Error('节点组名称不能为空');
  }
  const balance_strategy = String(input?.balance_strategy || 'round_robin').trim() || 'round_robin';
  const multNum = Number(input?.traffic_multiplier ?? 1);
  const traffic_multiplier = Number.isFinite(multNum) && multNum > 0 ? multNum : 1;
  const rawMembers = Array.isArray(input?.members) ? input.members : [];
  const members = rawMembers
    .filter((m) => Number(m?.server_id) > 0)
    .map((m, idx) => ({
      server_id: Number(m.server_id),
      weight: Number(m.weight) > 0 ? Number(m.weight) : 1,
      seq: Number.isFinite(Number(m.seq)) ? Number(m.seq) : idx,
      dns_line: String(m.dns_line ?? '').trim(),
    }));
  return {
    name,
    balance_strategy,
    dns_domain: String(input?.dns_domain ?? '').trim(),
    dns_provider_id: Number(input?.dns_provider_id || 0),
    failover_enabled: input?.failover_enabled === undefined ? true : Boolean(input.failover_enabled),
    offline_ms_threshold: Number(input?.offline_ms_threshold || 0),
    traffic_multiplier,
    members,
  };
}

export function buildEntrySchedulePayload(input = {}) {
  return {
    enabled: Boolean(input?.enabled),
    members: Array.isArray(input?.members) ? input.members : [],
  };
}

export function buildLineEndpointPayload(input = {}) {
  const server_id = Number(input?.server_id || 0);
  const name = String(input?.name ?? '').trim();
  if (server_id <= 0) {
    throw new Error('请选择所属服务器');
  }
  if (!name) {
    throw new Error('线路端点名称不能为空');
  }
  return {
    server_id,
    name,
    peer_src_ips: String(input?.peer_src_ips ?? '').trim(),
  };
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
  let chains = [];
  let groups = [];
  let remoteServers = [];
  let lineEndpoints = [];
  let forwardSettings = { hide_exit_nodes: false };
  let activeTab = 'chains';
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
      const [ovRes, cgRes, grpRes, srvRes, setRes, epRes] = await Promise.all([
        client.call(FORWARD_OPS.OVERVIEW, {}, { scope: 'admin' }),
        client.call(FORWARD_OPS.CHAINS_AND_GROUPS, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(FORWARD_OPS.GROUPS_LIST, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(FORWARD_OPS.REMOTE_SERVERS, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(FORWARD_OPS.SETTINGS_GET, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(FORWARD_OPS.LINE_ENDPOINTS_LIST, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
      ]);
      chains = ovRes.data?.chains || cgRes.data?.chains || [];
      groups = grpRes.data?.groups || cgRes.data?.groups || [];
      remoteServers = srvRes.data?.servers || epRes.data?.servers || [];
      lineEndpoints = epRes.data?.endpoints || [];
      forwardSettings = {
        hide_exit_nodes: Boolean(setRes.data?.hide_exit_nodes),
      };
      draw();
    } catch (err) {
      const msg = handleRpcError(err);
      container.innerHTML = `
        <div class="f3-page">
          <div class="f3-error-card">
            <span>加载转发链列表失败：${escapeHtml(msg)}</span>
            <button class="f3-btn" data-action="retry">重试</button>
          </div>
        </div>
      `;
      container.querySelector('[data-action="retry"]')?.addEventListener('click', load);
    }
  }

  function openModalBox(title, bodyHtml, onBind) {
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">${escapeHtml(title)}</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        ${bodyHtml}
      </div>
    `;
    document.body.appendChild(backdrop);
    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));
    onBind?.(backdrop, close);
  }

  function openFormModal(existing = null) {
    const isEdit = Boolean(existing);
    openModalBox(
      isEdit ? '编辑转发链' : '新建转发链',
      `
        <form id="f3-forward-form">
          <div class="f3-form-group">
            <label class="f3-label">转发链名称 *</label>
            <input class="f3-input" name="name" value="${escapeHtml(existing?.name || '')}" placeholder="例如 沪港 IEPL 链" required />
          </div>
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">转发引擎</label>
              <input class="f3-input" name="engine" value="${escapeHtml(existing?.engine || 'realm')}" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">入口 DNS 域名</label>
              <input class="f3-input" name="dns_domain" value="${escapeHtml(existing?.dns_domain || '')}" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">起始端口</label>
              <input class="f3-input" name="port_range_start" type="number" value="${escapeHtml(existing?.port_range_start ?? 10000)}" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">结束端口</label>
              <input class="f3-input" name="port_range_end" type="number" value="${escapeHtml(existing?.port_range_end ?? 20000)}" />
            </div>
          </div>
          <div class="f3-actions" style="margin-top:8px">
            <label class="f3-checkbox-row">
              <input type="checkbox" name="client_ip_passthrough" ${existing?.client_ip_passthrough ? 'checked' : ''} /> 客户端 IP 透传
            </label>
            <label class="f3-checkbox-row">
              <input type="checkbox" name="sticky" ${existing?.sticky ? 'checked' : ''} /> 会话粘性
            </label>
          </div>
          <div id="f3-forward-err"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">${isEdit ? '保存' : '创建'}</button>
          </div>
        </form>
      `,
      (backdrop, close) => {
        const form = backdrop.querySelector('#f3-forward-form');
        form.addEventListener('submit', async (e) => {
          e.preventDefault();
          const btn = form.querySelector('button[type="submit"]');
          const errBox = form.querySelector('#f3-forward-err');
          errBox.innerHTML = '';
          btn.disabled = true;
          btn.textContent = '处理中…';
          try {
            const fd = new FormData(form);
            const payload = {
              name: String(fd.get('name') || '').trim(),
              engine: String(fd.get('engine') || '').trim(),
              dns_domain: String(fd.get('dns_domain') || '').trim(),
              port_range_start: Number(fd.get('port_range_start') || 0),
              port_range_end: Number(fd.get('port_range_end') || 0),
              client_ip_passthrough: form.querySelector('[name="client_ip_passthrough"]').checked,
              sticky: form.querySelector('[name="sticky"]').checked,
            };
            if (isEdit) {
              await client.call(
                FORWARD_OPS.UPDATE,
                { ...payload, id: existing.id },
                { scope: 'admin', p: [existing.id], q: { chain_id: String(existing.id) } },
              );
              showToast('已保存');
            } else {
              await client.call(FORWARD_OPS.CREATE, payload, { scope: 'admin' });
              showToast('转发链已创建');
            }
            close();
            load();
          } catch (err) {
            const msg = handleRpcError(err);
            errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
          } finally {
            btn.disabled = false;
            btn.textContent = isEdit ? '保存' : '创建';
          }
        });
      },
    );
  }

  function openCreateFromGroupsModal() {
    openModalBox(
      '从节点组批量创建转发链',
      `
        <form id="f3-from-groups-form">
          <div class="f3-form-group">
            <label class="f3-label">转发链名称 *</label>
            <input class="f3-input" name="name" placeholder="例如 广港双跳链" required />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">选择跳点节点组（按勾选顺序）</label>
            <div class="f3-actions" style="flex-direction:column;align-items:flex-start;gap:6px;max-height:180px;overflow:auto;padding:8px;border:1px solid #242d42;border-radius:6px">
              ${groups.length === 0
                ? '<span class="f3-subtitle">暂无节点组，请先在「节点组管理」中创建</span>'
                : groups.map((g) => `
                    <label class="f3-checkbox-row">
                      <input type="checkbox" name="group_id" value="${escapeHtml(g.id)}" />
                      ${escapeHtml(g.name)} (ID: ${escapeHtml(g.id)}, ${escapeHtml((g.members || []).length)} 成员)
                    </label>
                  `).join('')}
            </div>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">手动服务器地址映射（可选，JSON 格式 {"server_id": "ip"}）</label>
            <textarea class="f3-input" name="server_addrs" rows="3" placeholder='{"1": "1.2.3.4"}'></textarea>
          </div>
          <div id="f3-from-groups-err"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">创建转发链</button>
          </div>
        </form>
      `,
      (backdrop, close) => {
        const form = backdrop.querySelector('#f3-from-groups-form');
        form.addEventListener('submit', async (e) => {
          e.preventDefault();
          const btn = form.querySelector('button[type="submit"]');
          const errBox = form.querySelector('#f3-from-groups-err');
          errBox.innerHTML = '';
          btn.disabled = true;
          btn.textContent = '处理中…';
          try {
            const fd = new FormData(form);
            const groupIds = Array.from(form.querySelectorAll('input[name="group_id"]:checked')).map((el) => Number(el.value));
            const rawAddrText = String(fd.get('server_addrs') || '').trim();
            let serverAddrs = {};
            if (rawAddrText) {
              serverAddrs = JSON.parse(rawAddrText);
            }
            const payload = buildCreateChainFromGroupsPayload({
              name: fd.get('name'),
              groupIds,
              serverAddrs,
            });
            await client.call(FORWARD_OPS.CREATE_FROM_GROUPS, payload, { scope: 'admin' });
            showToast('已从节点组创建转发链');
            close();
            load();
          } catch (err) {
            const msg = handleRpcError(err);
            errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
          } finally {
            btn.disabled = false;
            btn.textContent = '创建转发链';
          }
        });
      },
    );
  }

  function openCreateGroupModal() {
    openModalBox(
      '新建转发节点组',
      `
        <form id="f3-group-create-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">节点组名称 *</label>
              <input class="f3-input" name="name" placeholder="例如 深圳入口组" required />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">负载均衡策略</label>
              <select class="f3-input" name="balance_strategy">
                <option value="round_robin">轮询 (round_robin)</option>
                <option value="least_conn">最少连接 (least_conn)</option>
                <option value="weighted">加权 (weighted)</option>
                <option value="random">随机 (random)</option>
              </select>
            </div>
            <div class="f3-form-group">
              <label class="f3-label">DNS 域名</label>
              <input class="f3-input" name="dns_domain" placeholder="可选" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">流量倍率</label>
              <input class="f3-input" name="traffic_multiplier" type="number" step="0.1" value="1" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">离线阈值 (ms)</label>
              <input class="f3-input" name="offline_ms_threshold" type="number" value="0" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">故障转移</label>
              <label class="f3-checkbox-row" style="padding-top:8px">
                <input type="checkbox" name="failover_enabled" checked /> 启用故障自动转移
              </label>
            </div>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">成员服务器</label>
            <div class="f3-actions" style="flex-direction:column;align-items:flex-start;gap:6px;max-height:160px;overflow:auto;padding:8px;border:1px solid #242d42;border-radius:6px">
              ${remoteServers.length === 0
                ? '<span class="f3-subtitle">暂无可选服务器</span>'
                : remoteServers.map((s) => `
                    <label class="f3-checkbox-row">
                      <input type="checkbox" name="member_server_id" value="${escapeHtml(s.id)}" />
                      #${escapeHtml(s.id)} ${escapeHtml(s.name)} (${escapeHtml(s.ip_address || '-')})
                    </label>
                  `).join('')}
            </div>
          </div>
          <div id="f3-group-err"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">创建节点组</button>
          </div>
        </form>
      `,
      (backdrop, close) => {
        const form = backdrop.querySelector('#f3-group-create-form');
        form.addEventListener('submit', async (e) => {
          e.preventDefault();
          const btn = form.querySelector('button[type="submit"]');
          const errBox = form.querySelector('#f3-group-err');
          errBox.innerHTML = '';
          btn.disabled = true;
          btn.textContent = '处理中…';
          try {
            const fd = new FormData(form);
            const members = Array.from(form.querySelectorAll('input[name="member_server_id"]:checked')).map((el, idx) => ({
              server_id: Number(el.value),
              weight: 1,
              seq: idx,
            }));
            const payload = buildForwardGroupPayload({
              name: fd.get('name'),
              balance_strategy: fd.get('balance_strategy'),
              dns_domain: fd.get('dns_domain'),
              traffic_multiplier: Number(fd.get('traffic_multiplier') || 1),
              offline_ms_threshold: Number(fd.get('offline_ms_threshold') || 0),
              failover_enabled: form.querySelector('[name="failover_enabled"]').checked,
              members,
            });
            await client.call(FORWARD_OPS.GROUP_CREATE, payload, { scope: 'admin' });
            showToast('节点组已创建');
            close();
            load();
          } catch (err) {
            const msg = handleRpcError(err);
            errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
          } finally {
            btn.disabled = false;
            btn.textContent = '创建节点组';
          }
        });
      },
    );
  }

  async function openGroupDetailModal(groupId) {
    try {
      const res = await client.call(FORWARD_OPS.GROUP_DETAIL, null, { scope: 'admin', p: [groupId], q: { id: String(groupId) } });
      const d = res.data || {};
      const members = Array.isArray(d.members) ? d.members : [];
      openModalBox(
        `节点组详情：${d.name || `#${groupId}`}`,
        `
          <div class="f3-summary-bar">
            <span>策略：<strong>${escapeHtml(d.balance_strategy || '-')}</strong></span>
            <span>DNS 域名：<strong>${escapeHtml(d.dns_domain || '-')}</strong></span>
            <span>故障转移：<strong>${d.failover_enabled ? '已启用' : '未启用'}</strong></span>
          </div>
          <div class="f3-table-wrap">
            <table class="f3-table">
              <thead><tr><th>服务器 ID</th><th>权重</th><th>顺序</th><th>DNS 线路</th></tr></thead>
              <tbody>
                ${members.length === 0
                  ? '<tr><td colspan="4">暂无成员</td></tr>'
                  : members.map((m) => `
                      <tr>
                        <td>${escapeHtml(m.server_id)}</td>
                        <td>${escapeHtml(m.weight)}</td>
                        <td>${escapeHtml(m.seq)}</td>
                        <td>${escapeHtml(m.dns_line || '-')}</td>
                      </tr>
                    `).join('')}
              </tbody>
            </table>
          </div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>关闭</button>
          </div>
        `,
      );
    } catch (err) {
      handleRpcError(err);
    }
  }

  async function openEntryScheduleModal(groupId, groupName) {
    try {
      const res = await client.call(FORWARD_OPS.ENTRY_SCHEDULE_GET, null, { scope: 'admin', p: [groupId], q: { group_id: String(groupId) } });
      const cur = res.data || { enabled: false, members: [] };
      openModalBox(
        `入口调度配置：${groupName || `#${groupId}`}`,
        `
          <form id="f3-entry-schedule-form">
            <div class="f3-form-group">
              <label class="f3-checkbox-row">
                <input type="checkbox" name="enabled" ${cur.enabled ? 'checked' : ''} /> 启用入口分时调度
              </label>
            </div>
            <div class="f3-form-group">
              <label class="f3-label">调度窗口配置 (JSON 数组)</label>
              <textarea class="f3-input f3-mono" name="members" rows="5">${escapeHtml(JSON.stringify(cur.members || [], null, 2))}</textarea>
            </div>
            <div id="f3-schedule-err"></div>
            <div class="f3-modal-footer">
              <button type="button" class="f3-btn" data-close>取消</button>
              <button type="submit" class="f3-btn f3-btn-primary">保存调度</button>
            </div>
          </form>
        `,
        (backdrop, close) => {
          const form = backdrop.querySelector('#f3-entry-schedule-form');
          form.addEventListener('submit', async (e) => {
            e.preventDefault();
            const btn = form.querySelector('button[type="submit"]');
            const errBox = form.querySelector('#f3-schedule-err');
            errBox.innerHTML = '';
            btn.disabled = true;
            btn.textContent = '处理中…';
            try {
              const enabled = form.querySelector('[name="enabled"]').checked;
              const rawText = String(form.querySelector('[name="members"]').value || '[]').trim();
              const parsedMembers = rawText ? JSON.parse(rawText) : [];
              const payload = buildEntrySchedulePayload({ enabled, members: parsedMembers });
              await client.call(
                FORWARD_OPS.ENTRY_SCHEDULE_PUT,
                payload,
                { scope: 'admin', p: [groupId], q: { group_id: String(groupId) } },
              );
              showToast('入口调度已保存');
              close();
            } catch (err) {
              const msg = handleRpcError(err);
              errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
            } finally {
              btn.disabled = false;
              btn.textContent = '保存调度';
            }
          });
        },
      );
    } catch (err) {
      handleRpcError(err);
    }
  }

  function openEndpointModal(existing = null) {
    const isEdit = Boolean(existing);
    openModalBox(
      isEdit ? '编辑线路端点' : '新建线路端点',
      `
        <form id="f3-endpoint-form">
          <div class="f3-form-group">
            <label class="f3-label">所属服务器 *</label>
            <select class="f3-input" name="server_id" required>
              <option value="">请选择服务器</option>
              ${remoteServers.map((s) => `
                <option value="${escapeHtml(s.id)}" ${Number(existing?.server_id) === Number(s.id) ? 'selected' : ''}>
                  #${escapeHtml(s.id)} ${escapeHtml(s.name)} (${escapeHtml(s.ip_address || '-')})
                </option>
              `).join('')}
            </select>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">端点名称 *</label>
            <input class="f3-input" name="name" value="${escapeHtml(existing?.name || '')}" placeholder="例如 电信入口端点" required />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">对端源 IP 列表（逗号分隔）</label>
            <input class="f3-input" name="peer_src_ips" value="${escapeHtml(existing?.peer_src_ips || '')}" placeholder="例如 1.1.1.1,2.2.2.2" />
          </div>
          <div id="f3-endpoint-err"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">${isEdit ? '保存' : '创建'}</button>
          </div>
        </form>
      `,
      (backdrop, close) => {
        const form = backdrop.querySelector('#f3-endpoint-form');
        form.addEventListener('submit', async (e) => {
          e.preventDefault();
          const btn = form.querySelector('button[type="submit"]');
          const errBox = form.querySelector('#f3-endpoint-err');
          errBox.innerHTML = '';
          btn.disabled = true;
          btn.textContent = '处理中…';
          try {
            const fd = new FormData(form);
            const payload = buildLineEndpointPayload({
              server_id: Number(fd.get('server_id') || 0),
              name: fd.get('name'),
              peer_src_ips: fd.get('peer_src_ips'),
            });
            if (isEdit) {
              await client.call(
                FORWARD_OPS.LINE_ENDPOINT_UPDATE,
                payload,
                { scope: 'admin', p: [existing.id], q: { id: String(existing.id) } },
              );
              showToast('线路端点已更新');
            } else {
              await client.call(FORWARD_OPS.LINE_ENDPOINT_CREATE, payload, { scope: 'admin' });
              showToast('线路端点已创建');
            }
            close();
            load();
          } catch (err) {
            const msg = handleRpcError(err);
            errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
          } finally {
            btn.disabled = false;
            btn.textContent = isEdit ? '保存' : '创建';
          }
        });
      },
    );
  }

  async function moveChain(index, dir) {
    const target = index + dir;
    if (target < 0 || target >= chains.length) return;
    const reordered = chains.slice();
    const [moved] = reordered.splice(index, 1);
    reordered.splice(target, 0, moved);
    const ids = reordered.map((c) => c.id);
    try {
      await client.call(FORWARD_OPS.REORDER, { ids }, { scope: 'admin' });
      showToast('转发链顺序已保存');
      load();
    } catch (err) {
      handleRpcError(err);
    }
  }

  function renderChainsTab() {
    const filtered = filterItemsByQuery(chains, searchQuery, ['name', 'engine', 'dns_domain']);
    return `
      <div class="f3-toolbar">
        <input class="f3-search" type="search" placeholder="搜索转发链名称 / 引擎 / DNS 域名…" value="${escapeHtml(searchQuery)}" />
        <div class="f3-actions">
          <button class="f3-btn" data-action="create-from-groups">从节点组创建</button>
          <button class="f3-btn f3-btn-primary" data-action="create">新建转发链</button>
        </div>
      </div>

      ${filtered.length === 0
        ? `<div class="f3-table-wrap"><div class="f3-empty">暂无数据</div></div>`
        : `<div class="f3-table-wrap">
            <table class="f3-table">
              <thead>
                <tr>
                  ${FORWARD_COLUMNS.map((c) => `<th>${escapeHtml(c.label)}</th>`).join('')}
                  <th>特性</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                ${filtered.map((ch, idx) => `
                  <tr data-id="${escapeHtml(ch.id)}">
                    <td>${escapeHtml(ch.id)}</td>
                    <td><strong>${escapeHtml(ch.name)}</strong></td>
                    <td class="f3-mono">${escapeHtml(ch.engine || 'default')}</td>
                    <td class="f3-mono">${escapeHtml(ch.port_range_start || 0)} - ${escapeHtml(ch.port_range_end || 0)}</td>
                    <td>${escapeHtml(Array.isArray(ch.hops) ? ch.hops.length : 0)}</td>
                    <td class="f3-mono">${escapeHtml(ch.dns_domain || '-')}</td>
                    <td>
                      ${ch.sticky ? '<span class="f3-badge f3-badge-ok">粘性</span> ' : ''}
                      ${ch.client_ip_passthrough ? '<span class="f3-badge f3-badge-ok">IP透传</span>' : ''}
                      ${!ch.sticky && !ch.client_ip_passthrough ? '<span class="f3-badge f3-badge-off">标准</span>' : ''}
                    </td>
                    <td>
                      <div class="f3-row-actions">
                        <button class="f3-btn f3-btn-sm" data-detail="${escapeHtml(ch.id)}">拓扑详情</button>
                        <button class="f3-btn f3-btn-sm" data-edit="${escapeHtml(ch.id)}">编辑</button>
                        <button class="f3-btn f3-btn-sm" data-apply="${escapeHtml(ch.id)}">下发</button>
                        <button class="f3-btn f3-btn-sm" data-up="${idx}" ${idx === 0 || searchQuery ? 'disabled' : ''}>上移</button>
                        <button class="f3-btn f3-btn-sm" data-down="${idx}" ${idx === filtered.length - 1 || searchQuery ? 'disabled' : ''}>下移</button>
                        <button class="f3-btn f3-btn-sm f3-btn-danger" data-del="${escapeHtml(ch.id)}">删除</button>
                      </div>
                    </td>
                  </tr>
                `).join('')}
              </tbody>
            </table>
          </div>`}
    `;
  }

  function renderGroupsTab() {
    return `
      <div class="f3-toolbar">
        <div class="f3-subtitle">共 ${groups.length} 个转发节点组</div>
        <div class="f3-actions">
          <button class="f3-btn f3-btn-primary" data-action="create-group">新建节点组</button>
        </div>
      </div>
      ${groups.length === 0
        ? '<div class="f3-table-wrap"><div class="f3-empty">暂无节点组</div></div>'
        : `<div class="f3-table-wrap">
            <table class="f3-table">
              <thead>
                <tr>
                  <th>ID</th>
                  <th>节点组名称</th>
                  <th>均衡策略</th>
                  <th>DNS 域名</th>
                  <th>故障转移</th>
                  <th>流量倍率</th>
                  <th>成员数</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                ${groups.map((g) => `
                  <tr>
                    <td>${escapeHtml(g.id)}</td>
                    <td><strong>${escapeHtml(g.name)}</strong></td>
                    <td class="f3-mono">${escapeHtml(g.balance_strategy || 'round_robin')}</td>
                    <td class="f3-mono">${escapeHtml(g.dns_domain || '-')}</td>
                    <td>${g.failover_enabled ? '<span class="f3-badge f3-badge-ok">开启</span>' : '<span class="f3-badge f3-badge-off">关闭</span>'}</td>
                    <td>${escapeHtml(g.traffic_multiplier ?? 1)}</td>
                    <td>${escapeHtml(Array.isArray(g.members) ? g.members.length : 0)}</td>
                    <td>
                      <div class="f3-row-actions">
                        <button class="f3-btn f3-btn-sm" data-group-detail="${escapeHtml(g.id)}">详情</button>
                        <button class="f3-btn f3-btn-sm" data-group-latency="${escapeHtml(g.id)}">测延迟</button>
                        <button class="f3-btn f3-btn-sm" data-group-schedule="${escapeHtml(g.id)}">入口调度</button>
                      </div>
                    </td>
                  </tr>
                `).join('')}
              </tbody>
            </table>
          </div>`}
    `;
  }

  function renderEndpointsTab() {
    return `
      <div class="f3-toolbar">
        <div class="f3-subtitle">共 ${lineEndpoints.length} 条线路端点配置</div>
        <div class="f3-actions">
          <button class="f3-btn f3-btn-primary" data-action="create-endpoint">新建线路端点</button>
        </div>
      </div>
      ${lineEndpoints.length === 0
        ? '<div class="f3-table-wrap"><div class="f3-empty">暂无线路端点</div></div>'
        : `<div class="f3-table-wrap">
            <table class="f3-table">
              <thead>
                <tr>
                  <th>ID</th>
                  <th>端点名称</th>
                  <th>服务器 ID</th>
                  <th>对端源 IP</th>
                  <th>更新时间</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                ${lineEndpoints.map((ep) => `
                  <tr>
                    <td>${escapeHtml(ep.id)}</td>
                    <td><strong>${escapeHtml(ep.name)}</strong></td>
                    <td>${escapeHtml(ep.server_id)}</td>
                    <td class="f3-mono">${escapeHtml(ep.peer_src_ips || '-')}</td>
                    <td>${escapeHtml(ep.updated_at || ep.created_at || '-')}</td>
                    <td>
                      <div class="f3-row-actions">
                        <button class="f3-btn f3-btn-sm" data-ep-test="${escapeHtml(ep.id)}">测试</button>
                        <button class="f3-btn f3-btn-sm" data-ep-edit="${escapeHtml(ep.id)}">编辑</button>
                        <button class="f3-btn f3-btn-sm f3-btn-danger" data-ep-del="${escapeHtml(ep.id)}">删除</button>
                      </div>
                    </td>
                  </tr>
                `).join('')}
              </tbody>
            </table>
          </div>`}
    `;
  }

  function renderSettingsTab() {
    return `
      <form class="f3-card" id="f3-forward-settings-form">
        <h3 class="f3-card-title">转发全局设置</h3>
        <div class="f3-form-group">
          <label class="f3-checkbox-row">
            <input type="checkbox" name="hide_exit_nodes" ${forwardSettings.hide_exit_nodes ? 'checked' : ''} />
            新建 / 绑定转发链节点时隐藏出口节点
          </label>
        </div>
        <div class="f3-actions">
          <button type="submit" class="f3-btn f3-btn-primary">保存设置</button>
        </div>
      </form>
    `;
  }

  function draw() {
    const tabBody =
      activeTab === 'groups'
        ? renderGroupsTab()
        : activeTab === 'endpoints'
          ? renderEndpointsTab()
          : activeTab === 'settings'
            ? renderSettingsTab()
            : renderChainsTab();

    container.innerHTML = `
      <div class="f3-page">
        <div class="f3-header">
          <div>
            <h2 class="f3-title">转发链管理</h2>
            <div class="f3-subtitle">共 ${chains.length} 条转发链 · ${groups.length} 个节点组 · 可用端点服务器 ${remoteServers.length} 台</div>
          </div>
          <div class="f3-actions">
            <button class="f3-btn" data-action="refresh">刷新</button>
          </div>
        </div>

        <div class="f3-tabs">
          <button class="f3-tab ${activeTab === 'chains' ? 'is-active' : ''}" data-tab="chains">转发链 (${chains.length})</button>
          <button class="f3-tab ${activeTab === 'groups' ? 'is-active' : ''}" data-tab="groups">节点组管理 (${groups.length})</button>
          <button class="f3-tab ${activeTab === 'endpoints' ? 'is-active' : ''}" data-tab="endpoints">线路端点 (${lineEndpoints.length})</button>
          <button class="f3-tab ${activeTab === 'settings' ? 'is-active' : ''}" data-tab="settings">全局设置</button>
        </div>

        ${tabBody}
      </div>
    `;

    container.querySelector('[data-action="refresh"]')?.addEventListener('click', load);
    container.querySelectorAll('[data-tab]').forEach((btn) => {
      btn.addEventListener('click', () => {
        activeTab = btn.getAttribute('data-tab') || 'chains';
        draw();
      });
    });

    // Chains tab events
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
    container.querySelector('[data-action="create"]')?.addEventListener('click', () => openFormModal(null));
    container.querySelector('[data-action="create-from-groups"]')?.addEventListener('click', openCreateFromGroupsModal);

    container.querySelectorAll('[data-detail]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const id = Number(btn.getAttribute('data-detail'));
        const chain = chains.find((c) => Number(c.id) === id);
        if (typeof ctx.onNavigate === 'function') {
          ctx.onNavigate('forward/detail', { id, chain });
        } else {
          renderDetail(container, { ...ctx, id, chain, onBack: () => render(container, ctx) });
        }
      });
    });

    container.querySelectorAll('[data-edit]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const id = Number(btn.getAttribute('data-edit'));
        const chain = chains.find((c) => Number(c.id) === id);
        if (chain) openFormModal(chain);
      });
    });

    container.querySelectorAll('[data-apply]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-apply'));
        btn.disabled = true;
        btn.textContent = '处理中…';
        try {
          await client.call(FORWARD_OPS.APPLY, {}, { scope: 'admin', p: [id], q: { chain_id: String(id) } });
          showToast('转发链规则已下发');
        } catch (err) {
          handleRpcError(err);
        } finally {
          btn.disabled = false;
          btn.textContent = '下发';
        }
      });
    });

    container.querySelectorAll('[data-up]').forEach((btn) => {
      btn.addEventListener('click', () => moveChain(Number(btn.getAttribute('data-up')), -1));
    });
    container.querySelectorAll('[data-down]').forEach((btn) => {
      btn.addEventListener('click', () => moveChain(Number(btn.getAttribute('data-down')), 1));
    });

    container.querySelectorAll('[data-del]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-del'));
        const chain = chains.find((c) => Number(c.id) === id);
        if (!chain) return;
        if (!confirm(formatDeleteConfirm(chain.name))) return;
        btn.disabled = true;
        btn.textContent = '处理中…';
        try {
          await client.call(FORWARD_OPS.DELETE, {}, { scope: 'admin', p: [id], q: { chain_id: String(id) } });
          showToast('转发链已删除');
          load();
        } catch (err) {
          handleRpcError(err);
          btn.disabled = false;
          btn.textContent = '删除';
        }
      });
    });

    // Groups tab events
    container.querySelector('[data-action="create-group"]')?.addEventListener('click', openCreateGroupModal);
    container.querySelectorAll('[data-group-detail]').forEach((btn) => {
      btn.addEventListener('click', () => openGroupDetailModal(Number(btn.getAttribute('data-group-detail'))));
    });
    container.querySelectorAll('[data-group-latency]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const gid = Number(btn.getAttribute('data-group-latency'));
        btn.disabled = true;
        btn.textContent = '测试中…';
        try {
          const res = await client.call(FORWARD_OPS.GROUP_LATENCY, {}, { scope: 'admin', p: [gid], q: { id: String(gid) } });
          const results = res.data?.results || [];
          openModalBox(
            `节点组 #${gid} 延迟测试结果`,
            `
              <div class="f3-table-wrap">
                <table class="f3-table">
                  <thead><tr><th>服务器 ID</th><th>状态</th><th>延迟 (ms)</th></tr></thead>
                  <tbody>
                    ${results.length === 0
                      ? '<tr><td colspan="3">暂无成员结果</td></tr>'
                      : results.map((r) => `
                          <tr>
                            <td>${escapeHtml(r.server_id)}</td>
                            <td>${r.ok ? '<span class="f3-badge f3-badge-ok">正常</span>' : '<span class="f3-badge f3-badge-err">异常</span>'}</td>
                            <td class="f3-mono">${escapeHtml(r.rtt_ms ?? '-')}</td>
                          </tr>
                        `).join('')}
                  </tbody>
                </table>
              </div>
              <div class="f3-modal-footer"><button type="button" class="f3-btn" data-close>关闭</button></div>
            `,
          );
        } catch (err) {
          handleRpcError(err);
        } finally {
          btn.disabled = false;
          btn.textContent = '测延迟';
        }
      });
    });
    container.querySelectorAll('[data-group-schedule]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const gid = Number(btn.getAttribute('data-group-schedule'));
        const grp = groups.find((g) => Number(g.id) === gid);
        openEntryScheduleModal(gid, grp?.name);
      });
    });

    // Line endpoints tab events
    container.querySelector('[data-action="create-endpoint"]')?.addEventListener('click', () => openEndpointModal(null));
    container.querySelectorAll('[data-ep-edit]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const id = Number(btn.getAttribute('data-ep-edit'));
        const ep = lineEndpoints.find((item) => Number(item.id) === id);
        if (ep) openEndpointModal(ep);
      });
    });
    container.querySelectorAll('[data-ep-test]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-ep-test'));
        btn.disabled = true;
        btn.textContent = '测试中…';
        try {
          const res = await client.call(FORWARD_OPS.LINE_ENDPOINT_TEST, { timeout: 5 }, { scope: 'admin', p: [id], q: { id: String(id) } });
          const tests = res.data?.tests || [];
          showToast(`端点 #${id} 测试完成，共 ${tests.length} 条映射`);
        } catch (err) {
          handleRpcError(err);
        } finally {
          btn.disabled = false;
          btn.textContent = '测试';
        }
      });
    });
    container.querySelectorAll('[data-ep-del]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-ep-del'));
        const ep = lineEndpoints.find((item) => Number(item.id) === id);
        if (!ep) return;
        if (!confirm(formatDeleteConfirm(ep.name))) return;
        btn.disabled = true;
        btn.textContent = '处理中…';
        try {
          await client.call(FORWARD_OPS.LINE_ENDPOINT_DELETE, {}, { scope: 'admin', p: [id], q: { id: String(id) } });
          showToast('线路端点已删除');
          load();
        } catch (err) {
          handleRpcError(err);
          btn.disabled = false;
          btn.textContent = '删除';
        }
      });
    });

    // Settings tab events
    const settingsForm = container.querySelector('#f3-forward-settings-form');
    settingsForm?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const btn = settingsForm.querySelector('button[type="submit"]');
      btn.disabled = true;
      btn.textContent = '保存中…';
      try {
        const payload = buildForwardSettingsPayload({
          hide_exit_nodes: settingsForm.querySelector('[name="hide_exit_nodes"]').checked,
        });
        await client.call(FORWARD_OPS.SETTINGS_PUT, payload, { scope: 'admin' });
        forwardSettings = payload;
        showToast('转发全局设置已保存');
      } catch (err) {
        handleRpcError(err);
      } finally {
        btn.disabled = false;
        btn.textContent = '保存设置';
      }
    });
  }

  load();
}

export const Page = { title: '转发链管理', render };
