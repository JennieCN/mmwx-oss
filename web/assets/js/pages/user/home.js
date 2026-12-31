// user/home.js —— 用户面板首页（G4：概览与流量 / 我的节点 / 我的订阅 / 模板与脚本）
//
// 已接 op (ScopeUser / ScopePublic)：
//   [概览与流量]
//   33eec771d7c4427d user-index-overview          (用户概览与活跃节点数)
//   88f9f1a33527490e user-nodes                   (节点与模板列表)
//   8f8d888d1bdccacd user-settings                (用户可用节点列表)
//   57cae132ea8415aa user-list-subscriptions      (我的订阅列表)
//   6ada6023847d95c0 user-announcements           (系统公告)
//   66a47b707255a848 user-generate-qrcode         (生成个人订阅链接/二维码载荷)
//   61ad2af61d577b98 user-traffic-summary         (个人流量汇总)
//   8721157cbbb3e22f user-traffic-nodes           (按节点每日流量)
//   e8b35fbb6be26e4a user-traffic-live            (实时流量速率)
//   8d636507a61793fa public-refetch-interval      (公开刷新间隔配置)
//   2ce447e8003bcb38 user-node-package-membership (我的套餐分配)
//   d3df32eef05d2933 user-update-package-assignment (刷新套餐分配状态)
//   4e318111786ea323 create-user-renewal-request  (提交套餐续费申请)
//   ec03f0c77b76bbb8 list-user-renewal-requests   (我的续费申请记录)
//
//   [我的节点]
//   dfe4e95dc890b3e7 user-list-node-tags          (节点标签列表)
//   e2d17fe584a06f4a user-list-hidden-node-ids    (隐藏节点 ID 列表)
//   640519888aa2369f user-list-routed-outbounds   (我的路由出站列表)
//   78b3c27333acca70 user-list-proxy-groups       (代理组与分类列表)
//   f117a9285233f9a6 user-put-node-order          (保存节点排序)
//   2c340634e16fcb44 user-get-node-uri            (查看节点 URI)
//   8cdc25b1c7da925b user-create-node-share-link  (生成节点分享链接)
//   9485f71ec3fda7e2 user-create-node-from-config (从配置创建节点)
//   1ff408debcbd3788 user-import-nodes-from-url   (从 URL 导入节点)
//   59fc1790c701a0a8 user-import-nodes-content    (从文本内容导入节点)
//   a1e95811ec98d4e4 user-update-node-clash-config (更新节点 Clash 配置)
//   5325183afcfb0830 user-create-relay-node       (创建中继节点)
//   b24e81c613181999 user-delete-node-by-id       (删除节点)
//   3e33aa3fa1d07865 user-check-node-tcp          (节点 TCP 连通性检测)
//   73c35fb81e8de4f7 user-probe-node-reachability (节点可达性探测)
//   941c184d98d3fec8 user-node-health-report      (节点健康度上报)
//   5262578c5f1d9da2 user-country-flag            (主机地区/国旗识别)
//   b55c085edb0dfa85 user-get-node-route-map      (查看节点路由映射)
//   ef39d4fe0324b2e7 user-update-node-route-map   (更新节点路由映射)
//   318273f5e606716b user-create-routed-outbound  (创建路由出站)
//   f8b7f3909cac2988 user-update-routed-outbound  (更新路由出站)
//   d93a38e961595ed1 user-delete-routed-outbound  (删除路由出站)
//
//   [我的订阅]
//   6cc12cbfd467719f user-subscription-summary    (订阅汇总)
//   03d90896fe51a6bf list-subscribe-files         (订阅文件列表)
//   e5144641175465ab create-subscribe-file        (创建订阅文件)
//   2e7a4e5456e5ee15 create-subscribe-file-gap    (快速创建订阅文件)
//   eb0a746458d1835f update-subscribe-file        (更新订阅文件)
//   253f576a460a6ced patch-subscribe-file         (切换自动同步自定义规则)
//   74fbc8e94f3bbc9f update-subscribe-file-nodes  (更新订阅文件绑定节点)
//   0987742b14e8209f delete-subscribe-file        (删除订阅文件)
//   f79ef9dedfb31372 render-subscribe-file        (渲染订阅文件预览)
//   2f340475b5f37795 user-get-subscribe-file-content (读取订阅文件内容)
//   3c663bea0f6486c1 user-check-subscription-status  (检查订阅状态)
//   64741f24029f12df user-list-package-overlays   (套餐叠加配置列表)
//   665fee7d526279d8 user-upsert-package-overlay  (保存套餐叠加配置)
//   ee3ebd4984f563e2 list-proxy-provider-configs  (Proxy Provider 配置列表)
//   d085f3ce54ef9cb9 create-proxy-provider-config (创建 Proxy Provider 配置)
//   9198b1cbca2ea8f0 update-proxy-provider-config (更新 Proxy Provider 配置)
//   3af6492e553c9d13 delete-proxy-provider-config (删除 Proxy Provider 配置)
//   158cdc3147230275 user-create-proxy-provider-from-sub (从外部订阅创建 Proxy Provider)
//   af7f3120dba36079 user-get-proxy-providers     (查询 Proxy Providers 详情)
//   c590c295e82011f0 user-validate-sub-filters    (校验订阅过滤正则)
//
//   [模板与脚本]
//   7884ebdf176b2af9 user-get-default-template    (查询默认模板)
//   d37c962a9c279396 user-set-default-template    (设置个人默认模板文件名)
//   8a7762a677893f55 get-rule-templates-visibility (查询隐藏的规则模板)
//   489747ea5a2e3f87 put-rule-templates-visibility (保存隐藏的规则模板)
//   9b6c316304e8bcfc user-get-rule-template-content (读取规则模板内容)
//   4b04d6a4d054ba3e create-template              (创建模板)
//   0e5ac739d369dc2b update-template              (更新模板)
//   f858f60ebc18800c delete-template              (删除模板)
//   db837f63f4498e0c user-create-template-from-url (从 URL 创建模板)
//   b180d98e9f2a9c67 user-import-template-local   (本地导入模板)
//   f30ee91a922de075 user-validate-template-yaml  (校验模板 YAML)
//   2f46233711109c4c user-preview-template-yaml   (预览模板 YAML)
//   af570229eb9f7cce user-render-template-proxies (渲染模板代理)
//   4a24a56756611ff3 user-convert-template-v2-to-v3 (模板 V2 转 V3)
//   a9cfc9865117504d user-convert-sub-to-template (订阅文件转模板)
//   f0aaa0e23b1fc2bc list-override-scripts        (覆写脚本列表)
//   198fc8c18961174d put-override-script          (保存覆写脚本)
//   6fa465304ddfb1ba delete-override-script       (删除覆写脚本)
//
// 已接至 auth/login.js 的公开登录前配置 op（H1 收尾确认）：
//   af27c2a2aa96215b public-domain-check          (登录前域名检查 → auth/login.js)
//   178178240b76b6b5 public-panel-config          (登录前公开面板配置 → auth/login.js)
//   1cc154aa90bce5bd public-panel-domain          (登录前公开面板域名 → auth/login.js)

import { dataTable, emptyState, errorState, escapeHtml, formatBytes, formField, openModal, skeleton, toast } from '../../ui.js';
import { ensureG4Styles } from './forward.js';

export const USER_TABS = [
  { id: 'overview', label: '概览与流量' },
  { id: 'nodes', label: '我的节点' },
  { id: 'subscriptions', label: '我的订阅' },
  { id: 'templates', label: '模板与脚本' },
];

