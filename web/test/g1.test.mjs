import test from 'node:test';
import assert from 'node:assert/strict';

import {
  NODES_OPS,
  buildBatchHidePayload,
  buildBatchDeletePayload,
  buildBatchRenamePayload,
  buildBatchPQPayload,
  buildShareLinkPayload,
  formatBlockedNodeSummary,
  formatSpeedTestResult,
} from '../assets/js/pages/nodes/index.js';

import {
  NODE_DETAIL_OPS,
  buildRelayPayload,
  parseDomainList,
  buildWizardDomainCheckPayload,
  buildClashConfigPayload,
  formatInboundPortRow,
} from '../assets/js/pages/nodes/detail.js';

import {
  FORWARD_OPS,
  buildForwardSettingsPayload,
  buildCreateChainFromGroupsPayload,
  buildForwardGroupPayload,
  buildEntrySchedulePayload,
  buildLineEndpointPayload,
} from '../assets/js/pages/forward/index.js';

import {
  FORWARD_DETAIL_OPS,
  parseCanvasLayout,
  buildCanvasLayoutPayload,
  buildServerAddrPayload,
  buildPortRangePayload,
  buildIperfRunPayload,
  buildProbePairsPayload,
  buildCreateChainNodePayload,
} from '../assets/js/pages/forward/detail.js';

import {
  XRAY_OPS,
  parseJsonStrict,
  buildBalancerDeployPayload,
  buildBalancerBatchPayload,
  buildRoutingPresetPayload,
  buildRoutingRuleActionPayload,
  buildServerGroupPayload,
  buildServerSharePayload,
  buildFederationPayload,
  buildServerDnsPayload,
  buildServerStealModePayload,
  buildServerSitePayload,
  formatShareStatusBadge,
  formatDeployStatusBadge,
  formatUnlockStatusBadge,
  formatKeypairSummary,
} from '../assets/js/pages/xray/index.js';

import {
  CERTS_OPS,
  buildAcmeRequestPayload,
  buildDeployCertificatePayload,
  buildDnsProviderPayload,
  canDeployCertificate,
  mergeDnsProviders,
  formatServerOptionLabel,
} from '../assets/js/pages/certs/index.js';

function assertOpsMap(opsMap, expectedKeys) {
  for (const key of expectedKeys) {
    assert.match(opsMap[key], /^[0-9a-f]{16}$/, `OP ${key} should be 16-char hex`);
  }
}

test('OP constants across four domains are valid 16-hex strings', () => {
  assertOpsMap(NODES_OPS, [
    'LIST', 'BATCH_HIDE', 'BATCH_DELETE', 'BATCH_RENAME', 'BATCH_PQ',
    'SHARE_LINK', 'BLOCKED_NODES', 'SPEED_TEST_RESULTS',
  ]);
  assertOpsMap(NODE_DETAIL_OPS, [
    'LIST_NODES', 'UPDATE_RELAY', 'UPDATE_CLASH_CONFIG',
    'INBOUND_PORTS', 'WIZARD_CHECK_DOMAIN',
  ]);
  assertOpsMap(FORWARD_OPS, [
    'OVERVIEW', 'CREATE_FROM_GROUPS', 'SETTINGS_GET', 'SETTINGS_PUT',
    'GROUP_CREATE', 'ENTRY_SCHEDULE_GET', 'LINE_ENDPOINTS_LIST',
  ]);
  assertOpsMap(FORWARD_DETAIL_OPS, [
    'DETAIL', 'UPDATE_CANVAS', 'SERVER_ADDR_PUT', 'PORT_RANGE_PUT',
    'IPERF_RUN', 'CANVAS_PROBE_PAIRS', 'CREATE_NODE',
  ]);
  assertOpsMap(XRAY_OPS, [
    'OVERVIEW', 'LB_DEPLOY', 'LB_BATCH', 'PRESET_CREATE',
    'MANAGE_ROUTING_RULES', 'GROUP_UPSERT', 'SHARE_CREATE',
    'FED_IMPORT', 'UPDATE_DNS', 'UPDATE_STEAL_MODE', 'ADD_SITE',
  ]);
  assertOpsMap(CERTS_OPS, [
    'LIST', 'REQUEST_ACME', 'DEPLOY', 'CREATE_DNS_PROVIDER',
    'UPDATE_DNS_PROVIDER', 'DELETE_DNS_PROVIDER',
  ]);
});

