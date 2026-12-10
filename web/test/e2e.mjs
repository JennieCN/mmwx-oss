import assert from 'node:assert/strict';
import crypto from 'node:crypto';
import { MMClient, MMClientError, buildNonce } from '../assets/js/mmclient.js';

const BASE_URL = (process.env.MMWX_BASE_URL || 'http://127.0.0.1:12897').replace(/\/+$/, '');
const AUDIENCE = 'web-console';

const results = [];
function record(name, ok, detail = '') {
  results.push({ name, ok, detail });
  console.log(`[${ok ? 'PASS' : 'FAIL'}] ${name}${detail ? ` — ${detail}` : ''}`);
}

function nodeSeal(key, baseIV, seqBig, obj) {
  const plaintext = Buffer.from(JSON.stringify(obj), 'utf8');
  const nonce = buildNonce(baseIV, seqBig);
  const cipher = crypto.createCipheriv('aes-256-gcm', key, nonce);
  const ct = Buffer.concat([cipher.update(plaintext), cipher.final()]);
  const tag = cipher.getAuthTag();
  const hdr = Buffer.alloc(9);
  hdr[0] = 0x01;
  hdr.writeBigUInt64BE(seqBig, 1);
  return Buffer.concat([hdr, ct, tag]).toString('base64');
}

function nodeOpen(key, baseIV, b64) {
  const raw = Buffer.from(b64.trim(), 'base64');
  assert.equal(raw[0], 0x01);
  const seq = raw.readBigUInt64BE(1);
  const nonce = buildNonce(baseIV, seq);
  const tag = raw.subarray(raw.length - 16);
  const ct = raw.subarray(9, raw.length - 16);
  const decipher = crypto.createDecipheriv('aes-256-gcm', key, nonce);
  decipher.setAuthTag(tag);
  const pt = Buffer.concat([decipher.update(ct), decipher.final()]);
  return { seq, json: JSON.parse(pt.toString('utf8')) };
}

async function rawRpc(session, endpoint, op, payload, token = '') {
  session.sendSeq += 1n;
  const body = nodeSeal(session.c2sKey, session.c2sIV, session.sendSeq, { op, payload });
  const headers = {
    'X-Secure-Channel': 'v1',
    'X-Session-Id': session.sessionId,
    'Content-Type': 'text/plain;charset=UTF-8',
  };
  if (token) headers['MM-Authorization'] = token;
  const resp = await fetch(`${BASE_URL}${endpoint}`, {
    method: 'POST',
    headers,
    body,
  });
  const text = await resp.text();
  const opened = nodeOpen(session.s2cKey, session.s2cIV, text);
  assert.ok(opened.seq > session.recvSeq, 'S2C seq must strictly increase');
  session.recvSeq = opened.seq;
  return { status: resp.status, json: opened.json };
}

function rawX25519PubToKeyObject(raw32) {
  // X25519 SPKI prefix: 30 2a 30 05 06 03 2b 65 6e 03 21 00
  const prefix = Buffer.from('302a300506032b656e032100', 'hex');
  return crypto.createPublicKey({ key: Buffer.concat([prefix, raw32]), format: 'der', type: 'spki' });
}

function rawEd25519PubToKeyObject(raw32) {
  // Ed25519 SPKI prefix: 30 2a 30 05 06 03 2b 65 70 03 21 00
  const prefix = Buffer.from('302a300506032b6570032100', 'hex');
  return crypto.createPublicKey({ key: Buffer.concat([prefix, raw32]), format: 'der', type: 'spki' });
}

