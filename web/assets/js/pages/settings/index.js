// settings/index.js —— 系统设置页（多 Tab 分区 + 日志 Tab 并入）（F5）
//
// 已接核心设置与日志 op（28 个）：
//   常规/品牌：47fd41b2c6932bde / edf13ec4fc980305 (branding)
//             134e1d71011eb2d2 / 0286224930af2b52 (master-url / subscription-url)
//             2a0e2ceb4808aa92 / bad7a725df80ea8b (default-theme)
//             ed3d3efadc94014c / bdf9573c8d84db16 (short-link-enabled)
//             214ba9687f121b29 / 8396e301da00840f (update-cdn-enabled)
//   安全/访问：5ff027958dad90c5 / 30cbcdf39e2e7870 (external-https)
//             8fecb49039d10a00 / 0675681e1d9164a8 (require-encryption)
//             890d2b627575e902 / c0f2a1094de704cb (silent-mode)
//             69b1c17cb76b2b26 / 02e7277fdfc64e55 / bba220683158926a (security-bans)
//             86370649f9a86360 / 4102c0faed84dfd3 (login-locks)
//   通知/备份：a45956f12348fcae / 65a0c05f7eee4ce7 (notify-config)
//             2ae8907176036fd3 / 39a34973690b022f (auto-backup-config)
//   网络/探测：41d0e2e7372eadd3 / 5db7e726f6350e68 (forward-settings)
//             04d5adbb99d68658 / d4b47609fbfc0fd8 (system-intervals)
//             29aaa289635eb91c / 4609ae7f35b02953 / ae98a07bba7014cb (probe-disguise & task)
//             d1a9aabf4db99337 / 74bd7c485e538bcf (license-settings)
//   系统日志：21fa70cb45003930 / bc5915383a07ed7d (agent-log-enabled)
//             50a2e3c46172e7dd / 7910be08f5d03b83 (admin-log-files)
//             73067872622e0cbb (admin-logs-system)
//             63e0fca1a282c077 (admin-security-events)
//
// 未接 system-settings / logs 长尾 op（留待按需扩展）：
//   wallpaper/opacity/meow_font/license_badge_display (2a210940fdc5951c, d2da52ff6986f558,
//   31ea573129102a91, 393ea85eb806011e, b4c8a3163da1f675 及对应写 op)；
//   nginx-security (9181389ca5bc7c9c/c805d60fe0ee7426)；reality-domain-share (a438f7826ba0a585/8b8ed0a09263c11a)；
//   node-multiplier-prefix (1e3e0271db010440/ca7d4cdf409011cb)；auto-limit-default-rules (00af8853980f07b3/00f217bee7e901ac)；
//   tg-bot-invites (2ca3ca7d8496f8c3/1d9d918780b0dbbf)；db-migration (4998ebc3a4685077/8348105d7adc23c9)；
//   agent-logs/task-runs/whitelist 长尾 (69b05a7b8e357225, b0ad01d8bb726ee7, 8fb8d5b575bd7b8a, 731c972d30ee76ee,
//   f21d6f1fd0fcb7d7, b40111d952888ce8) 及 system_settings_longtail.go 中通用 sys_setting_* / sys_toggle_* 占位 op。

import { dataTable, emptyState, errorState, escapeHtml, formField, skeleton, toast } from '../../ui.js';

export const SETTING_TABS = [
  { id: 'general', label: '站点与品牌' },
  { id: 'security', label: '安全与封禁' },
  { id: 'notify', label: '通知与备份' },
  { id: 'network', label: '网络与探测' },
  { id: 'logs', label: '系统日志' },
];

export const SETTING_KEY_TAB_MAP = {
  site_title: 'general',
  brand_title: 'general',
  master_url: 'general',
  subscription_url: 'general',
  default_theme: 'general',
  enable_short_link: 'general',
  update_cdn_enabled: 'general',
  external_https: 'security',
  require_encryption: 'security',
  silent_mode: 'security',
  security_bans: 'security',
  login_locks: 'security',
  notify_daily_traffic_template: 'notify',
  notify_server_ip_change: 'notify',
  auto_backup_enabled: 'notify',
  hide_exit_nodes: 'network',
  system_intervals: 'network',
  probe_disguise: 'network',
  license_key: 'network',
  agent_log_enabled: 'logs',
  admin_log_files: 'logs',
  admin_logs_system: 'logs',
  admin_security_events: 'logs',
};

