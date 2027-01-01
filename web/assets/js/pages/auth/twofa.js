// twofa.js —— 两步验证页（6 位验证码 / 恢复码，F2）

export const OP_2FA_CODE = 'e267e7b0d144409f';
export const OP_2FA_RECOVERY = 'd3667e1b9632610e';

const TOTP_CODE_RE = /^\d{6}$/;
const RECOVERY_CODE_RE = /^[A-Za-z0-9-]{4,32}$/;

/**
 * 校验 6 位数字动态验证码。
 */
export function validateTwoFACode(raw) {
  const value = typeof raw === 'string' ? raw.trim() : '';
  if (!value) {
    return { valid: false, value: '', error: '请输入 6 位数字验证码' };
  }
  if (!TOTP_CODE_RE.test(value)) {
    return { valid: false, value, error: '验证码必须为 6 位数字' };
  }
  return { valid: true, value, error: '' };
}

/**
 * 校验备用恢复码。
 */
export function validateRecoveryCode(raw) {
  const value = typeof raw === 'string' ? raw.trim() : '';
  if (!value) {
    return { valid: false, value: '', error: '请输入恢复码' };
  }
  if (!RECOVERY_CODE_RE.test(value)) {
    return { valid: false, value, error: '恢复码格式不正确（4-32 位字母、数字或短横线）' };
  }
  return { valid: true, value, error: '' };
}

/**
 * 将 2FA 错误映射为中文提示。
 */
export function mapTwoFAError(err, mode = 'code') {
  if (!err) return '验证失败，请重试';
  const httpStatus = Number(err.httpStatus || err.status || err.code || 0);
  if (httpStatus === 401) {
    return mode === 'recovery' ? '恢复码无效或已使用' : '验证码错误或已失效';
  }
  if (httpStatus === 429) {
    return '尝试次数过多，请稍后再试';
  }
  if (httpStatus === 400) {
    return '请填写完整的验证信息';
  }
  return String(err.message || err.msg || '验证失败，请重试');
}

function showToast(msg) {
  if (typeof document === 'undefined') return;
  const old = document.querySelector('.f2-toast');
  if (old) old.remove();
  const el = document.createElement('div');
  el.className = 'f2-toast';
  el.textContent = msg;
  document.body.appendChild(el);
  setTimeout(() => el.remove(), 3500);
}

function notifyError(ctx, msg) {
  if (ctx && typeof ctx.toast === 'function') {
    ctx.toast(msg, 'error');
  } else {
    showToast(msg);
  }
}

