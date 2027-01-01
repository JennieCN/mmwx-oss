import test from 'node:test';
import assert from 'node:assert/strict';
import crypto from 'node:crypto';
import fs from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { MMClient, MMClientError, toResult } from '../assets/js/mmclient.js';
import { isAuthExpiredError } from '../assets/js/ui.js';
import { writeStoredUser, readStoredUser, clearAuthStorage } from '../assets/js/router.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const JS_ROOT = path.resolve(__dirname, '..', 'assets', 'js');

async function walkJsFiles(dir) {
  const entries = await fs.readdir(dir, { withFileTypes: true });
  const files = [];
  for (const entry of entries) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      files.push(...(await walkJsFiles(full)));
    } else if (entry.isFile() && entry.name.endsWith('.js')) {
      files.push(full);
    }
  }
  return files;
}

test('toResult does not mistake string business "code" fields for non-zero RPC errors', () => {
  const tgBind = toResult({ code: 'bind_abcdef1234', ok: true }, 200);
  assert.equal(tgBind.code, 0);
  assert.equal(tgBind.data.code, 'bind_abcdef1234');

  const invite = toResult({ success: true, code: 'inv_998877' }, 200);
  assert.equal(invite.code, 0);
  assert.equal(invite.data.code, 'inv_998877');

  const numericErr = toResult({ code: 4001, msg: 'business failure' }, 200);
  assert.equal(numericErr.code, 4001);
  assert.equal(numericErr.msg, 'business failure');

  const numericOk = toResult({ code: 0, data: { items: [1] } }, 200);
  assert.equal(numericOk.code, 0);
  assert.deepEqual(numericOk.data, { items: [1] });
});

test('MMClient handshake rejects missing runtime_proof when server advertised runtime_pub_b64', async () => {
  const srvStatic = crypto.generateKeyPairSync('x25519');
  const srvStaticRaw = srvStatic.publicKey.export({ format: 'der', type: 'spki' }).subarray(-32);
  const srvEph = crypto.generateKeyPairSync('x25519');
  const srvEphRaw = srvEph.publicKey.export({ format: 'der', type: 'spki' }).subarray(-32);
  const ed = crypto.generateKeyPairSync('ed25519');
  const edRaw = ed.publicKey.export({ format: 'der', type: 'spki' }).subarray(-32);

  const mockFetch = async (url) => {
    if (String(url).endsWith('/api/securechan/server-info')) {
      return new Response(
        JSON.stringify({
          proto: 'v2',
          server_static_pub_b64: Buffer.from(srvStaticRaw).toString('base64'),
          runtime_pub_b64: Buffer.from(edRaw).toString('base64'),
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      );
    }
    // Stripped runtime_proof (empty string) simulating MITM downgrade
    return new Response(
      JSON.stringify({
        proto: 'v2',
        session_id: 'sid-downgrade-test',
        server_pub_b64: Buffer.from(srvEphRaw).toString('base64'),
        runtime_proof: '',
      }),
      { status: 200, headers: { 'Content-Type': 'application/json' } },
    );
  };

  const client = new MMClient({ baseUrl: 'http://localhost', fetchImpl: mockFetch });
  await assert.rejects(
    () => client.ensureSession(),
    (err) => err instanceof MMClientError && err.code === 'HANDSHAKE_FAILED',
  );
});

test('isAuthExpiredError distinguishes session expiry 401 from wrong-password 401', () => {
  assert.equal(isAuthExpiredError({ httpStatus: 401, message: 'unauthorized' }), true);
  assert.equal(isAuthExpiredError({ httpStatus: 401, message: 'session expired' }), true);
  assert.equal(isAuthExpiredError({ httpStatus: 401, message: '' }), true);

  // Wrong-password / credential-check 401s must NOT log the user out
  assert.equal(isAuthExpiredError({ httpStatus: 401, message: 'invalid current password' }), false);
  assert.equal(isAuthExpiredError({ httpStatus: 401, message: 'invalid password' }), false);
  assert.equal(isAuthExpiredError({ httpStatus: 401, message: 'invalid credentials' }), false);
  assert.equal(isAuthExpiredError({ httpStatus: 401, message: 'invalid 2FA code' }), false);
  assert.equal(isAuthExpiredError({ httpStatus: 401, message: 'invalid or expired 2FA token' }), false);
  assert.equal(isAuthExpiredError({ httpStatus: 401, message: 'invalid recovery code' }), false);
  assert.equal(isAuthExpiredError({ httpStatus: 403, message: 'forbidden' }), false);
  assert.equal(isAuthExpiredError(null), false);
});

test('no frontend JS file contains raw ${OP}!${id} bang-syntax RPC calls or invalid scope: "public"', async () => {
  const files = await walkJsFiles(JS_ROOT);
  assert.ok(files.length >= 30);
  const rawBangRe = /`\$\{[^}]+\}!\$\{[^}]+\}`/;
  const publicScopeRe = /scope\s*:\s*['"]public['"]/;

  for (const file of files) {
    const content = await fs.readFile(file, 'utf8');
    const rel = path.relative(JS_ROOT, file);
    assert.equal(rawBangRe.test(content), false, `Found invalid raw bang-op call in ${rel}`);
    assert.equal(publicScopeRe.test(content), false, `Found invalid scope: 'public' in ${rel}`);
  }
});

test('writeStoredUser preserves avatar_url across partial updates and clearAuthStorage resets cleanly', () => {
  const store = new Map();
  const prevLS = globalThis.localStorage;
  globalThis.localStorage = {
    getItem: (k) => (store.has(k) ? store.get(k) : null),
    setItem: (k, v) => store.set(k, String(v)),
    removeItem: (k) => store.delete(k),
  };
  try {
    writeStoredUser({
      username: 'alice',
      nickname: 'Alice',
      email: 'alice@example.com',
      avatar_url: 'https://example.com/a.png',
      role: 'admin',
    });
    const refreshed = writeStoredUser({ username: 'alice', role: 'admin' });
    assert.equal(refreshed.avatar_url, 'https://example.com/a.png');
    assert.equal(refreshed.nickname, 'Alice');
    assert.equal(readStoredUser().avatar_url, 'https://example.com/a.png');

    const mockClient = { token: 'tok-xyz' };
    clearAuthStorage(mockClient);
    assert.equal(mockClient.token, '');
    assert.equal(readStoredUser(), null);
  } finally {
    if (prevLS === undefined) delete globalThis.localStorage;
    else globalThis.localStorage = prevLS;
  }
});
