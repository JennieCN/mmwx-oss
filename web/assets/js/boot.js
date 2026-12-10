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
import { toast } from './ui.js';

const OP_SETUP_STATUS = '6aef8420eb880008';
const OP_USER_OVERVIEW = '33eec771d7c4427d';

const appEl = document.getElementById('app');

async function resolveSetupState(client, authCtx, authModPromise) {
  try {
    const authMod = authModPromise ? await authModPromise : await import('./pages/auth/index.js');
    if (authMod && typeof authMod.resolveEntry === 'function') {
      // 传入离屏容器，仅复用 F2 的 ensureSession + setup-status 判定，避免覆盖已登录态视图
      const probeContainer = typeof document !== 'undefined' ? document.createElement('div') : null;
      const entry = await authMod.resolveEntry(client, probeContainer, authCtx);
      if (entry && entry.view === 'setup') return true;
      if (entry && entry.view === 'login') return false;
    }
  } catch {
    // 若 F2 模块未就绪或加载失败，降级直连 setup-status
  }

  await client.ensureSession();
  const res = await client.call(OP_SETUP_STATUS, null, { scope: 'user' });
  return Boolean(res?.data?.needs_setup === true);
}

async function hydrateUserIfMissing(client) {
  if (!client.token) return null;
  const existing = readStoredUser();
  if (existing && existing.username) return existing;
  try {
    const res = await client.call(OP_USER_OVERVIEW, null, { scope: 'user' });
    if (res?.data && res.data.username) {
      return writeStoredUser(res.data);
    }
  } catch (err) {
    if (err && err.httpStatus === 401) {
      clearAuthStorage(client);
      return null;
    }
  }
  return existing;
}

async function boot() {
  const client = installClientRecovery(new MMClient());
  let needsSetup = false;
  let router = null;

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
    // 与安全通道握手并行预加载认证模块，缩短首屏串行等待链
    const authModPromise = import('./pages/auth/index.js').catch(() => null);
    await client.ensureSession();
    needsSetup = await resolveSetupState(client, { onLogin: onAuthLogin, onComplete: onAuthComplete }, authModPromise);
    if (!needsSetup) {
      await hydrateUserIfMissing(client);
    }

    router = createRouter({
      appEl,
      client,
      getNeedsSetup: () => needsSetup,
      onAuthLogin,
      onAuthComplete,
    });

    if (typeof window !== 'undefined') {
      window.__mmwxShowLogin = () => router.navigate('#/login');
      window.__mmwxRouter = router;
    }

    await router.start();
  } catch (err) {
    const msg = String(err && err.message ? err.message : err);
    appEl.innerHTML = `
      <div class="boot-loading" style="flex-direction:column;gap:12px;color:#fca5a5;">
        <div>控制台初始化失败：${msg.replace(/</g, '&lt;')}</div>
        <button type="button" class="ui-btn ui-btn-sm" id="mmwx-boot-retry">重试</button>
      </div>
    `;
    document.getElementById('mmwx-boot-retry')?.addEventListener('click', () => boot());
  }
}

boot();
