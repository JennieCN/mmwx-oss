/**
 * F4 订阅管理列表页 (web/assets/js/pages/subscriptions/index.js)
 *
 * 已接 op:
 * - 03d90896fe51a6bf (scope: 'user'): 订阅文件列表 (handleListSubscribeFiles -> { subscribe_files })
 * - e5144641175465ab (scope: 'user'): 新建订阅文件 (handleCreateSubscribeFile)
 * - 2e7a4e5456e5ee15 (scope: 'user'): 快捷新建订阅文件 (handleCreateSubscribeFile)
 * - eb0a746458d1835f (scope: 'user'): 编辑订阅文件 (handleUpdateSubscribeFile)
 * - 253f576a460a6ced (scope: 'user'): 切换自动同步自定义规则 (handlePatchSubscribeFile)
 * - 0987742b14e8209f (scope: 'user'): 删除订阅文件 (handleDeleteSubscribeFile)
 * - 57cae132ea8415aa (scope: 'user'): 用户关联订阅列表 (handleUserListSubscriptions)
 * - 395f72284189970e (scope: 'admin'): 规则文件列表 (handleAdminRuleFilesList -> { files })
 * - 274d9658e990bccd (scope: 'admin'): 读取规则文件内容 (handleAdminGetRuleFile)
 * - 7ffeeda0fd6b967a (scope: 'admin'): 保存规则文件内容 (handleAdminPutRuleFile)
 * - 667c772dc4d0f8e0 (scope: 'user'): 用户保存规则文件 (handleUserPutRuleFile)
 * - d2643fb408ebb29a (scope: 'admin'): 规则文件版本历史 (handleAdminRuleHistory)
 * - b6edc31ab61c3a06 (scope: 'admin'): Rule Providers 列表 (handleListRuleProviders -> { items, providers })
 * - 2f3b2f4d2d64adb0 (scope: 'admin'): 新建 Rule Provider (handleCreateRuleProvider)
 * - 04d8ef4d0c334bd7 (scope: 'admin'): 更新 Rule Provider (handleUpdateRuleProvider)
 * - 9ce7a21548693a4e (scope: 'admin'): 保存 Rule Provider (handleRuleProviderSave)
 * - 020cd943665820b7 (scope: 'admin'): 抓取 Rule Provider (handleRuleProviderFetch)
 * - b72f08b997bd0ce3 (scope: 'admin'): 删除 Rule Provider (handleRuleProviderDelete)
 * - 6f980a31cbf7dbb8 (scope: 'admin'): 获取 Rule Provider 抓取代理配置 (handleRuleProviderProxyConfigGet)
 * - 267bcdca59903411 (scope: 'admin'): 保存 Rule Provider 抓取代理配置 (handleRuleProviderProxyConfigPut)
 * - deccbea99d764dbf (scope: 'admin'): 设置 Rule Provider 抓取代理服务器 (handleRuleProviderProxyServerPost)
 * - 5705e52d5a1940e8 (scope: 'user'): 外部订阅列表 (handleListExternalSubscriptions)
 * - 9f1dc3ce1a48ff9a (scope: 'user'): 更新外部订阅 (handleUpdateExternalSubscription)
 * - 6007543462e36ec9 (scope: 'user'): 同步外部订阅 (handleSyncExternalSubscription)
 * - 50136e5d82b9c73c (scope: 'user'): 删除外部订阅 (handleDeleteExternalSubscription)
 * - 17bd19c67a24a308 (scope: 'user'): 应用外部同步节点选择 (handleApplyExternalSyncSelection)
 * - af7f3120dba36079 (scope: 'user'): 获取代理集合 (handleUserGetProxyProviders)
 * - 158cdc3147230275 (scope: 'user'): 从外部订阅创建代理集合 (handleUserCreateProxyProviderFromSub)
 * - ee3ebd4984f563e2 (scope: 'user'): 代理集合配置列表 (handleListProxyProviderConfigs)
 * - d085f3ce54ef9cb9 (scope: 'user'): 新建代理集合配置 (handleCreateProxyProviderConfig)
 * - 9198b1cbca2ea8f0 (scope: 'user'): 更新代理集合配置 (handleUpdateProxyProviderConfig)
 * - 3af6492e553c9d13 (scope: 'user'): 删除代理集合配置 (handleDeleteProxyProviderConfig)
 * - b53ba4c6b6bb8067 (scope: 'user'): 自定义规则列表 (handleListCustomRules)
 * - 1f91d1c83e58015e (scope: 'user'): 新建自定义规则 (handleCreateCustomRule)
 * - a621982d83aa6daf (scope: 'user'): 保存自定义规则 (handleSaveCustomRule)
 * - ac44c508b8fd7f73 (scope: 'user'): 启停自定义规则 (handleToggleCustomRule)
 * - 286718f255be55c6 (scope: 'user'): 删除自定义规则 (handleDeleteCustomRule)
 * - f0aaa0e23b1fc2bc (scope: 'user'): 覆写脚本列表 (handleListOverrideScripts)
 * - 198fc8c18961174d (scope: 'user'): 保存覆写脚本 (handlePutOverrideScript)
 * - 6fa465304ddfb1ba (scope: 'user'): 删除覆写脚本 (handleDeleteOverrideScript)
 * - 4060477b9b89a267 (scope: 'admin'): 覆写脚本全局开关 (handleAdminOverrideScriptsEnabled)
 * - dfe4e95dc890b3e7 (scope: 'user'): 节点标签列表 (handleUserListNodeTags)
 * - 78b3c27333acca70 (scope: 'user'): 代理分组列表 (handleUserListProxyGroups)
 * - f8dc5dd7655a1021 (scope: 'admin'): 保存代理分组分类配置 (handleAdminSaveProxyGroupCategories)
 * - 4edd01bbd3a063ad (scope: 'user'): 新建订阅时引用模板列表
 * - 25fbdb45e139b359 (scope: 'admin'): 新建订阅时引用套餐列表
 * - (2f46233711109c4c / db837f63f4498e0c / f30ee91a922de075 归属模板 YAML 域，已在 templates/index.js 接入；详情页 op 已在 detail.js 接入)
 *
 * 未接 op: 无（subscriptions 域已全量接入）
 */

import { render as renderDetail, formatSubTypeLabel } from './detail.js';

export const SUBSCRIPTION_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: '订阅名称' },
  { key: 'type', label: '类型' },
  { key: 'filename', label: '文件名' },
  { key: 'file_short_code', label: '短码' },
  { key: 'auto_sync_custom_rules', label: '自动同步规则' },
  { key: 'updated_at', label: '更新时间' },
];

export const SUB_TABS = [
  { id: 'subs', label: '订阅列表' },
  { id: 'rules', label: '规则文件' },
  { id: 'providers', label: 'Rule Providers' },
  { id: 'extsubs', label: '外部订阅与代理集合' },
  { id: 'custom', label: '自定义规则' },
  { id: 'scripts', label: '覆写脚本' },
];

