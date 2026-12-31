// user/forward.js —— 我的转发页（G4 补全转发详情）
//
// 已接 op (ScopeUser)：
//   5c2c23b2cbb726e2 user-forward-overview     (转发链与我的转发规则列表)
//   ba87cd460fa19b1b user-forward-detail       (查看单条转发规则详情)
//   d44be62f926c28e9 user-forward-suggest-port (推荐可用端口)
//   7146596dfe4b4581 user-create-forward       (创建我的转发)
//   7b4d373b447f51bf user-delete-forward       (删除我的转发)
//
// 未接 op：无

import { dataTable, errorState, escapeHtml, formField, openModal, skeleton, toast } from '../../ui.js';

export const OPS = {
  OVERVIEW: '5c2c23b2cbb726e2',
  DETAIL: 'ba87cd460fa19b1b',
  SUGGEST_PORT: 'd44be62f926c28e9',
  CREATE: '7146596dfe4b4581',
  DELETE: '7b4d373b447f51bf',
};

export function ensureG4Styles() {
  if (typeof document === 'undefined') return;
  if (document.getElementById('g4-page-css')) return;
  const link = document.createElement('link');
  link.id = 'g4-page-css';
  link.rel = 'stylesheet';
  link.href = '/assets/css/pages/g4.css';
  document.head.appendChild(link);
}

export function buildForwardDetailHtml(detail = {}) {
  const fields = [
    ['规则 ID', detail.node_id],
    ['转发链 ID', detail.chain_id],
    ['入口端口', detail.port],
    ['协议', detail.protocol],
    ['目标地址', detail.terminus_addr],
    ['固定出口服务器 ID', detail.pinned_exit_server_id || '-'],
    ['限速 (Mbps)', detail.rate_limit_mbps ?? 0],
    ['连接数限制', detail.conn_limit ?? 0],
    ['IP 限制', detail.ip_limit ?? 0],
    ['所属用户', detail.owner_username || '-'],
    ['创建时间', detail.created_at || '-'],
  ];
  return `<div class="g4-kv-grid">${fields
    .map(
      ([label, value]) =>
        `<div class="g4-kv-item"><div class="g4-kv-label">${escapeHtml(label)}</div><div class="g4-kv-value">${escapeHtml(value ?? '-')}</div></div>`,
    )
    .join('')}</div>`;
}

