import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  OPS as HOME_OPS,
  USER_TABS,
  selectUserTab,
  parseIntIdList,
  parseStringList,
} from '../assets/js/pages/user/home.js';
import {
  OPS as FORWARD_OPS,
  buildForwardDetailHtml,
} from '../assets/js/pages/user/forward.js';
import {
  OPS as PROFILE_OPS,
  buildProfilePayload,
  formatTelegramStatusText,
} from '../assets/js/pages/profile/index.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const WEB_ROOT = path.resolve(__dirname, '..');

test('G4 op-codes in home.js, forward.js, and profile/index.js are valid 16-hex strings', () => {
  const hex16 = /^[0-9a-f]{16}$/;
  for (const [name, op] of Object.entries(HOME_OPS)) {
    assert.match(op, hex16, `home.js OPS.${name} invalid`);
  }
  for (const [name, op] of Object.entries(FORWARD_OPS)) {
    assert.match(op, hex16, `forward.js OPS.${name} invalid`);
  }
  for (const [name, op] of Object.entries(PROFILE_OPS)) {
    assert.match(op, hex16, `profile/index.js OPS.${name} invalid`);
  }

  assert.equal(Object.keys(HOME_OPS).length, 74);
  assert.equal(Object.keys(FORWARD_OPS).length, 5);
  assert.equal(Object.keys(PROFILE_OPS).length, 20);
});

test('USER_TABS and selectUserTab handle valid and fallback tab ids', () => {
  assert.deepEqual(
    USER_TABS.map((t) => t.id),
    ['overview', 'nodes', 'subscriptions', 'templates'],
  );
  assert.equal(selectUserTab('nodes'), 'nodes');
  assert.equal(selectUserTab('subscriptions'), 'subscriptions');
  assert.equal(selectUserTab('templates'), 'templates');
  assert.equal(selectUserTab('nonexistent'), 'overview');
});

test('parseIntIdList and parseStringList normalize comma/whitespace lists', () => {
  assert.deepEqual(parseIntIdList('1, 2, 0, -5, abc, 12'), [1, 2, 12]);
  assert.deepEqual(parseIntIdList(''), []);
  assert.deepEqual(parseStringList('tpl_a, tpl_b  tpl_c'), ['tpl_a', 'tpl_b', 'tpl_c']);
  assert.deepEqual(parseStringList('   '), []);
});

test('buildForwardDetailHtml renders key-value grid and escapes HTML', () => {
  const html = buildForwardDetailHtml({
    node_id: 42,
    chain_id: 3,
    port: 10086,
    protocol: 'tcp+udp',
    terminus_addr: '1.2.3.4:443',
    owner_username: '<script>xss</script>',
  });
  assert.ok(html.includes('g4-kv-grid'));
  assert.ok(html.includes('10086'));
  assert.ok(html.includes('1.2.3.4:443'));
  assert.ok(!html.includes('<script>'));
  assert.ok(html.includes('&lt;script&gt;xss&lt;/script&gt;'));
});

test('buildProfilePayload and formatTelegramStatusText format profile fields properly', () => {
  const fd = new Map([
    ['nickname', '  测试用户  '],
    ['email', ' test@example.com '],
    ['avatar_url', ' https://example.com/a.png '],
    ['tg_notify_enabled', 'on'],
  ]);
  const payload = buildProfilePayload({ get: (k) => fd.get(k) ?? null });
  assert.deepEqual(payload, {
    nickname: '测试用户',
    email: 'test@example.com',
    avatar_url: 'https://example.com/a.png',
    tg_notify_enabled: true,
  });

  assert.equal(formatTelegramStatusText({ bound: false }), '未绑定 Telegram 账号');
  assert.equal(
    formatTelegramStatusText({ bound: true, telegram_username: 'alice', telegram_bound_at: '2026-12-10' }),
    '已绑定 @alice（绑定于 2026-12-10）',
  );
  assert.equal(formatTelegramStatusText({ bound: true, telegram_id: 123456 }), '已绑定 ID: 123456');
});

test('G4 files contain no hardcoded emoji characters', async () => {
  const emojiRe = /[\u{1F300}-\u{1FAFF}\u{2600}-\u{27BF}]/u;
  const targets = [
    path.join(WEB_ROOT, 'assets/js/pages/user/home.js'),
    path.join(WEB_ROOT, 'assets/js/pages/user/forward.js'),
    path.join(WEB_ROOT, 'assets/js/pages/profile/index.js'),
    path.join(WEB_ROOT, 'assets/css/pages/g4.css'),
  ];
  for (const file of targets) {
    const content = await fs.readFile(file, 'utf8');
    assert.equal(emojiRe.test(content), false, `Unexpected emoji in ${path.basename(file)}`);
  }
});
