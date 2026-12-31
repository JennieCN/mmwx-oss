/**
 * G3 运营与规则管理页 (web/assets/js/pages/operations/index.js)
 * 建议路由路径: #/admin/operations
 *
 * 已接 op（共 23 个）：
 *   公告管理 (announcements.go, ScopeAdmin):
 *   - a033c4c6c7e96a08: 公告列表 (handleListAnnouncements -> { announcements })
 *   - 455465668b6c73ab: 新建公告 (handleCreateAnnouncement)
 *   - af19d06c526a785b: 更新公告 (handleUpdateAnnouncement)
 *   - f04e10c2288dda22: 删除公告 (handleDeleteAnnouncement)
 *   - 748b417f0aee1429: 读取公告配置 (handleGetAnnouncementConfig)
 *   - 48d8b7f76c0be426: 保存公告配置 (handleSaveAnnouncementConfig)
 *
 *   套餐分配 (assignments.go, ScopeAdmin):
 *   - 93aaa530540bdee8: 分配列表 (handleListAssignments -> { assignments })
 *   - 057f10d97c00c4bc / d16f662a4924b7dd: 分配套餐 (handleAssignPackage)
 *   - 072c610a3373e6cc: 更新分配 (handleUpdateAssignment)
 *   - 5607942d8219cf5f / e92dd21646045cc6: 取消分配 (handleUnassignPackage)
 *
 *   自定义规则 (custom_rules.go, ScopeUser):
 *   - b53ba4c6b6bb8067: 规则列表 (handleListCustomRules -> { custom_rules })
 *   - 1f91d1c83e58015e: 新建规则 (handleCreateCustomRule)
 *   - a621982d83aa6daf: 保存规则 (handleSaveCustomRule)
 *   - ac44c508b8fd7f73: 启停规则 (handleToggleCustomRule)
 *   - 286718f255be55c6: 删除规则 (handleDeleteCustomRule)
 *
 *   订阅文件 (subscribe_files.go, ScopeUser):
 *   - 03d90896fe51a6bf: 订阅文件列表 (handleListSubscribeFiles -> { subscribe_files })
 *   - e5144641175465ab: 新建订阅文件 (handleCreateSubscribeFile)
 *   - eb0a746458d1835f: 更新订阅文件 (handleUpdateSubscribeFile)
 *   - 253f576a460a6ced: 切换自动同步规则 (handlePatchSubscribeFile)
 *   - 0987742b14e8209f: 删除订阅文件 (handleDeleteSubscribeFile)
 *   - f79ef9dedfb31372: 渲染预览/落盘订阅文件 (handleRenderSubscribeFile)
 *
 * 未接 op: 无（以上 4 个域全部 23 个 op 均已接入，其中 assignments 含 2 组双 op 别名）。
 */

import {
  closeModal,
  dataTable as uiDataTable,
  emptyState,
  errorState,
  escapeHtml,
  openModal,
  skeleton,
  toast,
} from '../../ui.js';

export const SUGGESTED_ROUTE = '#/admin/operations';

export const OPERATIONS_TABS = [
  { id: 'announcements', label: '公告管理' },
  { id: 'assignments', label: '套餐分配' },
  { id: 'custom_rules', label: '自定义规则' },
  { id: 'subscribe_files', label: '订阅文件' },
];

export const ANNOUNCEMENT_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'type', label: '类型' },
  { key: 'title', label: '标题' },
  { key: 'via_bot', label: 'Bot 推送' },
  { key: 'via_miniapp', label: '小程序展示' },
  { key: 'expires_at', label: '过期时间' },
  { key: 'created_at', label: '创建时间' },
];

export const ASSIGNMENT_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'username', label: '用户' },
  { key: 'package_name', label: '套餐' },
  { key: 'status', label: '状态' },
  { key: 'is_primary', label: '主套餐' },
  { key: 'short_code', label: '短码' },
  { key: 'package_end_date', label: '到期时间' },
];

export const CUSTOM_RULE_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: '名称' },
  { key: 'type', label: '类型' },
  { key: 'mode', label: '模式' },
  { key: 'enabled', label: '状态' },
  { key: 'created_by', label: '创建者' },
];

export const SUBSCRIBE_FILE_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: '名称' },
  { key: 'type', label: '来源类型' },
  { key: 'filename', label: '文件名' },
  { key: 'file_short_code', label: '短码' },
  { key: 'auto_sync_custom_rules', label: '同步规则' },
];

