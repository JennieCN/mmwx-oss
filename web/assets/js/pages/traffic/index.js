/**
 * F4 流量审计与流量台账页 (web/assets/js/pages/traffic/index.js)
 *
 * 已接 op (scope: 'admin'):
 * - a76d5782a91b051f: 流量审计概览 (handleAuditOverview)
 * - 3cb1642f8b9f3d4d: 活跃审计记录 (handleAuditActive，SQL LIMIT 200)
 * - 6a83eebc501a5852: 按用户审计汇总 (handleAuditUsers，SQL LIMIT 200)
 * - a526ce27d2d5b536: 按站点审计汇总 (handleAuditSites，SQL LIMIT 200)
 * - e0705a5fb8105eae: 启停流量审计 (handleAuditSetEnabled)
 * - f77d3daba209f03d: 流量总览 (handleTrafficOverview)
 * - d5d8341eb344fcb9: 每日用户流量台账 (handleListDailyUsers，q: username, from, to)
 * - 70f7e4e3c2683a0d: 每日服务器流量台账 (handleListDailyServers，q: from, to)
 * - f8bda9b20fb08324: 每日节点流量台账 (handleListDailyNodes，q: tag, from, to)
 *
 * 未接 op: 无（traffic-audit / traffic-ledger 域已全量接入）
 *
 * 新增已接 op (scope: 'admin'):
 * - bbe5f6e86ed427bd: 读取审计配置 (handleAuditConfig)
 * - 462661fc2a3ff557: 保存审计保留天数等配置 (handlePutTrafficAuditSettings)
 * - 2609cecc3a4133f0: 用户峰值速度 (handleLedgerUserSpeedPeaks)
 * - 2b503193ca2622ee: 转发日流量 (handleLedgerForwardTraffic)
 * - 3504c21794deb8e2: 服务器流量明细 (handleLedgerServerDetail)
 * - 51c86e1bf8ca6dbb: 未归因流量 (handleLedgerUnattributed)
 * - c1c76e89d3cd02df: 用户连接 IP 记录 (handleLedgerUserIPs)
 * - e64cf20db3fff173: 转发链汇总 (handleLedgerForwardChains)
 * - e88d7d63220cb480: 台账多维查询 (handleGetTrafficLedgerQuery)
 */

export const AUDIT_COLUMNS = [
  { key: 'hour', label: '小时' },
  { key: 'username', label: '用户' },
  { key: 'host', label: '目标域名 / IP' },
  { key: 'category', label: '分类' },
  { key: 'visits', label: '访问次数' },
  { key: 'uplink', label: '上行' },
  { key: 'downlink', label: '下行' },
];

export const LEDGER_USER_COLUMNS = [
  { key: 'date', label: '日期' },
  { key: 'server_id', label: '服务器 ID' },
  { key: 'username', label: '用户名' },
  { key: 'uplink', label: '上行' },
  { key: 'downlink', label: '下行' },
  { key: 'total', label: '合计' },
];

export const TRAFFIC_TABS = [
  { id: 'audit', label: '流量审计' },
  { id: 'ledger', label: '每日用户台账' },
  { id: 'peaks', label: '用户峰值速度' },
  { id: 'forward', label: '转发流量与链汇总' },
  { id: 'server_detail', label: '服务器明细' },
  { id: 'unattributed', label: '未归因流量' },
  { id: 'user_ips', label: '用户 IP 记录' },
  { id: 'query', label: '台账查询' },
];

