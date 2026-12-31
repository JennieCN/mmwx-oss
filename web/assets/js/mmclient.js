// mmclient.js —— 浏览器端 securechan v2 + RPC 传输层
//
// 对外 API 契约（页面层只依赖以下接口，不得绕过直连 fetch）：
//   export const PUBLIC_OPS = new Set([...])
//   export class MMClientError extends Error { code, status, httpStatus }
//   export class MMClient {
//     constructor(opts?)              // { baseUrl?, audience?, tokenGetter?, tokenSetter?, fetchImpl? }
//     async ensureSession()           // 需要时重新握手并派生会话密钥
//     async call(op, payload?, opts?) // 加密 RPC：admin op → POST /api/v3；user op → POST /api/v3u
//     async selfTest()                // 握手 + 加密往返自检
//     get token()                     // 当前登录令牌（43 字符 base64url）
//     set token(value)                // 更新当前登录令牌
//   }

import { generateKeyPair as jsGenerateX25519, x25519 as jsX25519 } from './crypto/x25519.js';
import { hkdfSha256 as jsHkdfSha256 } from './crypto/hkdf.js';

export const PUBLIC_OPS = new Set([
  '6aef8420eb880008', // setup-status
  'af571db73f44f298', // setup-create-admin
  '28ec3383085586ea', // login
  '88f9f1a33527490e', // user-nodes
  '8f8d888d1bdccacd', // user-settings
  'af27c2a2aa96215b',
  'd3667e1b9632610e',
  'e267e7b0d144409f',
  'e84a3c1a795d55be', // captcha-config
  '1e9a7bc3bbac9b61', // branding
  '178178240b76b6b5',
  '1cc154aa90bce5bd',
  '8d636507a61793fa',
]);

const textEncoder = new TextEncoder();
const textDecoder = new TextDecoder();

export class MMClientError extends Error {
  constructor(message, { code = 0, status = 0, httpStatus = 0 } = {}) {
    super(message);
    this.name = 'MMClientError';
    this.code = code;
    this.status = status;
    this.httpStatus = httpStatus;
  }
}

export function base64Encode(bytes) {
  let bin = '';
  const chunkSize = 0x8000;
  for (let i = 0; i < bytes.length; i += chunkSize) {
    bin += String.fromCharCode(...bytes.subarray(i, i + chunkSize));
  }
  return btoa(bin);
}

export function base64Decode(b64) {
  if (typeof b64 !== 'string') {
    throw new MMClientError('invalid base64 input', {
      code: 'DECRYPT_FAILED',
      status: 'DECRYPT_FAILED',
    });
  }
  const clean = b64.trim();
  try {
    const bin = atob(clean);
    const out = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i++) {
      out[i] = bin.charCodeAt(i);
    }
    return out;
  } catch {
    throw new MMClientError('invalid base64 encoding', {
      code: 'DECRYPT_FAILED',
      status: 'DECRYPT_FAILED',
    });
  }
}

function decodeBase64Url(b64url) {
  if (typeof b64url !== 'string' || !b64url || !/^[A-Za-z0-9\-_]+=*$/.test(b64url)) {
    throw new Error('invalid base64url');
  }
  if (b64url.length % 4 === 1) {
    throw new Error('invalid base64url length');
  }
  let b64 = b64url.replace(/-/g, '+').replace(/_/g, '/');
  while (b64.length % 4 !== 0) {
    b64 += '=';
  }
  const bin = atob(b64);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) {
    out[i] = bin.charCodeAt(i);
  }
  return out;
}

/**
 * Parse "<16hex>" or "<16hex>!<base64url(JSON)>" matching internal/rpc/rpc.go ParseOpcode.
 */
export function parseOpcodeWithBang(raw) {
  if (typeof raw !== 'string') {
    return { valid: false, op16: '', bangParams: null };
  }
  const s = raw.trim();
  if (s.length < 16) {
    return { valid: false, op16: '', bangParams: null };
  }
  const opPart = s.slice(0, 16);
  if (!/^[0-9a-fA-F]{16}$/.test(opPart)) {
    return { valid: false, op16: '', bangParams: null };
  }
  const op16 = opPart.toLowerCase();
  if (s.length === 16) {
    return { valid: true, op16, bangParams: null };
  }
  if (s[16] !== '!') {
    return { valid: false, op16: '', bangParams: null };
  }
  const b64Part = s.slice(17);
  if (!b64Part) {
    return { valid: false, op16: '', bangParams: null };
  }
  try {
    const decodedBytes = decodeBase64Url(b64Part);
    const jsonText = textDecoder.decode(decodedBytes);
    const bangParams = JSON.parse(jsonText);
    return { valid: true, op16, bangParams };
  } catch {
    return { valid: false, op16: '', bangParams: null };
  }
}

