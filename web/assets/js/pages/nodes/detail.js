/**
 * MMWX OSS 控制台 - 节点详情与编辑页（F3 + G1 批次）
 *
 * 已接 op：
 * - 88f9f1a33527490e (scope:'user', GET)  : 读取节点列表并定位节点详情
 * - 261312c62e0ccc55 (scope:'user', PUT)  : 更新节点基础信息与启停状态
 * - b0c67b1a89ba5d25 (scope:'user', PUT)  : 快捷切换节点启用状态
 * - 0485a48de083d3cd (scope:'user', PUT)  : 更新节点原始服务器地址
 * - b3fc86b4e46b6d00 (scope:'user', PUT)  : 更新节点中转 Relay 配置 (relay_server, relay_port)
 * - 5325183afcfb0830 (scope:'user', POST) : 基于当前节点创建中转副本
 * - 2c340634e16fcb44 (scope:'user', GET)  : 获取节点原始 URI 链接
 * - 3e33aa3fa1d07865 (scope:'user', POST) : 节点 TCP 连通性测试
 * - 73c35fb81e8de4f7 (scope:'user', POST) : 节点可达性探测
 * - be7f051cf4c85ebe (scope:'user', GET)  : 主机名归属地查询
 * - a1e95811ec98d4e4 (scope:'user', PUT)  : 更新 Clash 配置与落地出站
 * - b55c085edb0dfa85 (scope:'user', GET)  : 查询节点路由图
 * - ef39d4fe0324b2e7 (scope:'user', PUT)  : 更新节点路由图
 * - e5c135d5b247210c (scope:'admin', PUT) : 管理员重命名节点
 * - fde0f828e82acbee (scope:'admin', GET) : 查询节点端口
 * - 17dfbfde11abe0e4 (scope:'admin', POST): 设置节点端口
 * - 1d8395eedcf6c94b (scope:'admin', POST): 节点出口动作
 * - 8f1ad025cde18347 (scope:'admin', POST): 管理服务器入站节点
 * - 41b379b70e695360 (scope:'admin', POST): 远程路由服务控制
 * - 670b5435fb128782 (scope:'admin', GET) : 入站向导 - 查看服务器入站端口
 * - 84bf1841d6e60624 (scope:'admin', POST): 入站向导 - 生成 REALITY X25519 密钥对
 * - c70a98f379b9bae3 (scope:'admin', GET) : 入站向导 - 查询服务器空闲端口
 * - 180835ca5ea70981 (scope:'admin', GET) : 入站向导 - 查询 Nginx 域名列表
 * - 2bd980f4af8e0b9b (scope:'admin', POST): 入站向导 - 生成自签证书 SNI
 * - 4cd50a3a57c8e00c (scope:'admin', POST): 入站向导 - 更新服务器配额与域名
 * - 67ade5c522f8f1fe (scope:'admin', POST): 入站向导 - 设置用户邮箱
 * - 6c9d44f130b57ff9 (scope:'admin', POST): 入站向导 - 检测域名连通性
 * - 6fe9b9dc6838042e (scope:'admin', POST): 入站向导 - 保存传输层配置
 * - 7e9c4fdcd59d57e0 (scope:'admin', POST): 入站向导 - 触发 Xray 恢复
 * - a60afa657dbd81df (scope:'admin', POST): 入站向导 - 校验域名格式
 * - decb65c362cf2a85 (scope:'admin', POST): 入站向导 - 批量检测服务器域名证书
 *
 * 剩余未接 op 及原因：
 * - 8a4475127b7e88a0 (按用户列出路由出站): 归属用户订阅与出站总览页
 */