export function resolveSettingTab(key) {
  return SETTING_KEY_TAB_MAP[String(key || '').trim()] || 'general';
}

export function selectTabId(tabId, tabs = SETTING_TABS) {
  return tabs.some((t) => t.id === tabId) ? tabId : tabs[0].id;
}

const OPS = {
  GET_BRANDING: '47fd41b2c6932bde',
  SAVE_BRANDING: 'edf13ec4fc980305',
  GET_MASTER_URL: '134e1d71011eb2d2',
  SAVE_MASTER_URL: '0286224930af2b52',
  GET_THEME: '2a0e2ceb4808aa92',
  SAVE_THEME: 'bad7a725df80ea8b',
  GET_SHORT_LINK: 'ed3d3efadc94014c',
  SAVE_SHORT_LINK: 'bdf9573c8d84db16',
  GET_CDN: '214ba9687f121b29',
  SAVE_CDN: '8396e301da00840f',

  GET_HTTPS: '5ff027958dad90c5',
  SAVE_HTTPS: '30cbcdf39e2e7870',
  GET_ENCRYPTION: '8fecb49039d10a00',
  SAVE_ENCRYPTION: '0675681e1d9164a8',
  GET_SILENT: '890d2b627575e902',
  SAVE_SILENT: 'c0f2a1094de704cb',
  LIST_BANS: '69b1c17cb76b2b26',
  CREATE_BAN: '02e7277fdfc64e55',
  DELETE_BAN: 'bba220683158926a',
  LIST_LOCKS: '86370649f9a86360',
  DELETE_LOCK: '4102c0faed84dfd3',

  GET_NOTIFY: 'a45956f12348fcae',
  SAVE_NOTIFY: '65a0c05f7eee4ce7',
  GET_BACKUP: '2ae8907176036fd3',
  SAVE_BACKUP: '39a34973690b022f',

  GET_FORWARD_SETTINGS: '41d0e2e7372eadd3',
  SAVE_FORWARD_SETTINGS: '5db7e726f6350e68',
  GET_INTERVALS: '04d5adbb99d68658',
  SAVE_INTERVALS: 'd4b47609fbfc0fd8',
  GET_PROBE_DISGUISE: '29aaa289635eb91c',
  SAVE_PROBE_DISGUISE: '4609ae7f35b02953',
  RUN_PROBE_TASK: 'ae98a07bba7014cb',
  GET_LICENSE: 'd1a9aabf4db99337',
  SAVE_LICENSE: '74bd7c485e538bcf',

  GET_AGENT_LOG: '21fa70cb45003930',
  SAVE_AGENT_LOG: 'bc5915383a07ed7d',
  LIST_LOG_FILES: '50a2e3c46172e7dd',
  CLEAR_LOG_FILES: '7910be08f5d03b83',
  LIST_SYSTEM_LOGS: '73067872622e0cbb',
  LIST_SECURITY_EVENTS: '63e0fca1a282c077',
};

function makeInput(type, name, value = '', placeholder = '') {
  const el = document.createElement('input');
  el.type = type;
  el.name = name;
  el.className = 'ui-input';
  el.value = value ?? '';
  if (placeholder) el.placeholder = placeholder;
  return el;
}

function makeCheckbox(name, labelText, checked = false) {
  const label = document.createElement('label');
  label.className = 'ui-checkbox-row';
  const input = document.createElement('input');
  input.type = 'checkbox';
  input.name = name;
  input.checked = Boolean(checked);
  const span = document.createElement('span');
  span.textContent = labelText;
  label.append(input, span);
  return { wrapper: label, input };
}

async function callSaveBatch(btn, runFn, okMsg = '设置已保存') {
  const prev = btn ? btn.textContent : '';
  if (btn) {
    btn.disabled = true;
    btn.textContent = '处理中…';
  }
  try {
    await runFn();
    toast(okMsg, 'success');
  } catch (err) {
    if (err && err.httpStatus === 401 && typeof window !== 'undefined' && typeof window.__mmwxShowLogin === 'function') {
      window.__mmwxShowLogin();
      return;
    }
    toast(err?.message || '保存失败', 'error');
  } finally {
    if (btn && btn.isConnected) {
      btn.disabled = false;
      btn.textContent = prev;
    }
  }
}

