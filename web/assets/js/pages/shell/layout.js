// layout.js —— 应用壳（分组侧边栏 + 顶栏 + 主题切换 + 移动端抽屉导航）（G5）

import { escapeHtml } from '../../ui.js';
import { svgIcon } from '../../icons.js';

export const THEME_STORAGE_KEY = 'mmwx_theme';

export const ADMIN_NAV_ITEMS = [
  {
    group: '概览',
    items: [
      { path: '#/admin/dashboard', label: '概览', icon: 'dashboard' },
    ],
  },
  {
    group: '网络与节点',
    items: [
      { path: '#/admin/nodes', label: '节点', icon: 'nodes' },
      { path: '#/admin/forward', label: '转发链', icon: 'forward' },
      { path: '#/admin/xray', label: 'Xray 服务器', icon: 'server' },
      { path: '#/admin/certs', label: '证书', icon: 'cert' },
    ],
  },
  {
    group: '用户与套餐',
    items: [
      { path: '#/admin/users', label: '用户', icon: 'users' },
      { path: '#/admin/packages', label: '套餐', icon: 'package' },
      { path: '#/admin/subscriptions', label: '订阅', icon: 'subscription' },
      { path: '#/admin/templates', label: '模板', icon: 'template' },
      { path: '#/admin/traffic', label: '流量', icon: 'traffic' },
    ],
  },
  {
    group: '运营',
    items: [
      { path: '#/admin/operations', label: '运营与规则', icon: 'announce' },
      { path: '#/admin/federation', label: '远程与联邦', icon: 'remote' },
    ],
  },
  {
    group: '系统与安全',
    items: [
      { path: '#/admin/security', label: '安全与基础设施', icon: 'security' },
      { path: '#/admin/agents', label: 'Agent 系统', icon: 'agent' },
      { path: '#/admin/master', label: '主控状态', icon: 'master' },
      { path: '#/admin/system-ext', label: '系统扩展', icon: 'extensions' },
      { path: '#/admin/settings', label: '系统设置', icon: 'settings' },
    ],
  },
];

export const USER_NAV_ITEMS = [
  {
    group: '个人面板',
    items: [
      { path: '#/user', label: '我的概览', icon: 'home' },
      { path: '#/user/forward', label: '我的转发', icon: 'forward' },
    ],
  },
];

export const NAV_ITEMS = ADMIN_NAV_ITEMS;

function isAdminUser(user) {
  return Boolean(user && (user.role === 'admin' || user.is_admin === true));
}

export function getNavGroups(user) {
  if (isAdminUser(user)) {
    return [...ADMIN_NAV_ITEMS, ...USER_NAV_ITEMS];
  }
  return USER_NAV_ITEMS;
}

export function getStoredTheme() {
  if (typeof localStorage === 'undefined') return 'light';
  try {
    return localStorage.getItem(THEME_STORAGE_KEY) === 'dark' ? 'dark' : 'light';
  } catch {
    return 'light';
  }
}

export function applyTheme(theme) {
  const next = theme === 'dark' ? 'dark' : 'light';
  if (typeof document !== 'undefined' && document.documentElement) {
    document.documentElement.dataset.theme = next;
  }
  if (typeof localStorage !== 'undefined') {
    try {
      localStorage.setItem(THEME_STORAGE_KEY, next);
    } catch {
      // ignore storage quota errors
    }
  }
  return next;
}

export function initTheme() {
  return applyTheme(getStoredTheme());
}