export function buildNonce(baseIV, seq) {
  if (!(baseIV instanceof Uint8Array) || baseIV.length !== 12) {
    throw new TypeError('baseIV must be a 12-byte Uint8Array');
  }
  const seqBig = typeof seq === 'bigint' ? seq : BigInt(seq);
  const nonce = new Uint8Array(12);
  nonce.set(baseIV, 0);
  const seqBuf = new Uint8Array(8);
  new DataView(seqBuf.buffer).setBigUint64(0, seqBig, false);
  for (let i = 0; i < 8; i++) {
    nonce[4 + i] ^= seqBuf[i];
  }
  return nonce;
}

function getSubtle() {
  return globalThis.crypto && globalThis.crypto.subtle ? globalThis.crypto.subtle : null;
}

function isAllZero(bytes) {
  let acc = 0;
  for (let i = 0; i < bytes.length; i++) {
    acc |= bytes[i];
  }
  return acc === 0;
}

async function generateClientX25519() {
  const subtle = getSubtle();
  if (subtle) {
    try {
      const kp = await subtle.generateKey({ name: 'X25519' }, true, ['deriveBits']);
      const pubRaw = new Uint8Array(await subtle.exportKey('raw', kp.publicKey));
      return {
        publicKey: pubRaw,
        async ecdh(peerPubBytes) {
          const peerKey = await subtle.importKey('raw', peerPubBytes, { name: 'X25519' }, false, []);
          const bits = await subtle.deriveBits({ name: 'X25519', public: peerKey }, kp.privateKey, 256);
          const shared = new Uint8Array(bits);
          if (isAllZero(shared)) {
            throw new Error('X25519 shared secret is all zeros');
          }
          return shared;
        },
      };
    } catch {
      // Fall back to pure JS X25519 when WebCrypto X25519 is unavailable.
    }
  }
  const kp = jsGenerateX25519();
  return {
    publicKey: kp.publicKey,
    async ecdh(peerPubBytes) {
      return jsX25519(kp.privateKey, peerPubBytes);
    },
  };
}

export async function deriveSessionKeys(ssEph, ssStatic, clientPub, serverEphPub, sessionId, { forceJs = false } = {}) {
  const ikm = new Uint8Array(64);
  ikm.set(ssEph, 0);
  ikm.set(ssStatic, 32);

  const salt = new Uint8Array(64);
  salt.set(clientPub, 0);
  salt.set(serverEphPub, 32);

  const info = textEncoder.encode(`securechan-v2\n${sessionId}`);

  let okm = null;
  const subtle = getSubtle();
  if (!forceJs && subtle) {
    try {
      const baseKey = await subtle.importKey('raw', ikm, 'HKDF', false, ['deriveBits']);
      const bits = await subtle.deriveBits(
        { name: 'HKDF', hash: 'SHA-256', salt, info },
        baseKey,
        88 * 8,
      );
      okm = new Uint8Array(bits);
    } catch {
      okm = null;
    }
  }
  if (!okm) {
    okm = jsHkdfSha256(ikm, salt, info, 88);
  }

  return {
    c2sKeyBytes: okm.slice(0, 32),
    s2cKeyBytes: okm.slice(32, 64),
    c2sIV: okm.slice(64, 76),
    s2cIV: okm.slice(76, 88),
  };
}

export async function importAesGcmKey(keyBytes, usages) {
  const subtle = getSubtle();
  if (!subtle) {
    throw new MMClientError('WebCrypto AES-GCM is required', {
      code: 'CRYPTO_UNAVAILABLE',
      status: 'CRYPTO_UNAVAILABLE',
    });
  }
  return subtle.importKey('raw', keyBytes, { name: 'AES-GCM' }, false, usages);
}

export async function sealEnvelope(c2sKey, c2sIV, seq, plaintextBytes) {
  const subtle = getSubtle();
  const seqBig = typeof seq === 'bigint' ? seq : BigInt(seq);
  const nonce = buildNonce(c2sIV, seqBig);
  const ctBuf = await subtle.encrypt(
    { name: 'AES-GCM', iv: nonce, tagLength: 128 },
    c2sKey,
    plaintextBytes,
  );
  const ct = new Uint8Array(ctBuf);
  const out = new Uint8Array(9 + ct.length);
  out[0] = 0x01;
  new DataView(out.buffer).setBigUint64(1, seqBig, false);
  out.set(ct, 9);
  return base64Encode(out);
}

