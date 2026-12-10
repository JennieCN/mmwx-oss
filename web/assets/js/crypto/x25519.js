// Pure JS RFC 7748 X25519 Montgomery ladder fallback (no external dependencies).

const P = (1n << 255n) - 19n;
const A24 = 121665n;
const BASE_POINT = new Uint8Array(32);
BASE_POINT[0] = 9;

function mod(a) {
  const r = a % P;
  return r >= 0n ? r : r + P;
}

function modPow(base, exp) {
  let result = 1n;
  let b = mod(base);
  let e = exp;
  while (e > 0n) {
    if (e & 1n) {
      result = (result * b) % P;
    }
    b = (b * b) % P;
    e >>= 1n;
  }
  return result;
}

function decodeLittleEndian255(bytes) {
  let r = 0n;
  for (let i = 31; i >= 0; i--) {
    r = (r << 8n) | BigInt(bytes[i]);
  }
  return r;
}

function decodeScalar25519(k) {
  if (!(k instanceof Uint8Array) || k.length !== 32) {
    throw new TypeError('X25519 scalar must be a 32-byte Uint8Array');
  }
  const s = new Uint8Array(k);
  s[0] &= 248;
  s[31] &= 127;
  s[31] |= 64;
  return decodeLittleEndian255(s);
}

function decodeUCoordinate(u) {
  if (!(u instanceof Uint8Array) || u.length !== 32) {
    throw new TypeError('X25519 u-coordinate must be a 32-byte Uint8Array');
  }
  const copy = new Uint8Array(u);
  copy[31] &= 127;
  return decodeLittleEndian255(copy);
}

function encodeUCoordinate(u) {
  let v = mod(u);
  const out = new Uint8Array(32);
  for (let i = 0; i < 32; i++) {
    out[i] = Number(v & 0xffn);
    v >>= 8n;
  }
  return out;
}

/**
 * Compute X25519(scalar, uCoord) per RFC 7748 Section 5.
 * Throws if the resulting shared secret is all zeros.
 */
export function x25519(scalar, uCoord) {
  const k = decodeScalar25519(scalar);
  const x1 = decodeUCoordinate(uCoord);

  let x2 = 1n;
  let z2 = 0n;
  let x3 = x1;
  let z3 = 1n;
  let swap = 0n;

  for (let t = 254; t >= 0; t--) {
    const kt = (k >> BigInt(t)) & 1n;
    swap ^= kt;
    if (swap) {
      [x2, x3] = [x3, x2];
      [z2, z3] = [z3, z2];
    }
    swap = kt;

    const A = mod(x2 + z2);
    const AA = (A * A) % P;
    const B = mod(x2 - z2);
    const BB = (B * B) % P;
    const E = mod(AA - BB);
    const C = mod(x3 + z3);
    const D = mod(x3 - z3);
    const DA = (D * A) % P;
    const CB = (C * B) % P;

    const sum = (DA + CB) % P;
    x3 = (sum * sum) % P;

    const diff = mod(DA - CB);
    z3 = (x1 * ((diff * diff) % P)) % P;

    x2 = (AA * BB) % P;
    z2 = (E * mod(AA + A24 * E)) % P;
  }

  if (swap) {
    [x2, x3] = [x3, x2];
    [z2, z3] = [z3, z2];
  }

  const res = (x2 * modPow(z2, P - 2n)) % P;
  const out = encodeUCoordinate(res);

  let nonZero = 0;
  for (let i = 0; i < 32; i++) {
    nonZero |= out[i];
  }
  if (nonZero === 0) {
    throw new Error('X25519 shared secret is all zeros');
  }
  return out;
}

/**
 * Derive X25519 public key from a 32-byte private key.
 */
export function x25519PublicKey(privateKey) {
  return x25519(privateKey, BASE_POINT);
}

/**
 * Generate a random X25519 key pair using WebCrypto getRandomValues.
 */
export function generateKeyPair() {
  const privateKey = new Uint8Array(32);
  globalThis.crypto.getRandomValues(privateKey);
  privateKey[0] &= 248;
  privateKey[31] &= 127;
  privateKey[31] |= 64;
  const publicKey = x25519PublicKey(privateKey);
  return { privateKey, publicKey };
}