test('nodes/index.js pure helpers build payloads and format summaries', () => {
  assert.deepEqual(buildBatchHidePayload([1, '2', 2, -1, 'bad', 0, 3], 1), {
    ids: [1, 2, 3],
    hidden: true,
  });
  assert.deepEqual(buildBatchHidePayload(null, 0), { ids: [], hidden: false });

  assert.deepEqual(buildBatchDeletePayload([10, 10, '20', 0]), { node_ids: [10, 20] });

  assert.deepEqual(
    buildBatchRenamePayload([
      { node_id: 1, new_name: ' HK-01 ' },
      { node_id: 0, new_name: 'SkipZero' },
      { node_id: 2, new_name: '   ' },
      { node_id: '3', new_name: 'JP-01' },
    ]),
    {
      updates: [
        { node_id: 1, new_name: 'HK-01' },
        { node_id: 3, new_name: 'JP-01' },
      ],
    },
  );

  assert.deepEqual(buildBatchPQPayload([5, '6', 5], true), {
    node_ids: [5, 6],
    support_x25519mlkem768: true,
  });

  assert.deepEqual(buildShareLinkPayload([1, 2, 1]), {
    node_ids: [1, 2],
    max_access: 0,
    expire_seconds: 86400,
  });
  assert.deepEqual(buildShareLinkPayload([7], -5, -10), {
    node_ids: [7],
    max_access: 0,
    expire_seconds: 0,
  });

  assert.equal(
    formatBlockedNodeSummary({ id: 9, node_name: 'SG-01', consecutive_fail: 4, announced_blocked: true }),
    'SG-01 (连续失败 4 次 · 已通告屏蔽)',
  );
  assert.equal(
    formatBlockedNodeSummary({ id: 12 }),
    '节点#12 (连续失败 0 次 · 待确认)',
  );

  assert.deepEqual(
    formatSpeedTestResult({ id: '4', node_name: ' US-1 ', down_mbps: 123.456, latency_ms: 42, status: 'ok' }),
    { id: 4, node_name: 'US-1', down_mbps: '123.46', latency_ms: 42, status: 'ok' },
  );
  assert.deepEqual(formatSpeedTestResult({}), {
    id: 0,
    node_name: '-',
    down_mbps: '0.00',
    latency_ms: 0,
    status: '未知',
  });
});

test('nodes/detail.js pure helpers parse domains and build payloads', () => {
  assert.deepEqual(buildRelayPayload(' 1.2.3.4 ', '443'), {
    relay_server: '1.2.3.4',
    relay_port: 443,
  });

  assert.deepEqual(parseDomainList('a.com, b.com; a.com\n c.com '), ['a.com', 'b.com', 'c.com']);
  assert.deepEqual(parseDomainList(''), []);

  assert.deepEqual(buildWizardDomainCheckPayload('15', 'x.com, y.com'), {
    server_id: 15,
    domain: 'x.com',
    domains: ['x.com', 'y.com'],
  });
  assert.deepEqual(buildWizardDomainCheckPayload(1, ['a.io', 'b.io', 'a.io']), {
    server_id: 1,
    domain: 'a.io',
    domains: ['a.io', 'b.io'],
  });

  assert.deepEqual(buildClashConfigPayload('{"mode":"rule"}', ' DIRECT '), {
    clash_config: { mode: 'rule' },
    landing_outbound: 'DIRECT',
  });
  assert.deepEqual(buildClashConfigPayload('', ''), {
    clash_config: {},
    landing_outbound: '',
  });
  assert.throws(() => buildClashConfigPayload('{bad json'));

  assert.deepEqual(formatInboundPortRow({ id: '7', tag: 'vless-in', protocol: 'vless', port: '8443' }), {
    id: 7,
    tag: 'vless-in',
    protocol: 'vless',
    port: 8443,
  });
  assert.deepEqual(formatInboundPortRow({}), { id: 0, tag: '-', protocol: '-', port: 0 });
});

