/**
 * MMWX OSS 控制台 - Xray 服务器域纯函数与共享辅助模块
 */

export function escapeHtml(val) {
  return String(val ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

export function showToast(message, ok = true) {
  if (typeof document === 'undefined') return;
  const el = document.createElement('div');
  el.className = `f3-toast ${ok ? 'f3-toast-ok' : 'f3-toast-err'}`;
  el.textContent = String(message ?? '');
  document.body.appendChild(el);
  setTimeout(() => el.remove(), 2600);
}

export function handleRpcError(err) {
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

export function parseJsonSafe(raw, fallback = null) {
  if (raw !== null && typeof raw === 'object') return raw;
  const text = String(raw ?? '').trim();
  if (!text) return fallback;
  try {
    const parsed = JSON.parse(text);
    return parsed === null ? fallback : parsed;
  } catch {
    return fallback;
  }
}

export function parseJsonStrict(raw, fieldLabel = 'JSON') {
  const text = String(raw ?? '').trim();
  if (!text) return {};
  try {
    return JSON.parse(text);
  } catch {
    throw new Error(`${fieldLabel} 格式无效`);
  }
}

export function buildBalancerDeployPayload({ balancerId, serverId, tag }) {
  const id = Number(balancerId || 0);
  const srvId = Number(serverId || 0);
  const cleanTag = String(tag || '').trim();
  if (id <= 0) throw new Error('请选择有效的负载均衡器');
  if (srvId <= 0) throw new Error('请选择目标服务器');
  if (!cleanTag) throw new Error('请输入部署 Tag');
  return { id, server_id: srvId, tag: cleanTag };
}

export function buildBalancerBatchPayload({ serverId, tag, keysText, count }) {
  const srvId = Number(serverId || 0);
  const cleanTag = String(tag || '').trim();
  const keys = Array.isArray(keysText)
    ? keysText.map((k) => String(k).trim()).filter(Boolean)
    : String(keysText || '')
        .split(/[\n,]+/)
        .map((k) => k.trim())
        .filter(Boolean);
  const cnt = Number(count || keys.length || 0);
  return {
    server_id: srvId,
    tag: cleanTag,
    keys,
    count: Number.isFinite(cnt) && cnt >= 0 ? cnt : 0,
  };
}

export function buildRoutingPresetPayload({ name, rule }) {
  const cleanName = String(name || '').trim();
  if (!cleanName) throw new Error('预设名称不能为空');
  const parsedRule = typeof rule === 'string' ? parseJsonStrict(rule, '路由规则') : (rule || {});
  if (!parsedRule || typeof parsedRule !== 'object' || Array.isArray(parsedRule)) {
    throw new Error('路由规则必须为 JSON 对象');
  }
  return { name: cleanName, rule: parsedRule };
}

export function buildRoutingRuleActionPayload({ serverId, action, index, tag, rule, rules }) {
  const srvId = Number(serverId || 0);
  if (srvId <= 0) throw new Error('服务器 ID 无效');
  const act = String(action || '').trim().toLowerCase();
  if (!['set', 'add', 'delete', 'remove'].includes(act)) {
    throw new Error('不支持的路由规则操作类型');
  }
  const payload = { server_id: srvId, action: act };
  if (act === 'add') {
    payload.rule = typeof rule === 'string' ? parseJsonStrict(rule, '路由规则') : (rule || {});
  } else if (act === 'set') {
    const arr = typeof rules === 'string' ? parseJsonStrict(rules, '规则列表') : (rules || []);
    if (!Array.isArray(arr)) throw new Error('规则列表必须为 JSON 数组');
    payload.rules = arr;
  } else {
    if (index !== undefined && index !== null && index !== '') {
      payload.index = Number(index);
    }
    if (tag) payload.tag = String(tag).trim();
  }
  return payload;
}

export function buildServerGroupPayload({ id = 0, name, serverIds = [] }) {
  const gid = Number(id || 0);
  const cleanName = String(name || '').trim();
  if (gid <= 0 && !cleanName) throw new Error('分组名称不能为空');
  const ids = (Array.isArray(serverIds) ? serverIds : [])
    .map((x) => Number(x))
    .filter((x) => Number.isFinite(x) && x > 0);
  const payload = { name: cleanName, server_ids: ids };
  if (gid > 0) payload.id = gid;
  return payload;
}

export function buildServerSharePayload({
  id = 0,
  serverId = 0,
  label = '',
  allowManageXray = false,
  resetUsage = false,
  limits = null,
}) {
  const cleanLabel = String(label || '').trim();
  const normLimits = limits
    ? {
        traffic_quota_bytes: Number(limits.traffic_quota_bytes || 0),
        traffic_reset_day: Number(limits.traffic_reset_day || 1),
        bandwidth_up_mbps: Number(limits.bandwidth_up_mbps || 0),
        bandwidth_down_mbps: Number(limits.bandwidth_down_mbps || 0),
        max_inbounds: Number(limits.max_inbounds || 0),
        deny_forward: Boolean(limits.deny_forward),
        deny_tunnel: Boolean(limits.deny_tunnel),
        blocked: Boolean(limits.blocked),
      }
    : undefined;

  if (Number(id || 0) > 0) {
    const out = {
      id: Number(id),
      label: cleanLabel,
      reset_usage: Boolean(resetUsage),
    };
    if (normLimits) out.limits = normLimits;
    return out;
  }

  const srvId = Number(serverId || 0);
  if (srvId <= 0) throw new Error('请选择要共享的服务器');
  const out = {
    server_id: srvId,
    label: cleanLabel,
    allow_manage_xray: Boolean(allowManageXray),
  };
  if (normLimits) out.limits = normLimits;
  return out;
}

export function buildFederationPayload({ ownerUrl, shareToken, prefix = '', createGroup = false }) {
  const url = String(ownerUrl || '').trim();
  const token = String(shareToken || '').trim();
  if (!url) throw new Error('请输入主控地址 (owner_url)');
  if (!token) throw new Error('请输入共享令牌 (share_token)');
  return {
    owner_url: url,
    share_token: token,
    prefix: String(prefix || '').trim(),
    create_group: Boolean(createGroup),
  };
}

export function buildServerDnsPayload({ serverId, mode = '', dns = {}, freedomStrategy = '' }) {
  const srvId = Number(serverId || 0);
  if (srvId <= 0) throw new Error('服务器 ID 无效');
  const parsedDns = typeof dns === 'string' ? parseJsonStrict(dns, 'DNS 配置') : (dns || {});
  return {
    server_id: srvId,
    mode: String(mode || '').trim(),
    dns: parsedDns,
    freedom_strategy: String(freedomStrategy || '').trim(),
  };
}

export function buildServerStealModePayload({
  serverId,
  stealMode = '',
  siteType = '',
  siteValue = '',
  realityDest = '',
}) {
  const srvId = Number(serverId || 0);
  if (srvId <= 0) throw new Error('服务器 ID 无效');
  return {
    server_id: srvId,
    steal_mode: String(stealMode || '').trim(),
    site_type: String(siteType || '').trim(),
    site_value: String(siteValue || '').trim(),
    reality_dest: String(realityDest || '').trim(),
  };
}

export function buildServerSitePayload({
  serverId,
  domain = '',
  siteType = '',
  siteValue = '',
  entryMode = '',
  ok = true,
}) {
  const srvId = Number(serverId || 0);
  if (srvId <= 0) throw new Error('服务器 ID 无效');
  return {
    server_id: srvId,
    domain: String(domain || '').trim(),
    site_type: String(siteType || '').trim(),
    site_value: String(siteValue || '').trim(),
    entry_mode: String(entryMode || '').trim(),
    ok: Boolean(ok),
  };
}

export function formatShareStatusBadge(share) {
  if (share?.revoked_at) {
    return { text: '已吊销', cls: 'f3-badge f3-badge-err' };
  }
  if (share?.blocked) {
    return { text: '已封禁', cls: 'f3-badge f3-badge-warn' };
  }
  return { text: '正常', cls: 'f3-badge f3-badge-ok' };
}

export function formatDeployStatusBadge(status) {
  const s = String(status || '').trim().toLowerCase();
  if (s === 'deployed' || s === 'active' || s === 'ok') {
    return { text: '已部署', cls: 'f3-badge f3-badge-ok' };
  }
  if (s === 'error' || s === 'failed') {
    return { text: '异常', cls: 'f3-badge f3-badge-err' };
  }
  return { text: s || '未知', cls: 'f3-badge f3-badge-off' };
}

export function formatUnlockStatusBadge(status) {
  const s = String(status || '').trim().toLowerCase();
  if (s === 'yes' || s === 'unlocked' || s === 'ok' || s === 'available') {
    return { text: '已解锁', cls: 'f3-badge f3-badge-ok' };
  }
  if (s === 'no' || s === 'blocked' || s === 'unavailable') {
    return { text: '未解锁', cls: 'f3-badge f3-badge-err' };
  }
  return { text: s || '未知', cls: 'f3-badge f3-badge-off' };
}

export function formatKeypairSummary(res) {
  const privateKey = String(res?.private_key || res?.privateKey || '');
  const publicKey = String(res?.public_key || res?.publicKey || '');
  return { privateKey, publicKey, valid: Boolean(privateKey && publicKey) };
}
