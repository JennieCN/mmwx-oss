import test from 'node:test';
import assert from 'node:assert/strict';

import {
  USER_MONITOR_TABS,
  parseUserIdList,
  parseJsonObjectInput,
} from '../assets/js/pages/users/index.js';
import {
  SHARE_PACKAGE_COLUMNS,
  parsePackageIdsInput,
} from '../assets/js/pages/packages/index.js';
import { SUB_TABS } from '../assets/js/pages/subscriptions/index.js';
import { parseNodeIdsInput } from '../assets/js/pages/subscriptions/detail.js';
import { parseHiddenTemplatesInput } from '../assets/js/pages/templates/index.js';
import { TRAFFIC_TABS } from '../assets/js/pages/traffic/index.js';
import {
  MASTER_TABS,
  MASTER_CERT_COLUMNS,
  REMOTE_SERVER_COLUMNS,
  formatMasterSwitchLabel,
  Page as MasterPage,
} from '../assets/js/pages/master/index.js';

test('G2 users helpers parse IDs, JSON overrides, and monitor tabs', () => {
  assert.equal(USER_MONITOR_TABS.length, 3);
  assert.deepEqual(
    USER_MONITOR_TABS.map((t) => t.id),
    ['node_conns', 'user_speeds', 'user_conns'],
  );
  assert.deepEqual(parseUserIdList('1, 2\n3, 0, -5, abc, 42'), [1, 2, 3, 42]);
  assert.deepEqual(parseJsonObjectInput(''), {});
  assert.deepEqual(parseJsonObjectInput('{"1": 50}'), { 1: 50 });
  assert.throws(() => parseJsonObjectInput('[1, 2]'), /JSON/);
});

test('G2 packages helpers expose share package columns and ID parser', () => {
  assert.deepEqual(
    SHARE_PACKAGE_COLUMNS.map((c) => c.key),
    ['id', 'name', 'quota_bytes', 'cycle_days', 'reset_mode', 'direction'],
  );
  assert.deepEqual(parsePackageIdsInput('10\n20, 30 0 -1'), [10, 20, 30]);
});

test('G2 subscriptions and detail helpers cover all 6 tabs and node ID parsing', () => {
  assert.deepEqual(
    SUB_TABS.map((t) => t.id),
    ['subs', 'rules', 'providers', 'extsubs', 'custom', 'scripts'],
  );
  assert.deepEqual(parseNodeIdsInput('5, 6, 7'), [5, 6, 7]);
});

test('G2 templates helper parses hidden template list', () => {
  assert.deepEqual(parseHiddenTemplatesInput('clash.yaml, surge.conf\n  mini.yaml '), [
    'clash.yaml',
    'surge.conf',
    'mini.yaml',
  ]);
});

test('G2 traffic helpers expose all 8 audit & ledger tabs', () => {
  assert.deepEqual(
    TRAFFIC_TABS.map((t) => t.id),
    ['audit', 'ledger', 'peaks', 'forward', 'server_detail', 'unattributed', 'user_ips', 'query'],
  );
});

test('G2 master status page exports metadata, columns, and switch formatter', () => {
  assert.equal(MasterPage.title, '主控状态');
  assert.equal(typeof MasterPage.render, 'function');
  assert.deepEqual(
    MASTER_TABS.map((t) => t.id),
    ['overview', 'domains', 'remotes'],
  );
  assert.ok(MASTER_CERT_COLUMNS.some((c) => c.key === 'domain'));
  assert.ok(REMOTE_SERVER_COLUMNS.some((c) => c.key === 'xray_running'));
  assert.equal(formatMasterSwitchLabel(true), '已开启');
  assert.equal(formatMasterSwitchLabel(false), '已关闭');
});