export async function render(container, ctx) {
  const { client } = ctx;
  ensureG4Styles();
  container.innerHTML = '';
  container.appendChild(skeleton(4));

  try {
    const res = await client.call(OPS.OVERVIEW, null, { scope: 'user' });
    const chains = res?.data?.chains || [];
    const nodes = res?.data?.nodes || [];

    container.innerHTML = `
      <div class="ui-page-header">
        <div>
          <h2>我的转发</h2>
          <p class="ui-page-desc">管理个人端口转发规则，支持查看详情、推荐可用端口与快速创建</p>
        </div>
        <button type="button" class="ui-btn ui-btn-primary ui-btn-sm" data-action="new-forward">新建转发</button>
      </div>
      <div class="ui-card" data-role="forward-list-card"></div>
    `;

    const card = container.querySelector('[data-role="forward-list-card"]');
    card.appendChild(
      dataTable({
        columns: [
          { key: 'node_id', label: '规则 ID' },
          { key: 'chain_id', label: '转发链 ID' },
          { key: 'port', label: '入口端口' },
          { key: 'protocol', label: '协议' },
          { key: 'terminus_addr', label: '目标地址' },
        ],
        rows: nodes,
        actions: (row) => [
          {
            label: '详情',
            onClick: async () => {
              try {
                const detailRes = await client.call(OPS.DETAIL, null, {
                  scope: 'user',
                  p: [row.node_id],
                  q: { node_id: String(row.node_id) },
                });
                const detail = detailRes?.data || row;
                openModal({
                  title: `转发规则详情 #${row.node_id}`,
                  content: buildForwardDetailHtml(detail),
                  hideFooter: true,
                });
              } catch (e) {
                toast(e?.message || '获取转发详情失败', 'error');
              }
            },
          },
          {
            label: '删除',
            danger: true,
            onClick: () => {
              openModal({
                title: '确认删除转发规则',
                content: `<p>确定要删除规则 <strong>#${escapeHtml(row.node_id)}</strong>（端口 ${escapeHtml(row.port)}）吗？</p>`,
                okText: '确认删除',
                onOk: async () => {
                  await client.call(OPS.DELETE, null, {
                    scope: 'user',
                    p: [row.node_id],
                    q: { node_id: String(row.node_id) },
                  });
                  toast('转发规则已删除', 'success');
                  ctx.refresh();
                  return true;
                },
              });
            },
          },
        ],
        emptyText: '暂无转发规则',
      }),
    );

    container.querySelector('[data-action="new-forward"]')?.addEventListener('click', () => {
      if (!Array.isArray(chains) || chains.length === 0) {
        toast('当前没有可用的转发链，请先由管理员创建转发链', 'warning');
        return;
      }

      const form = document.createElement('div');
      form.className = 'ui-form-stack';

      const chainSelect = document.createElement('select');
      chainSelect.className = 'ui-select';
      chainSelect.innerHTML = chains
        .map((c) => `<option value="${c.id}">${escapeHtml(c.name || `转发链 #${c.id}`)}</option>`)
        .join('');

      const protoSelect = document.createElement('select');
      protoSelect.className = 'ui-select';
      protoSelect.innerHTML = '<option value="tcp">TCP</option><option value="udp">UDP</option><option value="tcp+udp">TCP+UDP</option>';

      const portRow = document.createElement('div');
      portRow.style.display = 'flex';
      portRow.style.gap = '8px';
      const portInput = document.createElement('input');
      portInput.type = 'number';
      portInput.className = 'ui-input';
      portInput.placeholder = '1 - 65535';
      const suggestBtn = document.createElement('button');
      suggestBtn.type = 'button';
      suggestBtn.className = 'ui-btn ui-btn-sm';
      suggestBtn.textContent = '推荐端口';
      suggestBtn.addEventListener('click', async () => {
        try {
          const cid = Number(chainSelect.value);
          const r = await client.call(OPS.SUGGEST_PORT, null, {
            scope: 'user',
            p: [cid],
            q: { chain_id: String(cid) },
          });
          const p = r?.data?.port || r?.data?.suggested_port;
          if (p) portInput.value = String(p);
        } catch (e) {
          toast(e?.message || '获取推荐端口失败', 'error');
        }
      });
      portRow.append(portInput, suggestBtn);

      const targetInput = document.createElement('input');
      targetInput.type = 'text';
      targetInput.className = 'ui-input';
      targetInput.placeholder = '例如：1.2.3.4:443';

      form.append(
        formField('转发链', chainSelect),
        formField('协议', protoSelect),
        formField('入口端口', portRow),
        formField('目标地址', targetInput),
      );

      openModal({
        title: '新建我的转发',
        content: form,
        okText: '创建',
        onOk: async () => {
          const chainId = Number(chainSelect.value);
          const port = Number(portInput.value);
          const terminusAddr = targetInput.value.trim();
          if (!port || port < 1 || port > 65535) {
            toast('请输入有效的端口号 (1-65535)', 'warning');
            return false;
          }
          if (!terminusAddr) {
            toast('请输入目标地址', 'warning');
            return false;
          }
          await client.call(
            OPS.CREATE,
            {
              chain_id: chainId,
              port,
              protocol: protoSelect.value,
              terminus_addr: terminusAddr,
            },
            { scope: 'user' },
          );
          toast('转发已创建', 'success');
          ctx.refresh();
          return true;
        },
      });
    });
  } catch (err) {
    if (err && err.httpStatus === 401) throw err;
    container.innerHTML = '';
    container.appendChild(errorState(err?.message || '我的转发加载失败', () => ctx.refresh()));
  }
}
