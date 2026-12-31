// router.js —— MMWX OSS 控制台 Hash 路由与权限守卫（F5）

import { renderShell } from './pages/shell/layout.js';
import { resetClientSession } from './rpc-recovery.js';
import { dismissAllModals, isAuthExpiredError, toast } from './ui.js';

export const USER_STORAGE_KEY = 'mmwx_user';
export const TOKEN_STORAGE_KEY = 'mmwx_token';

export const ROUTES = [
  {
    path: '#/login',
    title: '登录',
    roles: ['public'],
    shell: false,
    loader: () => import('./pages/auth/index.js'),
  },
  {
    path: '#/setup',
    title: '初始化向导',
    roles: ['public'],
    shell: false,
    loader: () => import('./pages/auth/index.js'),
  },
  {
    path: '#/admin/dashboard',
    title: '概览',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/dashboard/index.js'),
  },
  {
    path: '#/admin/nodes',
    title: '节点管理',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/nodes/index.js'),
  },
  {
    path: '#/admin/forward',
    title: '转发链',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/forward/index.js'),
  },
  {
    path: '#/admin/xray',
    title: 'Xray 服务器',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/xray/index.js'),
  },
  {
    path: '#/admin/certs',
    title: '证书管理',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/certs/index.js'),
  },
  {
    path: '#/admin/users',
    title: '用户管理',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/users/index.js'),
  },
  {
    path: '#/admin/packages',
    title: '套餐管理',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/packages/index.js'),
  },
  {
    path: '#/admin/subscriptions',
    title: '订阅管理',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/subscriptions/index.js'),
  },
  {
    path: '#/admin/templates',
    title: '规则模板',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/templates/index.js'),
  },
  {
    path: '#/admin/traffic',
    title: '流量统计',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/traffic/index.js'),
  },
  {
    path: '#/admin/operations',
    title: '运营与规则',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/operations/index.js'),
  },
  {
    path: '#/admin/federation',
    title: '远程与联邦',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/federation/index.js'),
  },
  {
    path: '#/admin/security',
    title: '安全与基础设施',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/security/index.js'),
  },
  {
    path: '#/admin/agents',
    title: 'Agent 系统',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/agents/index.js'),
  },
  {
    path: '#/admin/master',
    title: '主控状态',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/master/index.js'),
  },
  {
    path: '#/admin/system-ext',
    title: '系统扩展',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/system-ext/index.js'),
  },
  {
    path: '#/admin/settings',
    title: '系统设置',
    roles: ['admin'],
    shell: true,
    loader: () => import('./pages/settings/index.js'),
  },
  {
    path: '#/user',
    title: '我的概览',
    roles: ['user', 'admin'],
    shell: true,
    loader: () => import('./pages/user/home.js'),
  },
  {
    path: '#/user/forward',
    title: '我的转发',
    roles: ['user', 'admin'],
    shell: true,
    loader: () => import('./pages/user/forward.js'),
  },
  {
    path: '#/profile',
    title: '个人资料',
    roles: ['user', 'admin'],
    shell: true,
    loader: () => import('./pages/profile/index.js'),
  },
];

export function normalizeHash(hash) {
  const raw = String(hash || '').trim();
  if (!raw || raw === '#' || raw === '#/') return '#/';
  const noQuery = raw.split('?')[0];
  const withHash = noQuery.startsWith('#') ? noQuery : `#${noQuery}`;
  const normalized = withHash.length > 2 && withHash.endsWith('/') ? withHash.slice(0, -1) : withHash;
  if (normalized === '#/admin') return '#/admin/dashboard';
  return normalized;
}

export function matchRoute(hash, routes = ROUTES) {
  const path = normalizeHash(hash);
  return routes.find((r) => r.path === path) || null;
}

export function resolveUserRole(user, hasToken = true) {
  if (!hasToken) return 'guest';
  if (user && (user.role === 'admin' || user.is_admin === true)) {
    return 'admin';
  }
  return 'user';
}

