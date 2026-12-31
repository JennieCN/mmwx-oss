// profile/index.js —— 个人资料与账户安全页（G4 扩展：Telegram 绑定、会话工作区、偏好设置）
//
// 已接 op (ScopeUser)：
//   33eec771d7c4427d user-index-overview          (当前用户基础信息)
//   6a108523b44cae82 user-current-username        (当前用户名与角色核验)
//   cd9ee14775a0b076 user-put-profile             (保存昵称/邮箱/头像/TG通知偏好)
//   8da7193b7bd1998f user-post-profile            (提交资料/快捷更新密码)
//   b5932f25937da06e user-change-password         (修改登录密码)
//   86be0d12e03bac6e user-get-2fa-status          (查询 2FA 状态)
//   0b7605838a2c30df user-setup-2fa               (生成 2FA 密钥)
//   e2995d541a002ebb user-enable-2fa              (校验并启用 2FA)
//   f7177b055561206a user-disable-2fa             (停用 2FA)
//   6d580fac13a02792 user-telegram-binding        (查询 Telegram 绑定状态)
//   06a0ff91267b1b38 user-telegram-bind           (生成 Telegram 绑定码)
//   b6f619b8fe943ce2 user-telegram-unbind         (解绑 Telegram)
//   8c9ec059c6f590c3 user-active-sessions         (活跃会话列表)
//   d5d72fdc8d0da145 user-switch-or-revoke-session (切换工作区会话)
//   6b0856c86aeafb3a user-session-action          (记录会话操作)
//   ff1f6d7f55aa12dd user-list-saved-sessions     (已保存命名会话列表)
//   fff31ea559d3d650 user-save-named-session      (保存当前命名会话)
//   dcc0406805094624 user-delete-saved-item       (删除已保存项目)
//   e7272ed525d2f403 user-remember-me             (记住登录状态偏好)
//   d7f51baec9b35af1 user-put-ui-state            (保存界面状态偏好)
//
// 未接 op：无

import { dataTable, errorState, escapeHtml, formField, openModal, skeleton, toast } from '../../ui.js';
import { writeStoredUser } from '../../router.js';
import { ensureG4Styles } from '../user/forward.js';

export const OPS = {
  OVERVIEW: '33eec771d7c4427d',
  CURRENT_USER: '6a108523b44cae82',
  PUT_PROFILE: 'cd9ee14775a0b076',
  POST_PROFILE: '8da7193b7bd1998f',
  CHANGE_PASSWORD: 'b5932f25937da06e',
  GET_2FA: '86be0d12e03bac6e',
  SETUP_2FA: '0b7605838a2c30df',
  ENABLE_2FA: 'e2995d541a002ebb',
  DISABLE_2FA: 'f7177b055561206a',
  TG_STATUS: '6d580fac13a02792',
  TG_BIND: '06a0ff91267b1b38',
  TG_UNBIND: 'b6f619b8fe943ce2',
  SESSIONS: '8c9ec059c6f590c3',
  SWITCH_SESSION: 'd5d72fdc8d0da145',
  SESSION_ACTION: '6b0856c86aeafb3a',
  LIST_SAVED_SESSIONS: 'ff1f6d7f55aa12dd',
  SAVE_NAMED_SESSION: 'fff31ea559d3d650',
  DELETE_SAVED_ITEM: 'dcc0406805094624',
  REMEMBER_ME: 'e7272ed525d2f403',
  PUT_UI_STATE: 'd7f51baec9b35af1',
};

export function buildProfilePayload(formData) {
  return {
    nickname: String(formData.get('nickname') || '').trim(),
    email: String(formData.get('email') || '').trim(),
    avatar_url: String(formData.get('avatar_url') || '').trim(),
    tg_notify_enabled: formData.get('tg_notify_enabled') === 'on',
  };
}

export function formatTelegramStatusText(tg = {}) {
  if (!tg.bound) return '未绑定 Telegram 账号';
  const uname = tg.telegram_username ? `@${tg.telegram_username}` : `ID: ${tg.telegram_id || '-'}`;
  const boundAt = tg.telegram_bound_at ? `（绑定于 ${tg.telegram_bound_at}）` : '';
  return `已绑定 ${uname}${boundAt}`;
}