export function renderShell(root, {
  user = null,
  activePath = '',
  pageTitle = '概览',
  onRefresh = null,
  onLogout = null,
} = {}) {
  let currentTheme = initTheme();

  root.innerHTML = `
    <div class="shell-layout" data-role="shell-layout">
      <div class="shell-backdrop" data-role="shell-backdrop"></div>
      <aside class="shell-sidebar" aria-label="主导航">
        <div class="shell-brand">
          <span class="shell-brand-badge">M</span>
          <span>MMWX OSS 控制台</span>
        </div>
        <nav class="shell-nav" data-role="shell-nav"></nav>
        <div class="shell-sidebar-footer">
          <a href="#/profile" class="shell-nav-item" data-path="#/profile">
            <span class="icon-svg">${svgIcon('profile')}</span><span>个人资料</span>
          </a>
          <button type="button" class="shell-nav-item" data-role="logout-btn">
            <span class="icon-svg">${svgIcon('logout')}</span><span>退出登录</span>
          </button>
        </div>
      </aside>
      <div class="shell-main">
        <header class="shell-topbar">
          <div class="shell-topbar-left">
            <button type="button" class="shell-mobile-toggle" data-role="mobile-toggle" aria-label="展开菜单">
              <span class="icon-svg">${svgIcon('menu')}</span>
            </button>
            <h1 class="shell-page-title" data-role="page-title"></h1>
          </div>
          <div class="shell-topbar-right">
            <button type="button" class="ui-btn ui-btn-sm" data-role="theme-toggle" aria-label="切换主题"></button>
            <button type="button" class="ui-btn ui-btn-sm" data-role="refresh-btn" aria-label="刷新页面">
              <span class="icon-svg">${svgIcon('refresh')}</span><span class="shell-theme-label">刷新</span>
            </button>
            <div class="shell-user-pill" data-role="user-pill"></div>
          </div>
        </header>
        <main class="shell-content" data-role="shell-content"></main>
      </div>
    </div>
  `;

  const layoutEl = root.querySelector('[data-role="shell-layout"]');
  const backdropEl = root.querySelector('[data-role="shell-backdrop"]');
  const navEl = root.querySelector('[data-role="shell-nav"]');
  const titleEl = root.querySelector('[data-role="page-title"]');
  const userPillEl = root.querySelector('[data-role="user-pill"]');
  const contentEl = root.querySelector('[data-role="shell-content"]');
  const mobileBtn = root.querySelector('[data-role="mobile-toggle"]');
  const themeBtn = root.querySelector('[data-role="theme-toggle"]');
  const refreshBtn = root.querySelector('[data-role="refresh-btn"]');
  const logoutBtn = root.querySelector('[data-role="logout-btn"]');

  let currentUser = user;
  let currentPath = activePath;

  const desktopMedia = typeof window !== 'undefined' && typeof window.matchMedia === 'function'
    ? window.matchMedia('(min-width: 901px)')
    : null;

  function isDesktopViewport() {
    if (desktopMedia) return desktopMedia.matches;
    if (typeof window !== 'undefined' && typeof window.innerWidth === 'number') {
      return window.innerWidth > 900;
    }
    return false;
  }

  function closeMobileSidebar() {
    layoutEl.classList.remove('sidebar-open');
  }

  function handleViewportChange(e) {
    if (e ? e.matches : isDesktopViewport()) {
      closeMobileSidebar();
    }
  }

  function renderThemeButton() {
    const isDark = currentTheme === 'dark';
    const iconName = isDark ? 'sun' : 'moon';
    const label = isDark ? '浅色' : '暗色';
    themeBtn.title = isDark ? '切换到浅色主题' : '切换到暗色主题';
    themeBtn.innerHTML = `<span class="icon-svg">${svgIcon(iconName)}</span><span class="shell-theme-label">${label}</span>`;
  }

  function renderNav() {
    const groups = getNavGroups(currentUser);
    const parts = [];
    for (const grp of groups) {
      parts.push('<div class="shell-nav-section">');
      parts.push(`<div class="shell-nav-group">${escapeHtml(grp.group)}</div>`);
      for (const item of grp.items) {
        const cls = item.path === currentPath ? 'shell-nav-item active' : 'shell-nav-item';
        parts.push(
          `<a href="${item.path}" class="${cls}" data-path="${item.path}"><span class="icon-svg">${svgIcon(item.icon)}</span><span>${escapeHtml(item.label)}</span></a>`,
        );
      }
      parts.push('</div>');
    }
    navEl.innerHTML = parts.join('');

    const profileLink = root.querySelector('.shell-sidebar-footer a[data-path="#/profile"]');
    if (profileLink) {
      profileLink.className = currentPath === '#/profile' ? 'shell-nav-item active' : 'shell-nav-item';
    }
  }

  function renderUserPill() {
    const admin = isAdminUser(currentUser);
    const name = currentUser?.nickname || currentUser?.username || '已登录用户';
    const roleLabel = admin ? '管理员' : '用户';
    const badgeCls = admin ? 'ui-badge ui-badge-primary' : 'ui-badge ui-badge-success';
    userPillEl.innerHTML = `
      <span class="shell-user-name">${escapeHtml(name)}</span>
      <span class="${badgeCls}">${roleLabel}</span>
    `;
  }

  mobileBtn.addEventListener('click', () => {
    if (isDesktopViewport()) {
      closeMobileSidebar();
      return;
    }
    layoutEl.classList.toggle('sidebar-open');
  });
  if (desktopMedia) {
    if (typeof desktopMedia.addEventListener === 'function') {
      desktopMedia.addEventListener('change', handleViewportChange);
    } else if (typeof desktopMedia.addListener === 'function') {
      desktopMedia.addListener(handleViewportChange);
    }
  }
  backdropEl.addEventListener('click', closeMobileSidebar);
  navEl.addEventListener('click', (e) => {
    if (e.target.closest('a.shell-nav-item')) {
      closeMobileSidebar();
    }
  });
  root.querySelector('.shell-sidebar-footer')?.addEventListener('click', (e) => {
    if (e.target.closest('a.shell-nav-item')) {
      closeMobileSidebar();
    }
  });

  themeBtn.addEventListener('click', () => {
    currentTheme = applyTheme(currentTheme === 'dark' ? 'light' : 'dark');
    renderThemeButton();
  });

  refreshBtn.addEventListener('click', () => {
    if (typeof onRefresh === 'function') onRefresh();
  });
  logoutBtn.addEventListener('click', () => {
    closeMobileSidebar();
    if (typeof onLogout === 'function') onLogout();
  });

  titleEl.textContent = String(pageTitle || '');
  renderThemeButton();
  renderNav();
  renderUserPill();

  return {
    contentEl,
    setTitle(t) {
      titleEl.textContent = String(t || '');
    },
    setActive(path) {
      currentPath = path;
      renderNav();
    },
    setUser(u) {
      currentUser = u;
      renderUserPill();
      renderNav();
    },
    destroy() {
      if (desktopMedia) {
        if (typeof desktopMedia.removeEventListener === 'function') {
          desktopMedia.removeEventListener('change', handleViewportChange);
        } else if (typeof desktopMedia.removeListener === 'function') {
          desktopMedia.removeListener(handleViewportChange);
        }
      }
      root.innerHTML = '';
    },
  };
}