export function confirmDeleteSubscriptionText(name) {
  return `确认删除订阅「${name}」吗？删除后将无法恢复。`;
}

export function filterSubscriptions(items, keyword) {
  const kw = String(keyword || '').trim().toLowerCase();
  if (!kw) return items;
  return items.filter((it) =>
    [it.name, it.filename, it.file_short_code, it.description].some((v) =>
      String(v || '').toLowerCase().includes(kw),
    ),
  );
}

function ensureCss() {
  if (typeof document === 'undefined') return;
  if (document.getElementById('f4-css-link')) return;
  const link = document.createElement('link');
  link.id = 'f4-css-link';
  link.rel = 'stylesheet';
  link.href = '/assets/css/pages/f4.css';
  document.head.appendChild(link);
}

function showToast(msg, isError = false) {
  if (typeof document === 'undefined') return;
  const el = document.createElement('div');
  el.className = `f4-toast${isError ? ' f4-toast-err' : ''}`;
  el.textContent = msg;
  document.body.appendChild(el);
  setTimeout(() => el.remove(), 2600);
}

function handleRpcError(err, setInlineError) {
  const msg = err?.message || String(err || '请求失败');
  if (err?.httpStatus === 401) {
    if (typeof window !== 'undefined' && typeof window.__mmwxShowLogin === 'function') {
      window.__mmwxShowLogin();
    } else {
      console.error('[F4 subscriptions] 401 unauthorized:', msg);
    }
  }
  showToast(msg, true);
  if (setInlineError) setInlineError(msg);
}

