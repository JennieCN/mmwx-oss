/**
 * G3 系统扩展设置页 (web/assets/js/pages/system-ext/index.js)
 * 建议路由路径: #/admin/system-ext
 *
 * 已接 op（system_settings_longtail.go 具名业务 op 共 50 个，ScopeAdmin）：
 *   界面、导航与自定义 CSS (9 个):
 *   - 03100706861dd115: 保存导航菜单顺序与隐藏项 (handlePutNavMenu)
 *   - a411b0e086941c21: 读取自定义 CSS 设置 (handleGetCustomCSSSettings)
 *   - bcbdae4be5a20dff: 保存自定义 CSS 配置集 (handlePutCustomCSSProfiles)
 *   - 07144287569d66fb: 保存/拉取自定义 CSS (handlePostCustomCSSFetch)
 *   - 79636caef87eb420: 读取供应商 Logo 开关 (provider_logo_enabled)
 *   - 8515e2658666a9e0: 启用/停用高级特性 (miaomiaowu-features-enabled)
 *   - 8875b04f90312cc5: 启用/停用覆写脚本 (override-scripts-enabled)
 *   - a7ee2bbe3c31c0a9: 启用/停用合并订阅 (merged-subscription-enabled)
 *   - 2e1d16bd587425d1: 套餐节点流量名称设置 (package-node-traffic-name)
 *
 *   通知渠道与 TG 机器人 (7 个):
 *   - 1eb07ed266d69f4d: 获取通知渠道与事件组 (handleGetNotifyChannels)
 *   - 697fa6ab5316f675: 测试通知渠道 (handlePostNotifyChannelTest)
 *   - e3dac7325fba70ba: 读取 TG Bot 设置 (handleGetTGBotSettings)
 *   - 259408c09ac26c3c: 保存管理员 TG IDs (handlePutAdminTGIDs)
 *   - 93faa7e23980db40: 校验 TG Bot Token (handlePostTGBotTokenCheck)
 *   - 9cef9bf6c5747d8d: 快速生成 TG 邀请码 (handlePostCreateQuickTGInvite)
 *   - 88b9fe474ea703e7: 读取系统提示消息 (handleGetSystemMessage)
 *
 *   主控、Agent、域名与出口 (11 个):
 *   - 7e860214cb9dd906: 读取主控 URL (handleGetMasterURLLongtail)
 *   - e984a621a5d88286: 主控 URL 变更动作 (handlePostMasterURLAction)
 *   - 75a86f0c9294f560: 测试 Agent URL (handlePostAgentURLTest)
 *   - 7de01a35a5ebd193: 设置 Agent 备用 URL (handlePostAgentAltURL)
 *   - 901c50dc4cf4ec00: 上报域名状态 (handlePostDomainStatus)
 *   - b52f5adbbc065710: 申请/记录证书参数 (handlePostCertApply)
 *   - c4db4dbff0db0559: 获取 CDN 探测地区 (handleGetProbeCDNRegions)
 *   - 720f4e4e47c5f8d3: 获取共享消费端主机列表 (handleGetServerShareConsumerHosts)
 *   - 0e492d668e0444e3: 获取转发服务器地址候选 (handleGetForwardServerAddrCandidates)
 *   - ea9fd8130da1de82: 获取用户出口小部件 (handleGetUserExits)
 *   - f2c218e8e533e4aa: 保存用户出口小部件 (handlePutUserExits)
 *
 *   旧版迁移向导 (6 个):
 *   - 191c2cc3455c358c: 查询迁移状态 (handleGetMMWMigrateStatus)
 *   - b2bf11538a42576d: 提交本地数据库与订阅路径 (handlePostMMWMigrateLocalPaths)
 *   - be7e5ee910f464ae: 连接远端面板 (handlePostMMWMigrateRemote)
 *   - f6bc2c9e01aeb414: 迁移单台服务器记录 (handlePostMMWMigrateServer)
 *   - 63ec6610f7d48872: 提交迁移结果 (handlePostMMWMigrateResults)
 *   - 085dc61b7555027e: 完成迁移收尾 (handlePostMMWMigrateFinalize)
 *
 *   统计、密钥、Flash 与审计 (17 个):
 *   - 4819639e57e39b26: 系统统计快照 (handleGetSystemStats)
 *   - 2efe0a4308cd8e93: 已删除节点列表 (handleGetDeletedNodes)
 *   - fa7fad20f795a40c: 清空已删除节点 (handlePostClearDeletedNodes)
 *   - 67ccdf8590606fec: 轮换全局 API Token (handlePostRotateAPIToken)
 *   - 6835558b25b4e6df: 配置 API Key 权限 (handlePutAPIKeyConfig)
 *   - cceb7b2c02c1cb98: 校验 Token (handlePostTokenCheck)
 *   - 3420a2c652779b15: 设置参数密钥 (handlePostParamSecret)
 *   - b473911e0492649f: 删除参数密钥 (handleDeleteParamSecret)
 *   - fc0fa8f7173fe034: 校验密钥 (handlePostSecretCheck)
 *   - ebd20e712aa5ddb2: 应用参数配置 (handlePostApplyParams)
 *   - 462661fc2a3ff557: 保存流量审计配置 (handlePutTrafficAuditSettings)
 *   - e88d7d63220cb480: 流量账本查询 (handleGetTrafficLedgerQuery)
 *   - c172b61747ad0644: 删除 Geo 家族缓存 (handleDeleteGeoFamily)
 *   - 4ea7d85ac837cfde / 7bbfc721d84f2e50 / af02d5c2572dcc12 / e0103093689fa6a6: Flash 转发预览/动作/后端/分组
 *
 * 未接 op（system_settings_longtail.go 中保留的 honest stub，共 35 个）：
 *   原因：规格书 unknown + 无进一步证据，明确不接 UI（保留 honest stub）；其中 10 个有上下文/字段推断线索，25 个为纯 unknown：
 *   - 通用 KV 读写桩 (sys_setting_*, 11 个, 纯 unknown): 031332262ef6e985, 1d5c179bf2a53317, 22f5e6a5b79bd989, 34f60549f4de0c7c, 4d0926857a52d46f, 7fab4dd8ef985169, 95f1eba2de4431c7, b6ca0c463236b7e3, bb0153946bd55458, d50a6672e7f620d8, fbfa10584e67c635
 *   - 通用布尔开关桩 (sys_toggle_* / named toggle, 5 个; 其中 04a1fbe9b05d47b5 有推断线索，其余 4 个纯 unknown): 04a1fbe9b05d47b5, 0af050c40aa3071a, 20faf7eceef0079b, 3f7f60d24cd5be26, e03e8dbcf371a82f
 *   - 通用动作记录桩 (sys_action_*, 7 个; 其中 5ba79a0bddbd406e 有推断线索，其余 6 个纯 unknown): 333a7522df486a68, 4d0ab5ff2e8e13f7, 5ba79a0bddbd406e, 7a403ce97249fb1e, c5cf9a9cfdbee061, c94da8e721b6dc13, df5629284eb9879c
 *   - 通用条目更新/删除桩 (sys_item_*, 4 个, 纯 unknown): 21ef92c2e21c74a3, bdf8c2a7529c31f8, df2bc9159c5d37e2, e02056bd5c3c9dc1
 *   - 通用探测测试桩 (probe_test_*, 4 个, 有推断线索): 251d6e5bed0e9f94, 2d86c4fd2fa27c41, 87b0f93e8dcb38f6, d16e594c6cc55002
 *   - 通用域名检查桩 (domain_check_*, 4 个, 有推断线索): 25a3d6ef3c25cdb3, 36462791ecfe455b, a45a73bda5675351, fd0f39b31e22ac81
 */

