/**
 * MMWX OSS 控制台 - 节点管理列表页（F3 + G1 批次）
 *
 * 已接 op：
 * - 88f9f1a33527490e (scope:'user', GET)    : 节点与模板列表查询
 * - 8f8d888d1bdccacd (scope:'user', GET)    : 节点列表查询（备用）
 * - 08092ac93da97626 (scope:'user', POST)   : 新建节点
 * - 261312c62e0ccc55 (scope:'user', PUT)    : 节点启停与编辑
 * - eff3c4143a440336 (scope:'user', DELETE) : 删除节点
 * - 5685c33c4a970bbe (scope:'user', DELETE) : 删除节点（别名）
 * - 1a84bbb937aedd40 (scope:'user', POST)   : 批量隐藏/取消隐藏节点
 * - 448d36c77bfa59e2 (scope:'user', POST)   : 批量删除节点
 * - 51468306ee6d94f7 (scope:'user', POST)   : 批量重命名节点
 * - 75abbde36e6838c2 (scope:'user', POST)   : 批量开关后量子密钥交换
 * - 96fdd93dc169c2d1 (scope:'user', POST)   : 批量节点巡检报告
 * - b0c67b1a89ba5d25 (scope:'user', PUT)    : 快捷切换节点启用状态
 * - 22f6de69bb41dab2 (scope:'user', POST)   : 刷新用户节点
 * - 1ff408debcbd3788 (scope:'user', POST)   : 从订阅链接导入节点
 * - 59fc1790c701a0a8 (scope:'user', POST)   : 从文本批量解析导入节点
 * - e2d17fe584a06f4a (scope:'user', GET)    : 查询隐藏节点 ID 列表
 * - 8cdc25b1c7da925b (scope:'user', POST)   : 生成节点分享链接令牌
 * - f117a9285233f9a6 (scope:'user', PUT)    : 保存节点排序
 * - 33cc91aeb7de6077 (scope:'user', GET)    : 获取可用模板列表
 * - d6409d82c1230d85 (scope:'user', POST)   : 批量操作用户导入节点
 * - 17bd19c67a24a308 (scope:'user', POST)   : 应用外部订阅同步选择
 * - 47999aab04c04bd2 (scope:'admin', GET)   : 节点探针状态摘要
 * - 44135851a24bc3cb (scope:'admin', PUT)   : 探针开关配置更新
 * - b58e9c39c047b32f (scope:'admin', POST)  : 触发节点探针检测
 * - 236217d89a199872 (scope:'admin', GET)   : 屏蔽/不可达节点列表
 * - a48f7152321c0b86 (scope:'admin', GET)   : 测速器与关联节点列表
 * - bbadf6173ac7ebc2 (scope:'admin', GET)   : 测速器列表
 * - 8c6355509ea3c460 (scope:'admin', POST)  : 新增测速器
 * - 764df4515062b368 (scope:'admin', POST)  : 重命名测速器
 * - 3d2049897edb3f76 (scope:'admin', POST)  : 删除测速器
 * - 4621ae3cd6d2144b (scope:'admin', GET)   : 测速历史结果
 * - 284ddc8e560f4297 (scope:'admin', GET)   : 节点流媒体解锁状态
 * - 3218ece2ff783172 (scope:'admin', POST)  : 管理员同步全部节点
 * - 89000998755ce48c (scope:'admin', POST)  : 管理员按用户回填节点
 * - f0db20ccf2774bb1 (scope:'admin', POST)  : 同步服务器节点地址
 * - 447fcf6dc71393fd (scope:'admin', POST)  : 管理员直接重命名节点
 *
 * 剩余未接 op 及原因（归属其他域或由专用弹窗/占位接口承载）：
 * - 09c9dbb0eeba2003 (用户全客户端过滤开关): 归属订阅/系统设置域
 * - cfc61a9a14a7cbf8 (用户列表): 归属用户管理域
 * - 7cfa87d8ffe6510c (全量同步外部订阅): 归属外部订阅域
 * - 92f8872c874e5b64, b38d1a48ef2d2229 (反向隧道删除/检测): 归属隧道/服务器基础设施域
 * - 6783793c4b427fb5, 6e3df54cca30201a (服务器延迟/目标探测): 归属服务器监控域
 * - 9174eb2c65afdf59 (转发端口占用检查): 归属转发链域
 * - 23997349962c9265, 676281497bf82e0a, 86953e79f90c7b68 (nodes 占位动作): 规格书 unknown + 无进一步证据（有推断线索），明确不接 UI（保留 honest stub）
 */

import { render as renderDetail } from './detail.js';