export const NODE_DETAIL_OPS = {
  LIST_NODES: '88f9f1a33527490e',
  UPDATE_NODE: '261312c62e0ccc55',
  TOGGLE_NODE_STATE: 'b0c67b1a89ba5d25',
  UPDATE_NODE_SERVER: '0485a48de083d3cd',
  UPDATE_RELAY: 'b3fc86b4e46b6d00',
  CREATE_RELAY_NODE: '5325183afcfb0830',
  GET_NODE_URI: '2c340634e16fcb44',
  CHECK_NODE_TCP: '3e33aa3fa1d07865',
  PROBE_REACHABILITY: '73c35fb81e8de4f7',
  LOOKUP_HOSTNAME: 'be7f051cf4c85ebe',
  UPDATE_CLASH_CONFIG: 'a1e95811ec98d4e4',
  GET_ROUTE_MAP: 'b55c085edb0dfa85',
  UPDATE_ROUTE_MAP: 'ef39d4fe0324b2e7',
  ADMIN_RENAME_NODE: 'e5c135d5b247210c',
  ADMIN_GET_NODE_PORT: 'fde0f828e82acbee',
  ADMIN_SET_NODE_PORT: '17dfbfde11abe0e4',
  ADMIN_NODE_EXIT_ACTION: '1d8395eedcf6c94b',
  ADMIN_MANAGE_INBOUND: '8f1ad025cde18347',
  ADMIN_REMOTE_ROUTING: '41b379b70e695360',
  INBOUND_PORTS: '670b5435fb128782',
  GEN_REALITY_KEYPAIR: '84bf1841d6e60624',
  SERVER_FREE_PORTS: 'c70a98f379b9bae3',
  WIZARD_NGINX_SERVERS: '180835ca5ea70981',
  WIZARD_SELF_SIGNED_SNI: '2bd980f4af8e0b9b',
  WIZARD_UPDATE_SERVER: '4cd50a3a57c8e00c',
  WIZARD_USER_EMAIL: '67ade5c522f8f1fe',
  WIZARD_CHECK_DOMAIN: '6c9d44f130b57ff9',
  WIZARD_TRANSPORT_CONFIG: '6fe9b9dc6838042e',
  WIZARD_XRAY_RECOVERY: '7e9c4fdcd59d57e0',
  WIZARD_VALIDATE_DOMAIN: 'a60afa657dbd81df',
  WIZARD_CHECK_SERVER_DOMAINS: 'decb65c362cf2a85',
};

export function buildRelayPayload(relayServer, relayPort) {
  return {
    relay_server: String(relayServer ?? '').trim(),
    relay_port: Number(relayPort || 0),
  };
}

export function parseDomainList(raw) {
  return Array.from(
    new Set(
      String(raw ?? '')
        .split(/[\s,;]+/)
        .map((s) => s.trim())
        .filter(Boolean),
    ),
  );
}

export function buildWizardDomainCheckPayload(serverId, domainsInput) {
  const domains = Array.isArray(domainsInput) ? parseDomainList(domainsInput.join(',')) : parseDomainList(domainsInput);
  return {
    server_id: Number(serverId || 0),
    domain: domains[0] || '',
    domains,
  };
}

export function buildClashConfigPayload(clashConfigText, landingOutbound = '') {
  let parsed = {};
  const raw = String(clashConfigText ?? '').trim();
  if (raw) {
    parsed = JSON.parse(raw);
  }
  return {
    clash_config: parsed,
    landing_outbound: String(landingOutbound ?? '').trim(),
  };
}