export const OPS = {
  LIST_ANNOUNCEMENTS: 'a033c4c6c7e96a08',
  CREATE_ANNOUNCEMENT: '455465668b6c73ab',
  UPDATE_ANNOUNCEMENT: 'af19d06c526a785b',
  DELETE_ANNOUNCEMENT: 'f04e10c2288dda22',
  GET_ANNOUNCEMENT_CFG: '748b417f0aee1429',
  SAVE_ANNOUNCEMENT_CFG: '48d8b7f76c0be426',

  LIST_ASSIGNMENTS: '93aaa530540bdee8',
  ASSIGN_PACKAGE: '057f10d97c00c4bc',
  ASSIGN_PACKAGE_ALT: 'd16f662a4924b7dd',
  UPDATE_ASSIGNMENT: '072c610a3373e6cc',
  UNASSIGN_PACKAGE: '5607942d8219cf5f',
  UNASSIGN_PACKAGE_ALT: 'e92dd21646045cc6',

  LIST_CUSTOM_RULES: 'b53ba4c6b6bb8067',
  CREATE_CUSTOM_RULE: '1f91d1c83e58015e',
  SAVE_CUSTOM_RULE: 'a621982d83aa6daf',
  TOGGLE_CUSTOM_RULE: 'ac44c508b8fd7f73',
  DELETE_CUSTOM_RULE: '286718f255be55c6',

  LIST_SUBSCRIBE_FILES: '03d90896fe51a6bf',
  CREATE_SUBSCRIBE_FILE: 'e5144641175465ab',
  UPDATE_SUBSCRIBE_FILE: 'eb0a746458d1835f',
  PATCH_SUBSCRIBE_FILE: '253f576a460a6ced',
  DELETE_SUBSCRIBE_FILE: '0987742b14e8209f',
  RENDER_SUBSCRIBE_FILE: 'f79ef9dedfb31372',
};

export function formatAnnouncementType(t) {
  const map = { general: '常规公告', maintenance: '维护通知', node: '节点动态', promo: '活动通知' };
  return map[String(t || '').trim()] || String(t || 'general');
}

export function formatRuleTypeLabel(t) {
  const map = { dns: 'DNS', rules: '分流规则', 'rule-providers': '规则集', extend: '扩展脚本' };
  return map[String(t || '').trim()] || String(t || '-');
}

export function formatRuleModeLabel(m) {
  const map = { replace: '替换', prepend: '前置', append: '追加' };
  return map[String(m || '').trim()] || String(m || '-');
}

export function confirmDeleteOperationText(kind, name) {
  return `确认删除${kind}「${name || '-'}」吗？该操作不可恢复。`;
}

