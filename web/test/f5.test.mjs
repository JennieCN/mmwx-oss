import test from 'node:test';
import assert from 'node:assert/strict';

import {
  ROUTES,
  normalizeHash,
  matchRoute,
  resolveUserRole,
  defaultHomeForRole,
  guardRoute,
} from '../assets/js/router.js';
import {
  SETTING_TABS,
  resolveSettingTab,
  selectTabId,
} from '../assets/js/pages/settings/index.js';
import { escapeHtml, formatBytes } from '../assets/js/ui.js';
import { svgIcon, ICON_NAMES } from '../assets/js/icons.js';
import {
  NAV_ITEMS,
  ADMIN_NAV_ITEMS,
  USER_NAV_ITEMS,
  getNavGroups,
  getStoredTheme,
  applyTheme,
} from '../assets/js/pages/shell/layout.js';

test('normalizeHash normalizes empty, trailing slash, query, and #/admin alias', () => {
  assert.equal(normalizeHash(''), '#/');
  assert.equal(normalizeHash('#'), '#/');
  assert.equal(normalizeHash('#/admin/'), '#/admin/dashboard');
  assert.equal(normalizeHash('#/admin'), '#/admin/dashboard');
  assert.equal(normalizeHash('#/admin/settings/?tab=logs'), '#/admin/settings');
});

test('matchRoute finds registered routes and returns null for unknown paths', () => {
  assert.equal(matchRoute('#/admin/dashboard')?.title, '概览');
  assert.equal(matchRoute('#/admin/master')?.title, '主控状态');
  assert.equal(matchRoute('#/admin/operations')?.title, '运营与规则');
  assert.equal(matchRoute('#/admin/federation')?.title, '远程与联邦');
  assert.equal(matchRoute('#/admin/security')?.title, '安全与基础设施');
  assert.equal(matchRoute('#/admin/agents')?.title, 'Agent 系统');
  assert.equal(matchRoute('#/admin/system-ext')?.title, '系统扩展');
  assert.equal(matchRoute('#/user/forward')?.title, '我的转发');
  assert.equal(matchRoute('#/unknown/page'), null);
  assert.ok(ROUTES.length >= 22);
});

test('resolveUserRole and defaultHomeForRole distinguish admin, user, and guest', () => {
  assert.equal(resolveUserRole(null, false), 'guest');
  assert.equal(resolveUserRole({ role: 'admin' }, false), 'guest');
  assert.equal(resolveUserRole({ role: 'user' }, true), 'user');
  assert.equal(resolveUserRole({ is_admin: true }, true), 'admin');
  assert.equal(resolveUserRole({ role: 'admin' }, true), 'admin');
  assert.equal(defaultHomeForRole('admin'), '#/admin/dashboard');
  assert.equal(defaultHomeForRole('user'), '#/user');
});

test('guardRoute enforces setup, auth token, and role-based route access', () => {
  // Needs setup forces #/setup
  assert.deepEqual(
    guardRoute({ hash: '#/login', token: '', user: null, needsSetup: true }),
    { allow: false, redirect: '#/setup' },
  );
  assert.equal(
    guardRoute({ hash: '#/setup', token: '', user: null, needsSetup: true }).allow,
    true,
  );

  // Already initialized redirects away from #/setup
  assert.deepEqual(
    guardRoute({ hash: '#/setup', token: '', user: null, needsSetup: false }),
    { allow: false, redirect: '#/login' },
  );

  // Unauthenticated access to admin/user redirects to #/login
  assert.deepEqual(
    guardRoute({ hash: '#/admin/settings', token: '', user: null, needsSetup: false }),
    { allow: false, redirect: '#/login' },
  );

  // Regular user cannot access admin/*
  assert.deepEqual(
    guardRoute({ hash: '#/admin/nodes', token: 'tok123', user: { role: 'user' }, needsSetup: false }),
    { allow: false, redirect: '#/user' },
  );

  // Admin can access both admin/* and user/*
  assert.equal(
    guardRoute({ hash: '#/admin/settings', token: 'tok123', user: { role: 'admin' }, needsSetup: false }).allow,
    true,
  );
  assert.equal(
    guardRoute({ hash: '#/user', token: 'tok123', user: { is_admin: true }, needsSetup: false }).allow,
    true,
  );

  // Logged-in user visiting #/login is redirected to default home
  assert.deepEqual(
    guardRoute({ hash: '#/login', token: 'tok123', user: { role: 'admin' }, needsSetup: false }),
    { allow: false, redirect: '#/admin/dashboard' },
  );
});