async function callSave(client, op, payload, btn, okMsg = '设置已保存') {
  return callSaveBatch(btn, () => client.call(op, payload, { scope: 'admin' }), okMsg);
}

async function renderGeneralTab(panel, client) {
  const [brandRes, urlRes, themeRes, shortRes, cdnRes] = await Promise.all([
    client.call(OPS.GET_BRANDING, null, { scope: 'admin' }),
    client.call(OPS.GET_MASTER_URL, null, { scope: 'admin' }),
    client.call(OPS.GET_THEME, null, { scope: 'admin' }),
    client.call(OPS.GET_SHORT_LINK, null, { scope: 'admin' }),
    client.call(OPS.GET_CDN, null, { scope: 'admin' }),
  ]);

  const brand = brandRes.data || {};
  const urls = urlRes.data || {};
  const theme = themeRes.data || {};
  const shortCfg = shortRes.data || {};
  const cdnCfg = cdnRes.data || {};

  panel.innerHTML = '';

  // 卡片 1：站点品牌
  const brandCard = document.createElement('form');
  brandCard.className = 'ui-card ui-form-stack';
  brandCard.innerHTML = '<div class="ui-card-title"><span>站点与品牌</span></div>';
  const siteTitleInput = makeInput('text', 'site_title', brand.site_title || '', '例如：MMWX OSS 控制台');
  const brandTitleInput = makeInput('text', 'brand_title', brand.brand_title || '', '侧栏展示名称');
  const siteDescInput = makeInput('text', 'site_description', brand.site_description || '', '站点简介');
  const themeSelect = document.createElement('select');
  themeSelect.className = 'ui-select';
  themeSelect.innerHTML = `
    <option value="default">默认深色 (default)</option>
    <option value="slate">石板灰 (slate)</option>
    <option value="light">浅色模式 (light)</option>
  `;
  themeSelect.value = theme.default_theme || theme.theme || 'default';

  const brandBtn = document.createElement('button');
  brandBtn.type = 'submit';
  brandBtn.className = 'ui-btn ui-btn-primary';
  brandBtn.textContent = '保存站点设置';

  brandCard.append(
    formField('站点标题 (site_title)', siteTitleInput),
    formField('品牌名称 (brand_title)', brandTitleInput),
    formField('站点描述 (site_description)', siteDescInput),
    formField('默认主题 (default_theme)', themeSelect),
    brandBtn,
  );

  brandCard.addEventListener('submit', async (e) => {
    e.preventDefault();
    await callSaveBatch(
      brandBtn,
      async () => {
        await client.call(
          OPS.SAVE_BRANDING,
          {
            site_title: siteTitleInput.value.trim(),
            brand_title: brandTitleInput.value.trim(),
            site_description: siteDescInput.value.trim(),
            logo_url: brand.logo_url || '',
            icon_url: brand.icon_url || '',
          },
          { scope: 'admin' },
        );
        await client.call(OPS.SAVE_THEME, { default_theme: themeSelect.value, theme: themeSelect.value }, { scope: 'admin' });
      },
      '站点与品牌设置已保存',
    );
  });

  // 卡片 2：主控地址与通用开关
  const urlCard = document.createElement('form');
  urlCard.className = 'ui-card ui-form-stack';
  urlCard.innerHTML = '<div class="ui-card-title"><span>主控地址与功能开关</span></div>';
  const masterUrlInput = makeInput('text', 'master_url', urls.master_url || '', 'https://panel.example.com');
  const subUrlInput = makeInput('text', 'subscription_url', urls.subscription_url || '', 'https://sub.example.com');
  const shortCheck = makeCheckbox('enable_short_link', '启用短链订阅 (enable_short_link)', shortCfg.enable_short_link);
  const cdnCheck = makeCheckbox('update_cdn_enabled', '启用更新 CDN 加速 (update_cdn_enabled)', cdnCfg.enabled);

  const urlBtn = document.createElement('button');
  urlBtn.type = 'submit';
  urlBtn.className = 'ui-btn ui-btn-primary';
  urlBtn.textContent = '保存地址与开关';

  urlCard.append(
    formField('主控地址 (master_url)', masterUrlInput),
    formField('订阅基础地址 (subscription_url)', subUrlInput),
    shortCheck.wrapper,
    cdnCheck.wrapper,
    urlBtn,
  );

  urlCard.addEventListener('submit', async (e) => {
    e.preventDefault();
    await callSaveBatch(
      urlBtn,
      async () => {
        await client.call(
          OPS.SAVE_MASTER_URL,
          {
            master_url: masterUrlInput.value.trim(),
            subscription_url: subUrlInput.value.trim(),
          },
          { scope: 'admin' },
        );
        await Promise.all([
          client.call(OPS.SAVE_SHORT_LINK, { enable_short_link: shortCheck.input.checked }, { scope: 'admin' }),
          client.call(OPS.SAVE_CDN, { enabled: cdnCheck.input.checked }, { scope: 'admin' }),
        ]);
      },
      '主控地址与开关已保存',
    );
  });

  const grid = document.createElement('div');
  grid.className = 'ui-grid ui-grid-2';
  grid.append(brandCard, urlCard);
  panel.appendChild(grid);
}