export const NODES_OPS = {
  LIST: '88f9f1a33527490e',
  LIST_NODES_ONLY: '8f8d888d1bdccacd',
  CREATE: '08092ac93da97626',
  UPDATE: '261312c62e0ccc55',
  DELETE: 'eff3c4143a440336',
  DELETE_ALIAS: '5685c33c4a970bbe',
  BATCH_HIDE: '1a84bbb937aedd40',
  BATCH_DELETE: '448d36c77bfa59e2',
  BATCH_RENAME: '51468306ee6d94f7',
  BATCH_PQ: '75abbde36e6838c2',
  BATCH_CHECK_REPORT: '96fdd93dc169c2d1',
  TOGGLE_STATE: 'b0c67b1a89ba5d25',
  REFRESH_USER_NODES: '22f6de69bb41dab2',
  IMPORT_URL: '1ff408debcbd3788',
  IMPORT_CONTENT: '59fc1790c701a0a8',
  HIDDEN_IDS: 'e2d17fe584a06f4a',
  SHARE_LINK: '8cdc25b1c7da925b',
  PUT_NODE_ORDER: 'f117a9285233f9a6',
  LIST_TEMPLATES: '33cc91aeb7de6077',
  BATCH_IMPORTED_ACTION: 'd6409d82c1230d85',
  APPLY_EXT_SYNC: '17bd19c67a24a308',
  PROBE_STATUS: '47999aab04c04bd2',
  PROBE_CONFIG: '44135851a24bc3cb',
  PROBE_TRIGGER: 'b58e9c39c047b32f',
  BLOCKED_NODES: '236217d89a199872',
  SPEED_TESTERS: 'a48f7152321c0b86',
  SPEED_TESTER_LIST: 'bbadf6173ac7ebc2',
  SPEED_TESTER_CREATE: '8c6355509ea3c460',
  SPEED_TESTER_RENAME: '764df4515062b368',
  SPEED_TESTER_DELETE: '3d2049897edb3f76',
  SPEED_TEST_RESULTS: '4621ae3cd6d2144b',
  UNLOCKS: '284ddc8e560f4297',
  ADMIN_NODES_SYNC: '3218ece2ff783172',
  ADMIN_NODES_BACKFILL: '89000998755ce48c',
  ADMIN_SYNC_SERVER_ADDR: 'f0db20ccf2774bb1',
  ADMIN_RENAME_NODE: '447fcf6dc71393fd',
};

export const NODES_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'node_name', label: '节点名称' },
  { key: 'protocol', label: '协议' },
  { key: 'username', label: '所属用户' },
  { key: 'tag', label: '标签' },
  { key: 'enabled', label: '状态', format: (v) => (v ? '已启用' : '已停用') },
];

export function formatDeleteConfirm(name) {
  const label = String(name ?? '').trim() || '未命名';
  return `确定删除「${label}」？此操作不可撤销`;
}

export function nodeStatusBadge(enabled) {
  return enabled
    ? { text: '已启用', cls: 'f3-badge f3-badge-ok' }
    : { text: '已停用', cls: 'f3-badge f3-badge-off' };
}

export function filterItemsByQuery(items, query, fields) {
  const q = String(query || '').trim().toLowerCase();
  if (!q) return items;
  return items.filter((item) =>
    fields.some((f) => String(item?.[f] ?? '').toLowerCase().includes(q)),
  );
}

export function mapRowCells(item, columns) {
  return columns.map((col) => {
    const raw = item?.[col.key];
    return typeof col.format === 'function' ? col.format(raw, item) : (raw ?? '-');
  });
}

export function buildBatchHidePayload(ids, hidden) {
  const cleanIds = Array.from(new Set((ids || []).map((x) => Number(x)).filter((n) => Number.isFinite(n) && n > 0)));
  return { ids: cleanIds, hidden: Boolean(hidden) };
}

export function buildBatchDeletePayload(ids) {
  const cleanIds = Array.from(new Set((ids || []).map((x) => Number(x)).filter((n) => Number.isFinite(n) && n > 0)));
  return { node_ids: cleanIds };
}

export function buildBatchRenamePayload(updates) {
  const clean = (updates || [])
    .map((u) => ({
      node_id: Number(u?.node_id || 0),
      new_name: String(u?.new_name ?? '').trim(),
    }))
    .filter((u) => u.node_id > 0 && u.new_name !== '');
  return { updates: clean };
}

export function buildBatchPQPayload(ids, supportPQ) {
  const cleanIds = Array.from(new Set((ids || []).map((x) => Number(x)).filter((n) => Number.isFinite(n) && n > 0)));
  return { node_ids: cleanIds, support_x25519mlkem768: Boolean(supportPQ) };
}

export function buildShareLinkPayload(ids, maxAccess = 0, expireSeconds = 86400) {
  const cleanIds = Array.from(new Set((ids || []).map((x) => Number(x)).filter((n) => Number.isFinite(n) && n > 0)));
  return {
    node_ids: cleanIds,
    max_access: Math.max(0, Number(maxAccess || 0)),
    expire_seconds: Math.max(0, Number(expireSeconds || 0)),
  };
}

export function formatBlockedNodeSummary(item) {
  const id = Number(item?.id || 0);
  const name = String(item?.node_name || '').trim() || `节点#${id}`;
  const fails = Number(item?.consecutive_fail || 0);
  const announced = item?.announced_blocked ? '已通告屏蔽' : '待确认';
  return `${name} (连续失败 ${fails} 次 · ${announced})`;
}

