// setup.js —— 系统初始化向导页（F2）

export const OP_SETUP_STATUS = '6aef8420eb880008';
export const OP_SETUP_CREATE_ADMIN = 'af571db73f44f298';

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

/**
 * 校验初始化管理员表单，返回 { valid, values, errors }。
 */
export function validateSetupForm(input = {}) {
  const username = typeof input.username === 'string' ? input.username.trim() : '';
  const password = typeof input.password === 'string' ? input.password : '';
  const nickname = typeof input.nickname === 'string' ? input.nickname.trim() : '';
  const email = typeof input.email === 'string' ? input.email.trim() : '';

  const errors = {};
  if (!username) {
    errors.username = '请输入管理员用户名';
  }
  if (!password) {
    errors.password = '请输入管理员密码';
  }
  if (email && !EMAIL_RE.test(email)) {
    errors.email = '邮箱格式不正确';
  }

  return {
    valid: Object.keys(errors).length === 0,
    values: { username, password, nickname, email },
    errors,
  };
}

/**
 * 将后端初始化错误映射为中文提示。
 */
export function mapSetupError(err) {
  if (!err) return '初始化失败，请稍后重试';
  const httpStatus = Number(err.httpStatus || err.status || err.code || 0);
  const rawMsg = String(err.message || err.msg || '');
  if (httpStatus === 403) {
    return rawMsg || '系统已初始化，无法重复创建初始管理员';
  }
  if (httpStatus === 400) {
    if (rawMsg.includes('username and password')) {
      return '请填写用户名和密码';
    }
    return rawMsg || '请求参数无效，请检查输入';
  }
  if (httpStatus === 429) {
    return '请求过于频繁，请稍后再试';
  }
  return rawMsg || '初始化失败，请稍后重试';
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

export function renderSetup(container, ctx = {}) {
  const { client, onComplete, autoRedirect = true } = ctx;
  let redirectTimer = null;

  container.innerHTML = `
    <div class="f2-auth-wrap">
      <div class="f2-card">
        <div class="f2-brand">
          <div class="f2-brand-icon" aria-hidden="true">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M12 2L2 7l10 5 10-5-10-5z"/>
              <path d="M2 17l10 5 10-5"/>
              <path d="M2 12l10 5 10-5"/>
            </svg>
          </div>
          <h1 class="f2-brand-title">MMWX OSS 控制台</h1>
          <p class="f2-brand-subtitle">首次启动初始化 · 创建管理员账号</p>
        </div>

        <div class="f2-steps" data-role="steps">
          <span class="f2-step is-active" data-step="1">1. 管理员账号</span>
          <span class="f2-step" data-step="2">2. 初始化完成</span>
        </div>

        <form class="f2-form" data-role="step1" novalidate>
          <div class="f2-field">
            <label class="f2-label" for="f2-setup-username">用户名<span class="f2-required">*</span></label>
            <input id="f2-setup-username" name="username" class="f2-input" type="text" autocomplete="username" placeholder="请输入管理员用户名" />
            <div class="f2-field-error" data-err="username"></div>
          </div>

          <div class="f2-field">
            <label class="f2-label" for="f2-setup-password">密码<span class="f2-required">*</span></label>
            <input id="f2-setup-password" name="password" class="f2-input" type="password" autocomplete="new-password" placeholder="请输入管理员密码" />
            <div class="f2-field-error" data-err="password"></div>
          </div>

          <div class="f2-field">
            <label class="f2-label" for="f2-setup-nickname">昵称（选填）</label>
            <input id="f2-setup-nickname" name="nickname" class="f2-input" type="text" placeholder="例如：系统管理员" />
            <div class="f2-field-error" data-err="nickname"></div>
          </div>

          <div class="f2-field">
            <label class="f2-label" for="f2-setup-email">邮箱（选填）</label>
            <input id="f2-setup-email" name="email" class="f2-input" type="email" autocomplete="email" placeholder="admin@example.com" />
            <div class="f2-field-error" data-err="email"></div>
          </div>

          <div class="f2-inline-error f2-hidden" data-role="form-error"></div>

          <div class="f2-actions">
            <button type="submit" class="f2-btn" data-role="submit-btn">创建管理员并完成初始化</button>
          </div>
        </form>

        <div class="f2-done-box f2-hidden" data-role="step2">
          <div class="f2-done-badge" aria-hidden="true">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
              <polyline points="20 6 9 17 4 12"/>
            </svg>
          </div>
          <div class="f2-inline-success" data-role="done-msg">管理员账号已创建，正在前往登录页…</div>
          <button type="button" class="f2-btn" style="width:100%" data-role="go-login-btn">进入登录</button>
        </div>
      </div>
    </div>
  `;

  const form = container.querySelector('[data-role="step1"]');
  const step2El = container.querySelector('[data-role="step2"]');
  const stepBadge1 = container.querySelector('[data-step="1"]');
  const stepBadge2 = container.querySelector('[data-step="2"]');
  const formErrorEl = container.querySelector('[data-role="form-error"]');
  const submitBtn = container.querySelector('[data-role="submit-btn"]');
  const doneMsgEl = container.querySelector('[data-role="done-msg"]');
  const goLoginBtn = container.querySelector('[data-role="go-login-btn"]');

  const fieldNames = ['username', 'password', 'nickname', 'email'];

  function clearErrors() {
    formErrorEl.textContent = '';
    formErrorEl.classList.add('f2-hidden');
    for (const name of fieldNames) {
      const input = form.querySelector(`[name="${name}"]`);
      const errEl = form.querySelector(`[data-err="${name}"]`);
      if (input) input.classList.remove('is-invalid');
      if (errEl) errEl.textContent = '';
    }
  }

  function showFieldErrors(errors) {
    for (const [name, msg] of Object.entries(errors)) {
      const input = form.querySelector(`[name="${name}"]`);
      const errEl = form.querySelector(`[data-err="${name}"]`);
      if (input) input.classList.add('is-invalid');
      if (errEl) errEl.textContent = msg;
    }
  }

  function goToLogin(createdData) {
    if (redirectTimer) {
      clearTimeout(redirectTimer);
      redirectTimer = null;
    }
    if (typeof onComplete === 'function') {
      onComplete(createdData);
    } else if (typeof window !== 'undefined' && window.__mmwxAuth?.showLogin) {
      window.__mmwxAuth.showLogin(container, ctx);
    }
  }

  goLoginBtn.addEventListener('click', () => goToLogin());

  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    clearErrors();

    const rawValues = {
      username: form.username.value,
      password: form.password.value,
      nickname: form.nickname.value,
      email: form.email.value,
    };

    const checked = validateSetupForm(rawValues);
    if (!checked.valid) {
      showFieldErrors(checked.errors);
      return;
    }

    if (!client) {
      formErrorEl.textContent = '客户端未就绪';
      formErrorEl.classList.remove('f2-hidden');
      return;
    }

    submitBtn.disabled = true;
    submitBtn.textContent = '处理中…';

    try {
      const res = await client.call(OP_SETUP_CREATE_ADMIN, checked.values, { scope: 'user' });
      if (res.code !== 0) {
        formErrorEl.textContent = res.msg || '初始化失败';
        formErrorEl.classList.remove('f2-hidden');
        return;
      }

      stepBadge1.classList.remove('is-active');
      stepBadge1.classList.add('is-done');
      stepBadge2.classList.add('is-active');
      form.classList.add('f2-hidden');
      step2El.classList.remove('f2-hidden');
      const createdName = res.data?.username || checked.values.username;
      doneMsgEl.textContent = autoRedirect
        ? `管理员「${createdName}」已创建成功，即将自动进入登录页…`
        : `管理员「${createdName}」已创建成功，请点击下方按钮登录。`;

      if (autoRedirect) {
        redirectTimer = setTimeout(() => goToLogin(res.data), 1200);
      }
    } catch (err) {
      const msg = mapSetupError(err);
      formErrorEl.textContent = msg;
      formErrorEl.classList.remove('f2-hidden');
      notifyError(ctx, msg);
    } finally {
      submitBtn.disabled = false;
      submitBtn.textContent = '创建管理员并完成初始化';
    }
  });
}

export const Page = {
  title: '系统初始化',
  render: renderSetup,
};

export default renderSetup;
