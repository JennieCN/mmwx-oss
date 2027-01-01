// boot.js —— 应用入口与路由壳启动器（F5）

import { MMClient } from './mmclient.js';
import { installClientRecovery } from './rpc-recovery.js';
import {
  createRouter,
  defaultHomeForRole,
  readStoredUser,
  writeStoredUser,
  clearAuthStorage,
  resolveUserRole,
} from './router.js';
import { dismissAllModals, escapeHtml, isAuthExpiredError, toast } from './ui.js';

const OP_SETUP_STATUS = '6aef8420eb880008';
const OP_USER_OVERVIEW = '33eec771d7c4427d';

const appEl = document.getElementById('app');
let unhandledRejectionBound = false;
let activeUnauthorizedHandler = null;
let activeRouter = null;

async function resolveSetupState(client) {
  await client.ensureSession();
  const res = await client.call(OP_SETUP_STATUS, null, { scope: 'user' });
  return Boolean(res?.data?.needs_setup === true);
}

async function hydrateAndValidateUser(client) {
  if (!client.token) return null;
  const existing = readStoredUser();
  try {
    const res = await client.call(OP_USER_OVERVIEW, null, { scope: 'user' });
    if (res?.data && res.data.username) {
      return writeStoredUser({
        ...(existing || {}),
        username: res.data.username,
        role: res.data.role || (res.data.is_admin ? 'admin' : 'user'),
        is_admin: res.data.role === 'admin' || res.data.is_admin === true,
      });
    }
  } catch (err) {
    if (isAuthExpiredError(err)) {
      clearAuthStorage(client);
      return null;
    }
  }
  return existing;
}

async function boot() {
  if (activeRouter) {
    activeRouter.destroy();
    activeRouter = null;
  }
  const client = installClientRecovery(new MMClient());
  let needsSetup = false;
  let router = null;
  let lastUnauthorizedAt = 0;

  const handleUnauthorized = (err) => {
    if (err && !isAuthExpiredError(err)) return;
    dismissAllModals();
    const hadToken = Boolean(client.token);
    clearAuthStorage(client);
    const now = Date.now();
    if (hadToken && now - lastUnauthorizedAt > 1500) {
      lastUnauthorizedAt = now;
      toast('登录已过期，请重新登录', 'warning');
    }
    if (router) {
      router.navigate('#/login');
    }
  };

  const onAuthLogin = (loginData) => {
    const user = writeStoredUser(loginData);
    const role = resolveUserRole(user, Boolean(client.token));
    toast(`登录成功，欢迎 ${user?.username || ''}`, 'success');
    if (router) {
      router.navigate(defaultHomeForRole(role));
    }
  };

  const onAuthComplete = () => {
    needsSetup = false;
    toast('初始管理员创建成功，请登录', 'success');
    if (router) {
      router.navigate('#/login');
    }
  };

  try {
    await client.ensureSession();
    needsSetup = await resolveSetupState(client);
    if (!needsSetup) {
      await hydrateAndValidateUser(client);
    }

    router = createRouter({
      appEl,
      client,
      getNeedsSetup: () => needsSetup,
      onAuthLogin,
      onAuthComplete,
      onUnauthorized: handleUnauthorized,
    });
    activeRouter = router;

    if (typeof window !== 'undefined') {
      activeUnauthorizedHandler = handleUnauthorized;
      window.__mmwxRouter = router;
      window.__mmwxShowLogin = () => handleUnauthorized();
      if (!unhandledRejectionBound) {
        unhandledRejectionBound = true;
        window.addEventListener('unhandledrejection', (event) => {
          const err = event?.reason;
          if (isAuthExpiredError(err) && typeof activeUnauthorizedHandler === 'function') {
            event.preventDefault();
            activeUnauthorizedHandler(err);
          }
        });
      }
    }

    await router.start();
  } catch (err) {
    if (activeRouter) {
      activeRouter.destroy();
      activeRouter = null;
    }
    const msg = String(err && err.message ? err.message : err);
    appEl.innerHTML = `
      <div class="boot-loading" style="flex-direction:column;gap:12px;color:#fca5a5;">
        <div>控制台初始化失败：${escapeHtml(msg)}</div>
        <button type="button" class="ui-btn ui-btn-sm" id="mmwx-boot-retry">重试</button>
      </div>
    `;
    document.getElementById('mmwx-boot-retry')?.addEventListener('click', () => boot());
  }
}

boot();
