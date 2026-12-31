/**
 * F4 订阅模板管理页 (web/assets/js/pages/templates/index.js)
 *
 * 已接 op:
 * - 4edd01bbd3a063ad (scope: 'user'): 模板列表 (handleListRuleTemplates -> { templates })
 * - 4b04d6a4d054ba3e (scope: 'user'): 新建模板 (handleCreateTemplate)
 * - 0e5ac739d369dc2b (scope: 'user'): 编辑模板 (handleUpdateTemplate)
 * - f858f60ebc18800c (scope: 'user'): 删除模板 (handleDeleteTemplate)
 * - 7d4e282af52ca583 (scope: 'user'): 重命名模板 (handleRenameRuleTemplate)
 * - cfdc183d5f024acf (scope: 'admin'): 获取默认模板 (handleAdminGetDefaultTemplate)
 * - e94ceb5050af344f (scope: 'admin'): 设置默认模板 (handleAdminPutDefaultTemplate)
 * - 4a24a56756611ff3 (scope: 'user'): v2 转 v3 模板转换 (handleUserConvertTemplateV2ToV3)
 *
 * 未接 op: 无（templates 域已全量接入）
 *
 * 新增已接 op (scope: 'user'):
 * - 73747135716746eb: v3 模板列表 (handleUserTemplateV3List)
 * - 33cc91aeb7de6077: v2 节点模板列表 (handleListNodeTemplates)
 * - 7350c569b58ac1b6: 按名保存规则模板 (handleUpdateRuleTemplate)
 * - 6b71e1c62e3ef15d: 按名删除规则模板 (handleDeleteRuleTemplate)
 * - 9b6c316304e8bcfc: 读取规则模板内容 (handleUserGetRuleTemplateContent)
 * - 722b1ef523a3d485: 从 URL 同步模板 (handleSyncRuleTemplateFromURL)
 * - af570229eb9f7cce: 渲染模板代理预览 (handleUserRenderTemplateProxies)
 * - b180d98e9f2a9c67: 本地导入模板校验 (handleUserImportTemplateLocal)
 * - 8a7762a677893f55: 读取模板可见性配置 (handleGetRuleTemplatesVisibility)
 * - 489747ea5a2e3f87: 保存模板可见性配置 (handlePutRuleTemplatesVisibility)
 * - 7884ebdf176b2af9: 读取用户默认模板 (handleUserGetDefaultTemplate)
 * - d37c962a9c279396: 设置用户默认模板 (handleUserSetDefaultTemplate)
 * - a9cfc9865117504d: 订阅转模板 (handleUserConvertSubToTemplate)
 * - 2f46233711109c4c: 预览模板 YAML (handleUserPreviewTemplateYAML)
 * - db837f63f4498e0c: 从 URL 快速创建模板 (handleUserCreateTemplateFromURL)
 * - f30ee91a922de075: 校验模板 YAML 结构 (handleUserValidateTemplateYAML)
 */

export const TEMPLATE_COLUMNS = [
  { key: 'id', label: 'ID' },
  { key: 'name', label: '模板名称' },
  { key: 'category', label: '分类' },
  { key: 'template_url', label: '远程 URL' },
  { key: 'use_proxy', label: '代理拉取' },
  { key: 'enable_include_all', label: 'Include-All' },
  { key: 'updated_at', label: '更新时间' },
];

export function formatTemplateCategory(cat) {
  return cat === 'surge' ? 'Surge' : 'Clash';
}

export function parseHiddenTemplatesInput(raw) {
  return String(raw || '')
    .split(/[\r\n,]+/)
    .map((s) => s.trim())
    .filter(Boolean);
}

export function confirmDeleteTemplateText(name) {
  return `确认删除模板「${name}」吗？删除后将无法恢复。`;
}