async function renderSecurityTab(panel, client, reloadTab) {
  const [httpsRes, encRes, silentRes, bansRes, locksRes] = await Promise.all([
    client.call(OPS.GET_HTTPS, null, { scope: 'admin' }),
    client.call(OPS.GET_ENCRYPTION, null, { scope: 'admin' }),
    client.call(OPS.GET_SILENT, null, { scope: 'admin' }),
    client.call(OPS.LIST_BANS, null, { scope: 'admin' }),
    client.call(OPS.LIST_LOCKS, null, { scope: 'admin' }),
  ]);

  panel.innerHTML = '';
  const policyCard = document.createElement('form');
  policyCard.className = 'ui-card ui-form-stack';
  policyCard.style.marginBottom = '16px';
  policyCard.innerHTML = '<div class="ui-card-title"><span>安全策略开关</span></div>';

  const httpsCheck = makeCheckbox('external_https', '启用外部 HTTPS (external_https)', httpsRes.data?.external_https);
  const encCheck = makeCheckbox('require_encryption', '强制加密传输 (require_encryption)', encRes.data?.require_encryption);
  const silentCheck = makeCheckbox('silent_mode', '启用静默模式 (silent_mode)', silentRes.data?.silent_mode);
  const saveBtn = document.createElement('button');
  saveBtn.type = 'submit';
  saveBtn.className = 'ui-btn ui-btn-primary';
  saveBtn.style.alignSelf = 'flex-start';
  saveBtn.textContent = '保存安全策略';

  policyCard.append(httpsCheck.wrapper, encCheck.wrapper, silentCheck.wrapper, saveBtn);
  policyCard.addEventListener('submit', async (e) => {
    e.preventDefault();
    await callSaveBatch(
      saveBtn,
      async () => {
        await client.call(OPS.SAVE_HTTPS, { external_https: httpsCheck.input.checked }, { scope: 'admin' });
        await Promise.all([
          client.call(OPS.SAVE_ENCRYPTION, { require_encryption: encCheck.input.checked }, { scope: 'admin' }),
          client.call(OPS.SAVE_SILENT, { silent_mode: silentCheck.input.checked }, { scope: 'admin' }),
        ]);
      },
      '安全策略已保存',
    );
  });

  // IP 封禁卡片
  const bansCard = document.createElement('div');
  bansCard.className = 'ui-card';
  bansCard.style.marginBottom = '16px';
  bansCard.innerHTML = `
    <div class="ui-card-title">
      <span>IP 封禁列表</span>
      <form data-role="ban-form" style="display:flex;gap:8px;flex-wrap:wrap;">
        <input type="text" name="ip" class="ui-input" style="width:180px;" placeholder="输入要封禁的 IP" required>
        <input type="text" name="reason" class="ui-input" style="width:160px;" placeholder="原因（可选）">
        <button type="submit" class="ui-btn ui-btn-sm ui-btn-danger">封禁 IP</button>
      </form>
    </div>
  `;
  const bans = bansRes.data?.bans || bansRes.data?.items || [];
  bansCard.appendChild(
    dataTable({
      columns: [
        { key: 'ip', label: 'IP 地址' },
        { key: 'reason', label: '原因' },
        { key: 'banned_at', label: '封禁时间', render: (v, r) => escapeHtml(v || r?.created_at || '-') },
      ],
      rows: bans,
      actions: (row) => [
        {
          label: '解封',
          onClick: async () => {
            try {
              await client.call(OPS.DELETE_BAN, null, { scope: 'admin', p: [row.ip], q: { ip: row.ip } });
              toast(`已解封 ${row.ip}`, 'success');
              reloadTab();
            } catch (err) {
              if (err?.httpStatus === 401 && typeof window !== 'undefined' && typeof window.__mmwxShowLogin === 'function') {
                window.__mmwxShowLogin();
                return;
              }
              toast(err?.message || '解封失败', 'error');
            }
          },
        },
      ],
      emptyText: '暂无封禁 IP',
    }),
  );

  bansCard.querySelector('[data-role="ban-form"]')?.addEventListener('submit', async (e) => {
    e.preventDefault();
    const fd = new FormData(e.currentTarget);
    const ip = String(fd.get('ip') || '').trim();
    const reason = String(fd.get('reason') || '').trim();
    if (!ip) return;
    try {
      await client.call(OPS.CREATE_BAN, { ip, reason }, { scope: 'admin' });
      toast(`已封禁 ${ip}`, 'success');
      reloadTab();
    } catch (err) {
      if (err?.httpStatus === 401 && typeof window !== 'undefined' && typeof window.__mmwxShowLogin === 'function') {
        window.__mmwxShowLogin();
        return;
      }
      toast(err?.message || '封禁失败', 'error');
    }
  });

  // 登录锁定卡片
  const locksCard = document.createElement('div');
  locksCard.className = 'ui-card';
  locksCard.innerHTML = '<div class="ui-card-title"><span>登录锁定与异常事件</span></div>';
  const locks = locksRes.data?.events || [];
  locksCard.appendChild(
    dataTable({
      columns: [
        { key: 'at', label: '时间' },
        { key: 'ip', label: 'IP' },
        { key: 'username', label: '用户名' },
        { key: 'kind', label: '类型' },
        { key: 'detail', label: '详情' },
      ],
      rows: locks.slice(0, 30),
      actions: (row) => [
        {
          label: '解锁',
          onClick: async () => {
            const kind = row.username ? 'user' : 'ip';
            const key = row.username || row.ip;
            try {
              await client.call(OPS.DELETE_LOCK, null, { scope: 'admin', p: [kind, key] });
              toast('已解除登录锁定', 'success');
              reloadTab();
            } catch (err) {
              if (err?.httpStatus === 401 && typeof window !== 'undefined' && typeof window.__mmwxShowLogin === 'function') {
                window.__mmwxShowLogin();
                return;
              }
              toast(err?.message || '解锁失败', 'error');
            }
          },
        },
      ],
      emptyText: '暂无登录锁定记录',
    }),
  );

  panel.append(policyCard, bansCard, locksCard);
}

