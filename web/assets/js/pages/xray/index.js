/**
 * MMWX OSS 控制台 - Xray 服务器、负载均衡与观测配置页（F3 + G1 长尾全量接入）
 *
 * 已接 op（含 remote_servers.go 3 个 + OSS 扩展 1 个 + xray_servers_longtail.go 全部 54 个）：
 * - 83fee8305aac12a4 (scope:'admin') : Xray 服务器总览列表
 * - 346f38df6f9e8235 (scope:'admin') : 远端服务器与出站列表
 * - 9b1c0de01a2b3c4d (scope:'admin') : 新增远端服务器并一次性签发探针凭据（OSS 扩展 op）
 * - b77e068735dae538 (scope:'admin') : 编辑远端服务器信息
 * - a809bbb17af94ee3 (scope:'admin') : 删除远端服务器
 * - 77b5a7f1ab810bf8 (scope:'admin') : 服务器启停/重启动作
 * - 1b1746e8619cf2c7 (scope:'admin') : 生成 X25519 密钥对
 * - 09ca9da17952dbc1 (scope:'admin') : 扫描负载均衡部署状态
 * - 2944a338abdb0611 (scope:'admin') : 负载均衡器与部署列表
 * - 281a27e3ee30efc0 (scope:'admin') : 新建/部署负载均衡器
 * - 64db883910e1cbfd (scope:'admin') : 更新负载均衡器
 * - 102f6ac839bef51a (scope:'admin') : 删除负载均衡器
 * - 759b9a5c5786a8a8 (scope:'admin') : 部署负载均衡器到服务器
 * - ba2fcfb8829596a8 (scope:'admin') : 取消负载均衡器服务器部署
 * - 0b45119b7880910f (scope:'admin') : 批量负载均衡操作
 * - 258c33e9527e20b1 (scope:'admin') : 路由规则预设列表
 * - 21494838841fd443 (scope:'admin') : 新建路由规则预设
 * - 8f885bf85ffea8eb (scope:'admin') : 删除路由规则预设
 * - 53f298821189239d (scope:'admin') : 管理服务器路由规则
 * - bb4ff302a61e0250 (scope:'admin') : 读取 Xray Observatory 观测配置
 * - aed7912d86823211 (scope:'admin') : 获取服务器拓扑与隧道连线
 * - 791c2edefef6d997 (scope:'admin') : 服务商 Logo 列表
 * - c7791c5cf3228944 (scope:'admin') : 上传/绑定服务商 Logo
 * - ebdb47e2f06a4ab5 (scope:'admin') : 远端服务器网卡列表
 * - f66b56a53481b1d1 (scope:'admin') : 服务器网卡列表
 * - 71ae191c7b61ecc5 (scope:'admin') : 同步/删除服务器分组
 * - dbc0d783f06f9c1c (scope:'admin') : 新建/更新服务器分组
 * - f27df54bbf0fa582 (scope:'admin') : 按 ID 删除服务器分组
 * - bf8a33a5a17985a7 (scope:'admin') : 服务器共享列表
 * - 61716b74943e27af (scope:'admin') : 创建服务器共享
 * - 16daca521b7f193f (scope:'admin') : 更新服务器共享与限额
 * - 54a4ef99a0b072a9 (scope:'admin') : 重置共享令牌
 * - 655b10ea368b8b00 (scope:'admin') : 重置服务器令牌
 * - 1815c64409ce6003 (scope:'admin') : 查询共享违规/封禁记录
 * - 0692acf1fc24bf7c (scope:'admin') : 预览联邦服务器共享
 * - 1dc0df35fa05a429 (scope:'admin') : 导入联邦服务器
 * - 05c8ee0937fb711e (scope:'admin') : 清理服务器对象（入站/转发/隧道）
 * - 106428e7331e01c5 (scope:'admin') : 更新服务器 Xray DNS 与模式
 * - 60941c7071f2390d (scope:'admin') : 读取服务器 Xray 配置
 * - 5717728f4b27cec4 (scope:'admin') : 校验服务器 Xray 配置
 * - 722bb2ac2e60bc4c (scope:'admin') : 保存服务器 Xray 配置
 * - 50209b1e30f5c6fe (scope:'admin') : 更新服务器 Steal 模式与 Reality 目标
 * - e61aeb56acc84bd1 (scope:'admin') : 添加服务器站点
 * - 70c2844d726a0cbf (scope:'admin') : 应用服务器站点配置
 * - 56ada07c8388fb23 (scope:'admin') : 删除服务器站点
 * - 66eab29fa2351d1c (scope:'admin') : 管理服务器自定义规则
 * - 8fc4d71614dc93f7 (scope:'admin') : 更新服务器出站项
 * - 7255b4387574accb (scope:'admin') : 恢复服务器配置
 * - b5d32d94cfca734b (scope:'admin') : 修复服务器 Nginx 配置
 * - b9f4eeab75c4b31b (scope:'admin') : 同步服务器 Xray 配置
 * - 5b62d6d8a9917a0a (scope:'admin') : 读取全局 Xray 服务器设置
 * - 8833a752cc72e11b (scope:'admin') : 仅监控模式转换预检
 * - 920c86af23f6e9e9 (scope:'admin') : 获取服务器配对凭据与主控公钥
 * - 9f2eaa813ccb65ba (scope:'admin') : 获取流媒体解锁与每日流量守卫
 * - ace85382eb7aaec0 (scope:'admin') : 获取服务器配置快照历史
 * - bcdc9314ee8bea40 (scope:'admin') : 获取服务器回程路由探测
 * - ae6289d0fbcc0dc3 (scope:'admin') : 切换服务器仅监控模式
 * - d4f0de52e38cbb70 (scope:'admin') : 获取 WireGuard 中转状态
 *
 * 非 xray_servers_longtail.go 归属说明（已由对应域页面接入）：
 * - 59ac52fd273804f9, c90a672999654ffc : 属于 internal/ops/infra_misc.go 的 Balancer 引用查询/删除
 * - 11dee3943caab78f : 属于 internal/ops/remote_servers.go 的批量服务器操作
 * - 29fe39ff60cbcf00, 2fe76ca97401d4f9, 37c9a93e0c45e751, 541e4e4bd3455498, 74034e2d7a49a064,
 *   8c019da729fa99a1, b5d78f0b88bc1394, c741e9abd8b844aa, cf720f050e230fc9, e121a97376c6063e,
 *   f16ab7378292e389, fb166d65a87ef2b8 : 归 federation/index.js (internal/ops/remote_servers.go)
 * - d246e16f67c7ff3f, f3c360ac1516917f, fcf56c5ee7b76f06 : 归 agents/index.js (internal/ops/agent_system.go)
 * - f6bc2c9e01aeb414 : 归 system-ext/index.js (internal/ops/system_settings_longtail.go)
 */

import { formatDeleteConfirm, filterItemsByQuery } from '../nodes/index.js';
import {
  escapeHtml,
  showToast,
  handleRpcError,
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
} from './helpers.js';
import { openServerDetailModal } from './detail.js';

export {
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
  openServerDetailModal,
};