test('forward/index.js pure helpers validate and build payloads', () => {
  assert.deepEqual(buildForwardSettingsPayload({ hide_exit_nodes: 1 }), { hide_exit_nodes: true });
  assert.deepEqual(buildForwardSettingsPayload(), { hide_exit_nodes: false });

  assert.throws(() => buildCreateChainFromGroupsPayload({ name: '  ' }), /转发链名称不能为空/);
  assert.deepEqual(
    buildCreateChainFromGroupsPayload({
      name: ' 沪港专线 ',
      groupIds: ['1', 2, -1, 1.5],
      serverAddrs: { '10': ' 1.1.1.1 ', '11': '   ' },
    }),
    {
      name: '沪港专线',
      group_ids: [1, 2],
      server_addrs: { '10': '1.1.1.1' },
    },
  );

  assert.throws(() => buildForwardGroupPayload({ name: '' }), /节点组名称不能为空/);
  assert.deepEqual(
    buildForwardGroupPayload({
      name: '入口组',
      traffic_multiplier: -2,
      members: [
        { server_id: 0 },
        { server_id: '5', weight: 0, dns_line: '电信 ' },
        { server_id: 6, weight: 3, seq: 9 },
      ],
    }),
    {
      name: '入口组',
      balance_strategy: 'round_robin',
      dns_domain: '',
      dns_provider_id: 0,
      failover_enabled: true,
      offline_ms_threshold: 0,
      traffic_multiplier: 1,
      members: [
        { server_id: 5, weight: 1, seq: 0, dns_line: '电信' },
        { server_id: 6, weight: 3, seq: 9, dns_line: '' },
      ],
    },
  );

  assert.deepEqual(buildEntrySchedulePayload({ enabled: true, members: [{ id: 1 }] }), {
    enabled: true,
    members: [{ id: 1 }],
  });

  assert.throws(() => buildLineEndpointPayload({ server_id: 0, name: 'ep' }), /请选择所属服务器/);
  assert.throws(() => buildLineEndpointPayload({ server_id: 1, name: '' }), /线路端点名称不能为空/);
  assert.deepEqual(
    buildLineEndpointPayload({ server_id: '2', name: ' BGP ', peer_src_ips: ' 10.0.0.1/32 ' }),
    { server_id: 2, name: 'BGP', peer_src_ips: '10.0.0.1/32' },
  );
});