import {
  emptyState,
  errorState,
  escapeHtml,
  skeleton,
  toast,
} from '../../ui.js';

export const SUGGESTED_ROUTE = '#/admin/system-ext';

export const SYSTEM_EXT_TABS = [
  { id: 'ui_nav', label: '界面与自定义 CSS' },
  { id: 'notify_tg', label: '通知与 TG 机器人' },
  { id: 'network_ops', label: '主控、域名与出口' },
  { id: 'migrate', label: '旧版迁移向导' },
  { id: 'audit_flash', label: '统计、密钥与 Flash' },
];

export const OPS = {
  PUT_NAV_MENU: '03100706861dd115',
  GET_CUSTOM_CSS: 'a411b0e086941c21',
  PUT_CSS_PROFILES: 'bcbdae4be5a20dff',
  POST_CSS_FETCH: '07144287569d66fb',
  GET_PROVIDER_LOGO: '79636caef87eb420',
  SET_MMW_FEATURES: '8515e2658666a9e0',
  SET_OVERRIDE_SCRIPTS: '8875b04f90312cc5',
  SET_MERGED_SUB: 'a7ee2bbe3c31c0a9',
  SET_PKG_TRAFFIC_NAME: '2e1d16bd587425d1',

  GET_NOTIFY_CHANNELS: '1eb07ed266d69f4d',
  TEST_NOTIFY_CHANNEL: '697fa6ab5316f675',
  GET_TG_SETTINGS: 'e3dac7325fba70ba',
  PUT_ADMIN_TG_IDS: '259408c09ac26c3c',
  CHECK_TG_TOKEN: '93faa7e23980db40',
  CREATE_QUICK_TG_INVITE: '9cef9bf6c5747d8d',
  GET_SYS_MESSAGE: '88b9fe474ea703e7',

  GET_MASTER_URL_LT: '7e860214cb9dd906',
  POST_MASTER_URL_ACT: 'e984a621a5d88286',
  TEST_AGENT_URL: '75a86f0c9294f560',
  SET_AGENT_ALT_URL: '7de01a35a5ebd193',
  POST_DOMAIN_STATUS: '901c50dc4cf4ec00',
  POST_CERT_APPLY: 'b52f5adbbc065710',
  GET_PROBE_CDN_REGIONS: 'c4db4dbff0db0559',
  GET_SHARE_CONSUMERS: '720f4e4e47c5f8d3',
  GET_ADDR_CANDIDATES: '0e492d668e0444e3',
  GET_USER_EXITS: 'ea9fd8130da1de82',
  PUT_USER_EXITS: 'f2c218e8e533e4aa',

  GET_MIGRATE_STATUS: '191c2cc3455c358c',
  POST_MIGRATE_LOCAL: 'b2bf11538a42576d',
  POST_MIGRATE_REMOTE: 'be7e5ee910f464ae',
  POST_MIGRATE_SERVER: 'f6bc2c9e01aeb414',
  POST_MIGRATE_RESULTS: '63ec6610f7d48872',
  POST_MIGRATE_FINALIZE: '085dc61b7555027e',

  GET_SYS_STATS: '4819639e57e39b26',
  GET_DELETED_NODES: '2efe0a4308cd8e93',
  CLEAR_DELETED_NODES: 'fa7fad20f795a40c',
  ROTATE_API_TOKEN: '67ccdf8590606fec',
  PUT_API_KEY_CFG: '6835558b25b4e6df',
  CHECK_TOKEN: 'cceb7b2c02c1cb98',
  POST_PARAM_SECRET: '3420a2c652779b15',
  DELETE_PARAM_SECRET: 'b473911e0492649f',
  CHECK_SECRET: 'fc0fa8f7173fe034',
  APPLY_PARAMS: 'ebd20e712aa5ddb2',
  PUT_TRAFFIC_AUDIT: '462661fc2a3ff557',
  GET_TRAFFIC_LEDGER_Q: 'e88d7d63220cb480',
  DELETE_GEO_FAMILY: 'c172b61747ad0644',
  GET_FLASH_PREVIEW: '4ea7d85ac837cfde',
  POST_FLASH_ACTION: '7bbfc721d84f2e50',
  PUT_FLASH_BACKEND: 'af02d5c2572dcc12',
  PUT_FLASH_GROUPS: 'e0103093689fa6a6',
};

