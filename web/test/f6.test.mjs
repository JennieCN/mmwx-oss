import test from 'node:test';
import assert from 'node:assert/strict';

import { MMClientError } from '../assets/js/mmclient.js';
import {
  isRecoverableRpcError,
  resetClientSession,
  withSessionRecovery,
  installClientRecovery,
} from '../assets/js/rpc-recovery.js';

test('isRecoverableRpcError distinguishes session/handshake errors from business/fatal errors', () => {
  // Recoverable errors
  assert.equal(
    isRecoverableRpcError(new MMClientError('runtime_proof signature verification failed', {
      code: 'HANDSHAKE_FAILED',
      status: 'HANDSHAKE_FAILED',
      httpStatus: 200,
    })),
    true,
  );
  assert.equal(
    isRecoverableRpcError(new MMClientError('secure channel session expired', {
      code: 'session_expired',
      status: 'session_expired',
      httpStatus: 412,
    })),
    true,
  );
  assert.equal(
    isRecoverableRpcError(new MMClientError('secure channel required', {
      code: 'SECURE_CHANNEL_REQUIRED',
      status: 'SECURE_CHANNEL_REQUIRED',
      httpStatus: 403,
    })),
    true,
  );
  assert.equal(
    isRecoverableRpcError(new MMClientError('decrypt failed: replay', {
      code: 'DECRYPT_FAILED',
      status: 'DECRYPT_FAILED',
      httpStatus: 400,
    })),
    true,
  );
  assert.equal(
    isRecoverableRpcError(new MMClientError('replay detected: seq 1 <= 2', {
      code: 'REPLAY_DETECTED',
      status: 'REPLAY_DETECTED',
      httpStatus: 200,
    })),
    true,
  );
  assert.equal(
    isRecoverableRpcError(new MMClientError('session expired', {
      code: 401,
      status: 401,
      httpStatus: 401,
    })),
    true,
  );
  assert.equal(
    isRecoverableRpcError(new MMClientError('replay error', {
      code: 400,
      status: 400,
      httpStatus: 400,
    })),
    true,
  );

  // Non-recoverable errors
  assert.equal(isRecoverableRpcError(null), false);
  assert.equal(isRecoverableRpcError(new Error('network timeout')), false);
  assert.equal(
    isRecoverableRpcError(new MMClientError('invalid credentials', {
      code: 401,
      status: 401,
      httpStatus: 401,
    })),
    false,
  );
  assert.equal(
    isRecoverableRpcError(new MMClientError('无效凭据', {
      code: 401,
      status: 401,
      httpStatus: 401,
    })),
    false,
  );
  assert.equal(
    isRecoverableRpcError(new MMClientError('forbidden', {
      code: 403,
      status: 403,
      httpStatus: 403,
    })),
    false,
  );
  assert.equal(
    isRecoverableRpcError(new MMClientError('invalid request payload', {
      code: 400,
      status: 400,
      httpStatus: 400,
    })),
    false,
  );
  assert.equal(
    isRecoverableRpcError(new MMClientError('not found', {
      code: 'CLIENT_STALE',
      status: 'CLIENT_STALE',
      httpStatus: 404,
    })),
    false,
  );
  assert.equal(
    isRecoverableRpcError(new MMClientError('too many requests', {
      code: 429,
      status: 429,
      httpStatus: 429,
    })),
    false,
  );
  assert.equal(
    isRecoverableRpcError(new MMClientError('WebCrypto AES-GCM is required', {
      code: 'CRYPTO_UNAVAILABLE',
      status: 'CRYPTO_UNAVAILABLE',
    })),
    false,
  );
});

test('withSessionRecovery clears stale session, re-handshakes, and replays once on recoverable error', async () => {
  const events = [];
  const client = {
    session: { sessionId: 'old-sid' },
    _serverInfo: { proto: 'v2', serverStaticPub: new Uint8Array(32) },
    _handshakePromise: Promise.resolve(),
    async ensureSession() {
      events.push('ensureSession');
      assert.equal(this.session, null);
      assert.equal(this._serverInfo, null);
      assert.equal(this._handshakePromise, null);
      this.session = { sessionId: 'new-sid' };
      this._serverInfo = { proto: 'v2', serverStaticPub: new Uint8Array(32) };
      return this.session;
    },
  };

  let attempts = 0;
  const wrappedCall = async (op, payload, opts) => {
    attempts += 1;
    events.push(`call#${attempts}:${op}`);
    if (attempts === 1) {
      throw new MMClientError('runtime_proof signature verification failed', {
        code: 'HANDSHAKE_FAILED',
        status: 'HANDSHAKE_FAILED',
        httpStatus: 200,
      });
    }
    return { code: 0, data: { ok: true, op, payload, opts, sid: client.session.sessionId } };
  };

  const recovered = withSessionRecovery(client, wrappedCall);
  const res = await recovered('33eec771d7c4427d', { test: 1 }, { scope: 'user' });

  assert.equal(attempts, 2);
  assert.deepEqual(events, ['call#1:33eec771d7c4427d', 'ensureSession', 'call#2:33eec771d7c4427d']);
  assert.equal(res.code, 0);
  assert.equal(res.data.sid, 'new-sid');
  assert.deepEqual(res.data.payload, { test: 1 });
  assert.deepEqual(res.data.opts, { scope: 'user' });
});

