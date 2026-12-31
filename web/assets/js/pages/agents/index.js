/**
 * G3 Agent 系统管理页 (web/assets/js/pages/agents/index.js)
 * 建议路由路径: #/admin/agents
 *
 * 已接 op（agent_system.go 全部 27 个 op）：
 *   测速节点与探针:
 *   - a48f7152321c0b86: 测速节点含关联列表 (handleListSpeedTestersWithNodes)
 *   - bbadf6173ac7ebc2: 测速节点列表 (handleListSpeedTesters)
 *   - 8c6355509ea3c460: 创建测速节点 (handleCreateSpeedTester)
 *   - 764df4515062b368: 重命名测速节点 (handleRenameSpeedTester)
 *   - 3d2049897edb3f76: 删除测速节点 (handleDeleteSpeedTester)
 *   - 47999aab04c04bd2: 读取节点探测状态 (handleGetNodeProbeStatus)
 *   - 44135851a24bc3cb: 更新节点探测配置 (handleUpdateNodeProbeConfig)
 *   - b58e9c39c047b32f: 触发立即探测 (handleTriggerNodeProbe)
 *
 *   转发引擎与实时入口:
 *   - 9312d66e7aa1f7bc: 转发引擎状态 (handleGetForwardEngineStatus)
 *   - 2443196dd85532c5: 轮换转发引擎密钥 (handleRotateForwardEngineKey)
 *   - 27dc43af345ef2bc: 启停转发引擎节点 (handleToggleForwardEngineNode)
 *   - 88660617071986f3: 转发链入口实时状态 (handleGetForwardChainEntryRealtime)
 *   - 0595f6a436a92d65: 转发链入口实时动作 (handleActionForwardChainEntryRealtime)
 *
 *   Xray 快照与恢复:
 *   - d246e16f67c7ff3f: Xray 配置快照列表 (handleListXraySnapshots)
 *   - 88403d1d0b4ff104: 应用 Xray 快照 (handleApplyXraySnapshot)
 *   - f3c360ac1516917f: Xray 恢复应用主控配置 (handleXrayRecoveryApplyMaster)
 *   - fcf56c5ee7b76f06: Xray 恢复接受 Agent 配置 (handleXrayRecoveryAcceptAgent)
 *
 *   Agent 配置与日志:
 *   - deca0ba2490f4ebd: 管理员读取 miu_all_clients 过滤 (handleAdminGetMiuAllClients)
 *   - fd70927340c90649: 管理员设置 miu_all_clients 过滤 (handleAdminSetMiuAllClients)
 *   - 95a4d5581a050954: 用户读取 miu_all_clients 开关 (handleUserGetMiuAllClients, user)
 *   - 09c9dbb0eeba2003: 用户设置 miu_all_clients 开关 (handleUserSetMiuAllClients, user)
 *   - f21d6f1fd0fcb7d7: 列出 Agent 日志文件 (handleAdminListAgentLogFiles)
 *   - b40111d952888ce8: 删除/禁用 Agent 日志文件 (handleAdminDeleteAgentLogFiles)
 *   - a379784e66926e59: 读取 Agent 自动升级开关 (handleGetAgentAutoUpgradeEnabled)
 *   - f42d98dfe86035a6: 设置 Agent 自动升级开关 (handleSetAgentAutoUpgradeEnabled)
 *   - 21fa70cb45003930: 读取 Agent 日志开关 (handleGetAgentLogEnabled)
 *   - bc5915383a07ed7d: 设置 Agent 日志开关 (handleSetAgentLogEnabled)
 *
 * 未接 op: 无（agent_system.go 共 27 个 op 全部接入）。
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

export const SUGGESTED_ROUTE = '#/admin/agents';

export const AGENT_TABS = [
  { id: 'speed_testers', label: '测速节点与探针' },
  { id: 'forward_engine', label: '转发引擎与入口' },
  { id: 'xray_snapshots', label: 'Xray 快照与恢复' },
  { id: 'agent_config', label: 'Agent 配置与日志' },
];

export const SPEED_TESTER_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: '名称' },
  { key: 'version', label: '版本' },
  { key: 'caps', label: '能力' },
  { key: 'last_seen', label: '最近在线' },
  { key: 'created_by', label: '创建者' },
];

export const PROBE_STATUS_COLUMNS = [
  { key: 'node_id', label: '节点 ID' },
  { key: 'node_name', label: '节点名称' },
  { key: 'reachable', label: '可达性' },
  { key: 'consecutive_fail', label: '连续失败' },
  { key: 'announced_blocked', label: '已公告阻断' },
  { key: 'since', label: '状态起始' },
];

export const SNAPSHOT_COLUMNS = [
  { key: 'id', label: '快照 ID' },
  { key: 'server_id', label: '服务器 ID' },
  { key: 'source', label: '来源' },
  { key: 'status', label: '状态' },
  { key: 'config_hash', label: '配置摘要' },
  { key: 'created_at', label: '创建时间' },
];

export const OPS = {
  LIST_TESTERS_NODES: 'a48f7152321c0b86',
  LIST_TESTERS: 'bbadf6173ac7ebc2',
  CREATE_TESTER: '8c6355509ea3c460',
  RENAME_TESTER: '764df4515062b368',
  DELETE_TESTER: '3d2049897edb3f76',

  GET_PROBE_STATUS: '47999aab04c04bd2',
  UPDATE_PROBE_CFG: '44135851a24bc3cb',
  TRIGGER_PROBE: 'b58e9c39c047b32f',

  GET_ENGINE_STATUS: '9312d66e7aa1f7bc',
  ROTATE_ENGINE_KEY: '2443196dd85532c5',
  TOGGLE_ENGINE_NODE: '27dc43af345ef2bc',
  GET_ENTRY_REALTIME: '88660617071986f3',
  ACTION_ENTRY_REALTIME: '0595f6a436a92d65',

  LIST_XRAY_SNAPSHOTS: 'd246e16f67c7ff3f',
  APPLY_XRAY_SNAPSHOT: '88403d1d0b4ff104',
  RECOVERY_APPLY_MASTER: 'f3c360ac1516917f',
  RECOVERY_ACCEPT_AGENT: 'fcf56c5ee7b76f06',

  ADMIN_GET_MIU: 'deca0ba2490f4ebd',
  ADMIN_SET_MIU: 'fd70927340c90649',
  USER_GET_MIU: '95a4d5581a050954',
  USER_SET_MIU: '09c9dbb0eeba2003',
  LIST_AGENT_LOGS: 'f21d6f1fd0fcb7d7',
  DELETE_AGENT_LOGS: 'b40111d952888ce8',
  GET_AUTO_UPGRADE: 'a379784e66926e59',
  SET_AUTO_UPGRADE: 'f42d98dfe86035a6',
  GET_LOG_ENABLED: '21fa70cb45003930',
  SET_LOG_ENABLED: 'bc5915383a07ed7d',
};

export function formatReachableBadge(reachable) {
  return reachable ? '可达' : '不可达';
}

export function confirmAgentActionText(action, target) {
  return `确认执行「${action}」(${target || '-'}) 吗？`;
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
    tab: 'speed_testers',
    testers: [],
    probeItems: [],
    probeEnabled: false,
    chainId: 1,
    engineStatus: null,
    entryRealtime: null,
    snapshotServerId: 0,
    snapshots: [],
    miuAdminFilter: '',
    miuUserEnabled: false,
    autoUpgrade: false,
    logEnabled: false,
    agentLogServerId: 1,
    agentLogFiles: [],
    error: '',
  };

  container.innerHTML = `
    <div class="g3-page">
      <div class="g3-header">
        <div>
          <h2 class="g3-title">Agent 系统管理</h2>
          <p class="g3-subtitle">MMWX OSS 控制台 · 测速节点、探测、转发引擎、Xray 快照与 Agent 配置</p>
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
    tabsEl.innerHTML = AGENT_TABS.map(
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
      if (tab === 'speed_testers') {
        const [tRes, pRes] = await Promise.all([
          client.call(OPS.LIST_TESTERS_NODES),
          client.call(OPS.GET_PROBE_STATUS),
        ]);
        if (seq !== loadSeq) return;
        state.testers = tRes?.speed_testers || tRes?.items || [];
        state.probeItems = pRes?.items || [];
        state.probeEnabled = Boolean(pRes?.enabled);
      } else if (tab === 'forward_engine') {
        const [eRes, rtRes] = await Promise.all([
          client.call(OPS.GET_ENGINE_STATUS, null, { p: [state.chainId] }),
          client.call(OPS.GET_ENTRY_REALTIME, null, { p: [state.chainId] }),
        ]);
        if (seq !== loadSeq) return;
        state.engineStatus = eRes || {};
        state.entryRealtime = rtRes || {};
      } else if (tab === 'xray_snapshots') {
        const opts = state.snapshotServerId > 0 ? { p: [state.snapshotServerId], q: 'with_config=true' } : { q: 'with_config=true' };
        const res = await client.call(OPS.LIST_XRAY_SNAPSHOTS, null, opts);
        if (seq !== loadSeq) return;
        state.snapshots = res?.items || [];
      } else if (tab === 'agent_config') {
        const [aMiu, uMiu, upg, logEn, logFiles] = await Promise.all([
          client.call(OPS.ADMIN_GET_MIU),
          client.call(OPS.USER_GET_MIU, null, { scope: 'user' }),
          client.call(OPS.GET_AUTO_UPGRADE),
          client.call(OPS.GET_LOG_ENABLED),
          client.call(OPS.LIST_AGENT_LOGS, null, { p: [state.agentLogServerId] }),
        ]);
        if (seq !== loadSeq) return;
        state.miuAdminFilter = aMiu?.filter || '';
        state.miuUserEnabled = Boolean(uMiu?.enabled);
        state.autoUpgrade = Boolean(upg?.enabled);
        state.logEnabled = Boolean(logEn?.agent_log_enabled);
        state.agentLogFiles = logFiles?.files || [];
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
    if (state.tab === 'speed_testers') renderSpeedTesters();
    else if (state.tab === 'forward_engine') renderForwardEngine();
    else if (state.tab === 'xray_snapshots') renderSnapshots();
    else if (state.tab === 'agent_config') renderAgentConfig();
  }

  function renderSpeedTesters() {
    bodyEl.innerHTML = '';

    const testerCard = document.createElement('div');
    testerCard.className = 'g3-card';
    testerCard.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">测速节点 (${state.testers.length})</h3>
        <div class="g3-toolbar">
          <button type="button" class="g3-btn g3-btn-sm" data-list-plain>仅拉取测速列表</button>
          <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-new-tester>+ 新建测速节点</button>
        </div>
      </div>
      <div data-tester-table></div>
    `;
    testerCard.querySelector('[data-list-plain]').addEventListener('click', async () => {
      try {
        const res = await client.call(OPS.LIST_TESTERS);
        state.testers = res?.speed_testers || res?.items || [];
        renderSpeedTesters();
      } catch (err) {
        handleErr(err);
      }
    });
    testerCard.querySelector('[data-new-tester]').addEventListener('click', () => {
      const wrap = document.createElement('div');
      wrap.innerHTML = `
        <div class="g3-form-grid">
          <div class="g3-field"><label class="g3-label">节点名称</label><input class="g3-input" data-f="name" /></div>
          <div class="g3-field"><label class="g3-label">认证 Token</label><input class="g3-input" data-f="token" /></div>
        </div>
      `;
      openModal({
        title: '新建测速节点',
        content: wrap,
        onOk: async () => {
          await client.call(OPS.CREATE_TESTER, {
            name: wrap.querySelector('[data-f="name"]').value.trim(),
            token: wrap.querySelector('[data-f="token"]').value.trim(),
          });
          notify('测速节点已创建', 'success');
          await loadCurrentTab();
        },
      });
    });

    const tSlot = testerCard.querySelector('[data-tester-table]');
    if (!state.testers.length) {
      tSlot.replaceChildren(emptyState('暂无测速节点'));
    } else {
      tSlot.replaceChildren(
        dataTable(
          SPEED_TESTER_COLUMNS.map((c) => ({ ...c, render: (v) => escapeHtml(v ?? '-') })),
          state.testers,
          [
            {
              label: '重命名',
              onClick: (r) => {
                const wrap = document.createElement('div');
                wrap.innerHTML = `<div class="g3-field"><label class="g3-label">新名称</label><input class="g3-input" data-f="name" value="${escapeHtml(r.name)}" /></div>`;
                openModal({
                  title: `重命名测速节点 #${r.id}`,
                  content: wrap,
                  onOk: async () => {
                    await client.call(OPS.RENAME_TESTER, { id: r.id, name: wrap.querySelector('[data-f="name"]').value.trim() });
                    notify('已重命名', 'success');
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
                  title: '确认删除测速节点',
                  content: `<p>${escapeHtml(confirmAgentActionText('删除测速节点', r.name))}</p>`,
                  okText: '删除',
                  onOk: async () => {
                    await client.call(OPS.DELETE_TESTER, { id: r.id });
                    notify('测速节点已删除', 'success');
                    await loadCurrentTab();
                  },
                });
              },
            },
          ],
        ),
      );
    }

    const probeCard = document.createElement('div');
    probeCard.className = 'g3-card';
    probeCard.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">节点可达性探测 (${state.probeItems.length})</h3>
        <div class="g3-toolbar">
          <button type="button" class="g3-btn g3-btn-sm" data-toggle-probe>${state.probeEnabled ? '停用自动探测' : '启用自动探测'}</button>
          <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-trigger-probe>立即触发探测</button>
        </div>
      </div>
      <div data-probe-table></div>
    `;
    probeCard.querySelector('[data-toggle-probe]').addEventListener('click', async () => {
      try {
        await client.call(OPS.UPDATE_PROBE_CFG, { enabled: !state.probeEnabled });
        notify('探测配置已更新', 'success');
        await loadCurrentTab();
      } catch (err) {
        handleErr(err);
      }
    });
    probeCard.querySelector('[data-trigger-probe]').addEventListener('click', async () => {
      try {
        const res = await client.call(OPS.TRIGGER_PROBE, {});
        notify(`已触发探测 (probed=${res?.probed ?? 0})`, 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    const pSlot = probeCard.querySelector('[data-probe-table]');
    if (!state.probeItems.length) {
      pSlot.replaceChildren(emptyState('暂无节点探测记录'));
    } else {
      pSlot.replaceChildren(
        dataTable(
          PROBE_STATUS_COLUMNS.map((c) => ({
            ...c,
            render: (v) => {
              if (c.key === 'reachable') return escapeHtml(formatReachableBadge(v));
              if (c.key === 'announced_blocked') return v ? '是' : '否';
              return escapeHtml(v ?? '-');
            },
          })),
          state.probeItems,
        ),
      );
    }

    bodyEl.append(testerCard, probeCard);
  }

  function renderForwardEngine() {
    bodyEl.innerHTML = '';
    const card = document.createElement('div');
    card.className = 'g3-card';
    card.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">转发引擎与链入口实时控制 (Chain #${state.chainId})</h3>
        <div class="g3-toolbar">
          <input class="g3-input" type="number" style="width:100px" data-chain-id value="${escapeHtml(state.chainId)}" />
          <button type="button" class="g3-btn g3-btn-sm" data-load-chain>查询</button>
          <button type="button" class="g3-btn g3-btn-sm" data-rotate-key>轮换引擎密钥</button>
        </div>
      </div>
      <div class="g3-form-grid">
        <div class="g3-field"><label class="g3-label">节点 ID (启停)</label><input class="g3-input" type="number" data-eng-node value="1" /></div>
        <div class="g3-field"><label class="g3-label">服务器 ID (入口动作)</label><input class="g3-input" type="number" data-ent-srv value="1" /></div>
        <div class="g3-field"><label class="g3-label">入口动作 (pause / resume)</label><input class="g3-input" data-ent-act value="pause" /></div>
      </div>
      <div class="g3-actions" style="margin-bottom:12px">
        <button type="button" class="g3-btn g3-btn-sm" data-eng-on>启用节点</button>
        <button type="button" class="g3-btn g3-btn-sm" data-eng-off>停用节点</button>
        <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-ent-exec>执行入口动作</button>
      </div>
      <div class="g3-grid">
        <div>
          <p class="g3-label">引擎状态</p>
          <pre class="g3-pre">${escapeHtml(JSON.stringify(state.engineStatus || {}, null, 2))}</pre>
        </div>
        <div>
          <p class="g3-label">入口实时状态</p>
          <pre class="g3-pre">${escapeHtml(JSON.stringify(state.entryRealtime || {}, null, 2))}</pre>
        </div>
      </div>
    `;
    card.querySelector('[data-load-chain]').addEventListener('click', () => {
      state.chainId = Number(card.querySelector('[data-chain-id]').value || 1);
      loadCurrentTab();
    });
    card.querySelector('[data-rotate-key]').addEventListener('click', async () => {
      try {
        await client.call(OPS.ROTATE_ENGINE_KEY, null, { p: [state.chainId], q: { chain_id: String(state.chainId) } });
        notify('转发引擎密钥已轮换', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-eng-on]').addEventListener('click', async () => {
      try {
        await client.call(
          OPS.TOGGLE_ENGINE_NODE,
          { params: [state.chainId], node_id: Number(card.querySelector('[data-eng-node]').value || 0), enabled: true },
          { p: [state.chainId], q: { chain_id: String(state.chainId) } },
        );
        notify('节点已启用', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-eng-off]').addEventListener('click', async () => {
      try {
        await client.call(
          OPS.TOGGLE_ENGINE_NODE,
          { params: [state.chainId], node_id: Number(card.querySelector('[data-eng-node]').value || 0), enabled: false },
          { p: [state.chainId], q: { chain_id: String(state.chainId) } },
        );
        notify('节点已停用', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-ent-exec]').addEventListener('click', async () => {
      try {
        await client.call(
          OPS.ACTION_ENTRY_REALTIME,
          {
            params: [state.chainId],
            server_id: Number(card.querySelector('[data-ent-srv]').value || 0),
            action: card.querySelector('[data-ent-act]').value.trim(),
          },
          { p: [state.chainId], q: { chain_id: String(state.chainId) } },
        );
        notify('入口动作已执行', 'success');
        await loadCurrentTab();
      } catch (err) {
        handleErr(err);
      }
    });
    bodyEl.appendChild(card);
  }

  function renderSnapshots() {
    bodyEl.innerHTML = '';
    const card = document.createElement('div');
    card.className = 'g3-card';
    card.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">Xray 配置快照 (${state.snapshots.length})</h3>
        <div class="g3-toolbar">
          <input class="g3-input" type="number" style="width:140px" placeholder="服务器 ID (0=全部)" data-snap-sid value="${escapeHtml(state.snapshotServerId)}" />
          <button type="button" class="g3-btn g3-btn-sm" data-snap-query>筛选</button>
          <button type="button" class="g3-btn g3-btn-sm" data-rec-master>恢复: 应用主控</button>
          <button type="button" class="g3-btn g3-btn-sm" data-rec-agent>恢复: 接受 Agent</button>
        </div>
      </div>
      <div data-snap-table></div>
    `;
    card.querySelector('[data-snap-query]').addEventListener('click', () => {
      state.snapshotServerId = Number(card.querySelector('[data-snap-sid]').value || 0);
      loadCurrentTab();
    });
    card.querySelector('[data-rec-master]').addEventListener('click', async () => {
      try {
        const sid = Number(card.querySelector('[data-snap-sid]').value || 0);
        await client.call(OPS.RECOVERY_APPLY_MASTER, null, { p: [sid], q: { server_id: String(sid) } });
        notify('已触发应用主控配置', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-rec-agent]').addEventListener('click', async () => {
      try {
        const sid = Number(card.querySelector('[data-snap-sid]').value || 0);
        await client.call(OPS.RECOVERY_ACCEPT_AGENT, null, { p: [sid], q: { server_id: String(sid) } });
        notify('已触发接受 Agent 配置', 'success');
      } catch (err) {
        handleErr(err);
      }
    });

    const slot = card.querySelector('[data-snap-table]');
    if (!state.snapshots.length) {
      slot.replaceChildren(emptyState('暂无 Xray 配置快照'));
    } else {
      slot.replaceChildren(
        dataTable(
          SNAPSHOT_COLUMNS.map((c) => ({ ...c, render: (v) => escapeHtml(v ?? '-') })),
          state.snapshots,
          [
            {
              label: '应用快照',
              onClick: async (r) => {
                try {
                  await client.call(OPS.APPLY_XRAY_SNAPSHOT, null, { p: [r.id], q: { snapshot_id: String(r.id) } });
                  notify(`快照 #${r.id} 已标记应用`, 'success');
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
    bodyEl.appendChild(card);
  }

  function renderAgentConfig() {
    bodyEl.innerHTML = '';
    const card = document.createElement('div');
    card.className = 'g3-card';
    card.innerHTML = `
      <h3 class="g3-card-title" style="margin-bottom:12px">Agent 全局开关、Miu 过滤与日志管理</h3>
      <div class="g3-grid">
        <div>
          <div class="g3-field">
            <label class="g3-label">管理员 miu_all_clients 过滤规则</label>
            <input class="g3-input" data-miu-admin value="${escapeHtml(state.miuAdminFilter)}" />
          </div>
          <div class="g3-actions" style="margin-top:8px">
            <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-save-miu-admin>保存过滤规则</button>
          </div>
          <label class="g3-check-row" style="margin-top:10px">
            <input type="checkbox" data-miu-user ${state.miuUserEnabled ? 'checked' : ''} /> 个人 miu_all_clients 开关
          </label>
          <label class="g3-check-row">
            <input type="checkbox" data-auto-upg ${state.autoUpgrade ? 'checked' : ''} /> 启用 Agent 自动升级
          </label>
          <label class="g3-check-row">
            <input type="checkbox" data-log-en ${state.logEnabled ? 'checked' : ''} /> 启用 Agent 运行日志
          </label>
        </div>
        <div>
          <div class="g3-form-grid">
            <div class="g3-field"><label class="g3-label">服务器 ID (日志)</label><input class="g3-input" type="number" data-log-sid value="${escapeHtml(state.agentLogServerId)}" /></div>
          </div>
          <div class="g3-actions">
            <button type="button" class="g3-btn g3-btn-sm" data-load-logs>查询日志文件</button>
            <button type="button" class="g3-btn g3-btn-danger g3-btn-sm" data-del-logs>清理并禁用该服日志</button>
          </div>
          <pre class="g3-pre" style="margin-top:8px">${escapeHtml(JSON.stringify(state.agentLogFiles, null, 2))}</pre>
        </div>
      </div>
    `;

    card.querySelector('[data-save-miu-admin]').addEventListener('click', async () => {
      try {
        await client.call(OPS.ADMIN_SET_MIU, { filter: card.querySelector('[data-miu-admin]').value });
        notify('Miu 过滤规则已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-miu-user]').addEventListener('change', async (e) => {
      try {
        await client.call(OPS.USER_SET_MIU, { enabled: e.target.checked }, { scope: 'user' });
        notify('个人 Miu 开关已更新', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-auto-upg]').addEventListener('change', async (e) => {
      try {
        await client.call(OPS.SET_AUTO_UPGRADE, { enabled: e.target.checked });
        notify('Agent 自动升级设置已更新', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-log-en]').addEventListener('change', async (e) => {
      try {
        await client.call(OPS.SET_LOG_ENABLED, { agent_log_enabled: e.target.checked });
        notify('Agent 日志开关已更新', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-load-logs]').addEventListener('click', () => {
      state.agentLogServerId = Number(card.querySelector('[data-log-sid]').value || 1);
      loadCurrentTab();
    });
    card.querySelector('[data-del-logs]').addEventListener('click', async () => {
      try {
        const sid = Number(card.querySelector('[data-log-sid]').value || 1);
        await client.call(OPS.DELETE_AGENT_LOGS, { server_id: sid, disabled: true });
        notify('已清理并禁用该服务器 Agent 日志', 'success');
        await loadCurrentTab();
      } catch (err) {
        handleErr(err);
      }
    });

    bodyEl.appendChild(card);
  }

  container.querySelector('[data-g3-refresh]').addEventListener('click', loadCurrentTab);
  renderTabs();
  loadCurrentTab();
}
