/**
 * MMWX OSS 控制台 - 转发链详情与连线视图（F3 + G1 完整接入）
 *
 * 已接 op（Admin 作用域）：
 * - f99bbed41c6642d4 (GET)  : 获取转发链详情（含 hops/paths/nodes/groups）
 * - 9599c58daf339373 (GET)  : 获取转发链概览与跳点指标 (hop_metrics)
 * - 7136cbbb31980929 (GET)  : 获取画布链与节点组视图
 * - 916249d8f3441232 (PUT)  : 保存转发链配置与跳点顺序
 * - 52b228386a4feee5 (PUT)  : 保存转发链完整配置
 * - bdf7a39ab9221dfa (PUT)  : 更新转发链节点组顺序
 * - 2b7e680cb5d11afc (PUT)  : 保存转发链画布布局坐标
 * - c2580649e0b25889 (POST) : 下发/应用转发链规则
 * - 2fcd8ddf53f34a01 (POST) : 下发画布配置到节点服务器
 * - cd409af4a354c32c (POST) : 同步入口 DNS（含 timeout 参数；同源 GET/PUT: 6380f040db084a91 / b28f9a3d3486a49d）
 * - 64ee9eaa37b744fd (GET)  : 获取链健康修复报告
 * - 7ff1a1873b1db53e (POST) : 执行链修复
 * - aaa5b5862a2aa961 (POST) : 从画布删除转发链
 * - 96b96f2d3090d402 (POST) : 在转发链下创建/绑定链节点
 * - f76dc4af750408b2 (GET)  : 查询链实时连接
 * - 9312d66e7aa1f7bc (GET)  : 获取转发引擎状态
 * - 2443196dd85532c5 (POST) : 轮换转发引擎密钥
 * - 27dc43af345ef2bc (PUT)  : 启停转发引擎节点
 * - 88660617071986f3 (GET)  : 获取链入口实时状态
 * - 0595f6a436a92d65 (POST) : 操作链入口实时状态
 * - b6ee52ee6b2650fc (GET)  : 链服务器入口地址列表
 * - 9669928b2dcb71e8 (GET)  : 获取单台服务器入口地址
 * - bbb049d5b8803d50 (PUT)  : 更新单台服务器入口地址
 * - 1de00be7860608f1 (POST) : 从其他链复制服务器入口地址
 * - 866accf54cc7c25c (GET)  : 链服务器端口范围列表
 * - 8e43ed45aca4f867 (PUT)  : 更新服务器端口范围
 * - 50ea8f2de6b5423d (GET)  : 获取可用有效证书列表
 * - bcee7bddbf90932d (GET)  : 获取转发链路径决策与跳点指标
 * - 77f8acb798912ca6 (POST) : 探测节点对延迟
 * - 58a348ccd9c846c7 (GET)  : 查询 Matrix 探测历史
 * - 8aac315b43979818 (GET)  : 查询 Matrix 任务状态
 * - e5231db96bf8ae7e (POST) : 取消 Matrix 任务
 * - 6f48ddc3b9945ec6 (POST) : 启动画布探测任务
 * - 306b2d7269551651 (GET)  : 查询画布探测任务
 * - 97e59a6874916f59 (POST) : 运行链 iperf 测速
 * - 47336ab7dab06cfc (GET)  : 查询 iperf 测速历史
 * - ca2617168401209e (GET)  : 转发线端点列表 (forward-line-endpoints)
 * - 346f38df6f9e8235 (GET)  : 远端端点服务器列表 (remote-servers-list)
 *
 * 未接 op（已归属 forward/index.js 或用户端 ScopeUser）：
 * - 93b3e94708edfef0, c8afa1cffd159c9c, cffff55c6a0cc6ad 已在 forward/index.js 接入
 */

export const FORWARD_DETAIL_OPS = {
  DETAIL: 'f99bbed41c6642d4',
  OVERVIEW: '9599c58daf339373',
  CANVAS_LIST: '7136cbbb31980929',
  UPDATE: '916249d8f3441232',
  SAVE_CONFIG: '52b228386a4feee5',
  UPDATE_GROUPS: 'bdf7a39ab9221dfa',
  UPDATE_CANVAS: '2b7e680cb5d11afc',
  APPLY: 'c2580649e0b25889',
  CANVAS_DISPATCH: '2fcd8ddf53f34a01',
  SYNC_ENTRY_DNS_GET: '6380f040db084a91',
  SYNC_ENTRY_DNS_PUT: 'b28f9a3d3486a49d',
  SYNC_ENTRY_DNS_POST: 'cd409af4a354c32c',
  REPAIR_REPORT: '64ee9eaa37b744fd',
  REPAIR_APPLY: '7ff1a1873b1db53e',
  CANVAS_DELETE_CHAIN: 'aaa5b5862a2aa961',
  CREATE_NODE: '96b96f2d3090d402',
  CONNECTIONS: 'f76dc4af750408b2',
  ENGINE_STATUS: '9312d66e7aa1f7bc',
  ENGINE_ROTATE_KEY: '2443196dd85532c5',
  ENGINE_TOGGLE_NODE: '27dc43af345ef2bc',
  ENTRY_REALTIME_GET: '88660617071986f3',
  ENTRY_REALTIME_ACTION: '0595f6a436a92d65',
  SERVER_ADDRS_LIST: 'b6ee52ee6b2650fc',
  SERVER_ADDR_GET: '9669928b2dcb71e8',
  SERVER_ADDR_PUT: 'bbb049d5b8803d50',
  CANVAS_COPY_ADDRS: '1de00be7860608f1',
  PORT_RANGES_LIST: '866accf54cc7c25c',
  PORT_RANGE_PUT: '8e43ed45aca4f867',
  VALID_CERTS: '50ea8f2de6b5423d',
  PATH_STATUS: 'bcee7bddbf90932d',
  CANVAS_PROBE_PAIRS: '77f8acb798912ca6',
  MATRIX_HISTORY: '58a348ccd9c846c7',
  MATRIX_JOB_GET: '8aac315b43979818',
  MATRIX_JOB_CANCEL: 'e5231db96bf8ae7e',
  CANVAS_JOB_START: '6f48ddc3b9945ec6',
  CANVAS_JOB_GET: '306b2d7269551651',
  IPERF_RUN: '97e59a6874916f59',
  IPERF_HISTORY: '47336ab7dab06cfc',
  LINE_ENDPOINTS: 'ca2617168401209e',
  REMOTE_SERVERS: '346f38df6f9e8235',
};

export function buildChainFlowSummary(detail) {
  const hops = Array.isArray(detail?.hops) ? detail.hops : [];
  const groups = Array.isArray(detail?.groups) ? detail.groups : [];
  const groupMap = new Map(groups.map((g) => [Number(g.id), g]));
  return hops
    .slice()
    .sort((a, b) => Number(a.seq || 0) - Number(b.seq || 0))
    .map((h, idx) => {
      const gid = Number(h.group_id || 0);
      const grp = groupMap.get(gid);
      return {
        index: idx + 1,
        seq: Number(h.seq ?? idx + 1),
        group_id: gid,
        group_name: grp?.name || `节点组 #${gid}`,
      };
    });
}

