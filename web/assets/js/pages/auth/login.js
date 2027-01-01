// login.js —— 登录页（F2）

export const OP_LOGIN = '28ec3383085586ea';
export const OP_BRANDING = '1e9a7bc3bbac9b61';
export const OP_CAPTCHA_CONFIG = 'e84a3c1a795d55be';
export const OP_PUBLIC_DOMAIN_CHECK = 'af27c2a2aa96215b';
export const OP_PUBLIC_PANEL_CONFIG = '178178240b76b6b5';
export const OP_PUBLIC_PANEL_DOMAIN = '1cc154aa90bce5bd';

export const DEFAULT_BRAND_TITLE = 'MMWX OSS 控制台';
export const DEFAULT_BRAND_SUBTITLE = '安全接入与节点管理控制台';

/**
 * 解析 branding 响应，保留默认回退。
 */
export function extractBrandingInfo(data) {
  if (!data || typeof data !== 'object') {
    return { title: DEFAULT_BRAND_TITLE, subtitle: DEFAULT_BRAND_SUBTITLE };
  }
  const rawTitle = typeof data.title === 'string' && data.title.trim()
    ? data.title.trim()
    : (typeof data.name === 'string' && data.name.trim() ? data.name.trim() : '');
  const title = rawTitle && rawTitle !== 'MMWX' ? rawTitle : DEFAULT_BRAND_TITLE;
  const subtitle = typeof data.subtitle === 'string' && data.subtitle.trim()
    ? data.subtitle.trim()
    : DEFAULT_BRAND_SUBTITLE;
  return { title, subtitle };
}

/**
 * 判断 captcha-config 是否启用验证码。
 */
export function isCaptchaEnabled(cfg) {
  return Boolean(cfg && cfg.enabled === true);
}

/**
 * 解析 public-panel-config 响应，提取面板名称、版本与开关状态。
 */
export function extractPanelConfigInfo(data) {
  const cfg = (data && typeof data === 'object' && data.config && typeof data.config === 'object')
    ? data.config
    : (data && typeof data === 'object' ? data : {});
  const rawName = typeof cfg.panel_name === 'string' ? cfg.panel_name.trim() : '';
  const panelName = rawName && rawName !== 'MMWX' ? rawName : '';
  const version = typeof cfg.version === 'string' ? cfg.version.trim() : '';
  return {
    panelName,
    version,
    captchaEnabled: Boolean(cfg.captcha_enabled),
    allowRegister: Boolean(cfg.allow_register),
  };
}

/**
 * 汇总登录页公开配置与域名检查状态文本。
 */
export function formatPanelMetaText({ version = '', panelDomain = '', domainCheck = null } = {}) {
  const parts = [];
  if (version) {
    parts.push(`版本 ${version}`);
  }
  if (panelDomain) {
    parts.push(`域名 ${panelDomain}`);
  }
  if (domainCheck && typeof domainCheck === 'object') {
    if (domainCheck.allowed === false) {
      parts.push('当前域名未授权访问');
    } else if (domainCheck.valid === true && domainCheck.domain) {
      parts.push(`访问校验通过 (${domainCheck.domain})`);
    }
  }
  return parts.join(' · ');
}

/**
 * 判断登录响应是否要求进入 2FA 二次验证。
 */
export function requiresTwoFactor(data) {
  if (!data || typeof data !== 'object') return false;
  if (data.requires_2fa === true || data.two_factor_required === true) return true;
  if (data.two_factor_token && !data.token) return true;
  return false;
}

/**
 * 校验登录表单，返回 { valid, values, errors }。
 */
export function validateLoginForm(input = {}) {
  const username = typeof input.username === 'string' ? input.username.trim() : '';
  const password = typeof input.password === 'string' ? input.password : '';
  const captchaEnabled = Boolean(input.captchaEnabled);
  const captchaToken = typeof input.captchaToken === 'string' ? input.captchaToken.trim() : '';

  const errors = {};
  if (!username) {
    errors.username = '请输入用户名';
  }
  if (!password) {
    errors.password = '请输入密码';
  }
  if (captchaEnabled && !captchaToken) {
    errors.captcha_token = '请输入验证码';
  }

  return {
    valid: Object.keys(errors).length === 0,
    values: {
      username,
      password,
      ...(captchaEnabled && captchaToken ? { turnstile_token: captchaToken } : {}),
    },
    errors,
  };
}

