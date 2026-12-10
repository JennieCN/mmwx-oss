// rpc-recovery.js —— 运行时安全通道握手失败与会话失效自动恢复（H4）
//
// 不修改冻结的 mmclient.js 本体，在调用层外包一层恢复与串行化逻辑：
// 1. 识别握手/会话失效类 MMClientError（412、HANDSHAKE_FAILED、SECURE_CHANNEL_REQUIRED、
//    DECRYPT_FAILED、REPLAY_DETECTED，以及 400/401/403 中明确指向会话/握手/重放的错误）；
// 2. 清理本地会话与缓存的 server-info（_serverInfo / session / _handshakePromise）；
// 3. 重新 ensureSession 并重放原请求一次（仅一次，防止无限重试循环）；
// 4. 保持串行队列语义，避免并发 RPC 乱序触发 replay detected。

const RECOVERABLE_CODES = new Set([
  'HANDSHAKE_FAILED',
  'SESSION_EXPIRED',
  'SECURE_CHANNEL_REQUIRED',
  'DECRYPT_FAILED',
  'REPLAY_DETECTED',
]);

const RECOVERABLE_MSG_RE = /(handshake|runtime_proof|session[\s_-]*expired|secure[\s_-]*channel|decrypt[\s_-]*failed|envelope\s+(decryption\s+failed|too\s+short)|unsupported\s+envelope|replay)/i;

/**
 * 判断 RPC 错误是否属于可自动恢复的握手/安全通道会话失效错误。
 * 普通业务 400 参数校验错误、401 账号密码/凭据失效、403 权限不足、404/429/5xx 等均返回 false。
 */
export function isRecoverableRpcError(err) {
  if (!err || typeof err !== 'object') return false;

  const code = typeof err.code === 'string' ? err.code.toUpperCase() : '';
  const status = typeof err.status === 'string' ? err.status.toUpperCase() : '';
  if (RECOVERABLE_CODES.has(code) || RECOVERABLE_CODES.has(status)) {
    return true;
  }

  const httpStatus = Number(err.httpStatus || 0);
  const message = typeof err.message === 'string' ? err.message : '';

  if (httpStatus === 412) {
    return true;
  }

  if (httpStatus === 400 || httpStatus === 401 || httpStatus === 403) {
    return RECOVERABLE_MSG_RE.test(message);
  }

  if (err.name === 'MMClientError' && RECOVERABLE_MSG_RE.test(message)) {
    return true;
  }

  return false;
}

/**
 * 清理 MMClient 本地缓存的安全通道会话与服务端公钥信息，
 * 使下一次 ensureSession() 重新拉取 /api/securechan/server-info 并建立全新握手。
 */
export function resetClientSession(client) {
  if (!client || typeof client !== 'object') return;
  if (typeof client.resetSession === 'function') {
    client.resetSession();
  }
  client.session = null;
  client._serverInfo = null;
  client._handshakePromise = null;
}

/**
 * 为单次 RPC 调用函数包装一次自动会话恢复：
 * 首次调用抛出可恢复错误 → 清本地会话 → ensureSession() → 仅重放原请求一次。
 * 不可恢复错误或二次失败均直接抛出，不陷入无限循环。
 */
export function withSessionRecovery(client, wrappedCall) {
  if (typeof wrappedCall !== 'function') {
    throw new TypeError('wrappedCall must be a function');
  }

  return async function recoveredCall(...args) {
    try {
      return await wrappedCall(...args);
    } catch (err) {
      if (!isRecoverableRpcError(err)) {
        throw err;
      }
      resetClientSession(client);
      if (client && typeof client.ensureSession === 'function') {
        await client.ensureSession();
      }
      return await wrappedCall(...args);
    }
  };
}

/**
 * 在 MMClient 实例上安装：
 * 1. ensureSession 的陈旧 _serverInfo 单次恢复（仅当此前已缓存 _serverInfo 且握手报可恢复错误时清缓存重试一次）；
 * 2. client.call 的串行队列 + 单次会话恢复包装。
 * 不改动 mmclient.js 原型与冻结实现。
 */
export function installClientRecovery(client) {
  if (!client || typeof client !== 'object') return client;

  if (typeof client.ensureSession === 'function') {
    const origEnsureSession = client.ensureSession.bind(client);
    client.ensureSession = async () => {
      const hadCachedServerInfo = Boolean(client._serverInfo);
      try {
        return await origEnsureSession();
      } catch (err) {
        if (!hadCachedServerInfo || !isRecoverableRpcError(err)) {
          throw err;
        }
        resetClientSession(client);
        return await origEnsureSession();
      }
    };
  }

  if (typeof client.call === 'function') {
    const origCall = client.call.bind(client);
    const recoveredCall = withSessionRecovery(client, origCall);
    // 串行化加密 RPC 调用，避免 Promise.all 并发请求乱序到达后端触发 replay detected
    let callQueue = Promise.resolve();
    client.call = (...args) => {
      const next = callQueue.then(
        () => recoveredCall(...args),
        () => recoveredCall(...args),
      );
      callQueue = next.catch(() => {});
      return next;
    };
  }

  return client;
}
