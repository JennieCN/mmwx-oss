// dashboard/index.js —— 管理端概览页（master-status 与只读指标聚合）（F5）
//
// 已接 op：
//   d0b9457c5c3abee9 admin-license-usage     (服务器/节点/用户总数)
//   f77d3daba209f03d admin-traffic-overview  (全局流量统计)
//   60714435d2954a69 update-check            (版本信息)
//   7cca98762df7607a backup-database-status  (数据库状态)
//   743263cc80e4744a master-cert-status      (主控证书状态)
//   134e1d71011eb2d2 master-url              (主控/订阅地址)
//   5ff027958dad90c5 external-https          (外部 HTTPS 开关)
//   8fecb49039d10a00 require-encryption      (强制加密开关)
//   890d2b627575e902 silent-mode             (静默模式开关)
//   1d13e2fef713ef21 geoip-status            (GeoIP 状态)
//   56902d2eb08b45d4 ddns-status             (DDNS 状态)
//   28d6d37f9eb3e458 admin-active-users      (活跃用户列表)
//
// 未接同域只读/扩展 op（留待后续迭代）：
//   49622c4eb2df888f, d0b1b4ab10a3f7a1, 03b81ac7f6ef6d23, 375b1839c97b790f,
//   39b6dc29b0e71be7, 3a1873ac470977b5, 4ea57993050010d1, 68fe1566533374c0,
//   6e2932329c3ec02d, 79817c79a124f7bb, b3213cfcb0ddf3c5, 8d2555c4a19495ee

import { dataTable, emptyState, errorState, escapeHtml, formatBytes, skeleton, toast } from '../../ui.js';

const OPS = {
  LICENSE_USAGE: 'd0b9457c5c3abee9',
  TRAFFIC_OVERVIEW: 'f77d3daba209f03d',
  UPDATE_CHECK: '60714435d2954a69',
  DB_STATUS: '7cca98762df7607a',
  CERT_STATUS: '743263cc80e4744a',
  MASTER_URL: '134e1d71011eb2d2',
  EXTERNAL_HTTPS: '5ff027958dad90c5',
  REQUIRE_ENCRYPTION: '8fecb49039d10a00',
  SILENT_MODE: '890d2b627575e902',
  GEOIP_STATUS: '1d13e2fef713ef21',
  DDNS_STATUS: '56902d2eb08b45d4',
  ACTIVE_USERS: '28d6d37f9eb3e458',
};

async function safeCall(client, op) {
  try {
    const res = await client.call(op, null, { scope: 'admin' });
    return { ok: true, data: res?.data || {} };
  } catch (err) {
    if (err && err.httpStatus === 401) throw err;
    return { ok: false, error: err };
  }
}