export function filterTemplates(templates, keyword) {
  const kw = String(keyword || '').trim().toLowerCase();
  if (!kw) return templates;
  return templates.filter((t) =>
    [t.name, t.category, t.template_url].some((v) =>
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
      console.error('[F4 templates] 401 unauthorized:', msg);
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
    templates: [],
    v3Templates: [],
    nodeTemplates: [],
    hiddenTemplates: [],
    defaultTemplate: '',
    userDefaultTemplate: '',
    keyword: '',
    loading: true,
    error: '',
  };

  container.innerHTML = `
    <div class="f4-page">
      <div class="f4-header">
        <div>
          <h2 class="f4-title">订阅模板管理</h2>
          <p class="f4-subtitle" data-f4-def>MMWX OSS 控制台 · 规则模板与 v2 → v3 迁移</p>
        </div>
        <div class="f4-toolbar">
          <input class="f4-input" type="search" placeholder="搜索模板名称 / 分类" data-f4-search />
          <button class="f4-btn" type="button" data-f4-sync-url>URL 同步/创建</button>
          <button class="f4-btn" type="button" data-f4-yaml-tools>YAML 校验/预览</button>
          <button class="f4-btn" type="button" data-f4-visibility>可见性与默认</button>
          <button class="f4-btn" type="button" data-f4-sub2tpl>订阅转模板</button>
          <button class="f4-btn" type="button" data-f4-v2v3>v2 → v3 转换</button>
          <button class="f4-btn" type="button" data-f4-refresh>刷新</button>
          <button class="f4-btn f4-btn-primary" type="button" data-f4-create>+ 新建模板</button>
        </div>
      </div>
      <div class="f4-error" data-f4-error style="display:none"></div>
      <div class="f4-card" data-f4-body></div>
      <div class="f4-card" style="margin-top:16px">
        <div class="f4-card-body" data-f4-extra-lists>加载 v3 / v2 模板列表…</div>
      </div>
    </div>
  `;

  const errEl = container.querySelector('[data-f4-error]');
  const bodyEl = container.querySelector('[data-f4-body]');
  const extraListsEl = container.querySelector('[data-f4-extra-lists]');
  const searchEl = container.querySelector('[data-f4-search]');
  const defEl = container.querySelector('[data-f4-def]');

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

  function renderTable() {
    if (state.loading) {
      bodyEl.innerHTML = `
        <div class="f4-skeleton">
          <div class="f4-skeleton-bar" style="width:88%"></div>
          <div class="f4-skeleton-bar" style="width:76%"></div>
          <div class="f4-skeleton-bar" style="width:68%"></div>
        </div>
      `;
      return;
    }

    const list = filterTemplates(state.templates, state.keyword);
    if (!list.length) {
      bodyEl.innerHTML = '<div class="f4-empty">暂无数据</div>';
      return;
    }

    bodyEl.innerHTML = `
      <div class="f4-table-wrap">
        <table class="f4-table">
          <thead>
            <tr>
              ${TEMPLATE_COLUMNS.map((c) => `<th>${esc(c.label)}</th>`).join('')}
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            ${list
              .map((t) => {
                const isDef = state.defaultTemplate && state.defaultTemplate === t.name;
                return `
              <tr data-tpl-id="${esc(t.id)}">
                <td class="f4-mono">#${esc(t.id)}</td>
                <td>
                  <strong>${esc(t.name)}</strong>
                  ${isDef ? '<span class="f4-badge f4-badge-ok" style="margin-left:6px">默认</span>' : ''}
                </td>
                <td><span class="f4-badge f4-badge-info">${esc(formatTemplateCategory(t.category))}</span></td>
                <td class="f4-mono">${esc(t.template_url || '-')}</td>
                <td>${t.use_proxy ? '是' : '否'}</td>
                <td>${t.enable_include_all ? '是' : '否'}</td>
                <td class="f4-mono">${esc(t.updated_at || '-')}</td>
                <td>
                  <div class="f4-actions">
                    <button class="f4-btn f4-btn-sm" data-act="edit">编辑</button>
                    <button class="f4-btn f4-btn-sm" data-act="content">内容</button>
                    <button class="f4-btn f4-btn-sm" data-act="rename">重命名</button>
                    <button class="f4-btn f4-btn-sm" data-act="default">设为默认</button>
                    <button class="f4-btn f4-btn-sm f4-btn-danger" data-act="del">删除</button>
                    <button class="f4-btn f4-btn-sm f4-btn-danger" data-act="del-name">按名删</button>
                  </div>
                </td>
              </tr>`;
              })
              .join('')}
          </tbody>
        </table>
      </div>
    `;
  }

  async function loadTemplates() {
    state.loading = true;
    setError('');
    renderTable();
    try {
      const [listData, defData, v3Data, nodeTplData, visData, userDefData] = await Promise.all([
        callOp('4edd01bbd3a063ad', {}, { scope: 'user' }),
        callOp('cfdc183d5f024acf', {}, { scope: 'admin' }).catch(() => null),
        callOp('73747135716746eb', {}, { scope: 'user' }).catch(() => null),
        callOp('33cc91aeb7de6077', {}, { scope: 'user' }).catch(() => null),
        callOp('8a7762a677893f55', {}, { scope: 'user' }).catch(() => null),
        callOp('7884ebdf176b2af9', {}, { scope: 'user' }).catch(() => null),
      ]);
      state.templates = Array.isArray(listData?.templates) ? listData.templates : [];
      state.v3Templates = Array.isArray(v3Data?.templates) ? v3Data.templates : [];
      state.nodeTemplates = Array.isArray(nodeTplData?.templates)
        ? nodeTplData.templates
        : Array.isArray(nodeTplData?.items)
          ? nodeTplData.items
          : [];
      state.hiddenTemplates = Array.isArray(visData?.hidden) ? visData.hidden : [];
      state.defaultTemplate = defData?.default_template || defData?.template || '';
      state.userDefaultTemplate = userDefData?.default_template || userDefData?.template || '';
      defEl.textContent = `MMWX OSS 控制台 · 全局默认: ${state.defaultTemplate || '未设置'} | 用户默认: ${state.userDefaultTemplate || '未设置'}`;
      extraListsEl.innerHTML = `
        <div class="f4-field-row">
          <div><strong>v3 模板 (${state.v3Templates.length})：</strong>${esc(state.v3Templates.map((t) => t.name).join(', ') || '无')}</div>
          <div><strong>v2 节点模板 (${state.nodeTemplates.length})：</strong>${esc(state.nodeTemplates.map((t) => t.name || t).join(', ') || '无')}</div>
        </div>
      `;
    } catch (err) {
      handleRpcError(err, setError);
    } finally {
      state.loading = false;
      renderTable();
    }
  }

  function openModal(title, bodyHtml, onSubmit, submitText = '保存') {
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
          <button type="submit" class="f4-btn f4-btn-primary" data-submit>${esc(submitText)}</button>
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
      const orig = submitBtn.textContent;
      submitBtn.textContent = '处理中…';
      try {
        await onSubmit(form, () => backdrop.remove());
      } catch (err) {
        modalErr.textContent = err?.message || '操作失败';
        modalErr.style.display = 'block';
      } finally {
        submitBtn.disabled = false;
        submitBtn.textContent = orig;
      }
    });
    return backdrop;
  }

  function openTemplateForm(existing = null) {
    const isEdit = Boolean(existing);
    openModal(
      isEdit ? `编辑模板：${existing.name}` : '新建模板',
      `
        <div class="f4-field-row">
          <div class="f4-field">
            <label>模板名称 *</label>
            <input class="f4-input" name="name" value="${esc(existing?.name || '')}" required />
          </div>
          <div class="f4-field">
            <label>分类</label>
            <select class="f4-select" name="category">
              <option value="clash" ${existing?.category !== 'surge' ? 'selected' : ''}>Clash</option>
              <option value="surge" ${existing?.category === 'surge' ? 'selected' : ''}>Surge</option>
            </select>
          </div>
        </div>
        <div class="f4-field">
          <label>远程模板 URL（可选）</label>
          <input class="f4-input" name="template_url" value="${esc(existing?.template_url || '')}" />
        </div>
        <div class="f4-field">
          <label>规则内容 (rule_source)</label>
          <textarea class="f4-textarea" name="rule_source">${esc(existing?.rule_source || existing?.content || '')}</textarea>
        </div>
        <div class="f4-toolbar">
          <label class="f4-checkbox">
            <input type="checkbox" name="use_proxy" ${existing?.use_proxy ? 'checked' : ''} />
            使用代理拉取
          </label>
          <label class="f4-checkbox">
            <input type="checkbox" name="enable_include_all" ${existing?.enable_include_all ? 'checked' : ''} />
            启用 include-all
          </label>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const payload = {
          name: String(fd.get('name') || '').trim(),
          category: String(fd.get('category') || 'clash'),
          template_url: String(fd.get('template_url') || '').trim(),
          rule_source: String(fd.get('rule_source') || ''),
          use_proxy: Boolean(fd.get('use_proxy')),
          enable_include_all: Boolean(fd.get('enable_include_all')),
        };
        if (isEdit) {
          await callOp('0e5ac739d369dc2b', payload, { scope: 'user', p: [existing.id], q: `id=${existing.id}` });
        } else {
          await callOp('4b04d6a4d054ba3e', payload, { scope: 'user' });
        }
        showToast('已保存');
        close();
        await loadTemplates();
      },
    );
  }

  function openRenameModal(tpl) {
    openModal(
      `重命名模板：${tpl.name}`,
      `
        <div class="f4-field">
          <label>新名称 *</label>
          <input class="f4-input" name="new_name" value="${esc(tpl.name)}" required />
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        await callOp(
          '7d4e282af52ca583',
          { old_name: tpl.name, new_name: String(fd.get('new_name') || '').trim() },
          { scope: 'user' },
        );
        showToast('已保存');
        close();
        await loadTemplates();
      },
    );
  }

  function openV2ToV3Modal() {
    const backdrop = openModal(
      '模板 v2 → v3 转换工具',
      `
        <div class="f4-field">
          <label>输入 v2 模板内容 *</label>
          <textarea class="f4-textarea" name="content" placeholder="Proxy:\nProxy Group:\nRule:" required></textarea>
        </div>
        <div class="f4-field">
          <label>转换结果 (v3)</label>
          <textarea class="f4-textarea" data-v3-out readonly placeholder="点击“转换”生成"></textarea>
        </div>
      `,
      async (form) => {
        const fd = new FormData(form);
        const res = await callOp(
          '4a24a56756611ff3',
          { content: String(fd.get('content') || '') },
          { scope: 'user' },
        );
        backdrop.querySelector('[data-v3-out]').value = res?.content || '';
        showToast('转换完成');
      },
      '转换',
    );
  }

  function openSyncUrlModal() {
    openModal(
      '从 URL 同步 / 创建模板',
      `
        <div class="f4-field-row">
          <div class="f4-field"><label>模式</label>
            <select class="f4-select" name="mode">
              <option value="sync">按名称从 URL 同步更新</option>
              <option value="create">从 URL 新建模板</option>
            </select>
          </div>
          <div class="f4-field"><label>模板名称（同步必填）</label><input class="f4-input" name="name" placeholder="例如 clash-main" /></div>
        </div>
        <div class="f4-field"><label>模板 URL *</label><input class="f4-input" name="url" required placeholder="https://..." /></div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const mode = String(fd.get('mode') || 'sync');
        const url = String(fd.get('url') || '').trim();
        if (mode === 'create') {
          await callOp('db837f63f4498e0c', { template_url: url, category: 'clash' }, { scope: 'user' });
        } else {
          await callOp('722b1ef523a3d485', { name: String(fd.get('name') || '').trim(), url }, { scope: 'user' });
        }
        showToast('模板已同步/创建');
        close();
        await loadTemplates();
      },
      '执行',
    );
  }

  function openYamlToolsModal() {
    const backdrop = openModal(
      '模板 YAML 校验、导入与代理渲染预览',
      `
        <div class="f4-field"><label>YAML 内容 *</label><textarea class="f4-textarea" name="yaml" required placeholder="proxies:\nproxy-groups:\nrules:"></textarea></div>
        <div class="f4-field"><label>输出 / 校验结果</label><div class="f4-codebox" data-yaml-out>等待执行…</div></div>
      `,
      async (form) => {
        const fd = new FormData(form);
        const yaml = String(fd.get('yaml') || '');
        const [valRes, impRes, renRes, preRes] = await Promise.all([
          callOp('f30ee91a922de075', { yaml_content: yaml }, { scope: 'user' }),
          callOp('b180d98e9f2a9c67', { content: yaml }, { scope: 'user' }),
          callOp('af570229eb9f7cce', { template_content: yaml, proxies: [] }, { scope: 'user' }),
          callOp('2f46233711109c4c', { template_name: 'preview', yaml_content: yaml, proxies: [] }, { scope: 'user' }),
        ]);
        backdrop.querySelector('[data-yaml-out]').textContent = JSON.stringify(
          { validate: valRes, import_check: impRes, render_proxies: renRes, preview: preRes },
          null,
          2,
        );
        showToast('校验与预览完成');
      },
      '校验并预览',
    );
  }

  function openVisibilityAndDefaultModal() {
    openModal(
      '模板可见性与用户默认模板',
      `
        <div class="f4-field">
          <label>用户默认模板文件名</label>
          <input class="f4-input" name="default_template_filename" value="${esc(state.userDefaultTemplate)}" placeholder="例如 clash.yaml" />
        </div>
        <div class="f4-field">
          <label>隐藏模板名称列表（逗号或换行分隔）</label>
          <textarea class="f4-textarea" name="hidden">${esc(state.hiddenTemplates.join('\n'))}</textarea>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        const fn = String(fd.get('default_template_filename') || '').trim();
        const hidden = parseHiddenTemplatesInput(fd.get('hidden'));
        await Promise.all([
          callOp('d37c962a9c279396', { default_template_filename: fn }, { scope: 'user' }),
          callOp('489747ea5a2e3f87', { hidden }, { scope: 'user' }),
        ]);
        showToast('可见性与默认模板已保存');
        close();
        await loadTemplates();
      },
    );
  }

  function openSubToTplModal() {
    openModal(
      '订阅转模板',
      `
        <div class="f4-field">
          <label>源订阅文件名 *</label>
          <input class="f4-input" name="subscription_filename" required placeholder="例如 clash.yaml" />
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        await callOp(
          'a9cfc9865117504d',
          { subscription_filename: String(fd.get('subscription_filename') || '').trim() },
          { scope: 'user' },
        );
        showToast('已转换为模板');
        close();
      },
      '转换',
    );
  }

  async function openTemplateContentByName(tpl) {
    const res = await callOp('9b6c316304e8bcfc', null, {
      scope: 'user',
      p: [tpl.name],
      q: `filename=${encodeURIComponent(tpl.name)}`,
    }).catch(() => ({ content: '' }));
    openModal(
      `按名编辑规则模板：${tpl.name}`,
      `
        <div class="f4-field">
          <label>模板内容</label>
          <textarea class="f4-textarea" name="content" rows="10">${esc(res?.content || tpl.rule_source || '')}</textarea>
        </div>
      `,
      async (form, close) => {
        const fd = new FormData(form);
        await callOp(
          '7350c569b58ac1b6',
          { params: [tpl.name], content: String(fd.get('content') || '') },
          { scope: 'user', p: [tpl.name], q: `name=${encodeURIComponent(tpl.name)}` },
        );
        showToast('模板内容已保存');
        close();
        await loadTemplates();
      },
    );
  }

  searchEl.addEventListener('input', (e) => {
    state.keyword = e.target.value;
    renderTable();
  });
  container.querySelector('[data-f4-sync-url]').addEventListener('click', openSyncUrlModal);
  container.querySelector('[data-f4-yaml-tools]').addEventListener('click', openYamlToolsModal);
  container.querySelector('[data-f4-visibility]').addEventListener('click', openVisibilityAndDefaultModal);
  container.querySelector('[data-f4-sub2tpl]').addEventListener('click', openSubToTplModal);
  container.querySelector('[data-f4-refresh]').addEventListener('click', loadTemplates);
  container.querySelector('[data-f4-create]').addEventListener('click', () => openTemplateForm(null));
  container.querySelector('[data-f4-v2v3]').addEventListener('click', openV2ToV3Modal);

  bodyEl.addEventListener('click', async (e) => {
    const btn = e.target.closest('button[data-act]');
    if (!btn) return;
    const tr = btn.closest('tr[data-tpl-id]');
    if (!tr) return;
    const id = Number(tr.getAttribute('data-tpl-id'));
    const tpl = state.templates.find((t) => Number(t.id) === id);
    if (!tpl) return;

    const act = btn.getAttribute('data-act');
    if (act === 'edit') return openTemplateForm(tpl);
    if (act === 'content') return openTemplateContentByName(tpl);
    if (act === 'rename') return openRenameModal(tpl);
    if (act === 'del-name') {
      if (typeof confirm === 'function' && !confirm(confirmDeleteTemplateText(tpl.name))) return;
      try {
        await callOp('6b71e1c62e3ef15d', null, { scope: 'user', p: [tpl.name], q: `name=${encodeURIComponent(tpl.name)}` });
        showToast('已按名删除');
        return loadTemplates();
      } catch (err) {
        handleRpcError(err, setError);
      }
      return;
    }
    if (act === 'default') {
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        await callOp('e94ceb5050af344f', { default_template: tpl.name }, { scope: 'admin' });
        showToast('已保存');
        await loadTemplates();
      } catch (err) {
        handleRpcError(err, setError);
      }
      return;
    }
    if (act === 'del') {
      if (typeof confirm === 'function' && !confirm(confirmDeleteTemplateText(tpl.name))) return;
      btn.disabled = true;
      btn.textContent = '处理中…';
      try {
        await callOp('f858f60ebc18800c', { id }, { scope: 'user', p: [id], q: `id=${id}` });
        showToast('已删除');
        await loadTemplates();
      } catch (err) {
        handleRpcError(err, setError);
      }
    }
  });

  loadTemplates();
}

export const Page = { title: '订阅模板', render };
export default render;