/**
 * 将登录错误映射为中文提示。
 */
export function mapAuthError(err) {
  if (!err) return '登录失败，请稍后重试';
  const httpStatus = Number(err.httpStatus || err.status || err.code || 0);
  if (httpStatus === 401) {
    return '用户名或密码错误';
  }
  if (httpStatus === 429) {
    return '尝试次数过多，请稍后再试';
  }
  if (httpStatus === 400) {
    return '请填写完整的登录信息';
  }
  return String(err.message || err.msg || '登录失败，请稍后重试');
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

export function renderLogin(container, ctx = {}) {
  const { client, onLogin, onRequireTwoFA } = ctx;
  let captchaEnabled = false;
  let disposed = false;

  container.innerHTML = `
    <div class="f2-auth-wrap">
      <div class="f2-card">
        <div class="f2-brand">
          <div class="f2-brand-icon" aria-hidden="true">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <rect x="3" y="11" width="18" height="11" rx="2" ry="2"/>
              <path d="M7 11V7a5 5 0 0 1 10 0v4"/>
            </svg>
          </div>
          <h1 class="f2-brand-title" data-role="brand-title">${DEFAULT_BRAND_TITLE}</h1>
          <p class="f2-brand-subtitle" data-role="brand-subtitle">${DEFAULT_BRAND_SUBTITLE}</p>
        </div>

        <form class="f2-form" data-role="login-form" novalidate>
          <div class="f2-field">
            <label class="f2-label" for="f2-login-username">用户名</label>
            <input id="f2-login-username" name="username" class="f2-input" type="text" autocomplete="username" placeholder="请输入用户名" />
            <div class="f2-field-error" data-err="username"></div>
          </div>

          <div class="f2-field">
            <label class="f2-label" for="f2-login-password">密码</label>
            <input id="f2-login-password" name="password" class="f2-input" type="password" autocomplete="current-password" placeholder="请输入密码" />
            <div class="f2-field-error" data-err="password"></div>
          </div>

          <div class="f2-field f2-hidden" data-role="captcha-box">
            <label class="f2-label" for="f2-login-captcha">人机验证码</label>
            <input id="f2-login-captcha" name="captcha_token" class="f2-input" type="text" autocomplete="off" placeholder="请输入验证码" />
            <div class="f2-field-error" data-err="captcha_token"></div>
          </div>

          <div class="f2-inline-error f2-hidden" data-role="form-error"></div>
          <div class="f2-inline-success f2-hidden" data-role="form-success"></div>

          <div class="f2-actions">
            <button type="submit" class="f2-btn" data-role="submit-btn">登录</button>
          </div>
        </form>
        <div class="f2-panel-meta f2-hidden" data-role="panel-meta"></div>
      </div>
    </div>
  `;

  const form = container.querySelector('[data-role="login-form"]');
  const brandTitleEl = container.querySelector('[data-role="brand-title"]');
  const brandSubEl = container.querySelector('[data-role="brand-subtitle"]');
  const captchaBoxEl = container.querySelector('[data-role="captcha-box"]');
  const formErrorEl = container.querySelector('[data-role="form-error"]');
  const formSuccessEl = container.querySelector('[data-role="form-success"]');
  const submitBtn = container.querySelector('[data-role="submit-btn"]');
  const panelMetaEl = container.querySelector('[data-role="panel-meta"]');

  const panelMetaState = {
    version: '',
    panelDomain: '',
    domainCheck: null,
  };

  function refreshPanelMeta() {
    if (!panelMetaEl) return;
    const text = formatPanelMetaText(panelMetaState);
    panelMetaEl.textContent = text;
    panelMetaEl.classList.toggle('f2-hidden', !text);
    const denied = Boolean(panelMetaState.domainCheck && panelMetaState.domainCheck.allowed === false);
    panelMetaEl.classList.toggle('is-warn', denied);
  }

  // 异步拉取站点品牌、公开配置、面板域名、域名检查与验证码配置（失败时静默保持默认，不阻塞登录）
  if (client) {
    client.call(OP_BRANDING, null, { scope: 'user' })
      .then((res) => {
        if (disposed || !container.isConnected) return;
        const info = extractBrandingInfo(res?.data);
        brandTitleEl.textContent = info.title;
        brandSubEl.textContent = info.subtitle;
      })
      .catch(() => {});

    client.call(OP_CAPTCHA_CONFIG, null, { scope: 'user' })
      .then((res) => {
        if (disposed || !container.isConnected) return;
        captchaEnabled = isCaptchaEnabled(res?.data);
        captchaBoxEl.classList.toggle('f2-hidden', !captchaEnabled);
      })
      .catch(() => {});

    client.call(OP_PUBLIC_PANEL_CONFIG, null, { scope: 'user' })
      .then((res) => {
        if (disposed || !container.isConnected) return;
        const cfg = extractPanelConfigInfo(res?.data);
        if (cfg.panelName && brandTitleEl.textContent === DEFAULT_BRAND_TITLE) {
          brandTitleEl.textContent = cfg.panelName;
        }
        if (cfg.captchaEnabled && !captchaEnabled) {
          captchaEnabled = true;
          captchaBoxEl.classList.toggle('f2-hidden', false);
        }
        panelMetaState.version = cfg.version;
        refreshPanelMeta();
      })
      .catch(() => {});

    client.call(OP_PUBLIC_PANEL_DOMAIN, null, { scope: 'user' })
      .then((res) => {
        if (disposed || !container.isConnected) return;
        const domain = typeof res?.data?.domain === 'string' ? res.data.domain.trim() : '';
        if (domain) {
          panelMetaState.panelDomain = domain;
          refreshPanelMeta();
        }
      })
      .catch(() => {});

    const currentHost = (typeof window !== 'undefined' && window.location && typeof window.location.hostname === 'string')
      ? window.location.hostname
      : '';
    client.call(OP_PUBLIC_DOMAIN_CHECK, { domain: currentHost }, { scope: 'user' })
      .then((res) => {
        if (disposed || !container.isConnected) return;
        panelMetaState.domainCheck = res?.data || null;
        refreshPanelMeta();
      })
      .catch(() => {});
  }

  function clearErrors() {
    formErrorEl.textContent = '';
    formErrorEl.classList.add('f2-hidden');
    formSuccessEl.textContent = '';
    formSuccessEl.classList.add('f2-hidden');
    for (const name of ['username', 'password', 'captcha_token']) {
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

  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    clearErrors();

    const checked = validateLoginForm({
      username: form.username.value,
      password: form.password.value,
      captchaEnabled,
      captchaToken: form.captcha_token.value,
    });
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
      const res = await client.call(OP_LOGIN, checked.values, { scope: 'user' });
      if (res.code !== 0) {
        formErrorEl.textContent = res.msg || '登录失败';
        formErrorEl.classList.remove('f2-hidden');
        return;
      }

      const data = res.data || {};
      if (requiresTwoFactor(data)) {
        // 2FA 未完成前绝不写入 client.token，防止刷新绕过两步验证
        disposed = true;
        const twoFactorToken = typeof data.two_factor_token === 'string' ? data.two_factor_token : '';
        const twofaParams = {
          twoFactorToken,
          username: checked.values.username,
          // 有 two_factor_token 时不再携带明文密码；仅对未下发 token 的旧后端做降级兼容
          ...(twoFactorToken ? {} : { password: checked.values.password }),
          loginResult: data,
        };
        if (typeof onRequireTwoFA === 'function') {
          onRequireTwoFA(twofaParams);
        } else if (typeof window !== 'undefined' && window.__mmwxAuth?.showTwoFA) {
          window.__mmwxAuth.showTwoFA(container, { ...ctx, ...twofaParams });
        }
        return;
      }

      if (data.token) {
        client.token = data.token;
      }

      disposed = true;
      if (typeof onLogin === 'function') {
        onLogin(data);
      } else if (typeof window !== 'undefined' && typeof window.__mmwxAuth?.onLogin === 'function') {
        window.__mmwxAuth.onLogin(data);
      } else {
        formSuccessEl.textContent = `登录成功，欢迎回来：${data.username || checked.values.username}`;
        formSuccessEl.classList.remove('f2-hidden');
      }
    } catch (err) {
      const msg = mapAuthError(err);
      formErrorEl.textContent = msg;
      formErrorEl.classList.remove('f2-hidden');
      notifyError(ctx, msg);
    } finally {
      submitBtn.disabled = false;
      submitBtn.textContent = '登录';
    }
  });
}

export const Page = {
  title: '登录',
  render: renderLogin,
};

export default renderLogin;