function esc(val) {
  return String(val ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

export function render(container, ctx = {}) {
  ensureCss();
  const client = ctx.client;
  if (!container) return;

  const state = {
    files: [],
    userSubs: [],
    ruleFiles: [],
    ruleProviders: [],
    extSubs: [],
    proxyProviders: [],
    proxyProviderConfigs: [],
    customRules: [],
    overrideScripts: [],
    nodeTags: [],
    proxyGroups: [],
    templates: [],
    packages: [],
    keyword: '',
    tab: 'subs',
    loading: true,
    error: '',
  };

  container.innerHTML = `
    <div class="f4-page">
      <div class="f4-header">
        <div>
          <h2 class="f4-title">订阅管理</h2>
          <p class="f4-subtitle">MMWX OSS 控制台 · 订阅文件、规则、Provider、自定义规则与覆写脚本</p>
        </div>
        <div class="f4-toolbar">
          <input class="f4-input" type="search" placeholder="搜索订阅名称 / 文件名 / 短码" data-f4-search />
          <button class="f4-btn" type="button" data-f4-tags>标签与分组</button>
          <button class="f4-btn" type="button" data-f4-refresh>刷新</button>
          <button class="f4-btn f4-btn-primary" type="button" data-f4-create>+ 新建订阅</button>
        </div>
      </div>
      <div class="f4-tabs">
        ${SUB_TABS.map((t, idx) => `<button class="f4-tab${idx === 0 ? ' is-active' : ''}" data-tab="${t.id}">${esc(t.label)}</button>`).join('')}
      </div>
      <div class="f4-error" data-f4-error style="display:none"></div>
      <div class="f4-card" data-f4-body></div>
    </div>
  `;

  const errEl = container.querySelector('[data-f4-error]');
  const bodyEl = container.querySelector('[data-f4-body]');
  const searchEl = container.querySelector('[data-f4-search]');

  function setError(msg) {
    state.error = msg || '';
    if (!state.error) {
      errEl.style.display = 'none';
      errEl.textContent = '';
    } else {
      errEl.style.display = 'block';
      errEl.textContent = state.error;
    }
  }

  async function callOp(op, payload = null, opts = {}) {
    const res = await client.call(op, payload, opts);
    if (res.code !== 0) {
      const msg = res.msg || res.data?.error || '业务处理失败';
      setError(msg);
      throw new Error(msg);
    }
    return res.data;
  }

  function renderBody() {
    if (state.loading) {
      bodyEl.innerHTML = `
        <div class="f4-skeleton">
          <div class="f4-skeleton-bar" style="width:90%"></div>
          <div class="f4-skeleton-bar" style="width:84%"></div>
          <div class="f4-skeleton-bar" style="width:72%"></div>
        </div>
      `;
      return;
    }

    if (state.tab === 'rules') {
      bodyEl.innerHTML = `
        <div class="f4-card-body">
          <div class="f4-toolbar" style="margin-bottom:10px">
            <button class="f4-btn f4-btn-sm f4-btn-primary" data-r-create>+ 写入规则文件</button>
          </div>
          ${
            !state.ruleFiles.length
              ? '<div class="f4-empty">暂无规则文件</div>'
              : `<div class="f4-table-wrap">
                   <table class="f4-table">
                     <thead><tr><th>规则文件名</th><th>操作</th></tr></thead>
                     <tbody>
                       ${state.ruleFiles
                         .map(
                           (f) => `
                         <tr data-rule-file="${esc(f)}">
                           <td class="f4-mono">${esc(f)}</td>
                           <td>
                             <div class="f4-actions">
                               <button class="f4-btn f4-btn-sm" data-ract="edit">查看/编辑</button>
                               <button class="f4-btn f4-btn-sm" data-ract="history">版本历史</button>
                             </div>
                           </td>
                         </tr>`,
                         )
                         .join('')}
                     </tbody>
                   </table>
                 </div>`
          }
        </div>
      `;
      return;
    }

    if (state.tab === 'providers') {
      bodyEl.innerHTML = `
        <div class="f4-card-body">
          <div class="f4-toolbar" style="margin-bottom:10px">
            <button class="f4-btn f4-btn-sm f4-btn-primary" data-rp-create>+ 新建 Rule Provider</button>
            <button class="f4-btn f4-btn-sm" data-rp-proxy>抓取代理配置</button>
          </div>
          ${
            !state.ruleProviders.length
              ? '<div class="f4-empty">暂无 Rule Provider</div>'
              : `<div class="f4-table-wrap">
                   <table class="f4-table">
                     <thead>
                       <tr><th>ID</th><th>名称</th><th>来源</th><th>远程地址</th><th>刷新(分)</th><th>最近抓取</th><th>操作</th></tr>
                     </thead>
                     <tbody>
                       ${state.ruleProviders
                         .map(
                           (rp) => `
                         <tr data-rp-id="${esc(rp.id)}">
                           <td class="f4-mono">#${esc(rp.id)}</td>
                           <td><strong>${esc(rp.display_name || rp.name)}</strong></td>
                           <td><span class="f4-badge">${esc(rp.source)}</span></td>
                           <td class="f4-mono">${esc(rp.remote_url || '-')}</td>
                           <td>${esc(rp.refresh_minutes)}</td>
                           <td class="f4-mono">${esc(rp.last_fetch_at || '-')}</td>
                           <td>
                             <div class="f4-actions">
                               <button class="f4-btn f4-btn-sm" data-rpact="edit">编辑</button>
                               <button class="f4-btn f4-btn-sm" data-rpact="fetch">抓取</button>
                               <button class="f4-btn f4-btn-sm f4-btn-danger" data-rpact="del">删除</button>
                             </div>
                           </td>
                         </tr>`,
                         )
                         .join('')}
                     </tbody>
                   </table>
                 </div>`
          }
        </div>
      `;
      return;
    }

    if (state.tab === 'extsubs') {
      bodyEl.innerHTML = `
        <div class="f4-card-body">
          <h4 class="f4-title" style="font-size:15px;margin-bottom:8px">外部订阅 (${state.extSubs.length})</h4>
          ${
            !state.extSubs.length
              ? '<div class="f4-empty">暂无外部订阅</div>'
              : `<div class="f4-table-wrap"><table class="f4-table">
                   <thead><tr><th>ID</th><th>名称</th><th>节点数</th><th>流量模式</th><th>URL</th><th>操作</th></tr></thead>
                   <tbody>${state.extSubs
                     .map(
                       (es) => `
                     <tr data-ext-id="${esc(es.id)}">
                       <td class="f4-mono">#${esc(es.id)}</td>
                       <td><strong>${esc(es.name)}</strong></td>
                       <td>${es.node_count ?? 0}</td>
                       <td>${esc(es.traffic_mode || 'both')}</td>
                       <td class="f4-mono">${esc(es.url)}</td>
                       <td>
                         <div class="f4-actions">
                           <button class="f4-btn f4-btn-sm" data-eact="edit">编辑</button>
                           <button class="f4-btn f4-btn-sm" data-eact="sync">同步</button>
                           <button class="f4-btn f4-btn-sm" data-eact="apply">应用选中</button>
                           <button class="f4-btn f4-btn-sm" data-eact="mkpp">转代理集合</button>
                           <button class="f4-btn f4-btn-sm f4-btn-danger" data-eact="del">删除</button>
                         </div>
                       </td>
                     </tr>`,
                     )
                     .join('')}</tbody>
                 </table></div>`
          }
          <div class="f4-header" style="margin:16px 0 8px">
            <h4 class="f4-title" style="font-size:15px">Proxy Provider 配置 (${state.proxyProviderConfigs.length})</h4>
            <button class="f4-btn f4-btn-sm f4-btn-primary" data-ppc-create>+ 新建代理集合配置</button>
          </div>
          ${
            !state.proxyProviderConfigs.length
              ? '<div class="f4-empty">暂无 Proxy Provider 配置</div>'
              : `<div class="f4-table-wrap"><table class="f4-table">
                   <thead><tr><th>ID</th><th>名称</th><th>外部订阅ID</th><th>类型</th><th>处理模式</th><th>操作</th></tr></thead>
                   <tbody>${state.proxyProviderConfigs
                     .map(
                       (pp) => `
                     <tr data-ppc-id="${esc(pp.id)}">
                       <td class="f4-mono">#${esc(pp.id)}</td>
                       <td><strong>${esc(pp.name)}</strong></td>
                       <td>#${esc(pp.external_subscription_id)}</td>
                       <td>${esc(pp.type || 'http')}</td>
                       <td>${esc(pp.process_mode || 'client')}</td>
                       <td>
                         <div class="f4-actions">
                           <button class="f4-btn f4-btn-sm" data-ppact="edit">编辑</button>
                           <button class="f4-btn f4-btn-sm f4-btn-danger" data-ppact="del">删除</button>
                         </div>
                       </td>
                     </tr>`,
                     )
                     .join('')}</tbody>
                 </table></div>`
          }
        </div>
      `;
      return;
    }

    if (state.tab === 'custom') {
      bodyEl.innerHTML = `
        <div class="f4-card-body">
          <div class="f4-toolbar" style="margin-bottom:10px">
            <button class="f4-btn f4-btn-sm f4-btn-primary" data-cr-create>+ 新建自定义规则</button>
          </div>
          ${
            !state.customRules.length
              ? '<div class="f4-empty">暂无自定义规则</div>'
              : `<div class="f4-table-wrap"><table class="f4-table">
                   <thead><tr><th>ID</th><th>名称</th><th>类型</th><th>模式</th><th>状态</th><th>操作</th></tr></thead>
                   <tbody>${state.customRules
                     .map(
                       (cr) => `
                     <tr data-cr-id="${esc(cr.id)}">
                       <td class="f4-mono">#${esc(cr.id)}</td>
                       <td><strong>${esc(cr.name)}</strong></td>
                       <td>${esc(cr.type)}</td>
                       <td>${esc(cr.mode)}</td>
                       <td><span class="f4-badge ${cr.enabled ? 'f4-badge-ok' : 'f4-badge-off'}">${cr.enabled ? '启用' : '停用'}</span></td>
                       <td>
                         <div class="f4-actions">
                           <button class="f4-btn f4-btn-sm" data-cract="edit">编辑</button>
                           <button class="f4-btn f4-btn-sm" data-cract="toggle">${cr.enabled ? '停用' : '启用'}</button>
                           <button class="f4-btn f4-btn-sm f4-btn-danger" data-cract="del">删除</button>
                         </div>
                       </td>
                     </tr>`,
                     )
                     .join('')}</tbody>
                 </table></div>`
          }
        </div>
      `;
      return;
    }

    if (state.tab === 'scripts') {
      bodyEl.innerHTML = `
        <div class="f4-card-body">
          <div class="f4-toolbar" style="margin-bottom:10px">
            <button class="f4-btn f4-btn-sm f4-btn-primary" data-os-create>+ 新建覆写脚本</button>
            <button class="f4-btn f4-btn-sm" data-os-global>全局启用开关</button>
          </div>
          ${
            !state.overrideScripts.length
              ? '<div class="f4-empty">暂无覆写脚本</div>'
              : `<div class="f4-table-wrap"><table class="f4-table">
                   <thead><tr><th>ID</th><th>名称</th><th>Hook</th><th>排序</th><th>状态</th><th>操作</th></tr></thead>
                   <tbody>${state.overrideScripts
                     .map(
                       (os) => `
                     <tr data-os-id="${esc(os.id)}">
                       <td class="f4-mono">#${esc(os.id)}</td>
                       <td><strong>${esc(os.name)}</strong></td>
                       <td class="f4-mono">${esc(os.hook || '-')}</td>
                       <td>${os.sort_order ?? 0}</td>
                       <td><span class="f4-badge ${os.enabled ? 'f4-badge-ok' : 'f4-badge-off'}">${os.enabled ? '启用' : '停用'}</span></td>
                       <td>
                         <div class="f4-actions">
                           <button class="f4-btn f4-btn-sm" data-osact="edit">编辑</button>
                           <button class="f4-btn f4-btn-sm f4-btn-danger" data-osact="del">删除</button>
                         </div>
                       </td>
                     </tr>`,
                     )
                     .join('')}</tbody>
                 </table></div>`
          }
        </div>
      `;
      return;
    }

    const list = filterSubscriptions(state.files, state.keyword);
    if (!list.length) {
      bodyEl.innerHTML = '<div class="f4-empty">暂无数据</div>';
      return;
    }

    bodyEl.innerHTML = `
      <div class="f4-table-wrap">
        <table class="f4-table">
          <thead>
            <tr>
              ${SUBSCRIPTION_COLUMNS.map((c) => `<th>${esc(c.label)}</th>`).join('')}
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            ${list
              .map(
                (it) => `
              <tr data-sub-id="${esc(it.id)}">
                <td class="f4-mono">#${esc(it.id)}</td>
                <td><strong>${esc(it.name)}</strong></td>
                <td><span class="f4-badge f4-badge-info">${esc(formatSubTypeLabel(it.type))}</span></td>
                <td class="f4-mono">${esc(it.filename)}</td>
                <td class="f4-mono">${esc(it.file_short_code || '-')}</td>
                <td>
                  <span class="f4-badge ${it.auto_sync_custom_rules ? 'f4-badge-ok' : ''}">
                    ${it.auto_sync_custom_rules ? '开启' : '关闭'}
                  </span>
                </td>
                <td class="f4-mono">${esc(it.updated_at || '-')}</td>
                <td>
                  <div class="f4-actions">
                    <button class="f4-btn f4-btn-sm" data-act="detail">详情</button>
                    <button class="f4-btn f4-btn-sm" data-act="edit">编辑</button>
                    <button class="f4-btn f4-btn-sm" data-act="sync">${it.auto_sync_custom_rules ? '关同步' : '开同步'}</button>
                    <button class="f4-btn f4-btn-sm f4-btn-danger" data-act="del">删除</button>
                  </div>
                </td>
              </tr>
            `,
              )
              .join('')}
          </tbody>
        </table>
      </div>
    `;
  }

  async function loadAll() {
    state.loading = true;
    setError('');
    renderBody();
    try {
      const [subRes, userSubRes, ruleRes, rpRes, extRes, ppRes, ppcRes, crRes, osRes, tplRes, pkgRes] =
        await Promise.all([
          callOp('03d90896fe51a6bf', {}, { scope: 'user' }),
          callOp('57cae132ea8415aa', {}, { scope: 'user' }).catch(() => ({ subscriptions: [] })),
          callOp('395f72284189970e', {}, { scope: 'admin' }).catch(() => ({ files: [] })),
          callOp('b6edc31ab61c3a06', {}, { scope: 'admin' }).catch(() => ({ items: [] })),
          callOp('5705e52d5a1940e8', {}, { scope: 'user' }).catch(() => ({ external_subscriptions: [] })),
          callOp('af7f3120dba36079', {}, { scope: 'user' }).catch(() => ({ proxy_providers: [] })),
          callOp('ee3ebd4984f563e2', {}, { scope: 'user' }).catch(() => ({ configs: [] })),
          callOp('b53ba4c6b6bb8067', {}, { scope: 'user' }).catch(() => ({ custom_rules: [] })),
          callOp('f0aaa0e23b1fc2bc', {}, { scope: 'user' }).catch(() => ({ scripts: [] })),
          callOp('4edd01bbd3a063ad', {}, { scope: 'user' }).catch(() => ({ templates: [] })),
          callOp('25fbdb45e139b359', {}, { scope: 'admin' }).catch(() => ({ packages: [] })),
        ]);
      state.files = Array.isArray(subRes?.subscribe_files) ? subRes.subscribe_files : [];
      state.userSubs = Array.isArray(userSubRes?.subscriptions)
        ? userSubRes.subscriptions
        : Array.isArray(userSubRes?.items)
          ? userSubRes.items
          : [];
      state.ruleFiles = Array.isArray(ruleRes?.files) ? ruleRes.files : [];
      state.ruleProviders = Array.isArray(rpRes?.providers || rpRes?.items)
        ? rpRes.providers || rpRes.items
        : [];
      state.extSubs = Array.isArray(extRes?.external_subscriptions)
        ? extRes.external_subscriptions
        : Array.isArray(extRes?.items)
          ? extRes.items
          : [];
      state.proxyProviders = Array.isArray(ppRes?.proxy_providers) ? ppRes.proxy_providers : [];
      state.proxyProviderConfigs = Array.isArray(ppcRes?.configs)
        ? ppcRes.configs
        : Array.isArray(ppcRes?.items)
          ? ppcRes.items
          : [];
      state.customRules = Array.isArray(crRes?.custom_rules) ? crRes.custom_rules : [];
      state.overrideScripts = Array.isArray(osRes?.scripts)
        ? osRes.scripts
        : Array.isArray(osRes?.items)
          ? osRes.items
          : [];
      state.templates = Array.isArray(tplRes?.templates) ? tplRes.templates : [];
      state.packages = Array.isArray(pkgRes?.packages) ? pkgRes.packages : [];
    } catch (err) {
      handleRpcError(err, setError);
    } finally {
      state.loading = false;
      renderBody();
    }
  }

  function openSubModal(existing = null) {
    const isEdit = Boolean(existing);
    const backdrop = document.createElement('div');
    backdrop.className = 'f4-modal-backdrop';
    backdrop.innerHTML = `
      <form class="f4-modal">
        <div class="f4-modal-hd">
          <span>${isEdit ? `编辑订阅：${esc(existing.name)}` : '新建订阅'}</span>
          <button type="button" class="f4-btn f4-btn-sm" data-close>关闭</button>
        </div>
        <div class="f4-modal-bd">
          <div class="f4-error" data-modal-err style="display:none"></div>
          <div class="f4-field-row">
            <div class="f4-field">
              <label>订阅名称 *</label>
              <input class="f4-input" name="name" value="${esc(existing?.name || '')}" required />
            </div>
            <div class="f4-field">
              <label>文件名 *</label>
              <input class="f4-input" name="filename" value="${esc(existing?.filename || '')}" placeholder="例如 clash.yaml" required />
            </div>
          </div>
          <div class="f4-field-row">
            <div class="f4-field">
              <label>类型</label>
              <select class="f4-select" name="type" ${isEdit ? 'disabled' : ''}>
                <option value="create" ${existing?.type === 'create' ? 'selected' : ''}>自建 (create)</option>
                <option value="package" ${existing?.type === 'package' ? 'selected' : ''}>套餐 (package)</option>
                <option value="import" ${existing?.type === 'import' ? 'selected' : ''}>导入 (import)</option>
                <option value="upload" ${existing?.type === 'upload' ? 'selected' : ''}>上传 (upload)</option>
              </select>
            </div>
            <div class="f4-field">
              <label>参考模板 / 套餐</label>
              <select class="f4-select" name="ref_info">
                <option value="">无（手动配置）</option>
                ${state.templates.map((t) => `<option value="tpl:${esc(t.name)}">模板: ${esc(t.name)}</option>`).join('')}
                ${state.packages.map((p) => `<option value="pkg:${esc(p.id)}">套餐: ${esc(p.name)}</option>`).join('')}
              </select>
            </div>
          </div>
          <div class="f4-field">
            <label>外部 URL（导入类型可选）</label>
            <input class="f4-input" name="url" value="${esc(existing?.url || '')}" />
          </div>
          <div class="f4-field">
            <label>描述</label>
            <input class="f4-input" name="description" value="${esc(existing?.description || '')}" />
          </div>
          <div class="f4-toolbar">
            <label class="f4-checkbox">
              <input type="checkbox" name="auto_sync_custom_rules" ${existing?.auto_sync_custom_rules ? 'checked' : ''} />
              自动同步自定义规则
            </label>
            <label class="f4-checkbox">
              <input type="checkbox" name="aggregate" ${existing?.aggregate ? 'checked' : ''} />
              聚合输出
            </label>
          </div>
        </div>
        <div class="f4-modal-ft">
          <button type="button" class="f4-btn" data-close>取消</button>
          <button type="submit" class="f4-btn f4-btn-primary" data-submit>保存</button>
        </div>
      </form>
    `;
    document.body.appendChild(backdrop);

    const form = backdrop.querySelector('form');
    const modalErr = backdrop.querySelector('[data-modal-err]');
    const submitBtn = backdrop.querySelector('[data-submit]');

    backdrop.querySelectorAll('[data-close]').forEach((b) =>
      b.addEventListener('click', () => backdrop.remove()),
    );

    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      modalErr.style.display = 'none';
      submitBtn.disabled = true;
      submitBtn.textContent = '处理中…';
      try {
        const fd = new FormData(form);
        const ref = String(fd.get('ref_info') || '').trim();
        const desc = String(fd.get('description') || '').trim();
        const payload = {
          name: String(fd.get('name') || '').trim(),
          filename: String(fd.get('filename') || '').trim(),
          type: isEdit ? existing.type : String(fd.get('type') || 'create'),
          url: String(fd.get('url') || '').trim(),
          description: desc || (ref ? `关联 ${ref}` : ''),
          auto_sync_custom_rules: Boolean(fd.get('auto_sync_custom_rules')),
          aggregate: Boolean(fd.get('aggregate')),
        };
        if (isEdit) {
          payload.id = existing.id;
          await callOp('eb0a746458d1835f', payload, { scope: 'user' });
        } else {
          await callOp('e5144641175465ab', payload, { scope: 'user' });
        }
        showToast('已保存');
        backdrop.remove();
        await loadAll();
      } catch (err) {
        modalErr.textContent = err?.message || '保存失败';
        modalErr.style.display = 'block';
      } finally {
        submitBtn.disabled = false;
        submitBtn.textContent = '保存';
      }
    });
  }

  container.querySelectorAll('.f4-tab').forEach((tabBtn) => {
    tabBtn.addEventListener('click', () => {
      container.querySelectorAll('.f4-tab').forEach((b) => b.classList.remove('is-active'));
      tabBtn.classList.add('is-active');
      state.tab = tabBtn.getAttribute('data-tab') || 'subs';
      renderBody();
    });
  });

  function openSimpleModal(title, bodyHtml, onSubmit) {
    const backdrop = document.createElement('div');
    backdrop.className = 'f4-modal-backdrop';
    backdrop.innerHTML = `
      <form class="f4-modal">
        <div class="f4-modal-hd">
          <span>${esc(title)}</span>
          <button type="button" class="f4-btn f4-btn-sm" data-close>关闭</button>
        </div>
        <div class="f4-modal-bd">
          <div class="f4-error" data-modal-err style="display:none"></div>
          ${bodyHtml}
        </div>
        <div class="f4-modal-ft">
          <button type="button" class="f4-btn" data-close>取消</button>
          <button type="submit" class="f4-btn f4-btn-primary" data-submit>保存</button>
        </div>
      </form>
    `;
    document.body.appendChild(backdrop);
    const form = backdrop.querySelector('form');
    const modalErr = backdrop.querySelector('[data-modal-err]');
    const submitBtn = backdrop.querySelector('[data-submit]');
    backdrop.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => backdrop.remove()));
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      modalErr.style.display = 'none';
      submitBtn.disabled = true;
      try {
        await onSubmit(form, () => backdrop.remove());
      } catch (err) {
        modalErr.textContent = err?.message || '操作失败';
        modalErr.style.display = 'block';
      } finally {
        submitBtn.disabled = false;
      }
    });
  }

  async function openTagsAndGroupsModal() {
    const [tagsRes, grpRes] = await Promise.all([
      callOp('dfe4e95dc890b3e7', {}, { scope: 'user' }).catch(() => ({ tags: [] })),
      callOp('78b3c27333acca70', {}, { scope: 'user' }).catch(() => ({ groups: [], categories: [] })),
    ]);
    const tags = Array.isArray(tagsRes?.tags) ? tagsRes.tags : [];
    const groups = Array.isArray(grpRes?.groups) ? grpRes.groups : [];
    const cats = Array.isArray(grpRes?.categories) ? grpRes.categories : [];
    openSimpleModal(
      '节点标签与代理分组',
      `
        <div class="f4-field">
          <label>用户节点标签</label>
          <div class="f4-codebox">${esc(tags.join(', ') || '无')}</div>
        </div>
        <div class="f4-field">
          <label>可用代理分组 / 分类</label>
          <div class="f4-codebox">${esc(`分组: ${groups.join(', ')}\n分类: ${cats.join(', ')}`)}</div>
        </div>
        <div class="f4-field">
          <label>保存代理分组分类源 URL（管理员）</label>
          <input class="f4-input" name="source_url" value="${esc(grpRes?.source_url || '')}" placeholder="https://..." />
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        await callOp(
          'f8dc5dd7655a1021',
          { source_url: String(fd.get('source_url') || '').trim(), categories: cats },
          { scope: 'admin' },
        );
        showToast('代理分组分类已保存');
        close();
      },
    );
  }

  function openRuleFileModal(filename = '', content = '') {
    openSimpleModal(
      filename ? `编辑规则文件：${filename}` : '写入规则文件',
      `
        <div class="f4-field">
          <label>文件名 *</label>
          <input class="f4-input" name="filename" value="${esc(filename)}" ${filename ? 'readonly' : 'required'} />
        </div>
        <div class="f4-field">
          <label>写入作用域</label>
          <select class="f4-select" name="write_scope">
            <option value="admin">管理员全局规则文件</option>
            <option value="user">当前用户规则文件</option>
          </select>
        </div>
        <div class="f4-field">
          <label>内容</label>
          <textarea class="f4-textarea" name="content" rows="10">${esc(content)}</textarea>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const fn = String(fd.get('filename') || '').trim();
        const ws = String(fd.get('write_scope') || 'admin');
        const body = { params: [fn], content: String(fd.get('content') || '') };
        if (ws === 'user') {
          await callOp('667c772dc4d0f8e0', body, { scope: 'user', p: [fn], q: `file=${encodeURIComponent(fn)}` });
        } else {
          await callOp('7ffeeda0fd6b967a', body, { scope: 'admin', p: [fn], q: `file=${encodeURIComponent(fn)}` });
        }
        showToast('规则文件已保存');
        close();
        await loadAll();
      },
    );
  }

  function openRuleProviderModal(existing = null) {
    const isEdit = Boolean(existing);
    openSimpleModal(
      isEdit ? `编辑 Rule Provider：${existing.name}` : '新建 Rule Provider',
      `
        <div class="f4-field-row">
          <div class="f4-field">
            <label>标识名 *</label>
            <input class="f4-input" name="name" value="${esc(existing?.name || '')}" ${isEdit ? 'readonly' : 'required'} />
          </div>
          <div class="f4-field">
            <label>显示名称</label>
            <input class="f4-input" name="display_name" value="${esc(existing?.display_name || '')}" />
          </div>
        </div>
        <div class="f4-field-row">
          <div class="f4-field">
            <label>来源</label>
            <select class="f4-select" name="source">
              <option value="manual" ${existing?.source === 'manual' ? 'selected' : ''}>manual</option>
              <option value="remote" ${existing?.source === 'remote' ? 'selected' : ''}>remote</option>
            </select>
          </div>
          <div class="f4-field">
            <label>刷新周期 (分钟)</label>
            <input class="f4-input" name="refresh_minutes" type="number" value="${esc(existing?.refresh_minutes || 60)}" />
          </div>
        </div>
        <div class="f4-field">
          <label>远程 URL</label>
          <input class="f4-input" name="remote_url" value="${esc(existing?.remote_url || '')}" />
        </div>
        <div class="f4-field">
          <label>规则内容</label>
          <textarea class="f4-textarea" name="content">${esc(existing?.content || '')}</textarea>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const payload = {
          name: String(fd.get('name') || '').trim(),
          display_name: String(fd.get('display_name') || '').trim(),
          source: String(fd.get('source') || 'manual'),
          remote_url: String(fd.get('remote_url') || '').trim(),
          refresh_minutes: Number(fd.get('refresh_minutes') || 60),
          content: String(fd.get('content') || ''),
        };
        if (isEdit) {
          await callOp('04d8ef4d0c334bd7', payload, { scope: 'admin', p: [existing.id], q: `id=${existing.id}` });
          await callOp('9ce7a21548693a4e', payload, { scope: 'admin', p: [existing.id], q: `id=${existing.id}` });
        } else {
          await callOp('2f3b2f4d2d64adb0', payload, { scope: 'admin' });
        }
        showToast('Rule Provider 已保存');
        close();
        await loadAll();
      },
    );
  }

  async function openRpProxyModal() {
    const res = await callOp('6f980a31cbf7dbb8', {}, { scope: 'admin' }).catch(() => ({}));
    openSimpleModal(
      'Rule Provider 抓取代理配置',
      `
        <div class="f4-field">
          <label>代理服务器</label>
          <input class="f4-input" name="server" value="${esc(res?.server || '')}" placeholder="例如 http://127.0.0.1:7890" />
        </div>
        <div class="f4-field">
          <label>高级配置 JSON</label>
          <textarea class="f4-textarea" name="config">${esc(res?.config ? JSON.stringify(res.config, null, 2) : '{}')}</textarea>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const server = String(fd.get('server') || '').trim();
        const cfg = JSON.parse(String(fd.get('config') || '{}') || '{}');
        await callOp('deccbea99d764dbf', { server }, { scope: 'admin' });
        await callOp('267bcdca59903411', { config: cfg }, { scope: 'admin' });
        showToast('抓取代理配置已保存');
        close();
      },
    );
  }

  function openCustomRuleModal(existing = null) {
    const isEdit = Boolean(existing);
    openSimpleModal(
      isEdit ? `编辑自定义规则：${existing.name}` : '新建自定义规则',
      `
        <div class="f4-field-row">
          <div class="f4-field"><label>名称 *</label><input class="f4-input" name="name" value="${esc(existing?.name || '')}" required /></div>
          <div class="f4-field"><label>类型</label>
            <select class="f4-select" name="type">
              ${['rules', 'dns', 'rule-providers', 'extend'].map((t) => `<option value="${t}" ${existing?.type === t ? 'selected' : ''}>${t}</option>`).join('')}
            </select>
          </div>
        </div>
        <div class="f4-field-row">
          <div class="f4-field"><label>模式</label>
            <select class="f4-select" name="mode">
              ${['append', 'prepend', 'replace'].map((m) => `<option value="${m}" ${existing?.mode === m ? 'selected' : ''}>${m}</option>`).join('')}
            </select>
          </div>
          <div class="f4-field"><label>启用</label>
            <label class="f4-checkbox" style="margin-top:6px"><input type="checkbox" name="enabled" ${existing?.enabled !== false ? 'checked' : ''} /> 启用</label>
          </div>
        </div>
        <div class="f4-field"><label>规则内容</label><textarea class="f4-textarea" name="content">${esc(existing?.content || '')}</textarea></div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const payload = {
          name: String(fd.get('name') || '').trim(),
          type: String(fd.get('type') || 'rules'),
          mode: String(fd.get('mode') || 'append'),
          content: String(fd.get('content') || ''),
          enabled: Boolean(fd.get('enabled')),
        };
        if (isEdit) {
          payload.id = existing.id;
          await callOp('a621982d83aa6daf', payload, { scope: 'user' });
        } else {
          await callOp('1f91d1c83e58015e', payload, { scope: 'user' });
        }
        showToast('自定义规则已保存');
        close();
        await loadAll();
      },
    );
  }

  function openOverrideScriptModal(existing = null) {
    const isEdit = Boolean(existing);
    openSimpleModal(
      isEdit ? `编辑覆写脚本：${existing.name}` : '新建覆写脚本',
      `
        <div class="f4-field-row">
          <div class="f4-field"><label>脚本名称 *</label><input class="f4-input" name="name" value="${esc(existing?.name || '')}" required /></div>
          <div class="f4-field"><label>Hook</label><input class="f4-input" name="hook" value="${esc(existing?.hook || 'after_render')}" /></div>
        </div>
        <div class="f4-field-row">
          <div class="f4-field"><label>排序</label><input class="f4-input" name="sort_order" type="number" value="${esc(existing?.sort_order ?? 0)}" /></div>
          <div class="f4-field"><label>启用</label><label class="f4-checkbox" style="margin-top:6px"><input type="checkbox" name="enabled" ${existing?.enabled !== false ? 'checked' : ''} /> 启用</label></div>
        </div>
        <div class="f4-field"><label>脚本内容</label><textarea class="f4-textarea" name="content">${esc(existing?.content || '')}</textarea></div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const payload = {
          name: String(fd.get('name') || '').trim(),
          hook: String(fd.get('hook') || 'after_render').trim(),
          sort_order: Number(fd.get('sort_order') || 0),
          enabled: Boolean(fd.get('enabled')),
          content: String(fd.get('content') || ''),
        };
        await callOp(
          '198fc8c18961174d',
          payload,
          isEdit ? { scope: 'user', p: [existing.id], q: `id=${existing.id}` } : { scope: 'user' },
        );
        showToast('覆写脚本已保存');
        close();
        await loadAll();
      },
    );
  }

  function openProxyProviderConfigModal(existing = null) {
    const isEdit = Boolean(existing);
    openSimpleModal(
      isEdit ? `编辑代理集合配置：${existing.name}` : '新建代理集合配置',
      `
        <div class="f4-field-row">
          <div class="f4-field"><label>名称 *</label><input class="f4-input" name="name" value="${esc(existing?.name || '')}" required /></div>
          <div class="f4-field"><label>外部订阅 ID *</label><input class="f4-input" name="external_subscription_id" type="number" value="${esc(existing?.external_subscription_id || state.extSubs[0]?.id || 1)}" ${isEdit ? 'readonly' : 'required'} /></div>
        </div>
        <div class="f4-field-row">
          <div class="f4-field"><label>类型</label><input class="f4-input" name="type" value="${esc(existing?.type || 'http')}" ${isEdit ? 'readonly' : ''} /></div>
          <div class="f4-field"><label>处理模式</label>
            <select class="f4-select" name="process_mode">
              <option value="client" ${existing?.process_mode === 'client' ? 'selected' : ''}>client</option>
              <option value="server" ${existing?.process_mode === 'server' ? 'selected' : ''}>server</option>
            </select>
          </div>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        if (isEdit) {
          await callOp(
            '9198b1cbca2ea8f0',
            { name: String(fd.get('name') || '').trim(), process_mode: String(fd.get('process_mode') || 'client') },
            { scope: 'user', p: [existing.id], q: `id=${existing.id}` },
          );
        } else {
          await callOp(
            'd085f3ce54ef9cb9',
            {
              name: String(fd.get('name') || '').trim(),
              external_subscription_id: Number(fd.get('external_subscription_id') || 0),
              type: String(fd.get('type') || 'http').trim(),
              process_mode: String(fd.get('process_mode') || 'client'),
            },
            { scope: 'user' },
          );
        }
        showToast('代理集合配置已保存');
        close();
        await loadAll();
      },
    );
  }

  searchEl.addEventListener('input', (e) => {
    state.keyword = e.target.value;
    renderBody();
  });
  container.querySelector('[data-f4-tags]').addEventListener('click', openTagsAndGroupsModal);
  container.querySelector('[data-f4-refresh]').addEventListener('click', loadAll);
  container.querySelector('[data-f4-create]').addEventListener('click', () => openSubModal(null));

  bodyEl.addEventListener('click', async (e) => {
    if (e.target.closest('[data-r-create]')) return openRuleFileModal('', '');
    if (e.target.closest('[data-rp-create]')) return openRuleProviderModal(null);
    if (e.target.closest('[data-rp-proxy]')) return openRpProxyModal();
    if (e.target.closest('[data-ppc-create]')) return openProxyProviderConfigModal(null);
    if (e.target.closest('[data-cr-create]')) return openCustomRuleModal(null);
    if (e.target.closest('[data-os-create]')) return openOverrideScriptModal(null);
    if (e.target.closest('[data-os-global]')) {
      openSimpleModal(
        '覆写脚本全局开关',
        `<label class="f4-checkbox"><input type="checkbox" name="enabled" checked /> 允许执行覆写脚本</label>`,
        async (form, close) => {
          const fd = new FormData(form);
          await callOp('4060477b9b89a267', { enabled: Boolean(fd.get('enabled')) }, { scope: 'admin' });
          showToast('全局开关已更新');
          close();
        },
      );
      return;
    }

    const rBtn = e.target.closest('button[data-ract]');
    if (rBtn) {
      const fn = rBtn.closest('tr[data-rule-file]')?.getAttribute('data-rule-file');
      if (!fn) return;
      const ract = rBtn.getAttribute('data-ract');
      if (ract === 'edit') {
        const res = await callOp('274d9658e990bccd', null, { scope: 'admin', p: [fn], q: `file=${encodeURIComponent(fn)}` });
        return openRuleFileModal(fn, res?.content || '');
      }
      if (ract === 'history') {
        const res = await callOp('d2643fb408ebb29a', null, { scope: 'admin', p: [fn], q: `file=${encodeURIComponent(fn)}` });
        const versions = Array.isArray(res?.versions) ? res.versions : [];
        return openSimpleModal(
          `规则版本历史：${fn}`,
          `<div class="f4-codebox">${esc(versions.map((v) => `v${v.version} | ${v.created_by} | ${v.created_at}`).join('\n') || '暂无历史')}</div>`,
          async (_, close) => close(),
        );
      }
      return;
    }

    const rpBtn = e.target.closest('button[data-rpact]');
    if (rpBtn) {
      const id = Number(rpBtn.closest('tr[data-rp-id]')?.getAttribute('data-rp-id'));
      const rp = state.ruleProviders.find((x) => Number(x.id) === id);
      if (!rp) return;
      const rpact = rpBtn.getAttribute('data-rpact');
      if (rpact === 'edit') return openRuleProviderModal(rp);
      if (rpact === 'fetch') {
        await callOp('020cd943665820b7', {}, { scope: 'admin', p: [id], q: `id=${id}` });
        showToast('已触发抓取');
        return loadAll();
      }
      if (rpact === 'del') {
        if (typeof confirm === 'function' && !confirm(`确认删除 Rule Provider「${rp.name}」？`)) return;
        await callOp('b72f08b997bd0ce3', {}, { scope: 'admin', p: [id], q: `id=${id}` });
        showToast('已删除');
        return loadAll();
      }
      return;
    }

    const eBtn = e.target.closest('button[data-eact]');
    if (eBtn) {
      const id = Number(eBtn.closest('tr[data-ext-id]')?.getAttribute('data-ext-id'));
      const es = state.extSubs.find((x) => Number(x.id) === id);
      if (!es) return;
      const eact = eBtn.getAttribute('data-eact');
      if (eact === 'edit') {
        return openSimpleModal(
          `编辑外部订阅：${es.name}`,
          `
            <div class="f4-field"><label>名称 *</label><input class="f4-input" name="name" value="${esc(es.name)}" required /></div>
            <div class="f4-field"><label>URL *</label><input class="f4-input" name="url" value="${esc(es.url)}" required /></div>
          `,
          async (form, close) => {
            const fd = new FormData(form);
            await callOp('9f1dc3ce1a48ff9a', { id, name: String(fd.get('name') || ''), url: String(fd.get('url') || '') }, { scope: 'user', p: [id], q: `id=${id}` });
            showToast('外部订阅已更新');
            close();
            await loadAll();
          },
        );
      }
      if (eact === 'apply') {
        return openSimpleModal(
          `应用外部同步选择：${es.name}`,
          `
            <div class="f4-field"><label>同步会话 ID (session_id)</label><input class="f4-input" name="session_id" value="${esc(String(id))}" required /></div>
            <div class="f4-field"><label>候选节点 ID（逗号分隔）</label><input class="f4-input" name="candidate_ids" placeholder="例如 1, 2, 3" /></div>
          `,
          async (form, close) => {
            const fd = new FormData(form);
            const session_id = String(fd.get('session_id') || '').trim();
            const candidate_ids = String(fd.get('candidate_ids') || '')
              .split(/[\s,，]+/)
              .map((s) => Number(s.trim()))
              .filter((n) => Number.isInteger(n) && n > 0);
            await callOp('17bd19c67a24a308', { session_id, candidate_ids }, { scope: 'user' });
            showToast('已应用同步选择');
            close();
          },
        );
      }
      try {
        if (eact === 'sync') {
          await callOp('6007543462e36ec9', { id }, { scope: 'user', p: [id], q: `id=${id}` });
          showToast('已同步外部订阅');
          return loadAll();
        }
        if (eact === 'mkpp') {
          await callOp('158cdc3147230275', { external_subscription_id: id, name: `${es.name}-pp` }, { scope: 'user' });
          showToast('已创建代理集合');
          return loadAll();
        }
        if (eact === 'del') {
          if (typeof confirm === 'function' && !confirm(`确定删除外部订阅「${es.name || id}」？此操作不可撤销`)) return;
          await callOp('50136e5d82b9c73c', { id }, { scope: 'user', p: [id], q: `id=${id}` });
          showToast('已删除外部订阅');
          return loadAll();
        }
      } catch (err) {
        handleRpcError(err, setError);
      }
      return;
    }

    const ppBtn = e.target.closest('button[data-ppact]');
    if (ppBtn) {
      const id = Number(ppBtn.closest('tr[data-ppc-id]')?.getAttribute('data-ppc-id'));
      const pp = state.proxyProviderConfigs.find((x) => Number(x.id) === id);
      if (!pp) return;
      const ppact = ppBtn.getAttribute('data-ppact');
      if (ppact === 'edit') return openProxyProviderConfigModal(pp);
      if (ppact === 'del') {
        if (typeof confirm === 'function' && !confirm(`确定删除代理集合配置「${pp.name || id}」？此操作不可撤销`)) return;
        try {
          await callOp('3af6492e553c9d13', null, { scope: 'user', p: [id], q: `id=${id}` });
          showToast('已删除代理集合配置');
          return loadAll();
        } catch (err) {
          handleRpcError(err, setError);
        }
      }
      return;
    }

    const crBtn = e.target.closest('button[data-cract]');
    if (crBtn) {
      const id = Number(crBtn.closest('tr[data-cr-id]')?.getAttribute('data-cr-id'));
      const cr = state.customRules.find((x) => Number(x.id) === id);
      if (!cr) return;
      const cract = crBtn.getAttribute('data-cract');
      if (cract === 'edit') return openCustomRuleModal(cr);
      try {
        if (cract === 'toggle') {
          await callOp('ac44c508b8fd7f73', { id, enabled: !cr.enabled }, { scope: 'user', p: [id], q: `id=${id}` });
          showToast('已切换状态');
          return loadAll();
        }
        if (cract === 'del') {
          if (typeof confirm === 'function' && !confirm(`确定删除自定义规则「${cr.name || id}」？此操作不可撤销`)) return;
          await callOp('286718f255be55c6', { id }, { scope: 'user', p: [id], q: `id=${id}` });
          showToast('已删除自定义规则');
          return loadAll();
        }
      } catch (err) {
        handleRpcError(err, setError);
      }
      return;
    }

    const osBtn = e.target.closest('button[data-osact]');
    if (osBtn) {
      const id = Number(osBtn.closest('tr[data-os-id]')?.getAttribute('data-os-id'));
      const os = state.overrideScripts.find((x) => Number(x.id) === id);
      if (!os) return;
      const osact = osBtn.getAttribute('data-osact');
      if (osact === 'edit') return openOverrideScriptModal(os);
      if (osact === 'del') {
        if (typeof confirm === 'function' && !confirm(`确定删除覆写脚本「${os.name || id}」？此操作不可撤销`)) return;
        try {
          await callOp('6fa465304ddfb1ba', null, { scope: 'user', p: [id], q: `id=${id}` });
          showToast('已删除覆写脚本');
          return loadAll();
        } catch (err) {
          handleRpcError(err, setError);
        }
      }
      return;
    }

    const btn = e.target.closest('button[data-act]');
    if (!btn) return;
    const tr = btn.closest('tr[data-sub-id]');
    if (!tr) return;
    const id = Number(tr.getAttribute('data-sub-id'));
    const item = state.files.find((f) => Number(f.id) === id);
    if (!item) return;

    const act = btn.getAttribute('data-act');
    if (act === 'detail') {
      if (typeof ctx.onNavigate === 'function') {
        ctx.onNavigate('subscriptions/detail', { subscriptionId: id });
      } else {
        renderDetail(container, {
          ...ctx,
          subscriptionId: id,
          onBack: () => render(container, ctx),
        });
      }
      return;
    }
    if (act === 'edit') return openSubModal(item);
    if (act === 'sync') {
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        await callOp(
          '253f576a460a6ced',
          { auto_sync_custom_rules: !item.auto_sync_custom_rules },
          { scope: 'user', p: [id], q: `id=${id}` },
        );
        showToast('已保存');
        await loadAll();
      } catch (err) {
        handleRpcError(err, setError);
      }
      return;
    }
    if (act === 'del') {
      if (typeof confirm === 'function' && !confirm(confirmDeleteSubscriptionText(item.name))) return;
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        await callOp('0987742b14e8209f', { id }, { scope: 'user', p: [id], q: `id=${id}` });
        showToast('已删除');
        await loadAll();
      } catch (err) {
        handleRpcError(err, setError);
      }
    }
  });

  loadAll();
}

export const Page = { title: '订阅管理', render };
export default render;