export const OPS = {
  // Overview & Traffic
  OVERVIEW: '33eec771d7c4427d',
  USER_NODES: '88f9f1a33527490e',
  USER_SETTINGS: '8f8d888d1bdccacd',
  SUBSCRIPTIONS: '57cae132ea8415aa',
  ANNOUNCEMENTS: '6ada6023847d95c0',
  GEN_QR: '66a47b707255a848',
  TRAFFIC_SUMMARY: '61ad2af61d577b98',
  TRAFFIC_NODES: '8721157cbbb3e22f',
  TRAFFIC_LIVE: 'e8b35fbb6be26e4a',
  REFETCH_INTERVAL: '8d636507a61793fa',
  PKG_MEMBERSHIP: '2ce447e8003bcb38',
  UPDATE_PKG_ASSIGNMENT: 'd3df32eef05d2933',
  CREATE_RENEWAL: '4e318111786ea323',
  LIST_RENEWALS: 'ec03f0c77b76bbb8',
  // Nodes
  NODE_TAGS: 'dfe4e95dc890b3e7',
  HIDDEN_NODE_IDS: 'e2d17fe584a06f4a',
  ROUTED_OUTBOUNDS: '640519888aa2369f',
  PROXY_GROUPS: '78b3c27333acca70',
  PUT_NODE_ORDER: 'f117a9285233f9a6',
  GET_NODE_URI: '2c340634e16fcb44',
  SHARE_NODES: '8cdc25b1c7da925b',
  CREATE_NODE_CFG: '9485f71ec3fda7e2',
  IMPORT_NODES_URL: '1ff408debcbd3788',
  IMPORT_NODES_CONTENT: '59fc1790c701a0a8',
  UPDATE_NODE_CLASH: 'a1e95811ec98d4e4',
  CREATE_RELAY_NODE: '5325183afcfb0830',
  DELETE_NODE: 'b24e81c613181999',
  CHECK_NODE_TCP: '3e33aa3fa1d07865',
  PROBE_NODE: '73c35fb81e8de4f7',
  NODE_HEALTH_REPORT: '941c184d98d3fec8',
  COUNTRY_FLAG: '5262578c5f1d9da2',
  GET_ROUTE_MAP: 'b55c085edb0dfa85',
  PUT_ROUTE_MAP: 'ef39d4fe0324b2e7',
  CREATE_ROUTED: '318273f5e606716b',
  UPDATE_ROUTED: 'f8b7f3909cac2988',
  DELETE_ROUTED: 'd93a38e961595ed1',
  // Subscriptions
  SUB_SUMMARY: '6cc12cbfd467719f',
  LIST_SUB_FILES: '03d90896fe51a6bf',
  CREATE_SUB_FILE: 'e5144641175465ab',
  CREATE_SUB_FILE_GAP: '2e7a4e5456e5ee15',
  UPDATE_SUB_FILE: 'eb0a746458d1835f',
  PATCH_SUB_FILE: '253f576a460a6ced',
  UPDATE_SUB_NODES: '74fbc8e94f3bbc9f',
  DELETE_SUB_FILE: '0987742b14e8209f',
  RENDER_SUB_FILE: 'f79ef9dedfb31372',
  GET_SUB_CONTENT: '2f340475b5f37795',
  CHECK_SUB_STATUS: '3c663bea0f6486c1',
  LIST_OVERLAYS: '64741f24029f12df',
  UPSERT_OVERLAY: '665fee7d526279d8',
  LIST_PP_CONFIGS: 'ee3ebd4984f563e2',
  CREATE_PP_CONFIG: 'd085f3ce54ef9cb9',
  UPDATE_PP_CONFIG: '9198b1cbca2ea8f0',
  DELETE_PP_CONFIG: '3af6492e553c9d13',
  CREATE_PP_FROM_SUB: '158cdc3147230275',
  GET_PP_PROVIDERS: 'af7f3120dba36079',
  VALIDATE_SUB_FILTERS: 'c590c295e82011f0',
  // Templates & Scripts
  GET_DEFAULT_TPL: '7884ebdf176b2af9',
  SET_DEFAULT_TPL: 'd37c962a9c279396',
  GET_RULE_TPL_VIS: '8a7762a677893f55',
  PUT_RULE_TPL_VIS: '489747ea5a2e3f87',
  GET_RULE_TPL_CONTENT: '9b6c316304e8bcfc',
  CREATE_TPL: '4b04d6a4d054ba3e',
  UPDATE_TPL: '0e5ac739d369dc2b',
  DELETE_TPL: 'f858f60ebc18800c',
  CREATE_TPL_URL: 'db837f63f4498e0c',
  IMPORT_TPL_LOCAL: 'b180d98e9f2a9c67',
  VALIDATE_TPL_YAML: 'f30ee91a922de075',
  PREVIEW_TPL_YAML: '2f46233711109c4c',
  RENDER_TPL_PROXIES: 'af570229eb9f7cce',
  CONVERT_TPL_V2_V3: '4a24a56756611ff3',
  CONVERT_SUB_TO_TPL: 'a9cfc9865117504d',
  LIST_OVERRIDE_SCRIPTS: 'f0aaa0e23b1fc2bc',
  PUT_OVERRIDE_SCRIPT: '198fc8c18961174d',
  DELETE_OVERRIDE_SCRIPT: '6fa465304ddfb1ba',
};

let activeTabId = 'overview';

export function selectUserTab(id) {
  return USER_TABS.some((t) => t.id === id) ? id : 'overview';
}

export function parseIntIdList(raw) {
  return String(raw || '')
    .split(/[\s,]+/)
    .map((x) => Number(x.trim()))
    .filter((n) => Number.isInteger(n) && n > 0);
}

export function parseStringList(raw) {
  return String(raw || '')
    .split(/[\s,]+/)
    .map((x) => x.trim())
    .filter(Boolean);
}

async function safeUserCall(client, op, payload = null, opts = {}) {
  try {
    const res = await client.call(op, payload, { scope: 'user', ...opts });
    return res?.data || {};
  } catch (err) {
    if (err && err.httpStatus === 401) throw err;
    return {};
  }
}

function showCodeModal(title, content) {
  const pre = document.createElement('pre');
  pre.className = 'g4-pre';
  pre.textContent = typeof content === 'string' ? content : JSON.stringify(content, null, 2);
  openModal({ title, content: pre, hideFooter: true });
}

function confirmDanger(title, message, onConfirm) {
  openModal({
    title,
    content: `<p>${escapeHtml(message)}</p>`,
    okText: '确认执行',
    onOk: async () => {
      await onConfirm();
      return true;
    },
  });
}

function makeInput(value = '', placeholder = '', type = 'text') {
  const el = document.createElement('input');
  el.type = type;
  el.className = 'ui-input';
  el.value = value == null ? '' : String(value);
  if (placeholder) el.placeholder = placeholder;
  return el;
}

function makeTextarea(value = '', placeholder = '', rows = 5) {
  const el = document.createElement('textarea');
  el.className = 'ui-input';
  el.rows = rows;
  el.value = value == null ? '' : String(value);
  if (placeholder) el.placeholder = placeholder;
  return el;
}

function openFieldsModal({ title, fields, okText = '提交', onSubmit }) {
  const box = document.createElement('div');
  box.className = 'ui-form-stack';
  const refs = {};
  for (const f of fields) {
    let input;
    if (f.type === 'textarea') {
      input = makeTextarea(f.value, f.placeholder, f.rows || 4);
    } else if (f.type === 'select') {
      input = document.createElement('select');
      input.className = 'ui-select';
      input.innerHTML = (f.options || [])
        .map((o) => `<option value="${escapeHtml(o.value)}" ${String(o.value) === String(f.value) ? 'selected' : ''}>${escapeHtml(o.label)}</option>`)
        .join('');
    } else if (f.type === 'checkbox') {
      input = document.createElement('input');
      input.type = 'checkbox';
      input.checked = Boolean(f.value);
    } else {
      input = makeInput(f.value, f.placeholder, f.type || 'text');
    }
    refs[f.name] = input;
    box.appendChild(formField(f.label, input, { hint: f.hint || '' }));
  }
  openModal({
    title,
    content: box,
    okText,
    onOk: async () => {
      const values = {};
      for (const f of fields) {
        values[f.name] = f.type === 'checkbox' ? refs[f.name].checked : refs[f.name].value;
      }
      const res = await onSubmit(values);
      return res !== false;
    },
  });
}