async function renderNotifyTab(panel, client) {
  const [notifyRes, backupRes] = await Promise.all([
    client.call(OPS.GET_NOTIFY, null, { scope: 'admin' }),
    client.call(OPS.GET_BACKUP, null, { scope: 'admin' }),
  ]);

  const notify = notifyRes.data || {};
  const backup = backupRes.data?.config || {};

  panel.innerHTML = '';
  const grid = document.createElement('div');
  grid.className = 'ui-grid ui-grid-2';

  const notifyCard = document.createElement('form');
  notifyCard.className = 'ui-card ui-form-stack';
  notifyCard.innerHTML = '<div class="ui-card-title"><span>告警与通知配置</span></div>';

  const tplArea = document.createElement('textarea');
  tplArea.className = 'ui-textarea';
  tplArea.value = notify.notify_daily_traffic_template || '';
  tplArea.placeholder = '每日流量汇总通知模板…';

  const tolInput = makeInput('number', 'tolerance', notify.notify_server_tolerance_seconds || '60', '秒');
  const ipChangeCheck = makeCheckbox('ip_change', '服务器 IP 变更时发送通知', notify.notify_server_ip_change);
  const saveNotifyBtn = document.createElement('button');
  saveNotifyBtn.type = 'submit';
  saveNotifyBtn.className = 'ui-btn ui-btn-primary';
  saveNotifyBtn.textContent = '保存通知配置';

  notifyCard.append(
    formField('每日流量通知模板', tplArea),
    formField('节点离线容忍时间（秒）', tolInput),
    ipChangeCheck.wrapper,
    saveNotifyBtn,
  );
  notifyCard.addEventListener('submit', async (e) => {
    e.preventDefault();
    await callSave(
      client,
      OPS.SAVE_NOTIFY,
      {
        notify_daily_traffic_template: tplArea.value,
        notify_server_ip_change: ipChangeCheck.input.checked,
        notify_server_tolerance_seconds: tolInput.value || '60',
      },
      saveNotifyBtn,
      '通知配置已保存',
    );
  });

  const backupCard = document.createElement('form');
  backupCard.className = 'ui-card ui-form-stack';
  backupCard.innerHTML = '<div class="ui-card-title"><span>自动备份配置</span></div>';

  const backupEnabled = makeCheckbox('backup_enabled', '启用数据库自动备份', backup.enabled);
  const intervalInput = makeInput('number', 'interval_hours', backup.interval_hours ?? 24, '小时');
  const keepInput = makeInput('number', 'keep_count', backup.keep_count ?? 7, '保留份数');
  const saveBackupBtn = document.createElement('button');
  saveBackupBtn.type = 'submit';
  saveBackupBtn.className = 'ui-btn ui-btn-primary';
  saveBackupBtn.textContent = '保存备份配置';

  backupCard.append(
    backupEnabled.wrapper,
    formField('备份间隔（小时）', intervalInput),
    formField('保留备份份数', keepInput),
    formField('上次运行', `<div class="ui-form-hint">${escapeHtml(backupRes.data?.last_run || '尚未执行')}</div>`),
    saveBackupBtn,
  );
  backupCard.addEventListener('submit', async (e) => {
    e.preventDefault();
    await callSave(
      client,
      OPS.SAVE_BACKUP,
      {
        enabled: backupEnabled.input.checked,
        interval_hours: Number(intervalInput.value || 24),
        keep_count: Number(keepInput.value || 7),
      },
      saveBackupBtn,
      '自动备份配置已保存',
    );
  });

  grid.append(notifyCard, backupCard);
  panel.appendChild(grid);
}

