/**
 * F4 订阅详情/编辑/订阅链接页 (web/assets/js/pages/subscriptions/detail.js)
 *
 * 已接 op:
 * - 03d90896fe51a6bf (scope: 'user'): 读取订阅文件列表并定位详情 (handleListSubscribeFiles)
 * - eb0a746458d1835f (scope: 'user'): 更新订阅文件配置 (handleUpdateSubscribeFile)
 * - f79ef9dedfb31372 (scope: 'user'): 渲染/预览订阅内容 (handleRenderSubscribeFile)
 * - 74fbc8e94f3bbc9f (scope: 'user'): 更新订阅选中节点 (handleUpdateSubscribeFileNodes)
 * - 4edd01bbd3a063ad (scope: 'user'): 读取可用模板列表 (handleListRuleTemplates)
 * - 25fbdb45e139b359 (scope: 'admin'): 读取可用套餐列表 (handleListPackages)
 * - 2f340475b5f37795 (scope: 'user'): 读取订阅文件原始内容 (handleUserGetSubscribeFileContent)
 * - 3c663bea0f6486c1 (scope: 'user'): 检查订阅状态 (handleUserCheckSubscriptionStatus)
 * - 64741f24029f12df (scope: 'user'): 读取用户套餐覆盖列表 (handleUserListPackageOverlays)
 * - 665fee7d526279d8 (scope: 'user'): 更新用户套餐覆盖 (handleUserUpsertPackageOverlay)
 * - c590c295e82011f0 (scope: 'user'): 校验订阅正则过滤器 (handleUserValidateSubFilters)
 * - 9dc2c80c18df0b9d (scope: 'user'): 读取订阅文件流量统计 (handleGetSubscribeFilesTraffic)
 * - e754421ea5082fa7 (scope: 'user'): 按 ID 筛选订阅文件流量统计 (handlePutSubscribeFilesTraffic)
 *
 * 未接 op: 无（subscriptions/detail 域已全量接入）
 */

export function formatSubTypeLabel(type) {
  const map = {
    create: '自建订阅',
    import: '外部导入',
    upload: '本地上传',
    package: '套餐订阅',
  };
  return map[type] || type || '未知';
}

export function buildSubscriptionLink(origin, file) {
  const base = String(origin || '').replace(/\/+$/, '');
  const code = file?.custom_short_code || file?.file_short_code || file?.filename || file?.id || '';
  return `${base}/sub/${encodeURIComponent(String(code))}`;
}

