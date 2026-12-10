import test from 'node:test';
import assert from 'node:assert/strict';

import {
  USER_COLUMNS,
  formatUserStatus,
  formatUserRole,
  formatBytes,
  confirmDeleteUserText,
  filterUsers,
} from '../assets/js/pages/users/index.js';
import {
  PACKAGE_COLUMNS,
  formatTrafficLimit,
  formatCycleLabel,
  confirmDeletePackageText,
  filterPackages,
} from '../assets/js/pages/packages/index.js';
import {
  SUBSCRIPTION_COLUMNS,
  confirmDeleteSubscriptionText,
  filterSubscriptions,
} from '../assets/js/pages/subscriptions/index.js';
import {
  formatSubTypeLabel,
  buildSubscriptionLink,
  parseNodeIdsInput,
} from '../assets/js/pages/subscriptions/detail.js';
import {
  TEMPLATE_COLUMNS,
  formatTemplateCategory,
  confirmDeleteTemplateText,
  filterTemplates,
} from '../assets/js/pages/templates/index.js';
import {
  AUDIT_COLUMNS,
  LEDGER_USER_COLUMNS,
  formatTrafficBytes,
  paginateRows,
} from '../assets/js/pages/traffic/index.js';

test('F4 table column mappings match Go handler keys', () => {
  assert.deepEqual(
    USER_COLUMNS.map((c) => c.key),
    [
      'username',
      'nickname',
      'email',
      'role',
      'is_active',
      'traffic_limit_override',
      'speed_limit_override',
      'created_at',
    ],
  );
  assert.ok(PACKAGE_COLUMNS.some((c) => c.key === 'traffic_limit_bytes'));
  assert.ok(SUBSCRIPTION_COLUMNS.some((c) => c.key === 'file_short_code'));
  assert.ok(TEMPLATE_COLUMNS.some((c) => c.key === 'enable_include_all'));
  assert.ok(AUDIT_COLUMNS.some((c) => c.key === 'host'));
  assert.ok(LEDGER_USER_COLUMNS.some((c) => c.key === 'server_id'));
});

test('F4 user / package / subscription / template status & formatting helpers', () => {
  assert.equal(formatUserStatus(true), '启用');
  assert.equal(formatUserStatus(false), '停用');
  assert.equal(formatUserRole('admin'), '管理员');
  assert.equal(formatUserRole('user'), '普通用户');
  assert.equal(formatBytes(null), '不限');
  assert.equal(formatBytes(1024 * 1024), '1.00 MB');

  assert.equal(formatTrafficLimit(0), '不限');
  assert.equal(formatTrafficLimit(10 * 1024 * 1024 * 1024), '10 GB');
  assert.equal(formatCycleLabel({ is_permanent: true, cycle_days: 30 }), '永久有效');
  assert.equal(formatCycleLabel({ is_permanent: false, cycle_days: 30 }), '30 天');

  assert.equal(formatSubTypeLabel('create'), '自建订阅');
  assert.equal(formatSubTypeLabel('package'), '套餐订阅');
  assert.equal(formatTemplateCategory('surge'), 'Surge');
  assert.equal(formatTemplateCategory('clash'), 'Clash');

  assert.equal(
    buildSubscriptionLink('https://demo.example.com/', { file_short_code: 'abc123' }),
    'https://demo.example.com/sub/abc123',
  );
  assert.deepEqual(parseNodeIdsInput('1, 2, invalid, 0, -3, 15'), [1, 2, 15]);
  assert.equal(formatTrafficBytes(0), '0 B');
  assert.equal(formatTrafficBytes(5 * 1024 * 1024 * 1024), '5.00 GB');
});

test('F4 delete confirmation texts include entity name in Chinese', () => {
  assert.match(confirmDeleteUserText('alice'), /alice/);
  assert.match(confirmDeletePackageText('标准套餐'), /标准套餐/);
  assert.match(confirmDeleteSubscriptionText('主订阅'), /主订阅/);
  assert.match(confirmDeleteTemplateText('默认模板'), /默认模板/);
});

test('F4 search filters work across fields', () => {
  assert.equal(
    filterUsers([{ username: 'alice', nickname: 'Alice', email: 'a@b.c' }], 'ali').length,
    1,
  );
  assert.equal(
    filterPackages([{ name: 'Starter', short_code: 'st' }], 'st').length,
    1,
  );
  assert.equal(
    filterSubscriptions([{ name: 'SubA', filename: 'a.yaml', file_short_code: 'x1' }], 'a.yaml').length,
    1,
  );
  assert.equal(
    filterTemplates([{ name: 'Tpl1', category: 'clash' }], 'clash').length,
    1,
  );
});

test('F4 traffic paginateRows handles empty, middle, and out-of-range pages', () => {
  const empty = paginateRows([], 3, 10);
  assert.equal(empty.page, 1);
  assert.equal(empty.totalPages, 1);
  assert.equal(empty.hasPrev, false);
  assert.equal(empty.hasNext, false);

  const rows = Array.from({ length: 25 }, (_, i) => ({ id: i + 1 }));
  const p2 = paginateRows(rows, 2, 10);
  assert.equal(p2.items.length, 10);
  assert.equal(p2.items[0].id, 11);
  assert.equal(p2.page, 2);
  assert.equal(p2.totalPages, 3);
  assert.equal(p2.hasPrev, true);
  assert.equal(p2.hasNext, true);

  const p99 = paginateRows(rows, 99, 10);
  assert.equal(p99.page, 3);
  assert.equal(p99.items.length, 5);
  assert.equal(p99.hasNext, false);
});
