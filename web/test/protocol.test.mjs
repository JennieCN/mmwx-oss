import test from 'node:test';
import assert from 'node:assert/strict';
import crypto from 'node:crypto';

import {
  MMClient,
  MMClientError,
  PUBLIC_OPS,
  buildNonce,
  deriveSessionKeys,
  importAesGcmKey,
  openEnvelope,
  parseOpcodeWithBang,
  sealEnvelope,
} from '../assets/js/mmclient.js';
import { x25519, x25519PublicKey, generateKeyPair } from '../assets/js/crypto/x25519.js';
import { hkdfSha256 } from '../assets/js/crypto/hkdf.js';

function nodeEncryptEnvelope(keyBytes, baseIV, seqBig, plaintext) {
  const nonce = buildNonce(baseIV, seqBig);
  const cipher = crypto.createCipheriv('aes-256-gcm', keyBytes, nonce);
  const ct = Buffer.concat([cipher.update(plaintext), cipher.final()]);
  const tag = cipher.getAuthTag();
  const header = Buffer.alloc(9);
  header[0] = 0x01;
  header.writeBigUInt64BE(seqBig, 1);
  return Buffer.concat([header, ct, tag]).toString('base64');
}

function nodeDecryptEnvelope(keyBytes, baseIV, b64Body) {
  const raw = Buffer.from(b64Body, 'base64');
  assert.equal(raw[0], 0x01);
  const seq = raw.readBigUInt64BE(1);
  const nonce = buildNonce(baseIV, seq);
  const tag = raw.subarray(raw.length - 16);
  const ct = raw.subarray(9, raw.length - 16);
  const decipher = crypto.createDecipheriv('aes-256-gcm', keyBytes, nonce);
  decipher.setAuthTag(tag);
  const pt = Buffer.concat([decipher.update(ct), decipher.final()]);
  return { seq, plaintext: pt };
}

test('X25519 pure JS matches node:crypto diffieHellman and RFC 7748', () => {
  // RFC 7748 Section 6.1 test vector
  const alicePriv = Buffer.from('77076d0a7318a57d3c16c17251b26645df4c2f87ebc0992ab177fba51db92c2a', 'hex');
  const alicePubExpected = '8520f0098930a754748b7ddcb43ef75a0dbf3a0d26381af4eba4a98eaa9b4e6a';
  assert.equal(Buffer.from(x25519PublicKey(new Uint8Array(alicePriv))).toString('hex'), alicePubExpected);

  // Cross-check with node:crypto X25519
  const alice = crypto.generateKeyPairSync('x25519');
  const bob = crypto.generateKeyPairSync('x25519');

  const alicePrivDer = alice.privateKey.export({ format: 'der', type: 'pkcs8' });
  const alicePrivRaw = new Uint8Array(alicePrivDer.subarray(alicePrivDer.length - 32));
  const alicePubDer = alice.publicKey.export({ format: 'der', type: 'spki' });
  const alicePubRaw = new Uint8Array(alicePubDer.subarray(alicePubDer.length - 32));

  const bobPubDer = bob.publicKey.export({ format: 'der', type: 'spki' });
  const bobPubRaw = new Uint8Array(bobPubDer.subarray(bobPubDer.length - 32));

  assert.deepEqual(x25519PublicKey(alicePrivRaw), alicePubRaw);

  const nodeShared = crypto.diffieHellman({ privateKey: alice.privateKey, publicKey: bob.publicKey });
  const jsShared = x25519(alicePrivRaw, bobPubRaw);
  assert.deepEqual(Buffer.from(jsShared), nodeShared);

  // Generated key pair produces valid shared secret
  const kp = generateKeyPair();
  assert.equal(kp.privateKey.length, 32);
  assert.equal(kp.publicKey.length, 32);

  // All-zero shared secret must throw
  const zeroPub = new Uint8Array(32);
  assert.throws(() => x25519(alicePrivRaw, zeroPub), /all zeros/);
});