test('settings tab selection and key-to-tab mapping work deterministically', () => {
  assert.equal(SETTING_TABS.length, 5);
  assert.equal(resolveSettingTab('master_url'), 'general');
  assert.equal(resolveSettingTab('external_https'), 'security');
  assert.equal(resolveSettingTab('auto_backup_enabled'), 'notify');
  assert.equal(resolveSettingTab('hide_exit_nodes'), 'network');
  assert.equal(resolveSettingTab('agent_log_enabled'), 'logs');
  assert.equal(resolveSettingTab('nonexistent_key'), 'general');

  assert.equal(selectTabId('logs'), 'logs');
  assert.equal(selectTabId('invalid_tab'), 'general');
});

test('ui helpers escapeHtml and formatBytes handle edge cases', () => {
  assert.equal(escapeHtml('<script>"x"&\'</script>'), '&lt;script&gt;&quot;x&quot;&amp;&#39;&lt;/script&gt;');
  assert.equal(formatBytes(0), '0 B');
  assert.equal(formatBytes(512), '512 B');
  assert.equal(formatBytes(1024), '1.00 KB');
  assert.equal(formatBytes(1024 * 1024 * 5), '5.00 MB');
});

test('svgIcon renders 24px currentColor stroke inline SVG for all required icons', () => {
  const required = [
    'dashboard', 'nodes', 'forward', 'server', 'cert',
    'users', 'package', 'subscription', 'template', 'traffic',
    'settings', 'security', 'agent', 'announce', 'remote',
    'master', 'extensions', 'user', 'home', 'profile', 'logout', 'menu', 'sun', 'moon', 'refresh',
  ];
  for (const name of required) {
    assert.ok(ICON_NAMES.includes(name), `missing icon: ${name}`);
    const svg = svgIcon(name);
    assert.ok(svg.startsWith('<svg'), `expected <svg for ${name}`);
    assert.ok(svg.includes('viewBox="0 0 24 24"'));
    assert.ok(svg.includes('stroke="currentColor"'));
    assert.ok(svg.includes('fill="none"'));
  }
  const fallback = svgIcon('nonexistent_icon_xyz');
  assert.ok(fallback.startsWith('<svg'));
});

test('grouped navigation structure uses valid SVG icons and registered routes', () => {
  assert.equal(NAV_ITEMS, ADMIN_NAV_ITEMS);
  assert.deepEqual(
    ADMIN_NAV_ITEMS.map((g) => g.group),
    ['概览', '网络与节点', '用户与套餐', '运营', '系统与安全'],
  );
  assert.equal(USER_NAV_ITEMS[0].group, '个人面板');

  const navPaths = ADMIN_NAV_ITEMS.flatMap((g) => g.items.map((i) => i.path));
  for (const expected of [
    '#/admin/operations',
    '#/admin/federation',
    '#/admin/security',
    '#/admin/agents',
    '#/admin/master',
    '#/admin/system-ext',
  ]) {
    assert.ok(navPaths.includes(expected), `missing nav item: ${expected}`);
  }

  for (const grp of [...ADMIN_NAV_ITEMS, ...USER_NAV_ITEMS]) {
    assert.ok(Array.isArray(grp.items) && grp.items.length > 0);
    for (const item of grp.items) {
      assert.ok(item.path.startsWith('#/'));
      assert.ok(item.label.length > 0);
      assert.ok(ICON_NAMES.includes(item.icon), `invalid icon ${item.icon} for ${item.path}`);
      assert.ok(matchRoute(item.path), `nav item path not registered in ROUTES: ${item.path}`);
    }
  }

  const adminGroups = getNavGroups({ role: 'admin' });
  const userGroups = getNavGroups({ role: 'user' });
  assert.equal(adminGroups.length, ADMIN_NAV_ITEMS.length + USER_NAV_ITEMS.length);
  assert.equal(userGroups.length, USER_NAV_ITEMS.length);
});

test('theme helpers handle missing DOM/localStorage gracefully', () => {
  assert.equal(getStoredTheme(), 'light');
  assert.equal(applyTheme('dark'), 'dark');
  assert.equal(applyTheme('invalid'), 'light');
});
