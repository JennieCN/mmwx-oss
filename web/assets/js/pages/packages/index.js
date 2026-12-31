/**
 * F4 套餐管理页 (web/assets/js/pages/packages/index.js)
 *
 * 已接 op (scope: 'admin'):
 * - 25fbdb45e139b359: 套餐列表 (handleListPackages -> { packages })
 * - 0c1c68f1468c5a15: 套餐详情 (handleGetPackageDetail -> { package, nodes })
 * - 43fefbe6737f2b43: 新建套餐 (handleCreatePackage -> { id, success })
 * - 9b9530c8dc1ccf0f: 编辑/保存套餐 (handleSavePackage -> { id, success })
 * - e0b1a5c511b33dd2: 删除套餐 (handleDeletePackage -> { id, deleted })
 * - 057f10d97c00c4bc: 分配套餐给用户 (handleAssignPackage)
 * - 93aaa530540bdee8: 查看套餐分配记录 (handleListAssignments)
 * - 5607942d8219cf5f: 解绑用户套餐 (handleUnassignPackage)
 *
 * 未接 op: 无（packages / share-packages / tg-bot-invites 域已全量接入）
 *
 * 新增已接 op (scope: 'admin'):
 * - fbde858f09a017a9: 套餐排序 (handleReorderPackages)
 * - c6a25877eaa0cf80: 克隆套餐 (handlePackageClone)
 * - d16f662a4924b7dd: 批量/快速分配套餐 (handleAssignPackage)
 * - 072c610a3373e6cc: 更新分配记录 (handleUpdateAssignment)
 * - e92dd21646045cc6: 解绑用户套餐 (handleUnassignPackage)
 * - dd54fd142afb6c1c: 分享套餐列表 (handleListSharePackages)
 * - 080a03c35965fc54: 新建分享套餐 (handleCreateSharePackage)
 * - abac20895810e4a0: 编辑分享套餐 (handleUpdateSharePackage)
 * - 0909c77c386c322f: 删除分享套餐 (handleDeleteSharePackage)
 * - 623213b66bfb7127: 分享套餐分配列表 (handleListSharePackageAssignments)
 * - c34cf6646d8dcc0c: 新建分享套餐分配 (handleCreateSharePackageAssignment)
 * - 6b5473d581be78b1: 重置分享套餐分配 (handleResetSharePackageAssignment)
 * - 5163487445ae0d06: 吊销分享套餐分配 (handleRevokeSharePackageAssignment)
 * - 1906d5ec33cd975b: 延长分享分配天数 (handleShareAssignmentExtendDays)
 * - 2359b66df9393df6: 分享分配详情 (handleShareAssignmentDetail)
 * - d5205672068f15be: 更新分享分配标签 (handleShareAssignmentUpdateLabel)
 * - 2ca3ca7d8496f8c3: TG Bot 邀请码列表 (handleListTgBotInvites)
 * - 1d9d918780b0dbbf: 创建 TG Bot 邀请码 (handleCreateTgBotInvite)
 * - 9cef9bf6c5747d8d: 快速生成 TG Bot 邀请码 (handlePostCreateQuickTGInvite)
 */

export const PACKAGE_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: '套餐名称' },
  { key: 'traffic_limit_bytes', label: '流量上限' },
  { key: 'cycle_days', label: '周期' },
  { key: 'speed_limit_mbps', label: '限速(Mbps)' },
  { key: 'device_limit', label: '设备数' },
  { key: 'traffic_mode', label: '计费模式' },
  { key: 'short_code', label: '短码' },
];

export function formatTrafficLimit(bytes) {
  const n = Number(bytes || 0);
  if (n <= 0) return '不限';
  const gb = n / (1024 * 1024 * 1024);
  if (gb >= 1) return `${gb % 1 === 0 ? gb.toFixed(0) : gb.toFixed(2)} GB`;
  const mb = n / (1024 * 1024);
  return `${mb.toFixed(0)} MB`;
}

export function formatCycleLabel(pkg) {
  if (pkg?.is_permanent) return '永久有效';
  const days = Number(pkg?.cycle_days || 30);
  return `${days} 天`;
}

export const SHARE_PACKAGE_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: '分享套餐名称' },
  { key: 'quota_bytes', label: '配额' },
  { key: 'cycle_days', label: '周期' },
  { key: 'reset_mode', label: '重置方式' },
  { key: 'direction', label: '计费方向' },
];