test('HKDF-SHA256 pure JS and WebCrypto match node:crypto hkdfSync', async () => {
  const ssEph = crypto.randomBytes(32);
  const ssStatic = crypto.randomBytes(32);
  const clientPub = crypto.randomBytes(32);
  const serverEphPub = crypto.randomBytes(32);
  const sessionId = '0123456789abcdef0123456789abcdef';

  const ikm = Buffer.concat([ssEph, ssStatic]);
  const salt = Buffer.concat([clientPub, serverEphPub]);
  const info = Buffer.from(`securechan-v2\n${sessionId}`, 'utf8');

  const nodeOkm = Buffer.from(crypto.hkdfSync('sha256', ikm, salt, info, 88));
  const pureJsOkm = hkdfSha256(new Uint8Array(ikm), new Uint8Array(salt), new Uint8Array(info), 88);
  assert.deepEqual(Buffer.from(pureJsOkm), nodeOkm);

  const jsDerived = await deriveSessionKeys(ssEph, ssStatic, clientPub, serverEphPub, sessionId, { forceJs: true });
  const webDerived = await deriveSessionKeys(ssEph, ssStatic, clientPub, serverEphPub, sessionId, { forceJs: false });

  assert.deepEqual(Buffer.from(jsDerived.c2sKeyBytes), nodeOkm.subarray(0, 32));
  assert.deepEqual(Buffer.from(jsDerived.s2cKeyBytes), nodeOkm.subarray(32, 64));
  assert.deepEqual(Buffer.from(jsDerived.c2sIV), nodeOkm.subarray(64, 76));
  assert.deepEqual(Buffer.from(jsDerived.s2cIV), nodeOkm.subarray(76, 88));

  assert.deepEqual(webDerived.c2sKeyBytes, jsDerived.c2sKeyBytes);
  assert.deepEqual(webDerived.s2cKeyBytes, jsDerived.s2cKeyBytes);
  assert.deepEqual(webDerived.c2sIV, jsDerived.c2sIV);
  assert.deepEqual(webDerived.s2cIV, jsDerived.s2cIV);
});

test('buildNonce boundary values (seq=1, seq=2, seq=0x1122334455667788)', () => {
  const baseIV = new Uint8Array([0xaa, 0xbb, 0xcc, 0xdd, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88]);

  assert.deepEqual(
    buildNonce(baseIV, 1n),
    new Uint8Array([0xaa, 0xbb, 0xcc, 0xdd, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x89]),
  );
  assert.deepEqual(
    buildNonce(baseIV, 2n),
    new Uint8Array([0xaa, 0xbb, 0xcc, 0xdd, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x8a]),
  );
  assert.deepEqual(
    buildNonce(baseIV, 0x1122334455667788n),
    new Uint8Array([0xaa, 0xbb, 0xcc, 0xdd, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00]),
  );
});

test('Envelope seal/open bidirectional cross-check with node:crypto AES-256-GCM', async () => {
  const keyBytes = crypto.randomBytes(32);
  const baseIV = crypto.randomBytes(12);
  const encKey = await importAesGcmKey(keyBytes, ['encrypt']);
  const decKey = await importAesGcmKey(keyBytes, ['decrypt']);

  const payload = Buffer.from(JSON.stringify({ op: '6aef8420eb880008', payload: { hello: 'world' } }), 'utf8');

  // Client seals -> Node opens
  const sealed = await sealEnvelope(encKey, baseIV, 1n, payload);
  const openedByNode = nodeDecryptEnvelope(keyBytes, baseIV, sealed);
  assert.equal(openedByNode.seq, 1n);
  assert.deepEqual(openedByNode.plaintext, payload);

  // Node seals -> Client opens
  const nodeSealed = nodeEncryptEnvelope(keyBytes, baseIV, 42n, payload);
  const openedByClient = await openEnvelope(decKey, baseIV, nodeSealed);
  assert.equal(openedByClient.seq, 42n);
  assert.deepEqual(Buffer.from(openedByClient.plaintext), payload);

  // Corrupted tag -> DECRYPT_FAILED
  const tampered = Buffer.from(nodeSealed, 'base64');
  tampered[tampered.length - 1] ^= 0xff;
  await assert.rejects(
    () => openEnvelope(decKey, baseIV, tampered.toString('base64'), 200),
    (err) => err instanceof MMClientError && err.code === 'DECRYPT_FAILED' && err.httpStatus === 200,
  );

  // Wrong version byte -> DECRYPT_FAILED
  const badVer = Buffer.from(nodeSealed, 'base64');
  badVer[0] = 0x02;
  await assert.rejects(
    () => openEnvelope(decKey, baseIV, badVer.toString('base64')),
    (err) => err instanceof MMClientError && err.code === 'DECRYPT_FAILED',
  );
});

