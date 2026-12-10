import test from 'node:test';
import assert from 'node:assert/strict';

import { validateSetupForm, mapSetupError } from '../assets/js/pages/auth/setup.js';
import {
  validateLoginForm,
  mapAuthError,
  extractBrandingInfo,
  extractPanelConfigInfo,
  formatPanelMetaText,
  isCaptchaEnabled,
  requiresTwoFactor,
  DEFAULT_BRAND_TITLE,
} from '../assets/js/pages/auth/login.js';
import {
  validateTwoFACode,
  validateRecoveryCode,
  mapTwoFAError,
} from '../assets/js/pages/auth/twofa.js';

test('validateSetupForm checks required username/password and optional email format', () => {
  const emptyRes = validateSetupForm({ username: '  ', password: '', nickname: '', email: '' });
  assert.equal(emptyRes.valid, false);
  assert.equal(emptyRes.errors.username, '请输入管理员用户名');
  assert.equal(emptyRes.errors.password, '请输入管理员密码');

  const badEmail = validateSetupForm({
    username: ' admin ',
    password: 'secret',
    nickname: ' 管理员 ',
    email: 'not-an-email',
  });
  assert.equal(badEmail.valid, false);
  assert.equal(badEmail.errors.email, '邮箱格式不正确');

  const ok = validateSetupForm({
    username: ' admin ',
    password: 'secret',
    nickname: ' 管理员 ',
    email: ' admin@example.com ',
  });
  assert.equal(ok.valid, true);
  assert.deepEqual(ok.values, {
    username: 'admin',
    password: 'secret',
    nickname: '管理员',
    email: 'admin@example.com',
  });
});

test('mapSetupError maps 403/400/429 to Chinese messages', () => {
  assert.equal(
    mapSetupError({ httpStatus: 403, message: '系统已初始化，无法创建初始管理员' }),
    '系统已初始化，无法创建初始管理员',
  );
  assert.equal(
    mapSetupError({ httpStatus: 400, message: 'username and password are required' }),
    '请填写用户名和密码',
  );
  assert.equal(mapSetupError({ httpStatus: 429 }), '请求过于频繁，请稍后再试');
});

test('validateLoginForm handles required fields and optional captcha', () => {
  const missing = validateLoginForm({ username: '', password: '' });
  assert.equal(missing.valid, false);
  assert.equal(missing.errors.username, '请输入用户名');
  assert.equal(missing.errors.password, '请输入密码');

  const captchaMissing = validateLoginForm({
    username: 'admin',
    password: 'pw',
    captchaEnabled: true,
    captchaToken: '  ',
  });
  assert.equal(captchaMissing.valid, false);
  assert.equal(captchaMissing.errors.captcha_token, '请输入验证码');

  const ok = validateLoginForm({
    username: ' admin ',
    password: 'pw',
    captchaEnabled: true,
    captchaToken: ' tok123 ',
  });
  assert.equal(ok.valid, true);
  assert.deepEqual(ok.values, {
    username: 'admin',
    password: 'pw',
    turnstile_token: 'tok123',
  });
});

test('mapAuthError maps 401 and 429 to expected Chinese messages', () => {
  assert.equal(mapAuthError({ httpStatus: 401, message: 'invalid credentials' }), '用户名或密码错误');
  assert.equal(mapAuthError({ httpStatus: 429, message: 'too many login attempts' }), '尝试次数过多，请稍后再试');
  assert.equal(mapAuthError({ httpStatus: 500, message: 'server error' }), 'server error');
});

test('extractBrandingInfo, isCaptchaEnabled, and requiresTwoFactor handle backend shapes', () => {
  assert.equal(extractBrandingInfo(null).title, DEFAULT_BRAND_TITLE);
  assert.equal(extractBrandingInfo({ name: 'MMWX', title: 'MMWX' }).title, DEFAULT_BRAND_TITLE);
  assert.equal(extractBrandingInfo({ title: '我的节点面板', subtitle: '内部版' }).title, '我的节点面板');
  assert.equal(extractBrandingInfo({ title: '我的节点面板', subtitle: '内部版' }).subtitle, '内部版');

  assert.equal(isCaptchaEnabled({ enabled: false }), false);
  assert.equal(isCaptchaEnabled({ enabled: true }), true);

  assert.equal(requiresTwoFactor({ token: 'abc' }), false);
  assert.equal(requiresTwoFactor({ requires_2fa: true }), true);
  assert.equal(requiresTwoFactor({ two_factor_token: 'tok-1' }), true);
});

test('validateTwoFACode enforces 6-digit numeric format', () => {
  assert.equal(validateTwoFACode('').valid, false);
  assert.equal(validateTwoFACode('12345').valid, false);
  assert.equal(validateTwoFACode('12345a').valid, false);
  assert.equal(validateTwoFACode('1234567').valid, false);

  const ok = validateTwoFACode(' 012345 ');
  assert.equal(ok.valid, true);
  assert.equal(ok.value, '012345');
});

test('validateRecoveryCode validates recovery code format', () => {
  assert.equal(validateRecoveryCode('').valid, false);
  assert.equal(validateRecoveryCode('ab').valid, false);
  assert.equal(validateRecoveryCode('invalid space!').valid, false);

  const ok = validateRecoveryCode(' A1B2-C3D4 ');
  assert.equal(ok.valid, true);
  assert.equal(ok.value, 'A1B2-C3D4');
});

test('mapTwoFAError maps 401 by verification mode', () => {
  assert.equal(mapTwoFAError({ httpStatus: 401 }, 'code'), '验证码错误或已失效');
  assert.equal(mapTwoFAError({ httpStatus: 401 }, 'recovery'), '恢复码无效或已使用');
  assert.equal(mapTwoFAError({ httpStatus: 429 }, 'code'), '尝试次数过多，请稍后再试');
});

test('extractPanelConfigInfo and formatPanelMetaText parse public auth ops', () => {
  const cfg = extractPanelConfigInfo({
    ok: true,
    config: { panel_name: '私有节点站', version: 'v0.6.3', captcha_enabled: true, allow_register: false },
  });
  assert.deepEqual(cfg, {
    panelName: '私有节点站',
    version: 'v0.6.3',
    captchaEnabled: true,
    allowRegister: false,
  });

  const defCfg = extractPanelConfigInfo({ config: { panel_name: 'MMWX', version: 'v0.6.3' } });
  assert.equal(defCfg.panelName, '');

  assert.equal(
    formatPanelMetaText({
      version: 'v0.6.3',
      panelDomain: 'panel.example.com',
      domainCheck: { ok: true, valid: true, allowed: true, domain: 'panel.example.com' },
    }),
    '版本 v0.6.3 · 域名 panel.example.com · 访问校验通过 (panel.example.com)',
  );
  assert.equal(
    formatPanelMetaText({
      version: 'v0.6.3',
      domainCheck: { ok: true, valid: true, allowed: false, domain: 'bad.example.com' },
    }),
    '版本 v0.6.3 · 当前域名未授权访问',
  );
});
