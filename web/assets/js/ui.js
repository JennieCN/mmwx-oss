// ui.js —— MMWX OSS 控制台共享 UI 组件库（F5）

let activeModalCleanup = null;

export function escapeHtml(str) {
  return String(str ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

export function formatBytes(bytes) {
  const n = Number(bytes || 0);
  if (!Number.isFinite(n) || n <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let idx = 0;
  let val = n;
  while (val >= 1024 && idx < units.length - 1) {
    val /= 1024;
    idx += 1;
  }
  return `${val >= 100 || idx === 0 ? val.toFixed(0) : val.toFixed(2)} ${units[idx]}`;
}

function getToastContainer() {
  let box = document.getElementById('mmwx-toast-container');
  if (!box) {
    box = document.createElement('div');
    box.id = 'mmwx-toast-container';
    box.className = 'ui-toast-container';
    document.body.appendChild(box);
  }
  return box;
}

export function toast(msg, type = 'info', duration = 3200) {
  if (typeof document === 'undefined') return;
  const box = getToastContainer();
  const el = document.createElement('div');
  const safeType = ['info', 'success', 'warning', 'error'].includes(type) ? type : 'info';
  el.className = `ui-toast ui-toast-${safeType}`;
  el.textContent = String(msg ?? '');
  box.appendChild(el);
  if (duration > 0) {
    setTimeout(() => {
      el.remove();
    }, duration);
  }
  return el;
}

export function closeModal() {
  if (typeof activeModalCleanup === 'function') {
    const fn = activeModalCleanup;
    activeModalCleanup = null;
    fn();
  }
}

export function dismissAllModals() {
  closeModal();
  if (typeof document !== 'undefined') {
    document
      .querySelectorAll('.ui-modal-backdrop, .f3-modal-backdrop, .f4-modal-backdrop')
      .forEach((el) => el.remove());
  }
}

const CREDENTIAL_401_RE = /(invalid\s+(current\s+)?password|invalid\s+credentials|invalid(\s+or\s+expired)?\s+(2fa|totp|recovery)|wrong\s+password|密码错误|验证码错误|恢复码无效)/i;

export function isAuthExpiredError(err) {
  if (!err || Number(err.httpStatus) !== 401) return false;
  const msg = typeof err.message === 'string' ? err.message : '';
  return !CREDENTIAL_401_RE.test(msg);
}

export function openModal({
  title = '提示',
  content = '',
  onOk = null,
  okText = '确定',
  cancelText = '取消',
  hideFooter = false,
} = {}) {
  if (typeof document === 'undefined') return null;
  closeModal();

  const backdrop = document.createElement('div');
  backdrop.className = 'ui-modal-backdrop';

  const modal = document.createElement('div');
  modal.className = 'ui-modal';
  modal.setAttribute('role', 'dialog');
  modal.setAttribute('aria-modal', 'true');

  const header = document.createElement('div');
  header.className = 'ui-modal-header';
  const titleEl = document.createElement('span');
  titleEl.textContent = String(title);
  const closeBtn = document.createElement('button');
  closeBtn.type = 'button';
  closeBtn.className = 'ui-btn ui-btn-sm';
  closeBtn.textContent = '关闭';
  header.append(titleEl, closeBtn);

  const body = document.createElement('div');
  body.className = 'ui-modal-body';
  if (typeof content === 'string') {
    body.innerHTML = content;
  } else if (content instanceof Node) {
    body.appendChild(content);
  }

  modal.append(header, body);

  let okBtn = null;
  if (!hideFooter) {
    const footer = document.createElement('div');
    footer.className = 'ui-modal-footer';
    const cancelBtn = document.createElement('button');
    cancelBtn.type = 'button';
    cancelBtn.className = 'ui-btn';
    cancelBtn.textContent = cancelText;
    cancelBtn.addEventListener('click', closeModal);

    okBtn = document.createElement('button');
    okBtn.type = 'button';
    okBtn.className = 'ui-btn ui-btn-primary';
    okBtn.textContent = okText;
    okBtn.addEventListener('click', async () => {
      if (typeof onOk !== 'function') {
        closeModal();
        return;
      }
      const prev = okBtn.textContent;
      okBtn.disabled = true;
      okBtn.textContent = '处理中…';
      try {
        const res = await onOk(body);
        if (res !== false) closeModal();
      } catch (err) {
        if (isAuthExpiredError(err)) {
          closeModal();
          if (typeof window !== 'undefined' && typeof window.__mmwxShowLogin === 'function') {
            window.__mmwxShowLogin();
          }
          return;
        }
        toast(err?.message || String(err || '操作失败'), 'error');
      } finally {
        if (okBtn.isConnected) {
          okBtn.disabled = false;
          okBtn.textContent = prev;
        }
      }
    });
    footer.append(cancelBtn, okBtn);
    modal.appendChild(footer);
  }

  const onKeyDown = (e) => {
    if (e.key === 'Escape') closeModal();
  };
  closeBtn.addEventListener('click', closeModal);
  backdrop.addEventListener('click', (e) => {
    if (e.target === backdrop) closeModal();
  });
  document.addEventListener('keydown', onKeyDown);

  backdrop.appendChild(modal);
  document.body.appendChild(backdrop);

  activeModalCleanup = () => {
    document.removeEventListener('keydown', onKeyDown);
    backdrop.remove();
  };

  return { backdrop, modal, body, okBtn, close: closeModal };
}

export function dataTable({ columns = [], rows = [], actions = null, emptyText = '暂无数据' } = {}) {
  if (!Array.isArray(rows) || rows.length === 0) {
    return emptyState(emptyText);
  }
  const wrap = document.createElement('div');
  wrap.className = 'ui-table-wrap';
  const table = document.createElement('table');
  table.className = 'ui-table';

  const thead = document.createElement('thead');
  const headRow = document.createElement('tr');
  for (const col of columns) {
    const th = document.createElement('th');
    th.textContent = String(col.label ?? col.key ?? '');
    headRow.appendChild(th);
  }
  if (typeof actions === 'function' || (Array.isArray(actions) && actions.length > 0)) {
    const th = document.createElement('th');
    th.textContent = '操作';
    headRow.appendChild(th);
  }
  thead.appendChild(headRow);
  table.appendChild(thead);

  const tbody = document.createElement('tbody');
  for (const row of rows) {
    const tr = document.createElement('tr');
    for (const col of columns) {
      const td = document.createElement('td');
      const val = row && col.key ? row[col.key] : '';
      if (typeof col.render === 'function') {
        const rendered = col.render(val, row);
        if (rendered instanceof Node) {
          td.appendChild(rendered);
        } else {
          td.innerHTML = String(rendered ?? '');
        }
      } else {
        td.textContent = val === null || val === undefined || val === '' ? '-' : String(val);
      }
      tr.appendChild(td);
    }

    if (typeof actions === 'function' || (Array.isArray(actions) && actions.length > 0)) {
      const td = document.createElement('td');
      const box = document.createElement('div');
      box.className = 'ui-table-actions';
      const list = typeof actions === 'function' ? actions(row) : actions;
      for (const act of list || []) {
        const btn = document.createElement('button');
        btn.type = 'button';
        btn.className = `ui-btn ui-btn-sm ${act.danger ? 'ui-btn-danger' : ''}`;
        btn.textContent = act.label || '操作';
        btn.addEventListener('click', () => act.onClick && act.onClick(row, btn));
        box.appendChild(btn);
      }
      td.appendChild(box);
      tr.appendChild(td);
    }
    tbody.appendChild(tr);
  }
  table.appendChild(tbody);
  wrap.appendChild(table);
  return wrap;
}

export function formField(label, input, { hint = '', error = '' } = {}) {
  const wrap = document.createElement('div');
  wrap.className = 'ui-form-field';
  if (label) {
    const lbl = document.createElement('label');
    lbl.className = 'ui-form-label';
    lbl.textContent = String(label);
    wrap.appendChild(lbl);
  }
  if (input instanceof Node) {
    wrap.appendChild(input);
  } else if (typeof input === 'string') {
    const holder = document.createElement('div');
    holder.innerHTML = input;
    while (holder.firstChild) wrap.appendChild(holder.firstChild);
  }
  if (hint) {
    const h = document.createElement('div');
    h.className = 'ui-form-hint';
    h.textContent = String(hint);
    wrap.appendChild(h);
  }
  if (error) {
    const e = document.createElement('div');
    e.className = 'ui-inline-error';
    e.textContent = String(error);
    wrap.appendChild(e);
  }
  return wrap;
}

export function skeleton(n = 3) {
  const count = Math.max(1, Number(n) || 3);
  const box = document.createElement('div');
  box.className = 'ui-skeleton-list';
  for (let i = 0; i < count; i += 1) {
    const bar = document.createElement('div');
    bar.className = 'ui-skeleton-bar';
    if (i === count - 1) bar.style.width = '68%';
    box.appendChild(bar);
  }
  return box;
}

export function emptyState(text = '暂无数据') {
  const box = document.createElement('div');
  box.className = 'ui-empty';
  const p = document.createElement('div');
  p.textContent = String(text);
  box.appendChild(p);
  return box;
}

export function errorState(msg = '加载失败', retryFn = null) {
  const box = document.createElement('div');
  box.className = 'ui-error';
  const p = document.createElement('div');
  p.className = 'ui-error-msg';
  p.textContent = String(msg);
  box.appendChild(p);
  if (typeof retryFn === 'function') {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'ui-btn ui-btn-sm';
    btn.textContent = '重试';
    btn.addEventListener('click', () => {
      btn.disabled = true;
      btn.textContent = '处理中…';
      Promise.resolve(retryFn()).finally(() => {
        if (btn.isConnected) {
          btn.disabled = false;
          btn.textContent = '重试';
        }
      });
    });
    box.appendChild(btn);
  }
  return box;
}