test('withSessionRecovery retries at most once and throws on second failure without looping', async () => {
  let ensureCount = 0;
  let callCount = 0;
  const client = {
    session: { sessionId: 'stale' },
    _serverInfo: { proto: 'v2' },
    _handshakePromise: null,
    async ensureSession() {
      ensureCount += 1;
      this.session = { sessionId: `sid-${ensureCount}` };
      return this.session;
    },
  };

  const secondErr = new MMClientError('secure channel session expired', {
    code: 'session_expired',
    status: 'session_expired',
    httpStatus: 412,
  });

  const wrappedCall = async () => {
    callCount += 1;
    if (callCount === 1) {
      throw new MMClientError('decrypt failed: replay', {
        code: 'DECRYPT_FAILED',
        status: 'DECRYPT_FAILED',
        httpStatus: 400,
      });
    }
    throw secondErr;
  };

  const recovered = withSessionRecovery(client, wrappedCall);
  await assert.rejects(() => recovered('6aef8420eb880008'), (err) => err === secondErr);
  assert.equal(callCount, 2);
  assert.equal(ensureCount, 1);
});

test('withSessionRecovery throws unrecoverable errors directly without clearing session or retrying', async () => {
  let ensureCount = 0;
  let callCount = 0;
  const originalSession = { sessionId: 'keep-me' };
  const originalServerInfo = { proto: 'v2' };
  const client = {
    session: originalSession,
    _serverInfo: originalServerInfo,
    _handshakePromise: null,
    async ensureSession() {
      ensureCount += 1;
    },
  };

  const authErr = new MMClientError('invalid credentials', {
    code: 401,
    status: 401,
    httpStatus: 401,
  });

  const wrappedCall = async () => {
    callCount += 1;
    throw authErr;
  };

  const recovered = withSessionRecovery(client, wrappedCall);
  await assert.rejects(() => recovered('28ec3383085586ea', { username: 'a', password: 'b' }), (err) => err === authErr);
  assert.equal(callCount, 1);
  assert.equal(ensureCount, 0);
  assert.equal(client.session, originalSession);
  assert.equal(client._serverInfo, originalServerInfo);
});

test('installClientRecovery serializes concurrent calls and recovers stale _serverInfo in ensureSession', async () => {
  const order = [];
  let handshakeAttempt = 0;
  const client = {
    session: null,
    _serverInfo: { proto: 'v2', stale: true },
    _handshakePromise: null,
    async ensureSession() {
      handshakeAttempt += 1;
      if (this._serverInfo && this._serverInfo.stale) {
        throw new MMClientError('runtime_proof signature verification failed', {
          code: 'HANDSHAKE_FAILED',
          status: 'HANDSHAKE_FAILED',
          httpStatus: 200,
        });
      }
      this._serverInfo = { proto: 'v2', stale: false };
      this.session = { sessionId: 'fresh-sid' };
      return this.session;
    },
    async call(op) {
      order.push(`start:${op}`);
      await new Promise((r) => setTimeout(r, 5));
      order.push(`end:${op}`);
      return { code: 0, op };
    },
  };

  installClientRecovery(client);

  // ensureSession recovers stale _serverInfo in one shot
  const sess = await client.ensureSession();
  assert.equal(sess.sessionId, 'fresh-sid');
  assert.equal(handshakeAttempt, 2);

  // Concurrent calls execute strictly sequentially
  const [r1, r2] = await Promise.all([client.call('op1'), client.call('op2')]);
  assert.equal(r1.op, 'op1');
  assert.equal(r2.op, 'op2');
  assert.deepEqual(order, ['start:op1', 'end:op1', 'start:op2', 'end:op2']);

  // resetClientSession clears all fields cleanly
  resetClientSession(client);
  assert.equal(client.session, null);
  assert.equal(client._serverInfo, null);
  assert.equal(client._handshakePromise, null);
});
