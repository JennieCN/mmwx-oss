import test from 'node:test';
import assert from 'node:assert/strict';

import {
  NODES_COLUMNS,
  formatDeleteConfirm,
  nodeStatusBadge,
  filterItemsByQuery,
  mapRowCells,
} from '../assets/js/pages/nodes/index.js';
import { FORWARD_COLUMNS } from '../assets/js/pages/forward/index.js';
import { buildChainFlowSummary } from '../assets/js/pages/forward/detail.js';
import { XRAY_COLUMNS, xrayStatusBadge } from '../assets/js/pages/xray/index.js';
import { CERTS_COLUMNS, certStatusBadge } from '../assets/js/pages/certs/index.js';

test('formatDeleteConfirm generates Chinese confirmation message', () => {
  assert.equal(formatDeleteConfirm('HK-01'), '确定删除「HK-01」？此操作不可撤销');
  assert.equal(formatDeleteConfirm('  '), '确定删除「未命名」？此操作不可撤销');
});

test('status badge helpers return expected Chinese labels and classes', () => {
  assert.deepEqual(nodeStatusBadge(true), { text: '已启用', cls: 'f3-badge f3-badge-ok' });
  assert.deepEqual(nodeStatusBadge(false), { text: '已停用', cls: 'f3-badge f3-badge-off' });

  assert.deepEqual(xrayStatusBadge(true), { text: '运行中', cls: 'f3-badge f3-badge-ok' });
  assert.deepEqual(xrayStatusBadge(false), { text: '已停止', cls: 'f3-badge f3-badge-off' });

  assert.equal(certStatusBadge('valid').cls, 'f3-badge f3-badge-ok');
  assert.equal(certStatusBadge('expired').cls, 'f3-badge f3-badge-err');
  assert.equal(certStatusBadge('').text, '未知');
});

test('mapRowCells maps Go backend fields to table columns', () => {
  const nodeRow = {
    id: 12,
    node_name: 'Tokyo-IEPL',
    protocol: 'vless',
    username: 'alice',
    tag: '专线',
    enabled: true,
  };
  assert.deepEqual(mapRowCells(nodeRow, NODES_COLUMNS), [
    12,
    'Tokyo-IEPL',
    'vless',
    'alice',
    '专线',
    '已启用',
  ]);

  const forwardRow = {
    id: 3,
    name: '沪港链',
    engine: 'realm',
    port_range_start: 10000,
    port_range_end: 10100,
    hops: [{ seq: 1 }, { seq: 2 }],
    dns_domain: 'hk.example.com',
  };
  assert.deepEqual(mapRowCells(forwardRow, FORWARD_COLUMNS), [
    3,
    '沪港链',
    'realm',
    '10000 - 10100',
    2,
    'hk.example.com',
  ]);

  const xrayRow = {
    id: 5,
    name: 'hk-node-1',
    ip_address: '1.2.3.4',
    region: 'HK',
    xray_version: '1.8.24',
    xray_running: false,
  };
  assert.deepEqual(mapRowCells(xrayRow, XRAY_COLUMNS), [
    5,
    'hk-node-1',
    '1.2.3.4',
    'HK',
    '1.8.24',
    '已停止',
  ]);

  const certRow = {
    id: 8,
    domain: 'panel.example.com',
    provider: 'acme',
    status: 'valid',
    expiry_date: '2027-01-01',
    auto_renew: true,
  };
  assert.deepEqual(mapRowCells(certRow, CERTS_COLUMNS), [
    8,
    'panel.example.com',
    'acme',
    'valid',
    '2027-01-01',
    '开启',
  ]);
});

test('filterItemsByQuery filters case-insensitively across specified fields', () => {
  const items = [
    { id: 1, node_name: 'HK-专线', protocol: 'vless' },
    { id: 2, node_name: 'US-Direct', protocol: 'vmess' },
  ];
  assert.equal(filterItemsByQuery(items, '', ['node_name']).length, 2);
  assert.deepEqual(
    filterItemsByQuery(items, '专线', ['node_name', 'protocol']).map((x) => x.id),
    [1],
  );
  assert.deepEqual(
    filterItemsByQuery(items, 'VMESS', ['node_name', 'protocol']).map((x) => x.id),
    [2],
  );
});

test('buildChainFlowSummary sorts hops by seq and resolves group names', () => {
  const flow = buildChainFlowSummary({
    hops: [
      { seq: 2, group_id: 20 },
      { seq: 1, group_id: 10 },
    ],
    groups: [
      { id: 10, name: '深圳入口组' },
      { id: 20, name: '香港出口组' },
    ],
  });
  assert.deepEqual(flow, [
    { index: 1, seq: 1, group_id: 10, group_name: '深圳入口组' },
    { index: 2, seq: 2, group_id: 20, group_name: '香港出口组' },
  ]);
});
