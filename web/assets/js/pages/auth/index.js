// index.js —— 认证模块入口与路由衔接（F2）

import { renderSetup, OP_SETUP_STATUS } from './setup.js';
import { renderLogin } from './login.js';
import { renderTwoFA } from './twofa.js';

const STYLE_ID = 'f2-auth-style';
const STYLE_HREF = '/assets/js/pages/auth/style.css';

export function ensureAuthStyles() {
  if (typeof document === 'undefined') return;
  if (document.getElementById(STYLE_ID)) return;
  const existing = document.querySelector(`link[href="${STYLE_HREF}"]`);
  if (existing) return;
  const link = document.createElement('link');
  link.id = STYLE_ID;
  link.rel = 'stylesheet';
  link.href = STYLE_HREF;
  document.head.appendChild(link);
}

function sanitizeGlobalAuthCtx(ctx = {}) {
  const {
    password: _password,
    twoFactorToken: _twoFactorToken,
    loginResult: _loginResult,
    ...safeCtx
  } = ctx || {};
  return safeCtx;
}

function registerGlobalAuth(client, defaultContainer, defaultCtx = {}) {
  if (typeof window === 'undefined') return;
  const safeCtx = sanitizeGlobalAuthCtx(defaultCtx);
  const prevOnLogin = window.__mmwxAuth && typeof window.__mmwxAuth.onLogin === 'function'
    ? window.__mmwxAuth.onLogin
    : null;
  const onLogin = safeCtx.onLogin || prevOnLogin || null;

  const api = {
    client: client || window.__mmwxAuth?.client || null,
    onLogin,
    showSetup: (container, ctx) => showSetup(container || defaultContainer, { client: api.client, ...safeCtx, ...ctx }),
    showLogin: (container, ctx) => showLogin(container || defaultContainer, { client: api.client, ...safeCtx, ...ctx }),
    showTwoFA: (container, ctx) => showTwoFA(container || defaultContainer, { client: api.client, ...safeCtx, ...ctx }),
    resolveEntry: (c, container, ctx) => resolveEntry(c || api.client, container || defaultContainer, { ...safeCtx, ...ctx }),
  };

  window.__mmwxAuth = api;
  // 若路由壳已接管登录跳转（window.__mmwxRouter 存在），禁止覆盖 router 注册的 __mmwxShowLogin
  if (!window.__mmwxRouter || typeof window.__mmwxShowLogin !== 'function') {
    window.__mmwxShowLogin = (container, ctx) => api.showLogin(container, ctx);
  }
}

export function showSetup(container, ctx = {}) {
  ensureAuthStyles();
  const target = container || (typeof document !== 'undefined' ? document.getElementById('app') : null);
  if (!target) return;
  registerGlobalAuth(ctx.client, target, ctx);
  renderSetup(target, {
    ...ctx,
    onComplete: ctx.onComplete || (() => showLogin(target, ctx)),
  });
}

export function showLogin(container, ctx = {}) {
  ensureAuthStyles();
  const target = container || (typeof document !== 'undefined' ? document.getElementById('app') : null);
  if (!target) return;
  registerGlobalAuth(ctx.client, target, ctx);
  renderLogin(target, {
    ...ctx,
    onRequireTwoFA: ctx.onRequireTwoFA || ((twofaParams) => showTwoFA(target, { ...ctx, ...twofaParams })),
  });
}

export function showTwoFA(container, ctx = {}) {
  ensureAuthStyles();
  const target = container || (typeof document !== 'undefined' ? document.getElementById('app') : null);
  if (!target) return;
  const safeCtx = sanitizeGlobalAuthCtx(ctx);
  registerGlobalAuth(ctx.client, target, safeCtx);
  renderTwoFA(target, {
    ...ctx,
    onBack: ctx.onBack || (() => showLogin(target, safeCtx)),
  });
}

function renderConnectionError(container, message, onRetry) {
  container.innerHTML = `
    <div class="f2-auth-wrap">
      <div class="f2-card">
        <div class="f2-fatal-box">
          <div class="f2-fatal-icon" aria-hidden="true">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <circle cx="12" cy="12" r="10"/>
              <line x1="12" y1="8" x2="12" y2="12"/>
              <line x1="12" y1="16" x2="12.01" y2="16"/>
            </svg>
          </div>
          <h1 class="f2-brand-title">无法连接服务器</h1>
          <p class="f2-brand-subtitle" data-role="err-detail"></p>
          <button type="button" class="f2-btn" style="width:100%" data-role="retry-btn">重试</button>
        </div>
      </div>
    </div>
  `;
  const detailEl = container.querySelector('[data-role="err-detail"]');
  if (detailEl) {
    detailEl.textContent = message || '安全会话建立失败，请检查网络连接或服务状态后重试。';
  }
  const retryBtn = container.querySelector('[data-role="retry-btn"]');
  if (retryBtn) {
    retryBtn.addEventListener('click', () => {
      retryBtn.disabled = true;
      retryBtn.textContent = '处理中…';
      onRetry();
    });
  }
}

/**
 * 认证入口解析：建立安全会话并查询 setup-status，按需渲染初始化向导或登录页。
 */
export async function resolveEntry(client, container, ctx = {}) {
  ensureAuthStyles();
  const target = container || (typeof document !== 'undefined' ? document.getElementById('app') : null);
  const mergedCtx = { ...ctx, client };
  if (target) {
    registerGlobalAuth(client, target, mergedCtx);
  }

  try {
    await client.ensureSession();
    const res = await client.call(OP_SETUP_STATUS, null, { scope: 'user' });
    const data = res?.data || {};
    if (data.needs_setup === true) {
      if (target) showSetup(target, mergedCtx);
      return { view: 'setup', data };
    }
    if (target) showLogin(target, mergedCtx);
    return { view: 'login', data };
  } catch (err) {
    const msg = err && err.message ? String(err.message) : '无法连接服务器';
    if (target) {
      renderConnectionError(target, msg, () => resolveEntry(client, target, ctx));
    }
    return { view: 'error', error: err };
  }
}

export { renderSetup, renderLogin, renderTwoFA };