test('parseOpcodeWithBang matches internal/rpc/rpc.go ParseOpcode', () => {
  assert.deepEqual(parseOpcodeWithBang('6AEF8420EB880008'), {
    valid: true,
    op16: '6aef8420eb880008',
    bangParams: null,
  });

  const jsonB64Url = Buffer.from(JSON.stringify({ page: 2, filter: 'active' })).toString('base64url');
  assert.deepEqual(parseOpcodeWithBang(`  6AEF8420EB880008!${jsonB64Url}  `), {
    valid: true,
    op16: '6aef8420eb880008',
    bangParams: { page: 2, filter: 'active' },
  });

  // Padded base64url fallback
  const padded = Buffer.from(JSON.stringify({ a: 1 })).toString('base64').replace(/\+/g, '-').replace(/\//g, '_');
  assert.deepEqual(parseOpcodeWithBang(`6aef8420eb880008!${padded}`), {
    valid: true,
    op16: '6aef8420eb880008',
    bangParams: { a: 1 },
  });

  // Invalid cases
  assert.equal(parseOpcodeWithBang('short').valid, false);
  assert.equal(parseOpcodeWithBang('zzzzzzzzzzzzzzzz').valid, false);
  assert.equal(parseOpcodeWithBang('6aef8420eb880008?abc').valid, false);
  assert.equal(parseOpcodeWithBang('6aef8420eb880008!').valid, false);
  assert.equal(parseOpcodeWithBang('6aef8420eb880008!not-json').valid, false);
  assert.equal(parseOpcodeWithBang('6aef8420eb880008!cD0xJnE9Mg').valid, false); // "p=1&q=2" is not JSON
});

test('MMClient replay defense rejects seq=3 after seq=5', async () => {
  const s2cKey = crypto.randomBytes(32);
  const s2cIV = crypto.randomBytes(12);
  const c2sKey = crypto.randomBytes(32);
  const c2sIV = crypto.randomBytes(12);

  let responseSeq = 5n;
  const mockFetch = async () => {
    const body = nodeEncryptEnvelope(s2cKey, s2cIV, responseSeq, Buffer.from(JSON.stringify({ ok: true })));
    return new Response(body, {
      status: 200,
      headers: { 'Content-Type': 'text/plain; charset=utf-8' },
    });
  };

  const client = new MMClient({ baseUrl: 'http://localhost', fetchImpl: mockFetch });
  client.session = {
    sessionId: 'test-session',
    serverEphPub: new Uint8Array(32),
    c2sKey: await importAesGcmKey(c2sKey, ['encrypt']),
    s2cKey: await importAesGcmKey(s2cKey, ['decrypt']),
    c2sIV,
    s2cIV,
    sendSeq: 0n,
    recvSeq: 0n,
  };

  const res1 = await client.call('6aef8420eb880008', {}, { scope: 'user' });
  assert.equal(res1.code, 0);
  assert.equal(client.session.recvSeq, 5n);

  // Now server sends seq=3 (replay/out-of-order backwards)
  responseSeq = 3n;
  await assert.rejects(
    () => client.call('6aef8420eb880008', {}, { scope: 'user' }),
    (err) => err instanceof MMClientError && err.code === 'REPLAY_DETECTED',
  );
});

test('PUBLIC_OPS includes expected opcodes', () => {
  assert.equal(PUBLIC_OPS.has('6aef8420eb880008'), true);
  assert.equal(PUBLIC_OPS.has('af571db73f44f298'), true);
  assert.equal(PUBLIC_OPS.has('28ec3383085586ea'), true);
});