export function filterByKeyword(rows, keyword, keys = ['name', 'title', 'username']) {
  const kw = String(keyword || '').trim().toLowerCase();
  if (!kw) return Array.isArray(rows) ? rows : [];
  return (Array.isArray(rows) ? rows : []).filter((row) =>
    keys.some((k) => String(row?.[k] ?? '').toLowerCase().includes(kw)),
  );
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

function parseIntList(raw) {
  return String(raw || '')
    .split(/[\s,，]+/)
    .map((s) => Number(s.trim()))
    .filter((n) => Number.isInteger(n) && n > 0);
}

function parseStringList(raw) {
  return String(raw || '')
    .split(/[\s,，]+/)
    .map((s) => s.trim())
    .filter(Boolean);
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
    tab: 'announcements',
    keyword: '',
    announcements: [],
    annConfig: { types: [], probe_tester_ids: [], official_probe: false, config: {} },
    assignments: [],
    assignmentUserFilter: '',
    customRules: [],
    subscribeFiles: [],
    loading: false,
    error: '',
  };

  container.innerHTML = `
    <div class="g3-page">
      <div class="g3-header">
        <div>
          <h2 class="g3-title">运营与规则管理</h2>
          <p class="g3-subtitle">MMWX OSS 控制台 · 公告、套餐分配、自定义规则与订阅文件</p>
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
    if (err?.httpStatus === 401 && typeof ctx.onLogin === 'function') {
      ctx.onLogin();
    }
  }

  function renderTabs() {
    tabsEl.innerHTML = OPERATIONS_TABS.map(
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
    state.loading = true;
    state.error = '';
    bodyEl.replaceChildren(skeleton(5));
    try {
      if (tab === 'announcements') {
        const [listRes, cfgRes] = await Promise.all([
          client.call(OPS.LIST_ANNOUNCEMENTS),
          client.call(OPS.GET_ANNOUNCEMENT_CFG),
        ]);
        if (seq !== loadSeq) return;
        state.announcements = listRes?.announcements || [];
        state.annConfig = {
          types: cfgRes?.types || [],
          probe_tester_ids: cfgRes?.probe_tester_ids || [],
          official_probe: Boolean(cfgRes?.official_probe),
          config: cfgRes?.config || {},
        };
      } else if (tab === 'assignments') {
        const q = state.assignmentUserFilter ? `username=${encodeURIComponent(state.assignmentUserFilter)}` : undefined;
        const res = await client.call(OPS.LIST_ASSIGNMENTS, null, q ? { q } : {});
        if (seq !== loadSeq) return;
        state.assignments = res?.assignments || [];
      } else if (tab === 'custom_rules') {
        const res = await client.call(OPS.LIST_CUSTOM_RULES, null, { scope: 'user' });
        if (seq !== loadSeq) return;
        state.customRules = res?.custom_rules || [];
      } else if (tab === 'subscribe_files') {
        const res = await client.call(OPS.LIST_SUBSCRIBE_FILES, null, { scope: 'user' });
        if (seq !== loadSeq) return;
        state.subscribeFiles = res?.subscribe_files || [];
      }
      if (seq !== loadSeq) return;
      renderBody();
    } catch (err) {
      if (seq !== loadSeq) return;
      handleErr(err);
      bodyEl.replaceChildren(errorState(state.error, loadCurrentTab));
    } finally {
      if (seq === loadSeq) {
        state.loading = false;
      }
    }
  }

  function renderBody() {
    if (state.tab === 'announcements') renderAnnouncements();
    else if (state.tab === 'assignments') renderAssignments();
    else if (state.tab === 'custom_rules') renderCustomRules();
    else if (state.tab === 'subscribe_files') renderSubscribeFiles();
  }

  function openAnnouncementModal(item = null) {
    const isEdit = Boolean(item);
    const wrap = document.createElement('div');
    wrap.innerHTML = `
      <div class="g3-form-grid">
        <div class="g3-field">
          <label class="g3-label">类型</label>
          <select class="g3-select" data-f="type">
            <option value="general" ${item?.type === 'general' ? 'selected' : ''}>常规公告</option>
            <option value="maintenance" ${item?.type === 'maintenance' ? 'selected' : ''}>维护通知</option>
            <option value="node" ${item?.type === 'node' ? 'selected' : ''}>节点动态</option>
            <option value="promo" ${item?.type === 'promo' ? 'selected' : ''}>活动通知</option>
          </select>
        </div>
        <div class="g3-field">
          <label class="g3-label">标题</label>
          <input class="g3-input" data-f="title" value="${escapeHtml(item?.title || '')}" />
        </div>
        <div class="g3-field">
          <label class="g3-label">关联节点 ID (可选)</label>
          <input class="g3-input" type="number" data-f="node_id" value="${escapeHtml(item?.node_id ?? 0)}" />
        </div>
        <div class="g3-field">
          <label class="g3-label">关联套餐 IDs (逗号分隔)</label>
          <input class="g3-input" data-f="package_ids" value="${escapeHtml(item?.package_ids || '')}" />
        </div>
        <div class="g3-field">
          <label class="g3-label">过期时间 (RFC3339 可选)</label>
          <input class="g3-input" data-f="expires_at" value="${escapeHtml(item?.expires_at || '')}" />
        </div>
      </div>
      <div class="g3-field">
        <label class="g3-label">正文</label>
        <textarea class="g3-textarea" data-f="body">${escapeHtml(item?.body || '')}</textarea>
      </div>
      <label class="g3-check-row"><input type="checkbox" data-f="via_bot" ${item?.via_bot !== false ? 'checked' : ''} /> 通过 Bot 推送</label>
      <label class="g3-check-row"><input type="checkbox" data-f="via_miniapp" ${item?.via_miniapp !== false ? 'checked' : ''} /> 在小程序展示</label>
      <label class="g3-check-row"><input type="checkbox" data-f="bot_is_update" ${item?.bot_is_update ? 'checked' : ''} /> Bot 标记为更新消息</label>
    `;
    openModal({
      title: isEdit ? `编辑公告 #${item.id}` : '新建公告',
      content: wrap,
      onOk: async () => {
        const payload = {
          type: wrap.querySelector('[data-f="type"]').value,
          title: wrap.querySelector('[data-f="title"]').value.trim(),
          body: wrap.querySelector('[data-f="body"]').value.trim(),
          node_id: Number(wrap.querySelector('[data-f="node_id"]').value || 0),
          package_ids: wrap.querySelector('[data-f="package_ids"]').value.trim(),
          expires_at: wrap.querySelector('[data-f="expires_at"]').value.trim(),
          via_bot: wrap.querySelector('[data-f="via_bot"]').checked,
          via_miniapp: wrap.querySelector('[data-f="via_miniapp"]').checked,
          bot_is_update: wrap.querySelector('[data-f="bot_is_update"]').checked,
        };
        if (isEdit) {
          payload.id = item.id;
          await client.call(OPS.UPDATE_ANNOUNCEMENT, payload, { q: `id=${item.id}`, p: [item.id] });
          notify('公告已更新', 'success');
        } else {
          await client.call(OPS.CREATE_ANNOUNCEMENT, payload);
          notify('公告已创建', 'success');
        }
        await loadCurrentTab();
      },
    });
  }

  function renderAnnouncements() {
    const rows = filterByKeyword(state.announcements, state.keyword, ['title', 'body', 'type']);
    bodyEl.innerHTML = '';

    const listCard = document.createElement('div');
    listCard.className = 'g3-card';
    listCard.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">公告列表 (${rows.length})</h3>
        <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-new-ann>+ 新建公告</button>
      </div>
      <div data-ann-table></div>
    `;
    listCard.querySelector('[data-new-ann]').addEventListener('click', () => openAnnouncementModal(null));
    const tableSlot = listCard.querySelector('[data-ann-table]');
    if (!rows.length) {
      tableSlot.replaceChildren(emptyState('暂无公告'));
    } else {
      tableSlot.replaceChildren(
        dataTable(
          ANNOUNCEMENT_COLUMNS.map((c) => ({
            ...c,
            render: (val, row) => {
              if (c.key === 'type') return escapeHtml(formatAnnouncementType(val));
              if (c.key === 'via_bot' || c.key === 'via_miniapp') return val ? '是' : '否';
              if (c.key === 'expires_at') return escapeHtml(val || '永久');
              return escapeHtml(val ?? '');
            },
          })),
          rows,
          [
            { label: '编辑', onClick: (r) => openAnnouncementModal(r) },
            {
              label: '删除',
              danger: true,
              onClick: (r) => {
                openModal({
                  title: '确认删除公告',
                  content: `<p>${escapeHtml(confirmDeleteOperationText('公告', r.title || `#${r.id}`))}</p>`,
                  okText: '删除',
                  onOk: async () => {
                    await client.call(OPS.DELETE_ANNOUNCEMENT, { id: r.id }, { q: `id=${r.id}`, p: [r.id] });
                    notify('公告已删除', 'success');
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
      <div class="g3-card-head">
        <h3 class="g3-card-title">公告与探测联动配置</h3>
        <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-save-ann-cfg>保存配置</button>
      </div>
      <div class="g3-form-grid">
        <div class="g3-field">
          <label class="g3-label">启用公告类型 (逗号分隔)</label>
          <input class="g3-input" data-cfg="types" value="${escapeHtml((state.annConfig.types || []).join(','))}" />
        </div>
        <div class="g3-field">
          <label class="g3-label">探测节点 IDs (逗号分隔)</label>
          <input class="g3-input" data-cfg="probe_tester_ids" value="${escapeHtml((state.annConfig.probe_tester_ids || []).join(','))}" />
        </div>
      </div>
      <label class="g3-check-row">
        <input type="checkbox" data-cfg="official_probe" ${state.annConfig.official_probe ? 'checked' : ''} /> 启用官方探测自动公告
      </label>
    `;
    cfgCard.querySelector('[data-save-ann-cfg]').addEventListener('click', async () => {
      try {
        await client.call(OPS.SAVE_ANNOUNCEMENT_CFG, {
          config: state.annConfig.config || {},
          types: parseStringList(cfgCard.querySelector('[data-cfg="types"]').value),
          probe_tester_ids: parseIntList(cfgCard.querySelector('[data-cfg="probe_tester_ids"]').value),
          official_probe: cfgCard.querySelector('[data-cfg="official_probe"]').checked,
        });
        notify('公告配置已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });

    bodyEl.append(listCard, cfgCard);
  }

  function openAssignModal() {
    const wrap = document.createElement('div');
    wrap.innerHTML = `
      <div class="g3-form-grid">
        <div class="g3-field"><label class="g3-label">用户名</label><input class="g3-input" data-f="username" /></div>
        <div class="g3-field"><label class="g3-label">套餐 ID</label><input class="g3-input" type="number" data-f="package_id" /></div>
        <div class="g3-field"><label class="g3-label">开始日期 (YYYY-MM-DD 可选)</label><input class="g3-input" data-f="package_start_date" /></div>
        <div class="g3-field"><label class="g3-label">结束日期 (RFC3339 可选)</label><input class="g3-input" data-f="package_end_date" /></div>
        <div class="g3-field"><label class="g3-label">自定义短码 (可选)</label><input class="g3-input" data-f="short_code" /></div>
        <div class="g3-field"><label class="g3-label">流量覆盖 (字节, 可选)</label><input class="g3-input" type="number" data-f="traffic_limit_override" /></div>
      </div>
      <label class="g3-check-row"><input type="checkbox" data-f="is_primary" checked /> 设为主套餐</label>
    `;
    openModal({
      title: '分配套餐给用户',
      content: wrap,
      onOk: async () => {
        const tlRaw = wrap.querySelector('[data-f="traffic_limit_override"]').value.trim();
        const payload = {
          username: wrap.querySelector('[data-f="username"]').value.trim(),
          package_id: Number(wrap.querySelector('[data-f="package_id"]').value || 0),
          package_start_date: wrap.querySelector('[data-f="package_start_date"]').value.trim(),
          package_end_date: wrap.querySelector('[data-f="package_end_date"]').value.trim(),
          short_code: wrap.querySelector('[data-f="short_code"]').value.trim(),
          is_primary: wrap.querySelector('[data-f="is_primary"]').checked,
        };
        if (tlRaw !== '') payload.traffic_limit_override = Number(tlRaw);
        await client.call(OPS.ASSIGN_PACKAGE, payload);
        notify('套餐分配成功', 'success');
        await loadCurrentTab();
      },
    });
  }

  function openEditAssignmentModal(row) {
    const wrap = document.createElement('div');
    wrap.innerHTML = `
      <div class="g3-form-grid">
        <div class="g3-field">
          <label class="g3-label">状态</label>
          <select class="g3-select" data-f="status">
            <option value="active" ${row.status === 'active' ? 'selected' : ''}>active</option>
            <option value="expired" ${row.status === 'expired' ? 'selected' : ''}>expired</option>
            <option value="disabled" ${row.status === 'disabled' ? 'selected' : ''}>disabled</option>
          </select>
        </div>
        <div class="g3-field"><label class="g3-label">到期时间</label><input class="g3-input" data-f="package_end_date" value="${escapeHtml(row.package_end_date || '')}" /></div>
        <div class="g3-field"><label class="g3-label">流量覆盖 (字节)</label><input class="g3-input" type="number" data-f="traffic_limit_override" value="${escapeHtml(row.traffic_limit_override ?? '')}" /></div>
      </div>
      <label class="g3-check-row"><input type="checkbox" data-f="is_primary" ${row.is_primary ? 'checked' : ''} /> 设为主套餐</label>
    `;
    openModal({
      title: `更新分配 #${row.id} (${row.username})`,
      content: wrap,
      onOk: async () => {
        const tlRaw = wrap.querySelector('[data-f="traffic_limit_override"]').value.trim();
        const payload = {
          id: row.id,
          status: wrap.querySelector('[data-f="status"]').value,
          package_end_date: wrap.querySelector('[data-f="package_end_date"]').value.trim(),
          is_primary: wrap.querySelector('[data-f="is_primary"]').checked,
        };
        if (tlRaw !== '') payload.traffic_limit_override = Number(tlRaw);
        await client.call(OPS.UPDATE_ASSIGNMENT, payload, { q: `id=${row.id}`, p: [row.id] });
        notify('分配记录已更新', 'success');
        await loadCurrentTab();
      },
    });
  }

  function renderAssignments() {
    const rows = filterByKeyword(state.assignments, state.keyword, ['username', 'package_name', 'short_code', 'status']);
    bodyEl.innerHTML = '';
    const card = document.createElement('div');
    card.className = 'g3-card';
    card.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">套餐分配列表 (${rows.length})</h3>
        <div class="g3-toolbar">
          <input class="g3-input" placeholder="按用户名服务端筛选" data-user-filter value="${escapeHtml(state.assignmentUserFilter)}" />
          <button type="button" class="g3-btn g3-btn-sm" data-apply-filter>筛选</button>
          <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-new-assign>+ 分配套餐</button>
        </div>
      </div>
      <div data-assign-table></div>
    `;
    card.querySelector('[data-apply-filter]').addEventListener('click', () => {
      state.assignmentUserFilter = card.querySelector('[data-user-filter]').value.trim();
      loadCurrentTab();
    });
    card.querySelector('[data-new-assign]').addEventListener('click', openAssignModal);
    const slot = card.querySelector('[data-assign-table]');
    if (!rows.length) {
      slot.replaceChildren(emptyState('暂无套餐分配记录'));
    } else {
      slot.replaceChildren(
        dataTable(
          ASSIGNMENT_COLUMNS.map((c) => ({
            ...c,
            render: (v) => (c.key === 'is_primary' ? (v ? '是' : '否') : escapeHtml(v ?? '-')),
          })),
          rows,
          [
            { label: '编辑', onClick: (r) => openEditAssignmentModal(r) },
            {
              label: '取消分配',
              danger: true,
              onClick: (r) => {
                openModal({
                  title: '确认取消分配',
                  content: `<p>${escapeHtml(confirmDeleteOperationText('套餐分配', `${r.username} / ${r.package_name}`))}</p>`,
                  okText: '确认取消',
                  onOk: async () => {
                    await client.call(OPS.UNASSIGN_PACKAGE, { assignment_id: r.id }, { q: `id=${r.id}`, p: [r.id] });
                    notify('已取消分配', 'success');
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

  function openRuleModal(item = null) {
    const isEdit = Boolean(item);
    const wrap = document.createElement('div');
    wrap.innerHTML = `
      <div class="g3-form-grid">
        <div class="g3-field"><label class="g3-label">规则名称</label><input class="g3-input" data-f="name" value="${escapeHtml(item?.name || '')}" /></div>
        <div class="g3-field">
          <label class="g3-label">规则类型</label>
          <select class="g3-select" data-f="type">
            <option value="rules" ${item?.type === 'rules' ? 'selected' : ''}>rules (分流规则)</option>
            <option value="dns" ${item?.type === 'dns' ? 'selected' : ''}>dns</option>
            <option value="rule-providers" ${item?.type === 'rule-providers' ? 'selected' : ''}>rule-providers</option>
            <option value="extend" ${item?.type === 'extend' ? 'selected' : ''}>extend</option>
          </select>
        </div>
        <div class="g3-field">
          <label class="g3-label">合并模式</label>
          <select class="g3-select" data-f="mode">
            <option value="append" ${item?.mode === 'append' ? 'selected' : ''}>append (追加)</option>
            <option value="prepend" ${item?.mode === 'prepend' ? 'selected' : ''}>prepend (前置)</option>
            <option value="replace" ${item?.mode === 'replace' ? 'selected' : ''}>replace (替换)</option>
          </select>
        </div>
      </div>
      <div class="g3-field">
        <label class="g3-label">规则内容</label>
        <textarea class="g3-textarea" data-f="content">${escapeHtml(item?.content || '')}</textarea>
      </div>
      <label class="g3-check-row"><input type="checkbox" data-f="enabled" ${item?.enabled !== false ? 'checked' : ''} /> 启用规则</label>
    `;
    openModal({
      title: isEdit ? `编辑规则 #${item.id}` : '新建自定义规则',
      content: wrap,
      onOk: async () => {
        const payload = {
          name: wrap.querySelector('[data-f="name"]').value.trim(),
          type: wrap.querySelector('[data-f="type"]').value,
          mode: wrap.querySelector('[data-f="mode"]').value,
          content: wrap.querySelector('[data-f="content"]').value,
          enabled: wrap.querySelector('[data-f="enabled"]').checked,
        };
        if (isEdit) {
          payload.id = item.id;
          await client.call(OPS.SAVE_CUSTOM_RULE, payload, { scope: 'user', q: `id=${item.id}` });
          notify('规则已保存', 'success');
        } else {
          await client.call(OPS.CREATE_CUSTOM_RULE, payload, { scope: 'user' });
          notify('规则已创建', 'success');
        }
        await loadCurrentTab();
      },
    });
  }

  function renderCustomRules() {
    const rows = filterByKeyword(state.customRules, state.keyword, ['name', 'type', 'mode', 'created_by']);
    bodyEl.innerHTML = '';
    const card = document.createElement('div');
    card.className = 'g3-card';
    card.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">自定义规则 (${rows.length})</h3>
        <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-new-rule>+ 新建规则</button>
      </div>
      <div data-rule-table></div>
    `;
    card.querySelector('[data-new-rule]').addEventListener('click', () => openRuleModal(null));
    const slot = card.querySelector('[data-rule-table]');
    if (!rows.length) {
      slot.replaceChildren(emptyState('暂无自定义规则'));
    } else {
      slot.replaceChildren(
        dataTable(
          CUSTOM_RULE_COLUMNS.map((c) => ({
            ...c,
            render: (v) => {
              if (c.key === 'type') return escapeHtml(formatRuleTypeLabel(v));
              if (c.key === 'mode') return escapeHtml(formatRuleModeLabel(v));
              if (c.key === 'enabled') return v ? '启用' : '停用';
              return escapeHtml(v ?? '-');
            },
          })),
          rows,
          [
            {
              label: '启停',
              onClick: async (r) => {
                try {
                  await client.call(OPS.TOGGLE_CUSTOM_RULE, { id: r.id, enabled: !r.enabled }, { scope: 'user', q: `id=${r.id}`, p: [r.id] });
                  notify('规则状态已切换', 'success');
                  await loadCurrentTab();
                } catch (err) {
                  handleErr(err);
                }
              },
            },
            { label: '编辑', onClick: (r) => openRuleModal(r) },
            {
              label: '删除',
              danger: true,
              onClick: (r) => {
                openModal({
                  title: '确认删除规则',
                  content: `<p>${escapeHtml(confirmDeleteOperationText('自定义规则', r.name))}</p>`,
                  okText: '删除',
                  onOk: async () => {
                    await client.call(OPS.DELETE_CUSTOM_RULE, { id: r.id }, { scope: 'user', q: `id=${r.id}`, p: [r.id] });
                    notify('规则已删除', 'success');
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

  function openSubscribeFileModal(item = null) {
    const isEdit = Boolean(item);
    const wrap = document.createElement('div');
    wrap.innerHTML = `
      <div class="g3-form-grid">
        <div class="g3-field"><label class="g3-label">名称</label><input class="g3-input" data-f="name" value="${escapeHtml(item?.name || '')}" /></div>
        <div class="g3-field"><label class="g3-label">文件名</label><input class="g3-input" data-f="filename" value="${escapeHtml(item?.filename || '')}" /></div>
        <div class="g3-field">
          <label class="g3-label">类型</label>
          <select class="g3-select" data-f="type" ${isEdit ? 'disabled' : ''}>
            <option value="create" ${item?.type === 'create' ? 'selected' : ''}>create</option>
            <option value="import" ${item?.type === 'import' ? 'selected' : ''}>import</option>
            <option value="upload" ${item?.type === 'upload' ? 'selected' : ''}>upload</option>
            <option value="package" ${item?.type === 'package' ? 'selected' : ''}>package</option>
          </select>
        </div>
        <div class="g3-field"><label class="g3-label">来源 URL (可选)</label><input class="g3-input" data-f="url" value="${escapeHtml(item?.url || '')}" /></div>
        <div class="g3-field"><label class="g3-label">选中节点 IDs (逗号分隔)</label><input class="g3-input" data-f="node_ids" value="${escapeHtml((item?.selected_node_ids || []).join(','))}" /></div>
        <div class="g3-field"><label class="g3-label">选中标签 (逗号分隔)</label><input class="g3-input" data-f="tags" value="${escapeHtml((item?.selected_tags || []).join(','))}" /></div>
      </div>
      <div class="g3-field"><label class="g3-label">说明</label><input class="g3-input" data-f="description" value="${escapeHtml(item?.description || '')}" /></div>
      <label class="g3-check-row"><input type="checkbox" data-f="auto_sync" ${item?.auto_sync_custom_rules ? 'checked' : ''} /> 自动同步自定义规则</label>
      <label class="g3-check-row"><input type="checkbox" data-f="aggregate" ${item?.aggregate ? 'checked' : ''} /> 聚合输出</label>
      <label class="g3-check-row"><input type="checkbox" data-f="raw_output" ${item?.raw_output ? 'checked' : ''} /> 原始输出</label>
    `;
    openModal({
      title: isEdit ? `编辑订阅文件 #${item.id}` : '新建订阅文件',
      content: wrap,
      onOk: async () => {
        const payload = {
          name: wrap.querySelector('[data-f="name"]').value.trim(),
          filename: wrap.querySelector('[data-f="filename"]').value.trim(),
          type: wrap.querySelector('[data-f="type"]').value,
          url: wrap.querySelector('[data-f="url"]').value.trim(),
          description: wrap.querySelector('[data-f="description"]').value.trim(),
          selected_node_ids: parseIntList(wrap.querySelector('[data-f="node_ids"]').value),
          selected_tags: parseStringList(wrap.querySelector('[data-f="tags"]').value),
          auto_sync_custom_rules: wrap.querySelector('[data-f="auto_sync"]').checked,
          aggregate: wrap.querySelector('[data-f="aggregate"]').checked,
          raw_output: wrap.querySelector('[data-f="raw_output"]').checked,
        };
        if (isEdit) {
          payload.id = item.id;
          await client.call(OPS.UPDATE_SUBSCRIBE_FILE, payload, { scope: 'user', q: `id=${item.id}`, p: [item.id] });
          notify('订阅文件已更新', 'success');
        } else {
          await client.call(OPS.CREATE_SUBSCRIBE_FILE, payload, { scope: 'user' });
          notify('订阅文件已创建', 'success');
        }
        await loadCurrentTab();
      },
    });
  }

  async function previewSubscribeFile(row, target = 'clash', save = false) {
    try {
      const q = `t=${encodeURIComponent(target)}${save ? '&save=1' : ''}`;
      const res = await client.call(OPS.RENDER_SUBSCRIBE_FILE, null, { scope: 'user', q, p: [row.id] });
      const box = document.createElement('div');
      box.innerHTML = `
        ${res?.saved_path ? `<p class="g3-muted">已保存路径: ${escapeHtml(res.saved_path)}</p>` : ''}
        <pre class="g3-pre">${escapeHtml(res?.content || '')}</pre>
      `;
      openModal({
        title: `渲染预览 · ${row.name} (${res?.format || target})`,
        content: box,
        hideFooter: true,
      });
    } catch (err) {
      handleErr(err);
    }
  }

  function renderSubscribeFiles() {
    const rows = filterByKeyword(state.subscribeFiles, state.keyword, ['name', 'filename', 'file_short_code', 'type']);
    bodyEl.innerHTML = '';
    const card = document.createElement('div');
    card.className = 'g3-card';
    card.innerHTML = `
      <div class="g3-card-head">
        <h3 class="g3-card-title">订阅文件 (${rows.length})</h3>
        <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-new-sf>+ 新建订阅文件</button>
      </div>
      <div data-sf-table></div>
    `;
    card.querySelector('[data-new-sf]').addEventListener('click', () => openSubscribeFileModal(null));
    const slot = card.querySelector('[data-sf-table]');
    if (!rows.length) {
      slot.replaceChildren(emptyState('暂无订阅文件'));
    } else {
      slot.replaceChildren(
        dataTable(
          SUBSCRIBE_FILE_COLUMNS.map((c) => ({
            ...c,
            render: (v) => (c.key === 'auto_sync_custom_rules' ? (v ? '是' : '否') : escapeHtml(v ?? '-')),
          })),
          rows,
          [
            {
              label: '切换同步',
              onClick: async (r) => {
                try {
                  await client.call(
                    OPS.PATCH_SUBSCRIBE_FILE,
                    { auto_sync_custom_rules: !r.auto_sync_custom_rules },
                    { scope: 'user', q: `id=${r.id}`, p: [r.id] },
                  );
                  notify('同步开关已更新', 'success');
                  await loadCurrentTab();
                } catch (err) {
                  handleErr(err);
                }
              },
            },
            { label: '预览 Clash', onClick: (r) => previewSubscribeFile(r, 'clash', false) },
            { label: '落盘 Sing-box', onClick: (r) => previewSubscribeFile(r, 'sing-box', true) },
            { label: '编辑', onClick: (r) => openSubscribeFileModal(r) },
            {
              label: '删除',
              danger: true,
              onClick: (r) => {
                openModal({
                  title: '确认删除订阅文件',
                  content: `<p>${escapeHtml(confirmDeleteOperationText('订阅文件', r.name))}</p>`,
                  okText: '删除',
                  onOk: async () => {
                    await client.call(OPS.DELETE_SUBSCRIBE_FILE, { id: r.id }, { scope: 'user', q: `id=${r.id}`, p: [r.id] });
                    notify('订阅文件已删除', 'success');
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