test('forward/detail.js pure helpers parse canvas layout and validate payloads', () => {
  const defLayout = { viewport: { x: 0, y: 0, zoom: 1 }, groups: {} };
  assert.deepEqual(parseCanvasLayout(''), defLayout);
  assert.deepEqual(parseCanvasLayout('{bad'), defLayout);
  assert.deepEqual(parseCanvasLayout('[]'), defLayout);
  assert.deepEqual(
    parseCanvasLayout('{"viewport":{"x":12,"y":"-5","zoom":1.5},"groups":{"1":{"x":10}}}'),
    { viewport: { x: 12, y: -5, zoom: 1.5 }, groups: { '1': { x: 10 } } },
  );
  assert.deepEqual(buildCanvasLayoutPayload({ x: 3, y: 4, zoom: -1 }, { g1: {} }), {
    viewport: { x: 3, y: 4, zoom: 1 },
    groups: { g1: {} },
  });

  assert.throws(() => buildServerAddrPayload({ chain_id: 0, server_id: 1 }), /必须为正整数/);
  assert.deepEqual(
    buildServerAddrPayload({ chain_id: 2, server_id: 3, manual_addr: ' 8.8.8.8 ', family: ' ipv4 ' }),
    {
      chain_id: 2,
      server_id: 3,
      manual_addr: '8.8.8.8',
      probes: '',
      family: 'ipv4',
      bind_addr: '',
      entry_mode: '',
      entry_addr: '',
    },
  );

  assert.throws(() => buildPortRangePayload({ chain_id: 1, server_id: 1, port_min: 200, port_max: 100 }), /端口范围无效/);
  assert.throws(() => buildPortRangePayload({ chain_id: 1, server_id: 1, port_min: 0, port_max: 70000 }), /端口范围无效/);
  assert.deepEqual(buildPortRangePayload({ chain_id: 1, server_id: 2, port_min: 10000, port_max: 20000 }), {
    chain_id: 1,
    server_id: 2,
    port_min: 10000,
    port_max: 20000,
  });

  assert.throws(() => buildIperfRunPayload({ chain_id: 1, port: 0 }), /iperf 端口须为/);
  assert.deepEqual(buildIperfRunPayload({ chain_id: 4, proto: 'UDP', direction: 'DOWN', duration: 30 }), {
    chain_id: 4,
    port: 5201,
    proto: 'udp',
    direction: 'down',
    duration: 30,
  });

  assert.deepEqual(
    buildProbePairsPayload({
      proto: 'ICMP',
      samples: 0,
      pairs: [{ from: 1, to: 2 }, { from: 0, to: 2 }],
      from: 1,
      to: 2,
    }),
    {
      proto: 'icmp',
      samples: 3,
      port_start: 0,
      port_end: 0,
      pairs: [{ from: 1, to: 2 }],
      from: 1,
      to: 2,
    },
  );

  assert.throws(() => buildCreateChainNodePayload({ chain_id: 0, port: 443 }), /chain_id 必须为正整数/);
  assert.throws(() => buildCreateChainNodePayload({ chain_id: 1, port: 70000 }), /端口须为/);
  assert.deepEqual(buildCreateChainNodePayload({ chain_id: 3, port: 8443, protocol: 'ws', owner_username: ' bob ' }), {
    chain_id: 3,
    existing_node_id: 0,
    port: 8443,
    protocol: 'ws',
    terminus_addr: '',
    pinned_exit_server_id: 0,
    rate_limit_mbps: 0,
    conn_limit: 0,
    ip_limit: 0,
    owner_username: 'bob',
    server_id: 0,
    listen_port: 0,
  });
});