export async function openEnvelope(s2cKey, s2cIV, b64Body, httpStatus = 0) {
  const raw = base64Decode(b64Body);
  if (raw.length < 25) {
    throw new MMClientError(`envelope too short (${raw.length} bytes)`, {
      code: 'DECRYPT_FAILED',
      status: 'DECRYPT_FAILED',
      httpStatus,
    });
  }
  if (raw[0] !== 0x01) {
    throw new MMClientError(`unsupported envelope version 0x${raw[0].toString(16)}`, {
      code: 'DECRYPT_FAILED',
      status: 'DECRYPT_FAILED',
      httpStatus,
    });
  }
  const view = new DataView(raw.buffer, raw.byteOffset, raw.byteLength);
  const seq = view.getBigUint64(1, false);
  const nonce = buildNonce(s2cIV, seq);
  const subtle = getSubtle();
  try {
    const ptBuf = await subtle.decrypt(
      { name: 'AES-GCM', iv: nonce, tagLength: 128 },
      s2cKey,
      raw.subarray(9),
    );
    return { seq, plaintext: new Uint8Array(ptBuf) };
  } catch {
    throw new MMClientError('envelope decryption failed', {
      code: 'DECRYPT_FAILED',
      status: 'DECRYPT_FAILED',
      httpStatus,
    });
  }
}

export function toResult(json, httpStatus = 200) {
  if (json && typeof json === 'object' && !Array.isArray(json)) {
    if ('code' in json && typeof json.code === 'number') {
      return {
        code: json.code,
        msg: json.msg || '',
        data: 'data' in json ? json.data : json,
        raw: json,
      };
    }
    if ('error' in json) {
      return {
        code: httpStatus,
        msg: json.error || '',
        data: json,
        raw: json,
      };
    }
    return {
      code: 0,
      msg: json.msg || '',
      data: 'data' in json ? json.data : json,
      raw: json,
    };
  }
  return { code: 0, msg: '', data: json, raw: json };
}

async function verifyRuntimeProofOptional(runtimePubBytes, runtimeProofB64, { sessionId, clientPubB64, serverPubB64, audience }) {
  const subtle = getSubtle();
  if (!subtle || !runtimePubBytes) {
    return;
  }
  let edKey;
  try {
    edKey = await subtle.importKey('raw', runtimePubBytes, { name: 'Ed25519' }, false, ['verify']);
  } catch {
    // WebCrypto Ed25519 not supported in this runtime; skip without blocking handshake.
    return;
  }
  if (!runtimeProofB64 || typeof runtimeProofB64 !== 'string') {
    throw new MMClientError('missing runtime_proof signature', {
      code: 'HANDSHAKE_FAILED',
      status: 'HANDSHAKE_FAILED',
      httpStatus: 200,
    });
  }
  let sigBytes;
  try {
    sigBytes = base64Decode(runtimeProofB64);
  } catch {
    throw new MMClientError('invalid runtime_proof encoding', {
      code: 'HANDSHAKE_FAILED',
      status: 'HANDSHAKE_FAILED',
      httpStatus: 200,
    });
  }
  const msg = textEncoder.encode(`mmwx-runtime-proof-v1\n${sessionId}\n${clientPubB64}\n${serverPubB64}\n${audience}`);
  const ok = await subtle.verify('Ed25519', edKey, sigBytes, msg);
  if (!ok) {
    throw new MMClientError('runtime_proof signature verification failed', {
      code: 'HANDSHAKE_FAILED',
      status: 'HANDSHAKE_FAILED',
      httpStatus: 200,
    });
  }
}

export class MMClient {
  constructor(opts = {}) {
    this.baseUrl = (opts.baseUrl || '').replace(/\/+$/, '');
    this.audience = opts.audience || 'web-console';
    this._memToken = '';
    this.tokenGetter = opts.tokenGetter || (() => {
      if (typeof window !== 'undefined' && typeof localStorage !== 'undefined') {
        return localStorage.getItem('mmwx_token') || '';
      }
      return this._memToken;
    });
    this.tokenSetter = opts.tokenSetter || ((t) => {
      if (typeof window !== 'undefined' && typeof localStorage !== 'undefined') {
        if (t) localStorage.setItem('mmwx_token', t);
        else localStorage.removeItem('mmwx_token');
      } else {
        this._memToken = t || '';
      }
    });
    this._fetch = opts.fetchImpl || globalThis.fetch.bind(globalThis);
    this._serverInfo = null;
    this._handshakePromise = null;
    this.session = null;
  }