export function parseCsvStrings(raw) {
  return String(raw || '')
    .split(/[\s,，]+/)
    .map((s) => s.trim())
    .filter(Boolean);
}

export function parseCsvInts(raw) {
  return parseCsvStrings(raw)
    .map((s) => Number(s))
    .filter((n) => Number.isInteger(n) && n > 0);
}

export function safeJsonParse(raw, fallback = {}) {
  try {
    const val = JSON.parse(String(raw || ''));
    return val ?? fallback;
  } catch {
    return fallback;
  }
}

function ensureCss() {
  if (typeof document === 'undefined') return;
  if (document.getElementById('g3-css-link')) return;
  const link = document.createElement('link');
  link.id = 'g3-css-link';
  link.rel = 'stylesheet';
  link.href = '/assets/css/pages/g3.css';
  document.head.appendChild(link);
}

export function render(container, ctx = {}) {
  ensureCss();
  if (!container) return;
  const rawClient = ctx.client;
  const client = rawClient
    ? {
        call: async (op, payload = null, opts = {}) => {
          const res = await rawClient.call(op, payload, opts);
          if (res && typeof res === 'object' && 'data' in res) {
            if (typeof res.code === 'number' && res.code !== 0) {
              throw new Error(res.msg || `RPC 错误 (${res.code})`);
            }
            return res.data;
          }
          return res;
        },
      }
    : null;

  const state = {
    tab: 'ui_nav',
    cssSettings: {},
    providerLogo: false,
    notifyChannels: { channels: [], event_groups: [] },
    tgSettings: {},
    sysMessage: '',
    masterUrl: '',
    cdnRegions: [],
    shareConsumers: [],
    userExits: [],
    addrCandidates: [],
    migrateStatus: {},
    sysStats: {},
    deletedNodes: [],
    flashPreview: {},
    ledgerQueryRes: null,
    error: '',
  };

  container.innerHTML = `
    <div class="g3-page">
      <div class="g3-header">
        <div>
          <h2 class="g3-title">系统扩展设置</h2>
          <p class="g3-subtitle">MMWX OSS 控制台 · 界面菜单、通知与 TG、主控迁移及 Flash 扩展</p>
        </div>
        <div class="g3-toolbar">
          <button class="g3-btn" type="button" data-g3-refresh>刷新</button>
        </div>
      </div>
      <div class="g3-tabs" data-g3-tabs></div>
      <div data-g3-body></div>
    </div>
  `;

  const tabsEl = container.querySelector('[data-g3-tabs]');
  const bodyEl = container.querySelector('[data-g3-body]');

  function notify(msg, type = 'info') {
    if (typeof ctx.toast === 'function') ctx.toast(msg, type);
    else toast(msg, type);
  }

  function handleErr(err) {
    const msg = err?.message || String(err || '请求失败');
    state.error = msg;
    notify(msg, 'error');
    if (err?.httpStatus === 401 && typeof ctx.onLogin === 'function') ctx.onLogin();
  }

  function renderTabs() {
    tabsEl.innerHTML = SYSTEM_EXT_TABS.map(
      (t) => `<button type="button" class="g3-tab ${t.id === state.tab ? 'g3-tab-active' : ''}" data-tab="${t.id}">${escapeHtml(t.label)}</button>`,
    ).join('');
    tabsEl.querySelectorAll('[data-tab]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.tab = btn.dataset.tab;
        state.error = '';
        renderTabs();
        loadCurrentTab();
      });
    });
  }

  let loadSeq = 0;

  async function loadCurrentTab() {
    if (!client) {
      bodyEl.replaceChildren(emptyState('未连接 RPC 客户端'));
      return;
    }
    const seq = ++loadSeq;
    const tab = state.tab;
    state.error = '';
    bodyEl.replaceChildren(skeleton(5));
    try {
      if (tab === 'ui_nav') {
        const [cssRes, logoRes] = await Promise.all([
          client.call(OPS.GET_CUSTOM_CSS),
          client.call(OPS.GET_PROVIDER_LOGO),
        ]);
        if (seq !== loadSeq) return;
        state.cssSettings = cssRes?.settings || {};
        state.providerLogo = Boolean(logoRes?.enabled);
      } else if (tab === 'notify_tg') {
        const [ncRes, tgRes, msgRes] = await Promise.all([
          client.call(OPS.GET_NOTIFY_CHANNELS),
          client.call(OPS.GET_TG_SETTINGS),
          client.call(OPS.GET_SYS_MESSAGE),
        ]);
        if (seq !== loadSeq) return;
        state.notifyChannels = ncRes || { channels: [], event_groups: [] };
        state.tgSettings = tgRes?.settings || {};
        state.sysMessage = msgRes?.message || '';
      } else if (tab === 'network_ops') {
        const [muRes, regRes, scRes, exitRes] = await Promise.all([
          client.call(OPS.GET_MASTER_URL_LT),
          client.call(OPS.GET_PROBE_CDN_REGIONS),
          client.call(OPS.GET_SHARE_CONSUMERS),
          client.call(OPS.GET_USER_EXITS),
        ]);
        if (seq !== loadSeq) return;
        state.masterUrl = muRes?.master_url || muRes?.url || '';
        state.cdnRegions = regRes?.regions || [];
        state.shareConsumers = scRes?.hosts || [];
        state.userExits = exitRes?.items || [];
      } else if (tab === 'migrate') {
        const res = await client.call(OPS.GET_MIGRATE_STATUS);
        if (seq !== loadSeq) return;
        state.migrateStatus = res?.status || {};
      } else if (tab === 'audit_flash') {
        const [stRes, delRes, flRes] = await Promise.all([
          client.call(OPS.GET_SYS_STATS),
          client.call(OPS.GET_DELETED_NODES),
          client.call(OPS.GET_FLASH_PREVIEW, null, { p: ['default'] }),
        ]);
        if (seq !== loadSeq) return;
        state.sysStats = stRes?.stats || {};
        state.deletedNodes = delRes?.items || [];
        state.flashPreview = flRes?.preview || {};
      }
      if (seq !== loadSeq) return;
      renderBody();
    } catch (err) {
      if (seq !== loadSeq) return;
      handleErr(err);
      bodyEl.replaceChildren(errorState(state.error, loadCurrentTab));
    }
  }

  function renderBody() {
    if (state.tab === 'ui_nav') renderUiNav();
    else if (state.tab === 'notify_tg') renderNotifyTg();
    else if (state.tab === 'network_ops') renderNetworkOps();
    else if (state.tab === 'migrate') renderMigrate();
    else if (state.tab === 'audit_flash') renderAuditFlash();
  }

  function renderUiNav() {
    bodyEl.innerHTML = '';
    const card = document.createElement('div');
    card.className = 'g3-card';
    card.innerHTML = `
      <h3 class="g3-card-title" style="margin-bottom:12px">导航菜单与功能开关</h3>
      <div class="g3-form-grid">
        <div class="g3-field"><label class="g3-label">菜单排序 (逗号分隔)</label><input class="g3-input" data-nav-order placeholder="dashboard,nodes,users" /></div>
        <div class="g3-field"><label class="g3-label">隐藏菜单项 (逗号分隔)</label><input class="g3-input" data-nav-hidden /></div>
        <div class="g3-field"><label class="g3-label">套餐节点流量命名模板</label><input class="g3-input" data-pkg-tname placeholder="剩余流量" /></div>
      </div>
      <div class="g3-actions" style="margin-bottom:12px">
        <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-save-nav>保存导航菜单</button>
        <button type="button" class="g3-btn g3-btn-sm" data-save-tname>保存流量名称</button>
        <button type="button" class="g3-btn g3-btn-sm" data-tog-mmw>切换高级特性</button>
        <button type="button" class="g3-btn g3-btn-sm" data-tog-ov>切换覆写脚本</button>
        <button type="button" class="g3-btn g3-btn-sm" data-tog-merge>切换合并订阅</button>
      </div>
      <p class="g3-muted">供应商 Logo 开关当前状态: ${state.providerLogo ? '开启' : '关闭'}</p>
    `;
    let mmwOn = true;
    let ovOn = true;
    let mergeOn = true;
    card.querySelector('[data-save-nav]').addEventListener('click', async () => {
      try {
        await client.call(OPS.PUT_NAV_MENU, {
          order: parseCsvStrings(card.querySelector('[data-nav-order]').value),
          hidden: parseCsvStrings(card.querySelector('[data-nav-hidden]').value),
        });
        notify('导航菜单已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-save-tname]').addEventListener('click', async () => {
      try {
        await client.call(OPS.SET_PKG_TRAFFIC_NAME, { name: card.querySelector('[data-pkg-tname]').value.trim() });
        notify('套餐流量名称设置已更新', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-tog-mmw]').addEventListener('click', async () => {
      try {
        mmwOn = !mmwOn;
        await client.call(OPS.SET_MMW_FEATURES, { enabled: mmwOn });
        notify(`高级特性: ${mmwOn ? '启用' : '停用'}`, 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-tog-ov]').addEventListener('click', async () => {
      try {
        ovOn = !ovOn;
        await client.call(OPS.SET_OVERRIDE_SCRIPTS, { enabled: ovOn });
        notify(`覆写脚本: ${ovOn ? '启用' : '停用'}`, 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-tog-merge]').addEventListener('click', async () => {
      try {
        mergeOn = !mergeOn;
        await client.call(OPS.SET_MERGED_SUB, { enabled: mergeOn });
        notify(`合并订阅: ${mergeOn ? '启用' : '停用'}`, 'success');
      } catch (err) {
        handleErr(err);
      }
    });

    const cssCard = document.createElement('div');
    cssCard.className = 'g3-card';
    cssCard.innerHTML = `
      <h3 class="g3-card-title" style="margin-bottom:10px">自定义 CSS 配置集</h3>
      <div class="g3-field" style="margin-bottom:10px">
        <label class="g3-label">CSS 配置集 JSON</label>
        <textarea class="g3-textarea" data-css-json>${escapeHtml(JSON.stringify(state.cssSettings, null, 2))}</textarea>
      </div>
      <div class="g3-form-grid">
        <div class="g3-field"><label class="g3-label">预设名称</label><input class="g3-input" data-css-name value="custom" /></div>
        <div class="g3-field"><label class="g3-label">预设 Key</label><input class="g3-input" data-css-key value="default" /></div>
        <div class="g3-field"><label class="g3-label">来源 URL (可选)</label><input class="g3-input" data-css-url /></div>
      </div>
      <div class="g3-actions">
        <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-save-css-profiles>保存配置集</button>
        <button type="button" class="g3-btn g3-btn-sm" data-fetch-css>应用自定义 CSS</button>
      </div>
    `;
    cssCard.querySelector('[data-save-css-profiles]').addEventListener('click', async () => {
      try {
        await client.call(OPS.PUT_CSS_PROFILES, safeJsonParse(cssCard.querySelector('[data-css-json]').value, {}));
        notify('CSS 配置集已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    cssCard.querySelector('[data-fetch-css]').addEventListener('click', async () => {
      try {
        await client.call(OPS.POST_CSS_FETCH, {
          name: cssCard.querySelector('[data-css-name]').value.trim(),
          key: cssCard.querySelector('[data-css-key]').value.trim(),
          url: cssCard.querySelector('[data-css-url]').value.trim(),
          css: '',
        });
        notify('自定义 CSS 已应用', 'success');
      } catch (err) {
        handleErr(err);
      }
    });

    bodyEl.append(card, cssCard);
  }

  function renderNotifyTg() {
    bodyEl.innerHTML = '';
    const card = document.createElement('div');
    card.className = 'g3-card';
    card.innerHTML = `
      <h3 class="g3-card-title" style="margin-bottom:10px">通知渠道与 Telegram Bot</h3>
      <p class="g3-muted">系统消息: ${escapeHtml(state.sysMessage || '无')}</p>
      <div class="g3-grid">
        <div>
          <div class="g3-form-grid">
            <div class="g3-field"><label class="g3-label">测试渠道类型</label><input class="g3-input" data-nc-type value="telegram" /></div>
            <div class="g3-field"><label class="g3-label">测试渠道名称</label><input class="g3-input" data-nc-name value="default" /></div>
          </div>
          <button type="button" class="g3-btn g3-btn-sm" data-test-nc>发送渠道测试</button>
          <pre class="g3-pre" style="margin-top:10px">${escapeHtml(JSON.stringify(state.notifyChannels, null, 2))}</pre>
        </div>
        <div>
          <div class="g3-form-grid">
            <div class="g3-field"><label class="g3-label">管理员 TG IDs (逗号分隔)</label><input class="g3-input" data-tg-ids /></div>
            <div class="g3-field"><label class="g3-label">Bot Token (校验)</label><input class="g3-input" data-tg-tok /></div>
          </div>
          <div class="g3-actions" style="margin-bottom:10px">
            <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-save-tg-ids>保存管理员 IDs</button>
            <button type="button" class="g3-btn g3-btn-sm" data-check-tg-tok>校验 Token</button>
            <button type="button" class="g3-btn g3-btn-sm" data-quick-inv>生成快捷邀请码</button>
          </div>
          <pre class="g3-pre">${escapeHtml(JSON.stringify(state.tgSettings, null, 2))}</pre>
        </div>
      </div>
    `;
    card.querySelector('[data-test-nc]').addEventListener('click', async () => {
      try {
        await client.call(OPS.TEST_NOTIFY_CHANNEL, {
          id: 1,
          type: card.querySelector('[data-nc-type]').value.trim(),
          name: card.querySelector('[data-nc-name]').value.trim(),
          params: {},
        });
        notify('通知渠道测试已触发', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-save-tg-ids]').addEventListener('click', async () => {
      try {
        await client.call(OPS.PUT_ADMIN_TG_IDS, {
          admin_tg_ids: parseCsvStrings(card.querySelector('[data-tg-ids]').value),
        });
        notify('管理员 TG IDs 已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-check-tg-tok]').addEventListener('click', async () => {
      try {
        const res = await client.call(OPS.CHECK_TG_TOKEN, { bot_token: card.querySelector('[data-tg-tok]').value.trim() });
        notify(`TG Token 校验: valid=${Boolean(res?.valid)}`, 'info');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-quick-inv]').addEventListener('click', async () => {
      try {
        const res = await client.call(OPS.CREATE_QUICK_TG_INVITE, {});
        notify(`已生成邀请码: ${res?.code || ''}`, 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    bodyEl.appendChild(card);
  }

  function renderNetworkOps() {
    bodyEl.innerHTML = '';
    const card = document.createElement('div');
    card.className = 'g3-card';
    card.innerHTML = `
      <h3 class="g3-card-title" style="margin-bottom:12px">主控地址、Agent URL、域名证书与出口</h3>
      <div class="g3-form-grid">
        <div class="g3-field"><label class="g3-label">主控 URL</label><input class="g3-input" data-mu value="${escapeHtml(state.masterUrl)}" /></div>
        <div class="g3-field"><label class="g3-label">Agent URL (测试)</label><input class="g3-input" data-au placeholder="https://agent.example.com" /></div>
        <div class="g3-field"><label class="g3-label">Agent 备用 URL</label><input class="g3-input" data-au-alt /></div>
        <div class="g3-field"><label class="g3-label">域名 / 证书域名</label><input class="g3-input" data-dom placeholder="example.com" /></div>
        <div class="g3-field"><label class="g3-label">转发地址候选 (服务器 ID)</label><input class="g3-input" type="number" data-cand-sid value="1" /></div>
      </div>
      <div class="g3-actions" style="margin-bottom:12px">
        <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-mu-save>更新主控 URL</button>
        <button type="button" class="g3-btn g3-btn-sm" data-au-test>测试 Agent URL</button>
        <button type="button" class="g3-btn g3-btn-sm" data-au-alt-save>保存备用 URL</button>
        <button type="button" class="g3-btn g3-btn-sm" data-dom-status>上报域名状态</button>
        <button type="button" class="g3-btn g3-btn-sm" data-cert-apply>记录证书申请</button>
        <button type="button" class="g3-btn g3-btn-sm" data-load-cand>查地址候选</button>
      </div>
      <div class="g3-field" style="margin-bottom:8px">
        <label class="g3-label">用户出口小部件 JSON (user-exits)</label>
        <textarea class="g3-textarea" data-exits-json>${escapeHtml(JSON.stringify(state.userExits, null, 2))}</textarea>
      </div>
      <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-save-exits>保存用户出口</button>
      <pre class="g3-pre" style="margin-top:12px">${escapeHtml(
        JSON.stringify({
          cdn_regions: state.cdnRegions,
          share_consumers: state.shareConsumers,
          addr_candidates: state.addrCandidates,
        }, null, 2),
      )}</pre>
    `;
    card.querySelector('[data-mu-save]').addEventListener('click', async () => {
      try {
        await client.call(OPS.POST_MASTER_URL_ACT, { action: 'update', new_master_url: card.querySelector('[data-mu]').value.trim() });
        notify('主控 URL 动作已提交', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-au-test]').addEventListener('click', async () => {
      try {
        const res = await client.call(OPS.TEST_AGENT_URL, { url: card.querySelector('[data-au]').value.trim(), timeout: 5 });
        notify(`Agent URL 测试: reachable=${Boolean(res?.reachable)}`, 'info');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-au-alt-save]').addEventListener('click', async () => {
      try {
        await client.call(OPS.SET_AGENT_ALT_URL, { url: card.querySelector('[data-au-alt]').value.trim() });
        notify('Agent 备用 URL 已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-dom-status]').addEventListener('click', async () => {
      try {
        await client.call(OPS.POST_DOMAIN_STATUS, { domain: card.querySelector('[data-dom]').value.trim(), status: 'ok', warnings: [] });
        notify('域名状态已记录', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-cert-apply]').addEventListener('click', async () => {
      try {
        await client.call(OPS.POST_CERT_APPLY, { domain: card.querySelector('[data-dom]').value.trim(), mode: 'http01', dns_provider_id: 0, email: '' });
        notify('证书申请参数已记录', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-load-cand]').addEventListener('click', async () => {
      try {
        const sid = Number(card.querySelector('[data-cand-sid]').value || 1);
        const res = await client.call(OPS.GET_ADDR_CANDIDATES, null, { p: [sid], q: `server_id=${sid}` });
        state.addrCandidates = res?.candidates || [];
        renderNetworkOps();
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-save-exits]').addEventListener('click', async () => {
      try {
        await client.call(OPS.PUT_USER_EXITS, { items: safeJsonParse(card.querySelector('[data-exits-json]').value, []) });
        notify('用户出口配置已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    bodyEl.appendChild(card);
  }

  function renderMigrate() {
    bodyEl.innerHTML = '';
    const card = document.createElement('div');
    card.className = 'g3-card';
    card.innerHTML = `
      <h3 class="g3-card-title" style="margin-bottom:12px">旧版面板迁移向导</h3>
      <div class="g3-form-grid">
        <div class="g3-field"><label class="g3-label">本地 DB 路径</label><input class="g3-input" data-m-db placeholder="/var/lib/mmw/mmw.db" /></div>
        <div class="g3-field"><label class="g3-label">本地订阅目录</label><input class="g3-input" data-m-sub placeholder="/var/lib/mmw/subscribes" /></div>
        <div class="g3-field"><label class="g3-label">远端面板 URL</label><input class="g3-input" data-m-url /></div>
        <div class="g3-field"><label class="g3-label">远端用户名</label><input class="g3-input" data-m-user /></div>
        <div class="g3-field"><label class="g3-label">服务器名称</label><input class="g3-input" data-m-srv /></div>
        <div class="g3-field"><label class="g3-label">拉取地址</label><input class="g3-input" data-m-pull /></div>
      </div>
      <div class="g3-actions" style="margin-bottom:12px">
        <button type="button" class="g3-btn g3-btn-sm" data-m-local>提交本地路径</button>
        <button type="button" class="g3-btn g3-btn-sm" data-m-remote>连接远端面板</button>
        <button type="button" class="g3-btn g3-btn-sm" data-m-srv-btn>迁移服务器记录</button>
        <button type="button" class="g3-btn g3-btn-sm" data-m-res>上报迁移结果</button>
        <button type="button" class="g3-btn g3-btn-primary g3-btn-sm" data-m-fin>完成迁移收尾</button>
      </div>
      <pre class="g3-pre">${escapeHtml(JSON.stringify(state.migrateStatus, null, 2))}</pre>
    `;
    card.querySelector('[data-m-local]').addEventListener('click', async () => {
      try {
        await client.call(OPS.POST_MIGRATE_LOCAL, {
          db_path: card.querySelector('[data-m-db]').value.trim(),
          subscribes_dir: card.querySelector('[data-m-sub]').value.trim(),
          timeout: 15,
        });
        notify('本地迁移路径已提交', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-m-remote]').addEventListener('click', async () => {
      try {
        await client.call(OPS.POST_MIGRATE_REMOTE, {
          url: card.querySelector('[data-m-url]').value.trim(),
          username: card.querySelector('[data-m-user]').value.trim(),
          password: '',
          totp: '',
          timeout: 15,
        });
        notify('远端迁移信息已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-m-srv-btn]').addEventListener('click', async () => {
      try {
        await client.call(OPS.POST_MIGRATE_SERVER, {
          name: card.querySelector('[data-m-srv]').value.trim(),
          pull_address: card.querySelector('[data-m-pull]').value.trim(),
          traffic_limit: 0,
          traffic_used_offset: 0,
          traffic_reset_day: 1,
        });
        notify('迁移服务器记录已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-m-res]').addEventListener('click', async () => {
      try {
        await client.call(OPS.POST_MIGRATE_RESULTS, { timeout: 10, results: [] });
        notify('迁移结果已提交', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-m-fin]').addEventListener('click', async () => {
      try {
        await client.call(OPS.POST_MIGRATE_FINALIZE, { timeout: 10, clients_patched: 0, admin_subaccounts_linked: 0 });
        notify('迁移收尾已完成', 'success');
        await loadCurrentTab();
      } catch (err) {
        handleErr(err);
      }
    });
    bodyEl.appendChild(card);
  }

  function renderAuditFlash() {
    bodyEl.innerHTML = '';
    const card = document.createElement('div');
    card.className = 'g3-card';
    card.innerHTML = `
      <h3 class="g3-card-title" style="margin-bottom:12px">系统统计、密钥校验、Flash 转发与流量审计</h3>
      <div class="g3-form-grid">
        <div class="g3-field"><label class="g3-label">Token / Secret 校验值</label><input class="g3-input" data-chk-val /></div>
        <div class="g3-field"><label class="g3-label">参数密钥 ID</label><input class="g3-input" data-ps-id value="default" /></div>
        <div class="g3-field"><label class="g3-label">API Key ID (权限配置)</label><input class="g3-input" data-ak-id value="1" /></div>
        <div class="g3-field"><label class="g3-label">审计查询用户名</label><input class="g3-input" data-lq-user /></div>
        <div class="g3-field"><label class="g3-label">Geo 家族名</label><input class="g3-input" data-geo-fam value="geoip" /></div>
        <div class="g3-field"><label class="g3-label">Flash ID / 后端 ID</label><input class="g3-input" data-fl-id value="default" /></div>
      </div>
      <div class="g3-actions" style="margin-bottom:12px">
        <button type="button" class="g3-btn g3-btn-sm" data-rot-api>轮换全局 API Token</button>
        <button type="button" class="g3-btn g3-btn-sm" data-chk-tok>校验 Token</button>
        <button type="button" class="g3-btn g3-btn-sm" data-chk-sec>校验 Secret</button>
        <button type="button" class="g3-btn g3-btn-sm" data-set-ps>保存参数密钥</button>
        <button type="button" class="g3-btn g3-btn-danger g3-btn-sm" data-del-ps>删除参数密钥</button>
        <button type="button" class="g3-btn g3-btn-sm" data-save-ak>保存 API Key 权限</button>
        <button type="button" class="g3-btn g3-btn-sm" data-apply-params>应用系统参数</button>
        <button type="button" class="g3-btn g3-btn-sm" data-save-audit>保存流量审计配置</button>
        <button type="button" class="g3-btn g3-btn-sm" data-query-ledger>查询流量账本</button>
        <button type="button" class="g3-btn g3-btn-danger g3-btn-sm" data-clear-del>清空已删除节点</button>
        <button type="button" class="g3-btn g3-btn-danger g3-btn-sm" data-del-geo>删除 Geo 家族</button>
        <button type="button" class="g3-btn g3-btn-sm" data-fl-act>Flash 动作</button>
        <button type="button" class="g3-btn g3-btn-sm" data-fl-be>保存 Flash 后端</button>
        <button type="button" class="g3-btn g3-btn-sm" data-fl-grp>保存 Flash 分组</button>
      </div>
      <pre class="g3-pre">${escapeHtml(
        JSON.stringify({
          stats: state.sysStats,
          deleted_nodes: state.deletedNodes,
          flash_preview: state.flashPreview,
          ledger_query: state.ledgerQueryRes,
        }, null, 2),
      )}</pre>
    `;
    const valEl = card.querySelector('[data-chk-val]');
    const psEl = card.querySelector('[data-ps-id]');
    const akEl = card.querySelector('[data-ak-id]');
    const flEl = card.querySelector('[data-fl-id]');

    card.querySelector('[data-rot-api]').addEventListener('click', async () => {
      try {
        const res = await client.call(OPS.ROTATE_API_TOKEN, {});
        notify(`全局 API Token 已轮换: ${res?.token || ''}`, 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-chk-tok]').addEventListener('click', async () => {
      try {
        const res = await client.call(OPS.CHECK_TOKEN, { token: valEl.value.trim() });
        notify(`Token 校验: valid=${Boolean(res?.valid)}`, 'info');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-chk-sec]').addEventListener('click', async () => {
      try {
        const res = await client.call(OPS.CHECK_SECRET, { secret: valEl.value.trim() });
        notify(`Secret 校验: valid=${Boolean(res?.valid)}`, 'info');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-set-ps]').addEventListener('click', async () => {
      try {
        const id = psEl.value.trim();
        await client.call(OPS.POST_PARAM_SECRET, { params: [id], secret: valEl.value.trim() }, { p: [id] });
        notify('参数密钥已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-del-ps]').addEventListener('click', async () => {
      try {
        await client.call(OPS.DELETE_PARAM_SECRET, null, { p: [psEl.value.trim()] });
        notify('参数密钥已删除', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-save-ak]').addEventListener('click', async () => {
      try {
        const id = akEl.value.trim();
        await client.call(OPS.PUT_API_KEY_CFG, { params: [id], name: 'default', scopes: ['read'], allowed_ips: [], expires_at: '', enabled: true }, { p: [id] });
        notify('API Key 权限已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-apply-params]').addEventListener('click', async () => {
      try {
        await client.call(OPS.APPLY_PARAMS, { params: {}, apply: true, timeout: 10 });
        notify('系统参数已应用', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-save-audit]').addEventListener('click', async () => {
      try {
        await client.call(OPS.PUT_TRAFFIC_AUDIT, { enabled_servers: [], retention_days: 30, purge_disabled: false });
        notify('流量审计设置已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-query-ledger]').addEventListener('click', async () => {
      try {
        const u = card.querySelector('[data-lq-user]').value.trim();
        state.ledgerQueryRes = await client.call(OPS.GET_TRAFFIC_LEDGER_Q, null, u ? { q: `username=${encodeURIComponent(u)}` } : {});
        renderAuditFlash();
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-clear-del]').addEventListener('click', async () => {
      try {
        await client.call(OPS.CLEAR_DELETED_NODES, { confirm: true });
        notify('已清空删除节点记录', 'success');
        await loadCurrentTab();
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-del-geo]').addEventListener('click', async () => {
      try {
        const fam = card.querySelector('[data-geo-fam]').value.trim();
        await client.call(OPS.DELETE_GEO_FAMILY, null, { q: `family=${encodeURIComponent(fam)}` });
        notify(`已删除 Geo 家族 ${fam}`, 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-fl-act]').addEventListener('click', async () => {
      try {
        const id = flEl.value.trim();
        await client.call(OPS.POST_FLASH_ACTION, { params: [id], action: 'sync' }, { p: [id] });
        notify('Flash 动作已提交', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-fl-be]').addEventListener('click', async () => {
      try {
        const id = flEl.value.trim();
        await client.call(OPS.PUT_FLASH_BACKEND, null, { p: [id] });
        notify('Flash 后端已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    card.querySelector('[data-fl-grp]').addEventListener('click', async () => {
      try {
        const id = flEl.value.trim();
        await client.call(OPS.PUT_FLASH_GROUPS, { params: [id], group_ids: [] }, { p: [id] });
        notify('Flash 分组已保存', 'success');
      } catch (err) {
        handleErr(err);
      }
    });
    bodyEl.appendChild(card);
  }

  container.querySelector('[data-g3-refresh]').addEventListener('click', loadCurrentTab);
  renderTabs();
  loadCurrentTab();
}