test('xray/index.js pure helpers parse JSON, build payloads, and format badges', () => {
  assert.deepEqual(parseJsonStrict(''), {});
  assert.deepEqual(parseJsonStrict('{"a":1}'), { a: 1 });
  assert.throws(() => parseJsonStrict('{bad', '测试配置'), /测试配置 格式无效/);

  assert.throws(() => buildBalancerDeployPayload({ balancerId: 0, serverId: 1, tag: 't' }), /请选择有效的负载均衡器/);
  assert.throws(() => buildBalancerDeployPayload({ balancerId: 1, serverId: 0, tag: 't' }), /请选择目标服务器/);
  assert.throws(() => buildBalancerDeployPayload({ balancerId: 1, serverId: 2, tag: ' ' }), /请输入部署 Tag/);
  assert.deepEqual(buildBalancerDeployPayload({ balancerId: '3', serverId: '4', tag: ' lb-hk ' }), {
    id: 3,
    server_id: 4,
    tag: 'lb-hk',
  });

  assert.deepEqual(
    buildBalancerBatchPayload({ serverId: 2, tag: ' t ', keysText: 'k1, k2\nk3', count: 0 }),
    { server_id: 2, tag: 't', keys: ['k1', 'k2', 'k3'], count: 3 },
  );

  assert.throws(() => buildRoutingPresetPayload({ name: '', rule: '{}' }), /预设名称不能为空/);
  assert.throws(() => buildRoutingPresetPayload({ name: 'p1', rule: '[]' }), /路由规则必须为 JSON 对象/);
  assert.deepEqual(buildRoutingPresetPayload({ name: ' block-cn ', rule: '{"type":"field"}' }), {
    name: 'block-cn',
    rule: { type: 'field' },
  });

  assert.throws(() => buildRoutingRuleActionPayload({ serverId: 0, action: 'add' }), /服务器 ID 无效/);
  assert.throws(() => buildRoutingRuleActionPayload({ serverId: 1, action: 'noop' }), /不支持的路由规则操作类型/);
  assert.deepEqual(
    buildRoutingRuleActionPayload({ serverId: 1, action: 'ADD', rule: '{"outboundTag":"direct"}' }),
    { server_id: 1, action: 'add', rule: { outboundTag: 'direct' } },
  );
  assert.deepEqual(
    buildRoutingRuleActionPayload({ serverId: 1, action: 'set', rules: '[{"a":1}]' }),
    { server_id: 1, action: 'set', rules: [{ a: 1 }] },
  );
  assert.deepEqual(
    buildRoutingRuleActionPayload({ serverId: 1, action: 'delete', index: '2', tag: ' t1 ' }),
    { server_id: 1, action: 'delete', index: 2, tag: 't1' },
  );

  assert.throws(() => buildServerGroupPayload({ id: 0, name: '' }), /分组名称不能为空/);
  assert.deepEqual(buildServerGroupPayload({ id: 5, name: '亚太', serverIds: ['1', 2, -1] }), {
    id: 5,
    name: '亚太',
    server_ids: [1, 2],
  });

  assert.throws(() => buildServerSharePayload({ id: 0, serverId: 0 }), /请选择要共享的服务器/);
  assert.deepEqual(
    buildServerSharePayload({
      serverId: 8,
      label: ' 团队共享 ',
      allowManageXray: true,
      limits: { traffic_quota_bytes: 1024, deny_forward: 1 },
    }),
    {
      server_id: 8,
      label: '团队共享',
      allow_manage_xray: true,
      limits: {
        traffic_quota_bytes: 1024,
        traffic_reset_day: 1,
        bandwidth_up_mbps: 0,
        bandwidth_down_mbps: 0,
        max_inbounds: 0,
        deny_forward: true,
        deny_tunnel: false,
        blocked: false,
      },
    },
  );
  assert.deepEqual(buildServerSharePayload({ id: 9, label: '更新', resetUsage: true }), {
    id: 9,
    label: '更新',
    reset_usage: true,
  });

  assert.throws(() => buildFederationPayload({ ownerUrl: '', shareToken: 'tok' }), /主控地址/);
  assert.throws(() => buildFederationPayload({ ownerUrl: 'https://a.com', shareToken: '' }), /共享令牌/);
  assert.deepEqual(
    buildFederationPayload({ ownerUrl: ' https://a.com ', shareToken: ' tok ', prefix: 'fed-', createGroup: true }),
    { owner_url: 'https://a.com', share_token: 'tok', prefix: 'fed-', create_group: true },
  );

  assert.deepEqual(
    buildServerDnsPayload({ serverId: 3, mode: 'custom', dns: '{"servers":["1.1.1.1"]}', freedomStrategy: 'AsIs' }),
    { server_id: 3, mode: 'custom', dns: { servers: ['1.1.1.1'] }, freedom_strategy: 'AsIs' },
  );

  assert.deepEqual(
    buildServerStealModePayload({ serverId: 3, stealMode: 'reality', realityDest: 'www.apple.com:443' }),
    { server_id: 3, steal_mode: 'reality', site_type: '', site_value: '', reality_dest: 'www.apple.com:443' },
  );

  assert.deepEqual(
    buildServerSitePayload({ serverId: 3, domain: 'example.com', siteType: 'proxy', ok: false }),
    { server_id: 3, domain: 'example.com', site_type: 'proxy', site_value: '', entry_mode: '', ok: false },
  );

  assert.deepEqual(formatShareStatusBadge({ revoked_at: '2026-01-01' }), { text: '已吊销', cls: 'f3-badge f3-badge-err' });
  assert.deepEqual(formatShareStatusBadge({ blocked: true }), { text: '已封禁', cls: 'f3-badge f3-badge-warn' });
  assert.deepEqual(formatShareStatusBadge({}), { text: '正常', cls: 'f3-badge f3-badge-ok' });

  assert.deepEqual(formatDeployStatusBadge('deployed'), { text: '已部署', cls: 'f3-badge f3-badge-ok' });
  assert.deepEqual(formatDeployStatusBadge('failed'), { text: '异常', cls: 'f3-badge f3-badge-err' });
  assert.deepEqual(formatDeployStatusBadge(''), { text: '未知', cls: 'f3-badge f3-badge-off' });

  assert.deepEqual(formatUnlockStatusBadge('unlocked'), { text: '已解锁', cls: 'f3-badge f3-badge-ok' });
  assert.deepEqual(formatUnlockStatusBadge('blocked'), { text: '未解锁', cls: 'f3-badge f3-badge-err' });
  assert.deepEqual(formatUnlockStatusBadge(''), { text: '未知', cls: 'f3-badge f3-badge-off' });

  assert.deepEqual(formatKeypairSummary({ private_key: 'priv', public_key: 'pub' }), {
    privateKey: 'priv',
    publicKey: 'pub',
    valid: true,
  });
  assert.deepEqual(formatKeypairSummary({ privateKey: 'priv' }), {
    privateKey: 'priv',
    publicKey: '',
    valid: false,
  });
});