export function defaultHomeForRole(role) {
  return role === 'admin' ? '#/admin/dashboard' : '#/user';
}

export function guardRoute({ hash, token, user, needsSetup = false, routes = ROUTES }) {
  const path = normalizeHash(hash);
  const hasToken = Boolean(token && String(token).trim());
  const role = resolveUserRole(user, hasToken);

  if (needsSetup) {
    if (path !== '#/setup') {
      return { allow: false, redirect: '#/setup' };
    }
    const setupRoute = matchRoute('#/setup', routes);
    return { allow: true, route: setupRoute };
  }

  if (path === '#/setup') {
    return { allow: false, redirect: hasToken ? defaultHomeForRole(role) : '#/login' };
  }

  const route = matchRoute(path, routes);
  if (!route) {
    return { allow: false, redirect: hasToken ? defaultHomeForRole(role) : '#/login' };
  }

  if (route.roles.includes('public')) {
    if (hasToken && path === '#/login') {
      return { allow: false, redirect: defaultHomeForRole(role) };
    }
    return { allow: true, route };
  }

  if (!hasToken) {
    return { allow: false, redirect: '#/login' };
  }

  if (!route.roles.includes(role)) {
    if (role !== 'admin' && path.startsWith('#/admin')) {
      return { allow: false, redirect: '#/user' };
    }
    return { allow: false, redirect: defaultHomeForRole(role) };
  }

  return { allow: true, route };
}

export function readStoredUser() {
  if (typeof localStorage === 'undefined') return null;
  try {
    const raw = localStorage.getItem(USER_STORAGE_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw);
    return parsed && typeof parsed === 'object' ? parsed : null;
  } catch {
    return null;
  }
}

export function writeStoredUser(data) {
  if (typeof localStorage === 'undefined' || !data || typeof data !== 'object') return null;
  const existing = readStoredUser() || {};
  const role = data.role || (data.is_admin ? 'admin' : existing.role || 'user');
  const userObj = {
    username: data.username ?? existing.username ?? '',
    nickname: data.nickname ?? existing.nickname ?? '',
    email: data.email ?? existing.email ?? '',
    avatar_url: data.avatar_url ?? existing.avatar_url ?? '',
    role,
    is_admin: role === 'admin' || data.is_admin === true,
  };
  try {
    localStorage.setItem(USER_STORAGE_KEY, JSON.stringify(userObj));
  } catch {
    // ignore storage quota errors
  }
  return userObj;
}

export function clearAuthStorage(client) {
  if (client) {
    client.token = '';
  }
  if (typeof localStorage !== 'undefined') {
    try {
      localStorage.removeItem(TOKEN_STORAGE_KEY);
      localStorage.removeItem(USER_STORAGE_KEY);
    } catch {
      // ignore
    }
  }
}

function renderModuleFallback(container, route, err) {
  const msg = err && err.message ? err.message : '模块尚未交付或加载异常';
  container.innerHTML = '';
  const card = document.createElement('div');
  card.className = 'ui-placeholder-card';

  const title = document.createElement('h3');
  title.textContent = '该模块加载失败';

  const detail = document.createElement('p');
  detail.className = 'ui-page-desc';
  detail.textContent = `页面「${route.title}」（${route.path}）暂时不可用：${msg}`;

  const retryBtn = document.createElement('button');
  retryBtn.type = 'button';
  retryBtn.className = 'ui-btn ui-btn-sm';
  retryBtn.textContent = '重新尝试';
  retryBtn.addEventListener('click', () => {
    window.dispatchEvent(new HashChangeEvent('hashchange'));
  });

  card.append(title, detail, retryBtn);
  container.appendChild(card);
}