async function renderOverviewTab(mount, ctx, baseData) {
  const { client } = ctx;
  const { overview, nodes, subs, announcements, qrRes } = baseData;
  const [trafficSum, trafficNodes, trafficLive, refetchRes, pkgMemRes, renewalsRes] = await Promise.all([
    safeUserCall(client, OPS.TRAFFIC_SUMMARY),
    safeUserCall(client, OPS.TRAFFIC_NODES),
    safeUserCall(client, OPS.TRAFFIC_LIVE),
    safeUserCall(client, OPS.REFETCH_INTERVAL, null, { scope: 'user' }),
    safeUserCall(client, OPS.PKG_MEMBERSHIP),
    safeUserCall(client, OPS.LIST_RENEWALS),
  ]);

  const subPath = qrRes.qr_payload || (qrRes.token ? `/sub/${qrRes.token}` : '');
  const fullSubUrl = subPath ? `${typeof window !== 'undefined' ? window.location.origin : ''}${subPath}` : '';
  const pkgAssignments = pkgMemRes.assignments || [];
  const renewals = renewalsRes.items || [];
  const trafficRows = trafficNodes.items || trafficNodes.nodes || [];
  const interval = refetchRes.interval || refetchRes.public_refetch_interval || 30;

  mount.innerHTML = `
    <div class="ui-grid ui-grid-3 g4-section-gap">
      <div class="ui-stat-card">
        <div class="ui-stat-label">可用节点</div>
        <div class="ui-stat-value">${nodes.length}</div>
        <div class="ui-stat-sub">活跃节点：${Number(overview.active_nodes || 0)}</div>
      </div>
      <div class="ui-stat-card">
        <div class="ui-stat-label">累计流量</div>
        <div class="ui-stat-value">${escapeHtml(formatBytes(trafficSum.total || 0))}</div>
        <div class="ui-stat-sub">上行 ${escapeHtml(formatBytes(trafficSum.uplink || 0))} / 下行 ${escapeHtml(formatBytes(trafficSum.downlink || 0))}</div>
      </div>
      <div class="ui-stat-card">
        <div class="ui-stat-label">实时流量速率</div>
        <div class="ui-stat-value">${escapeHtml(formatBytes((trafficLive.upload_speed || 0) + (trafficLive.download_speed || 0)))}/s</div>
        <div class="ui-stat-sub">建议刷新间隔：${Number(interval)} 秒 · 我的订阅 ${subs.length}</div>
      </div>
    </div>

    <div class="ui-card g4-section-gap">
      <div class="ui-card-title">
        <span>我的订阅地址（短码：${escapeHtml(qrRes.short_code || '未生成')}）</span>
        <button type="button" class="ui-btn ui-btn-sm ui-btn-primary" data-action="copy-sub" ${fullSubUrl ? '' : 'disabled'}>复制订阅链接</button>
      </div>
      <div class="ui-form-field">
        <input type="text" class="ui-input" readonly value="${escapeHtml(fullSubUrl || '暂无订阅令牌')}">
      </div>
    </div>

    <div class="ui-grid ui-grid-2 g4-section-gap">
      <div class="ui-card">
        <div class="ui-card-title"><span>我的套餐分配</span></div>
        <div data-role="pkg-mem-mount"></div>
      </div>
      <div class="ui-card">
        <div class="ui-card-title">
          <span>套餐续费申请</span>
          <button type="button" class="ui-btn ui-btn-sm ui-btn-primary" data-action="new-renewal">提交续费申请</button>
        </div>
        <div data-role="renewals-mount"></div>
      </div>
    </div>

    <div class="ui-grid ui-grid-2">
      <div class="ui-card">
        <div class="ui-card-title"><span>节点每日流量明细</span></div>
        <div data-role="traffic-nodes-mount"></div>
      </div>
      <div class="ui-card">
        <div class="ui-card-title"><span>系统公告</span></div>
        <div data-role="announcements-mount"></div>
      </div>
    </div>
  `;

  mount.querySelector('[data-action="copy-sub"]')?.addEventListener('click', async () => {
    if (!fullSubUrl) return;
    try {
      await navigator.clipboard.writeText(fullSubUrl);
      toast('订阅链接已复制', 'success');
    } catch {
      toast('请手动复制输入框中的订阅链接', 'info');
    }
  });

  mount.querySelector('[data-role="pkg-mem-mount"]').appendChild(
    dataTable({
      columns: [
        { key: 'assignment_id', label: '分配 ID' },
        { key: 'package_name', label: '套餐名称' },
        { key: 'status', label: '状态' },
        { key: 'short_code', label: '短码' },
      ],
      rows: pkgAssignments,
      actions: (row) => [
        {
          label: '刷新分配',
          onClick: async () => {
            await client.call(OPS.UPDATE_PKG_ASSIGNMENT, { assignment_id: row.assignment_id }, { scope: 'user' });
            toast('套餐分配已同步', 'success');
            ctx.refresh();
          },
        },
      ],
      emptyText: '暂无套餐分配记录',
    }),
  );

  mount.querySelector('[data-role="renewals-mount"]').appendChild(
    dataTable({
      columns: [
        { key: 'request_token', label: '申请单号' },
        { key: 'package_name', label: '套餐' },
        { key: 'renew_days', label: '续费天数' },
        { key: 'status', label: '状态' },
      ],
      rows: renewals,
      emptyText: '暂无续费申请记录',
    }),
  );

  mount.querySelector('[data-action="new-renewal"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '提交套餐续费申请',
      fields: [
        { name: 'package_id', label: '套餐 ID', type: 'number', value: pkgAssignments[0]?.package_id || 1 },
        { name: 'renew_days', label: '续费天数', type: 'number', value: 30 },
        { name: 'passphrase', label: '口令/备注凭证', placeholder: '请输入续费口令（必填）' },
      ],
      onSubmit: async (vals) => {
        if (!vals.passphrase.trim()) {
          toast('请填写口令凭证', 'warning');
          return false;
        }
        await client.call(
          OPS.CREATE_RENEWAL,
          {
            package_id: Number(vals.package_id || 0),
            renew_days: Number(vals.renew_days || 30),
            passphrase: vals.passphrase.trim(),
          },
          { scope: 'user' },
        );
        toast('续费申请已提交', 'success');
        ctx.refresh();
        return true;
      },
    });
  });

  mount.querySelector('[data-role="traffic-nodes-mount"]').appendChild(
    dataTable({
      columns: [
        { key: 'date', label: '日期' },
        { key: 'node_name', label: '节点' },
        { key: 'uplink', label: '上行', render: (v) => escapeHtml(formatBytes(v)) },
        { key: 'downlink', label: '下行', render: (v) => escapeHtml(formatBytes(v)) },
      ],
      rows: trafficRows,
      emptyText: '暂无每日流量记录',
    }),
  );

  const annMount = mount.querySelector('[data-role="announcements-mount"]');
  if (!Array.isArray(announcements) || announcements.length === 0) {
    annMount.appendChild(emptyState('暂无公告'));
  } else {
    annMount.appendChild(
      dataTable({
        columns: [
          { key: 'title', label: '标题' },
          { key: 'body', label: '内容', render: (v, r) => escapeHtml(v || r?.content || '-') },
          { key: 'created_at', label: '发布时间' },
        ],
        rows: announcements,
      }),
    );
  }
}