export function parseCanvasLayout(raw) {
  const def = { viewport: { x: 0, y: 0, zoom: 1 }, groups: {} };
  if (!raw) return def;
  let obj = raw;
  if (typeof raw === 'string') {
    const trimmed = raw.trim();
    if (!trimmed) return def;
    try {
      obj = JSON.parse(trimmed);
    } catch {
      return def;
    }
  }
  if (!obj || typeof obj !== 'object' || Array.isArray(obj)) return def;
  const vp = obj.viewport && typeof obj.viewport === 'object' ? obj.viewport : {};
  return {
    viewport: {
      x: Number.isFinite(Number(vp.x)) ? Number(vp.x) : 0,
      y: Number.isFinite(Number(vp.y)) ? Number(vp.y) : 0,
      zoom: Number.isFinite(Number(vp.zoom)) && Number(vp.zoom) > 0 ? Number(vp.zoom) : 1,
    },
    groups: obj.groups && typeof obj.groups === 'object' && !Array.isArray(obj.groups) ? obj.groups : {},
  };
}

export function buildCanvasLayoutPayload(viewport = {}, groups = {}) {
  const parsed = parseCanvasLayout({ viewport, groups });
  return {
    viewport: parsed.viewport,
    groups: parsed.groups,
  };
}

export function buildServerAddrPayload(input = {}) {
  const chain_id = Number(input?.chain_id || 0);
  const server_id = Number(input?.server_id || 0);
  if (chain_id <= 0 || server_id <= 0) {
    throw new Error('chain_id 和 server_id 必须为正整数');
  }
  return {
    chain_id,
    server_id,
    manual_addr: String(input?.manual_addr ?? '').trim(),
    probes: String(input?.probes ?? '').trim(),
    family: String(input?.family ?? '').trim(),
    bind_addr: String(input?.bind_addr ?? '').trim(),
    entry_mode: String(input?.entry_mode ?? '').trim(),
    entry_addr: String(input?.entry_addr ?? '').trim(),
  };
}

export function buildPortRangePayload(input = {}) {
  const chain_id = Number(input?.chain_id || 0);
  const server_id = Number(input?.server_id || 0);
  const port_min = Number(input?.port_min ?? 0);
  const port_max = Number(input?.port_max ?? 0);
  if (chain_id <= 0 || server_id <= 0) {
    throw new Error('chain_id 和 server_id 必须为正整数');
  }
  if (!Number.isInteger(port_min) || !Number.isInteger(port_max) || port_min < 0 || port_max > 65535 || (port_max > 0 && port_min > port_max)) {
    throw new Error('端口范围无效，须满足 0 <= port_min <= port_max <= 65535');
  }
  return { chain_id, server_id, port_min, port_max };
}

export function buildIperfRunPayload(input = {}) {
  const chain_id = Number(input?.chain_id || 0);
  const rawPort = input?.port === undefined || input?.port === '' ? 5201 : Number(input.port);
  if (!Number.isInteger(rawPort) || rawPort < 1 || rawPort > 65535) {
    throw new Error('iperf 端口须为 1-65535 的整数');
  }
  const proto = String(input?.proto || 'tcp').trim().toLowerCase() === 'udp' ? 'udp' : 'tcp';
  const direction = String(input?.direction || 'up').trim().toLowerCase() === 'down' ? 'down' : 'up';
  const rawDur = Number(input?.duration ?? 10);
  const duration = Number.isInteger(rawDur) && rawDur > 0 ? rawDur : 10;
  return {
    chain_id,
    port: rawPort,
    proto,
    direction,
    duration,
  };
}

export function buildProbePairsPayload(input = {}) {
  const proto = String(input?.proto || 'tcp').trim().toLowerCase() || 'tcp';
  const samples = Number(input?.samples || 3);
  const port_start = Number(input?.port_start || 0);
  const port_end = Number(input?.port_end || 0);
  const from = Number(input?.from || 0);
  const to = Number(input?.to || 0);
  const pairs = Array.isArray(input?.pairs)
    ? input.pairs.filter((p) => p && Number(p.from) > 0 && Number(p.to) > 0)
    : [];
  return {
    proto,
    samples: Number.isInteger(samples) && samples > 0 ? samples : 3,
    port_start,
    port_end,
    pairs,
    from,
    to,
  };
}