  get token() {
    return this.tokenGetter();
  }

  set token(value) {
    this.tokenSetter(value);
  }

  async _fetchServerInfo() {
    if (this._serverInfo) {
      return this._serverInfo;
    }
    const resp = await this._fetch(`${this.baseUrl}/api/securechan/server-info`, {
      method: 'GET',
      cache: 'no-store',
    });
    if (!resp.ok) {
      throw new MMClientError(`server-info failed (${resp.status})`, {
        code: resp.status,
        status: resp.status,
        httpStatus: resp.status,
      });
    }
    const data = await resp.json();
    const serverStaticPub = base64Decode(data.server_static_pub_b64);
    const runtimePub = data.runtime_pub_b64 ? base64Decode(data.runtime_pub_b64) : null;
    this._serverInfo = {
      proto: data.proto || 'v2',
      serverStaticPub,
      runtimePub,
    };
    return this._serverInfo;
  }

  async _doHandshake() {
    const serverInfo = await this._fetchServerInfo();
    const clientKp = await generateClientX25519();
    const clientPubB64 = base64Encode(clientKp.publicKey);

    const resp = await this._fetch(`${this.baseUrl}/api/securechan/handshake`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        client_pub_b64: clientPubB64,
        audience: this.audience,
        proto: 'v2',
      }),
    });
    if (!resp.ok) {
      let msg = `handshake failed (${resp.status})`;
      try {
        const errJson = await resp.json();
        if (errJson && errJson.error) msg = errJson.error;
      } catch {
        // Ignore JSON parse errors on error response.
      }
      throw new MMClientError(msg, {
        code: resp.status,
        status: resp.status,
        httpStatus: resp.status,
      });
    }

    const hs = await resp.json();
    const serverEphPub = base64Decode(hs.server_pub_b64);
    const sessionId = hs.session_id;

    await verifyRuntimeProofOptional(serverInfo.runtimePub, hs.runtime_proof, {
      sessionId,
      clientPubB64,
      serverPubB64: hs.server_pub_b64,
      audience: this.audience,
    });

    const ssEph = await clientKp.ecdh(serverEphPub);
    const ssStatic = await clientKp.ecdh(serverInfo.serverStaticPub);
    const derived = await deriveSessionKeys(
      ssEph,
      ssStatic,
      clientKp.publicKey,
      serverEphPub,
      sessionId,
    );

    const [c2sKey, s2cKey] = await Promise.all([
      importAesGcmKey(derived.c2sKeyBytes, ['encrypt']),
      importAesGcmKey(derived.s2cKeyBytes, ['decrypt']),
    ]);

    this.session = {
      sessionId,
      serverEphPub,
      c2sKey,
      s2cKey,
      c2sIV: derived.c2sIV,
      s2cIV: derived.s2cIV,
      sendSeq: 0n,
      recvSeq: 0n,
    };
    return this.session;
  }

  async ensureSession() {
    if (this.session) {
      return this.session;
    }
    if (this._handshakePromise) {
      return this._handshakePromise;
    }
    this._handshakePromise = this._doHandshake().finally(() => {
      this._handshakePromise = null;
    });
    return this._handshakePromise;
  }

  async call(op, payload = null, opts = {}) {
    return this._callInternal(op, payload, opts, false);
  }

  async _callInternal(op, payload, opts, replayed) {
    const sess = await this.ensureSession();

    const parsed = parseOpcodeWithBang(op);
    const op16 = parsed.valid ? parsed.op16 : '';
    const scope = opts.scope || (PUBLIC_OPS.has(op16) ? 'user' : 'admin');
    const endpoint = scope === 'user' ? '/api/v3u' : '/api/v3';

    sess.sendSeq += 1n;
    const seq = sess.sendSeq;

    const envelopeObj = {
      op,
      payload: payload === undefined ? null : payload,
      p: opts.p === undefined ? null : opts.p,
      q: opts.q === undefined ? null : opts.q,
    };
    const plaintextBytes = textEncoder.encode(JSON.stringify(envelopeObj));
    const sealedB64 = await sealEnvelope(sess.c2sKey, sess.c2sIV, seq, plaintextBytes);

    const headers = {
      'X-Secure-Channel': 'v1',
      'X-Session-Id': sess.sessionId,
      'Content-Type': 'text/plain;charset=UTF-8',
    };
    const tok = this.token;
    if (tok) {
      headers['MM-Authorization'] = tok;
    }

    const resp = await this._fetch(`${this.baseUrl}${endpoint}`, {
      method: 'POST',
      headers,
      body: sealedB64,
    });

    const respText = await resp.text();
    const expiredHeader = resp.headers.get('X-Secure-Channel-Expired') === '1';
    const staleHeader = resp.headers.get('X-Client-Stale') === '1';

    if (resp.status === 412 && expiredHeader) {
      if (!replayed) {
        this.session = null;
        return this._callInternal(op, payload, opts, true);
      }
      throw new MMClientError('secure channel session expired', {
        code: 'session_expired',
        status: 'session_expired',
        httpStatus: 412,
      });
    }

    if (resp.status === 403) {
      let errBody = null;
      try {
        errBody = JSON.parse(respText);
      } catch {
        errBody = null;
      }
      if (errBody && errBody.code === 'SECURE_CHANNEL_REQUIRED') {
        if (!replayed) {
          this.session = null;
          return this._callInternal(op, payload, opts, true);
        }
        throw new MMClientError(errBody.error || 'secure channel required', {
          code: 'SECURE_CHANNEL_REQUIRED',
          status: 'SECURE_CHANNEL_REQUIRED',
          httpStatus: 403,
        });
      }
    }

    if (resp.status === 400) {
      let isPlainDecryptError = respText.trim().startsWith('decrypt failed');
      if (!isPlainDecryptError) {
        // Server writes plaintext on decrypt failure and encrypted envelope on JSON payload error.
        try {
          JSON.parse(respText);
        } catch {
          // If it's not valid JSON and also not a valid envelope, treat as transport/decrypt error.
          try {
            base64Decode(respText);
          } catch {
            isPlainDecryptError = true;
          }
        }
      }
      if (isPlainDecryptError) {
        if (!replayed) {
          this.session = null;
          return this._callInternal(op, payload, opts, true);
        }
        throw new MMClientError(respText.trim() || 'decrypt failed', {
          code: 'DECRYPT_FAILED',
          status: 'DECRYPT_FAILED',
          httpStatus: 400,
        });
      }
    }

    const { seq: recvSeq, plaintext } = await openEnvelope(
      sess.s2cKey,
      sess.s2cIV,
      respText,
      resp.status,
    );
    if (recvSeq <= sess.recvSeq) {
      throw new MMClientError(`replay detected: seq ${recvSeq} <= ${sess.recvSeq}`, {
        code: 'REPLAY_DETECTED',
        status: 'REPLAY_DETECTED',
        httpStatus: resp.status,
      });
    }
    sess.recvSeq = recvSeq;

    let json;
    try {
      json = JSON.parse(textDecoder.decode(plaintext));
    } catch {
      throw new MMClientError('invalid JSON in decrypted RPC response', {
        code: 'DECRYPT_FAILED',
        status: 'DECRYPT_FAILED',
        httpStatus: resp.status,
      });
    }

    if (resp.status === 404 && staleHeader) {
      throw new MMClientError(json.error || json.msg || 'not found', {
        code: 'CLIENT_STALE',
        status: 'CLIENT_STALE',
        httpStatus: 404,
      });
    }

    if (resp.status === 401) {
      throw new MMClientError(json.error || json.msg || 'unauthorized', {
        code: 401,
        status: 401,
        httpStatus: 401,
      });
    }

    if (resp.status === 429) {
      throw new MMClientError(json.error || json.msg || 'too many requests', {
        code: 429,
        status: 429,
        httpStatus: 429,
      });
    }

    if (resp.status >= 400) {
      const code = json && 'code' in json ? json.code : resp.status;
      throw new MMClientError((json && (json.error || json.msg)) || `HTTP ${resp.status}`, {
        code,
        status: code,
        httpStatus: resp.status,
      });
    }

    return toResult(json, resp.status);
  }

  async selfTest() {
    const sess = await this.ensureSession();
    const res = await this.call('6aef8420eb880008', {}, { scope: 'user' });
    return {
      ok: res.code === 0,
      sessionId: sess.sessionId,
      setupStatus: res.data,
    };
  }
}