export function formatTrafficBytes(bytes) {
  const n = Number(bytes || 0);
  if (n <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let idx = 0;
  let val = n;
  while (val >= 1024 && idx < units.length - 1) {
    val /= 1024;
    idx += 1;
  }
  return `${val >= 10 || idx === 0 ? val.toFixed(0) : val.toFixed(2)} ${units[idx]}`;
}

/**
 * 纯函数分页：后端 traffic-audit / traffic-ledger 返回全量（LIMIT 200/500）及 from/to/username 筛选，
 * 前端按每 tab 独立页码切片展示。
 */
export function paginateRows(rows, page = 1, pageSize = 20) {
  const list = Array.isArray(rows) ? rows : [];
  const size = Math.max(1, Number(pageSize) || 20);
  const total = list.length;
  const totalPages = Math.max(1, Math.ceil(total / size));
  const currentPage = Math.min(Math.max(1, Number(page) || 1), totalPages);
  const start = (currentPage - 1) * size;
  return {
    items: list.slice(start, start + size),
    page: currentPage,
    pageSize: size,
    total,
    totalPages,
    hasPrev: currentPage > 1,
    hasNext: currentPage < totalPages,
  };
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

function handleRpcError(err, setInlineError) {
  const msg = err?.message || String(err || '请求失败');
  if (err?.httpStatus === 401) {
    if (typeof window !== 'undefined' && typeof window.__mmwxShowLogin === 'function') {
      window.__mmwxShowLogin();
    } else {
      console.error('[F4 traffic] 401 unauthorized:', msg);
    }
  }
  showToast(msg, true);
  if (setInlineError) setInlineError(msg);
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
    tab: 'audit',
    pageByTab: {},
    pageSize: 15,
    loading: true,
    error: '',
    auditOverview: null,
    auditRows: [],
    ledgerOverview: null,
    ledgerRows: [],
    peaksRows: [],
    forwardRows: [],
    chainRows: [],
    serverDetailRows: [],
    unattributedRows: [],
    userIpRows: [],
    querySummary: null,
    filterUsername: '',
    filterFrom: '',
    filterTo: '',
  };

  container.innerHTML = `
    <div class="f4-page">
      <div class="f4-header">
        <div>
          <h2 class="f4-title">流量审计与台账</h2>
          <p class="f4-subtitle">MMWX OSS 控制台 · 访问审计、峰值速度、转发台账与 IP 记录</p>
        </div>
        <div class="f4-toolbar">
          <input class="f4-input" type="text" placeholder="用户名筛选" data-f4-user />
          <input class="f4-input" type="date" data-f4-from />
          <input class="f4-input" type="date" data-f4-to />
          <button class="f4-btn" type="button" data-f4-refresh>查询</button>
          <button class="f4-btn" type="button" data-f4-audit-cfg>审计设置</button>
          <button class="f4-btn" type="button" data-f4-toggle-audit>切换审计</button>
        </div>
      </div>
      <div class="f4-tabs">
        ${TRAFFIC_TABS.map((t, i) => `<button class="f4-tab${i === 0 ? ' is-active' : ''}" data-tab="${t.id}">${esc(t.label)}</button>`).join('')}
      </div>
      <div class="f4-error" data-f4-error style="display:none"></div>
      <div class="f4-stats" data-f4-stats></div>
      <div class="f4-card" data-f4-body></div>
    </div>
  `;

  const errEl = container.querySelector('[data-f4-error]');
  const statsEl = container.querySelector('[data-f4-stats]');
  const bodyEl = container.querySelector('[data-f4-body]');
  const toggleBtn = container.querySelector('[data-f4-toggle-audit]');

  function setError(msg) {
    state.error = msg || '';
    if (!state.error) {
      errEl.style.display = 'none';
      errEl.textContent = '';
    } else {
      errEl.style.display = 'block';
      errEl.textContent = state.error;
    }
  }

  async function callAdmin(op, payload = null, opts = {}) {
    const res = await client.call(op, payload, { ...opts, scope: 'admin' });
    if (res.code !== 0) {
      const msg = res.msg || res.data?.error || '业务处理失败';
      setError(msg);
      throw new Error(msg);
    }
    return res.data;
  }

  function renderStats() {
    if (state.tab === 'audit') {
      const ov = state.auditOverview || {};
      toggleBtn.textContent = ov.enabled ? '停用审计' : '启用审计';
      statsEl.innerHTML = `
        <div class="f4-stat">
          <div class="f4-stat-label">审计状态</div>
          <div class="f4-stat-val">${ov.enabled ? '已启用' : '未启用'}</div>
        </div>
        <div class="f4-stat">
          <div class="f4-stat-label">总访问数</div>
          <div class="f4-stat-val">${esc(ov.total_visits ?? 0)}</div>
        </div>
        <div class="f4-stat">
          <div class="f4-stat-label">独立域名 / 用户</div>
          <div class="f4-stat-val">${esc(ov.unique_hosts ?? 0)} / ${esc(ov.unique_users ?? 0)}</div>
        </div>
        <div class="f4-stat">
          <div class="f4-stat-label">总流量</div>
          <div class="f4-stat-val">${esc(formatTrafficBytes(ov.total_bytes || 0))}</div>
        </div>
      `;
    } else {
      const ov = state.ledgerOverview || {};
      statsEl.innerHTML = `
        <div class="f4-stat">
          <div class="f4-stat-label">累计上行</div>
          <div class="f4-stat-val">${esc(formatTrafficBytes(ov.total_uplink || 0))}</div>
        </div>
        <div class="f4-stat">
          <div class="f4-stat-label">累计下行</div>
          <div class="f4-stat-val">${esc(formatTrafficBytes(ov.total_downlink || 0))}</div>
        </div>
        <div class="f4-stat">
          <div class="f4-stat-label">累计总流量</div>
          <div class="f4-stat-val">${esc(formatTrafficBytes(ov.total_bytes || 0))}</div>
        </div>
      `;
    }
  }

  function renderTable() {
    renderStats();
    if (state.loading) {
      bodyEl.innerHTML = `
        <div class="f4-skeleton">
          <div class="f4-skeleton-bar" style="width:92%"></div>
          <div class="f4-skeleton-bar" style="width:84%"></div>
          <div class="f4-skeleton-bar" style="width:74%"></div>
        </div>
      `;
      return;
    }

    const tab = state.tab;
    const rawRowsMap = {
      audit: state.auditRows,
      ledger: state.ledgerRows,
      peaks: state.peaksRows,
      forward: state.forwardRows,
      server_detail: state.serverDetailRows,
      unattributed: state.unattributedRows,
      user_ips: state.userIpRows,
      query: state.querySummary?.items || [],
    };
    const rawRows = rawRowsMap[tab] || [];
    const curPage = state.pageByTab[tab] || 1;
    const pg = paginateRows(rawRows, curPage, state.pageSize);
    state.pageByTab[tab] = pg.page;

    if (tab === 'query') {
      bodyEl.innerHTML = `
        <div class="f4-card-body">
          <div class="f4-field"><label>台账查询结果 (用户名: ${esc(state.filterUsername || '全部')})</label>
          <div class="f4-codebox">${esc(JSON.stringify(state.querySummary || {}, null, 2))}</div></div>
        </div>
      `;
      return;
    }

    if (!pg.items.length) {
      bodyEl.innerHTML = '<div class="f4-empty">暂无数据</div>';
      if (tab === 'forward' && state.chainRows.length) {
        bodyEl.innerHTML += `
          <div class="f4-card-body" style="border-top:1px solid #e2e8f0">
            <h4 class="f4-title" style="font-size:15px;margin-bottom:8px">转发链汇总 (${state.chainRows.length})</h4>
            <div class="f4-codebox">${esc(JSON.stringify(state.chainRows, null, 2))}</div>
          </div>`;
      }
      return;
    }

    let headHtml = '';
    let rowsHtml = '';
    if (tab === 'audit') {
      headHtml = `<tr>${AUDIT_COLUMNS.map((c) => `<th>${esc(c.label)}</th>`).join('')}</tr>`;
      rowsHtml = pg.items
        .map(
          (r) => `<tr>
            <td class="f4-mono">${esc(r.day || r.hour || '-')}</td>
            <td><strong>${esc(r.username || '-')}</strong></td>
            <td class="f4-mono">${esc(r.host || '-')}</td>
            <td><span class="f4-badge">${esc(r.category || '-')}</span></td>
            <td>${esc(r.visits ?? 0)}</td>
            <td>${esc(formatTrafficBytes(r.uplink))}</td>
            <td>${esc(formatTrafficBytes(r.downlink))}</td>
          </tr>`,
        )
        .join('');
    } else if (tab === 'ledger') {
      headHtml = `<tr>${LEDGER_USER_COLUMNS.map((c) => `<th>${esc(c.label)}</th>`).join('')}</tr>`;
      rowsHtml = pg.items
        .map(
          (r) => `<tr>
            <td class="f4-mono">${esc(r.date || '-')}</td>
            <td class="f4-mono">#${esc(r.server_id ?? '-')}</td>
            <td><strong>${esc(r.username || '-')}</strong></td>
            <td>${esc(formatTrafficBytes(r.uplink))}</td>
            <td>${esc(formatTrafficBytes(r.downlink))}</td>
            <td>${esc(formatTrafficBytes((r.uplink || 0) + (r.downlink || 0)))}</td>
          </tr>`,
        )
        .join('');
    } else if (tab === 'peaks') {
      headHtml = '<tr><th>用户</th><th>服务器ID</th><th>节点ID</th><th>时段</th><th>峰值上行</th><th>峰值下行</th><th>时间</th></tr>';
      rowsHtml = pg.items
        .map(
          (r) => `<tr>
            <td><strong>${esc(r.username)}</strong></td><td>#${r.server_id}</td><td>#${r.node_id}</td>
            <td class="f4-mono">${esc(r.bucket)}</td><td>${esc(formatTrafficBytes(r.peak_up))}/s</td>
            <td>${esc(formatTrafficBytes(r.peak_down))}/s</td><td class="f4-mono">${esc(r.peak_at)}</td>
          </tr>`,
        )
        .join('');
    } else if (tab === 'forward') {
      headHtml = '<tr><th>链ID</th><th>服务器ID</th><th>日期</th><th>上行</th><th>下行</th><th>更新时间</th></tr>';
      rowsHtml = pg.items
        .map(
          (r) => `<tr>
            <td>#${r.chain_id}</td><td>#${r.server_id}</td><td class="f4-mono">${esc(r.date)}</td>
            <td>${esc(formatTrafficBytes(r.bytes_up))}</td><td>${esc(formatTrafficBytes(r.bytes_down))}</td>
            <td class="f4-mono">${esc(r.updated_at)}</td>
          </tr>`,
        )
        .join('');
    } else if (tab === 'server_detail') {
      headHtml = '<tr><th>服务器ID</th><th>日期</th><th>上行</th><th>下行</th><th>合计</th></tr>';
      rowsHtml = pg.items
        .map(
          (r) => `<tr>
            <td>#${r.server_id}</td><td class="f4-mono">${esc(r.date)}</td>
            <td>${esc(formatTrafficBytes(r.uplink))}</td><td>${esc(formatTrafficBytes(r.downlink))}</td>
            <td>${esc(formatTrafficBytes((r.uplink || 0) + (r.downlink || 0)))}</td>
          </tr>`,
        )
        .join('');
    } else if (tab === 'unattributed') {
      headHtml = '<tr><th>服务器ID</th><th>Email</th><th>日期</th><th>上行</th><th>下行</th></tr>';
      rowsHtml = pg.items
        .map(
          (r) => `<tr>
            <td>#${r.server_id}</td><td class="f4-mono">${esc(r.email)}</td><td class="f4-mono">${esc(r.date)}</td>
            <td>${esc(formatTrafficBytes(r.uplink))}</td><td>${esc(formatTrafficBytes(r.downlink))}</td>
          </tr>`,
        )
        .join('');
    } else if (tab === 'user_ips') {
      headHtml = '<tr><th>用户</th><th>服务器ID</th><th>节点ID</th><th>IP</th><th>命中</th><th>最近活跃</th></tr>';
      rowsHtml = pg.items
        .map(
          (r) => `<tr>
            <td><strong>${esc(r.username)}</strong></td><td>#${r.server_id}</td><td>#${r.node_id}</td>
            <td class="f4-mono">${esc(r.ip)}</td><td>${r.hits ?? 0}</td><td class="f4-mono">${esc(r.last_seen)}</td>
          </tr>`,
        )
        .join('');
    }

    bodyEl.innerHTML = `
      <div class="f4-table-wrap">
        <table class="f4-table">
          <thead>${headHtml}</thead>
          <tbody>${rowsHtml}</tbody>
        </table>
      </div>
      <div class="f4-pagination">
        <span>共 ${pg.total} 条 · 第 ${pg.page} / ${pg.totalPages} 页</span>
        <div class="f4-toolbar">
          <button class="f4-btn f4-btn-sm" data-page="prev" ${pg.hasPrev ? '' : 'disabled'}>上一页</button>
          <button class="f4-btn f4-btn-sm" data-page="next" ${pg.hasNext ? '' : 'disabled'}>下一页</button>
        </div>
      </div>
    `;
  }

  function buildLedgerQuery() {
    const params = [];
    if (state.filterUsername) params.push(`username=${encodeURIComponent(state.filterUsername)}`);
    if (state.filterFrom) params.push(`from=${encodeURIComponent(state.filterFrom)}`);
    if (state.filterTo) params.push(`to=${encodeURIComponent(state.filterTo)}`);
    return params.join('&');
  }

  async function loadData() {
    state.loading = true;
    setError('');
    renderTable();
    try {
      const q = buildLedgerQuery();
      const qOpts = q ? { q } : {};
      const [aOv, aActive, lOv, lUsers, peaksRes, fwdRes, chainsRes, srvRes, unattrRes, ipsRes, qRes] =
        await Promise.all([
          callAdmin('a76d5782a91b051f', {}),
          callAdmin('3cb1642f8b9f3d4d', {}),
          callAdmin('f77d3daba209f03d', {}),
          callAdmin('d5d8341eb344fcb9', null, qOpts),
          callAdmin('2609cecc3a4133f0', null, qOpts).catch(() => ({ rows: [] })),
          callAdmin('2b503193ca2622ee', null, qOpts).catch(() => ({ rows: [] })),
          callAdmin('e64cf20db3fff173', null, qOpts).catch(() => ({ chains: [] })),
          callAdmin('3504c21794deb8e2', null, qOpts).catch(() => ({ rows: [] })),
          callAdmin('51c86e1bf8ca6dbb', null, qOpts).catch(() => ({ rows: [] })),
          callAdmin('c1c76e89d3cd02df', null, qOpts).catch(() => ({ rows: [] })),
          callAdmin('e88d7d63220cb480', null, qOpts).catch(() => ({})),
        ]);
      state.auditOverview = aOv;
      state.auditRows = Array.isArray(aActive?.items) ? aActive.items : [];
      state.ledgerOverview = lOv;
      state.ledgerRows = Array.isArray(lUsers?.rows) ? lUsers.rows : [];
      state.peaksRows = Array.isArray(peaksRes?.rows) ? peaksRes.rows : Array.isArray(peaksRes?.items) ? peaksRes.items : [];
      state.forwardRows = Array.isArray(fwdRes?.rows) ? fwdRes.rows : Array.isArray(fwdRes?.items) ? fwdRes.items : [];
      state.chainRows = Array.isArray(chainsRes?.chains) ? chainsRes.chains : Array.isArray(chainsRes?.rows) ? chainsRes.rows : [];
      state.serverDetailRows = Array.isArray(srvRes?.rows) ? srvRes.rows : Array.isArray(srvRes?.items) ? srvRes.items : [];
      state.unattributedRows = Array.isArray(unattrRes?.rows) ? unattrRes.rows : Array.isArray(unattrRes?.items) ? unattrRes.items : [];
      state.userIpRows = Array.isArray(ipsRes?.rows) ? ipsRes.rows : Array.isArray(ipsRes?.items) ? ipsRes.items : [];
      state.querySummary = qRes || {};
    } catch (err) {
      handleRpcError(err, setError);
    } finally {
      state.loading = false;
      renderTable();
    }
  }

  async function openAuditConfigModal() {
    const cfgRes = await callAdmin('bbe5f6e86ed427bd', {}).catch(() => ({ enabled: false, config: {} }));
    const cfg = cfgRes?.config || {};
    const backdrop = document.createElement('div');
    backdrop.className = 'f4-modal-backdrop';
    backdrop.innerHTML = `
      <form class="f4-modal">
        <div class="f4-modal-hd">
          <span>流量审计保留与服务器配置</span>
          <button type="button" class="f4-btn f4-btn-sm" data-close>关闭</button>
        </div>
        <div class="f4-modal-bd">
          <div class="f4-field">
            <label>保留天数 (retention_days)</label>
            <input class="f4-input" name="retention_days" type="number" min="1" value="${esc(cfg.retention_days || 30)}" />
          </div>
          <div class="f4-field">
            <label>启用审计服务器 ID 列表（逗号分隔）</label>
            <input class="f4-input" name="enabled_servers" value="${esc(Array.isArray(cfg.enabled_servers) ? cfg.enabled_servers.join(', ') : '')}" placeholder="例如 1, 2" />
          </div>
          <label class="f4-checkbox">
            <input type="checkbox" name="purge_disabled" ${cfg.purge_disabled ? 'checked' : ''} />
            停用服务器自动清理历史审计数据
          </label>
        </div>
        <div class="f4-modal-ft">
          <button type="button" class="f4-btn" data-close>取消</button>
          <button type="submit" class="f4-btn f4-btn-primary">保存</button>
        </div>
      </form>
    `;
    document.body.appendChild(backdrop);
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => backdrop.remove()));
    backdrop.querySelector('form').addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(e.currentTarget);
      const enabled_servers = String(fd.get('enabled_servers') || '')
        .split(/[,\s]+/)
        .map((s) => Number(s.trim()))
        .filter((n) => Number.isInteger(n) && n > 0);
      await callAdmin('462661fc2a3ff557', {
        retention_days: Number(fd.get('retention_days') || 30),
        enabled_servers,
        purge_disabled: Boolean(fd.get('purge_disabled')),
      });
      showToast('审计配置已保存');
      backdrop.remove();
    });
  }

  container.querySelectorAll('.f4-tab').forEach((tabBtn) => {
    tabBtn.addEventListener('click', () => {
      container.querySelectorAll('.f4-tab').forEach((b) => b.classList.remove('is-active'));
      tabBtn.classList.add('is-active');
      state.tab = tabBtn.getAttribute('data-tab') || 'audit';
      renderTable();
    });
  });

  container.querySelector('[data-f4-audit-cfg]').addEventListener('click', openAuditConfigModal);
  container.querySelector('[data-f4-refresh]').addEventListener('click', () => {
    state.filterUsername = container.querySelector('[data-f4-user]').value.trim();
    state.filterFrom = container.querySelector('[data-f4-from]').value.trim();
    state.filterTo = container.querySelector('[data-f4-to]').value.trim();
    state.pageByTab = {};
    loadData();
  });

  toggleBtn.addEventListener('click', async () => {
    const next = !(state.auditOverview?.enabled);
    toggleBtn.disabled = true;
    toggleBtn.textContent = '处理中…';
    try {
      await callAdmin('e0705a5fb8105eae', { enabled: next });
      showToast('已保存');
      await loadData();
    } catch (err) {
      handleRpcError(err, setError);
    } finally {
      toggleBtn.disabled = false;
    }
  });

  bodyEl.addEventListener('click', (e) => {
    const btn = e.target.closest('button[data-page]');
    if (!btn) return;
    const dir = btn.getAttribute('data-page');
    state.pageByTab[state.tab] = (state.pageByTab[state.tab] || 1) + (dir === 'next' ? 1 : -1);
    renderTable();
  });

  loadData();
}

export const Page = { title: '流量审计与台账', render };
export default render;