export async function render(container, ctx) {
  const { client, navigate } = ctx;
  container.innerHTML = '';
  container.appendChild(skeleton(4));

  try {
    const [
      usageRes,
      trafficRes,
      updateRes,
      dbRes,
      certRes,
      urlRes,
      httpsRes,
      encRes,
      silentRes,
      geoRes,
      ddnsRes,
      activeUsersRes,
    ] = await Promise.all([
      safeCall(client, OPS.LICENSE_USAGE),
      safeCall(client, OPS.TRAFFIC_OVERVIEW),
      safeCall(client, OPS.UPDATE_CHECK),
      safeCall(client, OPS.DB_STATUS),
      safeCall(client, OPS.CERT_STATUS),
      safeCall(client, OPS.MASTER_URL),
      safeCall(client, OPS.EXTERNAL_HTTPS),
      safeCall(client, OPS.REQUIRE_ENCRYPTION),
      safeCall(client, OPS.SILENT_MODE),
      safeCall(client, OPS.GEOIP_STATUS),
      safeCall(client, OPS.DDNS_STATUS),
      safeCall(client, OPS.ACTIVE_USERS),
    ]);

    const usage = usageRes.data || {};
    const traffic = trafficRes.data || {};
    const update = updateRes.data || {};
    const db = dbRes.data || {};
    const cert = certRes.data || {};
    const urls = urlRes.data || {};
    const extHttps = Boolean(httpsRes.data?.external_https);
    const reqEnc = Boolean(encRes.data?.require_encryption);
    const silent = Boolean(silentRes.data?.silent_mode);
    const geo = geoRes.data || {};
    const ddns = ddnsRes.data || {};
    const activeUsers = activeUsersRes.data?.items || activeUsersRes.data?.users || [];
    const certs = Array.isArray(cert.certificates) ? cert.certificates : [];

    container.innerHTML = `
      <div class="ui-page-header">
        <div>
          <h2>系统运行概览</h2>
          <p class="ui-page-desc">主控状态、资源统计与安全开关实时聚合</p>
        </div>
        <div style="display:flex;gap:8px;flex-wrap:wrap;">
          <button type="button" class="ui-btn ui-btn-sm" data-action="goto-settings">系统设置</button>
          <button type="button" class="ui-btn ui-btn-sm ui-btn-primary" data-action="refresh">刷新数据</button>
        </div>
      </div>

      <div class="ui-grid ui-grid-4" style="margin-bottom:16px;">
        <div class="ui-stat-card">
          <div class="ui-stat-label">远程服务器</div>
          <div class="ui-stat-value">${Number(usage.servers || 0)}</div>
          <div class="ui-stat-sub">活跃用户：${Array.isArray(activeUsers) ? activeUsers.length : 0}</div>
        </div>
        <div class="ui-stat-card">
          <div class="ui-stat-label">节点总数</div>
          <div class="ui-stat-value">${Number(usage.nodes || 0)}</div>
          <div class="ui-stat-sub">证书记录：${certs.length}</div>
        </div>
        <div class="ui-stat-card">
          <div class="ui-stat-label">注册用户</div>
          <div class="ui-stat-value">${Number(usage.users || 0)}</div>
          <div class="ui-stat-sub">数据库：${escapeHtml(db.driver || 'sqlite3')} (${db.tables_count ?? '-'} 表)</div>
        </div>
        <div class="ui-stat-card">
          <div class="ui-stat-label">累计流量</div>
          <div class="ui-stat-value">${formatBytes(traffic.total_bytes || 0)}</div>
          <div class="ui-stat-sub">↑ ${formatBytes(traffic.total_uplink || 0)} / ↓ ${formatBytes(traffic.total_downlink || 0)}</div>
        </div>
      </div>

      <div class="ui-grid ui-grid-2" style="margin-bottom:16px;">
        <div class="ui-card">
          <div class="ui-card-title">
            <span>主控核心状态</span>
            <span class="ui-badge ${db.ok ? 'ui-badge-success' : 'ui-badge-warning'}">${db.ok ? '运行正常' : '需检查'}</span>
          </div>
          <div class="ui-form-stack" style="gap:8px;font-size:13px;">
            <div><strong>当前版本：</strong>${escapeHtml(update.current_version || 'v0.6.3')} ${update.has_update ? `<span class="ui-badge ui-badge-warning">有更新 ${escapeHtml(update.latest_version || '')}</span>` : '<span class="ui-badge ui-badge-success">已是最新</span>'}</div>
            <div><strong>主控地址：</strong>${escapeHtml(urls.master_url || '未配置')}</div>
            <div><strong>订阅地址：</strong>${escapeHtml(urls.subscription_url || '未配置')}</div>
            <div><strong>GeoIP 状态：</strong>${geo.ready ? '<span class="ui-badge ui-badge-success">就绪</span>' : '<span class="ui-badge ui-badge-warning">未就绪</span>'} (${escapeHtml(geo.family || 'ipv4')})</div>
            <div><strong>DDNS 状态：</strong><span class="ui-badge">${escapeHtml(ddns.status || 'idle')}</span></div>
          </div>
        </div>

        <div class="ui-card">
          <div class="ui-card-title">
            <span>安全与传输策略</span>
            <a href="#/admin/settings" class="ui-btn ui-btn-sm">前往配置</a>
          </div>
          <div class="ui-form-stack" style="gap:10px;font-size:13px;">
            <div style="display:flex;justify-content:space-between;align-items:center;">
              <span>外部 HTTPS</span>
              <span class="ui-badge ${extHttps ? 'ui-badge-success' : ''}">${extHttps ? '已开启' : '未开启'}</span>
            </div>
            <div style="display:flex;justify-content:space-between;align-items:center;">
              <span>强制加密传输</span>
              <span class="ui-badge ${reqEnc ? 'ui-badge-success' : ''}">${reqEnc ? '已开启' : '未开启'}</span>
            </div>
            <div style="display:flex;justify-content:space-between;align-items:center;">
              <span>静默模式</span>
              <span class="ui-badge ${silent ? 'ui-badge-warning' : ''}">${silent ? '已开启' : '已关闭'}</span>
            </div>
            <div style="display:flex;justify-content:space-between;align-items:center;">
              <span>主控证书状态</span>
              <span class="ui-badge ui-badge-primary">${escapeHtml(cert.status || 'ok')}</span>
            </div>
          </div>
        </div>
      </div>

      <div class="ui-card">
        <div class="ui-card-title">
          <span>活跃用户（近 30 天）</span>
          <span class="ui-badge">${Array.isArray(activeUsers) ? activeUsers.length : 0}</span>
        </div>
        <div data-role="active-users-table"></div>
      </div>
    `;

    const tableMount = container.querySelector('[data-role="active-users-table"]');
    if (!Array.isArray(activeUsers) || activeUsers.length === 0) {
      tableMount.appendChild(emptyState('暂无数据'));
    } else {
      tableMount.appendChild(
        dataTable({
          columns: [
            { key: 'username', label: '用户名' },
            {
              key: 'role',
              label: '角色',
              render: (v) => `<span class="ui-badge ${v === 'admin' ? 'ui-badge-primary' : ''}">${v === 'admin' ? '管理员' : '普通用户'}</span>`,
            },
            {
              key: 'is_active',
              label: '状态',
              render: (v) => `<span class="ui-badge ${v ? 'ui-badge-success' : 'ui-badge-danger'}">${v ? '启用' : '禁用'}</span>`,
            },
          ],
          rows: activeUsers.slice(0, 15),
        }),
      );
    }

    container.querySelector('[data-action="goto-settings"]')?.addEventListener('click', () => {
      navigate('#/admin/settings');
    });
    container.querySelector('[data-action="refresh"]')?.addEventListener('click', () => {
      toast('正在刷新概览…', 'info', 1200);
      ctx.refresh();
    });
  } catch (err) {
    if (err && err.httpStatus === 401) throw err;
    container.innerHTML = '';
    container.appendChild(errorState(err?.message || '概览数据加载失败', () => ctx.refresh()));
  }
}