async function main() {
  // 1. server-info
  const siResp = await fetch(`${BASE_URL}/api/securechan/server-info`);
  assert.equal(siResp.status, 200);
  const si = await siResp.json();
  assert.equal(si.proto, 'v2');
  const serverStaticPubRaw = Buffer.from(si.server_static_pub_b64, 'base64');
  const runtimePubRaw = Buffer.from(si.runtime_pub_b64, 'base64');
  assert.equal(serverStaticPubRaw.length, 32);
  assert.equal(runtimePubRaw.length, 32);
  record('server-info', true, `HTTP ${siResp.status}, proto=${si.proto}`);

  // 2. handshake (node:crypto X25519 + Ed25519 runtime_proof + HKDF)
  const clientKp = crypto.generateKeyPairSync('x25519');
  const clientPubSpki = clientKp.publicKey.export({ format: 'der', type: 'spki' });
  const clientPubRaw = clientPubSpki.subarray(clientPubSpki.length - 32);
  const clientPubB64 = clientPubRaw.toString('base64');

  const hsResp = await fetch(`${BASE_URL}/api/securechan/handshake`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ client_pub_b64: clientPubB64, audience: AUDIENCE, proto: 'v2' }),
  });
  assert.equal(hsResp.status, 200);
  const hs = await hsResp.json();
  assert.equal(hs.proto, 'v2');
  assert.ok(hs.session_id);

  // Verify Ed25519 runtime_proof
  const proofMsg = Buffer.from(
    `mmwx-runtime-proof-v1\n${hs.session_id}\n${clientPubB64}\n${hs.server_pub_b64}\n${AUDIENCE}`,
    'utf8',
  );
  const proofOk = crypto.verify(
    null,
    proofMsg,
    rawEd25519PubToKeyObject(runtimePubRaw),
    Buffer.from(hs.runtime_proof, 'base64'),
  );
  assert.equal(proofOk, true);

  const serverEphPubRaw = Buffer.from(hs.server_pub_b64, 'base64');
  const ssEph = crypto.diffieHellman({
    privateKey: clientKp.privateKey,
    publicKey: rawX25519PubToKeyObject(serverEphPubRaw),
  });
  const ssStatic = crypto.diffieHellman({
    privateKey: clientKp.privateKey,
    publicKey: rawX25519PubToKeyObject(serverStaticPubRaw),
  });
  const okm = Buffer.from(
    crypto.hkdfSync(
      'sha256',
      Buffer.concat([ssEph, ssStatic]),
      Buffer.concat([clientPubRaw, serverEphPubRaw]),
      Buffer.from(`securechan-v2\n${hs.session_id}`, 'utf8'),
      88,
    ),
  );
  const session = {
    sessionId: hs.session_id,
    c2sKey: okm.subarray(0, 32),
    s2cKey: okm.subarray(32, 64),
    c2sIV: new Uint8Array(okm.subarray(64, 76)),
    s2cIV: new Uint8Array(okm.subarray(76, 88)),
    sendSeq: 0n,
    recvSeq: 0n,
  };
  record('handshake', true, `HTTP 200, session_id=${hs.session_id}, runtime_proof=OK`);

  // 3. setup-status
  const setupStatus = await rawRpc(session, '/api/v3u', '6aef8420eb880008', {});
  assert.equal(setupStatus.status, 200);
  record('setup-status', true, `HTTP 200, needs_setup=${setupStatus.json.needs_setup}`);

  // 4. setup-create-admin if needed
  const adminUser = 'f1admin';
  const adminPass = 'F1TestPass!2026';
  if (setupStatus.json.needs_setup) {
    const created = await rawRpc(session, '/api/v3u', 'af571db73f44f298', {
      username: adminUser,
      password: adminPass,
      nickname: 'F1 Admin',
      email: 'f1@example.com',
    });
    assert.equal(created.status, 201);
    record('setup-create-admin', true, `HTTP 201, username=${created.json.username}`);
  } else {
    record('setup-create-admin', true, 'skipped (already initialized)');
  }

  // 5. authenticated op without token -> 401
  const unauthRes = await rawRpc(session, '/api/v3u', '88f9f1a33527490e', {});
  assert.equal(unauthRes.status, 401);
  record('auth-guard-401', true, `HTTP 401 without token (${unauthRes.json.msg || unauthRes.json.error})`);

  // 6. login -> 200 + 43-char base64url token
  const loginRes = await rawRpc(session, '/api/v3u', '28ec3383085586ea', {
    username: adminUser,
    password: adminPass,
  });
  assert.equal(loginRes.status, 200);
  assert.equal(loginRes.json.token.length, 43);
  const token = loginRes.json.token;
  record('login', true, `HTTP 200, token_len=${token.length}, role=${loginRes.json.role}`);

  // 7. authenticated op with token -> 200
  const nodesRes = await rawRpc(session, '/api/v3u', '88f9f1a33527490e', {}, token);
  assert.equal(nodesRes.status, 200);
  assert.ok(Array.isArray(nodesRes.json.nodes));
  record('auth-call-200', true, `HTTP 200, nodes=${nodesRes.json.nodes.length}`);

  // 8. MMClient full roundtrip (selfTest + authenticated call + 401 check)
  const client = new MMClient({ baseUrl: BASE_URL });
  const st = await client.selfTest();
  assert.equal(st.ok, true);
  await assert.rejects(
    () => client.call('88f9f1a33527490e', {}, { scope: 'user' }),
    (err) => err instanceof MMClientError && err.httpStatus === 401,
  );
  client.token = token;
  const mmNodes = await client.call('88f9f1a33527490e', {}, { scope: 'user' });
  assert.equal(mmNodes.code, 0);
  assert.ok(Array.isArray(mmNodes.data.nodes));
  record('mmclient-roundtrip', true, `selfTest OK, 401/200 OK, session=${st.sessionId}`);
}

main().catch((err) => {
  record('e2e-unexpected-error', false, err?.stack || String(err));
  process.exitCode = 1;
});