test('certs/index.js pure helpers validate payloads, deploy checks, and merge providers', () => {
  assert.throws(() => buildAcmeRequestPayload({ domain: '' }), /域名不能为空/);
  assert.deepEqual(
    buildAcmeRequestPayload({ domain: ' example.com ', dns_provider_id: 2, include_root_domain: true }),
    {
      domain: 'example.com',
      include_root_domain: true,
      email: '',
      provider: 'letsencrypt',
      challenge_mode: 'dns',
      remote_server_id: 0,
      dns_provider_id: 2,
    },
  );
  assert.deepEqual(
    buildAcmeRequestPayload({ domain: 'a.com', challenge_mode: 'invalid_mode' }),
    {
      domain: 'a.com',
      include_root_domain: false,
      email: '',
      provider: 'letsencrypt',
      challenge_mode: 'standalone',
      remote_server_id: 0,
      dns_provider_id: 0,
    },
  );

  assert.throws(() => buildDeployCertificatePayload(0), /无效的证书 ID/);
  assert.throws(() => buildDeployCertificatePayload('abc'), /无效的证书 ID/);
  assert.deepEqual(buildDeployCertificatePayload('12'), { id: 12 });

  assert.throws(() => buildDnsProviderPayload({ name: '', provider_type: 'cf' }), /名称和提供商类型不能为空/);
  assert.throws(() => buildDnsProviderPayload({ name: 'cf', provider_type: 'cloudflare', credentials: '{bad' }), /凭据必须为合法 JSON/);
  assert.deepEqual(
    buildDnsProviderPayload({ name: 'CF', provider_type: 'cloudflare', credentials: '{"token":"abc"}' }),
    { name: 'CF', provider_type: 'cloudflare', credentials: { token: 'abc' } },
  );
  assert.deepEqual(
    buildDnsProviderPayload({ name: 'partial-only' }, { partial: true }),
    { name: 'partial-only', provider_type: '', credentials: {} },
  );

  assert.equal(canDeployCertificate(null), false);
  assert.equal(canDeployCertificate({ cert_pem: '---CERT---' }), true);
  assert.equal(canDeployCertificate({ has_cert: true }), true);
  assert.equal(canDeployCertificate({ status: 'VALID' }), true);
  assert.equal(canDeployCertificate({ status: 'pending' }), false);

  assert.deepEqual(
    mergeDnsProviders(
      [{ id: 2, name: 'B' }, { id: 1, name: 'A' }],
      [{ id: 2, _deleted: true }, { id: 1, name: 'A-updated' }, { id: 3, name: 'C' }],
    ),
    [{ id: 1, name: 'A-updated' }, { id: 3, name: 'C' }],
  );

  assert.equal(formatServerOptionLabel(null), '');
  assert.equal(formatServerOptionLabel({ id: 4, name: 'HK-1', ip_address: '1.2.3.4' }), '#4 HK-1 (1.2.3.4)');
  assert.equal(formatServerOptionLabel({ id: 5 }), '#5 未命名服务器');
});