async function renderNetworkTab(panel, client) {
  const [fwdRes, intervalRes, probeRes, licRes] = await Promise.all([
    client.call(OPS.GET_FORWARD_SETTINGS, null, { scope: 'admin' }),
    client.call(OPS.GET_INTERVALS, null, { scope: 'admin' }),
    client.call(OPS.GET_PROBE_DISGUISE, null, { scope: 'admin' }),
    client.call(OPS.GET_LICENSE, null, { scope: 'admin' }),
  ]);

  const fwd = fwdRes.data || {};
  const intervals = intervalRes.data?.intervals || {};
  const probe = probeRes.data?.settings || {};
  const lic = licRes.data || {};

  panel.innerHTML = '';
  const grid = document.createElement('div');
  grid.className = 'ui-grid ui-grid-2';

  const netCard = document.createElement('form');
  netCard.className = 'ui-card ui-form-stack';
  netCard.innerHTML = '<div class="ui-card-title"><span>转发与轮询间隔</span></div>';

  const hideExitCheck = makeCheckbox('hide_exit_nodes', '转发面板隐藏出口节点 (hide_exit_nodes)', fwd.hide_exit_nodes);
  const pollInput = makeInput('number', 'status_poll_seconds', intervals.status_poll_seconds ?? 30, '秒');
  const syncInput = makeInput('number', 'traffic_sync_seconds', intervals.traffic_sync_seconds ?? 60, '秒');
  const licInput = makeInput('text', 'license_key', lic.license_key || '', '开源版无需填写，留空即可');
  const saveNetBtn = document.createElement('button');
  saveNetBtn.type = 'submit';
  saveNetBtn.className = 'ui-btn ui-btn-primary';
  saveNetBtn.textContent = '保存网络与许可设置';

  netCard.append(
    hideExitCheck.wrapper,
    formField('状态轮询间隔（秒）', pollInput),
    formField('流量同步间隔（秒）', syncInput),
    formField('授权码 (license_key)', licInput),
    saveNetBtn,
  );
  netCard.addEventListener('submit', async (e) => {
    e.preventDefault();
    await callSaveBatch(
      saveNetBtn,
      async () => {
        await client.call(OPS.SAVE_FORWARD_SETTINGS, { hide_exit_nodes: hideExitCheck.input.checked }, { scope: 'admin' });
        await Promise.all([
          client.call(
            OPS.SAVE_INTERVALS,
            {
              status_poll_seconds: Number(pollInput.value || 30),
              traffic_sync_seconds: Number(syncInput.value || 60),
            },
            { scope: 'admin' },
          ),
          client.call(OPS.SAVE_LICENSE, { license_key: licInput.value.trim() }, { scope: 'admin' }),
        ]);
      },
      '网络与许可设置已保存',
    );
  });

  const probeCard = document.createElement('form');
  probeCard.className = 'ui-card ui-form-stack';
  probeCard.innerHTML = '<div class="ui-card-title"><span>探测伪装与回程测试</span></div>';

  const disguiseEnabled = makeCheckbox(
    'probe_disguise_enabled',
    '启用探测请求伪装 (probe_disguise_enabled)',
    probe.probe_disguise_enabled,
  );
  const uaInput = makeInput('text', 'probe_disguise_ua', probe.probe_disguise_ua || '', '自定义 User-Agent');

  const btnRow = document.createElement('div');
  btnRow.style.display = 'flex';
  btnRow.style.gap = '8px';
  btnRow.style.flexWrap = 'wrap';

  const saveProbeBtn = document.createElement('button');
  saveProbeBtn.type = 'submit';
  saveProbeBtn.className = 'ui-btn ui-btn-primary';
  saveProbeBtn.textContent = '保存伪装配置';

  const traceBtn = document.createElement('button');
  traceBtn.type = 'button';
  traceBtn.className = 'ui-btn';
  traceBtn.textContent = '触发三网回程测试';
  traceBtn.addEventListener('click', async () => {
    await callSave(client, OPS.RUN_PROBE_TASK, { task: 'backtrace' }, traceBtn, '三网回程测试已开始');
  });

  btnRow.append(saveProbeBtn, traceBtn);
  probeCard.append(disguiseEnabled.wrapper, formField('伪装 User-Agent', uaInput), btnRow);
  probeCard.addEventListener('submit', async (e) => {
    e.preventDefault();
    await callSave(
      client,
      OPS.SAVE_PROBE_DISGUISE,
      {
        probe_disguise_enabled: disguiseEnabled.input.checked,
        probe_disguise_ua: uaInput.value.trim(),
      },
      saveProbeBtn,
      '探测伪装设置已保存',
    );
  });

  grid.append(netCard, probeCard);
  panel.appendChild(grid);
}