async function renderNodesTab(mount, ctx, baseData) {
  const { client } = ctx;
  const { nodes } = baseData;
  const [tagsRes, hiddenRes, routedRes, groupsRes] = await Promise.all([
    safeUserCall(client, OPS.NODE_TAGS),
    safeUserCall(client, OPS.HIDDEN_NODE_IDS),
    safeUserCall(client, OPS.ROUTED_OUTBOUNDS),
    safeUserCall(client, OPS.PROXY_GROUPS),
  ]);

  const tags = tagsRes.tags || [];
  const hiddenIds = hiddenRes.ids || [];
  const routedOutbounds = routedRes.items || routedRes.outbounds || [];
  const proxyGroups = groupsRes.groups || [];

  mount.innerHTML = `
    <div class="ui-card g4-section-gap">
      <div class="ui-card-title">
        <span>节点工具栏（标签：${escapeHtml(tags.join('、') || '无')} · 隐藏节点数：${hiddenIds.length}）</span>
        <div class="g4-toolbar">
          <button type="button" class="ui-btn ui-btn-sm ui-btn-primary" data-action="create-node-cfg">新建节点</button>
          <button type="button" class="ui-btn ui-btn-sm" data-action="import-url">URL 导入</button>
          <button type="button" class="ui-btn ui-btn-sm" data-action="import-content">文本导入</button>
          <button type="button" class="ui-btn ui-btn-sm" data-action="share-nodes">生成分享链接</button>
          <button type="button" class="ui-btn ui-btn-sm" data-action="save-node-order">保存节点排序</button>
          <button type="button" class="ui-btn ui-btn-sm" data-action="tcp-check">TCP / 可达性探测</button>
          <button type="button" class="ui-btn ui-btn-sm" data-action="country-flag">地区识别</button>
        </div>
      </div>
      <p class="ui-page-desc">可用代理组：${escapeHtml(proxyGroups.join(' / ') || '-')}</p>
      <div data-role="nodes-table-mount"></div>
    </div>

    <div class="ui-card">
      <div class="ui-card-title">
        <span>我的路由出站</span>
        <button type="button" class="ui-btn ui-btn-sm ui-btn-primary" data-action="create-routed">新建路由出站</button>
      </div>
      <div data-role="routed-table-mount"></div>
    </div>
  `;

  mount.querySelector('[data-role="nodes-table-mount"]').appendChild(
    dataTable({
      columns: [
        { key: 'id', label: 'ID' },
        { key: 'node_name', label: '节点名称' },
        { key: 'protocol', label: '协议' },
        {
          key: 'enabled',
          label: '状态',
          render: (v) => `<span class="ui-badge ${v ? 'ui-badge-success' : 'ui-badge-danger'}">${v ? '可用' : '停用'}</span>`,
        },
      ],
      rows: nodes,
      actions: (row) => [
        {
          label: 'URI',
          onClick: async () => {
            const res = await client.call(OPS.GET_NODE_URI, null, { scope: 'user', p: [row.id], q: { id: String(row.id) } });
            showCodeModal(`节点 URI #${row.id}`, res?.data?.uri || '无原始 URI');
          },
        },
        {
          label: 'Clash配置',
          onClick: () => {
            openFieldsModal({
              title: `更新 Clash 配置 #${row.id}`,
              fields: [
                { name: 'landing_outbound', label: '落地出站标签', placeholder: '可选' },
                { name: 'clash_config', label: 'Clash JSON 配置', type: 'textarea', value: '{}' },
              ],
              onSubmit: async (vals) => {
                let parsed = {};
                try {
                  parsed = JSON.parse(vals.clash_config || '{}');
                } catch {
                  toast('Clash 配置必须是合法 JSON', 'warning');
                  return false;
                }
                await client.call(
                  OPS.UPDATE_NODE_CLASH,
                  { clash_config: parsed, landing_outbound: vals.landing_outbound.trim() },
                  { scope: 'user', q: `id=${row.id}` },
                );
                toast('Clash 配置已更新', 'success');
                return true;
              },
            });
          },
        },
        {
          label: '路由映射',
          onClick: async () => {
            const res = await client.call(OPS.GET_ROUTE_MAP, null, { scope: 'user', q: `node_id=${row.id}` });
            openFieldsModal({
              title: `节点路由映射 #${row.id}`,
              fields: [
                { name: 'route_json', label: '路由映射 JSON', type: 'textarea', value: JSON.stringify(res?.data || {}, null, 2) },
              ],
              onSubmit: async (vals) => {
                let body = {};
                try {
                  body = JSON.parse(vals.route_json || '{}');
                } catch {
                  toast('请输入合法 JSON', 'warning');
                  return false;
                }
                await client.call(OPS.PUT_ROUTE_MAP, body, { scope: 'user', q: `node_id=${row.id}` });
                toast('路由映射已更新', 'success');
                return true;
              },
            });
          },
        },
        {
          label: '中继',
          onClick: () => {
            openFieldsModal({
              title: `创建中继节点（源 #${row.id}）`,
              fields: [
                { name: 'relay_server', label: '中继服务器地址', placeholder: '例如：relay.example.com' },
                { name: 'relay_port', label: '中继端口', type: 'number', value: 443 },
                { name: 'name_suffix', label: '名称后缀', value: '-relay' },
              ],
              onSubmit: async (vals) => {
                if (!vals.relay_server.trim() || Number(vals.relay_port) <= 0) {
                  toast('请填写有效的中继地址和端口', 'warning');
                  return false;
                }
                await client.call(
                  OPS.CREATE_RELAY_NODE,
                  {
                    relay_server: vals.relay_server.trim(),
                    relay_port: Number(vals.relay_port),
                    name_suffix: vals.name_suffix,
                  },
                  { scope: 'user', q: `id=${row.id}` },
                );
                toast('中继节点已创建', 'success');
                ctx.refresh();
                return true;
              },
            });
          },
        },
        {
          label: '健康上报',
          onClick: async () => {
            await client.call(OPS.NODE_HEALTH_REPORT, { node_id: row.id, healthy: true, label: row.node_name || '' }, { scope: 'user' });
            toast('节点健康状态已上报', 'success');
          },
        },
        {
          label: '删除',
          danger: true,
          onClick: () => {
            confirmDanger('确认删除节点', `确定删除节点 #${row.id} (${row.node_name || ''}) 吗？`, async () => {
              await client.call(OPS.DELETE_NODE, null, { scope: 'user', p: [row.id], q: { id: String(row.id) } });
              toast('节点已删除', 'success');
              ctx.refresh();
            });
          },
        },
      ],
      emptyText: '暂无可用节点',
    }),
  );

  mount.querySelector('[data-action="create-node-cfg"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '从配置创建节点',
      fields: [
        { name: 'node_name', label: '节点名称', placeholder: '例如：HK-01' },
        { name: 'protocol', label: '协议', value: 'vless' },
        { name: 'raw_url', label: '节点链接 (可选)', placeholder: 'vless://...' },
      ],
      onSubmit: async (vals) => {
        await client.call(
          OPS.CREATE_NODE_CFG,
          { node_name: vals.node_name.trim(), protocol: vals.protocol.trim(), raw_url: vals.raw_url.trim() },
          { scope: 'user' },
        );
        toast('节点已创建', 'success');
        ctx.refresh();
        return true;
      },
    });
  });

  mount.querySelector('[data-action="import-url"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '从 URL 导入节点',
      fields: [
        { name: 'url', label: '订阅 URL', placeholder: 'https://...' },
        { name: 'user_agent', label: 'User-Agent', value: 'clash-verge' },
        { name: 'force_node_skip_cert', label: '跳过证书校验', type: 'checkbox', value: false },
      ],
      onSubmit: async (vals) => {
        const res = await client.call(OPS.IMPORT_NODES_URL, vals, { scope: 'user' });
        toast(`URL 解析完成，节点数：${Number(res?.data?.count || 0)}`, 'success');
        return true;
      },
    });
  });

  mount.querySelector('[data-action="import-content"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '从内容导入节点',
      fields: [
        { name: 'name', label: '批次名称', placeholder: '可选' },
        { name: 'content', label: '节点链接内容（每行一条）', type: 'textarea', placeholder: 'vmess://...\nvless://...' },
        { name: 'force_node_skip_cert', label: '跳过证书校验', type: 'checkbox', value: false },
      ],
      onSubmit: async (vals) => {
        if (!vals.content.trim()) {
          toast('请输入节点内容', 'warning');
          return false;
        }
        const res = await client.call(OPS.IMPORT_NODES_CONTENT, vals, { scope: 'user' });
        toast(`已解析 ${Number(res?.data?.count || 0)} 个节点`, 'success');
        return true;
      },
    });
  });

  mount.querySelector('[data-action="share-nodes"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '生成节点分享链接',
      fields: [
        { name: 'node_ids', label: '节点 ID（逗号分隔）', value: nodes.map((n) => n.id).slice(0, 3).join(',') },
        { name: 'max_access', label: '最大访问次数', type: 'number', value: 10 },
        { name: 'expire_seconds', label: '有效期（秒）', type: 'number', value: 86400 },
      ],
      onSubmit: async (vals) => {
        const node_ids = parseIntIdList(vals.node_ids);
        if (node_ids.length === 0) {
          toast('请填写至少一个有效节点 ID', 'warning');
          return false;
        }
        const res = await client.call(
          OPS.SHARE_NODES,
          { node_ids, max_access: Number(vals.max_access || 0), expire_seconds: Number(vals.expire_seconds || 0) },
          { scope: 'user' },
        );
        showCodeModal('节点分享令牌', res?.data || {});
        return true;
      },
    });
  });

  mount.querySelector('[data-action="save-node-order"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '保存节点排序',
      fields: [
        { name: 'node_order', label: '节点 ID 顺序（逗号分隔）', value: nodes.map((n) => n.id).join(',') },
      ],
      onSubmit: async (vals) => {
        await client.call(OPS.PUT_NODE_ORDER, { node_order: parseIntIdList(vals.node_order) }, { scope: 'user' });
        toast('节点排序已保存', 'success');
        return true;
      },
    });
  });

  mount.querySelector('[data-action="tcp-check"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '节点 TCP 与可达性探测',
      fields: [
        { name: 'host', label: '目标主机', placeholder: '1.2.3.4 或 domain.com' },
        { name: 'port', label: '端口', type: 'number', value: 443 },
        { name: 'protocol', label: '协议', value: 'tcp' },
      ],
      onSubmit: async (vals) => {
        const payload = { host: vals.host.trim(), port: Number(vals.port || 0), protocol: vals.protocol, timeout: 3000 };
        const [tcpRes, probeRes] = await Promise.all([
          client.call(OPS.CHECK_NODE_TCP, payload, { scope: 'user' }),
          client.call(OPS.PROBE_NODE, payload, { scope: 'user' }),
        ]);
        showCodeModal('连通性探测结果', { tcp: tcpRes?.data, probe: probeRes?.data });
        return true;
      },
    });
  });

  mount.querySelector('[data-action="country-flag"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '主机国家/地区识别',
      fields: [{ name: 'host', label: '主机名或节点名称', placeholder: 'hk.example.com' }],
      onSubmit: async (vals) => {
        const res = await client.call(OPS.COUNTRY_FLAG, null, { scope: 'user', q: `host=${encodeURIComponent(vals.host.trim())}` });
        showCodeModal('地区识别结果', res?.data || {});
        return true;
      },
    });
  });

  mount.querySelector('[data-action="create-routed"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '新建路由出站',
      fields: [
        { name: 'label', label: '标签', placeholder: '例如：US-Landing' },
        { name: 'node_name', label: '节点名称', placeholder: '可选，默认同标签' },
        { name: 'parent_node_id', label: '前置节点 ID', type: 'number', value: 0 },
        { name: 'target_node_id', label: '目标节点 ID', type: 'number', value: 0 },
        { name: 'outbound', label: '出站标签', value: 'direct' },
      ],
      onSubmit: async (vals) => {
        if (!vals.label.trim()) {
          toast('请填写标签', 'warning');
          return false;
        }
        await client.call(
          OPS.CREATE_ROUTED,
          {
            label: vals.label.trim(),
            node_name: vals.node_name.trim(),
            parent_node_id: Number(vals.parent_node_id || 0),
            target_node_id: Number(vals.target_node_id || 0),
            outbound: vals.outbound.trim(),
          },
          { scope: 'user' },
        );
        toast('路由出站已创建', 'success');
        ctx.refresh();
        return true;
      },
    });
  });

  mount.querySelector('[data-role="routed-table-mount"]').appendChild(
    dataTable({
      columns: [
        { key: 'id', label: 'ID' },
        { key: 'inbound_tag', label: '入站标签' },
        { key: 'outbound_tag', label: '出站标签' },
        { key: 'server_id', label: '服务器 ID' },
      ],
      rows: routedOutbounds,
      actions: (row) => [
        {
          label: '更新',
          onClick: () => {
            openFieldsModal({
              title: `更新路由出站 #${row.id}`,
              fields: [
                { name: 'outbound', label: '出站标签', value: row.outbound_tag || '' },
                { name: 'balancer_tag', label: '均衡器标签', value: '' },
                { name: 'target_node_id', label: '目标节点 ID', type: 'number', value: 0 },
              ],
              onSubmit: async (vals) => {
                const payload = { outbound: vals.outbound.trim(), balancer_tag: vals.balancer_tag.trim() };
                if (Number(vals.target_node_id) > 0) payload.target_node_id = Number(vals.target_node_id);
                await client.call(OPS.UPDATE_ROUTED, payload, { scope: 'user', q: `id=${row.id}` });
                toast('路由出站已更新', 'success');
                ctx.refresh();
                return true;
              },
            });
          },
        },
        {
          label: '删除',
          danger: true,
          onClick: () => {
            confirmDanger('确认删除路由出站', `确定删除路由出站 #${row.id} 吗？`, async () => {
              await client.call(OPS.DELETE_ROUTED, null, { scope: 'user', p: [row.id], q: { id: String(row.id) } });
              toast('路由出站已删除', 'success');
              ctx.refresh();
            });
          },
        },
      ],
      emptyText: '暂无路由出站配置',
    }),
  );
}

