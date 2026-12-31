/**
 * F4 用户管理页 (web/assets/js/pages/users/index.js)
 *
 * 已接 op (scope: 'admin'，另有 3 个 scope: 'user' 标注如下):
 * - cfc61a9a14a7cbf8: 用户列表 (handleListUsers -> { users })
 * - 5bae3dc265c27a1c: 新建用户 (handleCreateUser)
 * - f6593aac184fe4b2: 编辑 / 启停用户 (handleUpdateUser)
 * - f9e137bedba0cd3d: 删除用户 (handleDeleteUser)
 * - ffd222f88dc9bdf6: 重置密码 (handleUpdateUserPassword)
 * - 7c2785a42d6715e7: 更新限速 / 设备 / IP 限制 (handleUpdateUserLimits)
 * - 5f3b38c43e7d48fe: 更新流量覆盖 (handleUpdateUserTrafficLimit)
 * - 250a0b5b20dc0177: 重置订阅链接 (handleAdminRotateUserLinks)
 * - 0f937b0bef3ee0a0: 设置用户短码 (handleAdminSetUserShortCode)
 * - 93aaa530540bdee8: 查询用户已分配套餐 (handleListAssignments)
 * - 134e1d71011eb2d2: 读取主控地址与权限参考 (handleGetMasterURL)
 * - ac3e7fc59a13ed1b: 用户排序 (handleReorderUsers)
 * - 259813bb8e61c3fd: 节点级限速/设备覆盖 (handleAdminSetUserNodeOverrides)
 * - 45e0773557963838: 单项限速覆盖 (handleAdminUserSpeedLimitOverride)
 * - d6cae0f480f81682: 单项流量覆盖 (handleAdminUserTrafficLimitOverride)
 * - 4b852fc9cbc060d6: 批量修复分配周期 (handleAdminBatchFixAssignments)
 * - e846289bfd422635: 周期修复列表 (handleAdminUsersCycleRepair)
 * - ccc3999bea39911d: 续期用户到期日 (handleAdminRenewUser)
 * - 1f8aded3fb76bef9: 查询用户子账号 (handleAdminUserSubaccounts)
 * - 3d2b63b7c353adac (scope: 'user'): 查询用户导入节点 (handleUserImportedNodes)
 * - f162d2482da47841: 向用户发送通知消息 (handleAdminUserSendMessage)
 * - 140074508658afce: 节点实时连接数 (handleAdminNodeConnections)
 * - 4e64659fd8bd9731: 用户峰值速度 (handleAdminUserSpeeds)
 * - 7d875b19e28b94a8: 用户连接 IP 记录 (handleAdminUserConnections)
 * - 4a4c2d9905013380 (scope: 'user'): 读取当前用户订阅 Token 与短码 (handleGetUserToken)
 * - a80fedb976e53deb (scope: 'user'): 更新当前用户自定义短码 (handleUpdateUserToken)
 *
 * 未接 op: 无（users 域已全量接入）
 */

export const USER_COLUMNS = [
  { key: 'username', label: '用户名' },
  { key: 'nickname', label: '昵称' },
  { key: 'email', label: '邮箱' },
  { key: 'role', label: '角色' },
  { key: 'is_active', label: '状态' },
  { key: 'traffic_limit_override', label: '流量覆盖' },
  { key: 'speed_limit_override', label: '限速(Mbps)' },
  { key: 'created_at', label: '创建时间' },
];

export function formatUserStatus(isActive) {
  return isActive ? '启用' : '停用';
}

export function formatUserRole(role) {
  return role === 'admin' ? '管理员' : '普通用户';
}