export const XRAY_OPS = {
  OVERVIEW: '83fee8305aac12a4',
  REMOTE_LIST: '346f38df6f9e8235',
  // OSS 扩展 op（不属于原版 674 表面）：新增远程服务器并一次性签发探针凭据
  CREATE_SERVER: '9b1c0de01a2b3c4d',
  UPDATE_SERVER: 'b77e068735dae538',
  DELETE_SERVER: 'a809bbb17af94ee3',
  SERVER_ACTION: '77b5a7f1ab810bf8',
  GET_CONFIG: '60941c7071f2390d',
  TEST_CONFIG: '5717728f4b27cec4',
  SAVE_CONFIG: '722bb2ac2e60bc4c',
  LB_SCAN: '09ca9da17952dbc1',
  LB_LIST: '2944a338abdb0611',
  LB_CREATE: '281a27e3ee30efc0',
  LB_UPDATE: '64db883910e1cbfd',
  LB_DELETE: '102f6ac839bef51a',
  LB_DEPLOY: '759b9a5c5786a8a8',
  LB_UNDEPLOY: 'ba2fcfb8829596a8',
  LB_BATCH: '0b45119b7880910f',
  PRESET_LIST: '258c33e9527e20b1',
  PRESET_CREATE: '21494838841fd443',
  PRESET_DELETE: '8f885bf85ffea8eb',
  MANAGE_ROUTING_RULES: '53f298821189239d',
  OBSERVATORY: 'bb4ff302a61e0250',
  GEN_KEYPAIR: '1b1746e8619cf2c7',
  TOPOLOGY: 'aed7912d86823211',
  LOGO_LIST: '791c2edefef6d997',
  LOGO_UPLOAD: 'c7791c5cf3228944',
  REMOTE_NICS: 'ebdb47e2f06a4ab5',
  SERVER_NICS: 'f66b56a53481b1d1',
  GROUP_SYNC_OR_DEL: '71ae191c7b61ecc5',
  GROUP_UPSERT: 'dbc0d783f06f9c1c',
  GROUP_DELETE: 'f27df54bbf0fa582',
  SHARE_LIST: 'bf8a33a5a17985a7',
  SHARE_CREATE: '61716b74943e27af',
  SHARE_UPDATE: '16daca521b7f193f',
  SHARE_RESET_TOKEN: '54a4ef99a0b072a9',
  RESET_SERVER_TOKEN: '655b10ea368b8b00',
  SHARE_VIOLATIONS: '1815c64409ce6003',
  FED_PREVIEW: '0692acf1fc24bf7c',
  FED_IMPORT: '1dc0df35fa05a429',
  REMOVE_OBJECTS: '05c8ee0937fb711e',
  UPDATE_DNS: '106428e7331e01c5',
  UPDATE_STEAL_MODE: '50209b1e30f5c6fe',
  ADD_SITE: 'e61aeb56acc84bd1',
  APPLY_SITE: '70c2844d726a0cbf',
  DELETE_SITE: '56ada07c8388fb23',
  MANAGE_CUSTOM_RULES: '66eab29fa2351d1c',
  UPDATE_OUTBOUND_ITEMS: '8fc4d71614dc93f7',
  RESTORE_CONFIG: '7255b4387574accb',
  REPAIR_NGINX: 'b5d32d94cfca734b',
  SYNC_XRAY: 'b9f4eeab75c4b31b',
  GLOBAL_SETTINGS: '5b62d6d8a9917a0a',
  MONITOR_PLAN: '8833a752cc72e11b',
  PAIR_TOKEN: '920c86af23f6e9e9',
  UNLOCKS_GUARD: '9f2eaa813ccb65ba',
  DETAIL_SNAPSHOTS: 'ace85382eb7aaec0',
  RETURN_ROUTES: 'bcdc9314ee8bea40',
  TOGGLE_MONITOR_ONLY: 'ae6289d0fbcc0dc3',
  WG_TRANSIT_STATUS: 'd4f0de52e38cbb70',
};

export const XRAY_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: '服务器名称' },
  { key: 'ip_address', label: 'IP / 域名', format: (v, r) => v || r?.domain || '-' },
  { key: 'region', label: '地区', format: (v) => v || '-' },
  { key: 'xray_version', label: 'Xray 版本', format: (v) => v || '-' },
  { key: 'xray_running', label: '运行状态', format: (v) => (v ? '运行中' : '已停止') },
];

export function xrayStatusBadge(running) {
  return running
    ? { text: '运行中', cls: 'f3-badge f3-badge-ok' }
    : { text: '已停止', cls: 'f3-badge f3-badge-off' };
}

function ensureF3Styles() {
  if (typeof document === 'undefined') return;
  if (!document.getElementById('f3-styles')) {
    const link = document.createElement('link');
    link.id = 'f3-styles';
    link.rel = 'stylesheet';
    link.href = '/assets/css/pages/f3.css';
    document.head.appendChild(link);
  }
}

