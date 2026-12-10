import test from 'node:test';
import assert from 'node:assert/strict';

import {
  SUGGESTED_ROUTE as OPS_ROUTE,
  OPERATIONS_TABS,
  ANNOUNCEMENT_COLUMNS,
  ASSIGNMENT_COLUMNS,
  CUSTOM_RULE_COLUMNS,
  SUBSCRIBE_FILE_COLUMNS,
  OPS as OPERATIONS_OPS,
  formatAnnouncementType,
  formatRuleTypeLabel,
  formatRuleModeLabel,
  confirmDeleteOperationText,
  filterByKeyword,
} from '../assets/js/pages/operations/index.js';

import {
  SUGGESTED_ROUTE as FED_ROUTE,
  FEDERATION_TABS,
  FED_PACKAGE_COLUMNS,
  REMOTE_SERVER_COLUMNS,
  EXT_SUB_COLUMNS,
  OPS as FEDERATION_OPS,
  formatTrafficMode,
  formatServerStatus,
  parseIdList,
  confirmDeleteFederationText,
} from '../assets/js/pages/federation/index.js';

import {
  SUGGESTED_ROUTE as SEC_ROUTE,
  SECURITY_TABS,
  BAN_COLUMNS,
  LOCK_COLUMNS,
  FIREWALL_COLUMNS,
  API_TOKEN_COLUMNS,
  DNS_PROVIDER_COLUMNS,
  REVERSE_TUNNEL_COLUMNS,
  OPS as SECURITY_OPS,
  parseWhitelistLines,
  confirmSecurityActionText,
} from '../assets/js/pages/security/index.js';

import {
  SUGGESTED_ROUTE as AGENT_ROUTE,
  AGENT_TABS,
  SPEED_TESTER_COLUMNS,
  PROBE_STATUS_COLUMNS,
  SNAPSHOT_COLUMNS,
  OPS as AGENT_OPS,
  formatReachableBadge,
  confirmAgentActionText,
} from '../assets/js/pages/agents/index.js';

import {
  SUGGESTED_ROUTE as SYSEXT_ROUTE,
  SYSTEM_EXT_TABS,
  OPS as SYSEXT_OPS,
  parseCsvStrings,
  parseCsvInts,
  safeJsonParse,
} from '../assets/js/pages/system-ext/index.js';

test('G3 pages export suggested routes and tab definitions', () => {
  assert.equal(OPS_ROUTE, '#/admin/operations');
  assert.equal(FED_ROUTE, '#/admin/federation');
  assert.equal(SEC_ROUTE, '#/admin/security');
  assert.equal(AGENT_ROUTE, '#/admin/agents');
  assert.equal(SYSEXT_ROUTE, '#/admin/system-ext');

  assert.equal(OPERATIONS_TABS.length, 4);
  assert.equal(FEDERATION_TABS.length, 3);
  assert.equal(SECURITY_TABS.length, 4);
  assert.equal(AGENT_TABS.length, 4);
  assert.equal(SYSTEM_EXT_TABS.length, 5);
});

test('G3 table column mappings match Go handler keys', () => {
  assert.ok(ANNOUNCEMENT_COLUMNS.some((c) => c.key === 'via_bot'));
  assert.ok(ASSIGNMENT_COLUMNS.some((c) => c.key === 'package_name'));
  assert.ok(CUSTOM_RULE_COLUMNS.some((c) => c.key === 'mode'));
  assert.ok(SUBSCRIBE_FILE_COLUMNS.some((c) => c.key === 'file_short_code'));

  assert.ok(FED_PACKAGE_COLUMNS.some((c) => c.key === 'owner_url'));
  assert.ok(REMOTE_SERVER_COLUMNS.some((c) => c.key === 'xray_running'));
  assert.ok(EXT_SUB_COLUMNS.some((c) => c.key === 'traffic_mode'));

  assert.ok(BAN_COLUMNS.some((c) => c.key === 'fail_count'));
  assert.ok(LOCK_COLUMNS.some((c) => c.key === 'username'));
  assert.ok(FIREWALL_COLUMNS.some((c) => c.key === 'server_id'));
  assert.ok(API_TOKEN_COLUMNS.some((c) => c.key === 'last_used_at'));
  assert.ok(DNS_PROVIDER_COLUMNS.some((c) => c.key === 'provider_type'));
  assert.ok(REVERSE_TUNNEL_COLUMNS.some((c) => c.key === 'hub_server_id'));

  assert.ok(SPEED_TESTER_COLUMNS.some((c) => c.key === 'caps'));
  assert.ok(PROBE_STATUS_COLUMNS.some((c) => c.key === 'consecutive_fail'));
  assert.ok(SNAPSHOT_COLUMNS.some((c) => c.key === 'config_hash'));
});

test('G3 op constants are valid 16-char lowercase hex strings', () => {
  const allOps = [
    ...Object.values(OPERATIONS_OPS),
    ...Object.values(FEDERATION_OPS),
    ...Object.values(SECURITY_OPS),
    ...Object.values(AGENT_OPS),
    ...Object.values(SYSEXT_OPS),
  ];
  assert.ok(allOps.length >= 150);
  for (const op of allOps) {
    assert.match(op, /^[0-9a-f]{16}$/);
  }
});

test('G3 formatting, parsing and confirmation helpers', () => {
  assert.equal(formatAnnouncementType('maintenance'), '维护通知');
  assert.equal(formatRuleTypeLabel('rule-providers'), '规则集');
  assert.equal(formatRuleModeLabel('prepend'), '前置');
  assert.match(confirmDeleteOperationText('公告', '维护通知'), /维护通知/);
  assert.equal(
    filterByKeyword([{ title: '系统升级', type: 'maintenance' }], '升级', ['title']).length,
    1,
  );

  assert.equal(formatTrafficMode('upload'), '仅上行');
  assert.equal(formatServerStatus('online'), '在线');
  assert.deepEqual(parseIdList('1, 2, invalid, 0, 8'), [1, 2, 8]);
  assert.match(confirmDeleteFederationText('联邦套餐', '香港专线'), /香港专线/);

  assert.deepEqual(parseWhitelistLines('1.1.1.1\n8.8.8.8, 9.9.9.9'), ['1.1.1.1', '8.8.8.8', '9.9.9.9']);
  assert.match(confirmSecurityActionText('解封 IP', '1.2.3.4'), /1\.2\.3\.4/);

  assert.equal(formatReachableBadge(true), '可达');
  assert.equal(formatReachableBadge(false), '不可达');
  assert.match(confirmAgentActionText('删除测速节点', 'hk-probe'), /hk-probe/);

  assert.deepEqual(parseCsvStrings('a, b，c'), ['a', 'b', 'c']);
  assert.deepEqual(parseCsvInts('1, -2, 3, foo, 5'), [1, 3, 5]);
  assert.deepEqual(safeJsonParse('{"ok":true}', {}), { ok: true });
  assert.deepEqual(safeJsonParse('bad-json', { fallback: 1 }), { fallback: 1 });
});