export function formatBytes(bytes) {
  if (bytes == null || Number.isNaN(Number(bytes))) return '不限';
  const n = Number(bytes);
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

export const USER_MONITOR_TABS = [
  { id: 'node_conns', label: '节点连接' },
  { id: 'user_speeds', label: '用户峰值速度' },
  { id: 'user_conns', label: '用户连接 IP' },
];

export function parseUserIdList(raw) {
  return String(raw || '')
    .split(/[,\s]+/)
    .map((s) => Number(s.trim()))
    .filter((n) => Number.isInteger(n) && n > 0);
}

export function parseJsonObjectInput(raw, fallback = {}) {
  const txt = String(raw || '').trim();
  if (!txt) return fallback;
  const parsed = JSON.parse(txt);
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
    throw new Error('请输入有效的 JSON 对象');
  }
  return parsed;
}

export function confirmDeleteUserText(username) {
  return `确认删除用户「${username}」吗？该操作不可恢复。`;
}

export function filterUsers(users, keyword) {
  const kw = String(keyword || '').trim().toLowerCase();
  if (!kw) return users;
  return users.filter((u) =>
    [u.username, u.nickname, u.email, u.remark].some((v) =>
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
      console.error('[F4 users] 401 unauthorized:', msg);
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
    users: [],
    keyword: '',
    loading: true,
    error: '',
    masterUrl: '',
    monitorTab: 'node_conns',
    monitorRows: [],
    monitorLoading: false,
  };

  container.innerHTML = `
    <div class="f4-page">
      <div class="f4-header">
        <div>
          <h2 class="f4-title">用户管理</h2>
          <p class="f4-subtitle" data-f4-master>MMWX OSS 控制台 · 用户账号、限额与订阅链接</p>
        </div>
        <div class="f4-toolbar">
          <input class="f4-input" type="search" placeholder="搜索用户名 / 昵称 / 邮箱" data-f4-search />
          <button class="f4-btn" type="button" data-f4-reorder>排序</button>
          <button class="f4-btn" type="button" data-f4-cycle-repair>周期修复</button>
          <button class="f4-btn" type="button" data-f4-my-token>我的 Token</button>
          <button class="f4-btn" type="button" data-f4-refresh>刷新</button>
          <button class="f4-btn f4-btn-primary" type="button" data-f4-create>+ 新建用户</button>
        </div>
      </div>
      <div class="f4-error" data-f4-error style="display:none"></div>
      <div class="f4-card" data-f4-body></div>
      <div class="f4-card" style="margin-top:16px">
        <div class="f4-header" style="margin-bottom:10px">
          <h3 class="f4-title" style="font-size:16px">实时连接与测速监控</h3>
          <button class="f4-btn f4-btn-sm" type="button" data-f4-monitor-load>加载监控数据</button>
        </div>
        <div class="f4-tabs" data-f4-monitor-tabs>
          ${USER_MONITOR_TABS.map(
            (t) =>
              `<button class="f4-tab ${t.id === state.monitorTab ? 'is-active' : ''}" type="button" data-mtab="${t.id}">${esc(t.label)}</button>`,
          ).join('')}
        </div>
        <div data-f4-monitor-body><div class="f4-empty">点击「加载监控数据」或切换标签查看</div></div>
      </div>
    </div>
  `;

  const errEl = container.querySelector('[data-f4-error]');
  const bodyEl = container.querySelector('[data-f4-body]');
  const searchEl = container.querySelector('[data-f4-search]');
  const masterEl = container.querySelector('[data-f4-master]');
  const monitorTabsEl = container.querySelector('[data-f4-monitor-tabs]');
  const monitorBodyEl = container.querySelector('[data-f4-monitor-body]');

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

  async function callUser(op, payload = null, opts = {}) {
    const res = await client.call(op, payload, { ...opts, scope: 'user' });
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
          <div class="f4-skeleton-bar" style="width:92%"></div>
          <div class="f4-skeleton-bar" style="width:85%"></div>
          <div class="f4-skeleton-bar" style="width:78%"></div>
        </div>
      `;
      return;
    }

    const list = filterUsers(state.users, state.keyword);
    if (!list.length) {
      bodyEl.innerHTML = '<div class="f4-empty">暂无数据</div>';
      return;
    }

    bodyEl.innerHTML = `
      <div class="f4-table-wrap">
        <table class="f4-table">
          <thead>
            <tr>
              ${USER_COLUMNS.map((c) => `<th>${esc(c.label)}</th>`).join('')}
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            ${list
              .map(
                (u) => `
              <tr data-user="${esc(u.username)}">
                <td><strong>${esc(u.username)}</strong></td>
                <td>${esc(u.nickname || '-')}</td>
                <td>${esc(u.email || '-')}</td>
                <td><span class="f4-badge ${u.role === 'admin' ? 'f4-badge-info' : ''}">${esc(formatUserRole(u.role))}</span></td>
                <td><span class="f4-badge ${u.is_active ? 'f4-badge-ok' : 'f4-badge-off'}">${esc(formatUserStatus(u.is_active))}</span></td>
                <td>${esc(formatBytes(u.traffic_limit_override))}</td>
                <td>${u.speed_limit_override != null ? esc(u.speed_limit_override) : '不限'}</td>
                <td class="f4-mono">${esc(u.created_at || '-')}</td>
                <td>
                  <div class="f4-actions">
                    <button class="f4-btn f4-btn-sm" data-act="edit">编辑</button>
                    <button class="f4-btn f4-btn-sm" data-act="limits">限额</button>
                    <button class="f4-btn f4-btn-sm" data-act="node-ov">节点覆盖</button>
                    <button class="f4-btn f4-btn-sm" data-act="renew">续期</button>
                    <button class="f4-btn f4-btn-sm" data-act="detail">子号/节点</button>
                    <button class="f4-btn f4-btn-sm" data-act="notify">通知</button>
                    <button class="f4-btn f4-btn-sm" data-act="toggle">${u.is_active ? '停用' : '启用'}</button>
                    <button class="f4-btn f4-btn-sm" data-act="passwd">改密</button>
                    <button class="f4-btn f4-btn-sm" data-act="uri">链接</button>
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

  async function loadUsers() {
    state.loading = true;
    setError('');
    renderTable();
    try {
      const [listData, masterData] = await Promise.all([
        callAdmin('cfc61a9a14a7cbf8', {}),
        callAdmin('134e1d71011eb2d2', {}).catch(() => null),
      ]);
      state.users = Array.isArray(listData?.users) ? listData.users : [];
      if (masterData?.master_url) {
        state.masterUrl = masterData.master_url;
        masterEl.textContent = `MMWX OSS 控制台 · 主控地址: ${state.masterUrl}`;
      }
    } catch (err) {
      handleRpcError(err, setError);
    } finally {
      state.loading = false;
      renderTable();
    }
  }

  function openModal(title, bodyHtml, onSubmit) {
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
          <button type="submit" class="f4-btn f4-btn-primary" data-submit>保存</button>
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
      const origText = submitBtn.textContent;
      submitBtn.textContent = '处理中…';
      try {
        await onSubmit(form, () => backdrop.remove());
      } catch (err) {
        modalErr.textContent = err?.message || '保存失败';
        modalErr.style.display = 'block';
      } finally {
        submitBtn.disabled = false;
        submitBtn.textContent = origText;
      }
    });
  }

  function openUserForm(existing = null) {
    const isEdit = Boolean(existing);
    openModal(
      isEdit ? `编辑用户：${existing.username}` : '新建用户',
      `
        <div class="f4-field">
          <label>用户名 *</label>
          <input class="f4-input" name="username" value="${esc(existing?.username || '')}" ${isEdit ? 'readonly' : 'required'} />
        </div>
        ${
          isEdit
            ? ''
            : `<div class="f4-field">
                 <label>初始密码 *</label>
                 <input class="f4-input" name="password" type="password" required />
               </div>`
        }
        <div class="f4-field-row">
          <div class="f4-field">
            <label>昵称</label>
            <input class="f4-input" name="nickname" value="${esc(existing?.nickname || '')}" />
          </div>
          <div class="f4-field">
            <label>邮箱</label>
            <input class="f4-input" name="email" type="email" value="${esc(existing?.email || '')}" />
          </div>
        </div>
        <div class="f4-field-row">
          <div class="f4-field">
            <label>角色</label>
            <select class="f4-select" name="role">
              <option value="user" ${existing?.role !== 'admin' ? 'selected' : ''}>普通用户</option>
              <option value="admin" ${existing?.role === 'admin' ? 'selected' : ''}>管理员</option>
            </select>
          </div>
          <div class="f4-field">
            <label>备注</label>
            <input class="f4-input" name="remark" value="${esc(existing?.remark || '')}" />
          </div>
        </div>
        ${
          isEdit
            ? `<div class="f4-field-row">
                 <div class="f4-field">
                   <label>流量覆盖 (GB，留空不改)</label>
                   <input class="f4-input" name="traffic_gb" type="number" step="0.1" placeholder="例如 100" />
                 </div>
                 <div class="f4-field">
                   <label>限速覆盖 (Mbps)</label>
                   <input class="f4-input" name="speed_mbps" type="number" step="1" value="${existing?.speed_limit_override ?? ''}" />
                 </div>
               </div>
               <div class="f4-field-row">
                 <div class="f4-field">
                   <label>设备数覆盖</label>
                   <input class="f4-input" name="device_limit" type="number" step="1" value="${existing?.device_limit_override ?? ''}" />
                 </div>
                 <div class="f4-field">
                   <label>IP 数覆盖</label>
                   <input class="f4-input" name="ip_limit" type="number" step="1" value="${existing?.ip_limit_override ?? ''}" />
                 </div>
               </div>`
            : ''
        }
      `,
      async (form, close) => {
        const fd = new FormData(form);
        if (!isEdit) {
          await callAdmin('5bae3dc265c27a1c', {
            username: String(fd.get('username') || '').trim(),
            password: String(fd.get('password') || ''),
            nickname: String(fd.get('nickname') || '').trim(),
            email: String(fd.get('email') || '').trim(),
            role: String(fd.get('role') || 'user'),
            remark: String(fd.get('remark') || '').trim(),
          });
        } else {
          const username = existing.username;
          await callAdmin('f6593aac184fe4b2', {
            username,
            nickname: String(fd.get('nickname') || '').trim(),
            email: String(fd.get('email') || '').trim(),
            role: String(fd.get('role') || 'user'),
            remark: String(fd.get('remark') || '').trim(),
          });
          const trafficGb = String(fd.get('traffic_gb') || '').trim();
          if (trafficGb !== '') {
            await callAdmin('5f3b38c43e7d48fe', {
              username,
              traffic_limit_override_gb: Number(trafficGb),
            });
          }
          const speed = String(fd.get('speed_mbps') || '').trim();
          const dev = String(fd.get('device_limit') || '').trim();
          const ip = String(fd.get('ip_limit') || '').trim();
          if (speed !== '' || dev !== '' || ip !== '') {
            await callAdmin('7c2785a42d6715e7', {
              username,
              speed_limit_override: speed === '' ? null : Number(speed),
              device_limit_override: dev === '' ? null : Number(dev),
              ip_limit_override: ip === '' ? null : Number(ip),
            });
          }
        }
        showToast('已保存');
        close();
        await loadUsers();
      },
    );
  }

  function openPasswordModal(username) {
    openModal(
      `重置密码：${username}`,
      `
        <div class="f4-field">
          <label>新密码 *</label>
          <input class="f4-input" name="new_password" type="password" required />
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        await callAdmin('ffd222f88dc9bdf6', {
          username,
          new_password: String(fd.get('new_password') || ''),
        });
        showToast('已保存');
        close();
      },
    );
  }

  async function openUriModal(username) {
    let assignments = [];
    try {
      const res = await callAdmin('93aaa530540bdee8', null, {
        q: `username=${encodeURIComponent(username)}`,
      });
      assignments = Array.isArray(res?.assignments) ? res.assignments : [];
    } catch (err) {
      handleRpcError(err, setError);
    }

    openModal(
      `订阅链接与短码：${username}`,
      `
        <div class="f4-field">
          <label>自定义用户短码（仅字母/数字/下划线）</label>
          <input class="f4-input" name="short_code" placeholder="例如 alice_01" />
        </div>
        <div class="f4-field">
          <label>已分配套餐 (${assignments.length})</label>
          <div class="f4-codebox">${
            assignments.length
              ? assignments
                  .map(
                    (a) =>
                      `#${a.id} ${esc(a.package_name)} | 状态:${esc(a.status)} | 短码:${esc(a.short_code || '-')}`,
                  )
                  .join('\n')
              : '暂无已分配套餐'
          }</div>
        </div>
        <label class="f4-checkbox">
          <input type="checkbox" name="rotate_links" />
          同时重置用户订阅 Token 与短码
        </label>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const shortCode = String(fd.get('short_code') || '').trim();
        if (shortCode) {
          await callAdmin('0f937b0bef3ee0a0', {
            username,
            custom_user_short_code: shortCode,
          });
        }
        if (fd.get('rotate_links')) {
          await callAdmin('250a0b5b20dc0177', { username, rotate_links: true });
        }
        showToast('已保存');
        close();
      },
    );
  }

  async function openReorderModal() {
    const currentOrder = state.users.map((u) => u.username).join('\n');
    openModal(
      '用户排序',
      `
        <div class="f4-field">
          <label>每行一个用户名，按展示顺序排列 *</label>
          <textarea class="f4-textarea" name="usernames" rows="8">${esc(currentOrder)}</textarea>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const usernames = String(fd.get('usernames') || '')
          .split(/[\r\n,]+/)
          .map((s) => s.trim())
          .filter(Boolean);
        await callAdmin('ac3e7fc59a13ed1b', { usernames });
        showToast('排序已保存');
        close();
        await loadUsers();
      },
    );
  }

  function openSingleLimitsModal(user) {
    const existingTrafficGb =
      user.traffic_limit_override != null && Number(user.traffic_limit_override) > 0
        ? (Number(user.traffic_limit_override) / (1024 * 1024 * 1024)).toFixed(2).replace(/\.00$/, '')
        : '';
    openModal(
      `单项限额覆盖：${user.username}`,
      `
        <div class="f4-field-row">
          <div class="f4-field">
            <label>限速覆盖 (Mbps，留空清除)</label>
            <input class="f4-input" name="speed_limit_override" type="number" step="0.1" value="${user.speed_limit_override ?? ''}" />
          </div>
          <div class="f4-field">
            <label>流量覆盖 (GB，留空清除)</label>
            <input class="f4-input" name="traffic_limit_override_gb" type="number" step="0.1" value="${existingTrafficGb}" placeholder="例如 100" />
          </div>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const speedRaw = String(fd.get('speed_limit_override') || '').trim();
        const trafficRaw = String(fd.get('traffic_limit_override_gb') || '').trim();
        await callAdmin('45e0773557963838', {
          username: user.username,
          speed_limit_override: speedRaw === '' ? null : Number(speedRaw),
        });
        await callAdmin(
          'd6cae0f480f81682',
          trafficRaw === ''
            ? { username: user.username }
            : { username: user.username, traffic_limit_override_gb: Number(trafficRaw) },
        );
        showToast('单项限额已更新');
        close();
        await loadUsers();
      },
    );
  }

  function openNodeOverridesModal(user) {
    openModal(
      `节点级覆盖：${user.username}`,
      `
        <div class="f4-field">
          <label>节点限速覆盖 (JSON 对象，键为节点 ID)</label>
          <textarea class="f4-textarea" name="node_speed_overrides" placeholder='{"1": 50}'>${esc(
            typeof user.node_speed_limit_overrides === 'string'
              ? user.node_speed_limit_overrides
              : JSON.stringify(user.node_speed_limit_overrides || {}),
          )}</textarea>
        </div>
        <div class="f4-field">
          <label>节点设备数覆盖 (JSON 对象，键为节点 ID)</label>
          <textarea class="f4-textarea" name="node_device_overrides" placeholder='{"1": 3}'>${esc(
            typeof user.node_device_limit_overrides === 'string'
              ? user.node_device_limit_overrides
              : JSON.stringify(user.node_device_limit_overrides || {}),
          )}</textarea>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const node_speed_overrides = parseJsonObjectInput(fd.get('node_speed_overrides'), {});
        const node_device_overrides = parseJsonObjectInput(fd.get('node_device_overrides'), {});
        await callAdmin('259813bb8e61c3fd', {
          username: user.username,
          node_speed_overrides,
          node_device_overrides,
        });
        showToast('节点级覆盖已保存');
        close();
        await loadUsers();
      },
    );
  }

  function openRenewModal(user) {
    openModal(
      `用户续期：${user.username}`,
      `
        <div class="f4-field">
          <label>新到期日期 (YYYY-MM-DD) *</label>
          <input class="f4-input" name="date" type="date" value="${esc(user.package_end_date || '')}" required />
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const date = String(fd.get('date') || '').trim();
        await callAdmin('ccc3999bea39911d', { username: user.username, date });
        showToast('续期已保存');
        close();
        await loadUsers();
      },
    );
  }

  async function openUserDetailModal(username) {
    let subaccounts = [];
    let importedNodes = [];
    try {
      const [subRes, nodeRes] = await Promise.all([
        callAdmin('1f8aded3fb76bef9', null, { q: `username=${encodeURIComponent(username)}` }).catch(() => null),
        callUser('3d2b63b7c353adac', null, { q: `username=${encodeURIComponent(username)}` }).catch(() => null),
      ]);
      subaccounts = Array.isArray(subRes?.items) ? subRes.items : Array.isArray(subRes?.subaccounts) ? subRes.subaccounts : [];
      importedNodes = Array.isArray(nodeRes?.items) ? nodeRes.items : Array.isArray(nodeRes?.nodes) ? nodeRes.nodes : [];
    } catch (err) {
      handleRpcError(err, setError);
    }
    openModal(
      `子账号与导入节点：${username}`,
      `
        <div class="f4-field">
          <label>子账号列表 (${subaccounts.length})</label>
          <div class="f4-codebox">${
            subaccounts.length
              ? subaccounts
                  .map((s) => `#${s.id} 节点:${s.routed_node_id} | 邮箱:${esc(s.email || '-')} | ${s.is_active ? '启用' : '停用'}`)
                  .join('\n')
              : '暂无子账号'
          }</div>
        </div>
        <div class="f4-field">
          <label>导入节点 (${importedNodes.length})</label>
          <div class="f4-codebox">${
            importedNodes.length
              ? importedNodes
                  .map((n) => `#${n.id} ${esc(n.node_name)} [${esc(n.protocol)}] ${n.enabled ? '启用' : '停用'}`)
                  .join('\n')
              : '暂无导入节点'
          }</div>
        </div>
      `,
      async (_, close) => close(),
    );
  }

  function openNotifyModal(user) {
    openModal(
      `发送通知：${user.username}`,
      `
        <div class="f4-field">
          <label>接收邮箱</label>
          <input class="f4-input" name="email" type="email" value="${esc(user.email || '')}" />
        </div>
        <div class="f4-field">
          <label>通知内容 *</label>
          <textarea class="f4-textarea" name="text" required placeholder="输入通知消息正文"></textarea>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        await callAdmin('f162d2482da47841', {
          username: user.username,
          email: String(fd.get('email') || '').trim(),
          text: String(fd.get('text') || '').trim(),
        });
        showToast('通知已发送');
        close();
      },
    );
  }

  async function openCycleRepairModal() {
    let items = [];
    try {
      const res = await callAdmin('e846289bfd422635', null);
      items = Array.isArray(res?.items) ? res.items : [];
    } catch (err) {
      handleRpcError(err, setError);
    }
    openModal(
      '用户套餐周期检查与批量修复',
      `
        <div class="f4-field">
          <label>周期巡检结果 (${items.length})</label>
          <div class="f4-codebox">${
            items.length
              ? items
                  .map((it) => `${esc(it.username)} | 套餐#${it.package_id} | 重置日:${it.reset_day} | 状态:${esc(it.status)}`)
                  .join('\n')
              : '暂无需要修复的记录'
          }</div>
        </div>
        <div class="f4-field">
          <label>待批量修复的分配 ID（逗号或空格分隔）</label>
          <input class="f4-input" name="assignment_ids" placeholder="例如 1, 2, 3" />
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const assignment_ids = parseUserIdList(fd.get('assignment_ids'));
        if (!assignment_ids.length) {
          close();
          return;
        }
        const res = await callAdmin('4b852fc9cbc060d6', { assignment_ids });
        showToast(`修复完成：成功 ${res?.fixed ?? 0}，跳过 ${res?.skipped ?? 0}`);
        close();
      },
    );
  }

  async function openMyTokenModal() {
    let info = {};
    try {
      info = (await callUser('4a4c2d9905013380', null)) || {};
    } catch (err) {
      handleRpcError(err, setError);
    }
    openModal(
      '我的订阅 Token 与短码',
      `
        <div class="f4-field">
          <label>当前 Token</label>
          <input class="f4-input f4-mono" value="${esc(info.token || '')}" readonly />
        </div>
        <div class="f4-field">
          <label>系统短码</label>
          <input class="f4-input f4-mono" value="${esc(info.user_short_code || '')}" readonly />
        </div>
        <div class="f4-field">
          <label>自定义短码</label>
          <input class="f4-input" name="custom_user_short_code" value="${esc(info.custom_user_short_code || '')}" placeholder="留空则清除自定义短码" />
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        await callUser('a80fedb976e53deb', {
          custom_user_short_code: String(fd.get('custom_user_short_code') || '').trim(),
        });
        showToast('短码已更新');
        close();
      },
    );
  }

  function renderMonitorTable() {
    if (state.monitorLoading) {
      monitorBodyEl.innerHTML = '<div class="f4-empty">正在加载监控数据…</div>';
      return;
    }
    const rows = state.monitorRows;
    if (!rows.length) {
      monitorBodyEl.innerHTML = '<div class="f4-empty">暂无监控记录</div>';
      return;
    }
    if (state.monitorTab === 'node_conns') {
      monitorBodyEl.innerHTML = `
        <div class="f4-table-wrap"><table class="f4-table">
          <thead><tr><th>ID</th><th>节点名称</th><th>协议</th><th>状态</th><th>连接数</th></tr></thead>
          <tbody>${rows
            .map(
              (r) =>
                `<tr><td>${r.id}</td><td>${esc(r.node_name)}</td><td>${esc(r.protocol)}</td><td>${r.enabled ? '启用' : '停用'}</td><td>${r.connections ?? 0}</td></tr>`,
            )
            .join('')}</tbody>
        </table></div>`;
      return;
    }
    if (state.monitorTab === 'user_speeds') {
      monitorBodyEl.innerHTML = `
        <div class="f4-table-wrap"><table class="f4-table">
          <thead><tr><th>用户</th><th>服务器 ID</th><th>节点 ID</th><th>峰值上行</th><th>峰值下行</th><th>时间</th></tr></thead>
          <tbody>${rows
            .map(
              (r) =>
                `<tr><td>${esc(r.username)}</td><td>${r.server_id}</td><td>${r.node_id}</td><td>${esc(formatBytes(r.peak_up))}/s</td><td>${esc(formatBytes(r.peak_down))}/s</td><td class="f4-mono">${esc(r.peak_at)}</td></tr>`,
            )
            .join('')}</tbody>
        </table></div>`;
      return;
    }
    monitorBodyEl.innerHTML = `
      <div class="f4-table-wrap"><table class="f4-table">
        <thead><tr><th>用户</th><th>服务器 ID</th><th>节点 ID</th><th>IP</th><th>命中次数</th><th>最近活跃</th></tr></thead>
        <tbody>${rows
          .map(
            (r) =>
              `<tr><td>${esc(r.username)}</td><td>${r.server_id}</td><td>${r.node_id}</td><td class="f4-mono">${esc(r.ip)}</td><td>${r.hits ?? 0}</td><td class="f4-mono">${esc(r.last_seen)}</td></tr>`,
          )
          .join('')}</tbody>
      </table></div>`;
  }

  async function loadMonitorData() {
    state.monitorLoading = true;
    renderMonitorTable();
    try {
      const op =
        state.monitorTab === 'node_conns'
          ? '140074508658afce'
          : state.monitorTab === 'user_speeds'
            ? '4e64659fd8bd9731'
            : '7d875b19e28b94a8';
      const data = await callAdmin(op, null);
      state.monitorRows = Array.isArray(data?.items)
        ? data.items
        : Array.isArray(data?.nodes)
          ? data.nodes
          : Array.isArray(data?.speeds)
            ? data.speeds
            : Array.isArray(data?.connections)
              ? data.connections
              : [];
    } catch (err) {
      handleRpcError(err, setError);
      state.monitorRows = [];
    } finally {
      state.monitorLoading = false;
      renderMonitorTable();
    }
  }

  searchEl.addEventListener('input', (e) => {
    state.keyword = e.target.value;
    renderTable();
  });
  container.querySelector('[data-f4-reorder]').addEventListener('click', openReorderModal);
  container.querySelector('[data-f4-cycle-repair]').addEventListener('click', openCycleRepairModal);
  container.querySelector('[data-f4-my-token]').addEventListener('click', openMyTokenModal);
  container.querySelector('[data-f4-monitor-load]').addEventListener('click', loadMonitorData);
  monitorTabsEl.addEventListener('click', (e) => {
    const btn = e.target.closest('button[data-mtab]');
    if (!btn) return;
    state.monitorTab = btn.getAttribute('data-mtab');
    monitorTabsEl.querySelectorAll('button[data-mtab]').forEach((b) => {
      b.classList.toggle('is-active', b.getAttribute('data-mtab') === state.monitorTab);
    });
    loadMonitorData();
  });
  container.querySelector('[data-f4-refresh]').addEventListener('click', loadUsers);
  container.querySelector('[data-f4-create]').addEventListener('click', () => openUserForm(null));

  bodyEl.addEventListener('click', async (e) => {
    const btn = e.target.closest('button[data-act]');
    if (!btn) return;
    const tr = btn.closest('tr[data-user]');
    if (!tr) return;
    const username = tr.getAttribute('data-user');
    const user = state.users.find((u) => u.username === username);
    if (!user) return;

    const act = btn.getAttribute('data-act');
    if (act === 'edit') return openUserForm(user);
    if (act === 'limits') return openSingleLimitsModal(user);
    if (act === 'node-ov') return openNodeOverridesModal(user);
    if (act === 'renew') return openRenewModal(user);
    if (act === 'detail') return openUserDetailModal(username);
    if (act === 'notify') return openNotifyModal(user);
    if (act === 'passwd') return openPasswordModal(username);
    if (act === 'uri') return openUriModal(username);

    if (act === 'toggle') {
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        await callAdmin('f6593aac184fe4b2', {
          username,
          is_active: !user.is_active,
        });
        showToast('已保存');
        await loadUsers();
      } catch (err) {
        handleRpcError(err, setError);
      }
      return;
    }

    if (act === 'del') {
      if (typeof confirm === 'function' && !confirm(confirmDeleteUserText(username))) return;
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        await callAdmin('f9e137bedba0cd3d', { username });
        showToast('已删除');
        await loadUsers();
      } catch (err) {
        handleRpcError(err, setError);
      }
    }
  });

  loadUsers();
}

export const Page = { title: '用户管理', render };
export default render;