export function formatSpeedTestResult(item) {
  return {
    id: Number(item?.id || 0),
    node_name: String(item?.node_name || '').trim() || '-',
    down_mbps: Number(item?.down_mbps || 0).toFixed(2),
    latency_ms: Number(item?.latency_ms || 0),
    status: String(item?.status || '').trim() || '未知',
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
  let nodes = [];
  let templates = [];
  let probeSummary = { enabled: false, items: [] };
  let speedTesters = [];
  let speedResults = [];
  let blockedNodes = [];
  let hiddenIds = [];
  let unlockCount = 0;
  let searchQuery = '';
  const selectedIds = new Set();

  async function load() {
    container.innerHTML = `
      <div class="f3-page">
        <div class="f3-skeleton">
          <div class="f3-skeleton-bar" style="width:30%"></div>
          <div class="f3-skeleton-bar"></div>
          <div class="f3-skeleton-bar"></div>
          <div class="f3-skeleton-bar"></div>
        </div>
      </div>
    `;
    try {
      const [nodesRes, probeRes, speedRes, unlockRes, blockedRes, hiddenRes, resultsRes, tmplRes] = await Promise.all([
        client.call(NODES_OPS.LIST, {}, { scope: 'user' }),
        client.call(NODES_OPS.PROBE_STATUS, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(NODES_OPS.SPEED_TESTER_LIST, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(NODES_OPS.UNLOCKS, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(NODES_OPS.BLOCKED_NODES, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(NODES_OPS.HIDDEN_IDS, {}, { scope: 'user' }).catch(() => ({ data: {} })),
        client.call(NODES_OPS.SPEED_TEST_RESULTS, null, { scope: 'admin', q: { limit: '20' } }).catch(() => ({ data: {} })),
        client.call(NODES_OPS.LIST_TEMPLATES, {}, { scope: 'user' }).catch(() => ({ data: {} })),
      ]);
      nodes = nodesRes.data?.nodes || [];
      templates = tmplRes.data?.templates || nodesRes.data?.templates || [];
      probeSummary = {
        enabled: Boolean(probeRes.data?.enabled),
        items: probeRes.data?.items || [],
      };
      speedTesters = speedRes.data?.speed_testers || speedRes.data?.testers || speedRes.data?.items || [];
      unlockCount = (unlockRes.data?.unlocks || []).length;
      blockedNodes = blockedRes.data?.blocked_nodes || blockedRes.data?.nodes || [];
      hiddenIds = hiddenRes.data?.ids || [];
      speedResults = resultsRes.data?.results || [];

      const validIdSet = new Set(nodes.map((n) => Number(n.id)));
      for (const id of Array.from(selectedIds)) {
        if (!validIdSet.has(id)) selectedIds.delete(id);
      }
      draw();
    } catch (err) {
      const msg = handleRpcError(err);
      container.innerHTML = `
        <div class="f3-page">
          <div class="f3-error-card">
            <span>加载节点列表失败：${escapeHtml(msg)}</span>
            <button class="f3-btn" data-action="retry">重试</button>
          </div>
        </div>
      `;
      container.querySelector('[data-action="retry"]')?.addEventListener('click', load);
    }
  }

  function openCreateModal() {
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">新建节点</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <form id="f3-node-create-form">
          <div class="f3-form-group">
            <label class="f3-label">节点名称 *</label>
            <input class="f3-input" name="node_name" placeholder="例如 HK-专线-01" required />
          </div>
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">协议</label>
              <select class="f3-select" name="protocol">
                <option value="vmess">vmess</option>
                <option value="vless">vless</option>
                <option value="trojan">trojan</option>
                <option value="shadowsocks">shadowsocks</option>
                <option value="hysteria2">hysteria2</option>
              </select>
            </div>
            <div class="f3-form-group">
              <label class="f3-label">标签</label>
              <input class="f3-input" name="tag" value="手动输入" />
            </div>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">节点链接 (raw_url)</label>
            <textarea class="f3-textarea" name="raw_url" placeholder="vmess://... 或 vless://..."></textarea>
          </div>
          <label class="f3-checkbox-row">
            <input type="checkbox" name="enabled" checked /> 创建后立即启用
          </label>
          <div id="f3-create-err"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">创建</button>
          </div>
        </form>
      </div>
    `;
    document.body.appendChild(backdrop);

    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));

    const form = backdrop.querySelector('#f3-node-create-form');
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      const btn = form.querySelector('button[type="submit"]');
      const errBox = form.querySelector('#f3-create-err');
      errBox.innerHTML = '';
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        const fd = new FormData(form);
        await client.call(
          NODES_OPS.CREATE,
          {
            node_name: String(fd.get('node_name') || '').trim(),
            protocol: String(fd.get('protocol') || 'vmess'),
            tag: String(fd.get('tag') || '手动输入').trim(),
            raw_url: String(fd.get('raw_url') || ''),
            enabled: form.querySelector('[name="enabled"]').checked,
          },
          { scope: 'user' },
        );
        close();
        showToast('节点已创建');
        load();
      } catch (err) {
        const msg = handleRpcError(err);
        errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
      } finally {
        btn.disabled = false;
        btn.textContent = '创建';
      }
    });
  }

  function openImportModal() {
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">导入节点</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <form id="f3-node-import-url-form" style="margin-bottom:16px">
          <div class="f3-form-group">
            <label class="f3-label">方式一：从订阅链接导入</label>
            <input class="f3-input" name="url" placeholder="https://example.com/sub" required />
          </div>
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">User-Agent</label>
              <input class="f3-input" name="user_agent" value="clash-meta/2.4.0" />
            </div>
            <div class="f3-form-group">
              <label class="f3-checkbox-row" style="padding-top:24px">
                <input type="checkbox" name="force_node_skip_cert" /> 跳过证书校验
              </label>
            </div>
          </div>
          <button type="submit" class="f3-btn f3-btn-primary f3-btn-sm">从链接导入</button>
        </form>
        <form id="f3-node-import-text-form">
          <div class="f3-form-group">
            <label class="f3-label">方式二：粘贴节点链接批量解析</label>
            <textarea class="f3-textarea" name="content" placeholder="每行一条 vmess:// / vless:// / trojan:// / ss:// ..." required></textarea>
          </div>
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">来源名称</label>
              <input class="f3-input" name="name" value="文本导入" />
            </div>
            <div class="f3-form-group">
              <label class="f3-checkbox-row" style="padding-top:24px">
                <input type="checkbox" name="force_node_skip_cert" /> 跳过证书校验
              </label>
            </div>
          </div>
          <div id="f3-import-result"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>关闭</button>
            <button type="submit" class="f3-btn f3-btn-primary">解析并导入</button>
          </div>
        </form>
      </div>
    `;
    document.body.appendChild(backdrop);
    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));

    const urlForm = backdrop.querySelector('#f3-node-import-url-form');
    urlForm?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(urlForm);
      try {
        const res = await client.call(
          NODES_OPS.IMPORT_URL,
          {
            url: String(fd.get('url') || '').trim(),
            user_agent: String(fd.get('user_agent') || '').trim(),
            force_node_skip_cert: urlForm.querySelector('[name="force_node_skip_cert"]').checked,
          },
          { scope: 'user' },
        );
        showToast(`链接导入完成（解析 ${res.data?.count ?? 0} 条）`);
        load();
      } catch (err) {
        handleRpcError(err);
      }
    });

    const textForm = backdrop.querySelector('#f3-node-import-text-form');
    textForm?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(textForm);
      const box = backdrop.querySelector('#f3-import-result');
      try {
        const res = await client.call(
          NODES_OPS.IMPORT_CONTENT,
          {
            content: String(fd.get('content') || ''),
            name: String(fd.get('name') || '').trim(),
            force_node_skip_cert: textForm.querySelector('[name="force_node_skip_cert"]').checked,
          },
          { scope: 'user' },
        );
        const parsed = res.data?.nodes || [];
        if (parsed.length > 0) {
          await client.call(NODES_OPS.CREATE, { nodes: parsed }, { scope: 'user' });
        }
        box.innerHTML = `<div class="f3-summary-bar">已解析并创建 ${escapeHtml(parsed.length)} 个节点</div>`;
        showToast(`已导入 ${parsed.length} 个节点`);
        load();
      } catch (err) {
        const msg = handleRpcError(err);
        box.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
      }
    });
  }

  function openShareLinkModal() {
    const ids = Array.from(selectedIds);
    if (ids.length === 0) {
      showToast('请先勾选至少一个节点', false);
      return;
    }
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">生成节点分享链接（已选 ${ids.length} 个）</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <form id="f3-share-link-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">最大访问次数（0 为不限）</label>
              <input class="f3-input" type="number" name="max_access" min="0" value="0" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">有效时长（秒）</label>
              <input class="f3-input" type="number" name="expire_seconds" min="60" value="86400" />
            </div>
          </div>
          <div id="f3-share-token-box"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>关闭</button>
            <button type="submit" class="f3-btn f3-btn-primary">生成分享令牌</button>
          </div>
        </form>
      </div>
    `;
    document.body.appendChild(backdrop);
    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));

    const form = backdrop.querySelector('#f3-share-link-form');
    form?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(form);
      const box = backdrop.querySelector('#f3-share-token-box');
      try {
        const payload = buildShareLinkPayload(ids, fd.get('max_access'), fd.get('expire_seconds'));
        const res = await client.call(NODES_OPS.SHARE_LINK, payload, { scope: 'user' });
        box.innerHTML = `<div class="f3-summary-bar f3-mono">分享令牌：${escapeHtml(res.data?.token || '-')}</div>`;
        showToast('分享令牌已生成');
      } catch (err) {
        handleRpcError(err);
      }
    });
  }

  function openBatchRenameModal() {
    const ids = Array.from(selectedIds);
    if (ids.length === 0) {
      showToast('请先勾选至少一个节点', false);
      return;
    }
    const chosen = nodes.filter((n) => ids.includes(Number(n.id)));
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">批量重命名（已选 ${chosen.length} 个）</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <form id="f3-batch-rename-form">
          ${chosen.map((n) => `
            <div class="f3-form-group">
              <label class="f3-label">ID ${escapeHtml(n.id)}（原名：${escapeHtml(n.node_name)}）</label>
              <input class="f3-input" data-node-id="${escapeHtml(n.id)}" value="${escapeHtml(n.node_name)}" required />
            </div>
          `).join('')}
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">保存重命名</button>
          </div>
        </form>
      </div>
    `;
    document.body.appendChild(backdrop);
    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));

    const form = backdrop.querySelector('#f3-batch-rename-form');
    form?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const updates = Array.from(form.querySelectorAll('[data-node-id]')).map((inp) => ({
        node_id: Number(inp.getAttribute('data-node-id')),
        new_name: inp.value,
      }));
      try {
        const res = await client.call(NODES_OPS.BATCH_RENAME, buildBatchRenamePayload(updates), { scope: 'user' });
        close();
        showToast(`已重命名 ${res.data?.count ?? 0} 个节点`);
        load();
      } catch (err) {
        handleRpcError(err);
      }
    });
  }

  function draw() {
    const filtered = filterItemsByQuery(nodes, searchQuery, ['node_name', 'protocol', 'tag', 'username']);
    const allFilteredSelected = filtered.length > 0 && filtered.every((n) => selectedIds.has(Number(n.id)));

    container.innerHTML = `
      <div class="f3-page">
        <div class="f3-header">
          <div>
            <h2 class="f3-title">节点管理</h2>
            <div class="f3-subtitle">共 ${nodes.length} 个节点 · 隐藏节点 ${hiddenIds.length} 个 · 已选 ${selectedIds.size} 个</div>
          </div>
          <div class="f3-actions">
            <button class="f3-btn f3-btn-primary" data-action="create">新建</button>
            <button class="f3-btn" data-action="import">导入节点</button>
            <button class="f3-btn" data-action="check-report">节点巡检</button>
            <button class="f3-btn" data-action="refresh-user-nodes">刷新用户节点</button>
            <button class="f3-btn" data-action="save-order">保存当前排序</button>
            <button class="f3-btn" data-action="probe">触发探针</button>
            <button class="f3-btn" data-action="refresh">刷新</button>
          </div>
        </div>

        <div class="f3-summary-bar">
          <span>探针状态：<span class="${probeSummary.enabled ? 'f3-badge f3-badge-ok' : 'f3-badge f3-badge-off'}">${probeSummary.enabled ? '已开启' : '未开启'}</span></span>
          <span>探测记录：${probeSummary.items.length} 条</span>
          <span>屏蔽/不可达：${blockedNodes.length} 个</span>
          <span>测速节点：${speedTesters.length} 台</span>
          <span>解锁记录：${unlockCount} 条</span>
          <button type="button" class="f3-btn f3-btn-sm" data-action="toggle-probe-config">${probeSummary.enabled ? '关闭探针' : '开启探针'}</button>
        </div>

        <div class="f3-toolbar">
          <input class="f3-search" type="search" placeholder="搜索节点名称 / 协议 / 标签 / 用户…" value="${escapeHtml(searchQuery)}" />
          <div class="f3-actions">
            <button type="button" class="f3-btn f3-btn-sm" data-batch="hide">批量隐藏</button>
            <button type="button" class="f3-btn f3-btn-sm" data-batch="unhide">批量显示</button>
            <button type="button" class="f3-btn f3-btn-sm" data-batch="rename">批量重命名</button>
            <button type="button" class="f3-btn f3-btn-sm" data-batch="pq-on">开启后量子</button>
            <button type="button" class="f3-btn f3-btn-sm" data-batch="share">生成分享</button>
            <button type="button" class="f3-btn f3-btn-sm" data-batch="imported-sync">标记已导入同步</button>
            <button type="button" class="f3-btn f3-btn-sm f3-btn-danger" data-batch="delete">批量删除</button>
          </div>
        </div>

        ${filtered.length === 0
          ? `<div class="f3-table-wrap"><div class="f3-empty">暂无数据</div></div>`
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead>
                  <tr>
                    <th><input type="checkbox" data-select-all ${allFilteredSelected ? 'checked' : ''} /></th>
                    ${NODES_COLUMNS.map((c) => `<th>${escapeHtml(c.label)}</th>`).join('')}
                    <th>操作</th>
                  </tr>
                </thead>
                <tbody>
                  ${filtered.map((n) => {
                    const badge = nodeStatusBadge(n.enabled);
                    const checked = selectedIds.has(Number(n.id));
                    return `
                      <tr data-id="${escapeHtml(n.id)}">
                        <td><input type="checkbox" data-select-id="${escapeHtml(n.id)}" ${checked ? 'checked' : ''} /></td>
                        <td>${escapeHtml(n.id)}</td>
                        <td><strong>${escapeHtml(n.node_name)}</strong>${n.hidden ? ' <span class="f3-badge f3-badge-off">隐藏</span>' : ''}</td>
                        <td class="f3-mono">${escapeHtml(n.protocol)}</td>
                        <td>${escapeHtml(n.username)}</td>
                        <td><span class="f3-badge">${escapeHtml(n.tag || '-')}</span></td>
                        <td><span class="${badge.cls}">${escapeHtml(badge.text)}</span></td>
                        <td>
                          <div class="f3-row-actions">
                            <button class="f3-btn f3-btn-sm" data-edit="${escapeHtml(n.id)}">编辑</button>
                            <button class="f3-btn f3-btn-sm" data-toggle="${escapeHtml(n.id)}">${n.enabled ? '停用' : '启用'}</button>
                            <button class="f3-btn f3-btn-sm" data-admin-rename="${escapeHtml(n.id)}">快速改名</button>
                            <button class="f3-btn f3-btn-sm f3-btn-danger" data-del="${escapeHtml(n.id)}">删除</button>
                          </div>
                        </td>
                      </tr>
                    `;
                  }).join('')}
                </tbody>
              </table>
            </div>`}

        <div class="f3-card" style="margin-top:16px">
          <h3 class="f3-card-title">测速器管理与最近测速结果</h3>
          <form id="f3-speedtester-create-form" class="f3-actions" style="margin-bottom:12px">
            <input class="f3-input" name="name" placeholder="测速器名称" style="max-width:200px" required />
            <input class="f3-input" name="token" placeholder="通信令牌 token" style="max-width:220px" required />
            <button type="submit" class="f3-btn f3-btn-primary f3-btn-sm">新增测速器</button>
          </form>
          ${speedTesters.length === 0
            ? '<div class="f3-empty" style="padding:12px">暂无测速器</div>'
            : `<div class="f3-table-wrap" style="margin-bottom:12px">
                <table class="f3-table">
                  <thead><tr><th>ID</th><th>名称</th><th>版本</th><th>能力</th><th>操作</th></tr></thead>
                  <tbody>
                    ${speedTesters.map((st) => `
                      <tr>
                        <td>${escapeHtml(st.id)}</td>
                        <td>${escapeHtml(st.name)}</td>
                        <td class="f3-mono">${escapeHtml(st.version || '-')}</td>
                        <td class="f3-mono">${escapeHtml(st.caps || '-')}</td>
                        <td>
                          <div class="f3-row-actions">
                            <button type="button" class="f3-btn f3-btn-sm" data-st-rename="${escapeHtml(st.id)}" data-st-name="${escapeHtml(st.name)}">改名</button>
                            <button type="button" class="f3-btn f3-btn-sm f3-btn-danger" data-st-del="${escapeHtml(st.id)}">删除</button>
                          </div>
                        </td>
                      </tr>
                    `).join('')}
                  </tbody>
                </table>
              </div>`}
          ${speedResults.length > 0 ? `
            <div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>ID</th><th>节点</th><th>下行 (Mbps)</th><th>延迟 (ms)</th><th>状态</th></tr></thead>
                <tbody>
                  ${speedResults.slice(0, 10).map((r) => {
                    const row = formatSpeedTestResult(r);
                    return `<tr><td>${escapeHtml(row.id)}</td><td>${escapeHtml(row.node_name)}</td><td class="f3-mono">${escapeHtml(row.down_mbps)}</td><td class="f3-mono">${escapeHtml(row.latency_ms)}</td><td>${escapeHtml(row.status)}</td></tr>`;
                  }).join('')}
                </tbody>
              </table>
            </div>
          ` : ''}
        </div>

        <div class="f3-card">
          <h3 class="f3-card-title">屏蔽节点、管理员同步与外部同步辅助</h3>
          <div class="f3-actions" style="margin-bottom:12px">
            <button type="button" class="f3-btn f3-btn-sm" data-action="admin-sync-all">管理员全量同步</button>
            <input class="f3-input" id="f3-backfill-user" placeholder="输入用户名回填节点" style="max-width:180px" />
            <button type="button" class="f3-btn f3-btn-sm" data-action="admin-backfill">按用户回填</button>
            <input class="f3-input" id="f3-sync-srv-id" type="number" placeholder="服务器 ID" style="max-width:110px" />
            <input class="f3-input" id="f3-sync-srv-host" placeholder="新落地地址 host" style="max-width:180px" />
            <button type="button" class="f3-btn f3-btn-sm" data-action="admin-sync-addr">同步服务器地址</button>
          </div>
          <div class="f3-actions" style="margin-bottom:12px">
            <input class="f3-input" id="f3-ext-session-id" placeholder="外部同步 session_id" style="max-width:200px" />
            <button type="button" class="f3-btn f3-btn-sm" data-action="apply-ext-sync">应用外部同步所选节点</button>
            <span class="f3-subtitle">可用模板：${templates.length} 套</span>
          </div>
          ${blockedNodes.length > 0 ? `
            <div class="f3-summary-bar">
              <span>屏蔽/不可达节点：${blockedNodes.map((b) => escapeHtml(formatBlockedNodeSummary(b))).join('；')}</span>
            </div>
          ` : '<div class="f3-subtitle">当前无屏蔽或连续不可达节点</div>'}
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

    container.querySelector('[data-select-all]')?.addEventListener('change', (e) => {
      const checked = e.target.checked;
      for (const n of filtered) {
        const id = Number(n.id);
        if (checked) selectedIds.add(id);
        else selectedIds.delete(id);
      }
      draw();
    });

    container.querySelectorAll('[data-select-id]').forEach((cb) => {
      cb.addEventListener('change', () => {
        const id = Number(cb.getAttribute('data-select-id'));
        if (cb.checked) selectedIds.add(id);
        else selectedIds.delete(id);
        draw();
      });
    });

    container.querySelector('[data-action="create"]')?.addEventListener('click', openCreateModal);
    container.querySelector('[data-action="import"]')?.addEventListener('click', openImportModal);
    container.querySelector('[data-action="refresh"]')?.addEventListener('click', load);

    container.querySelector('[data-action="check-report"]')?.addEventListener('click', async () => {
      try {
        const res = await client.call(NODES_OPS.BATCH_CHECK_REPORT, { params: {}, apply: false }, { scope: 'user' });
        const rep = res.data?.report || {};
        showToast(`巡检完成：已检查 ${rep.checked ?? 0} 个，异常 ${(rep.issues || []).length} 项`);
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="refresh-user-nodes"]')?.addEventListener('click', async () => {
      try {
        await client.call(NODES_OPS.REFRESH_USER_NODES, {}, { scope: 'user' });
        showToast('已刷新用户节点');
        load();
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="save-order"]')?.addEventListener('click', async () => {
      try {
        const order = nodes.map((n) => Number(n.id));
        await client.call(NODES_OPS.PUT_NODE_ORDER, { node_order: order }, { scope: 'user' });
        showToast('节点排序已保存');
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="toggle-probe-config"]')?.addEventListener('click', async () => {
      try {
        await client.call(NODES_OPS.PROBE_CONFIG, { enabled: !probeSummary.enabled }, { scope: 'admin' });
        showToast(probeSummary.enabled ? '已关闭探针' : '已开启探针');
        load();
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="probe"]')?.addEventListener('click', async (e) => {
      const btn = e.currentTarget;
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        await client.call(NODES_OPS.PROBE_TRIGGER, {}, { scope: 'admin' });
        showToast('已触发节点探针');
        load();
      } catch (err) {
        handleRpcError(err);
      } finally {
        btn.disabled = false;
        btn.textContent = '触发探针';
      }
    });

    container.querySelectorAll('[data-batch]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const kind = btn.getAttribute('data-batch');
        const ids = Array.from(selectedIds);
        if (kind === 'rename') return openBatchRenameModal();
        if (kind === 'share') return openShareLinkModal();
        if (ids.length === 0) {
          showToast('请先勾选至少一个节点', false);
          return;
        }
        try {
          if (kind === 'hide' || kind === 'unhide') {
            const res = await client.call(NODES_OPS.BATCH_HIDE, buildBatchHidePayload(ids, kind === 'hide'), { scope: 'user' });
            showToast(`已更新 ${res.data?.updated ?? 0} 个节点可见性`);
          } else if (kind === 'pq-on') {
            const res = await client.call(NODES_OPS.BATCH_PQ, buildBatchPQPayload(ids, true), { scope: 'user' });
            showToast(`已为 ${res.data?.updated ?? 0} 个节点开启后量子`);
          } else if (kind === 'imported-sync') {
            const res = await client.call(NODES_OPS.BATCH_IMPORTED_ACTION, { node_ids: ids, action: 'sync' }, { scope: 'user' });
            showToast(`已处理 ${res.data?.count ?? 0} 个导入节点`);
          } else if (kind === 'delete') {
            if (!confirm(`确定批量删除选中的 ${ids.length} 个节点？此操作不可撤销`)) return;
            const res = await client.call(NODES_OPS.BATCH_DELETE, buildBatchDeletePayload(ids), { scope: 'user' });
            selectedIds.clear();
            showToast(`已删除 ${res.data?.deleted ?? 0} 个节点`);
          }
          load();
        } catch (err) {
          handleRpcError(err);
        }
      });
    });

    container.querySelector('#f3-speedtester-create-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const form = e.currentTarget;
      const fd = new FormData(form);
      try {
        await client.call(
          NODES_OPS.SPEED_TESTER_CREATE,
          { name: String(fd.get('name') || '').trim(), token: String(fd.get('token') || '').trim() },
          { scope: 'admin' },
        );
        showToast('测速器已创建');
        load();
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelectorAll('[data-st-rename]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-st-rename'));
        const oldName = btn.getAttribute('data-st-name') || '';
        const newName = prompt('请输入新的测速器名称', oldName);
        if (!newName || !newName.trim()) return;
        try {
          await client.call(NODES_OPS.SPEED_TESTER_RENAME, { id, name: newName.trim() }, { scope: 'admin' });
          showToast('测速器已重命名');
          load();
        } catch (err) {
          handleRpcError(err);
        }
      });
    });

    container.querySelectorAll('[data-st-del]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-st-del'));
        if (!confirm(`确定删除测速器 #${id}？`)) return;
        try {
          await client.call(NODES_OPS.SPEED_TESTER_DELETE, { id }, { scope: 'admin' });
          showToast('测速器已删除');
          load();
        } catch (err) {
          handleRpcError(err);
        }
      });
    });

    container.querySelector('[data-action="admin-sync-all"]')?.addEventListener('click', async () => {
      try {
        await client.call(NODES_OPS.ADMIN_NODES_SYNC, {}, { scope: 'admin' });
        showToast('管理员节点同步已触发');
        load();
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="admin-backfill"]')?.addEventListener('click', async () => {
      const username = String(container.querySelector('#f3-backfill-user')?.value || '').trim();
      if (!username) return showToast('请输入用户名', false);
      try {
        const res = await client.call(NODES_OPS.ADMIN_NODES_BACKFILL, { username }, { scope: 'admin' });
        showToast(`已回填 ${username}（失败 ${res.data?.failed_count ?? 0} 条）`);
        load();
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="admin-sync-addr"]')?.addEventListener('click', async () => {
      const srvId = Number(container.querySelector('#f3-sync-srv-id')?.value || 0);
      const host = String(container.querySelector('#f3-sync-srv-host')?.value || '').trim();
      if (srvId <= 0 || !host) return showToast('请填写服务器 ID 与新地址', false);
      try {
        const res = await client.call(
          NODES_OPS.ADMIN_SYNC_SERVER_ADDR,
          { server_host: host, force_override: false, defer_create: false },
          { scope: 'admin', q: { server_id: String(srvId) } },
        );
        showToast(`已同步服务器 #${srvId} 节点地址（更新 ${res.data?.updated ?? 0} 条）`);
        load();
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="apply-ext-sync"]')?.addEventListener('click', async () => {
      const sessionId = String(container.querySelector('#f3-ext-session-id')?.value || '').trim();
      const ids = Array.from(selectedIds);
      if (!sessionId || ids.length === 0) return showToast('请填写 session_id 并勾选节点', false);
      try {
        const res = await client.call(
          NODES_OPS.APPLY_EXT_SYNC,
          { session_id: sessionId, candidate_ids: ids },
          { scope: 'user' },
        );
        showToast(`已应用外部同步 ${res.data?.applied ?? 0} 条`);
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelectorAll('[data-edit]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const id = Number(btn.getAttribute('data-edit'));
        const node = nodes.find((x) => Number(x.id) === id);
        if (typeof ctx.onNavigate === 'function') {
          ctx.onNavigate('nodes/detail', { id, node });
        } else {
          renderDetail(container, { ...ctx, id, node, onBack: () => render(container, ctx) });
        }
      });
    });

    container.querySelectorAll('[data-toggle]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-toggle'));
        const node = nodes.find((x) => Number(x.id) === id);
        if (!node) return;
        btn.disabled = true;
        btn.textContent = '处理中…';
        try {
          await client.call(NODES_OPS.TOGGLE_STATE, {}, { scope: 'user', p: [id], q: { id: String(id) } });
          showToast(node.enabled ? '已停用' : '已启用');
          load();
        } catch (err) {
          handleRpcError(err);
          btn.disabled = false;
          btn.textContent = node.enabled ? '停用' : '启用';
        }
      });
    });

    container.querySelectorAll('[data-admin-rename]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-admin-rename'));
        const node = nodes.find((x) => Number(x.id) === id);
        if (!node) return;
        const newName = prompt('请输入新节点名称', node.node_name);
        if (!newName || !newName.trim()) return;
        try {
          await client.call(NODES_OPS.ADMIN_RENAME_NODE, { node_id: id, name: newName.trim() }, { scope: 'admin' });
          showToast('节点已重命名');
          load();
        } catch (err) {
          handleRpcError(err);
        }
      });
    });

    container.querySelectorAll('[data-del]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-del'));
        const node = nodes.find((x) => Number(x.id) === id);
        if (!node) return;
        if (!confirm(formatDeleteConfirm(node.node_name))) return;
        btn.disabled = true;
        btn.textContent = '处理中…';
        try {
          await client.call(NODES_OPS.DELETE, {}, { scope: 'user', p: [id], q: { id: String(id) } });
          showToast('节点已删除');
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

export const Page = { title: '节点管理', render };
