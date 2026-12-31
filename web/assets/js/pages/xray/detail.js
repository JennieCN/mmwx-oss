/**
 * MMWX OSS 控制台 - Xray 服务器高级运维与详情子视图
 */

import {
  escapeHtml,
  showToast,
  handleRpcError,
  parseJsonStrict,
  buildRoutingRuleActionPayload,
  buildServerDnsPayload,
  buildServerStealModePayload,
  buildServerSitePayload,
  formatUnlockStatusBadge,
} from './helpers.js';

export function openServerDetailModal(srv, { client, ops, onUpdated }) {
  if (typeof document === 'undefined' || !srv || !client || !ops) return null;

  const backdrop = document.createElement('div');
  backdrop.className = 'f3-modal-backdrop';
  backdrop.innerHTML = `
    <div class="f3-modal" style="max-width:880px;width:94vw;max-height:90vh;overflow-y:auto">
      <div class="f3-modal-header">
        <h3 class="f3-modal-title">服务器高级运维：${escapeHtml(srv.name)} (#${escapeHtml(srv.id)})</h3>
        <button type="button" class="f3-btn f3-btn-sm" data-close>关闭</button>
      </div>
      <div class="f3-tabs" id="f3-srv-detail-tabs">
        <button type="button" class="f3-tab is-active" data-dtab="guard">状态与探测</button>
        <button type="button" class="f3-tab" data-dtab="config">配置与同步</button>
        <button type="button" class="f3-tab" data-dtab="routing">路由与出站</button>
        <button type="button" class="f3-tab" data-dtab="sites">站点与 Steal</button>
        <button type="button" class="f3-tab" data-dtab="tokens">凭据与监控</button>
      </div>
      <div id="f3-srv-detail-body">
        <div class="f3-skeleton"><div class="f3-skeleton-bar"></div><div class="f3-skeleton-bar"></div></div>
      </div>
    </div>
  `;
  document.body.appendChild(backdrop);

  const close = () => backdrop.remove();
  backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', close));

  const bodyEl = backdrop.querySelector('#f3-srv-detail-body');
  let activeTab = 'guard';
  const srvQ = { server_id: String(srv.id), id: String(srv.id) };

  const state = {
    unlocksData: null,
    wgData: null,
    routesData: null,
    nicsData: null,
    configData: null,
    snapshotsData: null,
    pairData: null,
    monitorPlan: null,
    sitesList: [],
    routingRules: null,
  };

  async function loadTabData(tab) {
    if (tab === 'guard' && !state.unlocksData) {
      const [uRes, wRes, rRes, nRes] = await Promise.all([
        client.call(ops.UNLOCKS_GUARD, null, { scope: 'admin', q: srvQ }).catch(() => ({ data: {} })),
        client.call(ops.WG_TRANSIT_STATUS, null, { scope: 'admin', q: srvQ }).catch(() => ({ data: {} })),
        client.call(ops.RETURN_ROUTES, null, { scope: 'admin', q: srvQ }).catch(() => ({ data: {} })),
        client.call(ops.REMOTE_NICS, null, { scope: 'admin', q: srvQ }).catch(() => ({ data: {} })),
      ]);
      state.unlocksData = uRes.data || {};
      state.wgData = wRes.data || {};
      state.routesData = rRes.data || {};
      state.nicsData = nRes.data || {};
    } else if (tab === 'config' && !state.configData) {
      const [cRes, sRes] = await Promise.all([
        client.call(ops.GET_CONFIG, null, { scope: 'admin', p: [srv.id], q: srvQ }).catch(() => ({ data: {} })),
        client.call(ops.DETAIL_SNAPSHOTS, null, { scope: 'admin', q: srvQ }).catch(() => ({ data: {} })),
      ]);
      state.configData = cRes.data || {};
      state.snapshotsData = sRes.data || {};
      state.routingRules = state.configData?.config?.routing?.rules || [];
    } else if (tab === 'routing' && state.routingRules === null) {
      const cRes = await client.call(ops.GET_CONFIG, null, { scope: 'admin', p: [srv.id], q: srvQ }).catch(() => ({ data: {} }));
      state.configData = cRes.data || {};
      state.routingRules = state.configData?.config?.routing?.rules || [];
    } else if (tab === 'tokens' && !state.pairData) {
      const [pRes, mRes] = await Promise.all([
        client.call(ops.PAIR_TOKEN, null, { scope: 'admin', q: srvQ }).catch(() => ({ data: {} })),
        client.call(ops.MONITOR_PLAN, null, { scope: 'admin', q: srvQ }).catch(() => ({ data: {} })),
      ]);
      state.pairData = pRes.data || {};
      state.monitorPlan = mRes.data || {};
    }
  }

  function renderGuardTab() {
    const unlocks = state.unlocksData?.unlocks || [];
    const guard = state.unlocksData?.daily_guard || {};
    const wgDevices = state.wgData?.devices || [];
    const routes = state.routesData?.routes || [];
    const nics = state.nicsData?.nics || [];

    return `
      <div class="f3-card">
        <div class="f3-toolbar" style="margin-bottom:8px">
          <h4 class="f3-card-title" style="margin:0;border:none;padding:0">每日流量守卫与流媒体解锁</h4>
          <button type="button" class="f3-btn f3-btn-sm" data-act="reload-nics">刷新网卡 (NICs)</button>
        </div>
        <div class="f3-summary-bar">
          <span>每日守卫：<strong>${guard.enabled ? '已启用' : '未启用'}</strong></span>
          <span>阈值：<strong>${escapeHtml(guard.limit_percent ?? '-')}%</strong></span>
          <span>状态：<strong>${escapeHtml(guard.state || '-')}</strong></span>
          <span>WG 中转：<strong>${state.wgData?.enabled ? `已启用 (${wgDevices.length} 设备)` : '未启用'}</strong></span>
        </div>
        ${unlocks.length === 0
          ? '<div class="f3-empty" style="padding:14px">暂无流媒体解锁记录</div>'
          : `<div class="f3-table-wrap" style="margin-bottom:12px">
              <table class="f3-table">
                <thead><tr><th>服务</th><th>状态</th><th>地区</th><th>详情</th><th>检测时间</th></tr></thead>
                <tbody>
                  ${unlocks.map((u) => {
                    const b = formatUnlockStatusBadge(u.status);
                    return `<tr>
                      <td>${escapeHtml(u.service)}</td>
                      <td><span class="${b.cls}">${escapeHtml(b.text)}</span></td>
                      <td>${escapeHtml(u.region || '-')}</td>
                      <td>${escapeHtml(u.detail || '-')}</td>
                      <td class="f3-mono">${escapeHtml(u.tested_at || '-')}</td>
                    </tr>`;
                  }).join('')}
                </tbody>
              </table>
            </div>`}
      </div>

      <div class="f3-card">
        <h4 class="f3-card-title">回程路由探测</h4>
        ${routes.length === 0
          ? '<div class="f3-empty" style="padding:14px">暂无回程路由数据</div>'
          : `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>运营商</th><th>地区</th><th>线路类型</th><th>入口 IP</th><th>ASN</th><th>说明</th></tr></thead>
                <tbody>
                  ${routes.map((r) => `<tr>
                    <td>${escapeHtml(r.carrier)}</td>
                    <td>${escapeHtml(r.region || '-')}</td>
                    <td>${escapeHtml(r.route_type || '-')}</td>
                    <td class="f3-mono">${escapeHtml(r.entry_ip || '-')}</td>
                    <td class="f3-mono">${escapeHtml(r.entry_asn || '-')}</td>
                    <td>${escapeHtml(r.reason || '-')}</td>
                  </tr>`).join('')}
                </tbody>
              </table>
            </div>`}
      </div>

      <div class="f3-card">
        <h4 class="f3-card-title">网卡与 WG 设备</h4>
        <div class="f3-subtitle" style="margin-bottom:8px">网卡列表：${escapeHtml(JSON.stringify(nics))}</div>
        ${wgDevices.length > 0
          ? `<div class="f3-table-wrap">
              <table class="f3-table">
                <thead><tr><th>ID</th><th>入站 Tag</th><th>IPv4 CIDR</th><th>IPv6 CIDR</th><th>公钥</th></tr></thead>
                <tbody>
                  ${wgDevices.map((d) => `<tr>
                    <td>${escapeHtml(d.id)}</td>
                    <td class="f3-mono">${escapeHtml(d.inbound_tag)}</td>
                    <td class="f3-mono">${escapeHtml(d.ipv4_cidr || '-')}</td>
                    <td class="f3-mono">${escapeHtml(d.ipv6_cidr || '-')}</td>
                    <td class="f3-mono">${escapeHtml(d.server_public_key || '-')}</td>
                  </tr>`).join('')}
                </tbody>
              </table>
            </div>`
          : '<div class="f3-empty" style="padding:10px">暂无 WireGuard 设备</div>'}
      </div>
    `;
  }

  function renderConfigTab() {
    const cfg = state.configData?.config || {};
    const hash = state.configData?.hash || '';
    const snaps = state.snapshotsData?.snapshots || [];
    return `
      <div class="f3-card">
        <div class="f3-toolbar" style="margin-bottom:8px">
          <h4 class="f3-card-title" style="margin:0;border:none;padding:0">Xray 配置（Hash: ${escapeHtml(hash || '无')}）</h4>
          <div class="f3-actions">
            <button type="button" class="f3-btn f3-btn-sm" data-act="sync-xray">同步 Xray 配置</button>
            <button type="button" class="f3-btn f3-btn-sm" data-act="repair-nginx">修复 Nginx 配置</button>
          </div>
        </div>
        <div class="f3-form-group">
          <textarea class="f3-textarea" id="f3-det-cfg-json" style="min-height:200px">${escapeHtml(JSON.stringify(cfg, null, 2))}</textarea>
        </div>
        <div id="f3-det-cfg-msg"></div>
        <div class="f3-actions">
          <button type="button" class="f3-btn" data-act="test-cfg">校验配置</button>
          <button type="button" class="f3-btn f3-btn-primary" data-act="save-cfg">保存配置</button>
        </div>
      </div>

      <div class="f3-card">
        <h4 class="f3-card-title">配置快照历史与恢复</h4>
        ${snaps.length === 0
          ? '<div class="f3-empty" style="padding:12px">暂无快照记录</div>'
          : `<div class="f3-table-wrap" style="margin-bottom:12px">
              <table class="f3-table">
                <thead><tr><th>ID</th><th>Hash</th><th>来源</th><th>状态</th><th>时间</th></tr></thead>
                <tbody>
                  ${snaps.map((s) => `<tr>
                    <td>${escapeHtml(s.id)}</td>
                    <td class="f3-mono">${escapeHtml((s.config_hash || '').slice(0, 12))}</td>
                    <td>${escapeHtml(s.source || '-')}</td>
                    <td>${escapeHtml(s.status || '-')}</td>
                    <td class="f3-mono">${escapeHtml(s.created_at || '-')}</td>
                  </tr>`).join('')}
                </tbody>
              </table>
            </div>`}
        <form id="f3-det-restore-form" class="f3-form-grid">
          <div class="f3-form-group">
            <label class="f3-label">恢复任务标题</label>
            <input class="f3-input" name="title" placeholder="例如：回滚至稳定快照" />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">恢复项 JSON (children)</label>
            <input class="f3-input" name="children" value="[]" />
          </div>
          <div class="f3-actions">
            <button type="submit" class="f3-btn f3-btn-danger">执行配置恢复</button>
          </div>
        </form>
      </div>
    `;
  }

  function renderRoutingTab() {
    const rules = Array.isArray(state.routingRules) ? state.routingRules : [];
    return `
      <div class="f3-card">
        <h4 class="f3-card-title">服务器路由规则（当前 ${rules.length} 条）</h4>
        ${rules.length === 0
          ? '<div class="f3-empty" style="padding:10px">暂无路由规则</div>'
          : `<div class="f3-table-wrap" style="margin-bottom:12px">
              <table class="f3-table">
                <thead><tr><th>序号</th><th>规则摘要</th><th>操作</th></tr></thead>
                <tbody>
                  ${rules.map((r, idx) => `<tr>
                    <td>${idx}</td>
                    <td class="f3-mono">${escapeHtml(JSON.stringify(r))}</td>
                    <td><button type="button" class="f3-btn f3-btn-sm f3-btn-danger" data-del-rule="${idx}">移除</button></td>
                  </tr>`).join('')}
                </tbody>
              </table>
            </div>`}
        <form id="f3-det-add-rule-form">
          <div class="f3-form-group">
            <label class="f3-label">新增路由规则 JSON</label>
            <textarea class="f3-textarea" name="rule" style="min-height:80px">{"type":"field","outboundTag":"direct","domain":["geosite:cn"]}</textarea>
          </div>
          <button type="submit" class="f3-btn f3-btn-primary">添加路由规则</button>
        </form>
      </div>

      <div class="f3-card">
        <h4 class="f3-card-title">Xray DNS 与运行模式</h4>
        <form id="f3-det-dns-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">Xray 模式</label>
              <input class="f3-input" name="mode" value="${escapeHtml(srv.xray_mode || 'standard')}" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">Freedom 策略</label>
              <input class="f3-input" name="freedom_strategy" value="AsIs" />
            </div>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">DNS JSON</label>
            <textarea class="f3-textarea" name="dns" style="min-height:70px">{"servers":["1.1.1.1","8.8.8.8"]}</textarea>
          </div>
          <button type="submit" class="f3-btn f3-btn-primary">保存 DNS 与模式</button>
        </form>
      </div>

      <div class="f3-card">
        <h4 class="f3-card-title">自定义规则 / 出站项 / 清理对象</h4>
        <form id="f3-det-custom-rule-form" style="margin-bottom:14px">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">自定义规则动作 (action)</label>
              <input class="f3-input" name="action" value="set" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">标记 Tag (marktag)</label>
              <input class="f3-input" name="marktag" placeholder="custom-1" />
            </div>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">规则列表 JSON (rules)</label>
            <input class="f3-input" name="rules" value="[]" />
          </div>
          <button type="submit" class="f3-btn">保存自定义规则</button>
        </form>

        <form id="f3-det-outbound-form" style="margin-bottom:14px">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">出站 Tag</label>
              <input class="f3-input" name="tag" placeholder="outbound-tag" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">IP 版本</label>
              <select class="f3-select" name="ip_version">
                <option value="v4">IPv4</option>
                <option value="v6">IPv6</option>
                <option value="dual">双栈</option>
              </select>
            </div>
            <div class="f3-form-group">
              <label class="f3-label">名称 (v4)</label>
              <input class="f3-input" name="name" placeholder="名称" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">名称 (v6)</label>
              <input class="f3-input" name="name_v6" placeholder="IPv6 名称" />
            </div>
          </div>
          <div class="f3-form-group">
            <label class="f3-label">出站项 JSON (items)</label>
            <input class="f3-input" name="items" value="[]" />
          </div>
          <button type="submit" class="f3-btn">更新出站项</button>
        </form>

        <form id="f3-det-remove-obj-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">待移除入站 (inbounds JSON)</label>
              <input class="f3-input" name="inbounds" value="[]" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">待移除转发 (forwards JSON)</label>
              <input class="f3-input" name="forwards" value="[]" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">待移除隧道 (tunnels JSON)</label>
              <input class="f3-input" name="tunnels" value="[]" />
            </div>
          </div>
          <button type="submit" class="f3-btn f3-btn-danger">清理选定对象</button>
        </form>
      </div>
    `;
  }

  function renderSitesTab() {
    return `
      <div class="f3-card">
        <h4 class="f3-card-title">Steal 模式与 Reality 目标配置</h4>
        <form id="f3-det-steal-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">Steal 模式</label>
              <input class="f3-input" name="steal_mode" value="${escapeHtml(srv.steal_mode || '')}" placeholder="例如 reality / caddy" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">站点类型 (site_type)</label>
              <input class="f3-input" name="site_type" value="${escapeHtml(srv.site_type || '')}" placeholder="static / proxy" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">站点值 (site_value)</label>
              <input class="f3-input" name="site_value" value="${escapeHtml(srv.site_value || '')}" placeholder="目标地址或目录" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">Reality 目标 (reality_dest)</label>
              <input class="f3-input" name="reality_dest" placeholder="例如 www.microsoft.com:443" />
            </div>
          </div>
          <button type="submit" class="f3-btn f3-btn-primary">保存 Steal 模式</button>
        </form>
      </div>

      <div class="f3-card">
        <h4 class="f3-card-title">服务器站点管理</h4>
        <form id="f3-det-site-form">
          <div class="f3-form-grid">
            <div class="f3-form-group">
              <label class="f3-label">站点域名</label>
              <input class="f3-input" name="domain" placeholder="example.com" required />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">站点类型</label>
              <input class="f3-input" name="site_type" value="proxy" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">站点目标值</label>
              <input class="f3-input" name="site_value" placeholder="http://127.0.0.1:8080" />
            </div>
            <div class="f3-form-group">
              <label class="f3-label">入口模式 (entry_mode)</label>
              <input class="f3-input" name="entry_mode" value="nginx" />
            </div>
          </div>
          <div class="f3-actions">
            <button type="submit" class="f3-btn f3-btn-primary">添加站点</button>
            <button type="button" class="f3-btn" data-act="apply-site">应用站点配置</button>
          </div>
        </form>
        ${state.sitesList.length > 0
          ? `<div class="f3-table-wrap" style="margin-top:12px">
              <table class="f3-table">
                <thead><tr><th>域名</th><th>类型</th><th>目标值</th><th>入口模式</th><th>操作</th></tr></thead>
                <tbody>
                  ${state.sitesList.map((st) => `<tr>
                    <td class="f3-mono">${escapeHtml(st.domain)}</td>
                    <td>${escapeHtml(st.site_type || '-')}</td>
                    <td class="f3-mono">${escapeHtml(st.site_value || '-')}</td>
                    <td>${escapeHtml(st.entry_mode || '-')}</td>
                    <td><button type="button" class="f3-btn f3-btn-sm f3-btn-danger" data-del-site="${escapeHtml(st.domain)}">删除</button></td>
                  </tr>`).join('')}
                </tbody>
              </table>
            </div>`
          : ''}
      </div>
    `;
  }

  function renderTokensTab() {
    const pair = state.pairData || {};
    const plan = state.monitorPlan || {};
    const isMonitorOnly = Boolean(srv.monitor_only);
    return `
      <div class="f3-card">
        <h4 class="f3-card-title">配对凭据与服务器令牌</h4>
        <div class="f3-form-grid">
          <div class="f3-form-group">
            <label class="f3-label">服务器 Token</label>
            <input class="f3-input f3-mono" readonly value="${escapeHtml(pair.token || '')}" />
          </div>
          <div class="f3-form-group">
            <label class="f3-label">Agent Token</label>
            <input class="f3-input f3-mono" readonly value="${escapeHtml(pair.agent_token || '')}" />
          </div>
        </div>
        <div class="f3-form-group">
          <label class="f3-label">主控公钥 (master_public_key)</label>
          <input class="f3-input f3-mono" readonly value="${escapeHtml(pair.master_public_key || '')}" />
        </div>
        <button type="button" class="f3-btn f3-btn-danger" data-act="reset-srv-token">重置服务器令牌</button>
      </div>

      <div class="f3-card">
        <h4 class="f3-card-title">仅监控模式 (Monitor Only)</h4>
        <div class="f3-summary-bar">
          <span>当前模式：<strong>${isMonitorOnly ? '仅监控' : '标准托管'}</strong></span>
          <span>受影响节点数：<strong>${escapeHtml(plan.affected_nodes ?? 0)}</strong></span>
          <span>可转换：<strong>${plan.can_convert ? '是' : '否'}</strong></span>
        </div>
        <button type="button" class="f3-btn ${isMonitorOnly ? '' : 'f3-btn-primary'}" data-act="toggle-monitor">
          ${isMonitorOnly ? '关闭仅监控模式' : '切换为仅监控模式'}
        </button>
      </div>
    `;
  }

  function bindTabEvents() {
    bodyEl.querySelector('[data-act="reload-nics"]')?.addEventListener('click', async () => {
      try {
        const res = await client.call(ops.SERVER_NICS, null, { scope: 'admin', q: srvQ });
        state.nicsData = res.data || {};
        showToast('已刷新网卡信息');
        drawBody();
      } catch (err) {
        handleRpcError(err);
      }
    });

    bodyEl.querySelector('[data-act="test-cfg"]')?.addEventListener('click', async () => {
      try {
        const parsed = parseJsonStrict(bodyEl.querySelector('#f3-det-cfg-json')?.value, 'Xray 配置');
        const res = await client.call(ops.TEST_CONFIG, { server_id: srv.id, config: parsed }, { scope: 'admin' });
        const box = bodyEl.querySelector('#f3-det-cfg-msg');
        if (box) {
          box.innerHTML = `<div class="f3-badge f3-badge-ok" style="margin-bottom:8px">校验通过 (valid: ${Boolean(res.data?.valid)})</div>`;
        }
        showToast('配置校验通过');
      } catch (err) {
        handleRpcError(err);
      }
    });

    bodyEl.querySelector('[data-act="save-cfg"]')?.addEventListener('click', async () => {
      try {
        const parsed = parseJsonStrict(bodyEl.querySelector('#f3-det-cfg-json')?.value, 'Xray 配置');
        const res = await client.call(
          ops.SAVE_CONFIG,
          { server_id: srv.id, config: parsed, base_hash: state.configData?.hash || '' },
          { scope: 'admin' },
        );
        state.configData = { ...state.configData, config: parsed, hash: res.data?.hash || '' };
        state.snapshotsData = null;
        showToast('配置已保存');
        drawBody();
      } catch (err) {
        handleRpcError(err);
      }
    });

    bodyEl.querySelector('[data-act="sync-xray"]')?.addEventListener('click', async () => {
      if (!confirm(`确定向「${srv.name}」发送 Xray 配置同步指令？`)) return;
      try {
        await client.call(ops.SYNC_XRAY, { server_id: srv.id }, { scope: 'admin', q: srvQ });
        showToast('已触发 Xray 配置同步');
      } catch (err) {
        handleRpcError(err);
      }
    });

    bodyEl.querySelector('[data-act="repair-nginx"]')?.addEventListener('click', async () => {
      if (!confirm(`确定修复「${srv.name}」的 Nginx 配置？`)) return;
      try {
        await client.call(ops.REPAIR_NGINX, { server_id: srv.id }, { scope: 'admin', q: srvQ });
        showToast('已触发 Nginx 配置修复');
      } catch (err) {
        handleRpcError(err);
      }
    });

    bodyEl.querySelector('#f3-det-restore-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      if (!confirm(`确定恢复「${srv.name}」的服务器配置？`)) return;
      try {
        const fd = new FormData(e.target);
        const children = parseJsonStrict(fd.get('children'), '恢复项');
        await client.call(
          ops.RESTORE_CONFIG,
          { server_id: srv.id, title: String(fd.get('title') || '').trim(), children },
          { scope: 'admin' },
        );
        showToast('已提交配置恢复');
      } catch (err) {
        handleRpcError(err);
      }
    });

    bodyEl.querySelectorAll('[data-del-rule]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const index = Number(btn.getAttribute('data-del-rule'));
        try {
          const payload = buildRoutingRuleActionPayload({ serverId: srv.id, action: 'delete', index });
          const res = await client.call(ops.MANAGE_ROUTING_RULES, payload, { scope: 'admin' });
          state.routingRules = res.data?.rules || [];
          showToast('已移除路由规则');
          drawBody();
        } catch (err) {
          handleRpcError(err);
        }
      });
    });

    bodyEl.querySelector('#f3-det-add-rule-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        const fd = new FormData(e.target);
        const payload = buildRoutingRuleActionPayload({ serverId: srv.id, action: 'add', rule: fd.get('rule') });
        const res = await client.call(ops.MANAGE_ROUTING_RULES, payload, { scope: 'admin' });
        state.routingRules = res.data?.rules || [];
        showToast('已添加路由规则');
        drawBody();
      } catch (err) {
        handleRpcError(err);
      }
    });

    bodyEl.querySelector('#f3-det-dns-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        const fd = new FormData(e.target);
        const payload = buildServerDnsPayload({
          serverId: srv.id,
          mode: fd.get('mode'),
          dns: fd.get('dns'),
          freedomStrategy: fd.get('freedom_strategy'),
        });
        await client.call(ops.UPDATE_DNS, payload, { scope: 'admin' });
        showToast('已更新 DNS 与模式');
      } catch (err) {
        handleRpcError(err);
      }
    });

    bodyEl.querySelector('#f3-det-custom-rule-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        const fd = new FormData(e.target);
        const rules = parseJsonStrict(fd.get('rules'), '自定义规则');
        await client.call(
          ops.MANAGE_CUSTOM_RULES,
          {
            server_id: srv.id,
            action: String(fd.get('action') || 'set').trim(),
            marktag: String(fd.get('marktag') || '').trim(),
            rules,
          },
          { scope: 'admin' },
        );
        showToast('已保存自定义规则');
      } catch (err) {
        handleRpcError(err);
      }
    });

    bodyEl.querySelector('#f3-det-outbound-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        const fd = new FormData(e.target);
        const items = parseJsonStrict(fd.get('items'), '出站项');
        await client.call(
          ops.UPDATE_OUTBOUND_ITEMS,
          {
            server_id: srv.id,
            tag: String(fd.get('tag') || '').trim(),
            ip_version: String(fd.get('ip_version') || 'v4'),
            name: String(fd.get('name') || '').trim(),
            name_v6: String(fd.get('name_v6') || '').trim(),
            items,
          },
          { scope: 'admin' },
        );
        showToast('已更新出站项');
      } catch (err) {
        handleRpcError(err);
      }
    });

    bodyEl.querySelector('#f3-det-remove-obj-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      if (!confirm('确定清理所选服务器对象？')) return;
      try {
        const fd = new FormData(e.target);
        await client.call(
          ops.REMOVE_OBJECTS,
          {
            id: srv.id,
            inbounds: parseJsonStrict(fd.get('inbounds'), 'inbounds'),
            forwards: parseJsonStrict(fd.get('forwards'), 'forwards'),
            tunnels: parseJsonStrict(fd.get('tunnels'), 'tunnels'),
          },
          { scope: 'admin' },
        );
        showToast('已执行对象清理');
      } catch (err) {
        handleRpcError(err);
      }
    });

    bodyEl.querySelector('#f3-det-steal-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        const fd = new FormData(e.target);
        const payload = buildServerStealModePayload({
          serverId: srv.id,
          stealMode: fd.get('steal_mode'),
          siteType: fd.get('site_type'),
          siteValue: fd.get('site_value'),
          realityDest: fd.get('reality_dest'),
        });
        await client.call(ops.UPDATE_STEAL_MODE, payload, { scope: 'admin' });
        showToast('已保存 Steal 模式');
        if (onUpdated) onUpdated();
      } catch (err) {
        handleRpcError(err);
      }
    });

    bodyEl.querySelector('#f3-det-site-form')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        const fd = new FormData(e.target);
        const payload = buildServerSitePayload({
          serverId: srv.id,
          domain: fd.get('domain'),
          siteType: fd.get('site_type'),
          siteValue: fd.get('site_value'),
          entryMode: fd.get('entry_mode'),
        });
        const res = await client.call(ops.ADD_SITE, payload, { scope: 'admin' });
        state.sitesList = res.data?.sites || [];
        showToast('已添加站点');
        drawBody();
      } catch (err) {
        handleRpcError(err);
      }
    });

    bodyEl.querySelector('[data-act="apply-site"]')?.addEventListener('click', async () => {
      const form = bodyEl.querySelector('#f3-det-site-form');
      if (!form) return;
      try {
        const fd = new FormData(form);
        const payload = buildServerSitePayload({
          serverId: srv.id,
          siteType: fd.get('site_type'),
          siteValue: fd.get('site_value'),
          entryMode: fd.get('entry_mode'),
          ok: true,
        });
        await client.call(ops.APPLY_SITE, payload, { scope: 'admin' });
        showToast('已应用站点配置');
      } catch (err) {
        handleRpcError(err);
      }
    });

    bodyEl.querySelectorAll('[data-del-site]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const domain = btn.getAttribute('data-del-site');
        if (!confirm(`确定删除站点「${domain}」？`)) return;
        try {
          await client.call(ops.DELETE_SITE, { server_id: srv.id, domain }, { scope: 'admin' });
          state.sitesList = state.sitesList.filter((s) => s.domain !== domain);
          showToast('已删除站点');
          drawBody();
        } catch (err) {
          handleRpcError(err);
        }
      });
    });

    bodyEl.querySelector('[data-act="reset-srv-token"]')?.addEventListener('click', async () => {
      if (!confirm(`确定重置「${srv.name}」的服务器令牌？旧令牌将失效。`)) return;
      try {
        const res = await client.call(ops.RESET_SERVER_TOKEN, { id: srv.id }, { scope: 'admin' });
        state.pairData = { ...state.pairData, token: res.data?.token || '' };
        showToast('服务器令牌已重置');
        drawBody();
      } catch (err) {
        handleRpcError(err);
      }
    });

    bodyEl.querySelector('[data-act="toggle-monitor"]')?.addEventListener('click', async () => {
      const next = !srv.monitor_only;
      if (!confirm(`确定${next ? '切换为仅监控模式' : '关闭仅监控模式'}？`)) return;
      try {
        await client.call(ops.TOGGLE_MONITOR_ONLY, { id: srv.id, monitor_only: next }, { scope: 'admin' });
        srv.monitor_only = next;
        showToast(next ? '已切换为仅监控模式' : '已关闭仅监控模式');
        drawBody();
        if (onUpdated) onUpdated();
      } catch (err) {
        handleRpcError(err);
      }
    });
  }

  let drawSeq = 0;

  async function drawBody() {
    const seq = ++drawSeq;
    const tab = activeTab;
    bodyEl.innerHTML = '<div class="f3-skeleton"><div class="f3-skeleton-bar"></div><div class="f3-skeleton-bar"></div></div>';
    await loadTabData(tab);
    if (seq !== drawSeq) return;
    if (tab === 'guard') bodyEl.innerHTML = renderGuardTab();
    else if (tab === 'config') bodyEl.innerHTML = renderConfigTab();
    else if (tab === 'routing') bodyEl.innerHTML = renderRoutingTab();
    else if (tab === 'sites') bodyEl.innerHTML = renderSitesTab();
    else bodyEl.innerHTML = renderTokensTab();
    bindTabEvents();
  }

  backdrop.querySelectorAll('[data-dtab]').forEach((btn) => {
    btn.addEventListener('click', () => {
      backdrop.querySelectorAll('[data-dtab]').forEach((b) => b.classList.remove('is-active'));
      btn.classList.add('is-active');
      activeTab = btn.getAttribute('data-dtab');
      drawBody();
    });
  });

  drawBody();
  return backdrop;
}