async function renderSubscriptionsTab(mount, ctx, baseData) {
  const { client } = ctx;
  const { subs } = baseData;
  const [subSum, subFilesRes, overlaysRes, ppConfigsRes, ppListRes] = await Promise.all([
    safeUserCall(client, OPS.SUB_SUMMARY),
    safeUserCall(client, OPS.LIST_SUB_FILES),
    safeUserCall(client, OPS.LIST_OVERLAYS),
    safeUserCall(client, OPS.LIST_PP_CONFIGS),
    safeUserCall(client, OPS.GET_PP_PROVIDERS),
  ]);

  const subFiles = subFilesRes.subscribe_files || subFilesRes.items || [];
  const overlays = overlaysRes.overlays || [];
  const ppConfigs = ppConfigsRes.configs || ppConfigsRes.items || [];
  const ppProviders = ppListRes.proxy_providers || [];

  mount.innerHTML = `
    <div class="ui-card g4-section-gap">
      <div class="ui-card-title">
        <span>订阅文件管理（分配订阅：${subs.length} · 汇总：${escapeHtml(JSON.stringify(subSum.count ?? subSum.total ?? subs.length))}）</span>
        <div class="g4-toolbar">
          <button type="button" class="ui-btn ui-btn-sm ui-btn-primary" data-action="new-sub-file">新建订阅文件</button>
          <button type="button" class="ui-btn ui-btn-sm" data-action="quick-sub-file">快速新建</button>
          <button type="button" class="ui-btn ui-btn-sm" data-action="validate-filters">校验过滤正则</button>
        </div>
      </div>
      <div data-role="sub-files-mount"></div>
    </div>

    <div class="ui-grid ui-grid-2">
      <div class="ui-card">
        <div class="ui-card-title">
          <span>套餐叠加配置</span>
          <button type="button" class="ui-btn ui-btn-sm ui-btn-primary" data-action="upsert-overlay">设置叠加</button>
        </div>
        <div data-role="overlays-mount"></div>
      </div>

      <div class="ui-card">
        <div class="ui-card-title">
          <span>Proxy Provider 配置（已加载 ${ppProviders.length}）</span>
          <div class="g4-toolbar">
            <button type="button" class="ui-btn ui-btn-sm ui-btn-primary" data-action="new-pp">新建配置</button>
            <button type="button" class="ui-btn ui-btn-sm" data-action="pp-from-sub">从订阅导入</button>
          </div>
        </div>
        <div data-role="pp-configs-mount"></div>
      </div>
    </div>
  `;

  const openCreateSubFile = (op) => {
    openFieldsModal({
      title: '新建订阅文件',
      fields: [
        { name: 'name', label: '订阅名称', placeholder: '例如：主订阅' },
        { name: 'filename', label: '文件名', placeholder: '例如：main.yaml' },
        { name: 'type', label: '类型', type: 'select', value: 'create', options: [{ value: 'create', label: 'create' }, { value: 'import', label: 'import' }, { value: 'upload', label: 'upload' }, { value: 'package', label: 'package' }] },
        { name: 'description', label: '描述', placeholder: '可选' },
        { name: 'url', label: '来源 URL', placeholder: '可选' },
      ],
      onSubmit: async (vals) => {
        if (!vals.name.trim() || !vals.filename.trim()) {
          toast('请填写名称和文件名', 'warning');
          return false;
        }
        await client.call(op, vals, { scope: 'user' });
        toast('订阅文件已创建', 'success');
        ctx.refresh();
        return true;
      },
    });
  };

  mount.querySelector('[data-action="new-sub-file"]')?.addEventListener('click', () => openCreateSubFile(OPS.CREATE_SUB_FILE));
  mount.querySelector('[data-action="quick-sub-file"]')?.addEventListener('click', () => openCreateSubFile(OPS.CREATE_SUB_FILE_GAP));

  mount.querySelector('[data-action="validate-filters"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '校验订阅过滤正则',
      fields: [
        { name: 'subscription_id', label: '订阅 ID', type: 'number', value: subFiles[0]?.id || 0 },
        { name: 'filter', label: '包含正则 (filter)', placeholder: '例如：HK|SG' },
        { name: 'exclude_filter', label: '排除正则 (exclude_filter)', placeholder: '例如：过期|剩余' },
        { name: 'geo_ip_filter', label: 'GeoIP 正则', placeholder: '可选' },
      ],
      onSubmit: async (vals) => {
        await client.call(
          OPS.VALIDATE_SUB_FILTERS,
          {
            subscription_id: Number(vals.subscription_id || 0),
            filter: vals.filter,
            exclude_filter: vals.exclude_filter,
            geo_ip_filter: vals.geo_ip_filter,
          },
          { scope: 'user' },
        );
        toast('过滤正则校验通过', 'success');
        return true;
      },
    });
  });

  mount.querySelector('[data-role="sub-files-mount"]').appendChild(
    dataTable({
      columns: [
        { key: 'id', label: 'ID' },
        { key: 'name', label: '名称' },
        { key: 'filename', label: '文件名' },
        { key: 'type', label: '类型' },
        { key: 'auto_sync_custom_rules', label: '自动同步规则', render: (v) => (v ? '开启' : '关闭') },
      ],
      rows: subFiles,
      actions: (row) => [
        {
          label: '渲染预览',
          onClick: async () => {
            const res = await client.call(OPS.RENDER_SUB_FILE, null, { scope: 'user', p: [row.id], q: `id=${row.id}&t=clash&save=0` });
            showCodeModal(`渲染预览：${row.filename}`, res?.data?.content || '');
          },
        },
        {
          label: '读文件',
          onClick: async () => {
            const res = await client.call(OPS.GET_SUB_CONTENT, null, { scope: 'user', q: `filename=${encodeURIComponent(row.filename || '')}` });
            showCodeModal(`文件内容：${row.filename}`, res?.data?.content || '（空）');
          },
        },
        {
          label: '状态',
          onClick: async () => {
            const res = await client.call(OPS.CHECK_SUB_STATUS, null, { scope: 'user', p: [row.id], q: { id: String(row.id) } });
            toast(res?.data?.success ? `订阅 #${row.id} 状态正常` : '状态异常', 'success');
          },
        },
        {
          label: '编辑',
          onClick: () => {
            openFieldsModal({
              title: `编辑订阅文件 #${row.id}`,
              fields: [
                { name: 'name', label: '名称', value: row.name || '' },
                { name: 'filename', label: '文件名', value: row.filename || '' },
                { name: 'description', label: '描述', value: row.description || '' },
                { name: 'selected_node_ids', label: '绑定节点 ID（逗号分隔）', value: (row.selected_node_ids || []).join(',') },
              ],
              onSubmit: async (vals) => {
                const selected_node_ids = parseIntIdList(vals.selected_node_ids);
                await client.call(OPS.UPDATE_SUB_FILE, { name: vals.name.trim(), filename: vals.filename.trim(), description: vals.description }, { scope: 'user', q: `id=${row.id}` });
                await client.call(OPS.UPDATE_SUB_NODES, { selected_node_ids }, { scope: 'user', q: `id=${row.id}` });
                toast('订阅文件已更新', 'success');
                ctx.refresh();
                return true;
              },
            });
          },
        },
        {
          label: row.auto_sync_custom_rules ? '关同步' : '开同步',
          onClick: async () => {
            await client.call(OPS.PATCH_SUB_FILE, { auto_sync_custom_rules: !row.auto_sync_custom_rules }, { scope: 'user', q: `id=${row.id}` });
            toast('自动同步状态已切换', 'success');
            ctx.refresh();
          },
        },
        {
          label: '删除',
          danger: true,
          onClick: () => {
            confirmDanger('确认删除订阅文件', `确定删除订阅文件 #${row.id} (${row.name || ''}) 吗？`, async () => {
              await client.call(OPS.DELETE_SUB_FILE, null, { scope: 'user', p: [row.id], q: { id: String(row.id) } });
              toast('订阅文件已删除', 'success');
              ctx.refresh();
            });
          },
        },
      ],
      emptyText: '暂无订阅文件',
    }),
  );

  mount.querySelector('[data-action="upsert-overlay"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '保存套餐叠加配置',
      fields: [
        { name: 'assignment_id', label: '分配 ID', type: 'number', value: overlays[0]?.assignment_id || 1 },
        { name: 'node_ids', label: '叠加节点 ID（逗号分隔）', value: (overlays[0]?.node_ids || []).join(',') },
        { name: 'custom_rule_ids', label: '叠加规则 ID（逗号分隔）', value: (overlays[0]?.custom_rule_ids || []).join(',') },
      ],
      onSubmit: async (vals) => {
        await client.call(
          OPS.UPSERT_OVERLAY,
          {
            assignment_id: Number(vals.assignment_id || 0),
            node_ids: parseIntIdList(vals.node_ids),
            custom_rule_ids: parseIntIdList(vals.custom_rule_ids),
          },
          { scope: 'user' },
        );
        toast('套餐叠加配置已保存', 'success');
        ctx.refresh();
        return true;
      },
    });
  });

  mount.querySelector('[data-role="overlays-mount"]').appendChild(
    dataTable({
      columns: [
        { key: 'assignment_id', label: '分配 ID' },
        { key: 'node_ids', label: '节点 ID', render: (v) => escapeHtml((v || []).join(', ') || '-') },
        { key: 'custom_rule_ids', label: '规则 ID', render: (v) => escapeHtml((v || []).join(', ') || '-') },
      ],
      rows: overlays,
      emptyText: '暂无套餐叠加配置',
    }),
  );

  mount.querySelector('[data-action="new-pp"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '新建 Proxy Provider 配置',
      fields: [
        { name: 'external_subscription_id', label: '外部订阅 ID', type: 'number', value: 1 },
        { name: 'name', label: '配置名称', placeholder: '例如：机场 A' },
        { name: 'type', label: '类型', value: 'http' },
        { name: 'process_mode', label: '处理模式', value: 'client' },
      ],
      onSubmit: async (vals) => {
        await client.call(
          OPS.CREATE_PP_CONFIG,
          {
            external_subscription_id: Number(vals.external_subscription_id || 0),
            name: vals.name.trim(),
            type: vals.type.trim(),
            process_mode: vals.process_mode.trim(),
          },
          { scope: 'user' },
        );
        toast('Proxy Provider 配置已创建', 'success');
        ctx.refresh();
        return true;
      },
    });
  });

  mount.querySelector('[data-action="pp-from-sub"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '从外部订阅创建 Proxy Provider',
      fields: [
        { name: 'external_subscription_id', label: '外部订阅 ID', type: 'number', value: 1 },
        { name: 'name', label: '名称', placeholder: '例如：provider-1' },
        { name: 'interval', label: '刷新间隔（秒）', type: 'number', value: 3600 },
        { name: 'proxy', label: '出站代理', value: 'DIRECT' },
      ],
      onSubmit: async (vals) => {
        await client.call(
          OPS.CREATE_PP_FROM_SUB,
          {
            external_subscription_id: Number(vals.external_subscription_id || 0),
            name: vals.name.trim(),
            interval: Number(vals.interval || 3600),
            proxy: vals.proxy.trim(),
          },
          { scope: 'user' },
        );
        toast('已从订阅创建 Proxy Provider', 'success');
        ctx.refresh();
        return true;
      },
    });
  });

  mount.querySelector('[data-role="pp-configs-mount"]').appendChild(
    dataTable({
      columns: [
        { key: 'id', label: 'ID' },
        { key: 'name', label: '名称' },
        { key: 'type', label: '类型' },
        { key: 'process_mode', label: '模式' },
      ],
      rows: ppConfigs,
      actions: (row) => [
        {
          label: '更新',
          onClick: () => {
            openFieldsModal({
              title: `更新 Proxy Provider #${row.id}`,
              fields: [
                { name: 'name', label: '名称', value: row.name || '' },
                { name: 'process_mode', label: '处理模式', value: row.process_mode || 'client' },
              ],
              onSubmit: async (vals) => {
                await client.call(OPS.UPDATE_PP_CONFIG, vals, { scope: 'user', q: `id=${row.id}` });
                toast('Proxy Provider 已更新', 'success');
                ctx.refresh();
                return true;
              },
            });
          },
        },
        {
          label: '删除',
          danger: true,
          onClick: () => {
            confirmDanger('确认删除配置', `确定删除 Proxy Provider #${row.id} 吗？`, async () => {
              await client.call(OPS.DELETE_PP_CONFIG, null, { scope: 'user', p: [row.id], q: { id: String(row.id) } });
              toast('Proxy Provider 已删除', 'success');
              ctx.refresh();
            });
          },
        },
      ],
      emptyText: '暂无 Proxy Provider 配置',
    }),
  );
}