export function formatInboundPortRow(ib) {
  return {
    id: Number(ib?.id || 0),
    tag: String(ib?.tag || '-'),
    protocol: String(ib?.protocol || '-'),
    port: Number(ib?.port || 0),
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
  const nodeId = Number(ctx.id || ctx.nodeId || ctx.node?.id || 0);
  let currentNode = ctx.node || null;
  let inboundPorts = [];
  let realityKeys = null;
  let freePorts = [];
  let nginxDomains = [];
  let nodePortInfo = null;
  let routeMapInfo = null;
  let nodeUriText = '';
  let testOutput = '';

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
      if (!currentNode && nodeId > 0) {
        const res = await client.call(NODE_DETAIL_OPS.LIST_NODES, {}, { scope: 'user' });
        const list = res.data?.nodes || [];
        currentNode = list.find((n) => Number(n.id) === nodeId) || null;
      }
      if (!currentNode) {
        container.innerHTML = `
          <div class="f3-page">
            <div class="f3-error-card">
              <span>未找到节点信息（ID: ${escapeHtml(nodeId || '未知')}）</span>
              <button class="f3-btn" data-action="back">返回列表</button>
            </div>
          </div>
        `;
        container.querySelector('[data-action="back"]')?.addEventListener('click', () => ctx.onBack?.());
        return;
      }

      const srvId = Number(currentNode.server_id || 0);
      const nid = Number(currentNode.id || nodeId);
      const [portsRes, nginxRes, portRes, routeRes] = await Promise.all([
        client.call(NODE_DETAIL_OPS.INBOUND_PORTS, null, { scope: 'admin', p: srvId > 0 ? [srvId] : [] }).catch(() => ({ data: {} })),
        client.call(NODE_DETAIL_OPS.WIZARD_NGINX_SERVERS, null, { scope: 'admin', p: [srvId], q: { server_id: String(srvId) } }).catch(() => ({ data: {} })),
        client.call(NODE_DETAIL_OPS.ADMIN_GET_NODE_PORT, null, { scope: 'admin', p: [nid], q: { node_id: String(nid) } }).catch(() => ({ data: {} })),
        client.call(NODE_DETAIL_OPS.GET_ROUTE_MAP, null, { scope: 'user', p: [nid], q: { node_id: String(nid) } }).catch(() => ({ data: {} })),
      ]);
      inboundPorts = portsRes.data?.inbounds || [];
      nginxDomains = nginxRes.data?.domains || [];
      nodePortInfo = portRes.data?.port ?? null;
      routeMapInfo = routeRes.data || null;

      draw();
    } catch (err) {
      const msg = handleRpcError(err);
      container.innerHTML = `
        <div class="f3-page">
          <div class="f3-error-card">
            <span>加载节点详情失败：${escapeHtml(msg)}</span>
            <div class="f3-actions">
              <button class="f3-btn" data-action="retry">重试</button>
              <button class="f3-btn" data-action="back">返回列表</button>
            </div>
          </div>
        </div>
      `;
      container.querySelector('[data-action="retry"]')?.addEventListener('click', loadDetail);
      container.querySelector('[data-action="back"]')?.addEventListener('click', () => ctx.onBack?.());
    }
  }

  function draw() {
    const n = currentNode;
    const srvId = Number(n.server_id || 1);
    container.innerHTML = `
      <div class="f3-page">
        <div class="f3-header">
          <div>
            <h2 class="f3-title">节点详情：${escapeHtml(n.node_name)}</h2>
            <div class="f3-subtitle">ID: ${escapeHtml(n.id)} · 协议: ${escapeHtml(n.protocol)} · 所属用户: ${escapeHtml(n.username)} · 端口: ${escapeHtml(nodePortInfo ?? '-')}</div>
          </div>
          <div class="f3-actions">
            ${ctx.onBack ? '<button class="f3-btn" data-action="back">返回列表</button>' : ''}
            <button class="f3-btn" data-action="toggle-state">${n.enabled ? '快捷停用' : '快捷启用'}</button>
            <button class="f3-btn" data-action="fetch-uri">获取节点链接</button>
            <button class="f3-btn" data-action="admin-rename">管理员改名</button>
            <button class="f3-btn" data-action="exit-action">出口动作</button>
            <button class="f3-btn" data-action="refresh">刷新</button>
          </div>
        </div>

        ${nodeUriText ? `<div class="f3-summary-bar f3-mono"><span>导出链接：${escapeHtml(nodeUriText)}</span></div>` : ''}

        <form class="f3-card" id="f3-node-base-form">
          <h3 class="f3-card-title">基础配置</h3>
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">节点名称</label>
              <input class="f3-input" name="node_name" value="${escapeHtml(n.node_name)}" required />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">协议类型</label>
              <input class="f3-input" name="protocol" value="${escapeHtml(n.protocol)}" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">来源标签</label>
              <input class="f3-input" name="tag" value="${escapeHtml(n.tag)}" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">状态开关</label>
              <div class="f3-actions" style="padding-top:6px">
                <label class="f3-checkbox-row">
                  <input type="checkbox" name="enabled" ${n.enabled ? 'checked' : ''} /> 启用节点
                </label>
                <label class="f3-checkbox-row">
                  <input type="checkbox" name="hidden" ${n.hidden ? 'checked' : ''} /> 隐藏节点
                </label>
              </div>
            </div>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">节点原始链接 (raw_url)</label>
            <textarea class="f3-textarea" name="raw_url">${escapeHtml(n.raw_url)}</textarea>
          </div>
          <div id="f3-base-err"></div>
          <div class="f3-actions">
            <button type="submit" class="f3-btn f3-btn-primary">保存基础配置</button>
          </div>
        </form>

        <div class="f3-card">
          <h3 class="f3-card-title">节点地址、端口与连通性测试</h3>
          <div class="f3-form-grid">
            <form id="f3-node-server-form" class="f3-actions">
              <input class="f3-input" name="server" placeholder="原始服务器地址 (server)" style="max-width:220px" />
              <button type="submit" class="f3-btn f3-btn-sm">更新地址</button>
            </form>
            <form id="f3-node-port-form" class="f3-actions">
              <input class="f3-input" name="port" type="number" min="1" max="65535" value="${escapeHtml(nodePortInfo || '')}" placeholder="端口" style="max-width:120px" required />
              <button type="submit" class="f3-btn f3-btn-sm">设置端口</button>
            </form>
          </div>
          <form id="f3-node-probe-form" class="f3-actions" style="margin-top:12px">
            <input class="f3-input" name="host" placeholder="目标主机或域名" style="max-width:200px" required />
            <input class="f3-input" name="port" type="number" min="1" max="65535" value="443" style="max-width:100px" required />
            <button type="button" class="f3-btn f3-btn-sm" data-action="tcp-test">TCP 测试</button>
            <button type="button" class="f3-btn f3-btn-sm" data-action="reachability-test">可达性探测</button>
            <button type="button" class="f3-btn f3-btn-sm" data-action="lookup-host">归属地查询</button>
          </form>
          ${testOutput ? `<div class="f3-summary-bar f3-mono" style="margin-top:10px"><span>${escapeHtml(testOutput)}</span></div>` : ''}
        </div>

        <form class="f3-card" id="f3-node-relay-form">
          <h3 class="f3-card-title">中转 Relay 配置与副本创建</h3>
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">中转服务器地址 (relay_server)</label>
              <input class="f3-input" name="relay_server" placeholder="例如 relay.example.com" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">中转端口 (relay_port)</label>
              <input class="f3-input" name="relay_port" type="number" min="1" max="65535" placeholder="例如 443" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">副本名称后缀（可选）</label>
              <input class="f3-input" name="name_suffix" placeholder="例如 -relay" />
            </div>
          </div>
          <div id="f3-relay-err"></div>
          <div class="f3-actions">
            <button type="submit" class="f3-btn f3-btn-primary">保存中转配置</button>
            <button type="button" class="f3-btn" data-action="clone-relay">复制生成中转节点</button>
          </div>
        </form>

        <form class="f3-card" id="f3-node-clash-form">
          <h3 class="f3-card-title">Clash 配置与路由映射</h3>
          <div class="f3-subtitle" style="margin-bottom:8px">
            当前路由类型：${escapeHtml(routeMapInfo?.node_type || '-')} · 父节点：${escapeHtml(routeMapInfo?.parent_node_id || 0)} · 目标节点：${escapeHtml(routeMapInfo?.target_node_id || 0)}
          </div>
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">落地出站标签 (landing_outbound)</label>
              <input class="f3-input" name="landing_outbound" placeholder="例如 direct 或 out-hk" />
            </div>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">Clash 配置 JSON (clash_config)</label>
            <textarea class="f3-textarea f3-mono" name="clash_config">${escapeHtml(typeof n.clash_config === 'string' ? n.clash_config : JSON.stringify(n.clash_config || {}, null, 2))}</textarea>
          </div>
          <div class="f3-actions">
            <button type="submit" class="f3-btn f3-btn-primary">保存 Clash 配置</button>
            <button type="button" class="f3-btn" data-action="save-route-map">保存路由图</button>
          </div>
        </form>

        <div class="f3-card">
          <h3 class="f3-card-title">入站向导（域名校验 / TLS / 传输 / 批量管理）</h3>
          <div class="f3-actions" style="margin-bottom:12px">
            <button type="button" class="f3-btn" data-action="gen-reality">生成 REALITY 密钥对</button>
            <button type="button" class="f3-btn" data-action="query-free-ports">查询空闲端口</button>
            <button type="button" class="f3-btn" data-action="xray-recovery">触发 Xray 恢复</button>
            <button type="button" class="f3-btn" data-action="remote-routing-reload">重载远程路由</button>
          </div>
          ${realityKeys ? `
            <div class="f3-summary-bar f3-mono">
              <span>PublicKey: ${escapeHtml(realityKeys.public_key)}</span>
              <span>PrivateKey: ${escapeHtml(realityKeys.private_key)}</span>
            </div>
          ` : ''}
          ${freePorts.length > 0 ? `
            <div class="f3-summary-bar f3-mono">
              <span>推荐空闲端口：${freePorts.map((p) => escapeHtml(p)).join(', ')}</span>
            </div>
          ` : ''}
          ${nginxDomains.length > 0 ? `
            <div class="f3-summary-bar">
              <span>Nginx 域名：${nginxDomains.map((d) => escapeHtml(d)).join(', ')}</span>
            </div>
          ` : ''}

          <div class="f3-form-grid" style="margin-bottom:12px">
            <form id="f3-wizard-domain-form" class="f3-actions">
              <input class="f3-input" name="domains" placeholder="域名（多个用逗号分隔）" style="max-width:240px" required />
              <button type="button" class="f3-btn f3-btn-sm" data-wizard="validate-domain">校验格式</button>
              <button type="button" class="f3-btn f3-btn-sm" data-wizard="check-domain">检测连通</button>
              <button type="button" class="f3-btn f3-btn-sm" data-wizard="check-server-domains">查证书</button>
              <button type="button" class="f3-btn f3-btn-sm" data-wizard="self-signed-sni">生成自签 SNI</button>
            </form>
            <form id="f3-wizard-email-form" class="f3-actions">
              <input class="f3-input" name="email" placeholder="入站用户邮箱" style="max-width:200px" required />
              <button type="submit" class="f3-btn f3-btn-sm">保存邮箱</button>
            </form>
          </div>

          <form id="f3-wizard-transport-form" class="f3-actions" style="margin-bottom:12px">
            <select class="f3-select" name="type" style="max-width:120px">
              <option value="tcp">tcp</option>
              <option value="ws">ws</option>
              <option value="grpc">grpc</option>
              <option value="xhttp">xhttp</option>
            </select>
            <input class="f3-input" name="appearance" placeholder="外观 appearance" style="max-width:140px" />
            <input class="f3-input" name="padding" placeholder="填充 padding" style="max-width:140px" />
            <input class="f3-input" name="decryption" placeholder="decryption" style="max-width:140px" />
            <input class="f3-input" name="encryption" placeholder="encryption" style="max-width:140px" />
            <button type="submit" class="f3-btn f3-btn-sm">保存传输配置</button>
          </form>

          <form id="f3-wizard-server-form" class="f3-actions" style="margin-bottom:12px">
            <input class="f3-input" name="name" placeholder="服务器名称" style="max-width:150px" />
            <input class="f3-input" name="domain" placeholder="服务器域名" style="max-width:170px" />
            <input class="f3-input" name="traffic_limit" type="number" placeholder="流量上限" style="max-width:120px" />
            <input class="f3-input" name="traffic_reset_day" type="number" min="1" max="31" placeholder="重置日" style="max-width:90px" />
            <button type="submit" class="f3-btn f3-btn-sm">更新向导服务器</button>
          </form>

          <form id="f3-wizard-inbound-manage-form" class="f3-actions" style="margin-bottom:12px">
            <select class="f3-select" name="action" style="max-width:120px">
              <option value="create">新建入站</option>
              <option value="update">更新入站</option>
              <option value="delete">删除入站</option>
            </select>
            <input class="f3-input" name="tag" placeholder="入站 Tag" style="max-width:160px" required />
            <input class="f3-input" name="node_name" placeholder="关联节点名" style="max-width:160px" />
            <button type="submit" class="f3-btn f3-btn-sm">执行入站管理</button>
          </form>

          ${inboundPorts.length === 0
            ? '<div class="f3-empty" style="padding:18px">暂无已配置入站端口</div>'
            : `<div class="f3-table-wrap">
                <table class="f3-table">
                  <thead><tr><th>ID</th><th>Tag</th><th>协议</th><th>端口</th></tr></thead>
                  <tbody>
                    ${inboundPorts.map((ib) => {
                      const row = formatInboundPortRow(ib);
                      return `
                        <tr>
                          <td>${escapeHtml(row.id)}</td>
                          <td class="f3-mono">${escapeHtml(row.tag)}</td>
                          <td>${escapeHtml(row.protocol)}</td>
                          <td class="f3-mono">${escapeHtml(row.port)}</td>
                        </tr>
                      `;
                    }).join('')}
                  </tbody>
                </table>
              </div>`}
        </div>
      </div>
    `;

    container.querySelector('[data-action="back"]')?.addEventListener('click', () => ctx.onBack?.());
    container.querySelector('[data-action="refresh"]')?.addEventListener('click', () => {
      currentNode = null;
      loadDetail();
    });

    container.querySelector('[data-action="toggle-state"]')?.addEventListener('click', async () => {
      try {
        await client.call(NODE_DETAIL_OPS.TOGGLE_NODE_STATE, {}, { scope: 'user', p: [n.id], q: { id: String(n.id) } });
        currentNode = { ...currentNode, enabled: !currentNode.enabled };
        showToast(currentNode.enabled ? '已启用' : '已停用');
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="fetch-uri"]')?.addEventListener('click', async () => {
      try {
        const res = await client.call(NODE_DETAIL_OPS.GET_NODE_URI, null, { scope: 'user', p: [n.id], q: { id: String(n.id) } });
        nodeUriText = res.data?.uri || '';
        showToast('已获取节点链接');
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="admin-rename"]')?.addEventListener('click', async () => {
      const next = prompt('请输入新的节点名称', n.node_name);
      if (!next || !next.trim()) return;
      try {
        await client.call(NODE_DETAIL_OPS.ADMIN_RENAME_NODE, { id: Number(n.id), node_name: next.trim() }, { scope: 'admin' });
        currentNode = { ...currentNode, node_name: next.trim() };
        showToast('节点名称已更新');
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="exit-action"]')?.addEventListener('click', async () => {
      try {
        await client.call(NODE_DETAIL_OPS.ADMIN_NODE_EXIT_ACTION, { node_id: Number(n.id) }, { scope: 'admin', p: [n.id] });
        showToast('已执行节点出口动作');
      } catch (err) {
        handleRpcError(err);
      }
    });

    const baseForm = container.querySelector('#f3-node-base-form');
    baseForm?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const btn = baseForm.querySelector('button[type="submit"]');
      const errBox = container.querySelector('#f3-base-err');
      errBox.innerHTML = '';
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        const fd = new FormData(baseForm);
        const payload = {
          node_name: String(fd.get('node_name') || '').trim(),
          protocol: String(fd.get('protocol') || '').trim(),
          tag: String(fd.get('tag') || '').trim(),
          raw_url: String(fd.get('raw_url') || ''),
          enabled: baseForm.querySelector('[name="enabled"]').checked,
          hidden: baseForm.querySelector('[name="hidden"]').checked,
        };
        await client.call(NODE_DETAIL_OPS.UPDATE_NODE, payload, { scope: 'user', p: [n.id], q: { id: String(n.id) } });
        currentNode = { ...currentNode, ...payload };
        showToast('已保存');
        draw();
      } catch (err) {
        const msg = handleRpcError(err);
        errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
      } finally {
        btn.disabled = false;
        btn.textContent = '保存基础配置';
      }
    });

    container.querySelector('#f3-node-server-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(e.currentTarget);
      try {
        await client.call(
          NODE_DETAIL_OPS.UPDATE_NODE_SERVER,
          { server: String(fd.get('server') || '').trim() },
          { scope: 'user', p: [n.id], q: { id: String(n.id) } },
        );
        showToast('原始服务器地址已更新');
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('#f3-node-port-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(e.currentTarget);
      const port = Number(fd.get('port') || 0);
      try {
        await client.call(NODE_DETAIL_OPS.ADMIN_SET_NODE_PORT, { node_id: Number(n.id), port }, { scope: 'admin' });
        nodePortInfo = port;
        showToast(`端口已设置为 ${port}`);
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });

    const probeForm = container.querySelector('#f3-node-probe-form');
    container.querySelector('[data-action="tcp-test"]')?.addEventListener('click', async () => {
      const fd = new FormData(probeForm);
      const host = String(fd.get('host') || '').trim();
      const port = Number(fd.get('port') || 443);
      try {
        const res = await client.call(NODE_DETAIL_OPS.CHECK_NODE_TCP, { host, port, timeout: 3000, protocol: n.protocol }, { scope: 'user' });
        testOutput = `TCP 测试 ${host}:${port} -> ${res.data?.ok ? '连通' : '失败'} (${res.data?.latency_ms ?? 0} ms)`;
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="reachability-test"]')?.addEventListener('click', async () => {
      const fd = new FormData(probeForm);
      const host = String(fd.get('host') || '').trim();
      const port = Number(fd.get('port') || 443);
      try {
        const res = await client.call(NODE_DETAIL_OPS.PROBE_REACHABILITY, { host, port, timeout: 3000, protocol: n.protocol }, { scope: 'user' });
        testOutput = `可达性探测 ${host}:${port} -> ${res.data?.reachable ? '可达' : '不可达'} (${res.data?.latency_ms ?? 0} ms)`;
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="lookup-host"]')?.addEventListener('click', async () => {
      const fd = new FormData(probeForm);
      const hostname = String(fd.get('host') || '').trim();
      if (!hostname) return showToast('请先填写主机名', false);
      try {
        const res = await client.call(NODE_DETAIL_OPS.LOOKUP_HOSTNAME, null, { scope: 'user', q: { hostname } });
        testOutput = `归属地查询 ${hostname} -> 国家: ${res.data?.country || '-'} 地区: ${res.data?.region || '-'}`;
        draw();
      } catch (err) {
        handleRpcError(err);
      }
    });

    const relayForm = container.querySelector('#f3-node-relay-form');
    relayForm?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const btn = relayForm.querySelector('button[type="submit"]');
      const errBox = container.querySelector('#f3-relay-err');
      errBox.innerHTML = '';
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        const fd = new FormData(relayForm);
        const payload = buildRelayPayload(fd.get('relay_server'), fd.get('relay_port'));
        await client.call(NODE_DETAIL_OPS.UPDATE_RELAY, payload, { scope: 'user', p: [n.id], q: { id: String(n.id) } });
        showToast('已保存');
      } catch (err) {
        const msg = handleRpcError(err);
        errBox.innerHTML = `<div class="f3-inline-error">${escapeHtml(msg)}</div>`;
      } finally {
        btn.disabled = false;
        btn.textContent = '保存中转配置';
      }
    });

    container.querySelector('[data-action="clone-relay"]')?.addEventListener('click', async () => {
      const fd = new FormData(relayForm);
      const payload = {
        ...buildRelayPayload(fd.get('relay_server'), fd.get('relay_port')),
        name_suffix: String(fd.get('name_suffix') || '').trim(),
      };
      try {
        await client.call(NODE_DETAIL_OPS.CREATE_RELAY_NODE, payload, { scope: 'user', p: [n.id], q: { id: String(n.id) } });
        showToast('已复制生成中转节点');
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('#f3-node-clash-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(e.currentTarget);
      try {
        const payload = buildClashConfigPayload(fd.get('clash_config'), fd.get('landing_outbound'));
        await client.call(NODE_DETAIL_OPS.UPDATE_CLASH_CONFIG, payload, { scope: 'user', p: [n.id], q: { id: String(n.id) } });
        showToast('Clash 配置已保存');
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="save-route-map"]')?.addEventListener('click', async () => {
      try {
        await client.call(NODE_DETAIL_OPS.UPDATE_ROUTE_MAP, routeMapInfo || {}, { scope: 'user', p: [n.id], q: { node_id: String(n.id) } });
        showToast('路由图已保存');
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="gen-reality"]')?.addEventListener('click', async (e) => {
      const btn = e.currentTarget;
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        const res = await client.call(NODE_DETAIL_OPS.GEN_REALITY_KEYPAIR, {}, { scope: 'admin' });
        realityKeys = res.data;
        showToast('已生成 REALITY 密钥对');
        draw();
      } catch (err) {
        handleRpcError(err);
      } finally {
        btn.disabled = false;
        btn.textContent = '生成 REALITY 密钥对';
      }
    });

    container.querySelector('[data-action="query-free-ports"]')?.addEventListener('click', async (e) => {
      const btn = e.currentTarget;
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        const res = await client.call(
          NODE_DETAIL_OPS.SERVER_FREE_PORTS,
          null,
          { scope: 'admin', p: [srvId], q: { count: '8' } },
        );
        freePorts = res.data?.ports || [];
        showToast('已获取空闲端口');
        draw();
      } catch (err) {
        handleRpcError(err);
      } finally {
        btn.disabled = false;
        btn.textContent = '查询空闲端口';
      }
    });

    container.querySelector('[data-action="xray-recovery"]')?.addEventListener('click', async () => {
      try {
        await client.call(NODE_DETAIL_OPS.WIZARD_XRAY_RECOVERY, {}, { scope: 'admin', p: [srvId], q: { server_id: String(srvId) } });
        showToast('已触发 Xray 恢复');
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('[data-action="remote-routing-reload"]')?.addEventListener('click', async () => {
      try {
        await client.call(
          NODE_DETAIL_OPS.ADMIN_REMOTE_ROUTING,
          { service: 'xray', action: 'reload' },
          { scope: 'admin', p: [srvId], q: { server_id: String(srvId) } },
        );
        showToast('已下发远程路由重载');
      } catch (err) {
        handleRpcError(err);
      }
    });

    const domainForm = container.querySelector('#f3-wizard-domain-form');
    container.querySelectorAll('[data-wizard]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const kind = btn.getAttribute('data-wizard');
        const rawDomains = domainForm?.querySelector('[name="domains"]')?.value || '';
        const list = parseDomainList(rawDomains);
        const first = list[0] || '';
        if (!first) return showToast('请填写至少一个域名', false);
        try {
          if (kind === 'validate-domain') {
            const res = await client.call(NODE_DETAIL_OPS.WIZARD_VALIDATE_DOMAIN, { domain: first }, { scope: 'admin' });
            showToast(res.data?.valid ? `域名 ${first} 校验通过` : '域名校验未通过', Boolean(res.data?.valid));
          } else if (kind === 'check-domain') {
            const res = await client.call(NODE_DETAIL_OPS.WIZARD_CHECK_DOMAIN, { domain: first }, { scope: 'admin' });
            showToast(res.data?.reachable ? `域名 ${first} 可达` : `域名 ${first} 不可达`, Boolean(res.data?.reachable));
          } else if (kind === 'check-server-domains') {
            const res = await client.call(
              NODE_DETAIL_OPS.WIZARD_CHECK_SERVER_DOMAINS,
              buildWizardDomainCheckPayload(srvId, list),
              { scope: 'admin' },
            );
            showToast(`已完成 ${(res.data?.results || []).length} 个域名证书检测`);
          } else if (kind === 'self-signed-sni') {
            await client.call(NODE_DETAIL_OPS.WIZARD_SELF_SIGNED_SNI, { server_id: srvId, domain: first }, { scope: 'admin' });
            showToast(`已为 ${first} 生成自签证书 SNI`);
          }
        } catch (err) {
          handleRpcError(err);
        }
      });
    });

    container.querySelector('#f3-wizard-email-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(e.currentTarget);
      try {
        await client.call(
          NODE_DETAIL_OPS.WIZARD_USER_EMAIL,
          { username: n.username, email: String(fd.get('email') || '').trim() },
          { scope: 'admin' },
        );
        showToast('入站用户邮箱已保存');
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('#f3-wizard-transport-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(e.currentTarget);
      try {
        await client.call(
          NODE_DETAIL_OPS.WIZARD_TRANSPORT_CONFIG,
          {
            type: String(fd.get('type') || 'tcp'),
            appearance: String(fd.get('appearance') || '').trim(),
            padding: String(fd.get('padding') || '').trim(),
            decryption: String(fd.get('decryption') || '').trim(),
            encryption: String(fd.get('encryption') || '').trim(),
          },
          { scope: 'admin' },
        );
        showToast('传输层配置已保存');
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('#f3-wizard-server-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(e.currentTarget);
      try {
        await client.call(
          NODE_DETAIL_OPS.WIZARD_UPDATE_SERVER,
          {
            id: srvId,
            name: String(fd.get('name') || '').trim(),
            domain: String(fd.get('domain') || '').trim(),
            traffic_limit: Number(fd.get('traffic_limit') || 0),
            traffic_reset_day: Number(fd.get('traffic_reset_day') || 1),
          },
          { scope: 'admin' },
        );
        showToast('向导服务器配置已更新');
      } catch (err) {
        handleRpcError(err);
      }
    });

    container.querySelector('#f3-wizard-inbound-manage-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(e.currentTarget);
      try {
        await client.call(
          NODE_DETAIL_OPS.ADMIN_MANAGE_INBOUND,
          {
            action: String(fd.get('action') || 'create'),
            tag: String(fd.get('tag') || '').trim(),
            node_name: String(fd.get('node_name') || '').trim(),
            inbound: {},
          },
          { scope: 'admin', p: [srvId], q: { server_id: String(srvId) } },
        );
        showToast('入站管理指令已提交');
        loadDetail();
      } catch (err) {
        handleRpcError(err);
      }
    });
  }

  loadDetail();
}

export const Page = { title: '节点详情', render };