export async function render(container, ctx) {
  const { client, user } = ctx;
  ensureG4Styles();
  container.innerHTML = '';
  container.appendChild(skeleton(4));

  try {
    const [ovRes, curRes, twofaRes, tgRes, sessRes, savedRes, adminProfileRes] = await Promise.all([
      client.call(OPS.OVERVIEW, null, { scope: 'user' }),
      client.call(OPS.CURRENT_USER, null, { scope: 'user' }).catch(() => ({ data: {} })),
      client.call(OPS.GET_2FA, null, { scope: 'user' }),
      client.call(OPS.TG_STATUS, null, { scope: 'user' }).catch(() => ({ data: {} })),
      client.call(OPS.SESSIONS, null, { scope: 'user' }).catch(() => ({ data: {} })),
      client.call(OPS.LIST_SAVED_SESSIONS, null, { scope: 'user' }).catch(() => ({ data: {} })),
      (user?.role === 'admin' || user?.is_admin)
        ? client.call('aad6a1fcf1f6fe3f', null, { scope: 'admin' }).catch(() => ({ data: {} }))
        : Promise.resolve({ data: {} }),
    ]);

    const info = ovRes?.data || {};
    const cur = curRes?.data || {};
    const srvProfile = adminProfileRes?.data || {};
    const twofa = twofaRes?.data || {};
    const tg = tgRes?.data || {};
    const sessions = sessRes?.data?.sessions || sessRes?.data?.items || [];
    const savedSessions = savedRes?.data?.sessions || savedRes?.data?.items || [];
    const currentName = srvProfile.username || cur.username || info.username || user?.username || '';
    const currentRole = srvProfile.role || cur.role || info.role || user?.role || 'user';
    const initialNickname = srvProfile.nickname ?? user?.nickname ?? '';
    const initialEmail = srvProfile.email ?? user?.email ?? '';
    const initialAvatarUrl = srvProfile.avatar_url ?? user?.avatar_url ?? '';

    container.innerHTML = `
      <div class="ui-page-header">
        <div>
          <h2>个人资料与安全</h2>
          <p class="ui-page-desc">管理个人资料、登录密码、两步验证 (2FA)、Telegram 通知与会话工作区</p>
        </div>
      </div>

      <div class="ui-grid ui-grid-2 g4-section-gap">
        <form class="ui-card ui-form-stack" data-role="profile-form">
          <div class="ui-card-title">
            <span>基本信息</span>
            <span class="ui-badge ui-badge-primary">${escapeHtml(currentRole)}</span>
          </div>
          <div class="ui-form-field">
            <label class="ui-form-label">用户名</label>
            <input type="text" class="ui-input" readonly value="${escapeHtml(currentName)}">
          </div>
          <div class="ui-form-field">
            <label class="ui-form-label">昵称</label>
            <input type="text" name="nickname" class="ui-input" value="${escapeHtml(initialNickname)}" placeholder="输入显示昵称">
          </div>
          <div class="ui-form-field">
            <label class="ui-form-label">邮箱</label>
            <input type="email" name="email" class="ui-input" value="${escapeHtml(initialEmail)}" placeholder="name@example.com">
          </div>
          <div class="ui-form-field">
            <label class="ui-form-label">头像 URL</label>
            <input type="text" name="avatar_url" class="ui-input" value="${escapeHtml(initialAvatarUrl)}" placeholder="https://...">
          </div>
          <label style="display:flex;align-items:center;gap:8px;font-size:13px;">
            <input type="checkbox" name="tg_notify_enabled" ${tg.tg_notify_enabled ? 'checked' : ''}>
            启用 Telegram 通知提醒
          </label>
          <div class="g4-toolbar">
            <button type="submit" class="ui-btn ui-btn-primary">保存资料</button>
          </div>
        </form>

        <div class="ui-form-stack">
          <form class="ui-card ui-form-stack" data-role="password-form">
            <div class="ui-card-title"><span>修改密码</span></div>
            <div class="ui-form-field">
              <label class="ui-form-label">当前密码</label>
              <input type="password" name="current_password" class="ui-input" required autocomplete="current-password">
            </div>
            <div class="ui-form-field">
              <label class="ui-form-label">新密码</label>
              <input type="password" name="new_password" class="ui-input" required minlength="6" autocomplete="new-password">
            </div>
            <div class="g4-toolbar">
              <button type="submit" class="ui-btn ui-btn-primary">更新密码</button>
            </div>
          </form>

          <div class="ui-card">
            <div class="ui-card-title">
              <span>Telegram 绑定</span>
              <span class="ui-badge ${tg.bound ? 'ui-badge-success' : ''}">${tg.bound ? '已绑定' : '未绑定'}</span>
            </div>
            <p class="ui-page-desc" style="margin-bottom:12px;">${escapeHtml(formatTelegramStatusText(tg))}</p>
            <div data-role="tg-bind-result"></div>
            <div class="g4-toolbar">
              <button type="button" class="ui-btn ui-btn-primary ui-btn-sm" data-action="tg-bind">生成绑定码</button>
              ${tg.bound ? '<button type="button" class="ui-btn ui-btn-danger ui-btn-sm" data-action="tg-unbind">解除绑定</button>' : ''}
            </div>
          </div>
        </div>
      </div>

      <div class="ui-grid ui-grid-2 g4-section-gap">
        <div class="ui-card">
          <div class="ui-card-title">
            <span>两步验证 (2FA)</span>
            <span class="ui-badge ${twofa.enabled ? 'ui-badge-success' : ''}">${twofa.enabled ? '已启用' : '未启用'}</span>
          </div>
          <p class="ui-page-desc" style="margin-bottom:12px;">
            ${twofa.enabled ? `当前已绑定动态口令，剩余恢复码数量：${Number(twofa.recovery_codes_count || 0)}` : '建议开启基于 TOTP 的两步验证以提升账户安全性。'}
          </p>
          <div class="g4-toolbar">
            ${twofa.enabled
              ? '<button type="button" class="ui-btn ui-btn-danger btn-2fa-disable" data-action="disable-2fa">停用 2FA</button>'
              : '<button type="button" class="ui-btn ui-btn-primary" data-action="setup-2fa">开启 2FA</button>'}
          </div>
        </div>

        <div class="ui-card">
          <div class="ui-card-title"><span>偏好与会话工作区</span></div>
          <div class="ui-form-stack">
            <label style="display:flex;align-items:center;gap:8px;font-size:13px;">
              <input type="checkbox" data-role="remember-me-toggle">
              记住当前登录偏好
            </label>
            <div class="g4-toolbar">
              <button type="button" class="ui-btn ui-btn-sm" data-action="save-ui-state">保存界面状态</button>
              <button type="button" class="ui-btn ui-btn-sm" data-action="record-session-action">记录当前会话动作</button>
              <button type="button" class="ui-btn ui-btn-primary ui-btn-sm" data-action="save-named-session">保存命名会话</button>
            </div>
          </div>
        </div>
      </div>

      <div class="ui-grid ui-grid-2">
        <div class="ui-card">
          <div class="ui-card-title"><span>活跃会话</span></div>
          <div data-role="sessions-mount"></div>
        </div>
        <div class="ui-card">
          <div class="ui-card-title"><span>已保存命名会话</span></div>
          <div data-role="saved-sessions-mount"></div>
        </div>
      </div>
    `;

    container.querySelector('[data-role="profile-form"]')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const form = e.currentTarget;
      const btn = form.querySelector('button[type="submit"]');
      const payload = buildProfilePayload(new FormData(form));
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        await client.call(OPS.PUT_PROFILE, payload, { scope: 'user' });
        writeStoredUser({ ...(user || {}), username: currentName, role: currentRole, ...payload });
        toast('个人资料已更新', 'success');
      } catch (err) {
        toast(err?.message || '保存失败', 'error');
      } finally {
        btn.disabled = false;
        btn.textContent = '保存资料';
      }
    });

    container.querySelector('[data-role="password-form"]')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const form = e.currentTarget;
      const btn = form.querySelector('button[type="submit"]');
      const fd = new FormData(form);
      const current_password = String(fd.get('current_password') || '');
      const new_password = String(fd.get('new_password') || '');
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        await client.call(OPS.CHANGE_PASSWORD, { current_password, new_password }, { scope: 'user' });
        form.reset();
        toast('密码已修改', 'success');
      } catch (err) {
        toast(err?.message || '修改密码失败', 'error');
      } finally {
        btn.disabled = false;
        btn.textContent = '更新密码';
      }
    });

    container.querySelector('[data-action="tg-bind"]')?.addEventListener('click', async () => {
      try {
        const res = await client.call(OPS.TG_BIND, {}, { scope: 'user' });
        const code = res?.data?.code || '';
        const mount = container.querySelector('[data-role="tg-bind-result"]');
        if (mount && code) {
          mount.innerHTML = `<div class="ui-form-hint" style="margin-bottom:10px;">请在 Telegram 机器人中发送：<code>/bind ${escapeHtml(code)}</code></div>`;
        }
        toast('绑定码已生成', 'success');
      } catch (err) {
        toast(err?.message || '生成绑定码失败', 'error');
      }
    });

    container.querySelector('[data-action="tg-unbind"]')?.addEventListener('click', () => {
      openModal({
        title: '确认解绑 Telegram',
        content: '<p>解绑后将停止向该 Telegram 账号发送通知，确定继续？</p>',
        okText: '确认解绑',
        onOk: async () => {
          await client.call(OPS.TG_UNBIND, {}, { scope: 'user' });
          toast('Telegram 已解绑', 'success');
          ctx.refresh();
          return true;
        },
      });
    });

    container.querySelector('[data-action="setup-2fa"]')?.addEventListener('click', async () => {
      let setupRes;
      try {
        setupRes = await client.call(OPS.SETUP_2FA, {}, { scope: 'user' });
      } catch (err) {
        toast(err?.message || '初始化 2FA 失败', 'error');
        return;
      }
      const secret = setupRes?.data?.secret || '';
      const box = document.createElement('div');
      box.className = 'ui-form-stack';
      const secretInput = document.createElement('input');
      secretInput.type = 'text';
      secretInput.className = 'ui-input';
      secretInput.readOnly = true;
      secretInput.value = secret;
      const codeInput = document.createElement('input');
      codeInput.type = 'text';
      codeInput.className = 'ui-input';
      codeInput.placeholder = '输入 6 位动态验证码';
      box.append(
        formField('TOTP 密钥（请添加到验证器 App）', secretInput),
        formField('动态验证码', codeInput),
      );
      openModal({
        title: '启用两步验证 (2FA)',
        content: box,
        okText: '验证并启用',
        onOk: async () => {
          const code = codeInput.value.trim();
          if (!code) {
            toast('请输入验证码', 'warning');
            return false;
          }
          try {
            const enableRes = await client.call(OPS.ENABLE_2FA, { code }, { scope: 'user' });
            const codes = Array.isArray(enableRes?.data?.recovery_codes) ? enableRes.data.recovery_codes : [];
            toast('2FA 已启用，请妥善保存备用恢复码', 'success');
            await ctx.refresh();
            if (codes.length > 0) {
              openModal({
                title: '请妥善保存 2FA 备用恢复码（仅展示一次）',
                content: `<p class="ui-page-desc" style="margin-bottom:8px;">每个恢复码仅可使用一次，请立即离线保存：</p><pre class="g4-code">${escapeHtml(codes.join('\n'))}</pre>`,
                okText: '我已保存',
              });
              return false;
            }
            return true;
          } catch (err) {
            toast(err?.message || '启用 2FA 失败', 'error');
            return false;
          }
        },
      });
    });

    container.querySelector('[data-action="disable-2fa"]')?.addEventListener('click', () => {
      const pwInput = document.createElement('input');
      pwInput.type = 'password';
      pwInput.className = 'ui-input';
      pwInput.placeholder = '请输入当前登录密码确认';
      openModal({
        title: '停用两步验证',
        content: formField('当前密码', pwInput),
        okText: '确认停用',
        onOk: async () => {
          const password = pwInput.value;
          if (!password) {
            toast('请输入当前密码', 'warning');
            return false;
          }
          try {
            await client.call(OPS.DISABLE_2FA, { password }, { scope: 'user' });
            toast('2FA 已停用', 'success');
            ctx.refresh();
            return true;
          } catch (err) {
            toast(err?.message || '停用 2FA 失败', 'error');
            return false;
          }
        },
      });
    });

    container.querySelector('[data-role="remember-me-toggle"]')?.addEventListener('change', async (e) => {
      try {
        await client.call(OPS.REMEMBER_ME, { remember_me: Boolean(e.currentTarget.checked) }, { scope: 'user' });
        toast('登录偏好已更新', 'success');
      } catch (err) {
        toast(err?.message || '更新失败', 'error');
      }
    });

    container.querySelector('[data-action="save-ui-state"]')?.addEventListener('click', async () => {
      try {
        await client.call(OPS.PUT_UI_STATE, { state: { route: '#/profile', updated_at: Date.now() } }, { scope: 'user' });
        toast('界面状态已保存', 'success');
      } catch (err) {
        toast(err?.message || '保存失败', 'error');
      }
    });

    container.querySelector('[data-action="record-session-action"]')?.addEventListener('click', async () => {
      try {
        await client.call(OPS.SESSION_ACTION, { params: ['profile_checkpoint', currentName] }, { scope: 'user' });
        toast('会话操作已记录', 'success');
      } catch (err) {
        toast(err?.message || '记录失败', 'error');
      }
    });

    container.querySelector('[data-action="save-named-session"]')?.addEventListener('click', () => {
      const nameInput = document.createElement('input');
      nameInput.type = 'text';
      nameInput.className = 'ui-input';
      nameInput.placeholder = '例如：日常节点工作区';
      openModal({
        title: '保存命名会话',
        content: formField('会话名称', nameInput),
        okText: '保存',
        onOk: async () => {
          const name = nameInput.value.trim();
          if (!name) {
            toast('请输入会话名称', 'warning');
            return false;
          }
          await client.call(OPS.SAVE_NAMED_SESSION, { name, session: { username: currentName, role: currentRole } }, { scope: 'user' });
          toast('命名会话已保存', 'success');
          ctx.refresh();
          return true;
        },
      });
    });

    container.querySelector('[data-role="sessions-mount"]').appendChild(
      dataTable({
        columns: [
          { key: 'session', label: '会话令牌' },
          { key: 'expires_at', label: '过期时间' },
          { key: 'created_at', label: '创建时间' },
        ],
        rows: sessions,
        actions: (row) => [
          {
            label: '切换工作区',
            onClick: async () => {
              await client.call(OPS.SWITCH_SESSION, { session: row.session || row.id || '' }, { scope: 'user' });
              toast('工作区会话已切换', 'success');
            },
          },
        ],
        emptyText: '暂无会话记录',
      }),
    );

    container.querySelector('[data-role="saved-sessions-mount"]').appendChild(
      dataTable({
        columns: [
          { key: 'name', label: '会话名称' },
          { key: 'updated_at', label: '更新时间' },
        ],
        rows: savedSessions,
        actions: (row) => [
          {
            label: '切换',
            onClick: async () => {
              await client.call(OPS.SWITCH_SESSION, { session: row.name || '' }, { scope: 'user' });
              toast(`已切换到 ${row.name || '会话'}`, 'success');
            },
          },
          {
            label: '删除记录',
            danger: true,
            onClick: async () => {
              await client.call(OPS.DELETE_SAVED_ITEM, { id: row.name || '' }, { scope: 'user' });
              toast('已提交删除保存项请求', 'success');
            },
          },
        ],
        emptyText: '暂无已保存的命名会话',
      }),
    );
  } catch (err) {
    if (err && err.httpStatus === 401) throw err;
    container.innerHTML = '';
    container.appendChild(errorState(err?.message || '个人资料加载失败', () => ctx.refresh()));
  }
}