async function renderTemplatesTab(mount, ctx, baseData) {
  const { client } = ctx;
  const templates = baseData.templates || [];
  const [defTplRes, visRes, scriptsRes] = await Promise.all([
    safeUserCall(client, OPS.GET_DEFAULT_TPL),
    safeUserCall(client, OPS.GET_RULE_TPL_VIS),
    safeUserCall(client, OPS.LIST_OVERRIDE_SCRIPTS),
  ]);

  const defaultTpl = defTplRes.default_template || defTplRes.template || '';
  const hiddenRuleTpls = visRes.hidden || [];
  const scripts = scriptsRes.scripts || scriptsRes.items || [];

  mount.innerHTML = `
    <div class="ui-card g4-section-gap">
      <div class="ui-card-title">
        <span>模板管理（当前默认：${escapeHtml(defaultTpl || '未设置')}）</span>
        <div class="g4-toolbar">
          <button type="button" class="ui-btn ui-btn-sm ui-btn-primary" data-action="new-tpl">新建模板</button>
          <button type="button" class="ui-btn ui-btn-sm" data-action="tpl-from-url">URL 创建</button>
          <button type="button" class="ui-btn ui-btn-sm" data-action="import-tpl-local">本地导入</button>
          <button type="button" class="ui-btn ui-btn-sm" data-action="set-default-tpl">设为默认模板</button>
          <button type="button" class="ui-btn ui-btn-sm" data-action="rule-tpl-vis">规则模板可见性</button>
          <button type="button" class="ui-btn ui-btn-sm" data-action="read-rule-tpl">读取规则模板</button>
          <button type="button" class="ui-btn ui-btn-sm" data-action="sub-to-tpl">订阅转模板</button>
          <button type="button" class="ui-btn ui-btn-sm" data-action="yaml-tools">YAML 工具箱</button>
        </div>
      </div>
      <div data-role="templates-table-mount"></div>
    </div>

    <div class="ui-card">
      <div class="ui-card-title">
        <span>覆写脚本</span>
        <button type="button" class="ui-btn ui-btn-sm ui-btn-primary" data-action="new-script">新建覆写脚本</button>
      </div>
      <div data-role="scripts-table-mount"></div>
    </div>
  `;

  mount.querySelector('[data-action="new-tpl"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '新建模板',
      fields: [
        { name: 'name', label: '模板名称', placeholder: '例如：Clash-Standard' },
        { name: 'category', label: '分类', type: 'select', value: 'clash', options: [{ value: 'clash', label: 'clash' }, { value: 'surge', label: 'surge' }] },
        { name: 'template_url', label: '模板 URL', placeholder: '可选' },
        { name: 'rule_source', label: '规则来源', placeholder: '可选' },
        { name: 'use_proxy', label: '拉取时使用代理', type: 'checkbox', value: false },
        { name: 'enable_include_all', label: '启用 include-all', type: 'checkbox', value: false },
      ],
      onSubmit: async (vals) => {
        if (!vals.name.trim()) {
          toast('请填写模板名称', 'warning');
          return false;
        }
        await client.call(OPS.CREATE_TPL, vals, { scope: 'user' });
        toast('模板已创建', 'success');
        ctx.refresh();
        return true;
      },
    });
  });

  mount.querySelector('[data-action="tpl-from-url"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '从 URL 创建模板',
      fields: [
        { name: 'template_url', label: '模板 URL', placeholder: 'https://...' },
        { name: 'rule_source', label: '规则来源', placeholder: '可选' },
        { name: 'category', label: '分类', type: 'select', value: 'clash', options: [{ value: 'clash', label: 'clash' }, { value: 'surge', label: 'surge' }] },
        { name: 'use_proxy', label: '使用代理', type: 'checkbox', value: false },
        { name: 'enable_include_all', label: '启用 include-all', type: 'checkbox', value: false },
      ],
      onSubmit: async (vals) => {
        await client.call(OPS.CREATE_TPL_URL, vals, { scope: 'user' });
        toast('模板已从 URL 创建', 'success');
        ctx.refresh();
        return true;
      },
    });
  });

  mount.querySelector('[data-action="import-tpl-local"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '本地导入模板',
      fields: [
        { name: 'url', label: '模板 URL（可选）', placeholder: 'https://...' },
        { name: 'content', label: '模板内容', type: 'textarea', placeholder: '粘贴 YAML/INI 模板内容' },
        { name: 'use_proxy', label: '使用代理', type: 'checkbox', value: false },
      ],
      onSubmit: async (vals) => {
        await client.call(OPS.IMPORT_TPL_LOCAL, vals, { scope: 'user' });
        toast('模板导入校验成功', 'success');
        return true;
      },
    });
  });

  mount.querySelector('[data-action="set-default-tpl"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '设置默认模板文件名',
      fields: [{ name: 'default_template_filename', label: '默认模板文件名', value: defaultTpl }],
      onSubmit: async (vals) => {
        await client.call(OPS.SET_DEFAULT_TPL, { default_template_filename: vals.default_template_filename.trim() }, { scope: 'user' });
        toast('默认模板已更新', 'success');
        ctx.refresh();
        return true;
      },
    });
  });

  mount.querySelector('[data-action="rule-tpl-vis"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '规则模板可见性（设置隐藏列表）',
      fields: [{ name: 'hidden', label: '隐藏模板名（逗号分隔）', value: hiddenRuleTpls.join(',') }],
      onSubmit: async (vals) => {
        await client.call(OPS.PUT_RULE_TPL_VIS, { hidden: parseStringList(vals.hidden) }, { scope: 'user' });
        toast('规则模板可见性已保存', 'success');
        ctx.refresh();
        return true;
      },
    });
  });

  mount.querySelector('[data-action="read-rule-tpl"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '读取规则模板内容',
      fields: [{ name: 'filename', label: '规则模板文件名', placeholder: '例如：default.yaml' }],
      onSubmit: async (vals) => {
        const fn = vals.filename.trim();
        if (!fn) {
          toast('请输入文件名', 'warning');
          return false;
        }
        const res = await client.call(OPS.GET_RULE_TPL_CONTENT, null, { scope: 'user', q: `filename=${encodeURIComponent(fn)}` });
        showCodeModal(`规则模板：${fn}`, res?.data?.content || '（空）');
        return true;
      },
    });
  });

  mount.querySelector('[data-action="sub-to-tpl"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '订阅文件转模板',
      fields: [{ name: 'subscription_filename', label: '订阅文件名', placeholder: '例如：main.yaml' }],
      onSubmit: async (vals) => {
        if (!vals.subscription_filename.trim()) {
          toast('请输入订阅文件名', 'warning');
          return false;
        }
        await client.call(OPS.CONVERT_SUB_TO_TPL, { subscription_filename: vals.subscription_filename.trim() }, { scope: 'user' });
        toast('订阅转模板处理完成', 'success');
        return true;
      },
    });
  });

  mount.querySelector('[data-action="yaml-tools"]')?.addEventListener('click', () => {
    openFieldsModal({
      title: '模板 YAML 校验 / 预览 / V2转V3 / 代理渲染',
      fields: [
        {
          name: 'action',
          label: '操作类型',
          type: 'select',
          value: 'validate',
          options: [
            { value: 'validate', label: '校验 YAML 结构' },
            { value: 'preview', label: '预览模板 YAML' },
            { value: 'render', label: '渲染模板代理' },
            { value: 'v2tov3', label: 'V2 配置转 V3' },
          ],
        },
        { name: 'template_name', label: '模板名称（预览时使用）', value: 'custom.yaml' },
        { name: 'content', label: '模板内容', type: 'textarea', placeholder: 'proxies:\nproxy-groups:\nrules:' },
      ],
      onSubmit: async (vals) => {
        if (!vals.content.trim()) {
          toast('请输入模板内容', 'warning');
          return false;
        }
        let res;
        if (vals.action === 'validate') {
          res = await client.call(OPS.VALIDATE_TPL_YAML, { yaml_content: vals.content }, { scope: 'user' });
        } else if (vals.action === 'preview') {
          res = await client.call(OPS.PREVIEW_TPL_YAML, { template_name: vals.template_name, proxies: [], yaml_content: vals.content }, { scope: 'user' });
        } else if (vals.action === 'render') {
          res = await client.call(OPS.RENDER_TPL_PROXIES, { template_content: vals.content, proxies: [] }, { scope: 'user' });
        } else {
          res = await client.call(OPS.CONVERT_TPL_V2_V3, { content: vals.content }, { scope: 'user' });
        }
        showCodeModal('模板工具输出结果', res?.data || {});
        return true;
      },
    });
  });

  mount.querySelector('[data-role="templates-table-mount"]').appendChild(
    dataTable({
      columns: [
        { key: 'id', label: 'ID' },
        { key: 'name', label: '模板名称' },
        { key: 'category', label: '分类' },
        { key: 'template_url', label: '来源 URL' },
      ],
      rows: templates,
      actions: (row) => [
        {
          label: '编辑',
          onClick: () => {
            openFieldsModal({
              title: `编辑模板 #${row.id}`,
              fields: [
                { name: 'name', label: '名称', value: row.name || '' },
                { name: 'category', label: '分类', type: 'select', value: row.category || 'clash', options: [{ value: 'clash', label: 'clash' }, { value: 'surge', label: 'surge' }] },
                { name: 'template_url', label: '模板 URL', value: row.template_url || '' },
                { name: 'rule_source', label: '规则来源', value: row.rule_source || '' },
              ],
              onSubmit: async (vals) => {
                await client.call(OPS.UPDATE_TPL, vals, { scope: 'user', q: `id=${row.id}` });
                toast('模板已更新', 'success');
                ctx.refresh();
                return true;
              },
            });
          },
        },
        {
          label: '删除',
          danger: true,
          onClick: () => {
            confirmDanger('确认删除模板', `确定删除模板 #${row.id} (${row.name || ''}) 吗？`, async () => {
              await client.call(OPS.DELETE_TPL, null, { scope: 'user', p: [row.id], q: { id: String(row.id) } });
              toast('模板已删除', 'success');
              ctx.refresh();
            });
          },
        },
      ],
      emptyText: '暂无个人模板',
    }),
  );

  const openScriptModal = (existing = null) => {
    openFieldsModal({
      title: existing ? `编辑覆写脚本 #${existing.id}` : '新建覆写脚本',
      fields: [
        { name: 'name', label: '脚本名称', value: existing?.name || '' },
        { name: 'hook', label: 'Hook 点', value: existing?.hook || 'before_render' },
        { name: 'sort_order', label: '排序', type: 'number', value: existing?.sort_order || 0 },
        { name: 'enabled', label: '启用', type: 'checkbox', value: existing ? Boolean(existing.enabled) : true },
        { name: 'content', label: '脚本内容', type: 'textarea', value: existing?.content || '' },
      ],
      onSubmit: async (vals) => {
        const opts = existing ? { scope: 'user', q: `id=${existing.id}` } : { scope: 'user' };
        await client.call(
          OPS.PUT_OVERRIDE_SCRIPT,
          {
            name: vals.name.trim(),
            hook: vals.hook.trim(),
            sort_order: Number(vals.sort_order || 0),
            enabled: Boolean(vals.enabled),
            content: vals.content,
          },
          opts,
        );
        toast('覆写脚本已保存', 'success');
        ctx.refresh();
        return true;
      },
    });
  };

  mount.querySelector('[data-action="new-script"]')?.addEventListener('click', () => openScriptModal(null));

  mount.querySelector('[data-role="scripts-table-mount"]').appendChild(
    dataTable({
      columns: [
        { key: 'id', label: 'ID' },
        { key: 'name', label: '名称' },
        { key: 'hook', label: 'Hook' },
        { key: 'enabled', label: '状态', render: (v) => (v ? '启用' : '停用') },
      ],
      rows: scripts,
      actions: (row) => [
        { label: '编辑', onClick: () => openScriptModal(row) },
        {
          label: '删除',
          danger: true,
          onClick: () => {
            confirmDanger('确认删除脚本', `确定删除覆写脚本 #${row.id} (${row.name || ''}) 吗？`, async () => {
              await client.call(OPS.DELETE_OVERRIDE_SCRIPT, null, { scope: 'user', p: [row.id], q: { id: String(row.id) } });
              toast('覆写脚本已删除', 'success');
              ctx.refresh();
            });
          },
        },
      ],
      emptyText: '暂无覆写脚本',
    }),
  );
}