export function renderTwoFA(container, ctx = {}) {
  const {
    client,
    twoFactorToken = '',
    username = '',
    onLogin,
    onBack,
  } = ctx;
  let pendingPassword = ctx.password || '';

  let mode = 'code'; // 'code' | 'recovery'

  container.innerHTML = `
    <div class="f2-auth-wrap">
      <div class="f2-card">
        <div class="f2-brand">
          <div class="f2-brand-icon" aria-hidden="true">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/>
            </svg>
          </div>
          <h1 class="f2-brand-title">两步验证</h1>
          <p class="f2-brand-subtitle" data-role="twofa-subtitle"></p>
        </div>

        <div class="f2-tabs" role="tablist">
          <button type="button" class="f2-tab is-active" data-mode="code" role="tab" aria-selected="true">6 位验证码</button>
          <button type="button" class="f2-tab" data-mode="recovery" role="tab" aria-selected="false">恢复码</button>
        </div>

        <form class="f2-form" data-role="twofa-form" novalidate>
          <div class="f2-field" data-role="code-field">
            <label class="f2-label" for="f2-twofa-code">6 位动态验证码</label>
            <input id="f2-twofa-code" name="code" class="f2-input" type="text" inputmode="numeric" maxlength="6" autocomplete="one-time-code" placeholder="请输入 6 位数字" />
            <div class="f2-field-error" data-err="code"></div>
          </div>

          <div class="f2-field f2-hidden" data-role="recovery-field">
            <label class="f2-label" for="f2-twofa-recovery">备用恢复码</label>
            <input id="f2-twofa-recovery" name="recovery_code" class="f2-input" type="text" autocomplete="off" placeholder="请输入备用恢复码" />
            <div class="f2-field-error" data-err="recovery_code"></div>
          </div>

          <div class="f2-inline-error f2-hidden" data-role="form-error"></div>
          <div class="f2-inline-success f2-hidden" data-role="form-success"></div>

          <div class="f2-actions">
            <button type="submit" class="f2-btn" data-role="submit-btn">验证并登录</button>
            <button type="button" class="f2-btn-secondary" data-role="back-btn">返回登录</button>
          </div>
        </form>
      </div>
    </div>
  `;

  const subtitleEl = container.querySelector('[data-role="twofa-subtitle"]');
  if (subtitleEl) {
    subtitleEl.textContent = username
      ? `账号 ${username} 已开启两步验证`
      : '请输入身份验证器验证码或备用恢复码';
  }
  const form = container.querySelector('[data-role="twofa-form"]');
  const tabs = container.querySelectorAll('.f2-tab');
  const codeField = container.querySelector('[data-role="code-field"]');
  const recoveryField = container.querySelector('[data-role="recovery-field"]');
  const formErrorEl = container.querySelector('[data-role="form-error"]');
  const formSuccessEl = container.querySelector('[data-role="form-success"]');
  const submitBtn = container.querySelector('[data-role="submit-btn"]');
  const backBtn = container.querySelector('[data-role="back-btn"]');

  function clearErrors() {
    formErrorEl.textContent = '';
    formErrorEl.classList.add('f2-hidden');
    formSuccessEl.textContent = '';
    formSuccessEl.classList.add('f2-hidden');
    for (const name of ['code', 'recovery_code']) {
      const input = form.querySelector(`[name="${name}"]`);
      const errEl = form.querySelector(`[data-err="${name}"]`);
      if (input) input.classList.remove('is-invalid');
      if (errEl) errEl.textContent = '';
    }
  }

  function setMode(nextMode) {
    mode = nextMode;
    clearErrors();
    tabs.forEach((btn) => {
      const active = btn.dataset.mode === nextMode;
      btn.classList.toggle('is-active', active);
      btn.setAttribute('aria-selected', active ? 'true' : 'false');
    });
    codeField.classList.toggle('f2-hidden', nextMode !== 'code');
    recoveryField.classList.toggle('f2-hidden', nextMode !== 'recovery');
  }

  tabs.forEach((btn) => {
    btn.addEventListener('click', () => setMode(btn.dataset.mode));
  });

  backBtn.addEventListener('click', () => {
    pendingPassword = '';
    if (typeof onBack === 'function') {
      onBack();
    } else if (typeof window !== 'undefined' && window.__mmwxAuth?.showLogin) {
      const { password: _p, twoFactorToken: _t, loginResult: _lr, ...safeCtx } = ctx;
      window.__mmwxAuth.showLogin(container, safeCtx);
    }
  });

  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    clearErrors();

    let op = OP_2FA_CODE;
    let payload = {
      two_factor_token: twoFactorToken,
      ...(username ? { username } : {}),
      ...(!twoFactorToken && pendingPassword ? { password: pendingPassword } : {}),
    };

    if (mode === 'code') {
      const checked = validateTwoFACode(form.code.value);
      if (!checked.valid) {
        form.code.classList.add('is-invalid');
        form.querySelector('[data-err="code"]').textContent = checked.error;
        return;
      }
      op = OP_2FA_CODE;
      payload.code = checked.value;
    } else {
      const checked = validateRecoveryCode(form.recovery_code.value);
      if (!checked.valid) {
        form.recovery_code.classList.add('is-invalid');
        form.querySelector('[data-err="recovery_code"]').textContent = checked.error;
        return;
      }
      op = OP_2FA_RECOVERY;
      payload.recovery_code = checked.value;
    }

    if (!client) {
      formErrorEl.textContent = '客户端未就绪';
      formErrorEl.classList.remove('f2-hidden');
      return;
    }

    submitBtn.disabled = true;
    submitBtn.textContent = '处理中…';

    try {
      const res = await client.call(op, payload, { scope: 'user' });
      if (res.code !== 0) {
        formErrorEl.textContent = res.msg || '验证失败';
        formErrorEl.classList.remove('f2-hidden');
        return;
      }

      const data = res.data || {};
      if (data.token) {
        client.token = data.token;
      } else if (!client.token) {
        formErrorEl.textContent = '两步验证未返回有效会话令牌，请重新登录';
        formErrorEl.classList.remove('f2-hidden');
        return;
      }
      pendingPassword = '';
      const merged = { ...(ctx.loginResult || {}), ...data };
      if (typeof onLogin === 'function') {
        onLogin(merged);
      } else if (typeof window !== 'undefined' && typeof window.__mmwxAuth?.onLogin === 'function') {
        window.__mmwxAuth.onLogin(merged);
      } else {
        formSuccessEl.textContent = `验证成功：${merged.username || username || '已登录'}`;
        formSuccessEl.classList.remove('f2-hidden');
      }
    } catch (err) {
      const msg = mapTwoFAError(err, mode);
      formErrorEl.textContent = msg;
      formErrorEl.classList.remove('f2-hidden');
      notifyError(ctx, msg);
    } finally {
      submitBtn.disabled = false;
      submitBtn.textContent = '验证并登录';
    }
  });
}

export const Page = {
  title: '两步验证',
  render: renderTwoFA,
};

export default renderTwoFA;