async function safeAdminCall(client, op) {
  try {
    const res = await client.call(op, null, { scope: 'admin' });
    return { ok: true, data: res?.data || {} };
  } catch (err) {
    if (err && err.httpStatus === 401) throw err;
    return { ok: false, data: {}, error: err };
  }
}

async function renderLogsTab(panel, client, reloadTab) {
  const [agentLogRes, filesRes, sysLogsRes, secEventsRes] = await Promise.all([
    safeAdminCall(client, OPS.GET_AGENT_LOG),
    safeAdminCall(client, OPS.LIST_LOG_FILES),
    safeAdminCall(client, OPS.LIST_SYSTEM_LOGS),
    safeAdminCall(client, OPS.LIST_SECURITY_EVENTS),
  ]);

  const agentEnabled = Boolean(agentLogRes.data?.agent_log_enabled);
  const taskFiles = filesRes.data?.files || filesRes.data?.items || [];
  const sysLogs = sysLogsRes.data?.items || sysLogsRes.data?.logs || [];
  const secEvents = secEventsRes.data?.events || secEventsRes.data?.items || [];
  const filesErr = filesRes.ok ? '' : (filesRes.error?.message || '任务日志查询失败');

  panel.innerHTML = '';

  const controlCard = document.createElement('div');
  controlCard.className = 'ui-card';
  controlCard.style.marginBottom = '16px';
  controlCard.innerHTML = `
    <div class="ui-card-title">
      <span>日志控制</span>
      <div style="display:flex;gap:8px;flex-wrap:wrap;">
        <button type="button" class="ui-btn ui-btn-sm" data-action="toggle-agent-log">${agentEnabled ? '关闭 Agent 调试日志' : '开启 Agent 调试日志'}</button>
        <button type="button" class="ui-btn ui-btn-sm ui-btn-danger" data-action="clear-task-logs">清空任务日志</button>
      </div>
    </div>
    <p class="ui-page-desc">Agent 调试日志当前状态：<span class="ui-badge ${agentEnabled ? 'ui-badge-success' : ''}">${agentEnabled ? '已开启' : '已关闭'}</span></p>
  `;

  controlCard.querySelector('[data-action="toggle-agent-log"]')?.addEventListener('click', async (e) => {
    await callSave(
      client,
      OPS.SAVE_AGENT_LOG,
      { agent_log_enabled: !agentEnabled },
      e.currentTarget,
      '调试日志开关已更新',
    );
    reloadTab();
  });

  controlCard.querySelector('[data-action="clear-task-logs"]')?.addEventListener('click', async (e) => {
    await callSave(client, OPS.CLEAR_LOG_FILES, null, e.currentTarget, '任务日志已清空');
    reloadTab();
  });

  const taskCard = document.createElement('div');
  taskCard.className = 'ui-card';
  taskCard.style.marginBottom = '16px';
  taskCard.innerHTML = '<div class="ui-card-title"><span>任务运行日志</span></div>';
  if (filesErr) {
    taskCard.appendChild(emptyState(`任务日志暂不可用：${filesErr}`));
  } else {
    taskCard.appendChild(
      dataTable({
        columns: [
          { key: 'id', label: 'ID' },
          { key: 'task_name', label: '任务名称' },
          { key: 'status', label: '状态' },
          { key: 'started_at', label: '开始时间' },
          { key: 'error_message', label: '错误信息' },
        ],
        rows: taskFiles.slice(0, 30),
        emptyText: '暂无日志',
      }),
    );
  }

  const secCard = document.createElement('div');
  secCard.className = 'ui-card';
  secCard.innerHTML = `<div class="ui-card-title"><span>安全事件与系统日志</span><span class="ui-badge">系统 ${sysLogs.length} / 安全 ${secEvents.length}</span></div>`;
  const merged = secEvents.length > 0 ? secEvents : sysLogs;
  if (merged.length === 0) {
    secCard.appendChild(emptyState('暂无安全事件或系统日志'));
  } else {
    secCard.appendChild(
      dataTable({
        columns: [
          { key: 'at', label: '时间' },
          { key: 'kind', label: '类型' },
          { key: 'ip', label: 'IP' },
          { key: 'username', label: '用户' },
          { key: 'detail', label: '详情' },
        ],
        rows: merged.slice(0, 30),
      }),
    );
  }

  panel.append(controlCard, taskCard, secCard);
}