export function parseNodeIdsInput(raw) {
  return String(raw || '')
    .split(/[,\s]+/)
    .map((s) => Number(s.trim()))
    .filter((n) => Number.isInteger(n) && n > 0);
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
      console.error('[F4 subscriptions/detail] 401 unauthorized:', msg);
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

  const subId = Number(ctx.subscriptionId || 0);
  const state = {
    item: null,
    templates: [],
    packages: [],
    rendered: '',
    loading: true,
    error: '',
  };

  container.innerHTML = `
    <div class="f4-page">
      <div class="f4-header">
        <div>
          <h2 class="f4-title">订阅详情</h2>
          <p class="f4-subtitle">MMWX OSS 控制台 · 订阅配置、节点绑定与链接预览</p>
        </div>
        <div class="f4-toolbar">
          <button class="f4-btn" type="button" data-f4-back>← 返回列表</button>
          <button class="f4-btn" type="button" data-f4-preview>预览渲染</button>
        </div>
      </div>
      <div class="f4-error" data-f4-error style="display:none"></div>
      <div class="f4-card" data-f4-body></div>
    </div>
  `;

  const errEl = container.querySelector('[data-f4-error]');
  const bodyEl = container.querySelector('[data-f4-body]');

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

  function renderDetail() {
    if (state.loading) {
      bodyEl.innerHTML = `
        <div class="f4-skeleton">
          <div class="f4-skeleton-bar" style="width:70%"></div>
          <div class="f4-skeleton-bar" style="width:90%"></div>
          <div class="f4-skeleton-bar" style="width:60%"></div>
        </div>
      `;
      return;
    }

    if (!state.item) {
      bodyEl.innerHTML = '<div class="f4-empty">暂无数据</div>';
      return;
    }

    const it = state.item;
    const origin = typeof window !== 'undefined' ? window.location.origin : '';
    const subLink = buildSubscriptionLink(origin, it);

    bodyEl.innerHTML = `
      <form class="f4-card-body" data-f4-form>
        <div class="f4-field">
          <label>订阅链接（短码: ${esc(it.file_short_code || '-')})</label>
          <div class="f4-codebox">${esc(subLink)}</div>
        </div>
        <div class="f4-field-row" style="margin-top:12px">
          <div class="f4-field">
            <label>名称 *</label>
            <input class="f4-input" name="name" value="${esc(it.name)}" required />
          </div>
          <div class="f4-field">
            <label>文件名 *</label>
            <input class="f4-input" name="filename" value="${esc(it.filename)}" required />
          </div>
        </div>
        <div class="f4-field-row" style="margin-top:12px">
          <div class="f4-field">
            <label>类型</label>
            <input class="f4-input" value="${esc(formatSubTypeLabel(it.type))}" readonly />
          </div>
          <div class="f4-field">
            <label>外部订阅 URL</label>
            <input class="f4-input" name="url" value="${esc(it.url || '')}" />
          </div>
        </div>
        <div class="f4-field" style="margin-top:12px">
          <label>描述</label>
          <input class="f4-input" name="description" value="${esc(it.description || '')}" />
        </div>
        <div class="f4-field" style="margin-top:12px">
          <label>绑定节点 ID（逗号分隔，当前 ${esc((it.selected_node_ids || []).length)} 个）</label>
          <input class="f4-input" name="node_ids" value="${esc((it.selected_node_ids || []).join(', '))}" placeholder="例如 1, 2, 3" />
        </div>
        <div class="f4-field-row" style="margin-top:12px">
          <div class="f4-field">
            <label>可用模板 (${state.templates.length})</label>
            <input class="f4-input" value="${esc(state.templates.map((t) => t.name).join(', ') || '无')}" readonly />
          </div>
          <div class="f4-field">
            <label>可用套餐 (${state.packages.length})</label>
            <input class="f4-input" value="${esc(state.packages.map((p) => p.name).join(', ') || '无')}" readonly />
          </div>
        </div>
        <div class="f4-toolbar" style="margin-top:14px">
          <label class="f4-checkbox">
            <input type="checkbox" name="auto_sync_custom_rules" ${it.auto_sync_custom_rules ? 'checked' : ''} />
            自动同步自定义规则
          </label>
          <label class="f4-checkbox">
            <input type="checkbox" name="aggregate" ${it.aggregate ? 'checked' : ''} />
            聚合输出
          </label>
          <label class="f4-checkbox">
            <input type="checkbox" name="raw_output" ${it.raw_output ? 'checked' : ''} />
            原始输出
          </label>
        </div>
        <div class="f4-toolbar" style="margin-top:16px">
          <button class="f4-btn f4-btn-primary" type="submit" data-f4-save>保存配置</button>
          <button class="f4-btn" type="button" data-f4-raw>查看原始内容</button>
          <button class="f4-btn" type="button" data-f4-check-status>检查订阅状态</button>
          <button class="f4-btn" type="button" data-f4-validate-filter>校验过滤器</button>
          <button class="f4-btn" type="button" data-f4-overlays>套餐覆盖</button>
          <button class="f4-btn" type="button" data-f4-sub-traffic>订阅流量统计</button>
        </div>
      </form>
      <div class="f4-card-body" style="border-top:1px solid #e2e8f0;display:none" data-f4-extra-box></div>
      ${
        state.rendered
          ? `<div class="f4-card-body" style="border-top:1px solid #e2e8f0">
               <div class="f4-field">
                 <label>渲染预览</label>
                 <div class="f4-codebox">${esc(state.rendered)}</div>
               </div>
             </div>`
          : ''
      }
    `;

    const form = bodyEl.querySelector('[data-f4-form]');
    const saveBtn = bodyEl.querySelector('[data-f4-save]');
    const extraBox = bodyEl.querySelector('[data-f4-extra-box]');

    function showExtra(label, text) {
      extraBox.style.display = 'block';
      extraBox.innerHTML = `<div class="f4-field"><label>${esc(label)}</label><div class="f4-codebox">${esc(text)}</div></div>`;
    }

    bodyEl.querySelector('[data-f4-raw]').addEventListener('click', async () => {
      try {
        const res = await callOp('2f340475b5f37795', null, {
          scope: 'user',
          p: [it.filename],
          q: `filename=${encodeURIComponent(it.filename)}`,
        });
        showExtra(`原始内容：${it.filename}`, res?.content || '(空)');
      } catch (err) {
        handleRpcError(err, setError);
      }
    });

    bodyEl.querySelector('[data-f4-check-status]').addEventListener('click', async () => {
      try {
        const res = await callOp('3c663bea0f6486c1', null, {
          scope: 'user',
          p: [it.id],
          q: `id=${it.id}`,
        });
        showToast(res?.success ? '订阅状态正常' : '订阅异常');
      } catch (err) {
        handleRpcError(err, setError);
      }
    });

    bodyEl.querySelector('[data-f4-validate-filter]').addEventListener('click', async () => {
      try {
        const res = await callOp(
          'c590c295e82011f0',
          {
            subscription_id: it.id,
            filter: it.filter || '',
            exclude_filter: it.exclude_filter || '',
            geo_ip_filter: it.geo_ip_filter || '',
          },
          { scope: 'user' },
        );
        showToast(res?.valid ? '过滤器正则校验通过' : '过滤器校验失败', !res?.valid);
      } catch (err) {
        handleRpcError(err, setError);
      }
    });

    bodyEl.querySelector('[data-f4-overlays]').addEventListener('click', async () => {
      try {
        const ovRes = await callOp('64741f24029f12df', null, { scope: 'user' });
        const overlays = Array.isArray(ovRes?.overlays) ? ovRes.overlays : [];
        const aid = overlays[0]?.assignment_id || 1;
        const nodeIds = parseNodeIdsInput(form.querySelector('input[name="node_ids"]')?.value || '');
        if (overlays.length > 0 && nodeIds.length > 0) {
          await callOp(
            '665fee7d526279d8',
            { assignment_id: aid, node_ids: nodeIds, custom_rule_ids: overlays[0]?.custom_rule_ids || [] },
            { scope: 'user' },
          );
          showToast('已同步更新套餐覆盖');
        }
        showExtra('当前套餐覆盖记录', overlays.length ? JSON.stringify(overlays, null, 2) : '暂无套餐覆盖记录');
      } catch (err) {
        handleRpcError(err, setError);
      }
    });

    bodyEl.querySelector('[data-f4-sub-traffic]').addEventListener('click', async () => {
      try {
        const [allRes, oneRes] = await Promise.all([
          callOp('9dc2c80c18df0b9d', null, { scope: 'user' }),
          callOp('e754421ea5082fa7', { ids: [it.id] }, { scope: 'user' }),
        ]);
        showExtra(
          '订阅文件流量统计',
          JSON.stringify({ current: oneRes, all: allRes }, null, 2),
        );
      } catch (err) {
        handleRpcError(err, setError);
      }
    });
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      setError('');
      saveBtn.disabled = true;
      saveBtn.textContent = '处理中…';
      try {
        const fd = new FormData(form);
        await callOp(
          'eb0a746458d1835f',
          {
            id: it.id,
            name: String(fd.get('name') || '').trim(),
            filename: String(fd.get('filename') || '').trim(),
            url: String(fd.get('url') || '').trim(),
            description: String(fd.get('description') || '').trim(),
            auto_sync_custom_rules: Boolean(fd.get('auto_sync_custom_rules')),
            aggregate: Boolean(fd.get('aggregate')),
            raw_output: Boolean(fd.get('raw_output')),
          },
          { scope: 'user' },
        );
        const nodeIds = parseNodeIdsInput(fd.get('node_ids'));
        await callOp(
          '74fbc8e94f3bbc9f',
          { selected_node_ids: nodeIds },
          { scope: 'user', p: [it.id], q: `id=${it.id}` },
        );
        showToast('已保存');
        await loadDetail();
      } catch (err) {
        handleRpcError(err, setError);
      } finally {
        saveBtn.disabled = false;
        saveBtn.textContent = '保存配置';
      }
    });
  }

  async function loadDetail() {
    state.loading = true;
    setError('');
    renderDetail();
    try {
      const [subRes, tplRes, pkgRes] = await Promise.all([
        callOp('03d90896fe51a6bf', {}, { scope: 'user' }),
        callOp('4edd01bbd3a063ad', {}, { scope: 'user' }).catch(() => ({ templates: [] })),
        callOp('25fbdb45e139b359', {}, { scope: 'admin' }).catch(() => ({ packages: [] })),
      ]);
      const files = Array.isArray(subRes?.subscribe_files) ? subRes.subscribe_files : [];
      state.item = subId > 0 ? files.find((f) => Number(f.id) === subId) || null : files[0] || null;
      state.templates = Array.isArray(tplRes?.templates) ? tplRes.templates : [];
      state.packages = Array.isArray(pkgRes?.packages) ? pkgRes.packages : [];
    } catch (err) {
      handleRpcError(err, setError);
    } finally {
      state.loading = false;
      renderDetail();
    }
  }

  container.querySelector('[data-f4-back]').addEventListener('click', () => {
    if (typeof ctx.onBack === 'function') {
      ctx.onBack();
    } else if (typeof ctx.onNavigate === 'function') {
      ctx.onNavigate('subscriptions/index');
    }
  });

  container.querySelector('[data-f4-preview]').addEventListener('click', async (e) => {
    if (!state.item) return;
    const btn = e.currentTarget;
    btn.disabled = true;
    btn.textContent = '处理中…';
    try {
      const data = await callOp('f79ef9dedfb31372', null, {
        scope: 'user',
        p: [state.item.id],
        q: `id=${state.item.id}`,
      });
      state.rendered =
        typeof data === 'string'
          ? data
          : data?.content || JSON.stringify(data, null, 2);
      renderDetail();
    } catch (err) {
      handleRpcError(err, setError);
    } finally {
      btn.disabled = false;
      btn.textContent = '预览渲染';
    }
  });

  loadDetail();
}

export const Page = { title: '订阅详情', render };
export default render;