export function render(container, ctx = {}) {
  ensureF3Styles();
  const client = ctx.client;
  let activeTab = 'servers';
  let servers = [];
  let loadBalancers = [];
  let lbDeployments = [];
  let routingPresets = [];
  let topologyData = { groups: [], links: [] };
  let nicsData = [];
  let serverShares = [];
  let observatoryData = null;
  let selectedObsServerId = 0;
  let searchQuery = '';

  async function load() {
    container.innerHTML = `
      <div class="f3-page">
        <div class="f3-skeleton">
          <div class="f3-skeleton-bar" style="width:30%"></div>
          <div class="f3-skeleton-bar"></div>
          <div class="f3-skeleton-bar"></div>
        </div>
      </div>
    `;
    try {
      const [ovRes, srvRes, lbRes, presetRes, topoRes, shareRes] = await Promise.all([
        client.call(XRAY_OPS.OVERVIEW, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(XRAY_OPS.REMOTE_LIST, {}, { scope: 'admin' }),
        client.call(XRAY_OPS.LB_LIST, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(XRAY_OPS.PRESET_LIST, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(XRAY_OPS.TOPOLOGY, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(XRAY_OPS.SHARE_LIST, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
      ]);
      servers = srvRes.data?.servers || ovRes.data?.remote_servers || [];
      loadBalancers = lbRes.data?.load_balancers || [];
      lbDeployments = lbRes.data?.deployments || [];
      routingPresets = presetRes.data?.presets || [];
      topologyData = {
        groups: topoRes.data?.groups || [],
        links: topoRes.data?.links || [],
      };
      serverShares = shareRes.data?.shares || [];

      if (selectedObsServerId === 0 && servers.length > 0) {
        selectedObsServerId = Number(servers[0].id || 0);
      }
      if (selectedObsServerId > 0) {
        const obsRes = await client
          .call(XRAY_OPS.OBSERVATORY, null, { scope: 'admin', q: { server_id: String(selectedObsServerId) } })
          .catch(() => ({ data: null }));
        observatoryData = obsRes.data;
      }
      draw();
    } catch (err) {
      const msg = handleRpcError(err);
      container.innerHTML = `
        <div class="f3-page">
          <div class="f3-error-card">
            <span>加载 Xray 服务器失败：${escapeHtml(msg)}</span>
            <button class="f3-btn" data-action="retry">重试</button>
          </div>
        </div>
      `;
      container.querySelector('[data-action="retry"]')?.addEventListener('click', load);
    }
  }

  // 一次性展示新创建服务器的明文 token 与 agent_token（关闭后前端不再二次查询）
  function openServerCredentialModal(data) {
    const serverId = data?.server_id ?? '-';
    const serverName = data?.name || '';
    const token = data?.token || '';
    const agentToken = data?.agent_token || '';
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">服务器凭据（仅展示一次）</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <div class="f3-inline-error" style="margin-bottom:12px">
          请立即复制保存以下凭据：<code>agent_token</code> 用于探针（mmw-agent）连接鉴权，仅在此弹窗一次性显示，关闭后前端不再提供二次查询。
        </div>
        <div class="f3-subtitle" style="margin-bottom:12px">
          服务器：<strong>${escapeHtml(serverName)}</strong>（ID: #${escapeHtml(serverId)}，初始状态：pending）
        </div>
        <div class="f3-form-group">
          <label class="f3-label">服务器令牌 (token)</label>
          <div style="display:flex;gap:8px">
            <input class="f3-input f3-mono" id="f3-created-token" readonly value="${escapeHtml(token)}" />
            <button type="button" class="f3-btn f3-btn-sm" data-copy-target="f3-created-token">复制</button>
          </div>
        </div>
        <div class="f3-form-group">
          <label class="f3-label">探针鉴权令牌 (agent_token)</label>
          <div style="display:flex;gap:8px">
            <input class="f3-input f3-mono" id="f3-created-agent-token" readonly value="${escapeHtml(agentToken)}" />
            <button type="button" class="f3-btn f3-btn-sm" data-copy-target="f3-created-agent-token">复制</button>
          </div>
        </div>
        <div class="f3-modal-footer">
          <button type="button" class="f3-btn f3-btn-primary" data-close>我已保存，关闭</button>
        </div>
      </div>
    `;
    document.body.appendChild(backdrop);

    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));
    backdrop.querySelectorAll('input[readonly]').forEach((inp) => {
      inp.addEventListener('click', () => inp.select());
    });
    backdrop.querySelectorAll('[data-copy-target]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const target = backdrop.querySelector(`#${btn.getAttribute('data-copy-target')}`);
        if (!target) return;
        target.select();
        try {
          if (navigator.clipboard?.writeText) {
            await navigator.clipboard.writeText(target.value);
          } else {
            document.execCommand('copy');
          }
          showToast('已复制到剪贴板');
        } catch {
          showToast('请手动复制已全选文本', false);
        }
      });
    });
  }

  // 新增远程服务器弹窗：提交调 OSS 扩展 op 9b1c0de01a2b3c4d
  function openServerCreateModal() {
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">新增远程服务器</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <form id="f3-srv-create-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">服务器名称 *</label>
              <input class="f3-input" name="name" placeholder="例如 hk-edge-01" required />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">IP 地址</label>
              <input class="f3-input" name="ip_address" placeholder="例如 203.0.113.10（可选）" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">域名</label>
              <input class="f3-input" name="domain" placeholder="例如 hk01.example.com（可选）" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">地区</label>
              <input class="f3-input" name="region" placeholder="例如 HK / JP（可选）" />
            </div>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">备注</label>
            <input class="f3-input" name="remark" placeholder="可选备注信息" />
          </div>
          <div id="f3-srv-create-err"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">创建服务器</button>
          </div>
        </form>
      </div>
    `;
    document.body.appendChild(backdrop);

    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));

    const form = backdrop.querySelector('#f3-srv-create-form');
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      const btn = form.querySelector('button[type="submit"]');
      const errBox = form.querySelector('#f3-srv-create-err');
      errBox.innerHTML = '';
      const fd = new FormData(form);
      const name = String(fd.get('name') || '').trim();
      if (!name) {
        errBox.innerHTML = '<div class="f3-inline-error">服务器名称不能为空</div>';
        return;
      }
      btn.disabled = true;
      btn.textContent = '创建中…';
      try {
        const res = await client.call(
          XRAY_OPS.CREATE_SERVER,
          {
            name,
            ip_address: String(fd.get('ip_address') || '').trim(),
            domain: String(fd.get('domain') || '').trim(),
            region: String(fd.get('region') || '').trim(),
            remark: String(fd.get('remark') || '').trim(),
          },
          { scope: 'admin' },
        );
        close();
        showToast('服务器已创建，请及时保存探针凭据');
        load();
        openServerCredentialModal(res.data || {});
      } catch (err) {
        const msg = handleRpcError(err);
        errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
      } finally {
        btn.disabled = false;
        btn.textContent = '创建服务器';
      }
    });
  }

  function openServerEditModal(srv) {
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">编辑服务器：${escapeHtml(srv.name)}</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <form id="f3-srv-edit-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">服务器名称</label>
              <input class="f3-input" name="name" value="${escapeHtml(srv.name)}" required />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">地区</label>
              <input class="f3-input" name="region" value="${escapeHtml(srv.region || '')}" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">流量上限 (Bytes)</label>
              <input class="f3-input" name="traffic_limit" type="number" value="${escapeHtml(srv.traffic_limit ?? 0)}" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">流量重置日 (1-31)</label>
              <input class="f3-input" name="traffic_reset_day" type="number" min="1" max="31" value="${escapeHtml(srv.traffic_reset_day ?? 1)}" />
            </div>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">备注</label>
            <input class="f3-input" name="remark" value="${escapeHtml(srv.remark || '')}" />
          </div>
          <div id="f3-srv-err"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">保存</button>
          </div>
        </form>
      </div>
    `;
    document.body.appendChild(backdrop);

    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));

    const form = backdrop.querySelector('#f3-srv-edit-form');
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      const btn = form.querySelector('button[type="submit"]');
      const errBox = form.querySelector('#f3-srv-err');
      errBox.innerHTML = '';
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        const fd = new FormData(form);
        await client.call(
          XRAY_OPS.UPDATE_SERVER,
          {
            id: srv.id,
            name: String(fd.get('name') || '').trim(),
            region: String(fd.get('region') || '').trim(),
            traffic_limit: Number(fd.get('traffic_limit') || 0),
            traffic_reset_day: Number(fd.get('traffic_reset_day') || 1),
            remark: String(fd.get('remark') || '').trim(),
          },
          { scope: 'admin' },
        );
        close();
        showToast('已保存');
        load();
      } catch (err) {
        const msg = handleRpcError(err);
        errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
      } finally {
        btn.disabled = false;
        btn.textContent = '保存';
      }
    });
  }

  async function openXrayConfigModal(srv) {
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal" style="max-width:720px">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">Xray 配置：${escapeHtml(srv.name)}</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <div id="f3-xray-cfg-body">
          <div class="f3-skeleton"><div class="f3-skeleton-bar"></div><div class="f3-skeleton-bar"></div></div>
        </div>
      </div>
    `;
    document.body.appendChild(backdrop);
    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));

    const bodyEl = backdrop.querySelector('#f3-xray-cfg-body');
    try {
      const res = await client.call(XRAY_OPS.GET_CONFIG, null, { scope: 'admin', p: [srv.id], q: { server_id: String(srv.id) } });
      const cfg = res.data?.config || {};
      const baseHash = res.data?.hash || '';
      bodyEl.innerHTML = `
        <form id="f3-xray-cfg-form">
          <div class="f3-form-group">
            <label class="f3-label">配置 JSON（Hash: ${escapeHtml(baseHash || '无')}）</label>
            <textarea class="f3-textarea" name="config" style="min-height:260px">${escapeHtml(JSON.stringify(cfg, null, 2))}</textarea>
          </div>
          <div id="f3-cfg-err"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="button" class="f3-btn" data-test-cfg>校验配置</button>
            <button type="submit" class="f3-btn f3-btn-primary">保存配置</button>
          </div>
        </form>
      `;
      bodyEl.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));
      const form = bodyEl.querySelector('#f3-xray-cfg-form');
      const errBox = form.querySelector('#f3-cfg-err');

      form.querySelector('[data-test-cfg]')?.addEventListener('click', async () => {
        errBox.innerHTML = '';
        try {
          const parsed = parseJsonStrict(form.querySelector('[name="config"]').value || '{}', 'Xray 配置');
          const testRes = await client.call(XRAY_OPS.TEST_CONFIG, { server_id: srv.id, config: parsed }, { scope: 'admin' });
          errBox.innerHTML = `<div class="f3-badge f3-badge-ok">校验通过 (valid: ${Boolean(testRes.data?.valid)})</div>`;
          showToast('配置校验通过');
        } catch (err) {
          const msg = handleRpcError(err);
          errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
        }
      });

      form.addEventListener('submit', async (e) => {
        e.preventDefault();
        const btn = form.querySelector('button[type="submit"]');
        errBox.innerHTML = '';
        btn.disabled = true;
        btn.textContent = '处理中…';
        try {
          const parsed = parseJsonStrict(form.querySelector('[name="config"]').value || '{}', 'Xray 配置');
          await client.call(
            XRAY_OPS.SAVE_CONFIG,
            { server_id: srv.id, config: parsed, base_hash: baseHash },
            { scope: 'admin' },
          );
          close();
          showToast('已保存');
        } catch (err) {
          const msg = handleRpcError(err);
          errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
        } finally {
          btn.disabled = false;
          btn.textContent = '保存配置';
        }
      });
    } catch (err) {
      const msg = handleRpcError(err);
      bodyEl.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
    }
  }

  async function openKeypairModal() {
    try {
      const res = await client.call(XRAY_OPS.GEN_KEYPAIR, {}, { scope: 'admin' });
      const kp = formatKeypairSummary(res.data);
      const backdrop = document.createElement('div');
      backdrop.className = 'f3-modal-backdrop';
      backdrop.innerHTML = `
        <div class="f3-modal">
          <div class="f3-modal-header">
            <h3 class="f3-modal-title">X25519 Reality 密钥对</h3>
            <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">私钥 (private_key)</label>
            <input class="f3-input f3-mono" readonly value="${escapeHtml(kp.privateKey)}" />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">公钥 (public_key)</label>
            <input class="f3-input f3-mono" readonly value="${escapeHtml(kp.publicKey)}" />
          </div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn f3-btn-primary" data-close>完成</button>
          </div>
        </div>
      `;
      document.body.appendChild(backdrop);
      backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => backdrop.remove()));
      showToast('已生成 X25519 密钥对');
    } catch (err) {
      handleRpcError(err);
    }
  }

  async function openGlobalSettingsModal() {
    try {
      const res = await client.call(XRAY_OPS.GLOBAL_SETTINGS, {}, { scope: 'admin' });
      const backdrop = document.createElement('div');
      backdrop.className = 'f3-modal-backdrop';
      backdrop.innerHTML = `
        <div class="f3-modal">
          <div class="f3-modal-header">
            <h3 class="f3-modal-title">全局 Xray 服务器设置</h3>
            <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
          </div>
          <pre class="f3-textarea" style="min-height:180px;white-space:pre-wrap">${escapeHtml(JSON.stringify(res.data?.settings || {}, null, 2))}</pre>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>关闭</button>
          </div>
        </div>
      `;
      document.body.appendChild(backdrop);
      backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => backdrop.remove()));
    } catch (err) {
      handleRpcError(err);
    }
  }

  async function openLogosModal() {
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal" style="max-width:680px">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">服务商 Logo 管理</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <div id="f3-logos-body"><div class="f3-skeleton"><div class="f3-skeleton-bar"></div></div></div>
      </div>
    `;
    document.body.appendChild(backdrop);
    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));
    const bodyEl = backdrop.querySelector('#f3-logos-body');

    async function refreshLogos() {
      try {
        const res = await client.call(XRAY_OPS.LOGO_LIST, {}, { scope: 'admin' });
        const logos = res.data?.logos || [];
        bodyEl.innerHTML = `
          ${logos.length === 0
            ? '<div class="f3-empty" style="padding:12px">暂无已上传 Logo</div>'
            : `<div class="f3-table-wrap" style="margin-bottom:14px">
                <table class="f3-table">
                  <thead><tr><th>名称</th><th>大小 (Bytes)</th><th>创建时间</th></tr></thead>
                  <tbody>
                    ${logos.map((l) => `<tr><td class="f3-mono">${escapeHtml(l.name)}</td><td>${escapeHtml(l.size)}</td><td class="f3-mono">${escapeHtml(l.created_at || '-')}</td></tr>`).join('')}
                  </tbody>
                </table>
              </div>`}
          <form id="f3-logo-upload-form">
            <div class="f3-form-grid">
              <div class="f3-form-group">
                <label class="f3-label">绑定服务器（可选）</label>
                <select class="f3-select" name="id">
                  <option value="0">不绑定特定服务器</option>
                  ${servers.map((s) => `<option value="${escapeHtml(s.id)}">${escapeHtml(s.name)} (#${escapeHtml(s.id)})</option>`).join('')}
                </select>
              </div>
              <div class="f3-form-group">
                <label class="f3-label">Logo 名称</label>
                <input class="f3-input" name="name" placeholder="例如 provider-hk" />
              </div>
            </div>
            <div class="f3-form-group">
              <label class="f3-label">Logo 数据 / URL (image)</label>
              <input class="f3-input" name="image" placeholder="https://... 或 data:image/..." required />
            </div>
            <div class="f3-modal-footer">
              <button type="button" class="f3-btn" data-close>关闭</button>
              <button type="submit" class="f3-btn f3-btn-primary">上传 / 绑定</button>
            </div>
          </form>
        `;
        bodyEl.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));
        bodyEl.querySelector('#f3-logo-upload-form')?.addEventListener('submit', async (e) => {
          e.preventDefault();
          const fd = new FormData(e.target);
          try {
            await client.call(
              XRAY_OPS.LOGO_UPLOAD,
              {
                id: Number(fd.get('id') || 0),
                name: String(fd.get('name') || '').trim(),
                image: String(fd.get('image') || '').trim(),
              },
              { scope: 'admin' },
            );
            showToast('Logo 已保存');
            refreshLogos();
          } catch (err) {
            handleRpcError(err);
          }
        });
      } catch (err) {
        bodyEl.innerHTML = `<div class="f3-inline-error">${escapeHtml(handleRpcError(err))}</div>`;
      }
    }
    refreshLogos();
  }

  function openBalancerModal(existing = null) {
    const isEdit = Boolean(existing);
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">${isEdit ? '编辑负载均衡' : '新建负载均衡'}</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <form id="f3-lb-form">
          <div class="f3-form-group">
            <label class="f3-label">名称 *</label>
            <input class="f3-input" name="name" value="${escapeHtml(existing?.name || '')}" placeholder="例如 lb-hk" required />
          </div>
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">均衡策略</label>
              <select class="f3-select" name="strategy">
                <option value="random" ${existing?.strategy === 'random' ? 'selected' : ''}>random</option>
                <option value="leastPing" ${existing?.strategy === 'leastPing' ? 'selected' : ''}>leastPing</option>
                <option value="leastLoad" ${existing?.strategy === 'leastLoad' ? 'selected' : ''}>leastLoad</option>
                <option value="roundRobin" ${existing?.strategy === 'roundRobin' ? 'selected' : ''}>roundRobin</option>
              </select>
            </div>
            <div class="f3-form-group">
              <label class="f3-label">探测间隔</label>
              <input class="f3-input" name="probe_interval" value="${escapeHtml(existing?.probe_interval || '30s')}" />
            </div>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">探测 URL</label>
            <input class="f3-input" name="probe_url" value="${escapeHtml(existing?.probe_url || 'https://www.gstatic.com/generate_204')}" />
          </div>
          <div id="f3-lb-err"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">${isEdit ? '保存' : '创建'}</button>
          </div>
        </form>
      </div>
    `;
    document.body.appendChild(backdrop);

    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));

    const form = backdrop.querySelector('#f3-lb-form');
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      const btn = form.querySelector('button[type="submit"]');
      const errBox = form.querySelector('#f3-lb-err');
      errBox.innerHTML = '';
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        const fd = new FormData(form);
        const payload = {
          name: String(fd.get('name') || '').trim(),
          strategy: String(fd.get('strategy') || 'random'),
          probe_interval: String(fd.get('probe_interval') || '30s').trim(),
          probe_url: String(fd.get('probe_url') || '').trim(),
        };
        if (isEdit) {
          await client.call(XRAY_OPS.LB_UPDATE, { ...payload, id: existing.id }, { scope: 'admin', p: [existing.id], q: { id: String(existing.id) } });
          showToast('已保存');
        } else {
          await client.call(XRAY_OPS.LB_CREATE, payload, { scope: 'admin' });
          showToast('负载均衡已创建');
        }
        close();
        load();
      } catch (err) {
        const msg = handleRpcError(err);
        errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
      } finally {
        btn.disabled = false;
        btn.textContent = isEdit ? '保存' : '创建';
      }
    });
  }

  function openLbDeployModal(lb) {
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">部署负载均衡：${escapeHtml(lb.name)}</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <form id="f3-lb-deploy-form">
          <div class="f3-form-group">
            <label class="f3-label">目标服务器 *</label>
            <select class="f3-select" name="server_id" required>
              ${servers.map((s) => `<option value="${escapeHtml(s.id)}">${escapeHtml(s.name)} (#${escapeHtml(s.id)})</option>`).join('')}
            </select>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">出站/均衡 Tag *</label>
            <input class="f3-input" name="tag" value="${escapeHtml(lb.name || 'lb-main')}" required />
          </div>
          <div id="f3-lb-dep-err"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">确认部署</button>
          </div>
        </form>
      </div>
    `;
    document.body.appendChild(backdrop);
    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));

    backdrop.querySelector('#f3-lb-deploy-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(e.target);
      try {
        const payload = buildBalancerDeployPayload({
          balancerId: lb.id,
          serverId: fd.get('server_id'),
          tag: fd.get('tag'),
        });
        await client.call(XRAY_OPS.LB_DEPLOY, payload, { scope: 'admin' });
        close();
        showToast('负载均衡已部署');
        load();
      } catch (err) {
        const msg = handleRpcError(err);
        backdrop.querySelector('#f3-lb-dep-err').innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
      }
    });
  }

  function openLbBatchModal() {
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">批量负载均衡操作</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <form id="f3-lb-batch-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">目标服务器</label>
              <select class="f3-select" name="server_id">
                <option value="0">全局</option>
                ${servers.map((s) => `<option value="${escapeHtml(s.id)}">${escapeHtml(s.name)} (#${escapeHtml(s.id)})</option>`).join('')}
              </select>
            </div>
            <div class="f3-form-group">
              <label class="f3-label">Tag</label>
              <input class="f3-input" name="tag" placeholder="例如 lb-hk" />
            </div>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">节点 Key 列表（逗号或换行分隔）</label>
            <textarea class="f3-textarea" name="keys" style="min-height:80px"></textarea>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">数量 (count)</label>
            <input class="f3-input" name="count" type="number" value="0" />
          </div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">提交批量操作</button>
          </div>
        </form>
      </div>
    `;
    document.body.appendChild(backdrop);
    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));
    backdrop.querySelector('#f3-lb-batch-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(e.target);
      try {
        const payload = buildBalancerBatchPayload({
          serverId: fd.get('server_id'),
          tag: fd.get('tag'),
          keysText: fd.get('keys'),
          count: fd.get('count'),
        });
        await client.call(XRAY_OPS.LB_BATCH, payload, { scope: 'admin' });
        close();
        showToast('批量均衡操作已提交');
      } catch (err) {
        handleRpcError(err);
      }
    });
  }

  function openPresetModal() {
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">新建路由规则预设</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <form id="f3-preset-form">
          <div class="f3-form-group">
            <label class="f3-label">预设名称 *</label>
            <input class="f3-input" name="name" placeholder="例如：直连中国域名" required />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">规则 JSON *</label>
            <textarea class="f3-textarea" name="rule" style="min-height:110px">{"type":"field","outboundTag":"direct","domain":["geosite:cn"]}</textarea>
          </div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">创建预设</button>
          </div>
        </form>
      </div>
    `;
    document.body.appendChild(backdrop);
    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));
    backdrop.querySelector('#f3-preset-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(e.target);
      try {
        const payload = buildRoutingPresetPayload({ name: fd.get('name'), rule: fd.get('rule') });
        await client.call(XRAY_OPS.PRESET_CREATE, payload, { scope: 'admin' });
        close();
        showToast('路由规则预设已创建');
        load();
      } catch (err) {
        handleRpcError(err);
      }
    });
  }

  function openGroupModal(existing = null) {
    const isEdit = Boolean(existing);
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">${isEdit ? '编辑服务器分组' : '新建服务器分组'}</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <form id="f3-grp-form">
          <div class="f3-form-group">
            <label class="f3-label">分组名称 *</label>
            <input class="f3-input" name="name" value="${escapeHtml(existing?.name || '')}" required />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">成员服务器（按住 Ctrl/Cmd 多选）</label>
            <select class="f3-select" name="server_ids" multiple style="min-height:120px">
              ${servers.map((s) => `<option value="${escapeHtml(s.id)}">${escapeHtml(s.name)} (#${escapeHtml(s.id)})</option>`).join('')}
            </select>
          </div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">${isEdit ? '保存' : '创建'}</button>
          </div>
        </form>
      </div>
    `;
    document.body.appendChild(backdrop);
    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));
    backdrop.querySelector('#f3-grp-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const form = e.target;
      const sel = form.querySelector('[name="server_ids"]');
      const serverIds = Array.from(sel.selectedOptions).map((o) => Number(o.value));
      try {
        const payload = buildServerGroupPayload({
          id: existing?.id || 0,
          name: form.querySelector('[name="name"]').value,
          serverIds,
        });
        await client.call(XRAY_OPS.GROUP_UPSERT, payload, { scope: 'admin' });
        close();
        showToast(isEdit ? '分组已更新' : '分组已创建');
        load();
      } catch (err) {
        handleRpcError(err);
      }
    });
  }

  function openShareModal(existing = null) {
    const isEdit = Boolean(existing);
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">${isEdit ? `编辑共享 #${escapeHtml(existing.id)}` : '创建服务器共享'}</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        <form id="f3-share-form">
          ${!isEdit
            ? `<div class="f3-form-group">
                <label class="f3-label">目标服务器 *</label>
                <select class="f3-select" name="server_id" required>
                  ${servers.map((s) => `<option value="${escapeHtml(s.id)}">${escapeHtml(s.name)} (#${escapeHtml(s.id)})</option>`).join('')}
                </select>
              </div>`
            : ''}
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">共享标签</label>
              <input class="f3-input" name="label" value="${escapeHtml(existing?.label || '')}" placeholder="例如：团队 A" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">流量配额 (Bytes)</label>
              <input class="f3-input" name="traffic_quota_bytes" type="number" value="${escapeHtml(existing?.traffic_quota_bytes ?? 0)}" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">最大入站数</label>
              <input class="f3-input" name="max_inbounds" type="number" value="0" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">选项</label>
              <label style="display:flex;align-items:center;gap:6px;margin-top:6px">
                <input type="checkbox" name="blocked" ${existing?.blocked ? 'checked' : ''} /> 封禁该共享
              </label>
            </div>
          </div>
          ${!isEdit
            ? `<label style="display:flex;align-items:center;gap:6px;margin-bottom:10px">
                <input type="checkbox" name="allow_manage_xray" /> 允许管理 Xray
              </label>`
            : `<label style="display:flex;align-items:center;gap:6px;margin-bottom:10px">
                <input type="checkbox" name="reset_usage" /> 清零已用流量统计
              </label>`}
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">${isEdit ? '保存' : '创建'}</button>
          </div>
        </form>
      </div>
    `;
    document.body.appendChild(backdrop);
    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));
    backdrop.querySelector('#f3-share-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const form = e.target;
      const fd = new FormData(form);
      try {
        const payload = buildServerSharePayload({
          id: existing?.id || 0,
          serverId: fd.get('server_id'),
          label: fd.get('label'),
          allowManageXray: form.querySelector('[name="allow_manage_xray"]')?.checked,
          resetUsage: form.querySelector('[name="reset_usage"]')?.checked,
          limits: {
            traffic_quota_bytes: Number(fd.get('traffic_quota_bytes') || 0),
            max_inbounds: Number(fd.get('max_inbounds') || 0),
            blocked: form.querySelector('[name="blocked"]')?.checked,
          },
        });
        if (isEdit) {
          await client.call(XRAY_OPS.SHARE_UPDATE, payload, { scope: 'admin' });
          close();
          showToast('共享配置已更新');
        } else {
          const res = await client.call(XRAY_OPS.SHARE_CREATE, payload, { scope: 'admin' });
          close();
          showToast(`共享已创建，令牌：${res.data?.share_token || res.data?.token || ''}`);
        }
        load();
      } catch (err) {
        handleRpcError(err);
      }
    });
  }

  function drawServersTab() {
    const filtered = filterItemsByQuery(servers, searchQuery, ['name', 'ip_address', 'domain', 'region']);
    return `
      <div class="f3-toolbar">
        <input class="f3-search" type="search" placeholder="搜索服务器名称 / IP / 地区…" value="${escapeHtml(searchQuery)}" />
        <div class="f3-actions">
          <button class="f3-btn f3-btn-primary" data-action="srv-create">＋ 新增服务器</button>
          <button class="f3-btn" data-action="gen-keypair">生成 X25519 密钥对</button>
          <button class="f3-btn" data-action="global-settings">全局服务器设置</button>
          <button class="f3-btn" data-action="provider-logos">服务商 Logo</button>
        </div>
      </div>
      ${filtered.length === 0
        ? `<div class="f3-table-wrap"><div class="f3-empty">暂无数据</div></div>`
        : `<div class="f3-table-wrap">
            <table class="f3-table">
              <thead>
                <tr>
                  ${XRAY_COLUMNS.map((c) => `<th>${escapeHtml(c.label)}</th>`).join('')}
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                ${filtered.map((s) => {
                  const badge = xrayStatusBadge(s.xray_running);
                  return `
                    <tr>
                      <td>${escapeHtml(s.id)}</td>
                      <td><strong>${escapeHtml(s.name)}</strong></td>
                      <td class="f3-mono">${escapeHtml(s.ip_address || s.domain || '-')}</td>
                      <td>${escapeHtml(s.region || '-')}</td>
                      <td class="f3-mono">${escapeHtml(s.xray_version || '-')}</td>
                      <td><span class="${badge.cls}">${escapeHtml(badge.text)}</span></td>
                      <td>
                        <div class="f3-row-actions">
                          <button class="f3-btn f3-btn-sm" data-srv-edit="${escapeHtml(s.id)}">编辑</button>
                          <button class="f3-btn f3-btn-sm" data-srv-detail="${escapeHtml(s.id)}">高级运维</button>
                          <button class="f3-btn f3-btn-sm" data-srv-cfg="${escapeHtml(s.id)}">Xray配置</button>
                          <button class="f3-btn f3-btn-sm" data-srv-toggle="${escapeHtml(s.id)}">${s.xray_running ? '停止' : '启动'}</button>
                          <button class="f3-btn f3-btn-sm f3-btn-danger" data-srv-del="${escapeHtml(s.id)}">删除</button>
                        </div>
                      </td>
                    </tr>
                  `;
                }).join('')}
              </tbody>
            </table>
          </div>`}
    `;
  }

  function drawBalancerTab() {
    const filtered = filterItemsByQuery(loadBalancers, searchQuery, ['name', 'strategy', 'probe_url']);
    return `
      <div class="f3-toolbar">
        <input class="f3-search" type="search" placeholder="搜索负载均衡名称 / 策略…" value="${escapeHtml(searchQuery)}" />
        <div class="f3-actions">
          <button class="f3-btn" data-action="lb-scan">扫描部署状态</button>
          <button class="f3-btn" data-action="lb-batch">批量均衡操作</button>
          <button class="f3-btn f3-btn-primary" data-action="lb-create">新建负载均衡</button>
        </div>
      </div>
      ${filtered.length === 0
        ? `<div class="f3-table-wrap" style="margin-bottom:16px"><div class="f3-empty">暂无负载均衡器</div></div>`
        : `<div class="f3-table-wrap" style="margin-bottom:16px">
            <table class="f3-table">
              <thead>
                <tr><th>ID</th><th>名称</th><th>策略</th><th>探测间隔</th><th>探测 URL</th><th>操作</th></tr>
              </thead>
              <tbody>
                ${filtered.map((lb) => `
                  <tr>
                    <td>${escapeHtml(lb.id)}</td>
                    <td><strong>${escapeHtml(lb.name)}</strong></td>
                    <td><span class="f3-badge">${escapeHtml(lb.strategy || 'random')}</span></td>
                    <td class="f3-mono">${escapeHtml(lb.probe_interval || '-')}</td>
                    <td class="f3-mono">${escapeHtml(lb.probe_url || '-')}</td>
                    <td>
                      <div class="f3-row-actions">
                        <button class="f3-btn f3-btn-sm" data-lb-deploy="${escapeHtml(lb.id)}">部署到服务器</button>
                        <button class="f3-btn f3-btn-sm" data-lb-edit="${escapeHtml(lb.id)}">编辑</button>
                        <button class="f3-btn f3-btn-sm f3-btn-danger" data-lb-del="${escapeHtml(lb.id)}">删除</button>
                      </div>
                    </td>
                  </tr>
                `).join('')}
              </tbody>
            </table>
          </div>`}

      <div class="f3-card">
        <h3 class="f3-card-title">负载均衡部署实例 (${lbDeployments.length})</h3>
        ${lbDeployments.length === 0
          ? '<div class="f3-empty" style="padding:12px">暂无部署记录</div>'
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>ID</th><th>Balancer ID</th><th>服务器 ID</th><th>Tag</th><th>状态</th><th>操作</th></tr></thead>
                <tbody>
                  ${lbDeployments.map((d) => {
                    const b = formatDeployStatusBadge(d.status);
                    return `<tr>
                      <td>${escapeHtml(d.id)}</td>
                      <td>${escapeHtml(d.balancer_id)}</td>
                      <td>${escapeHtml(d.server_id)}</td>
                      <td class="f3-mono">${escapeHtml(d.tag)}</td>
                      <td><span class="${b.cls}">${escapeHtml(b.text)}</span></td>
                      <td><button class="f3-btn f3-btn-sm f3-btn-danger" data-lb-undeploy="${escapeHtml(d.balancer_id)}" data-dep-srv="${escapeHtml(d.server_id)}">取消部署</button></td>
                    </tr>`;
                  }).join('')}
                </tbody>
              </table>
            </div>`}
      </div>

      <div class="f3-card">
        <div class="f3-toolbar" style="margin-bottom:8px">
          <h3 class="f3-card-title" style="margin:0;border:none;padding:0">路由规则预设 (${routingPresets.length})</h3>
          <button class="f3-btn f3-btn-sm f3-btn-primary" data-action="preset-create">新建路由预设</button>
        </div>
        ${routingPresets.length === 0
          ? '<div class="f3-empty" style="padding:12px">暂无路由规则预设</div>'
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>ID</th><th>名称</th><th>创建者</th><th>规则 JSON</th><th>操作</th></tr></thead>
                <tbody>
                  ${routingPresets.map((p) => `<tr>
                    <td>${escapeHtml(p.id)}</td>
                    <td><strong>${escapeHtml(p.name)}</strong></td>
                    <td>${escapeHtml(p.username || '-')}</td>
                    <td class="f3-mono">${escapeHtml(JSON.stringify(p.rule || {}))}</td>
                    <td><button class="f3-btn f3-btn-sm f3-btn-danger" data-preset-del="${escapeHtml(p.id)}">删除</button></td>
                  </tr>`).join('')}
                </tbody>
              </table>
            </div>`}
      </div>
    `;
  }

  function drawTopologyTab() {
    const groups = topologyData.groups || [];
    const links = topologyData.links || [];
    return `
      <div class="f3-card">
        <div class="f3-toolbar" style="margin-bottom:8px">
          <h3 class="f3-card-title" style="margin:0;border:none;padding:0">服务器分组管理 (${groups.length})</h3>
          <div class="f3-actions">
            <button class="f3-btn f3-btn-sm" data-action="group-sync">同步分组</button>
            <button class="f3-btn f3-btn-sm f3-btn-primary" data-action="group-create">新建分组</button>
          </div>
        </div>
        ${groups.length === 0
          ? '<div class="f3-empty" style="padding:12px">暂无服务器分组</div>'
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>ID</th><th>分组名称</th><th>排序</th><th>创建时间</th><th>操作</th></tr></thead>
                <tbody>
                  ${groups.map((g) => `<tr>
                    <td>${escapeHtml(g.id)}</td>
                    <td><strong>${escapeHtml(g.name)}</strong></td>
                    <td>${escapeHtml(g.sort_order ?? 0)}</td>
                    <td class="f3-mono">${escapeHtml(g.created_at || '-')}</td>
                    <td>
                      <div class="f3-row-actions">
                        <button class="f3-btn f3-btn-sm" data-grp-edit="${escapeHtml(g.id)}">编辑</button>
                        <button class="f3-btn f3-btn-sm f3-btn-danger" data-grp-del="${escapeHtml(g.id)}">删除</button>
                      </div>
                    </td>
                  </tr>`).join('')}
                </tbody>
              </table>
            </div>`}
      </div>

      <div class="f3-card">
        <div class="f3-toolbar" style="margin-bottom:8px">
          <h3 class="f3-card-title" style="margin:0;border:none;padding:0">反向隧道拓扑连线 (${links.length})</h3>
          <button class="f3-btn f3-btn-sm" data-action="load-nics">加载全网网卡 (NICs)</button>
        </div>
        ${links.length === 0
          ? '<div class="f3-empty" style="padding:12px">暂无反向隧道连线</div>'
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>ID</th><th>Hub 服务器</th><th>Peer 服务器</th><th>地址</th></tr></thead>
                <tbody>
                  ${links.map((l) => `<tr>
                    <td>${escapeHtml(l.id)}</td>
                    <td>#${escapeHtml(l.hub_server_id)}</td>
                    <td>#${escapeHtml(l.peer_server_id)}</td>
                    <td class="f3-mono">${escapeHtml(l.addr || '-')}</td>
                  </tr>`).join('')}
                </tbody>
              </table>
            </div>`}
        ${nicsData.length > 0
          ? `<div class="f3-subtitle" style="margin-top:10px">服务器网卡汇总：${escapeHtml(JSON.stringify(nicsData))}</div>`
          : ''}
      </div>
    `;
  }

  function drawSharesTab() {
    return `
      <div class="f3-card">
        <div class="f3-toolbar" style="margin-bottom:8px">
          <h3 class="f3-card-title" style="margin:0;border:none;padding:0">服务器共享凭据 (${serverShares.length})</h3>
          <button class="f3-btn f3-btn-sm f3-btn-primary" data-action="share-create">创建共享</button>
        </div>
        ${serverShares.length === 0
          ? '<div class="f3-empty" style="padding:12px">暂无共享记录</div>'
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>ID</th><th>服务器 ID</th><th>标签</th><th>管理 Xray</th><th>配额 (Bytes)</th><th>状态</th><th>操作</th></tr></thead>
                <tbody>
                  ${serverShares.map((sh) => {
                    const b = formatShareStatusBadge(sh);
                    return `<tr>
                      <td>${escapeHtml(sh.id)}</td>
                      <td>#${escapeHtml(sh.server_id)}</td>
                      <td><strong>${escapeHtml(sh.label || '-')}</strong></td>
                      <td>${sh.allow_manage_xray ? '允许' : '禁止'}</td>
                      <td class="f3-mono">${escapeHtml(sh.traffic_quota_bytes ?? 0)}</td>
                      <td><span class="${b.cls}">${escapeHtml(b.text)}</span></td>
                      <td>
                        <div class="f3-row-actions">
                          <button class="f3-btn f3-btn-sm" data-share-edit="${escapeHtml(sh.id)}">编辑</button>
                          <button class="f3-btn f3-btn-sm" data-share-reset="${escapeHtml(sh.id)}">重置令牌</button>
                          <button class="f3-btn f3-btn-sm" data-share-viol="${escapeHtml(sh.id)}">违规记录</button>
                        </div>
                      </td>
                    </tr>`;
                  }).join('')}
                </tbody>
              </table>
            </div>`}
      </div>

      <div class="f3-card">
        <h3 class="f3-card-title">联邦服务器导入 (Federation)</h3>
        <form id="f3-fed-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">主控面板地址 (owner_url) *</label>
              <input class="f3-input" name="owner_url" placeholder="https://master.example.com" required />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">共享令牌 (share_token) *</label>
              <input class="f3-input" name="share_token" placeholder="mmwx_share_..." required />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">本地名称前缀 (prefix)</label>
              <input class="f3-input" name="prefix" placeholder="例如 fed-" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">分组选项</label>
              <label style="display:flex;align-items:center;gap:6px;margin-top:8px">
                <input type="checkbox" name="create_group" /> 导入时自动创建分组
              </label>
            </div>
          </div>
          <div id="f3-fed-preview-box" style="margin-bottom:10px"></div>
          <div class="f3-actions">
            <button type="button" class="f3-btn" data-action="fed-preview">预览联邦共享</button>
            <button type="submit" class="f3-btn f3-btn-primary">确认导入服务器</button>
          </div>
        </form>
      </div>
    `;
  }

  function drawObservatoryTab() {
    return `
      <div class="f3-card">
        <h3 class="f3-card-title">Xray Observatory 观测配置</h3>
        <div class="f3-actions" style="margin-bottom:12px">
          <label class="f3-label" for="f3-obs-srv">选择服务器：</label>
          <select class="f3-select" id="f3-obs-srv" style="max-width:280px">
            ${servers.length === 0
              ? '<option value="0">暂无服务器</option>'
              : servers.map((s) => `<option value="${escapeHtml(s.id)}" ${Number(s.id) === selectedObsServerId ? 'selected' : ''}>${escapeHtml(s.name)} (#${escapeHtml(s.id)})</option>`).join('')}
          </select>
          <button class="f3-btn" data-action="obs-load">读取观测配置</button>
        </div>
        ${observatoryData
          ? `<pre class="f3-textarea" style="min-height:200px;white-space:pre-wrap">${escapeHtml(JSON.stringify(observatoryData.observatory || {}, null, 2))}</pre>`
          : '<div class="f3-empty" style="padding:20px">暂无观测配置数据</div>'}
      </div>
    `;
  }

  function draw() {
    let tabHtml = '';
    if (activeTab === 'servers') tabHtml = drawServersTab();
    else if (activeTab === 'balancer') tabHtml = drawBalancerTab();
    else if (activeTab === 'topology') tabHtml = drawTopologyTab();
    else if (activeTab === 'shares') tabHtml = drawSharesTab();
    else tabHtml = drawObservatoryTab();

    container.innerHTML = `
      <div class="f3-page">
        <div class="f3-header">
          <div>
            <h2 class="f3-title">Xray 服务器与负载均衡</h2>
            <div class="f3-subtitle">服务器 ${servers.length} 台 · 负载均衡器 ${loadBalancers.length} 个 · 共享 ${serverShares.length} 个</div>
          </div>
          <div class="f3-actions">
            <button class="f3-btn" data-action="refresh">刷新</button>
          </div>
        </div>

        <div class="f3-tabs">
          <button class="f3-tab ${activeTab === 'servers' ? 'is-active' : ''}" data-tab="servers">Xray 服务器</button>
          <button class="f3-tab ${activeTab === 'balancer' ? 'is-active' : ''}" data-tab="balancer">负载均衡与预设</button>
          <button class="f3-tab ${activeTab === 'topology' ? 'is-active' : ''}" data-tab="topology">拓扑与分组</button>
          <button class="f3-tab ${activeTab === 'shares' ? 'is-active' : ''}" data-tab="shares">共享与联邦</button>
          <button class="f3-tab ${activeTab === 'observatory' ? 'is-active' : ''}" data-tab="observatory">Observatory 观测</button>
        </div>

        ${tabHtml}
      </div>
    `;

    container.querySelector('[data-action="refresh"]')?.addEventListener('click', load);
    container.querySelectorAll('[data-tab]').forEach((btn) => {
      btn.addEventListener('click', () => {
        activeTab = btn.getAttribute('data-tab');
        searchQuery = '';
        draw();
      });
    });

    container.querySelector('.f3-search')?.addEventListener('input', (e) => {
      const pos = e.target.selectionStart;
      searchQuery = e.target.value;
      draw();
      const nextInput = container.querySelector('.f3-search');
      if (nextInput) {
        nextInput.focus();
        if (typeof pos === 'number') nextInput.setSelectionRange(pos, pos);
      }
    });

    // Server toolbar & row events
    container.querySelector('[data-action="srv-create"]')?.addEventListener('click', openServerCreateModal);
    container.querySelector('[data-action="gen-keypair"]')?.addEventListener('click', openKeypairModal);
    container.querySelector('[data-action="global-settings"]')?.addEventListener('click', openGlobalSettingsModal);
    container.querySelector('[data-action="provider-logos"]')?.addEventListener('click', openLogosModal);

    container.querySelectorAll('[data-srv-edit]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const srv = servers.find((s) => Number(s.id) === Number(btn.getAttribute('data-srv-edit')));
        if (srv) openServerEditModal(srv);
      });
    });
    container.querySelectorAll('[data-srv-detail]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const srv = servers.find((s) => Number(s.id) === Number(btn.getAttribute('data-srv-detail')));
        if (srv) openServerDetailModal(srv, { client, ops: XRAY_OPS, onUpdated: load });
      });
    });
    container.querySelectorAll('[data-srv-cfg]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const srv = servers.find((s) => Number(s.id) === Number(btn.getAttribute('data-srv-cfg')));
        if (srv) openXrayConfigModal(srv);
      });
    });
    container.querySelectorAll('[data-srv-toggle]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-srv-toggle'));
        const srv = servers.find((s) => Number(s.id) === id);
        if (!srv) return;
        btn.disabled = true;
        btn.textContent = '处理中…';
        try {
          await client.call(
            XRAY_OPS.SERVER_ACTION,
            { action: srv.xray_running ? 'stop' : 'start' },
            { scope: 'admin', p: [id], q: { server_id: String(id) } },
          );
          showToast(srv.xray_running ? '已发送停止指令' : '已发送启动指令');
          load();
        } catch (err) {
          handleRpcError(err);
          btn.disabled = false;
        }
      });
    });
    container.querySelectorAll('[data-srv-del]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-srv-del'));
        const srv = servers.find((s) => Number(s.id) === id);
        if (!srv) return;
        if (!confirm(formatDeleteConfirm(srv.name))) return;
        btn.disabled = true;
        btn.textContent = '处理中…';
        try {
          await client.call(XRAY_OPS.DELETE_SERVER, { id }, { scope: 'admin', p: [id], q: { id: String(id) } });
          showToast('服务器已删除');
          load();
        } catch (err) {
          handleRpcError(err);
          btn.disabled = false;
          btn.textContent = '删除';
        }
      });
    });

    // Balancer & Preset events
    container.querySelector('[data-action="lb-create"]')?.addEventListener('click', () => openBalancerModal(null));
    container.querySelector('[data-action="lb-batch"]')?.addEventListener('click', openLbBatchModal);
    container.querySelector('[data-action="lb-scan"]')?.addEventListener('click', async () => {
      try {
        const res = await client.call(XRAY_OPS.LB_SCAN, {}, { scope: 'admin' });
        loadBalancers = res.data?.load_balancers || loadBalancers;
        lbDeployments = res.data?.deployments || [];
        showToast('已完成部署扫描');
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });
    container.querySelectorAll('[data-lb-deploy]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const lb = loadBalancers.find((x) => Number(x.id) === Number(btn.getAttribute('data-lb-deploy')));
        if (lb) openLbDeployModal(lb);
      });
    });
    container.querySelectorAll('[data-lb-edit]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const lb = loadBalancers.find((x) => Number(x.id) === Number(btn.getAttribute('data-lb-edit')));
        if (lb) openBalancerModal(lb);
      });
    });
    container.querySelectorAll('[data-lb-del]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-lb-del'));
        const lb = loadBalancers.find((x) => Number(x.id) === id);
        if (!lb) return;
        if (!confirm(formatDeleteConfirm(lb.name))) return;
        btn.disabled = true;
        btn.textContent = '处理中…';
        try {
          await client.call(XRAY_OPS.LB_DELETE, { id }, { scope: 'admin', p: [id], q: { id: String(id) } });
          showToast('负载均衡器已删除');
          load();
        } catch (err) {
          handleRpcError(err);
          btn.disabled = false;
          btn.textContent = '删除';
        }
      });
    });
    container.querySelectorAll('[data-lb-undeploy]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-lb-undeploy'));
        const serverId = Number(btn.getAttribute('data-dep-srv') || 0);
        if (!confirm(`确定取消负载均衡 #${id} 在服务器 #${serverId} 的部署？`)) return;
        try {
          await client.call(XRAY_OPS.LB_UNDEPLOY, { id, server_id: serverId }, { scope: 'admin' });
          showToast('已取消部署');
          load();
        } catch (err) {
          handleRpcError(err);
        }
      });
    });
    container.querySelector('[data-action="preset-create"]')?.addEventListener('click', openPresetModal);
    container.querySelectorAll('[data-preset-del]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-preset-del'));
        if (!confirm(`确定删除路由规则预设 #${id}？`)) return;
        try {
          await client.call(XRAY_OPS.PRESET_DELETE, { id }, { scope: 'admin' });
          showToast('预设已删除');
          load();
        } catch (err) {
          handleRpcError(err);
        }
      });
    });

    // Topology & Group events
    container.querySelector('[data-action="group-create"]')?.addEventListener('click', () => openGroupModal(null));
    container.querySelector('[data-action="group-sync"]')?.addEventListener('click', async () => {
      try {
        const res = await client.call(XRAY_OPS.GROUP_SYNC_OR_DEL, {}, { scope: 'admin' });
        topologyData.groups = res.data?.groups || [];
        showToast('已同步分组列表');
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });
    container.querySelectorAll('[data-grp-edit]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const grp = (topologyData.groups || []).find((g) => Number(g.id) === Number(btn.getAttribute('data-grp-edit')));
        if (grp) openGroupModal(grp);
      });
    });
    container.querySelectorAll('[data-grp-del]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-grp-del'));
        const grp = (topologyData.groups || []).find((g) => Number(g.id) === id);
        if (!confirm(formatDeleteConfirm(grp?.name || `#${id}`))) return;
        try {
          await client.call(XRAY_OPS.GROUP_DELETE, { id }, { scope: 'admin' });
          showToast('分组已删除');
          load();
        } catch (err) {
          handleRpcError(err);
        }
      });
    });
    container.querySelector('[data-action="load-nics"]')?.addEventListener('click', async () => {
      try {
        const res = await client.call(XRAY_OPS.REMOTE_NICS, {}, { scope: 'admin' });
        nicsData = res.data?.nics || [];
        showToast('已加载全网网卡信息');
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });

    // Share & Federation events
    container.querySelector('[data-action="share-create"]')?.addEventListener('click', () => openShareModal(null));
    container.querySelectorAll('[data-share-edit]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const sh = serverShares.find((x) => Number(x.id) === Number(btn.getAttribute('data-share-edit')));
        if (sh) openShareModal(sh);
      });
    });
    container.querySelectorAll('[data-share-reset]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-share-reset'));
        if (!confirm(`确定重置共享 #${id} 的令牌？旧令牌将失效。`)) return;
        try {
          const res = await client.call(XRAY_OPS.SHARE_RESET_TOKEN, { id, delete_inbounds: false }, { scope: 'admin' });
          showToast(`令牌已重置：${res.data?.share_token || res.data?.token || ''}`);
          load();
        } catch (err) {
          handleRpcError(err);
        }
      });
    });
    container.querySelectorAll('[data-share-viol]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const id = Number(btn.getAttribute('data-share-viol'));
        try {
          const res = await client.call(XRAY_OPS.SHARE_VIOLATIONS, null, { scope: 'admin', q: { id: String(id) } });
          const viols = res.data?.violations || [];
          showToast(viols.length === 0 ? '暂无违规记录' : `发现 ${viols.length} 条违规记录`, viols.length === 0);
        } catch (err) {
          handleRpcError(err);
        }
      });
    });

    const fedForm = container.querySelector('#f3-fed-form');
    fedForm?.querySelector('[data-action="fed-preview"]')?.addEventListener('click', async () => {
      const fd = new FormData(fedForm);
      try {
        const payload = buildFederationPayload({
          ownerUrl: fd.get('owner_url'),
          shareToken: fd.get('share_token'),
        });
        const res = await client.call(XRAY_OPS.FED_PREVIEW, payload, { scope: 'admin' });
        const box = fedForm.querySelector('#f3-fed-preview-box');
        if (box) {
          box.innerHTML = `<div class="f3-badge f3-badge-ok">预览成功：${escapeHtml(res.data?.server?.name || 'connected')}</div>`;
        }
        showToast('联邦预览成功');
      } catch (err) {
        handleRpcError(err);
      }
    });
    fedForm?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(fedForm);
      try {
        const payload = buildFederationPayload({
          ownerUrl: fd.get('owner_url'),
          shareToken: fd.get('share_token'),
          prefix: fd.get('prefix'),
          createGroup: fedForm.querySelector('[name="create_group"]')?.checked,
        });
        await client.call(XRAY_OPS.FED_IMPORT, payload, { scope: 'admin' });
        showToast('联邦服务器导入成功');
        load();
      } catch (err) {
        handleRpcError(err);
      }
    });

    // Observatory events
    container.querySelector('#f3-obs-srv')?.addEventListener('change', (e) => {
      selectedObsServerId = Number(e.target.value || 0);
    });
    container.querySelector('[data-action="obs-load"]')?.addEventListener('click', async (e) => {
      if (selectedObsServerId <= 0) return;
      const btn = e.currentTarget;
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        const res = await client.call(
          XRAY_OPS.OBSERVATORY,
          null,
          { scope: 'admin', q: { server_id: String(selectedObsServerId) } },
        );
        observatoryData = res.data;
        showToast('已读取观测配置');
        draw();
      } catch (err) {
        handleRpcError(err);
      } finally {
        btn.disabled = false;
        btn.textContent = '读取观测配置';
      }
    });
  }

  load();
}

export const Page = { title: 'Xray 服务器管理', render };