export function buildCreateChainNodePayload(input = {}) {
  const chain_id = Number(input?.chain_id || 0);
  const port = Number(input?.port || 0);
  if (chain_id <= 0) {
    throw new Error('chain_id 必须为正整数');
  }
  if (!Number.isInteger(port) || port < 1 || port > 65535) {
    throw new Error('端口须为 1-65535 的整数');
  }
  return {
    chain_id,
    existing_node_id: Number(input?.existing_node_id || 0),
    port,
    protocol: String(input?.protocol || 'tcp').trim() || 'tcp',
    terminus_addr: String(input?.terminus_addr ?? '').trim(),
    pinned_exit_server_id: Number(input?.pinned_exit_server_id || 0),
    rate_limit_mbps: Number(input?.rate_limit_mbps || 0),
    conn_limit: Number(input?.conn_limit || 0),
    ip_limit: Number(input?.ip_limit || 0),
    owner_username: String(input?.owner_username ?? '').trim(),
    server_id: Number(input?.server_id || 0),
    listen_port: Number(input?.listen_port || 0),
  };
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

function escapeHtml(val) {
  return String(val ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function showToast(message, ok = true) {
  if (typeof document === 'undefined') return;
  const el = document.createElement('div');
  el.className = `f3-toast ${ok ? 'f3-toast-ok' : 'f3-toast-err'}`;
  el.textContent = message;
  document.body.appendChild(el);
  setTimeout(() => el.remove(), 2600);
}

function handleRpcError(err) {
  if (err && err.httpStatus === 401) {
    if (typeof window !== 'undefined' && typeof window.__mmwxShowLogin === 'function') {
      window.__mmwxShowLogin();
    } else {
      console.error('未登录或登录已过期 (401)', err);
    }
  }
  const msg = err?.message || String(err);
  showToast(msg, false);
  return msg;
}

export function render(container, ctx = {}) {
  ensureF3Styles();
  const client = ctx.client;
  const chainId = Number(ctx.id || ctx.chainId || ctx.chain?.id || 0);
  let detailData = null;
  let canvasGroups = [];
  let endpoints = [];
  let remoteServers = [];
  let serverAddrs = [];
  let portRanges = [];
  let pathStatus = { decisions: [], hop_metrics: [] };
  let matrixHistory = [];
  let iperfHistory = [];
  let validCerts = [];
  let connections = [];
  let engineStatus = { servers: [] };
  let entryRealtime = { entries: [], paused: [] };
  let repairReport = null;
  let lastJobResult = null;
  let activeTab = 'overview';

  async function loadDetail() {
    container.innerHTML = `
      <div class="f3-page">
        <div class="f3-skeleton">
          <div class="f3-skeleton-bar" style="width:35%"></div>
          <div class="f3-skeleton-bar"></div>
          <div class="f3-skeleton-bar"></div>
        </div>
      </div>
    `;
    try {
      if (chainId <= 0) {
        throw new Error('缺少有效的转发链 ID');
      }
      const pChain = { scope: 'admin', p: [chainId], q: { chain_id: String(chainId) } };
      const [
        detRes,
        canvasRes,
        epRes,
        srvRes,
        addrRes,
        portRes,
        pathRes,
        matRes,
        iperfRes,
        certRes,
        connRes,
        engRes,
        rtRes,
      ] = await Promise.all([
        client.call(FORWARD_DETAIL_OPS.OVERVIEW, null, pChain)
          .catch(() => client.call(FORWARD_DETAIL_OPS.DETAIL, null, pChain)),
        client.call(FORWARD_DETAIL_OPS.CANVAS_LIST, null, pChain).catch(() => ({ data: {} })),
        client.call(FORWARD_DETAIL_OPS.LINE_ENDPOINTS, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(FORWARD_DETAIL_OPS.REMOTE_SERVERS, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(FORWARD_DETAIL_OPS.SERVER_ADDRS_LIST, null, pChain).catch(() => ({ data: {} })),
        client.call(FORWARD_DETAIL_OPS.PORT_RANGES_LIST, null, pChain).catch(() => ({ data: {} })),
        client.call(FORWARD_DETAIL_OPS.PATH_STATUS, null, pChain).catch(() => ({ data: {} })),
        client.call(FORWARD_DETAIL_OPS.MATRIX_HISTORY, null, { scope: 'admin', q: { chain_id: String(chainId) } }).catch(() => ({ data: {} })),
        client.call(FORWARD_DETAIL_OPS.IPERF_HISTORY, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(FORWARD_DETAIL_OPS.VALID_CERTS, {}, { scope: 'admin' }).catch(() => ({ data: {} })),
        client.call(FORWARD_DETAIL_OPS.CONNECTIONS, null, pChain).catch(() => ({ data: {} })),
        client.call(FORWARD_DETAIL_OPS.ENGINE_STATUS, null, pChain).catch(() => ({ data: {} })),
        client.call(FORWARD_DETAIL_OPS.ENTRY_REALTIME_GET, null, pChain).catch(() => ({ data: {} })),
      ]);

      detailData = detRes.data;
      if (!detailData?.groups && canvasRes.data?.groups) {
        detailData = { ...detailData, groups: canvasRes.data.groups };
      }
      canvasGroups = canvasRes.data?.groups || detailData?.groups || [];
      endpoints = epRes.data?.endpoints || [];
      remoteServers = srvRes.data?.servers || [];
      serverAddrs = addrRes.data?.servers || detailData?.server_addrs || [];
      portRanges = portRes.data?.servers || detailData?.port_ranges || [];
      pathStatus = {
        decisions: pathRes.data?.decisions || detailData?.paths || [],
        hop_metrics: pathRes.data?.hop_metrics || detailData?.hop_metrics || [],
      };
      matrixHistory = matRes.data?.runs || [];
      iperfHistory = iperfRes.data?.history || [];
      validCerts = certRes.data?.certificates || [];
      connections = connRes.data?.connections || [];
      engineStatus = engRes.data || { servers: [] };
      entryRealtime = rtRes.data || { entries: [], paused: [] };
      draw();
    } catch (err) {
      const msg = handleRpcError(err);
      container.innerHTML = `
        <div class="f3-page">
          <div class="f3-error-card">
            <span>加载转发链详情失败：${escapeHtml(msg)}</span>
            <div class="f3-actions">
              <button class="f3-btn" data-action="retry">重试</button>
              ${ctx.onBack ? '<button class="f3-btn" data-action="back">返回列表</button>' : ''}
            </div>
          </div>
        </div>
      `;
      container.querySelector('[data-action="retry"]')?.addEventListener('click', loadDetail);
      container.querySelector('[data-action="back"]')?.addEventListener('click', () => ctx.onBack?.());
    }
  }

  function openModalBox(title, bodyHtml, onBind) {
    const backdrop = document.createElement('div');
    backdrop.className = 'f3-modal-backdrop';
    backdrop.innerHTML = `
      <div class="f3-modal">
        <div class="f3-modal-header">
          <h3 class="f3-modal-title">${escapeHtml(title)}</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
        </div>
        ${bodyHtml}
      </div>
    `;
    document.body.appendChild(backdrop);
    const close = () => backdrop.remove();
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));
    onBind?.(backdrop, close);
  }

  function openUpdateGroupsModal(flow) {
    const selectedIds = flow.map((h) => h.group_id);
    openModalBox(
      '更新转发链节点组顺序',
      `
        <form id="f3-update-groups-form">
          <div class="f3-form-group">
            <label class="f3-label">勾选参与本链的节点组</label>
            <div class="f3-actions" style="flex-direction:column;align-items:flex-start;gap:6px;max-height:220px;overflow:auto;padding:8px;border:1px solid #242d42;border-radius:6px">
              ${canvasGroups.length === 0
                ? '<span class="f3-subtitle">暂无可用节点组</span>'
                : canvasGroups.map((g) => `
                    <label class="f3-checkbox-row">
                      <input type="checkbox" name="group_id" value="${escapeHtml(g.id)}" ${selectedIds.includes(Number(g.id)) ? 'checked' : ''} />
                      #${escapeHtml(g.id)} ${escapeHtml(g.name)} (${escapeHtml((g.members || []).length)} 成员)
                    </label>
                  `).join('')}
            </div>
          </div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">保存节点组</button>
          </div>
        </form>
      `,
      (backdrop, close) => {
        const form = backdrop.querySelector('#f3-update-groups-form');
        form.addEventListener('submit', async (e) => {
          e.preventDefault();
          const group_ids = Array.from(form.querySelectorAll('input[name="group_id"]:checked')).map((el) => Number(el.value));
          try {
            await client.call(
              FORWARD_DETAIL_OPS.UPDATE_GROUPS,
              { name: detailData?.chain?.name || '', group_ids },
              { scope: 'admin', p: [chainId], q: { chain_id: String(chainId) } },
            );
            showToast('链节点组已更新');
            close();
            loadDetail();
          } catch (err) {
            handleRpcError(err);
          }
        });
      },
    );
  }

  function openCreateNodeModal() {
    openModalBox(
      '创建 / 绑定链节点',
      `
        <form id="f3-create-node-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">入口端口 *</label>
              <input class="f3-input" name="port" type="number" min="1" max="65535" required placeholder="例如 10086" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">转发协议</label>
              <select class="f3-input" name="protocol">
                <option value="tcp">tcp</option>
                <option value="udp">udp</option>
                <option value="tcp+udp">tcp+udp</option>
              </select>
            </div>
            <div class="f3-form-group">
              <label class="f3-label">落地目标地址</label>
              <input class="f3-input" name="terminus_addr" placeholder="host:port" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">已有节点 ID（可选，绑定覆盖）</label>
              <input class="f3-input" name="existing_node_id" type="number" value="0" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">限速 (Mbps)</label>
              <input class="f3-input" name="rate_limit_mbps" type="number" step="0.1" value="0" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">归属用户名（可选）</label>
              <input class="f3-input" name="owner_username" placeholder="留空表示管理员" />
            </div>
          </div>
          <div id="f3-create-node-err"></div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">提交</button>
          </div>
        </form>
      `,
      (backdrop, close) => {
        const form = backdrop.querySelector('#f3-create-node-form');
        form.addEventListener('submit', async (e) => {
          e.preventDefault();
          const errBox = form.querySelector('#f3-create-node-err');
          errBox.innerHTML = '';
          try {
            const fd = new FormData(form);
            const payload = buildCreateChainNodePayload({
              chain_id: chainId,
              port: Number(fd.get('port') || 0),
              protocol: fd.get('protocol'),
              terminus_addr: fd.get('terminus_addr'),
              existing_node_id: Number(fd.get('existing_node_id') || 0),
              rate_limit_mbps: Number(fd.get('rate_limit_mbps') || 0),
              owner_username: fd.get('owner_username'),
            });
            await client.call(
              FORWARD_DETAIL_OPS.CREATE_NODE,
              payload,
              { scope: 'admin', p: [chainId], q: { chain_id: String(chainId) } },
            );
            showToast('链节点已创建');
            close();
            loadDetail();
          } catch (err) {
            const msg = handleRpcError(err);
            errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
          }
        });
      },
    );
  }

  async function openServerAddrModal(serverId) {
    let existing = serverAddrs.find((a) => Number(a.server_id) === Number(serverId)) || {};
    try {
      const res = await client.call(
        FORWARD_DETAIL_OPS.SERVER_ADDR_GET,
        null,
        { scope: 'admin', p: [chainId, serverId], q: { chain_id: String(chainId), server_id: String(serverId) } },
      );
      if (res.data) existing = { ...existing, ...res.data };
    } catch {
      // ignore fallback to cached row
    }
    openModalBox(
      `配置服务器 #${serverId} 入口地址`,
      `
        <form id="f3-server-addr-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">手动入口地址 (manual_addr)</label>
              <input class="f3-input" name="manual_addr" value="${escapeHtml(existing.manual_addr || '')}" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">地址族 (family)</label>
              <input class="f3-input" name="family" value="${escapeHtml(existing.family || '')}" placeholder="ipv4 / ipv6" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">绑定地址 (bind_addr)</label>
              <input class="f3-input" name="bind_addr" value="${escapeHtml(existing.bind_addr || '')}" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">入口模式 (entry_mode)</label>
              <input class="f3-input" name="entry_mode" value="${escapeHtml(existing.entry_mode || '')}" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">入口地址 (entry_addr)</label>
              <input class="f3-input" name="entry_addr" value="${escapeHtml(existing.entry_addr || '')}" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">探测标识 (probes)</label>
              <input class="f3-input" name="probes" value="${escapeHtml(existing.probes || '')}" />
            </div>
          </div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">保存地址</button>
          </div>
        </form>
      `,
      (backdrop, close) => {
        const form = backdrop.querySelector('#f3-server-addr-form');
        form.addEventListener('submit', async (e) => {
          e.preventDefault();
          const fd = new FormData(form);
          try {
            const payload = buildServerAddrPayload({
              chain_id: chainId,
              server_id: serverId,
              manual_addr: fd.get('manual_addr'),
              family: fd.get('family'),
              bind_addr: fd.get('bind_addr'),
              entry_mode: fd.get('entry_mode'),
              entry_addr: fd.get('entry_addr'),
              probes: fd.get('probes'),
            });
            await client.call(
              FORWARD_DETAIL_OPS.SERVER_ADDR_PUT,
              payload,
              { scope: 'admin', p: [chainId, serverId], q: { chain_id: String(chainId), server_id: String(serverId) } },
            );
            showToast('服务器入口地址已保存');
            close();
            loadDetail();
          } catch (err) {
            handleRpcError(err);
          }
        });
      },
    );
  }

  function openPortRangeModal(serverId) {
    const existing = portRanges.find((r) => Number(r.server_id) === Number(serverId)) || {};
    openModalBox(
      `配置服务器 #${serverId} 端口范围`,
      `
        <form id="f3-port-range-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">起始端口 (port_min)</label>
              <input class="f3-input" name="port_min" type="number" min="0" max="65535" value="${escapeHtml(existing.port_min ?? 0)}" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">结束端口 (port_max)</label>
              <input class="f3-input" name="port_max" type="number" min="0" max="65535" value="${escapeHtml(existing.port_max ?? 0)}" />
            </div>
          </div>
          <div class="f3-modal-footer">
            <button type="button" class="f3-btn" data-close>取消</button>
            <button type="submit" class="f3-btn f3-btn-primary">保存端口范围</button>
          </div>
        </form>
      `,
      (backdrop, close) => {
        const form = backdrop.querySelector('#f3-port-range-form');
        form.addEventListener('submit', async (e) => {
          e.preventDefault();
          const fd = new FormData(form);
          try {
            const payload = buildPortRangePayload({
              chain_id: chainId,
              server_id: serverId,
              port_min: Number(fd.get('port_min') || 0),
              port_max: Number(fd.get('port_max') || 0),
            });
            await client.call(
              FORWARD_DETAIL_OPS.PORT_RANGE_PUT,
              payload,
              { scope: 'admin', p: [chainId, serverId], q: { chain_id: String(chainId), server_id: String(serverId) } },
            );
            showToast('端口范围已保存');
            close();
            loadDetail();
          } catch (err) {
            handleRpcError(err);
          }
        });
      },
    );
  }

  function renderOverviewTab(ch, flow) {
    const canvas = parseCanvasLayout(ch.canvas_layout);
    return `
      <div class="f3-card">
        <div class="f3-header" style="margin-bottom:10px">
          <h3 class="f3-card-title" style="border:none;margin:0;padding:0">链路拓扑视图（跳点顺序）</h3>
          <button type="button" class="f3-btn f3-btn-sm" data-action="edit-groups">调整节点组</button>
        </div>
        ${flow.length === 0
          ? '<div class="f3-empty" style="padding:18px">暂无跳点配置</div>'
          : `<div class="f3-chain-flow">
              ${flow.map((hop, idx) => `
                <div class="f3-hop-card" data-hop-idx="${idx}">
                  <div class="f3-subtitle">第 ${escapeHtml(hop.index)} 跳 (seq=${escapeHtml(hop.seq)})</div>
                  <div style="font-weight:600;margin:4px 0">${escapeHtml(hop.group_name)}</div>
                  <div class="f3-actions" style="margin-top:6px">
                    <button type="button" class="f3-btn f3-btn-sm" data-move-hop="${idx}" data-dir="-1" ${idx === 0 ? 'disabled' : ''}>左移</button>
                    <button type="button" class="f3-btn f3-btn-sm" data-move-hop="${idx}" data-dir="1" ${idx === flow.length - 1 ? 'disabled' : ''}>右移</button>
                  </div>
                </div>
                ${idx < flow.length - 1 ? '<span class="f3-hop-arrow">→</span>' : ''}
              `).join('')}
            </div>`}
      </div>

      <form class="f3-card" id="f3-canvas-layout-form">
        <h3 class="f3-card-title">画布视图坐标</h3>
        <div class="f3-form-grid">
          <div class="f3-form-group">
            <label class="f3-label">视图 X</label>
            <input class="f3-input" name="vx" type="number" step="1" value="${escapeHtml(canvas.viewport.x)}" />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">视图 Y</label>
            <input class="f3-input" name="vy" type="number" step="1" value="${escapeHtml(canvas.viewport.y)}" />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">缩放比例 (zoom)</label>
            <input class="f3-input" name="vzoom" type="number" step="0.1" min="0.1" value="${escapeHtml(canvas.viewport.zoom)}" />
          </div>
        </div>
        <div class="f3-form-group">
          <label class="f3-label">节点组画布坐标 JSON</label>
          <textarea class="f3-input f3-mono" name="groups_json" rows="3">${escapeHtml(JSON.stringify(canvas.groups))}</textarea>
        </div>
        <div class="f3-actions">
          <button type="submit" class="f3-btn f3-btn-primary">保存画布坐标</button>
        </div>
      </form>

      <form class="f3-card" id="f3-chain-edit-form">
        <h3 class="f3-card-title">基本属性配置</h3>
        <div class="f3-form-grid">
          <div class="f3-form-group">
            <label class="f3-label">转发链名称</label>
            <input class="f3-input" name="name" value="${escapeHtml(ch.name)}" required />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">转发引擎</label>
            <input class="f3-input" name="engine" value="${escapeHtml(ch.engine || '')}" placeholder="realm / gost / iptables" />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">起始端口</label>
            <input class="f3-input" name="port_range_start" type="number" value="${escapeHtml(ch.port_range_start || 0)}" />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">结束端口</label>
            <input class="f3-input" name="port_range_end" type="number" value="${escapeHtml(ch.port_range_end || 0)}" />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">入口 DNS 域名 (IPv4)</label>
            <input class="f3-input" name="dns_domain" value="${escapeHtml(ch.dns_domain || '')}" />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">入口 DNS 域名 (IPv6)</label>
            <input class="f3-input" name="dns_domain_v6" value="${escapeHtml(ch.dns_domain_v6 || '')}" />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">高级选项</label>
            <div class="f3-actions" style="padding-top:6px">
              <label class="f3-checkbox-row">
                <input type="checkbox" name="client_ip_passthrough" ${ch.client_ip_passthrough ? 'checked' : ''} /> 客户端 IP 透传
              </label>
              <label class="f3-checkbox-row">
                <input type="checkbox" name="sticky" ${ch.sticky ? 'checked' : ''} /> 会话粘性
              </label>
            </div>
          </div>
        </div>
        <div id="f3-chain-err"></div>
        <div class="f3-actions">
          <button type="submit" class="f3-btn f3-btn-primary">保存配置</button>
        </div>
      </form>

      ${repairReport
        ? `<div class="f3-card">
            <h3 class="f3-card-title">链路诊断与修复报告</h3>
            <div class="f3-summary-bar">
              <span>跳点数：<strong>${escapeHtml(repairReport.hops_count ?? 0)}</strong></span>
              <span>节点数：<strong>${escapeHtml(repairReport.nodes_count ?? 0)}</strong></span>
              <span>状态：<strong>${repairReport.healthy ? '健康' : '异常'}</strong></span>
              <span>已修复：<strong>${repairReport.repaired ? '是' : '否'}</strong></span>
            </div>
          </div>`
        : ''}
    `;
  }

  function renderNodesTab() {
    const chainNodes = detailData?.nodes || [];
    const pausedIds = new Set((entryRealtime.paused || []).map((p) => Number(p.server_id)));
    return `
      <div class="f3-card">
        <div class="f3-header" style="margin-bottom:10px">
          <h3 class="f3-card-title" style="border:none;margin:0;padding:0">链节点列表 (${chainNodes.length})</h3>
          <button type="button" class="f3-btn f3-btn-primary f3-btn-sm" data-action="create-node">新建链节点</button>
        </div>
        ${chainNodes.length === 0
          ? '<div class="f3-empty" style="padding:14px">暂无链节点</div>'
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>节点 ID</th><th>端口</th><th>协议</th><th>目标地址</th><th>限速</th><th>引擎控制</th></tr></thead>
                <tbody>
                  ${chainNodes.map((n) => `
                    <tr>
                      <td>${escapeHtml(n.node_id)}</td>
                      <td class="f3-mono">${escapeHtml(n.port)}</td>
                      <td>${escapeHtml(n.protocol)}</td>
                      <td class="f3-mono">${escapeHtml(n.terminus_addr || '-')}</td>
                      <td>${escapeHtml(n.rate_limit_mbps || 0)} Mbps</td>
                      <td>
                        <div class="f3-row-actions">
                          <button type="button" class="f3-btn f3-btn-sm" data-toggle-node="${escapeHtml(n.node_id)}" data-enable="1">启用</button>
                          <button type="button" class="f3-btn f3-btn-sm" data-toggle-node="${escapeHtml(n.node_id)}" data-enable="0">停用</button>
                        </div>
                      </td>
                    </tr>
                  `).join('')}
                </tbody>
              </table>
            </div>`}
      </div>

      <div class="f3-card">
        <div class="f3-header" style="margin-bottom:10px">
          <h3 class="f3-card-title" style="border:none;margin:0;padding:0">转发引擎状态与入口实时控制</h3>
          <button type="button" class="f3-btn f3-btn-sm f3-btn-danger" data-action="rotate-engine-key">轮换引擎密钥</button>
        </div>
        <div class="f3-summary-bar">
          <span>引擎状态：<strong>${engineStatus.success ? '正常' : '未知'}</strong></span>
          <span>关联服务器数：<strong>${escapeHtml((engineStatus.servers || []).length)}</strong></span>
          <span>暂停入口数：<strong>${escapeHtml((entryRealtime.paused || []).length)}</strong></span>
        </div>
        ${remoteServers.length === 0
          ? '<div class="f3-empty" style="padding:14px">暂无端点服务器</div>'
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>服务器 ID</th><th>名称</th><th>IP</th><th>入口状态</th><th>操作</th></tr></thead>
                <tbody>
                  ${remoteServers.map((s) => `
                    <tr>
                      <td>${escapeHtml(s.id)}</td>
                      <td>${escapeHtml(s.name)}</td>
                      <td class="f3-mono">${escapeHtml(s.ip_address || '-')}</td>
                      <td>${pausedIds.has(Number(s.id)) ? '<span class="f3-badge f3-badge-warn">已暂停</span>' : '<span class="f3-badge f3-badge-ok">运行中</span>'}</td>
                      <td>
                        <div class="f3-row-actions">
                          <button type="button" class="f3-btn f3-btn-sm" data-rt-action="reload" data-rt-sid="${escapeHtml(s.id)}">重载入口</button>
                          <button type="button" class="f3-btn f3-btn-sm f3-btn-danger" data-rt-action="unload" data-rt-sid="${escapeHtml(s.id)}">卸载入口</button>
                        </div>
                      </td>
                    </tr>
                  `).join('')}
                </tbody>
              </table>
            </div>`}
      </div>

      <div class="f3-card">
        <h3 class="f3-card-title">实时连接 (${connections.length})</h3>
        ${connections.length === 0
          ? '<div class="f3-empty" style="padding:14px">暂无活跃连接数据</div>'
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>节点 ID</th><th>端口</th><th>协议</th><th>目标地址</th><th>活跃数</th></tr></thead>
                <tbody>
                  ${connections.map((c) => `
                    <tr>
                      <td>${escapeHtml(c.node_id)}</td>
                      <td class="f3-mono">${escapeHtml(c.port)}</td>
                      <td>${escapeHtml(c.protocol)}</td>
                      <td class="f3-mono">${escapeHtml(c.terminus_addr || '-')}</td>
                      <td>${escapeHtml(c.active ?? 0)}</td>
                    </tr>
                  `).join('')}
                </tbody>
              </table>
            </div>`}
      </div>
    `;
  }

  function renderAddrsTab() {
    return `
      <div class="f3-card">
        <div class="f3-header" style="margin-bottom:10px">
          <h3 class="f3-card-title" style="border:none;margin:0;padding:0">服务器入口地址配置 (${serverAddrs.length})</h3>
          <form id="f3-copy-addrs-form" class="f3-actions">
            <input class="f3-input" name="from_chain_id" type="number" min="1" placeholder="源链 ID" style="width:110px" />
            <input class="f3-input" name="count" type="number" min="0" placeholder="数量(0全量)" style="width:120px" />
            <button type="submit" class="f3-btn f3-btn-sm">从其他链复制地址</button>
          </form>
        </div>
        ${remoteServers.length === 0
          ? '<div class="f3-empty" style="padding:14px">暂无服务器</div>'
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>服务器 ID</th><th>名称</th><th>手动地址</th><th>绑定地址</th><th>入口模式</th><th>操作</th></tr></thead>
                <tbody>
                  ${remoteServers.map((s) => {
                    const addr = serverAddrs.find((a) => Number(a.server_id) === Number(s.id)) || {};
                    return `
                      <tr>
                        <td>${escapeHtml(s.id)}</td>
                        <td>${escapeHtml(s.name)}</td>
                        <td class="f3-mono">${escapeHtml(addr.manual_addr || '-')}</td>
                        <td class="f3-mono">${escapeHtml(addr.bind_addr || '-')}</td>
                        <td>${escapeHtml(addr.entry_mode || '-')}</td>
                        <td>
                          <div class="f3-row-actions">
                            <button type="button" class="f3-btn f3-btn-sm" data-edit-addr="${escapeHtml(s.id)}">配置地址</button>
                            <button type="button" class="f3-btn f3-btn-sm" data-edit-port="${escapeHtml(s.id)}">端口范围</button>
                          </div>
                        </td>
                      </tr>
                    `;
                  }).join('')}
                </tbody>
              </table>
            </div>`}
      </div>

      <div class="f3-card">
        <h3 class="f3-card-title">服务器端口范围 (${portRanges.length})</h3>
        ${portRanges.length === 0
          ? '<div class="f3-empty" style="padding:14px">暂未配置单台端口范围（使用链默认范围）</div>'
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>服务器 ID</th><th>起始端口</th><th>结束端口</th></tr></thead>
                <tbody>
                  ${portRanges.map((r) => `
                    <tr>
                      <td>${escapeHtml(r.server_id)}</td>
                      <td class="f3-mono">${escapeHtml(r.port_min)}</td>
                      <td class="f3-mono">${escapeHtml(r.port_max)}</td>
                    </tr>
                  `).join('')}
                </tbody>
              </table>
            </div>`}
      </div>

      <div class="f3-card">
        <h3 class="f3-card-title">可用有效证书 (${validCerts.length}) · 线路端点 (${endpoints.length})</h3>
        ${validCerts.length === 0
          ? '<div class="f3-empty" style="padding:14px">暂无可用有效证书</div>'
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>证书 ID</th><th>域名</th><th>签发商</th><th>状态</th><th>过期时间</th></tr></thead>
                <tbody>
                  ${validCerts.map((c) => `
                    <tr>
                      <td>${escapeHtml(c.id)}</td>
                      <td class="f3-mono">${escapeHtml(c.domain)}</td>
                      <td>${escapeHtml(c.provider)}</td>
                      <td><span class="f3-badge f3-badge-ok">${escapeHtml(c.status)}</span></td>
                      <td>${escapeHtml(c.expiry_date || '-')}</td>
                    </tr>
                  `).join('')}
                </tbody>
              </table>
            </div>`}
      </div>
    `;
  }

  function renderProbeTab() {
    return `
      <div class="f3-card">
        <h3 class="f3-card-title">节点对延迟探测与画布任务</h3>
        <form id="f3-probe-pairs-form" class="f3-form-grid">
          <div class="f3-form-group">
            <label class="f3-label">源服务器 ID (from)</label>
            <input class="f3-input" name="from" type="number" min="1" placeholder="服务器 ID" />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">目标服务器 ID (to)</label>
            <input class="f3-input" name="to" type="number" min="1" placeholder="服务器 ID" />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">协议</label>
            <select class="f3-input" name="proto">
              <option value="tcp">tcp</option>
              <option value="udp">udp</option>
            </select>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">采样次数</label>
            <input class="f3-input" name="samples" type="number" min="1" value="3" />
          </div>
          <div class="f3-actions" style="grid-column:1/-1">
            <button type="submit" class="f3-btn f3-btn-primary">探测节点对延迟</button>
            <button type="button" class="f3-btn" data-action="start-canvas-job">启动画布探测任务</button>
          </div>
        </form>
      </div>

      <div class="f3-card">
        <h3 class="f3-card-title">iperf 带宽测速</h3>
        <form id="f3-iperf-form" class="f3-form-grid">
          <div class="f3-form-group">
            <label class="f3-label">端口 (1-65535)</label>
            <input class="f3-input" name="port" type="number" min="1" max="65535" value="5201" />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">协议</label>
            <select class="f3-input" name="proto">
              <option value="tcp">tcp</option>
              <option value="udp">udp</option>
            </select>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">方向</label>
            <select class="f3-input" name="direction">
              <option value="up">上行 (up)</option>
              <option value="down">下行 (down)</option>
            </select>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">时长 (秒)</label>
            <input class="f3-input" name="duration" type="number" min="1" value="10" />
          </div>
          <div class="f3-actions" style="grid-column:1/-1">
            <button type="submit" class="f3-btn f3-btn-primary">运行 iperf 测速</button>
          </div>
        </form>
      </div>

      <div class="f3-card">
        <div class="f3-header" style="margin-bottom:10px">
          <h3 class="f3-card-title" style="border:none;margin:0;padding:0">Matrix 探测任务查询与历史 (${matrixHistory.length})</h3>
          <form id="f3-job-lookup-form" class="f3-actions">
            <input class="f3-input" name="job_id" placeholder="输入 Job ID" style="width:160px" />
            <button type="submit" class="f3-btn f3-btn-sm">查 Matrix 任务</button>
            <button type="button" class="f3-btn f3-btn-sm" data-action="lookup-canvas-job">查画布任务</button>
            <button type="button" class="f3-btn f3-btn-sm f3-btn-danger" data-action="cancel-matrix-job">取消 Matrix 任务</button>
          </form>
        </div>
        ${lastJobResult
          ? `<pre class="f3-mono" style="padding:10px;background:#101624;border-radius:6px;overflow:auto">${escapeHtml(JSON.stringify(lastJobResult, null, 2))}</pre>`
          : ''}
        ${matrixHistory.length === 0
          ? '<div class="f3-empty" style="padding:14px">暂无 Matrix 探测历史</div>'
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>ID</th><th>链 ID</th><th>结果</th><th>时间</th></tr></thead>
                <tbody>
                  ${matrixHistory.map((r) => `
                    <tr>
                      <td>${escapeHtml(r.id)}</td>
                      <td>${escapeHtml(r.chain_id)}</td>
                      <td class="f3-mono">${escapeHtml(typeof r.result === 'string' ? r.result : JSON.stringify(r.result))}</td>
                      <td>${escapeHtml(r.created_at)}</td>
                    </tr>
                  `).join('')}
                </tbody>
              </table>
            </div>`}
      </div>

      <div class="f3-card">
        <h3 class="f3-card-title">路径决策 (${pathStatus.decisions.length}) · 跳点指标 (${pathStatus.hop_metrics.length}) · iperf 历史 (${iperfHistory.length})</h3>
        ${iperfHistory.length === 0
          ? '<div class="f3-empty" style="padding:14px">暂无 iperf 历史记录</div>'
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>ID</th><th>源/链 ID</th><th>目标 ID</th><th>协议</th><th>方向</th><th>时长</th><th>结果</th><th>时间</th></tr></thead>
                <tbody>
                  ${iperfHistory.map((h) => `
                    <tr>
                      <td>${escapeHtml(h.id)}</td>
                      <td>${escapeHtml(h.from_server_id)}</td>
                      <td>${escapeHtml(h.to_server_id)}</td>
                      <td>${escapeHtml(h.proto)}</td>
                      <td>${escapeHtml(h.direction)}</td>
                      <td>${escapeHtml(h.duration)}s</td>
                      <td class="f3-mono">${escapeHtml(h.result)}</td>
                      <td>${escapeHtml(h.created_at)}</td>
                    </tr>
                  `).join('')}
                </tbody>
              </table>
            </div>`}
      </div>
    `;
  }

  function draw() {
    const ch = detailData?.chain || {};
    const flow = buildChainFlowSummary(detailData);
    const tabHtml =
      activeTab === 'nodes'
        ? renderNodesTab()
        : activeTab === 'addrs'
          ? renderAddrsTab()
          : activeTab === 'probe'
            ? renderProbeTab()
            : renderOverviewTab(ch, flow);

    container.innerHTML = `
      <div class="f3-page">
        <div class="f3-header">
          <div>
            <h2 class="f3-title">转发链详情：${escapeHtml(ch.name)}</h2>
            <div class="f3-subtitle">ID: ${escapeHtml(ch.id)} · 引擎: ${escapeHtml(ch.engine || 'default')} · 端口范围: ${escapeHtml(ch.port_range_start || 0)} - ${escapeHtml(ch.port_range_end || 0)}</div>
          </div>
          <div class="f3-actions">
            ${ctx.onBack ? '<button class="f3-btn" data-action="back">返回列表</button>' : ''}
            <button class="f3-btn f3-btn-primary" data-action="apply">下发规则</button>
            <button class="f3-btn" data-action="dispatch">画布下发</button>
            <button class="f3-btn" data-action="sync-dns">同步入口 DNS</button>
            <button class="f3-btn" data-action="repair-report">诊断报告</button>
            <button class="f3-btn" data-action="repair-apply">一键修复</button>
            <button class="f3-btn f3-btn-danger" data-action="delete-chain">删除链</button>
            <button class="f3-btn" data-action="refresh">刷新</button>
          </div>
        </div>

        <div class="f3-tabs">
          <button class="f3-tab ${activeTab === 'overview' ? 'is-active' : ''}" data-tab="overview">概览与拓扑</button>
          <button class="f3-tab ${activeTab === 'nodes' ? 'is-active' : ''}" data-tab="nodes">链节点与引擎 (${(detailData?.nodes || []).length})</button>
          <button class="f3-tab ${activeTab === 'addrs' ? 'is-active' : ''}" data-tab="addrs">入口地址与端口</button>
          <button class="f3-tab ${activeTab === 'probe' ? 'is-active' : ''}" data-tab="probe">探测与诊断</button>
        </div>

        ${tabHtml}
      </div>
    `;

    const pChain = { scope: 'admin', p: [chainId], q: { chain_id: String(chainId) } };

    container.querySelector('[data-action="back"]')?.addEventListener('click', () => ctx.onBack?.());
    container.querySelector('[data-action="refresh"]')?.addEventListener('click', loadDetail);
    container.querySelectorAll('[data-tab]').forEach((btn) => {
      btn.addEventListener('click', () => {
        activeTab = btn.getAttribute('data-tab') || 'overview';
        draw();
      });
    });

    container.querySelector('[data-action="apply"]')?.addEventListener('click', async (e) => {
      const btn = e.currentTarget;
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        await client.call(FORWARD_DETAIL_OPS.APPLY, {}, pChain);
        showToast('已下发转发链规则');
      } catch (err) {
        handleRpcError(err);
      } finally {
        btn.disabled = false;
        btn.textContent = '下发规则';
      }
    });

    container.querySelector('[data-action="dispatch"]')?.addEventListener('click', async (e) => {
      const btn = e.currentTarget;
      btn.disabled = true;
      try {
        const res = await client.call(FORWARD_DETAIL_OPS.CANVAS_DISPATCH, { timeout: 15 }, pChain);
        showToast(`画布配置已下发至 ${(res.data?.results || []).length} 台服务器`);
      } catch (err) {
        handleRpcError(err);
      } finally {
        btn.disabled = false;
      }
    });

    container.querySelector('[data-action="sync-dns"]')?.addEventListener('click', async () => {
      try {
        await client.call(FORWARD_DETAIL_OPS.SYNC_ENTRY_DNS_POST, { timeout: 15 }, pChain);
        showToast('已同步入口 DNS');
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="repair-report"]')?.addEventListener('click', async () => {
      try {
        const res = await client.call(FORWARD_DETAIL_OPS.REPAIR_REPORT, null, pChain);
        repairReport = res.data?.report || null;
        showToast('已获取链路诊断报告');
        activeTab = 'overview';
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="repair-apply"]')?.addEventListener('click', async () => {
      if (!confirm('确认对该转发链执行自动修复？')) return;
      try {
        const res = await client.call(FORWARD_DETAIL_OPS.REPAIR_APPLY, {}, pChain);
        repairReport = res.data?.report || null;
        showToast('转发链已修复');
        loadDetail();
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="delete-chain"]')?.addEventListener('click', async () => {
      if (!confirm(`确定删除转发链「${ch.name || chainId}」？此操作不可撤销`)) return;
      try {
        await client.call(FORWARD_DETAIL_OPS.CANVAS_DELETE_CHAIN, { id: chainId }, pChain);
        showToast('转发链已删除');
        if (typeof ctx.onBack === 'function') {
          ctx.onBack();
        }
      } catch (err) {
        handleRpcError(err);
      }
    });

    // Overview tab events
    container.querySelector('[data-action="edit-groups"]')?.addEventListener('click', () => openUpdateGroupsModal(flow));

    container.querySelectorAll('[data-move-hop]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const idx = Number(btn.getAttribute('data-move-hop'));
        const dir = Number(btn.getAttribute('data-dir'));
        const target = idx + dir;
        if (target < 0 || target >= flow.length) return;
        const reordered = flow.slice();
        const [moved] = reordered.splice(idx, 1);
        reordered.splice(target, 0, moved);
        const hopsPayload = reordered.map((h, i) => ({ seq: i + 1, group_id: h.group_id }));
        try {
          await client.call(FORWARD_DETAIL_OPS.UPDATE, { id: chainId, hops: hopsPayload }, pChain);
          showToast('跳点顺序已保存');
          loadDetail();
        } catch (err) {
          handleRpcError(err);
        }
      });
    });

    const canvasForm = container.querySelector('#f3-canvas-layout-form');
    canvasForm?.addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        const fd = new FormData(canvasForm);
        const groupsObj = JSON.parse(String(fd.get('groups_json') || '{}') || '{}');
        const payload = buildCanvasLayoutPayload(
          { x: Number(fd.get('vx') || 0), y: Number(fd.get('vy') || 0), zoom: Number(fd.get('vzoom') || 1) },
          groupsObj,
        );
        await client.call(FORWARD_DETAIL_OPS.UPDATE_CANVAS, payload, pChain);
        showToast('画布坐标已保存');
        loadDetail();
      } catch (err) {
        handleRpcError(err);
      }
    });

    const form = container.querySelector('#f3-chain-edit-form');
    form?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const btn = form.querySelector('button[type="submit"]');
      const errBox = container.querySelector('#f3-chain-err');
      errBox.innerHTML = '';
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        const fd = new FormData(form);
        const payload = {
          id: chainId,
          name: String(fd.get('name') || '').trim(),
          engine: String(fd.get('engine') || '').trim(),
          port_range_start: Number(fd.get('port_range_start') || 0),
          port_range_end: Number(fd.get('port_range_end') || 0),
          dns_domain: String(fd.get('dns_domain') || '').trim(),
          dns_domain_v6: String(fd.get('dns_domain_v6') || '').trim(),
          client_ip_passthrough: form.querySelector('[name="client_ip_passthrough"]').checked,
          sticky: form.querySelector('[name="sticky"]').checked,
        };
        await client.call(FORWARD_DETAIL_OPS.SAVE_CONFIG, payload, pChain);
        showToast('已保存');
        loadDetail();
      } catch (err) {
        const msg = handleRpcError(err);
        errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
      } finally {
        btn.disabled = false;
        btn.textContent = '保存配置';
      }
    });

    // Nodes & engine tab events
    container.querySelector('[data-action="create-node"]')?.addEventListener('click', openCreateNodeModal);
    container.querySelector('[data-action="rotate-engine-key"]')?.addEventListener('click', async () => {
      if (!confirm('确认轮换转发引擎密钥？旧密钥将在 10 分钟内保持有效。')) return;
      try {
        await client.call(FORWARD_DETAIL_OPS.ENGINE_ROTATE_KEY, {}, pChain);
        showToast('已换新密钥，旧密钥 10 分钟内仍然有效');
      } catch (err) {
        handleRpcError(err);
      }
    });
    container.querySelectorAll('[data-toggle-node]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const nodeId = Number(btn.getAttribute('data-toggle-node'));
        const enabled = btn.getAttribute('data-enable') === '1';
        try {
          await client.call(FORWARD_DETAIL_OPS.ENGINE_TOGGLE_NODE, { node_id: nodeId, enabled }, pChain);
          showToast(`节点 #${nodeId} 已${enabled ? '启用' : '停用'}`);
        } catch (err) {
          handleRpcError(err);
        }
      });
    });
    container.querySelectorAll('[data-rt-action]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const action = btn.getAttribute('data-rt-action');
        const sid = Number(btn.getAttribute('data-rt-sid'));
        if (action === 'unload' && !confirm(`确定立即卸载服务器 #${sid} 的入口规则？`)) return;
        try {
          await client.call(FORWARD_DETAIL_OPS.ENTRY_REALTIME_ACTION, { action, server_id: sid }, pChain);
          showToast(action === 'unload' ? '已立即卸载，这台的入口规则已删除' : '已触发入口规则重载');
          loadDetail();
        } catch (err) {
          handleRpcError(err);
        }
      });
    });

    // Addrs & ports tab events
    container.querySelectorAll('[data-edit-addr]').forEach((btn) => {
      btn.addEventListener('click', () => openServerAddrModal(Number(btn.getAttribute('data-edit-addr'))));
    });
    container.querySelectorAll('[data-edit-port]').forEach((btn) => {
      btn.addEventListener('click', () => openPortRangeModal(Number(btn.getAttribute('data-edit-port'))));
    });
    const copyForm = container.querySelector('#f3-copy-addrs-form');
    copyForm?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(copyForm);
      const fromChainId = Number(fd.get('from_chain_id') || 0);
      const count = Number(fd.get('count') || 0);
      if (fromChainId <= 0) {
        showToast('请填写有效的源链 ID', false);
        return;
      }
      try {
        const res = await client.call(
          FORWARD_DETAIL_OPS.CANVAS_COPY_ADDRS,
          { from_chain_id: fromChainId, count },
          pChain,
        );
        showToast(`地址复制完成：应用 ${res.data?.applied ?? 0} 条，跳过 ${res.data?.skipped ?? 0} 条`);
        loadDetail();
      } catch (err) {
        handleRpcError(err);
      }
    });

    // Probe & diagnostics tab events
    const probeForm = container.querySelector('#f3-probe-pairs-form');
    probeForm?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(probeForm);
      try {
        const payload = buildProbePairsPayload({
          from: Number(fd.get('from') || 0),
          to: Number(fd.get('to') || 0),
          proto: fd.get('proto'),
          samples: Number(fd.get('samples') || 3),
        });
        const res = await client.call(FORWARD_DETAIL_OPS.CANVAS_PROBE_PAIRS, payload, { scope: 'admin' });
        lastJobResult = res.data;
        showToast(`探测完成，返回 ${(res.data?.results || []).length} 条结果`);
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="start-canvas-job"]')?.addEventListener('click', async () => {
      try {
        const res = await client.call(
          FORWARD_DETAIL_OPS.CANVAS_JOB_START,
          { id: chainId, phase: 'probe', running: true, intervals: 1 },
          { scope: 'admin' },
        );
        lastJobResult = res.data;
        showToast(`画布探测任务已启动：${res.data?.job_id || ''}`);
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });

    const iperfForm = container.querySelector('#f3-iperf-form');
    iperfForm?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(iperfForm);
      try {
        const payload = buildIperfRunPayload({
          chain_id: chainId,
          port: fd.get('port'),
          proto: fd.get('proto'),
          direction: fd.get('direction'),
          duration: fd.get('duration'),
        });
        const res = await client.call(FORWARD_DETAIL_OPS.IPERF_RUN, payload, { scope: 'admin' });
        lastJobResult = res.data;
        showToast('iperf 测速任务已触发');
        loadDetail();
      } catch (err) {
        handleRpcError(err);
      }
    });

    const jobForm = container.querySelector('#f3-job-lookup-form');
    jobForm?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const jobId = String(new FormData(jobForm).get('job_id') || '').trim();
      if (!jobId) {
        showToast('请输入 Job ID', false);
        return;
      }
      try {
        const res = await client.call(FORWARD_DETAIL_OPS.MATRIX_JOB_GET, null, { scope: 'admin', p: [jobId], q: { job_id: jobId } });
        lastJobResult = res.data;
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });
    container.querySelector('[data-action="lookup-canvas-job"]')?.addEventListener('click', async () => {
      const jobId = String(jobForm?.querySelector('[name="job_id"]')?.value || '').trim();
      if (!jobId) {
        showToast('请输入 Job ID', false);
        return;
      }
      try {
        const res = await client.call(FORWARD_DETAIL_OPS.CANVAS_JOB_GET, null, { scope: 'admin', p: [jobId], q: { job_id: jobId } });
        lastJobResult = res.data;
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });
    container.querySelector('[data-action="cancel-matrix-job"]')?.addEventListener('click', async () => {
      const jobId = String(jobForm?.querySelector('[name="job_id"]')?.value || '').trim();
      if (!jobId) {
        showToast('请输入 Job ID', false);
        return;
      }
      if (!confirm(`确认取消 Matrix 任务「${jobId}」？`)) return;
      try {
        const res = await client.call(FORWARD_DETAIL_OPS.MATRIX_JOB_CANCEL, {}, { scope: 'admin', p: [jobId], q: { job_id: jobId } });
        lastJobResult = res.data;
        showToast('任务已取消');
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });
  }

  loadDetail();
}

export const Page = { title: '转发链详情', render };