export function parsePackageIdsInput(raw) {
  return String(raw || '')
    .split(/[\r\n,\s]+/)
    .map((s) => Number(s.trim()))
    .filter((n) => Number.isInteger(n) && n > 0);
}

export function confirmDeletePackageText(name) {
  return `确认删除套餐「${name}」吗？删除后将无法恢复。`;
}

export function filterPackages(packages, keyword) {
  const kw = String(keyword || '').trim().toLowerCase();
  if (!kw) return packages;
  return packages.filter((p) =>
    [p.name, p.description, p.short_code].some((v) =>
      String(v || '').toLowerCase().includes(kw),
    ),
  );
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
      console.error('[F4 packages] 401 unauthorized:', msg);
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
    packages: [],
    sharePackages: [],
    tgInvites: [],
    keyword: '',
    loading: true,
    error: '',
  };

  container.innerHTML = `
    <div class="f4-page">
      <div class="f4-header">
        <div>
          <h2 class="f4-title">套餐管理</h2>
          <p class="f4-subtitle">MMWX OSS 控制台 · 流量套餐配置、分享套餐与邀请码</p>
        </div>
        <div class="f4-toolbar">
          <input class="f4-input" type="search" placeholder="搜索套餐名称 / 短码" data-f4-search />
          <button class="f4-btn" type="button" data-f4-reorder>排序</button>
          <button class="f4-btn" type="button" data-f4-refresh>刷新</button>
          <button class="f4-btn f4-btn-primary" type="button" data-f4-create>+ 新建套餐</button>
        </div>
      </div>
      <div class="f4-error" data-f4-error style="display:none"></div>
      <div class="f4-card" data-f4-body></div>
      <div class="f4-card" style="margin-top:16px">
        <div class="f4-header" style="margin-bottom:10px">
          <h3 class="f4-title" style="font-size:16px">分享套餐 (Share Packages)</h3>
          <div class="f4-toolbar">
            <button class="f4-btn f4-btn-sm" type="button" data-f4-share-refresh>刷新分享套餐</button>
            <button class="f4-btn f4-btn-sm f4-btn-primary" type="button" data-f4-share-create>+ 新建分享套餐</button>
          </div>
        </div>
        <div data-f4-share-body><div class="f4-empty">加载中…</div></div>
      </div>
      <div class="f4-card" style="margin-top:16px">
        <div class="f4-header" style="margin-bottom:10px">
          <h3 class="f4-title" style="font-size:16px">TG Bot 邀请码</h3>
          <div class="f4-toolbar">
            <button class="f4-btn f4-btn-sm" type="button" data-f4-tg-refresh>刷新邀请码</button>
            <button class="f4-btn f4-btn-sm" type="button" data-f4-tg-quick>快速生成</button>
            <button class="f4-btn f4-btn-sm f4-btn-primary" type="button" data-f4-tg-create>+ 新建邀请码</button>
          </div>
        </div>
        <div data-f4-tg-body><div class="f4-empty">加载中…</div></div>
      </div>
    </div>
  `;

  const errEl = container.querySelector('[data-f4-error]');
  const bodyEl = container.querySelector('[data-f4-body]');
  const shareBodyEl = container.querySelector('[data-f4-share-body]');
  const tgBodyEl = container.querySelector('[data-f4-tg-body]');
  const searchEl = container.querySelector('[data-f4-search]');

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

  function renderTable() {
    if (state.loading) {
      bodyEl.innerHTML = `
        <div class="f4-skeleton">
          <div class="f4-skeleton-bar" style="width:90%"></div>
          <div class="f4-skeleton-bar" style="width:82%"></div>
          <div class="f4-skeleton-bar" style="width:76%"></div>
        </div>
      `;
      return;
    }

    const list = filterPackages(state.packages, state.keyword);
    if (!list.length) {
      bodyEl.innerHTML = '<div class="f4-empty">暂无数据</div>';
      return;
    }

    bodyEl.innerHTML = `
      <div class="f4-table-wrap">
        <table class="f4-table">
          <thead>
            <tr>
              ${PACKAGE_COLUMNS.map((c) => `<th>${esc(c.label)}</th>`).join('')}
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            ${list
              .map(
                (p) => `
              <tr data-pkg-id="${esc(p.id)}">
                <td class="f4-mono">#${esc(p.id)}</td>
                <td>
                  <strong>${esc(p.name)}</strong>
                  ${p.description ? `<div class="f4-subtitle">${esc(p.description)}</div>` : ''}
                </td>
                <td>${esc(formatTrafficLimit(p.traffic_limit_bytes))}</td>
                <td>${esc(formatCycleLabel(p))}</td>
                <td>${Number(p.speed_limit_mbps || 0) > 0 ? esc(p.speed_limit_mbps) : '不限'}</td>
                <td>${Number(p.device_limit || 0) > 0 ? esc(p.device_limit) : '不限'}</td>
                <td><span class="f4-badge">${esc(p.traffic_mode === 'both' ? '双向' : '单向')}</span></td>
                <td class="f4-mono">${esc(p.short_code || '-')}</td>
                <td>
                  <div class="f4-actions">
                    <button class="f4-btn f4-btn-sm" data-act="edit">编辑</button>
                    <button class="f4-btn f4-btn-sm" data-act="clone">克隆</button>
                    <button class="f4-btn f4-btn-sm" data-act="assign">分配</button>
                    <button class="f4-btn f4-btn-sm f4-btn-danger" data-act="del">删除</button>
                  </div>
                </td>
              </tr>
            `,
              )
              .join('')}
          </tbody>
        </table>
      </div>
    `;
  }

  async function loadPackages() {
    state.loading = true;
    setError('');
    renderTable();
    try {
      const [data, shareData, tgData] = await Promise.all([
        callAdmin('25fbdb45e139b359', {}),
        callAdmin('dd54fd142afb6c1c', {}).catch(() => null),
        callAdmin('2ca3ca7d8496f8c3', {}).catch(() => null),
      ]);
      state.packages = Array.isArray(data?.packages) ? data.packages : [];
      state.sharePackages = Array.isArray(shareData?.share_packages) ? shareData.share_packages : [];
      state.tgInvites = Array.isArray(tgData?.invites)
        ? tgData.invites
        : Array.isArray(tgData?.items)
          ? tgData.items
          : [];
    } catch (err) {
      handleRpcError(err, setError);
    } finally {
      state.loading = false;
      renderTable();
      renderSharePackages();
      renderTgInvites();
    }
  }

  function renderSharePackages() {
    if (!state.sharePackages.length) {
      shareBodyEl.innerHTML = '<div class="f4-empty">暂无分享套餐</div>';
      return;
    }
    shareBodyEl.innerHTML = `
      <div class="f4-table-wrap">
        <table class="f4-table">
          <thead>
            <tr>
              ${SHARE_PACKAGE_COLUMNS.map((c) => `<th>${esc(c.label)}</th>`).join('')}
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            ${state.sharePackages
              .map(
                (sp) => `
              <tr data-share-id="${esc(sp.id)}">
                <td class="f4-mono">#${esc(sp.id)}</td>
                <td><strong>${esc(sp.name)}</strong></td>
                <td>${esc(formatTrafficLimit(sp.quota_bytes))}</td>
                <td>${esc(sp.cycle_days || 30)} 天</td>
                <td>${esc(sp.reset_mode || 'monthly')}</td>
                <td>${esc(sp.direction || 'both')}</td>
                <td>
                  <div class="f4-actions">
                    <button class="f4-btn f4-btn-sm" data-sact="edit">编辑</button>
                    <button class="f4-btn f4-btn-sm" data-sact="assigns">分配管理</button>
                    <button class="f4-btn f4-btn-sm f4-btn-danger" data-sact="del">删除</button>
                  </div>
                </td>
              </tr>`,
              )
              .join('')}
          </tbody>
        </table>
      </div>`;
  }

  function renderTgInvites() {
    if (!state.tgInvites.length) {
      tgBodyEl.innerHTML = '<div class="f4-empty">暂无 TG Bot 邀请码</div>';
      return;
    }
    tgBodyEl.innerHTML = `
      <div class="f4-table-wrap">
        <table class="f4-table">
          <thead>
            <tr><th>邀请码</th><th>类型</th><th>绑定用户</th><th>套餐ID</th><th>已用/上限</th><th>备注</th><th>创建时间</th></tr>
          </thead>
          <tbody>
            ${state.tgInvites
              .map(
                (inv) => `
              <tr>
                <td class="f4-mono"><strong>${esc(inv.code)}</strong></td>
                <td>${esc(inv.kind || 'new')}</td>
                <td>${esc(inv.bind_username || '-')}</td>
                <td>${inv.package_id || '-'}</td>
                <td>${inv.used_count ?? 0} / ${inv.max_uses ?? 1}</td>
                <td>${esc(inv.remark || '-')}</td>
                <td class="f4-mono">${esc(inv.created_at || '-')}</td>
              </tr>`,
              )
              .join('')}
          </tbody>
        </table>
      </div>`;
  }

  function openModal(title, bodyHtml, onSubmit, submitLabel = '保存') {
    const backdrop = document.createElement('div');
    backdrop.className = 'f4-modal-backdrop';
    backdrop.innerHTML = `
      <form class="f4-modal">
        <div class="f4-modal-hd">
          <span>${esc(title)}</span>
          <button type="button" class="f4-btn f4-btn-sm" data-close>关闭</button>
        </div>
        <div class="f4-modal-bd">
          <div class="f4-error" data-modal-err style="display:none"></div>
          ${bodyHtml}
        </div>
        <div class="f4-modal-ft">
          <button type="button" class="f4-btn" data-close>取消</button>
          <button type="submit" class="f4-btn f4-btn-primary" data-submit>${esc(submitLabel)}</button>
        </div>
      </form>
    `;
    document.body.appendChild(backdrop);

    const form = backdrop.querySelector('form');
    const modalErr = backdrop.querySelector('[data-modal-err]');
    const submitBtn = backdrop.querySelector('[data-submit]');

    backdrop.querySelectorAll('[data-close]').forEach((b) =>
      b.addEventListener('click', () => backdrop.remove()),
    );

    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      modalErr.style.display = 'none';
      submitBtn.disabled = true;
      const orig = submitBtn.textContent;
      submitBtn.textContent = '处理中…';
      try {
        await onSubmit(form, () => backdrop.remove(), modalErr);
      } catch (err) {
        modalErr.textContent = err?.message || '操作失败';
        modalErr.style.display = 'block';
      } finally {
        submitBtn.disabled = false;
        submitBtn.textContent = orig;
      }
    });
    return backdrop;
  }

  function openPackageForm(existing = null) {
    const isEdit = Boolean(existing);
    const defaultGB = existing?.traffic_limit_bytes
      ? Number(existing.traffic_limit_bytes) / (1024 * 1024 * 1024)
      : 100;

    openModal(
      isEdit ? `编辑套餐：${existing.name}` : '新建套餐',
      `
        <div class="f4-field">
          <label>套餐名称 *</label>
          <input class="f4-input" name="name" value="${esc(existing?.name || '')}" required />
        </div>
        <div class="f4-field">
          <label>描述</label>
          <input class="f4-input" name="description" value="${esc(existing?.description || '')}" />
        </div>
        <div class="f4-field-row">
          <div class="f4-field">
            <label>流量上限 (GB，0 为不限)</label>
            <input class="f4-input" name="traffic_gb" type="number" step="0.1" value="${esc(defaultGB)}" />
          </div>
          <div class="f4-field">
            <label>周期天数</label>
            <input class="f4-input" name="cycle_days" type="number" min="1" value="${esc(existing?.cycle_days || 30)}" />
          </div>
        </div>
        <div class="f4-field-row">
          <div class="f4-field">
            <label>限速 (Mbps，0 为不限)</label>
            <input class="f4-input" name="speed_limit_mbps" type="number" step="1" value="${esc(existing?.speed_limit_mbps || 0)}" />
          </div>
          <div class="f4-field">
            <label>设备数上限 (0 为不限)</label>
            <input class="f4-input" name="device_limit" type="number" step="1" value="${esc(existing?.device_limit || 0)}" />
          </div>
        </div>
        <div class="f4-field-row">
          <div class="f4-field">
            <label>计费模式</label>
            <select class="f4-select" name="traffic_mode">
              <option value="oneway" ${existing?.traffic_mode !== 'both' ? 'selected' : ''}>单向 (oneway)</option>
              <option value="both" ${existing?.traffic_mode === 'both' ? 'selected' : ''}>双向 (both)</option>
            </select>
          </div>
          <div class="f4-field">
            <label>短码</label>
            <input class="f4-input" name="short_code" value="${esc(existing?.short_code || '')}" />
          </div>
        </div>
        <div class="f4-field-row">
          <label class="f4-checkbox">
            <input type="checkbox" name="is_reset" ${existing?.is_reset !== false ? 'checked' : ''} />
            按月/周期重置流量
          </label>
          <label class="f4-checkbox">
            <input type="checkbox" name="is_permanent" ${existing?.is_permanent ? 'checked' : ''} />
            永久有效
          </label>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const gb = Number(fd.get('traffic_gb') || 0);
        const payload = {
          name: String(fd.get('name') || '').trim(),
          description: String(fd.get('description') || '').trim(),
          traffic_limit_bytes: gb > 0 ? Math.round(gb * 1024 * 1024 * 1024) : 0,
          cycle_days: Number(fd.get('cycle_days') || 30),
          speed_limit_mbps: Number(fd.get('speed_limit_mbps') || 0),
          device_limit: Number(fd.get('device_limit') || 0),
          traffic_mode: String(fd.get('traffic_mode') || 'oneway'),
          short_code: String(fd.get('short_code') || '').trim(),
          is_reset: Boolean(fd.get('is_reset')),
          is_permanent: Boolean(fd.get('is_permanent')),
          nodes: existing?.nodes || [],
        };
        if (isEdit) {
          payload.id = existing.id;
          // 保留套餐中未在基础表单展示的高级配置字段，避免全量 UPDATE 覆盖清零
          if (existing?.reset_day != null) payload.reset_day = existing.reset_day;
          if (existing?.reset_day_mode != null) payload.reset_day_mode = existing.reset_day_mode;
          if (existing?.ip_limit != null) payload.ip_limit = existing.ip_limit;
          if (existing?.ip_over_limit_action != null) payload.ip_over_limit_action = existing.ip_over_limit_action;
          if (existing?.sort_order != null) payload.sort_order = existing.sort_order;
          if (existing?.node_multipliers != null) payload.node_multipliers = existing.node_multipliers;
          if (existing?.node_name_overrides != null) payload.node_name_overrides = existing.node_name_overrides;
          if (existing?.node_name_override_enabled != null) {
            payload.node_name_override_enabled = Boolean(existing.node_name_override_enabled);
          }
          await callAdmin('9b9530c8dc1ccf0f', payload);
        } else {
          await callAdmin('43fefbe6737f2b43', payload);
        }
        showToast('已保存');
        close();
        await loadPackages();
      },
    );
  }

  async function openAssignModal(pkg) {
    let list = [];
    try {
      const data = await callAdmin('93aaa530540bdee8', {});
      list = (Array.isArray(data?.assignments) ? data.assignments : []).filter(
        (a) => Number(a.package_id) === Number(pkg.id),
      );
    } catch (err) {
      handleRpcError(err, setError);
    }

    const backdrop = openModal(
      `分配套餐：${pkg.name}`,
      `
        <div class="f4-field">
          <label>目标用户名 *</label>
          <input class="f4-input" name="username" placeholder="输入已存在用户名" required />
        </div>
        <div class="f4-field">
          <label>当前已分配记录 (${list.length})</label>
          <div class="f4-codebox">${
            list.length
              ? list
                  .map(
                    (a) =>
                      `#${a.id} ${esc(a.username)} (${esc(a.status)}) [短码:${esc(a.short_code || '-')}]`,
                  )
                  .join('\n')
              : '暂无分配记录'
          }</div>
        </div>
        <div class="f4-field">
          <label>快速更新或解绑分配 ID（可选）</label>
          <div class="f4-field-row">
            <input class="f4-input" name="edit_assignment_id" type="number" placeholder="记录 ID（更新状态/到期日）" />
            <select class="f4-select" name="edit_status">
              <option value="">状态不变</option>
              <option value="active">active</option>
              <option value="suspended">suspended</option>
            </select>
          </div>
          <div class="f4-field-row" style="margin-top:6px">
            <input class="f4-input" name="edit_end_date" type="date" placeholder="新到期日" />
            <input class="f4-input" name="unassign_id" type="number" placeholder="解绑记录 ID（留空则不解绑）" />
          </div>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const unassignId = Number(fd.get('unassign_id') || 0);
        const editId = Number(fd.get('edit_assignment_id') || 0);
        if (unassignId > 0) {
          await callAdmin('e92dd21646045cc6', { id: unassignId });
          showToast('已解绑');
        } else if (editId > 0) {
          await callAdmin('072c610a3373e6cc', {
            id: editId,
            status: String(fd.get('edit_status') || '').trim(),
            package_end_date: String(fd.get('edit_end_date') || '').trim(),
          });
          showToast('分配记录已更新');
        } else {
          await callAdmin('d16f662a4924b7dd', {
            username: String(fd.get('username') || '').trim(),
            package_id: pkg.id,
          });
          showToast('已分配');
        }
        close();
      },
      '提交',
    );

    const unassignInput = backdrop.querySelector('input[name="unassign_id"]');
    const editInput = backdrop.querySelector('input[name="edit_assignment_id"]');
    const userInput = backdrop.querySelector('input[name="username"]');
    const syncRequired = () => {
      if (userInput) {
        userInput.required = !(unassignInput?.value.trim() || editInput?.value.trim());
      }
    };
    if (unassignInput) unassignInput.addEventListener('input', syncRequired);
    if (editInput) editInput.addEventListener('input', syncRequired);
  }

  function openReorderPackagesModal() {
    const current = state.packages.map((p) => p.id).join('\n');
    openModal(
      '套餐排序',
      `
        <div class="f4-field">
          <label>每行一个套餐 ID，按展示顺序排列 *</label>
          <textarea class="f4-textarea" name="ids" rows="8">${esc(current)}</textarea>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const ids = parsePackageIdsInput(fd.get('ids'));
        await callAdmin('fbde858f09a017a9', { ids });
        showToast('套餐排序已保存');
        close();
        await loadPackages();
      },
    );
  }

  function openSharePackageForm(existing = null) {
    const isEdit = Boolean(existing);
    const defaultGB = existing?.quota_bytes ? Number(existing.quota_bytes) / (1024 * 1024 * 1024) : 50;
    openModal(
      isEdit ? `编辑分享套餐：${existing.name}` : '新建分享套餐',
      `
        <div class="f4-field">
          <label>名称 *</label>
          <input class="f4-input" name="name" value="${esc(existing?.name || '')}" required />
        </div>
        <div class="f4-field">
          <label>描述</label>
          <input class="f4-input" name="description" value="${esc(existing?.description || '')}" />
        </div>
        <div class="f4-field-row">
          <div class="f4-field">
            <label>配额 (GB)</label>
            <input class="f4-input" name="quota_gb" type="number" step="0.1" value="${esc(defaultGB)}" />
          </div>
          <div class="f4-field">
            <label>周期天数</label>
            <input class="f4-input" name="cycle_days" type="number" min="1" value="${esc(existing?.cycle_days || 30)}" />
          </div>
        </div>
        <div class="f4-field-row">
          <div class="f4-field">
            <label>重置方式</label>
            <select class="f4-select" name="reset_mode">
              <option value="monthly" ${existing?.reset_mode === 'monthly' ? 'selected' : ''}>monthly</option>
              <option value="cycle" ${existing?.reset_mode === 'cycle' ? 'selected' : ''}>cycle</option>
              <option value="none" ${existing?.reset_mode === 'none' ? 'selected' : ''}>none</option>
            </select>
          </div>
          <div class="f4-field">
            <label>计费方向</label>
            <select class="f4-select" name="direction">
              <option value="both" ${existing?.direction === 'both' ? 'selected' : ''}>both</option>
              <option value="upload" ${existing?.direction === 'upload' ? 'selected' : ''}>upload</option>
              <option value="download" ${existing?.direction === 'download' ? 'selected' : ''}>download</option>
            </select>
          </div>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const gb = Number(fd.get('quota_gb') || 0);
        const payload = {
          name: String(fd.get('name') || '').trim(),
          description: String(fd.get('description') || '').trim(),
          quota_bytes: gb > 0 ? Math.round(gb * 1024 * 1024 * 1024) : 0,
          cycle_days: Number(fd.get('cycle_days') || 30),
          reset_mode: String(fd.get('reset_mode') || 'monthly'),
          direction: String(fd.get('direction') || 'both'),
        };
        if (isEdit) {
          payload.id = existing.id;
          await callAdmin('abac20895810e4a0', payload);
        } else {
          await callAdmin('080a03c35965fc54', payload);
        }
        showToast('分享套餐已保存');
        close();
        await loadPackages();
      },
    );
  }

  async function openShareAssignmentsModal(sp) {
    let items = [];
    try {
      const res = await callAdmin('623213b66bfb7127', null, { q: `package_id=${sp.id}` });
      items = Array.isArray(res?.assignments) ? res.assignments : [];
    } catch (err) {
      handleRpcError(err, setError);
    }
    const backdrop = openModal(
      `分享套餐分配：${sp.name}`,
      `
        <div class="f4-field">
          <label>已有分配 (${items.length})</label>
          <div class="f4-codebox">${
            items.length
              ? items
                  .map(
                    (a) =>
                      `#${a.id} ${esc(a.label || '-')} | 到期:${esc(a.expires_at || '不限')} | ${a.blocked ? '已阻断' : '正常'}`,
                  )
                  .join('\n')
              : '暂无分享分配'
          }</div>
        </div>
        <div class="f4-field-row">
          <div class="f4-field">
            <label>操作类型</label>
            <select class="f4-select" name="op_mode">
              <option value="create">新建分配</option>
              <option value="detail">查看详情 (按 ID)</option>
              <option value="label">修改标签 (按 ID)</option>
              <option value="extend">延长天数 (按 ID)</option>
              <option value="reset">重置用量 (按 ID)</option>
              <option value="revoke">吊销分配 (按 ID)</option>
            </select>
          </div>
          <div class="f4-field">
            <label>分配 ID (新建留空)</label>
            <input class="f4-input" name="assign_id" type="number" placeholder="例如 1" />
          </div>
        </div>
        <div class="f4-field-row">
          <div class="f4-field">
            <label>标签 (label)</label>
            <input class="f4-input" name="label" placeholder="例如 访客-01" />
          </div>
          <div class="f4-field">
            <label>天数 (days)</label>
            <input class="f4-input" name="days" type="number" value="7" />
          </div>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const mode = String(fd.get('op_mode') || 'create');
        const id = Number(fd.get('assign_id') || 0);
        const label = String(fd.get('label') || '').trim();
        const days = Number(fd.get('days') || 7);
        if (mode === 'create') {
          await callAdmin('c34cf6646d8dcc0c', { package_id: sp.id, label: label || `share-${Date.now()}` });
          showToast('已创建分享分配');
          close();
          return;
        }
        if (id <= 0) throw new Error('请输入分配 ID');
        if (mode === 'detail') {
          const d = await callAdmin('2359b66df9393df6', null, { q: `id=${id}` });
          showToast(`详情：#${d?.assignment?.id} ${d?.assignment?.label || ''}`);
          return;
        }
        if (mode === 'label') {
          await callAdmin('d5205672068f15be', { id, label });
          showToast('标签已更新');
        } else if (mode === 'extend') {
          await callAdmin('1906d5ec33cd975b', { id, days });
          showToast('已延长时间');
        } else if (mode === 'reset') {
          await callAdmin('6b5473d581be78b1', { id });
          showToast('已重置分享分配');
        } else if (mode === 'revoke') {
          await callAdmin('5163487445ae0d06', [id]);
          showToast('已吊销分享分配');
        }
        close();
      },
      '执行',
    );
    return backdrop;
  }

  function openCreateTgInviteModal() {
    openModal(
      '新建 TG Bot 邀请码',
      `
        <div class="f4-field-row">
          <div class="f4-field">
            <label>邀请码（留空自动生成）</label>
            <input class="f4-input" name="code" placeholder="例如 inv_demo" />
          </div>
          <div class="f4-field">
            <label>类型</label>
            <select class="f4-select" name="kind">
              <option value="new">new</option>
              <option value="bind">bind</option>
            </select>
          </div>
        </div>
        <div class="f4-field-row">
          <div class="f4-field">
            <label>关联套餐 ID（可选）</label>
            <input class="f4-input" name="package_id" type="number" />
          </div>
          <div class="f4-field">
            <label>最大使用次数</label>
            <input class="f4-input" name="max_uses" type="number" min="1" value="1" />
          </div>
        </div>
        <div class="f4-field">
          <label>备注</label>
          <input class="f4-input" name="remark" />
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const pkgRaw = String(fd.get('package_id') || '').trim();
        const res = await client.call('1d9d918780b0dbbf', {
          code: String(fd.get('code') || '').trim(),
          kind: String(fd.get('kind') || 'new'),
          package_id: pkgRaw ? Number(pkgRaw) : null,
          max_uses: Number(fd.get('max_uses') || 1),
          remark: String(fd.get('remark') || '').trim(),
        }, { scope: 'admin' });
        if (res.code !== 0 && !res.raw?.code) {
          throw new Error(res.msg || '创建邀请码失败');
        }
        showToast('邀请码已创建');
        close();
        await loadPackages();
      },
    );
  }

  searchEl.addEventListener('input', (e) => {
    state.keyword = e.target.value;
    renderTable();
  });
  container.querySelector('[data-f4-reorder]').addEventListener('click', openReorderPackagesModal);
  container.querySelector('[data-f4-refresh]').addEventListener('click', loadPackages);
  container.querySelector('[data-f4-create]').addEventListener('click', () => openPackageForm(null));
  container.querySelector('[data-f4-share-refresh]').addEventListener('click', loadPackages);
  container.querySelector('[data-f4-share-create]').addEventListener('click', () => openSharePackageForm(null));
  container.querySelector('[data-f4-tg-refresh]').addEventListener('click', loadPackages);
  container.querySelector('[data-f4-tg-create]').addEventListener('click', openCreateTgInviteModal);
  container.querySelector('[data-f4-tg-quick]').addEventListener('click', async () => {
    try {
      const res = await client.call('9cef9bf6c5747d8d', {}, { scope: 'admin' });
      const invCode = res?.raw?.code || (typeof res?.code === 'string' ? res.code : '');
      if (res.code !== 0 && !invCode) {
        throw new Error(res.msg || '生成邀请码失败');
      }
      showToast(`已生成邀请码：${invCode}`);
      await loadPackages();
    } catch (err) {
      handleRpcError(err, setError);
    }
  });

  shareBodyEl.addEventListener('click', async (e) => {
    const btn = e.target.closest('button[data-sact]');
    if (!btn) return;
    const tr = btn.closest('tr[data-share-id]');
    if (!tr) return;
    const id = Number(tr.getAttribute('data-share-id'));
    const sp = state.sharePackages.find((x) => Number(x.id) === id);
    if (!sp) return;
    const sact = btn.getAttribute('data-sact');
    if (sact === 'edit') return openSharePackageForm(sp);
    if (sact === 'assigns') return openShareAssignmentsModal(sp);
    if (sact === 'del') {
      if (typeof confirm === 'function' && !confirm(`确认删除分享套餐「${sp.name}」吗？`)) return;
      try {
        await callAdmin('0909c77c386c322f', null, { q: `id=${id}` });
        showToast('已删除分享套餐');
        await loadPackages();
      } catch (err) {
        handleRpcError(err, setError);
      }
    }
  });

  bodyEl.addEventListener('click', async (e) => {
    const btn = e.target.closest('button[data-act]');
    if (!btn) return;
    const tr = btn.closest('tr[data-pkg-id]');
    if (!tr) return;
    const pkgId = Number(tr.getAttribute('data-pkg-id'));
    const pkg = state.packages.find((p) => Number(p.id) === pkgId);
    if (!pkg) return;

    const act = btn.getAttribute('data-act');
    if (act === 'edit') {
      try {
        const detail = await callAdmin('0c1c68f1468c5a15', null, { p: [pkg.id], q: `id=${pkg.id}` });
        openPackageForm(detail?.package || pkg);
      } catch {
        openPackageForm(pkg);
      }
      return;
    }
    if (act === 'clone') {
      try {
        await callAdmin('c6a25877eaa0cf80', { package_id: pkg.id });
        showToast('套餐已克隆');
        await loadPackages();
      } catch (err) {
        handleRpcError(err, setError);
      }
      return;
    }
    if (act === 'assign') return openAssignModal(pkg);
    if (act === 'del') {
      if (typeof confirm === 'function' && !confirm(confirmDeletePackageText(pkg.name))) return;
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        await callAdmin('e0b1a5c511b33dd2', { id: pkg.id }, { p: [pkg.id], q: `id=${pkg.id}` });
        showToast('已删除');
        await loadPackages();
      } catch (err) {
        handleRpcError(err, setError);
      }
    }
  });

  loadPackages();
}

export const Page = { title: '套餐管理', render };
export default render;