export async function render(container, ctx) {
  const { client, user } = ctx;
  ensureG4Styles();
  container.innerHTML = '';
  container.appendChild(skeleton(4));

  try {
    const [overview, nodesAndTpls, userSettings, subsRes, annRes, qrRes] = await Promise.all([
      safeUserCall(client, OPS.OVERVIEW),
      safeUserCall(client, OPS.USER_NODES),
      safeUserCall(client, OPS.USER_SETTINGS),
      safeUserCall(client, OPS.SUBSCRIPTIONS),
      safeUserCall(client, OPS.ANNOUNCEMENTS),
      safeUserCall(client, OPS.GEN_QR),
    ]);

    const nodes = Array.isArray(nodesAndTpls.nodes) && nodesAndTpls.nodes.length > 0
      ? nodesAndTpls.nodes
      : (userSettings.nodes || []);
    const templates = Array.isArray(nodesAndTpls.templates) ? nodesAndTpls.templates : [];
    const subs = subsRes.items || subsRes.subscriptions || [];
    const announcements = annRes.items || annRes.announcements || [];
    const baseData = { overview, nodes, templates, subs, announcements, qrRes };

    container.innerHTML = `
      <div class="ui-page-header">
        <div>
          <h2>欢迎回来，${escapeHtml(overview.username || user?.username || '用户')}</h2>
          <p class="ui-page-desc">查看您的节点、流量、订阅配置与模板脚本</p>
        </div>
        <div class="g4-toolbar">
          <a href="#/user/forward" class="ui-btn ui-btn-sm">我的转发</a>
          <a href="#/profile" class="ui-btn ui-btn-sm">个人资料</a>
        </div>
      </div>

      <div class="g4-tabs" role="tablist">
        ${USER_TABS.map(
          (t) => `<button type="button" class="g4-tab-btn ${t.id === activeTabId ? 'is-active' : ''}" data-tab="${t.id}">${escapeHtml(t.label)}</button>`,
        ).join('')}
      </div>

      <div data-role="tab-mount"></div>
    `;

    const tabMount = container.querySelector('[data-role="tab-mount"]');
    let tabSeq = 0;
    const renderActiveTab = async () => {
      const seq = ++tabSeq;
      const targetTab = activeTabId;
      tabMount.innerHTML = '';
      tabMount.appendChild(skeleton(3));
      const stage = document.createElement('div');
      try {
        if (targetTab === 'nodes') {
          await renderNodesTab(stage, ctx, baseData);
        } else if (targetTab === 'subscriptions') {
          await renderSubscriptionsTab(stage, ctx, baseData);
        } else if (targetTab === 'templates') {
          await renderTemplatesTab(stage, ctx, baseData);
        } else {
          await renderOverviewTab(stage, ctx, baseData);
        }
        if (seq !== tabSeq) return;
        tabMount.innerHTML = '';
        tabMount.append(...stage.childNodes);
      } catch (err) {
        if (seq !== tabSeq) return;
        if (err && err.httpStatus === 401) {
          if (typeof ctx.onUnauthorized === 'function') {
            ctx.onUnauthorized(err);
            return;
          }
          throw err;
        }
        tabMount.innerHTML = '';
        tabMount.appendChild(errorState(err?.message || '标签页加载失败', renderActiveTab));
      }
    };

    container.querySelectorAll('[data-tab]').forEach((btn) => {
      btn.addEventListener('click', () => {
        activeTabId = selectUserTab(btn.getAttribute('data-tab'));
        container.querySelectorAll('[data-tab]').forEach((b) => {
          b.classList.toggle('is-active', b.getAttribute('data-tab') === activeTabId);
        });
        renderActiveTab();
      });
    });

    await renderActiveTab();
  } catch (err) {
    if (err && err.httpStatus === 401) throw err;
    container.innerHTML = '';
    container.appendChild(errorState(err?.message || '用户面板加载失败', () => ctx.refresh()));
  }
}