export function createRouter({ appEl, client, getNeedsSetup, onAuthLogin, onAuthComplete, onUnauthorized }) {
  let shellHandle = null;
  let currentHash = '';
  let renderSeq = 0;

  function navigate(hash) {
    const target = normalizeHash(hash);
    if (window.location.hash !== target) {
      window.location.hash = target;
    } else {
      handleHashChange();
    }
  }

  function handleUnauthorized(err) {
    if (err && !isAuthExpiredError(err)) return;
    if (typeof onUnauthorized === 'function') {
      onUnauthorized(err);
      return;
    }
    dismissAllModals();
    clearAuthStorage(client);
    toast('登录已过期，请重新登录', 'warning');
    navigate('#/login');
  }

  async function renderAuthRoute(route, seq) {
    if (shellHandle) {
      shellHandle.destroy();
      shellHandle = null;
    }
    try {
      const mod = await route.loader();
      if (seq !== renderSeq) return;
      if (route.path === '#/setup' && typeof mod.showSetup === 'function') {
        mod.showSetup(appEl, { client, onComplete: onAuthComplete });
        return;
      }
      if (route.path === '#/login' && typeof mod.showLogin === 'function') {
        mod.showLogin(appEl, { client, onLogin: onAuthLogin });
        return;
      }
      renderModuleFallback(appEl, route, new Error('认证模块导出缺失'));
    } catch (err) {
      if (seq !== renderSeq) return;
      renderModuleFallback(appEl, route, err);
    }
  }

  async function renderShellRoute(route, seq) {
    const user = readStoredUser() || { username: '用户', role: 'user', is_admin: false };
    if (!shellHandle) {
      shellHandle = renderShell(appEl, {
        user,
        activePath: route.path,
        pageTitle: route.title,
        onRefresh: () => handleHashChange(),
        onLogout: () => {
          dismissAllModals();
          clearAuthStorage(client);
          resetClientSession(client);
          toast('已退出登录', 'info');
          navigate('#/login');
        },
      });
    } else {
      shellHandle.setUser(user);
      shellHandle.setActive(route.path);
      shellHandle.setTitle(route.title);
    }

    const container = shellHandle.contentEl;
    container.innerHTML = '<div class="ui-skeleton-list"><div class="ui-skeleton-bar"></div><div class="ui-skeleton-bar"></div><div class="ui-skeleton-bar" style="width:65%"></div></div>';

    try {
      const mod = await route.loader();
      if (seq !== renderSeq) return;
      const renderer = mod.default || mod.render || (mod.Page && mod.Page.render);
      if (typeof renderer !== 'function') {
        renderModuleFallback(container, route, new Error('页面模块未导出 render(container, ctx)'));
        return;
      }
      container.innerHTML = '';
      await renderer(container, {
        client,
        user,
        route,
        navigate,
        refresh: () => handleHashChange(),
        onLogin: () => handleUnauthorized(),
        onUnauthorized: (err) => handleUnauthorized(err),
      });
    } catch (err) {
      if (seq !== renderSeq) return;
      if (isAuthExpiredError(err)) {
        handleUnauthorized(err);
        return;
      }
      renderModuleFallback(container, route, err);
    }
  }

  async function handleHashChange() {
    dismissAllModals();
    const seq = ++renderSeq;
    const rawHash = window.location.hash;
    const user = readStoredUser();
    const needsSetup = typeof getNeedsSetup === 'function' ? Boolean(getNeedsSetup()) : false;
    const check = guardRoute({
      hash: rawHash,
      token: client.token,
      user,
      needsSetup,
      routes: ROUTES,
    });

    if (!check.allow) {
      if (normalizeHash(rawHash) !== check.redirect) {
        navigate(check.redirect);
      }
      return;
    }

    currentHash = check.route.path;
    document.title = `${check.route.title} - MMWX OSS 控制台`;

    if (check.route.shell) {
      await renderShellRoute(check.route, seq);
    } else {
      await renderAuthRoute(check.route, seq);
    }
  }

  function start() {
    window.addEventListener('hashchange', handleHashChange);
    return handleHashChange();
  }

  function destroy() {
    window.removeEventListener('hashchange', handleHashChange);
    if (shellHandle) {
      shellHandle.destroy();
      shellHandle = null;
    }
  }

  return {
    start,
    destroy,
    navigate,
    refresh: handleHashChange,
    getCurrentPath: () => currentHash,
  };
}