export async function render(container, ctx) {
  const { client } = ctx;
  let activeTab = 'general';

  container.innerHTML = `
    <div class="ui-page-header">
      <div>
        <h2>系统设置</h2>
        <p class="ui-page-desc">站点品牌、安全策略、通知备份、探测配置与日志管理</p>
      </div>
    </div>
    <div class="ui-tabs" data-role="settings-tabs"></div>
    <div data-role="settings-panel"></div>
  `;

  const tabsEl = container.querySelector('[data-role="settings-tabs"]');
  const panelEl = container.querySelector('[data-role="settings-panel"]');
  let loadSeq = 0;

  async function loadTab() {
    const seq = ++loadSeq;
    const tabId = activeTab;
    tabsEl.innerHTML = '';
    for (const tab of SETTING_TABS) {
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = `ui-tab ${tab.id === activeTab ? 'active' : ''}`;
      btn.textContent = tab.label;
      btn.dataset.tab = tab.id;
      btn.addEventListener('click', () => {
        if (activeTab === tab.id) return;
        activeTab = selectTabId(tab.id);
        loadTab();
      });
      tabsEl.appendChild(btn);
    }

    panelEl.innerHTML = '';
    panelEl.appendChild(skeleton(4));

    const stage = document.createElement('div');
    try {
      if (tabId === 'general') await renderGeneralTab(stage, client);
      else if (tabId === 'security') await renderSecurityTab(stage, client, loadTab);
      else if (tabId === 'notify') await renderNotifyTab(stage, client);
      else if (tabId === 'network') await renderNetworkTab(stage, client);
      else if (tabId === 'logs') await renderLogsTab(stage, client, loadTab);
      if (seq !== loadSeq) return;
      panelEl.innerHTML = '';
      panelEl.append(...stage.childNodes);
    } catch (err) {
      if (seq !== loadSeq) return;
      if (err && err.httpStatus === 401) {
        if (typeof ctx.onUnauthorized === 'function') {
          ctx.onUnauthorized(err);
          return;
        }
        throw err;
      }
      panelEl.innerHTML = '';
      panelEl.appendChild(errorState(err?.message || '设置加载失败', loadTab));
    }
  }

  await loadTab();
}
